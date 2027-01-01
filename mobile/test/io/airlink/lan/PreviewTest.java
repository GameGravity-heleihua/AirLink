package io.airlink.lan;

public final class PreviewTest {
    private static void check(boolean condition){if(!condition)throw new AssertionError();}
    public static void main(String[] args){
        for(int sensor:new int[]{0,90,180,270})for(int display:new int[]{0,90,180,270})for(int correction:new int[]{0,90,180,270}){
            PreviewFit fit=new PreviewFit(1280,720,320,320,sensor,display,correction);
            check(((sensor+fit.rotation+360)%360)==(sensor-display+correction+360)%360);
            boolean turn=(fit.rotation%180)!=0;
            float horizontal=turn?fit.height:fit.width;
            float vertical=turn?fit.width:fit.height;
            check(Math.min(horizontal,vertical)>=319.99f);
            check(Math.abs(Math.min(horizontal,vertical)-320)<.01);
            check(Math.abs(Math.max(horizontal,vertical)/Math.min(horizontal,vertical)-16.0/9.0)<.001);
        }
        PreviewFit portraitPreview=new PreviewFit(1280,720,300,300,90,0,0);
        check(portraitPreview.rotation==0&&portraitPreview.width<portraitPreview.height);
        System.out.println("64 preview transforms passed");
    }
}
