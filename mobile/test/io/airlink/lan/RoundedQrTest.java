package io.airlink.lan;

import com.google.zxing.BinaryBitmap;
import com.google.zxing.DecodeHintType;
import com.google.zxing.PlanarYUVLuminanceSource;
import com.google.zxing.ReaderException;
import com.google.zxing.common.HybridBinarizer;
import com.google.zxing.qrcode.QRCodeReader;

import java.awt.Color;
import java.awt.Graphics2D;
import java.awt.RenderingHints;
import java.awt.image.BufferedImage;
import java.io.File;
import java.util.Collections;
import javax.imageio.ImageIO;

// 仅供桌面 JDK 回归测试。输入是 Go 界面测试生成的样本，不访问摄像头或真实连接。
public final class RoundedQrTest {
    private static String scan(BufferedImage image) throws ReaderException {
        int w=image.getWidth(),h=image.getHeight();
        byte[] luma=new byte[w*h];
        for(int y=0;y<h;y++) for(int x=0;x<w;x++) {
            int pixel=image.getRGB(x,y);
            int r=(pixel>>>16)&255, g=(pixel>>>8)&255, b=pixel&255;
            luma[y*w+x]=(byte)((r*77+g*150+b*29)>>8);
        }
        PlanarYUVLuminanceSource source=new PlanarYUVLuminanceSource(luma,w,h,0,0,w,h,false);
        return new QRCodeReader().decode(new BinaryBitmap(new HybridBinarizer(source)),
            Collections.singletonMap(DecodeHintType.TRY_HARDER,Boolean.TRUE)).getText();
    }
    private static BufferedImage sample(BufferedImage code,int side,int degrees){
        int w=side+110;
        BufferedImage view=new BufferedImage(w,w,BufferedImage.TYPE_INT_RGB);
        Graphics2D g=view.createGraphics();
        try{
            g.setColor(Color.WHITE);
            g.fillRect(0,0,w,w);
            g.setRenderingHint(RenderingHints.KEY_INTERPOLATION, RenderingHints.VALUE_INTERPOLATION_BICUBIC);
            g.rotate(Math.toRadians(degrees),w/2.0,w/2.0);
            g.drawImage(code,55,55,side,side,null);
        }finally{g.dispose();}
        return view;
    }
    public static void main(String[] args)throws Exception{
        String[] expected={
            "http://192.168.1.2:19771/app#AL1.ABCDEFGHIJKLMNOPQRSTUVWXYZ."+"Q".repeat(43),
            "http://192.168.200.216:42003/#ABCDEFGHIJKLMNOPQRSTUVWXYZ",
            "WIFI:T:ADB;S:studio-qa;P:TEST123456;;"
        };
        int count=0;
        for(int i=0;i<expected.length;i++){
            BufferedImage qr=ImageIO.read(new File(args[0],"matrix-"+i+".png"));
            for(int pixels:new int[]{165,210,265,397}) for(int rotation:new int[]{0,7,-9,90,180,270}){
                try{
                    if(!expected[i].equals(scan(sample(qr,pixels,rotation)))) throw new AssertionError("二维码内容发生变化");
                }catch(ReaderException e){
                    throw new AssertionError("无法识别二维码 "+i+" 尺寸 "+pixels+" 旋转 "+rotation,e);
                }
                count++;
            }
        }
        String[] windows={"direct","direct-compact","direct-wide","direct-dpi","glass-home","glass-small","fast","pair",
            "night-classic","night-glass","night-small","night-dpi"};
        for(String key:windows){
            try{
                String text=scan(ImageIO.read(new File(args[0],key+".png")));
                if (!(key.equals("pair")?text.startsWith("WIFI:T:ADB;"):
                    text.startsWith("http://") && text.contains(key.equals("fast")?"/#":"/app#AL1.")))
                    throw new AssertionError("邀请格式不正确 "+key);
            }catch(ReaderException e){throw new AssertionError("扫码失败 "+key,e);}
        }
        System.out.println("ZXing 识别通过 "+count+" 组缩放与旋转样本和 "+windows.length+" 张完整窗口截图");
    }
}
