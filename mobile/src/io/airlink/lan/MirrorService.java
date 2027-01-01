package io.airlink.lan;

import android.Manifest;
import android.app.*;
import android.content.Context;
import android.content.Intent;
import android.content.pm.PackageManager;
import android.content.pm.ServiceInfo;
import android.graphics.Point;
import android.hardware.display.DisplayManager;
import android.hardware.display.VirtualDisplay;
import android.media.*;
import android.media.projection.MediaProjection;
import android.media.projection.MediaProjectionManager;
import android.os.*;
import android.view.Display;
import android.view.Surface;
import android.view.WindowManager;
import android.graphics.Rect;

import java.util.concurrent.atomic.AtomicReference;

public final class MirrorService extends Service {
    static final String STOP="io.airlink.lan.STOP";
    static final String SHARE="io.airlink.lan.SHARE";
    static final AtomicReference<Wire> pending=new AtomicReference<>();
    static volatile boolean active;
    static volatile int motionFps;
    static volatile String status="正在准备画面",lastError="";
    private final Handler main=new Handler(Looper.getMainLooper());
    private volatile boolean stopping;
    private volatile long size;
    private volatile Wire link;
    private volatile MediaSilence media;
    private volatile PlaybackRoute route;
    private volatile boolean audioEnded;
    private MediaProjection projection;
    private DisplayManager displays;
    private DisplayManager.DisplayListener rotation;
    private static final String CHANNEL="live";
    private int density;
    private WindowManager projectionWindows;

    @Override public IBinder onBind(Intent i){return null;}
    private Notification notification(){
        NotificationManager nm=getSystemService(NotificationManager.class);
        nm.createNotificationChannel(new NotificationChannel(CHANNEL,"正在投屏",NotificationManager.IMPORTANCE_LOW));
        PendingIntent open=PendingIntent.getActivity(this,0,new Intent(this,MainActivity.class),PendingIntent.FLAG_IMMUTABLE|PendingIntent.FLAG_UPDATE_CURRENT);
        PendingIntent stop=PendingIntent.getService(this,1,new Intent(this,MirrorService.class).setAction(STOP),PendingIntent.FLAG_IMMUTABLE|PendingIntent.FLAG_UPDATE_CURRENT);
        return new Notification.Builder(this,CHANNEL).setSmallIcon(R.drawable.ic_status)
            .setContentTitle("AirLink 正在共享屏幕").setContentText("点此查看连接或停止投屏")
            .setContentIntent(open).setOngoing(true).setOnlyAlertOnce(true).setCategory(Notification.CATEGORY_SERVICE)
            .addAction(new Notification.Action.Builder(android.graphics.drawable.Icon.createWithResource(this,R.drawable.ic_status),"停止共享",stop).build()).build();
    }
    private void dimensions(int w,int h){
        if(w>=32 && h>=32 && w<=16384 && h<=16384)size=((long)w<<32)|(h&0xffffffffL);
    }
    private void getDisplaySize(){
        Display display=displays.getDisplay(Display.DEFAULT_DISPLAY);
        if(display==null)return;
        if(Build.VERSION.SDK_INT>=30){
            try{
                if(projectionWindows==null){
                    Context wc=createDisplayContext(display)
                        .createWindowContext(WindowManager.LayoutParams.TYPE_APPLICATION,null);
                    projectionWindows=wc.getSystemService(WindowManager.class);
                }
                Rect bounds=projectionWindows.getMaximumWindowMetrics().getBounds();
                if(bounds.width()>=32&&bounds.height()>=32){
                    dimensions(bounds.width(),bounds.height());
                    return;
                }
            }catch(RuntimeException unsupported){/* 兼容不提供窗口上下文的系统 */ }
        }
        Point p=new Point();display.getRealSize(p);dimensions(p.x,p.y);
    }

    private void sendFormat(Wire connection,VideoEncoder video,long source,boolean audio)throws java.io.IOException {
        int panelW=0,panelH=0;
        try{
            Display display=displays.getDisplay(Display.DEFAULT_DISPLAY);
            if(display!=null){
                Display.Mode mode=display.getMode();
                int rotation=display.getRotation();
                boolean swap=rotation==Surface.ROTATION_90||rotation==Surface.ROTATION_270;
                int w=swap?mode.getPhysicalHeight():mode.getPhysicalWidth();
                int h=swap?mode.getPhysicalWidth():mode.getPhysicalHeight();
                if(w>=16&&h>=16&&w<=16384&&h<=16384){panelW=w;panelH=h;}
            }
        }catch(RuntimeException unknown){/* 部分虚拟显示无法提供物理模式，仍能报告共享区域 */ }
        connection.format(video.width,video.height,video.codec,audio,video.fps,
            panelW,panelH,(int)(source>>>32),(int)source);
    }
    private void requestStop(){
        PlaybackRoute currentRoute=route;
        if(currentRoute!=null)currentRoute.close();
        else if(media!=null)media.close();
        if(stopping)return;
        stopping=true;
        final Wire current=link;
        // 结束投屏时，即使网络阻塞也要能及时释放传输与采集。
        if(current!=null)main.postDelayed(()->new Thread(current::close,"AirLink Timeout").start(),850);
    }

    @Override public int onStartCommand(Intent intent,int flags,int id){
        if(intent==null || !SHARE.equals(intent.getAction())){
            requestStop();if(!active)stopSelf();return START_NOT_STICKY;
        }
        if(active)return START_NOT_STICKY;
        link=pending.getAndSet(null);
        if(link==null){stopSelf();return START_NOT_STICKY;}
        stopping=false;active=true;lastError="";status="正在准备画面";
        try{
            startForeground(72,notification(),ServiceInfo.FOREGROUND_SERVICE_TYPE_MEDIA_PROJECTION);
            if(link.audio){
                AudioManager audioManager=getSystemService(AudioManager.class);
                media=new MediaSilence(new MediaSilence.Stream(){
                    public boolean fixed(){return audioManager.isVolumeFixed();}
                    public boolean muted(){
                        return audioManager.isStreamMute(AudioManager.STREAM_MUSIC)
                            || audioManager.getStreamVolume(AudioManager.STREAM_MUSIC)==0;
                    }
                    public void mute(boolean value){
                        audioManager.adjustStreamVolume(AudioManager.STREAM_MUSIC,
                            value?AudioManager.ADJUST_MUTE:AudioManager.ADJUST_UNMUTE,0);
                    }
                });
            }
            Intent data=intent.getParcelableExtra("consent");
            if(data==null)throw new IllegalStateException();
            projection=getSystemService(MediaProjectionManager.class).getMediaProjection(Activity.RESULT_OK,data);
            projection.registerCallback(new MediaProjection.Callback(){
                @Override public void onStop(){requestStop();}
                @Override public void onCapturedContentResize(int width,int height){dimensions(width,height);}
            },main);
            displays=getSystemService(DisplayManager.class);
            density=getResources().getConfiguration().densityDpi;
            getDisplaySize();
            if(Build.VERSION.SDK_INT<34){
                rotation=new DisplayManager.DisplayListener(){
                    public void onDisplayAdded(int i){}
                    public void onDisplayRemoved(int i){}
                    public void onDisplayChanged(int i){if(i==Display.DEFAULT_DISPLAY)getDisplaySize();}
                };
                displays.registerDisplayListener(rotation,main);
            }
            new Thread(this::share,"AirLink Video").start();
        }catch(Exception problem){
            lastError="系统未允许共享，请重新扫码并确认。";
            Wire current=link;
            new Thread(()->{
                try{current.send(Wire.FAILURE,0,new byte[]{1});}catch(Exception ignored){}
                current.close();
            },"AirLink End").start();
            stopSelf();
        }
        return START_NOT_STICKY;
    }

    // 仅申请应用播放音频。不会回退至麦克风录制，受保护的音频仍由系统静音。
    private AudioRecord openAudio(){
        if(!link.audio || checkSelfPermission(Manifest.permission.RECORD_AUDIO)!=PackageManager.PERMISSION_GRANTED)return null;
        AudioRecord rec=null;
        try{
            AudioPlaybackCaptureConfiguration cfg=new AudioPlaybackCaptureConfiguration.Builder(projection)
                .addMatchingUsage(AudioAttributes.USAGE_MEDIA).addMatchingUsage(AudioAttributes.USAGE_GAME)
                .addMatchingUsage(AudioAttributes.USAGE_UNKNOWN).excludeUid(android.os.Process.myUid()).build();
            AudioFormat fmt=new AudioFormat.Builder().setEncoding(AudioFormat.ENCODING_PCM_16BIT)
                .setChannelMask(AudioFormat.CHANNEL_IN_STEREO).setSampleRate(48000).build();
            int min=AudioRecord.getMinBufferSize(48000,AudioFormat.CHANNEL_IN_STEREO,AudioFormat.ENCODING_PCM_16BIT);
            rec=new AudioRecord.Builder().setAudioFormat(fmt).setBufferSizeInBytes(Math.max(11520,min*2))
                .setAudioPlaybackCaptureConfig(cfg).build();
            if(rec.getState()!=AudioRecord.STATE_INITIALIZED)throw new IllegalStateException();
            return rec;
        }catch(Exception e){
            if(rec!=null)rec.release();
            return null;
        }
    }
    private void sound(Wire connection,AudioRecord rec){
        try{
            byte[] pcm=new byte[1920];
            long pts=System.nanoTime()/1000L,seen=-1;
            while(!stopping){
                long generation=route.epoch();
                if(route.current()==0){SystemClock.sleep(18); continue;}
                if(generation!=seen){seen=generation;pts=System.nanoTime()/1000L;}
                int count=0;
                while(count<pcm.length&&!stopping){
                    int n=rec.read(pcm,count,pcm.length-count,AudioRecord.READ_BLOCKING);
                    if(generation!=route.epoch()||route.current()==0)break;
                    if(n<=0)return;
                    count+=n;
                }
                if(!stopping && count==pcm.length && generation==route.epoch() && route.current()!=0){
                    connection.send(Wire.PCM,pts,pcm);
                    pts+=10000L;
                }
            }
        }catch(Exception unavailable){
            // 两端播放时允许只传画面。独占模式声音丢失则恢复手机媒体。
        }finally{
            audioEnded=true;
            if(route.current()==2 && !stopping){
                lastError="音频传输中断，已结束投屏。请重新扫码。";
                requestStop();
                try{connection.send(Wire.FAILURE,0,new byte[]{7});}catch(Exception ignored){}
            }
        }
    }
    // 提前准备新实例。失败时保留原 Surface，并让桌面端提示下次连接应用。
    private VideoEncoder tryReplace(VirtualDisplay display,VideoEncoder old,long size,Wire.Change q){
        VideoEncoder candidate;
        try{
            candidate=VideoEncoder.prepare(q,(int)(size>>>32),(int)size,old.codec);
        }catch(Exception unsupported){return null;}
        try{
            display.resize(candidate.width,candidate.height,density);
            display.setSurface(candidate.surface);
            return candidate;
        }catch(RuntimeException unavailable){
            try{
                display.resize(old.width,old.height,density);
                display.setSurface(old.surface);
            }finally{candidate.close();}
            return null;
        }
    }
    private void share(){
        Wire connection=link;
        VideoEncoder video=null;
        AudioRecord audio=null;
        Thread pump=null;
        VirtualDisplay virtual=null;
        int failCode=2;
        try{
            long current=size;
            video=VideoEncoder.create(connection,(int)(current>>>32),(int)current,0);
            audio=openAudio();
            boolean localOverride=false;
            if(audio!=null){
                AudioRecord source=audio;
                route=new PlaybackRoute(new PlaybackRoute.Capture(){
                    public boolean start(){
                        source.startRecording();
                        return source.getRecordingState()==AudioRecord.RECORDSTATE_RECORDING;
                    }
                    public void pause(){source.stop();}
                },media);
                if(stopping)return;
                if(!route.set(1)){
                    audio.release();audio=null;
                }
            }
            if(connection.computerOnly){
                failCode=5;
                if(audio==null)throw new IllegalStateException();
                failCode=6;
                if(!route.set(2))throw new IllegalStateException();
            }
            failCode=3;
            sendFormat(connection,video,current,audio!=null);
            if(stopping)return;
            final AudioRecord record=audio;
            new Thread(()->{
                try{connection.awaitEnd();}catch(Exception ignored){}
                requestStop();
            },"AirLink Status").start();
            failCode=4;
            virtual=projection.createVirtualDisplay("AirLink",video.width,video.height,density,
                DisplayManager.VIRTUAL_DISPLAY_FLAG_AUTO_MIRROR,video.surface,null,main);
            if(virtual==null)throw new IllegalStateException();
            if(record!=null){pump=new Thread(()->sound(connection,record),"AirLink Audio");pump.start();}
            connection.announce(record!=null);
            long last=SystemClock.elapsedRealtime(),lastPacket=last;
            int frames=0;
            while(!stopping){
                Wire.Change q=connection.pending.getAndSet(null);
                if(q!=null){
                    int applied=0;
                    if((q.fields&Wire.SOUND)!=0 && record!=null && !audioEnded && route.set(q.output)){
                        applied|=Wire.SOUND;
                        localOverride=false;
                    }
                    if((q.fields&Wire.SIZE)==0){q.width=connection.width;q.height=connection.height;}
                    if((q.fields&Wire.FRAMES)==0)q.fps=connection.fps;
                    if((q.fields&Wire.RATE)==0)q.mbps=connection.mbps;
                    if((q.fields&(Wire.SIZE|Wire.FRAMES))!=0){
                        VideoEncoder changed=tryReplace(virtual,video,current,q);
                        if(changed!=null){
                            video.close();
                            video=changed;
                            connection.width=q.width;connection.height=q.height;connection.fps=q.fps;
                            connection.mbps=q.mbps;
                            applied|=q.fields&(Wire.SIZE|Wire.FRAMES|Wire.RATE);
                        }
                    }
                    if((q.fields&Wire.RATE)!=0 && (applied&Wire.RATE)==0 && video.changeRate(q.mbps)){
                        applied|=Wire.RATE;
                        connection.mbps=q.mbps;
                    }
                    connection.acknowledge(q,applied);
                    if((applied&(Wire.SIZE|Wire.FRAMES))!=0){
                        sendFormat(connection,video,current,record!=null);
                        frames=0;last=SystemClock.elapsedRealtime();
                    }
                }
                long next=size;
                if(current!=next && next!=0){
                    // Android 14 起同一会话只能创建一次虚拟显示。旋转时复用显示并更换编码 Surface。
                    virtual.setSurface(null);
                    int kind=video.codec;
                    video.close();
                    failCode=2;
                    video=VideoEncoder.create(connection,(int)(next>>>32),(int)next,kind);
                    failCode=3;
                    sendFormat(connection,video,next,record!=null);
                    virtual.resize(video.width,video.height,density);
                    virtual.setSurface(video.surface);
                    current=next;
                }
                failCode=3;
                long now=SystemClock.elapsedRealtime();
                if(video.pump(connection)){frames++;lastPacket=now;}
                if(now-lastPacket>2200){connection.send(Wire.PING,0,null);lastPacket=now;}
                if(now-last>=1000){
                    if(record!=null && !stopping && route.userChanged()){
                        localOverride=true;
                        connection.send(Wire.LOCAL_AUDIO,0,null);
                    }
                    int fps=(int)Math.round(1000.0*frames/(now-last));
                    Display panel=displays.getDisplay(Display.DEFAULT_DISPLAY);
                    int hz=panel==null?0:Math.round(panel.getMode().getRefreshRate());
                    int virtualHz=Math.round(virtual.getDisplay().getRefreshRate());
                    connection.metrics(hz,virtualHz,fps,video.maxWriteMs,video.rate/1000,motionFps);
                    video.maxWriteMs=0;
                    status=video.width+" × "+video.height+"   ·   "+(video.codec==2?"H.265":"H.264")+"   ·   "+Math.round(video.rate/1000000.0)+" Mbps\n"+
                        "屏幕模式 "+hz+" Hz    ·    编码 "+fps+" fps"+
                        (localOverride?"\n已手动调整手机媒体音量":record==null||route.current()==0?"\n仅手机播放":route.current()==2?"\n媒体声音仅在电脑播放":"\n两端播放");
                    frames=0;last=now;
                }
            }
        }catch(Exception e){
            if(!stopping){
                lastError=failCode==2?"手机硬件编码器未能启动，请选「流畅」重试。":
                    failCode==5?"请允许 AirLink 的音频权限，或在电脑上选择「仅手机播放」。":
                    failCode==6?"无法静音手机媒体，请使用两端播放或 ADB。":
                    failCode==4?"系统无法共享当前画面，请重新确认。":"画面连接已中断，请重新扫码。";
                try{connection.send(Wire.FAILURE,0,new byte[]{(byte)failCode});}catch(Exception ignored){}
            }
        }finally{
            stopping=true;
            if(route!=null)route.close();
            if(media!=null)media.close();
            if(audio!=null){
                try{audio.stop();}catch(Exception ignored){}
                if(pump!=null)try{pump.join(350);}catch(InterruptedException ignored){}
                audio.release();
            }
            if(virtual!=null)virtual.release();
            if(video!=null)video.close();
            try{connection.send(Wire.STOP,0,null);}catch(Exception ignored){}
            connection.close();
            main.post(this::stopSelf);
        }
    }
    @Override public void onDestroy(){
        requestStop();
        if(rotation!=null)displays.unregisterDisplayListener(rotation);
        if(projection!=null)try{projection.stop();}catch(Exception ignored){}
        stopForeground(STOP_FOREGROUND_REMOVE);
        active=false;
        super.onDestroy();
    }
}
