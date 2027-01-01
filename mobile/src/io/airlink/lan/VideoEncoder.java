package io.airlink.lan;

import android.media.MediaCodec;
import android.media.MediaCodecInfo;
import android.media.MediaCodecList;
import android.media.MediaFormat;
import android.os.Bundle;
import android.os.SystemClock;
import android.view.Surface;
import java.io.ByteArrayOutputStream;
import java.io.Closeable;
import java.io.IOException;
import java.nio.ByteBuffer;

// 使用 Surface 直连屏幕采集和手机硬件编码器，不在 Java 层复制原始屏幕像素。
final class VideoEncoder implements Closeable {
    MediaCodec encoder;
    Surface surface;
    int width,height,codec,fps,rate,maxRate,maxWriteMs;
    private long lastAdapt;
    private int pressure;
    private final MediaCodec.BufferInfo info=new MediaCodec.BufferInfo();
    private boolean configuration;
    private long lastPts;

    static VideoEncoder create(Wire link,int sourceWidth,int sourceHeight,int keepCodec) throws IOException {
        return create(link.width,link.height,link.fps,link.mbps,link.codec,sourceWidth,sourceHeight,keepCodec,false);
    }
    static VideoEncoder prepare(Wire.Change q, int w, int h, int codec)throws IOException {
        // 热切换时保留正在工作的编码器，不能创建备用实例就保留原画面。
        return create(q.width,q.height,q.fps,q.mbps,codec,w,h,codec,true);
    }
    private static VideoEncoder create(int widthLimit,int heightLimit,int frameLimit,int mbps,int preferred,int sourceWidth,int sourceHeight,int keepCodec,boolean live)throws IOException{
        int[] codecs=keepCodec!=0?new int[]{keepCodec}:(preferred==2?new int[]{2,1}:new int[]{1});
        for(int kind:codecs){
            String mime=kind==2?MediaFormat.MIMETYPE_VIDEO_HEVC:MediaFormat.MIMETYPE_VIDEO_AVC;
            for(int attempt=0;attempt<(live?1:3);attempt++){
                for(MediaCodecInfo impl:new MediaCodecList(MediaCodecList.REGULAR_CODECS).getCodecInfos()){
                    if(!impl.isEncoder() || !impl.isHardwareAccelerated())continue;
                    MediaCodecInfo.CodecCapabilities caps;
                    try{caps=impl.getCapabilitiesForType(mime);}catch(IllegalArgumentException unsupported){continue;}
                    VideoEncoder result=new VideoEncoder();
                    try{
                        MediaCodecInfo.VideoCapabilities vc=caps.getVideoCapabilities();
                        CaptureSize size=CaptureSize.fit(sourceWidth,sourceHeight,widthLimit,heightLimit,
                            vc.getWidthAlignment(),vc.getHeightAlignment(),attempt==2);
                        int w=size.width,h=size.height;
                        if(w<16||h<16||!vc.isSizeSupported(w,h))continue;
                        int fps=Math.max(1,Math.min(frameLimit,(int)Math.floor(vc.getSupportedFrameRatesFor(w,h).getUpper())));
                        if(attempt>0)fps=Math.min(fps,60);
                        int rate=vc.getBitrateRange().clamp((attempt==2?Math.min(14,mbps):mbps)*1000000);
                        MediaFormat fmt=MediaFormat.createVideoFormat(mime,w,h);
                        fmt.setInteger(MediaFormat.KEY_COLOR_FORMAT,MediaCodecInfo.CodecCapabilities.COLOR_FormatSurface);
                        fmt.setInteger(MediaFormat.KEY_BIT_RATE,rate);
                        fmt.setInteger(MediaFormat.KEY_FRAME_RATE,fps);
                        fmt.setInteger(MediaFormat.KEY_I_FRAME_INTERVAL,1);
                        if(attempt==0){
                            fmt.setInteger(MediaFormat.KEY_MAX_B_FRAMES,0);
                            fmt.setInteger(MediaFormat.KEY_PRIORITY,0);
                            fmt.setInteger(MediaFormat.KEY_OPERATING_RATE,fps);
                            fmt.setFloat(MediaFormat.KEY_MAX_FPS_TO_ENCODER,(float)fps);
                            fmt.setLong(MediaFormat.KEY_REPEAT_PREVIOUS_FRAME_AFTER,500000L);
                            if(caps.getEncoderCapabilities().isBitrateModeSupported(MediaCodecInfo.EncoderCapabilities.BITRATE_MODE_CBR))
                                fmt.setInteger(MediaFormat.KEY_BITRATE_MODE,MediaCodecInfo.EncoderCapabilities.BITRATE_MODE_CBR);
                        }
                        result.encoder=MediaCodec.createByCodecName(impl.getName());
                        result.encoder.configure(fmt,null,null,MediaCodec.CONFIGURE_FLAG_ENCODE);
                        result.surface=result.encoder.createInputSurface();
                        if (android.os.Build.VERSION.SDK_INT>=30){
                            try{
                                result.surface.setFrameRate((float)fps,Surface.FRAME_RATE_COMPATIBILITY_DEFAULT);
                            }catch(RuntimeException unsupportedHint){/* 仍可使用系统的实际刷新率。 */}
                        }
                        result.encoder.start();
                        result.width=w;result.height=h;result.codec=kind;result.fps=fps;
                        result.rate=result.maxRate=rate;
                        result.lastAdapt=SystemClock.elapsedRealtime();
                        return result;
                    }catch(Exception unsupported){result.close();}
                }
            }
        }
        throw new IOException("无法启动手机硬件编码器");
    }
    boolean changeRate(int mbps){
        int next=mbps*1000000;
        Bundle change=new Bundle();
        change.putInt(MediaCodec.PARAMETER_KEY_VIDEO_BITRATE,next);
        try{
            encoder.setParameters(change);
            maxRate=rate=next;
            pressure=0;
            lastAdapt=SystemClock.elapsedRealtime();
            return true;
        }catch(RuntimeException unsupported){return false;}
    }
    private static byte[] copy(ByteBuffer b){
        ByteBuffer src=b.duplicate();
        byte[] data=new byte[src.remaining()];src.get(data);return data;
    }
    boolean pump(Wire link)throws IOException{
        int idx=encoder.dequeueOutputBuffer(info,12000);
        if(idx==MediaCodec.INFO_OUTPUT_FORMAT_CHANGED){
            MediaFormat fmt=encoder.getOutputFormat();
            ByteArrayOutputStream hdr=new ByteArrayOutputStream();
            for(int i=0;i<3;i++){
                String k="csd-"+i;
                if(fmt.containsKey(k))hdr.write(copy(fmt.getByteBuffer(k)));
            }
            if(hdr.size()>0){link.send(Wire.CONFIG,0,hdr.toByteArray());configuration=true;}
            return false;
        }
        if(idx<0)return false;
        byte[] packet;
        try{
            if(info.size<=0)return false;
            ByteBuffer src=encoder.getOutputBuffer(idx);
            if(src==null)return false;
            src.position(info.offset);src.limit(info.offset+info.size);
            packet=copy(src);
        }finally{encoder.releaseOutputBuffer(idx,false);}
        if((info.flags&MediaCodec.BUFFER_FLAG_CODEC_CONFIG)!=0){
            if(!configuration){link.send(Wire.CONFIG,0,packet);configuration=true;}
            return false;
        }
        boolean key=(info.flags&MediaCodec.BUFFER_FLAG_KEY_FRAME)!=0;
        long stamp=Math.max(lastPts+1,info.presentationTimeUs);
        lastPts=stamp;
        long begin=SystemClock.elapsedRealtime();
        link.send(key?Wire.KEY:Wire.DELTA,stamp,packet);
        adapt(begin,key);
        return true;
    }
    // 连续遇到发送阻塞时降低码率，通畅后渐进恢复，不缓存旧画面。
    private void adapt(long start,boolean key){
        long now=SystemClock.elapsedRealtime();
        maxWriteMs=Math.max(maxWriteMs,(int)(now-start));
        if(now-start>(key?65:Math.max(16,1800/fps)))pressure++;
        if(now-lastAdapt<1800)return;
        int next=rate;
        if (pressure>=4)next=Math.max(Math.min(6000000,maxRate),rate*3/4);
        else if(pressure==0 && rate<maxRate)next=Math.min(maxRate,rate+2000000);
        if(next!=rate){
            Bundle change=new Bundle();change.putInt(MediaCodec.PARAMETER_KEY_VIDEO_BITRATE,next);
            try{encoder.setParameters(change);rate=next;}catch(IllegalArgumentException|IllegalStateException ignored){}
        }
        pressure=0;lastAdapt=now;
    }
    public void close(){
        if(encoder!=null){
            try{encoder.stop();}catch(Exception ignored){}
            try{encoder.release();}catch(Exception ignored){}
            encoder=null;
        }
        if(surface!=null){surface.release();surface=null;}
    }
}
