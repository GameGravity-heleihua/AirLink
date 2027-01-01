package io.airlink.lan;

import java.net.InetAddress;
import java.util.Base64;

// 测试用的加密回环客户端。传输固定数据，既不读取真实声音也不操作真实设备。
public final class AudioLoopback {
    public static void main(String[] args) throws Exception {
        InetAddress loop=InetAddress.getByName("127.0.0.1");
        int port=Integer.parseInt(args[0]);
        Wire.Ticket ticket=new Wire.Ticket(loop,port,"ABCDEFGHIJKLMNOPQRSTUVWXYZ",Base64.getUrlDecoder().decode(args[1]));
        for(int target=0;target<=2;target++){
            try(Wire wire=new Wire(ticket)){
                wire.connect();
                if(wire.audio!=(target!=0)||wire.computerOnly!=(target==2))throw new AssertionError("播放位置协商失败");
                if(target==2 && (wire.width!=0||wire.height!=0||!wire.screenInfo))throw new AssertionError("没有解析原生模式");
                if(target==0 && (wire.screenInfo||wire.width!=3200||wire.height!=1800))throw new AssertionError("旧电脑兼容出错");
                CaptureSize initial=CaptureSize.fit(1080,2400,wire.width,wire.height,2,2,false);
                wire.format(initial.width,initial.height,2,wire.audio,120,1440,3200,1080,2400);
                if(wire.audio){
                    byte[] frame=new byte[1920];
                    for(int i=0;i<frame.length;i++)frame[i]=(byte)(i%127);
                    wire.send(Wire.PCM,12345,frame);
                }
                if(target==1){
                    if(initial.width!=864||initial.height!=1920)throw new AssertionError("固定分辨率缩放错误");
                    wire.announce(true);
                    Thread reader=new Thread(()->{try{wire.awaitEnd();}catch(java.io.IOException ignored){}});
                    reader.setDaemon(true);
                    reader.start();
                    for(int i=0;i<500 && wire.pending.get()==null;i++)Thread.sleep(5);
                    Wire.Change q=wire.pending.get();
                    if(q==null||q.id!=57||q.fields!=Wire.SIZE||q.width!=0||q.height!=0)throw new AssertionError("原生切换指令错误");
                    CaptureSize actual=CaptureSize.fit(1080,2400,q.width,q.height,2,2,false);
                    wire.acknowledge(q,Wire.SIZE);
                    wire.format(actual.width,actual.height,2,true,120,1440,3200,1080,2400);
                }
                if(wire.computerOnly){
                    wire.announce(true);
                    wire.metrics(120,120,120,3,32000,0);
                    wire.awaitEnd();
                    Wire.Change q=wire.pending.get();
                    if(q==null || q.id!=123||q.fps!=90||q.mbps!=48||q.output!=1||q.width!=0||q.height!=0)throw new AssertionError("实时参数解析失败");
                    wire.acknowledge(q,Wire.SOUND|Wire.RATE);
                    wire.send(Wire.LOCAL_AUDIO,0,null);
                }
                wire.send(Wire.STOP,0,null);
            }
        }
    }
}
