package io.airlink.lan;

import android.content.Context;
import android.graphics.*;
import android.os.Build;
import android.os.SystemClock;
import android.view.View;

// 十秒高刷自检。用每次真正绘制的回调计数，不根据目标刷新率推算结果。
final class MotionView extends View {
    private final Paint line=new Paint(Paint.ANTI_ALIAS_FLAG);
    private final Runnable complete;
    private long start,mark;
    private int samples;
    private boolean finished;
    MotionView(Context ctx,Runnable end){
        super(ctx);complete=end;
        setKeepScreenOn(true);
        if(Build.VERSION.SDK_INT>=35)setRequestedFrameRate(View.REQUESTED_FRAME_RATE_CATEGORY_HIGH);
        line.setTextAlign(Paint.Align.CENTER);
        line.setStrokeCap(Paint.Cap.ROUND);
        line.setTypeface(Typeface.create("sans-serif-medium",Typeface.NORMAL));
    }
    @Override protected void onDraw(Canvas c){
        long now=SystemClock.elapsedRealtimeNanos();
        if(start==0)start=mark=now;
        double dt=(now-start)*1e-9;
        if(now-mark>=500000000L){
            MirrorService.motionFps=(int)Math.round(samples*1e9/(now-mark));
            samples=0;mark=now;
        }
        samples++;
        float size=getWidth(),x=size*.5f,y=getHeight()*.5f;
        for(int i=0;i<120;i++){
            double a=2*Math.PI*i/120,tail=(dt*0.75-i/120.0+20)%1;
            float ca=(float)Math.sin(a),sa=-(float)Math.cos(a);
            float length=i%10==0?.052f:.024f;
            line.setStrokeWidth(size*.0075f);
            line.setColor(tail<.18?Color.argb(255,128+(int)(tail*496),255,225):0x60ffffff);
            c.drawLine(x+ca*size*.39f,y+sa*size*.39f,x+ca*size*(.39f-length),y+sa*size*(.39f-length),line);
        }
        c.drawCircle(x+(float)Math.sin(dt*4.71239)*size*.29f,y-(float)Math.cos(dt*4.71239)*size*.29f,size*.018f,line);
        line.setColor(Color.WHITE);line.setTextSize(size*.16f);
        c.drawText(MirrorService.motionFps>0?Integer.toString(MirrorService.motionFps):"…",x,y+size*.02f,line);
        line.setTextSize(size*.045f);
        c.drawText("手机绘制 fps   ·   "+Math.max(0,10-(int)dt)+" s",x,y+size*.12f,line);
        if(dt<10)postInvalidateOnAnimation();
        else if(!finished){finished=true;post(complete);}
    }
    @Override protected void onDetachedFromWindow(){MirrorService.motionFps=0;super.onDetachedFromWindow();}
}
