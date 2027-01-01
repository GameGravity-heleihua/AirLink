package io.airlink.lan;

// 只有 (0,0) 代表原生。按共享区域计算，不对小窗口放大，也不按机型猜测。
final class CaptureSize {
    final int width,height;
    private CaptureSize(int width,int height){this.width=width;this.height=height;}

    static boolean validLimit(int w,int h,boolean allowNative){
        return (allowNative && w==0 && h==0) ||
            (w>=320 && w<=3200 && h>=240 && h<=1800 && w>=h);
    }
    static CaptureSize fit(int w,int h,int maxLong,int maxShort,int ax,int ay,boolean fallback) {
        if(w<16 || h<16 || w>16384 || h>16384 || !validLimit(maxLong,maxShort,true))
            throw new IllegalArgumentException("无效的采集尺寸");
        if(maxLong==0){maxLong=4096;maxShort=4096;}
        if(fallback){
            maxLong=Math.min(maxLong,1920);
            maxShort=Math.min(maxShort,1080);
        }
        int longSide=Math.max(w,h),shortSide=Math.min(w,h);
        int num=1,den=1;
        if(longSide>maxLong){num=maxLong;den=longSide;}
        if(shortSide*num>maxShort*den){num=maxShort;den=shortSide;}
        ax=Math.max(2,ax);ay=Math.max(2,ay);
        return new CaptureSize((w*num/den)/ax*ax,(h*num/den)/ay*ay);
    }
}
