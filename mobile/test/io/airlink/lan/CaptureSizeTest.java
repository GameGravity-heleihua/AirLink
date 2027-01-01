package io.airlink.lan;

public final class CaptureSizeTest {
    private static int runs;
    static void size(int w,int h,int maxW,int maxH,int align,boolean fallback,int expectedW,int expectedH) {
        CaptureSize s=CaptureSize.fit(w,h,maxW,maxH,align,align,fallback);
        if(s.width!=expectedW || s.height!=expectedH || s.width>w || s.height>h)
            throw new AssertionError("实际 "+s.width+"×"+s.height+" 预期 "+expectedW+"×"+expectedH);
        runs++;
    }
    public static void main(String[] args) {
        size(1080,2400,0,0,2,false,1080,2400);
        size(1440,3200,0,0,2,false,1440,3200);
        size(3200,1440,0,0,2,false,3200,1440);
        size(2048,2160,0,0,2,false,2048,2160);
        size(3840,2160,0,0,2,false,3840,2160);
        size(1901,1079,0,0,8,false,1896,1072);
        size(1440,3200,1920,1080,2,false,864,1920);
        size(3200,1440,1280,720,2,false,1280,576);
        size(900,1412,2560,1440,2,false,900,1412);
        size(1080,2400,0,0,2,true,864,1920);
        size(5120,2880,0,0,2,false,4096,2304);
        size(800,1000,0,0,2,false,800,1000);
        System.out.println(runs+" native/fixed/rotation/capture size tests passed");
    }
}
