package io.airlink.lan;

import java.net.InetAddress;
import java.nio.file.Files;
import java.nio.file.Paths;
import java.util.Arrays;
import java.util.Base64;
import java.util.ArrayList;
import java.util.List;

public final class Loopback {
    public static void main(String[] args)throws Exception{
        String key="ABCDEFGHIJKLMNOPQRSTUVWXYZ";
        String qr="http://192.168.1.17:19771/app#AL1."+key+"."+args[1];
        if(!Wire.Ticket.parse(qr).key.equals(key) || Wire.Ticket.parse(qr.replace("http:","airlink:")).port!=19771)
            throw new AssertionError("票据传递失败");
        for (String bad:new String[]{qr.replace("192.168.1.17","8.8.8.8"),qr.replace("192.168.1.17","localhost"),
                qr.replace("19771","443"),qr.replace("#","?"),qr+"bad",qr.replace("192.","user@192.")}){
            try{Wire.Ticket.parse(bad); throw new AssertionError("错误的地址被接受");}catch(Exception expected){}
        }
        byte[] data=Files.readAllBytes(Paths.get(args[2]));
        List<Integer> starts=new ArrayList<>();
        for(int i=0;i<data.length-6;i++)if(data[i]==0&&data[i+1]==0&&data[i+2]==0&&data[i+3]==1&&data[i+4]==70&&data[i+5]==1)starts.add(i);
        if(starts.size()!=720)throw new AssertionError("测试用的 HEVC 帧数不正确");
        starts.add(data.length);
        byte[] pin=Base64.getUrlDecoder().decode(args[1]);
        InetAddress ip=InetAddress.getByName("127.0.0.1");
        int port=Integer.parseInt(args[0]);
        byte[] rejected=pin.clone();
        rejected[0]^=1;
        try(Wire invalid=new Wire(new Wire.Ticket(ip,port,key,rejected))){
            invalid.connect();
            throw new AssertionError("不同接收端的二维码不能复用");
        }catch(javax.net.ssl.SSLException expected){}
        try(Wire sender=new Wire(new Wire.Ticket(ip,port,key,pin))){
            sender.connect();
            if("1".equals(System.getenv("AIRLINK_TEST_ROTATE"))){
                rotate(sender,Paths.get(args[2]).getParent());
                sender.send(Wire.STOP,0,null);
                return;
            }
            if(sender.width!=2560||sender.height!=1440||sender.fps!=144||sender.codec!=2) throw new AssertionError("桌面档位不匹配");
            sender.format(2560,1440,2,sender.audio,144,3840,2160,3840,2160);
            if(sender.live){
                sender.announce(sender.audio);
                Thread reader=new Thread(()->{
                    try{sender.awaitEnd();}catch(java.io.IOException ignored){}
                });
                reader.setDaemon(true);
                reader.start();
            }
            byte[] silence=new byte[1920];
            long begin=System.nanoTime(),audioTime=0;
            for(int i=0;i<720;i++){
                long pts=i*1000000L/144;
                long delay=begin+pts*1000L-System.nanoTime();
                if(delay>0)Thread.sleep(delay/1000000L,(int)(delay%1000000));
                if(sender.audio)while(audioTime<pts){
                    sender.send(Wire.PCM,audioTime,silence);audioTime+=10000;
                }
                Wire.Change q=sender.pending.getAndSet(null);
                if(q!=null){
                    if(q.id!=1||q.mbps!=32||q.output!=2||q.fields!=(Wire.RATE|Wire.SOUND))
                        throw new AssertionError("投屏中设置指令不匹配");
                    sender.acknowledge(q,q.fields);
                }
                if(i==360)sender.format(2560,1440,2,sender.audio,144,3840,2160,3840,2160);
                if(i%144==0) sender.metrics(144,144,144,4,48000,0);
                sender.send(i%72==0?Wire.KEY:Wire.DELTA,pts,Arrays.copyOfRange(data,starts.get(i),starts.get(i+1)));
            }
            Thread.sleep(180);
            sender.send(Wire.STOP,0,null);
        }
    }
    static void rotate(Wire sender,java.nio.file.Path directory)throws Exception{
        long stamp=0,audioTime=0;
        byte[] silence=new byte[1920];
        for(int turn=0;turn<5;turn++){
            int w=turn%2==0?1200:2670,h=turn%2==0?2670:1200;
            byte[] stream=Files.readAllBytes(directory.resolve(w+"x"+h+".hevc"));
            List<Integer> starts=new ArrayList<>();
            for(int i=0;i<stream.length-6;i++)if(stream[i]==0&&stream[i+1]==0&&stream[i+2]==0&&stream[i+3]==1&&stream[i+4]==70&&stream[i+5]==1)starts.add(i);
            if(starts.size()!=360)throw new AssertionError("横竖屏测试素材不完整");
            starts.add(stream.length);
            if(sender.width!=0||sender.height!=0||!sender.screenInfo)throw new AssertionError("没有启用原生尺寸");
            sender.format(w,h,2,sender.audio,120,w,h,w,h);
            long begin=System.nanoTime();
            int end=7;
            for(int i=14;i<starts.get(1)-6;i++){
                if(stream[i]==0&&stream[i+1]==0&&stream[i+2]==1){
                    int type=(stream[i+3]>>1)&63;
                    if(type<32||type>34){end=stream[i-1]==0?i-1:i;break;}
                }
            }
            if(end>7)sender.send(Wire.CONFIG,0,Arrays.copyOfRange(stream,7,end));
            for(int i=0;i<360;i++){
                long pts=i*1000000L/120;
                long delay=begin+pts*1000L-System.nanoTime();
                if(delay>0)Thread.sleep(delay/1000000L,(int)(delay%1000000));
                if(sender.audio)while(audioTime<stamp+pts){sender.send(Wire.PCM,audioTime,silence);audioTime+=10000;}
                if(i%120==0)sender.metrics(120,120,120,6,32000,120);
                sender.send(i%60==0?Wire.KEY:Wire.DELTA,stamp+pts,Arrays.copyOfRange(stream,i==0?end:starts.get(i),starts.get(i+1)));
            }
            stamp+=3000000;
        }
        Thread.sleep(100);
    }
}
