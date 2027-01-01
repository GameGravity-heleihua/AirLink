package io.airlink.lan;

// TextureView 已旋转传感器图像。此处只补偿显示器方向，并等比放大到覆盖扫描框。
final class PreviewFit {
    final float width,height;
    final int rotation;

    PreviewFit(int cameraWidth,int cameraHeight,int viewWidth,int viewHeight,int sensor,int display,int correction){
        rotation=(correction-display+360)%360;
        int x=sensor%180==0?cameraWidth:cameraHeight;
        int y=sensor%180==0?cameraHeight:cameraWidth;
        boolean swap=rotation%180!=0;
        float zoom=Math.max((float)viewWidth/(swap?y:x),(float)viewHeight/(swap?x:y));
        width=x*zoom;
        height=y*zoom;
    }
}
