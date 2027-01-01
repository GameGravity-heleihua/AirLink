package io.airlink.lan;

import android.annotation.SuppressLint;
import android.content.Context;
import android.graphics.ImageFormat;
import android.graphics.Matrix;
import android.graphics.RectF;
import android.graphics.SurfaceTexture;
import android.hardware.camera2.*;
import android.media.Image;
import android.media.ImageReader;
import android.os.Handler;
import android.os.HandlerThread;
import android.os.SystemClock;
import android.util.Size;
import android.view.Surface;
import android.view.TextureView;

import com.google.zxing.BinaryBitmap;
import com.google.zxing.DecodeHintType;
import com.google.zxing.PlanarYUVLuminanceSource;
import com.google.zxing.ReaderException;
import com.google.zxing.common.HybridBinarizer;
import com.google.zxing.qrcode.QRCodeReader;

import java.nio.ByteBuffer;
import java.util.Arrays;
import java.util.Collections;
import java.util.List;

// 相机数据只在本机用于识别二维码，收到可用邀请就释放预览与相机。
final class Scanner implements TextureView.SurfaceTextureListener {
    interface Listener {void scanned(Wire.Ticket token);void failure(String reason);}
    private final CameraManager manager;
    private final TextureView preview;
    private final Listener listener;
    private final HandlerThread thread=new HandlerThread("AirLink Camera");
    private final Handler worker;
    private CameraDevice camera;
    private ImageReader frames;
    private Surface surface;
    private long previous;
    private byte[] luma;
    private final QRCodeReader reader=new QRCodeReader();
    private volatile boolean stopped,found;
    private int angle=90;
    private final android.content.SharedPreferences preferences;
    private Size size;

    Scanner(Context context,TextureView preview,Listener listener){
        this.manager=context.getSystemService(CameraManager.class);
        this.preferences=context.getSharedPreferences("camera",Context.MODE_PRIVATE);
        this.preview=preview;
        this.listener=listener;
        thread.start();
        worker=new Handler(thread.getLooper());
        preview.setSurfaceTextureListener(this);
        if(preview.isAvailable())onSurfaceTextureAvailable(preview.getSurfaceTexture(),preview.getWidth(),preview.getHeight());
    }
    public void onSurfaceTextureAvailable(SurfaceTexture src,int w,int h){worker.post(()->open(src));}
    public boolean onSurfaceTextureDestroyed(SurfaceTexture st){stop();return true;}
    public void onSurfaceTextureUpdated(SurfaceTexture st){}
    public void onSurfaceTextureSizeChanged(SurfaceTexture st,int w,int h){fit();}
    void rotate(){
        preferences.edit().putInt("correction",(preferences.getInt("correction",0)+90)%360).apply();
        fit();
    }
    private void fit(){
        if(stopped||size==null||preview.getWidth()<1||preview.getHeight()<1)return;
        float w=preview.getWidth(),h=preview.getHeight();
        int degrees=preview.getDisplay()==null?0:preview.getDisplay().getRotation()*90;
        PreviewFit fit=new PreviewFit(size.getWidth(),size.getHeight(),(int)w,(int)h,
            angle,degrees,preferences.getInt("correction",0));
        Matrix transform=new Matrix();
        RectF display=new RectF(0,0,w,h);
        RectF buffer=new RectF(0,0,fit.width,fit.height);
        buffer.offset(w/2-buffer.centerX(),h/2-buffer.centerY());
        transform.setRectToRect(display,buffer,Matrix.ScaleToFit.FILL);
        transform.postRotate(fit.rotation,w/2,h/2);
        preview.setTransform(transform);
    }
    @SuppressLint("MissingPermission")
    private void open(SurfaceTexture src){
        if (stopped||src==null)return;
        try{
            String id=null;
            for(String s:manager.getCameraIdList()){
                Integer facing=manager.getCameraCharacteristics(s).get(CameraCharacteristics.LENS_FACING);
                if(facing!=null && facing==CameraCharacteristics.LENS_FACING_BACK){id=s;break;}
            }
            if(id==null){error();return;}
            CameraCharacteristics meta=manager.getCameraCharacteristics(id);
            angle=meta.get(CameraCharacteristics.SENSOR_ORIENTATION);
            android.hardware.camera2.params.StreamConfigurationMap map=meta.get(CameraCharacteristics.SCALER_STREAM_CONFIGURATION_MAP);
            List<Size> views=Arrays.asList(map.getOutputSizes(SurfaceTexture.class));
            int best=Integer.MAX_VALUE;
            for(Size s:map.getOutputSizes(ImageFormat.YUV_420_888)){
                if(!views.contains(s)||s.getWidth()>1920||s.getHeight()>1080)continue;
                int cost=Math.abs(s.getWidth()-1280)+Math.abs(s.getHeight()-720);
                if(cost<best){size=s;best=cost;}
            }
            if(size==null){error();return;}
            src.setDefaultBufferSize(size.getWidth(),size.getHeight());
            preview.post(this::fit);
            surface=new Surface(src);
            frames=ImageReader.newInstance(size.getWidth(),size.getHeight(),ImageFormat.YUV_420_888,3);
            frames.setOnImageAvailableListener(this::frame,worker);
            manager.openCamera(id,new CameraDevice.StateCallback(){
                public void onOpened(CameraDevice device){
                    if(stopped){device.close();return;}
                    camera=device;
                    try{
                        List<Surface> targets=Arrays.asList(surface,frames.getSurface());
                        CaptureRequest.Builder request=device.createCaptureRequest(CameraDevice.TEMPLATE_PREVIEW);
                        for(Surface s:targets)request.addTarget(s);
                        int[] modes=meta.get(CameraCharacteristics.CONTROL_AF_AVAILABLE_MODES);
                        if(modes!=null) for(int mode:modes)if(mode==CaptureRequest.CONTROL_AF_MODE_CONTINUOUS_PICTURE){
                            request.set(CaptureRequest.CONTROL_AF_MODE,mode);break;
                        }
                        device.createCaptureSession(targets,new CameraCaptureSession.StateCallback(){
                            public void onConfigured(CameraCaptureSession session){
                                if(stopped){session.close();return;}
                                try{session.setRepeatingRequest(request.build(),null,worker);}catch(Exception e){error();}
                            }
                            public void onConfigureFailed(CameraCaptureSession session){error();}
                        },worker);
                    }catch(Exception e){error();}
                }
                public void onDisconnected(CameraDevice d){d.close();error();}
                public void onError(CameraDevice d,int code){d.close();error();}
            },worker);
        }catch(Exception e){error();}
    }
    private void frame(ImageReader stream){
        if(stopped||found)return;
        try(Image image=stream.acquireLatestImage()){
            if(image==null || SystemClock.elapsedRealtime()-previous<110)return;
            previous=SystemClock.elapsedRealtime();
            int width=image.getWidth(),height=image.getHeight();
            Image.Plane y=image.getPlanes()[0];
            ByteBuffer data=y.getBuffer();
            if(luma==null||luma.length!=width*height)luma=new byte[width*height];
            int base=data.position(),row=y.getRowStride(),stride=y.getPixelStride();
            for(int j=0;j<height;j++){
                if(stride==1){data.position(base+j*row);data.get(luma,j*width,width);}
                else for(int i=0;i<width;i++)luma[j*width+i]=data.get(base+j*row+i*stride);
            }
            PlanarYUVLuminanceSource src=new PlanarYUVLuminanceSource(luma,width,height,0,0,width,height,false);
            String text=reader.decode(new BinaryBitmap(new HybridBinarizer(src)),Collections.singletonMap(DecodeHintType.TRY_HARDER,Boolean.TRUE)).getText();
            Wire.Ticket ticket=Wire.Ticket.parse(text);
            found=true;
            preview.post(()->{if(!stopped)listener.scanned(ticket);});
        }catch(ReaderException ignored){
        }catch(Exception ignored){
        }finally{reader.reset();}
    }
    private void error(){
        if(!stopped) preview.post(()->{if(!stopped) listener.failure("相机暂不可用，可使用系统相机扫码，再点「打开 AirLink」。");});
    }
    void stop(){
        if(stopped)return;
        stopped=true;
        if(preview.getSurfaceTextureListener()==this)preview.setSurfaceTextureListener(null);
        worker.post(()->{
            if(camera!=null)camera.close();
            if(frames!=null)frames.close();
            if(surface!=null)surface.release();
            thread.quitSafely();
        });
    }
}
