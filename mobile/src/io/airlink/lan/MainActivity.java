package io.airlink.lan;

import android.Manifest;
import android.app.Activity;
import android.content.Intent;
import android.content.pm.PackageManager;
import android.graphics.*;
import android.graphics.drawable.GradientDrawable;
import android.media.projection.MediaProjectionManager;
import android.os.*;
import android.view.*;
import android.widget.*;
import java.util.concurrent.atomic.AtomicBoolean;

public final class MainActivity extends Activity implements Scanner.Listener {
    private static final int CAMERA=10,AUDIO=11,PROJECT=12;
    private static final int INK=0xff162441,BLUE=0xff255df4,BODY=0xff40536e,BG=0xfff4f7ff;
    private final Handler handler=new Handler(Looper.getMainLooper());
    private final AtomicBoolean disposed=new AtomicBoolean();
    private FrameLayout base;
    private TextView heading,subtitle,information;
    private Button primary,secondary;
    private FrameLayout stage;
    private TextureView preview;
    private Scanner scanner;
    private Wire link;
    private boolean busy,running,scanning,resumed,autoCamera=true;
    private int generation;
    private boolean testing;
    private int previousMode;
    private final Runnable check=new Runnable(){
        public void run(){
            if(disposed.get())return;
            if(MirrorService.active){
                if(!running)showRunning();
                information.setText(MirrorService.status);
            }else if(running && MirrorService.pending.get()==null){
                running=false;
                idle(MirrorService.lastError.isEmpty()?"投屏已结束，可重新扫描电脑上的码。":MirrorService.lastError);
            }
            if(resumed)handler.postDelayed(this,500);
        }
    };
    private int dip(float size){return Math.round(getResources().getDisplayMetrics().density*size);}
    private GradientDrawable card(int color,int radius){
        GradientDrawable g=new GradientDrawable();g.setColor(color);g.setCornerRadius(dip(radius));return g;
    }
    private TextView text(String value,float font,int color,boolean bold){
        TextView t=new TextView(this);
        t.setText(value);t.setTextSize(font);t.setTextColor(color);t.setGravity(Gravity.CENTER);
        t.setIncludeFontPadding(false);t.setLineSpacing(dip(3),1f);
        if(bold)t.setTypeface(Typeface.create("sans-serif-medium",Typeface.NORMAL));
        return t;
    }
    private Button action(boolean main){
        Button b=new Button(this);b.setAllCaps(false);b.setTextSize(16);b.setElevation(0);
        b.setTypeface(Typeface.create("sans-serif-medium",Typeface.NORMAL));
        b.setBackground(card(main?BLUE:0xffe4edff,16));b.setTextColor(main?Color.WHITE:BLUE);
        b.setStateListAnimator(null);return b;
    }
    private void add(LinearLayout box,View item,int width,int height,int gap){
        LinearLayout.LayoutParams lp=new LinearLayout.LayoutParams(width,height);
        lp.topMargin=dip(gap);box.addView(item,lp);
    }
    private void build(){
        getWindow().getDecorView().setSystemUiVisibility(View.SYSTEM_UI_FLAG_LIGHT_STATUS_BAR|View.SYSTEM_UI_FLAG_LIGHT_NAVIGATION_BAR);
        base=new FrameLayout(this);base.setBackgroundColor(BG);
        base.setOnApplyWindowInsetsListener((v,in)->{
            v.setPadding(in.getSystemWindowInsetLeft(),in.getSystemWindowInsetTop(),in.getSystemWindowInsetRight(),in.getSystemWindowInsetBottom());
            return in;
        });
        ScrollView scroll=new ScrollView(this);
        scroll.setFillViewport(true);scroll.setVerticalScrollBarEnabled(false);
        base.addView(scroll,new FrameLayout.LayoutParams(-1,-1));
        LinearLayout page=new LinearLayout(this);
        page.setOrientation(LinearLayout.VERTICAL);page.setGravity(Gravity.CENTER_HORIZONTAL);
        int pad=dip(24);
        page.setPadding(pad,dip(19),pad,dip(19));
        scroll.addView(page,new ScrollView.LayoutParams(-1,-2));
        LinearLayout header=new LinearLayout(this);
        header.setGravity(Gravity.CENTER_VERTICAL);
        ImageView logo=new ImageView(this);logo.setImageResource(R.drawable.ic_launcher);header.addView(logo,dip(35),dip(35));
        TextView word=text("AirLink",23,INK,true);
        word.setGravity(Gravity.START|Gravity.CENTER_VERTICAL);
        word.setPadding(dip(10),0,0,0);
        header.addView(word,new LinearLayout.LayoutParams(0,-2,1));
        TextView badge=text("局域网直投",14,BLUE,true);
        badge.setPadding(dip(11),dip(6),dip(11),dip(6));badge.setBackground(card(0xffe2ecff,20));header.addView(badge);
        add(page,header,-1,-2,0);
        heading=text("",28,INK,true);add(page,heading,-1,-2,33);
        subtitle=text("",16,BODY,false);add(page,subtitle,-1,-2,10);
        int side=Math.max(dip(210),Math.min(dip(320),Math.min(getResources().getDisplayMetrics().widthPixels-2*pad,getResources().getDisplayMetrics().heightPixels*40/100)));
        stage=new FrameLayout(this);stage.setClipToOutline(true);stage.setBackground(card(0xff183469,26));
        add(page,stage,side,side,23);
        information=text("",16,BODY,false);information.setMinLines(2);add(page,information,-1,-2,18);
        primary=action(true);add(page,primary,-1,dip(51),17);
        secondary=action(false);add(page,secondary,-1,dip(49),10);
        TextView privacy=text("免登录   ·   无需调试   ·   仅在局域网传输",14,BODY,false);
        add(page,privacy,-1,-2,19);
        setContentView(base);
    }
    private void showArt(boolean connected){
        stage.removeAllViews();preview=null;
        GradientDrawable bg=new GradientDrawable(GradientDrawable.Orientation.TL_BR,new int[]{0xff1643d9,0xff3e79fe,0xff557bf9});
        bg.setCornerRadius(dip(26));stage.setBackground(bg);
        stage.addView(new View(this){
            @Override protected void onDraw(Canvas c){
                float w=getWidth();
                Paint pen=new Paint(Paint.ANTI_ALIAS_FLAG);
                pen.setStyle(Paint.Style.STROKE);
                pen.setStrokeWidth(w*.004f);pen.setColor(0x30ffffff);
                for(int i=0;i<4;i++)c.drawCircle(w*.5f,w*.5f,w*(.32f+i*.08f),pen);
                pen.setColor(Color.WHITE);pen.setStrokeWidth(w*.018f);pen.setStrokeCap(Paint.Cap.ROUND);
                c.drawRoundRect(w*.29f,w*.31f,w*.77f,w*.63f,w*.029f,w*.029f,pen);
                c.drawLine(w*.53f,w*.63f,w*.53f,w*.7f,pen);
                c.drawLine(w*.44f,w*.7f,w*.62f,w*.7f,pen);
                pen.setStyle(Paint.Style.FILL);pen.setColor(0xff183470);
                c.drawRoundRect(w*.20f,w*.46f,w*.39f,w*.77f,w*.034f,w*.034f,pen);
                pen.setColor(Color.WHITE);pen.setStyle(Paint.Style.STROKE);pen.setStrokeWidth(w*.014f);
                c.drawRoundRect(w*.20f,w*.46f,w*.39f,w*.77f,w*.034f,w*.034f,pen);
                c.drawLine(w*.28f,w*.731f,w*.31f,w*.731f,pen);
                if(connected){
                    pen.setStyle(Paint.Style.FILL);pen.setColor(0xff08b991);
                    c.drawCircle(w*.73f,w*.34f,w*.09f,pen);
                    pen.setColor(Color.WHITE);pen.setStrokeWidth(w*.017f);
                    c.drawLine(w*.689f,w*.34f,w*.716f,w*.365f,pen);
                    c.drawLine(w*.716f,w*.365f,w*.767f,w*.311f,pen);
                }
            }
        },new FrameLayout.LayoutParams(-1,-1));
    }
    private void button(Button button,String title,Runnable callback){
        button.setVisibility(callback==null?View.GONE:View.VISIBLE);
        button.setText(title);button.setOnClickListener(v->{if(callback!=null)callback.run();});
    }
    @Override protected void onCreate(Bundle b){
        super.onCreate(b);build();showIntent(getIntent());
    }
    @Override protected void onNewIntent(Intent intent){super.onNewIntent(intent);setIntent(intent);showIntent(intent);}
    private void showIntent(Intent intent){
        if(MirrorService.active || MirrorService.pending.get()!=null){showRunning();return;}
        if(busy)return;
        if(intent!=null && Intent.ACTION_VIEW.equals(intent.getAction())){
            autoCamera=false;
            try{
                Wire.Ticket t=Wire.Ticket.parse(intent.getDataString());
                intent.setData(null);
                releaseScanner();showArt(false);
                heading.setText("连接这台电脑");
                subtitle.setText(t.host.getHostAddress());
                information.setText("请核对电脑左下角的地址。\n只向你信任的电脑共享画面。");
                button(primary,"连接并选择共享范围",()->scanned(t));
                button(secondary,"返回扫码",this::startScan);
            }catch(Exception invalid){idle("邀请格式无效，请扫描 AirLink 的「手机直投」码。");}
        }else idle("在电脑上选择「手机直投」\n将二维码对准扫描框。");
    }
    @Override protected void onResume(){
        super.onResume();resumed=true;
        handler.removeCallbacks(check);handler.post(check);
        if(!busy&&!running&&!MirrorService.active){
            if(autoCamera){autoCamera=false;startScan();}
            else if(scanning)startScan();
        }
    }
    @Override protected void onPause(){resumed=false;handler.removeCallbacks(check);releaseScanner();if(testing){endMotion();if(MirrorService.active)showRunning();}super.onPause();}
    @Override protected void onDestroy(){
        disposed.set(true);generation++;releaseScanner();cancelLink();handler.removeCallbacksAndMessages(null);super.onDestroy();
    }
    private void releaseScanner(){
        if(scanner!=null){scanner.stop();scanner=null;}
    }
    private void idle(String message){
        endMotion();
        generation++;busy=false;running=false;scanning=false;
        releaseScanner();cancelLink();showArt(false);
        heading.setText("扫码投屏");subtitle.setText("让手机和电脑接入同一局域网");
        information.setText(message);
        button(primary,"扫描电脑二维码",this::startScan);button(secondary,"",null);
    }
    private void startScan(){
        if(busy||running||!resumed)return;
        if(checkSelfPermission(Manifest.permission.CAMERA)!=PackageManager.PERMISSION_GRANTED){
            requestPermissions(new String[]{Manifest.permission.CAMERA},CAMERA);return;
        }
        scanning=true;releaseScanner();
        heading.setText("扫描电脑二维码");
        subtitle.setText("打开电脑版 AirLink，选择「手机直投」");
        information.setText("扫码后请在系统弹窗中确认共享范围。\n屏幕只会传向扫码选中的电脑。");
        stage.removeAllViews();stage.setBackground(card(INK,26));
        preview=new TextureView(this);
        stage.addView(preview,new FrameLayout.LayoutParams(-1,-1));
        stage.addView(new View(this){
            @Override protected void onDraw(Canvas c){
                float w=getWidth();
                Paint p=new Paint(Paint.ANTI_ALIAS_FLAG);p.setStyle(Paint.Style.STROKE);
                p.setColor(0xffffffff);p.setStrokeWidth(dip(4));p.setStrokeJoin(Paint.Join.ROUND);p.setStrokeCap(Paint.Cap.ROUND);
                Path edge=new Path();edge.moveTo(w*.18f,w*.08f);edge.lineTo(w*.08f,w*.08f);edge.lineTo(w*.08f,w*.18f);
                for(int i=0;i<4;i++){c.drawPath(edge,p);c.rotate(90,w/2,w/2);}
            }
        },new FrameLayout.LayoutParams(-1,-1));
        button(primary,"关闭相机",()->idle("也可以使用系统相机扫码，打开本地页面后点「打开 AirLink」。"));
        button(secondary,"旋转预览 90°",()->{if(scanner!=null)scanner.rotate();});
        scanner=new Scanner(this,preview,this);
    }
    @Override public void failure(String error){idle(error);}
    @Override public void scanned(Wire.Ticket ticket){
        if(busy||running||disposed.get())return;
        busy=true;scanning=false;releaseScanner();showArt(false);
        final int attempt=++generation;
        heading.setText("正在连接电脑");subtitle.setText(ticket.host.getHostAddress());
        information.setText("正在核对本次扫码邀请");button(secondary,"",null);
        button(primary,"取消连接",()->idle("本次连接已取消。"));
        Wire wire=new Wire(ticket);
        link=wire;
        new Thread(()->{
            try{
                wire.connect();
                handler.post(()->{
                    if(disposed.get()||attempt!=generation){closeAsync(wire);return;}
                    heading.setText("确认屏幕共享");
                    information.setText(wire.computerOnly?"媒体声音将仅在电脑播放。\n投屏期间临时静音手机媒体，不改变麦克风。":
                        wire.audio?"共享应用声音需要安卓录音权限。\n拒绝后仍能投画面，不会录制麦克风。":"仅共享画面，声音保留在手机上。");
                    if(wire.audio && checkSelfPermission(Manifest.permission.RECORD_AUDIO)!=PackageManager.PERMISSION_GRANTED){
                        requestPermissions(new String[]{Manifest.permission.RECORD_AUDIO},AUDIO);
                    }else consent();
                });
            }catch(Exception invalid){
                wire.close();
                handler.post(()->{if(!disposed.get()&&attempt==generation)idle("二维码已过期或电脑不可达。\n请确认在同一局域网并扫描新码。");});
            }
        },"AirLink Connect").start();
    }
    private void consent(){
        if(link==null||disposed.get())return;
        try{
            Intent pick=getSystemService(MediaProjectionManager.class).createScreenCaptureIntent();
            startActivityForResult(pick,PROJECT);
        }catch(Exception e){idle("此系统不允许启动屏幕共享。");}
    }
    @Override public void onRequestPermissionsResult(int request,String[] permissions,int[] granted){
        super.onRequestPermissionsResult(request,permissions,granted);
        if(request==AUDIO){
            if(link!=null && link.computerOnly && (granted.length==0 ||granted[0]!=PackageManager.PERMISSION_GRANTED)){
                Wire refused=link;link=null;
                new Thread(()->{
                    try{refused.send(Wire.FAILURE,0,new byte[]{5});}catch(Exception ignored){}
                    refused.close();
                },"AirLink Audio Permission").start();
                idle("仅电脑播放需要音频权限。\n可在电脑改选「仅手机播放」后重新扫码。");
            }else consent();
            return;
        }
        if(request==CAMERA && !busy && !running){
            if(checkSelfPermission(Manifest.permission.CAMERA)==PackageManager.PERMISSION_GRANTED){
                scanning=true;if(resumed)startScan();
            }else idle("没有相机权限也可以用系统相机扫码，\n在打开的页面点「打开 AirLink」。");
        }
    }
    @Override protected void onActivityResult(int id,int result,Intent data){
        super.onActivityResult(id,result,data);
        if(id!=PROJECT ||link==null)return;
        if(result!=RESULT_OK||data==null){idle("你已取消屏幕共享。");return;}
        if(!MirrorService.pending.compareAndSet(null,link)){idle("已有正在启动的投屏。");return;}
        Wire current=link;link=null;
        try{
            startForegroundService(new Intent(this,MirrorService.class).setAction(MirrorService.SHARE).putExtra("consent",data));
            MirrorService.status="正在准备画面";
            showRunning();
        }catch(Exception e){
            if(MirrorService.pending.compareAndSet(current,null))closeAsync(current);
            idle("无法在前台启动屏幕共享，请检查系统权限。");
        }
    }
    private void showRunning(){
        releaseScanner();scanning=false;busy=false;running=true;
        showArt(true);heading.setText("正在投屏");
        subtitle.setText("可以返回桌面使用其他应用");
        information.setText(MirrorService.status);
        button(primary,"停止投屏",()->{
            stopService(new Intent(this,MirrorService.class));
            Wire pending=MirrorService.pending.getAndSet(null);
            if(pending!=null)closeAsync(pending);
            information.setText("正在停止共享");
        });
        button(secondary,"测试高帧 · 10 秒",this::motionTest);
    }
    private void motionTest(){
        if(testing||!running)return;
        Display display=stage.getDisplay();
        if(display==null)return;
        Display.Mode best=display.getMode();
        for(Display.Mode mode:display.getSupportedModes()){
            if(mode.getPhysicalWidth()==best.getPhysicalWidth() && mode.getPhysicalHeight()==best.getPhysicalHeight()
                && mode.getRefreshRate()>best.getRefreshRate())best=mode;
        }
        WindowManager.LayoutParams a=getWindow().getAttributes();
        previousMode=a.preferredDisplayModeId;
        testing=true;
        // 仅对自检窗口请求高刷，退出时还原，不修改系统或其他应用的显示设置。
        a.preferredDisplayModeId=best.getModeId();getWindow().setAttributes(a);
        stage.removeAllViews();
        subtitle.setText("对比手机绘制、编码和电脑接收帧率");
        Runnable end=()->{if(!testing)return;endMotion();if(running)showRunning();};
        stage.addView(new MotionView(this,end),new FrameLayout.LayoutParams(-1,-1));
        button(secondary,"结束自检",end);
    }
    private void endMotion(){
        if(!testing)return;
        testing=false;
        WindowManager.LayoutParams a=getWindow().getAttributes();
        a.preferredDisplayModeId=previousMode;
        getWindow().setAttributes(a);
        MirrorService.motionFps=0;
    }
    private void cancelLink(){
        if(link!=null){closeAsync(link);link=null;}
    }
    private static void closeAsync(Wire wire){
        new Thread(()->{try{wire.send(Wire.STOP,0,null);}catch(Exception ignored){}wire.close();},"AirLink Cancel").start();
    }
}
