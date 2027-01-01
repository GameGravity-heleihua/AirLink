package io.airlink.lan;

import java.io.Closeable;
import java.io.DataInputStream;
import java.io.DataOutputStream;
import java.io.IOException;
import java.net.InetAddress;
import java.net.InetSocketAddress;
import java.net.Socket;
import java.net.URI;
import java.nio.charset.StandardCharsets;
import java.security.MessageDigest;
import java.security.cert.CertificateException;
import java.security.cert.X509Certificate;
import java.util.Base64;
import javax.net.ssl.SSLContext;
import javax.net.ssl.SSLSocket;
import javax.net.ssl.X509TrustManager;

// 协议实现不依赖安卓框架，便于在电脑上用相同 Java 代码跑跨端测试。
final class Wire implements Closeable {
    static final int FORMAT=1, CONFIG=2, KEY=3, DELTA=4, PCM=5, PING=6, STOP=7, FAILURE=8, METRICS=9, LOCAL_AUDIO=10;
    static final class Ticket {
        final InetAddress host;
        final int port;
        final String key;
        final byte[] pin;
        Ticket(InetAddress host,int port,String key,byte[] pin){
            this.host=host;this.port=port;this.key=key;this.pin=pin;
        }
        static Ticket parse(String text) throws Exception {
            if (text==null || text.length()>210) throw new IOException();
            URI u=new URI(text);
            String fragment=u.getRawFragment();
            if (!("http".equals(u.getScheme()) || "airlink".equals(u.getScheme())) ||
                !"/app".equals(u.getRawPath()) || u.getRawQuery()!=null || u.getRawUserInfo()!=null ||
                u.getHost()==null || u.getPort()<1024 || u.getPort()>65535 ||
                fragment==null || !fragment.matches("AL1\\.[A-Z2-7]{26}\\.[A-Za-z0-9_-]{43}")) throw new IOException();
            String[] parts=u.getHost().split("\\.",-1);
            if (parts.length!=4) throw new IOException();
            byte[] ipv4=new byte[4];
            for (int i=0;i<4;i++){
                if (!parts[i].matches("0|[1-9][0-9]{0,2}") || Integer.parseInt(parts[i])>255) throw new IOException();
                ipv4[i]=(byte)Integer.parseInt(parts[i]);
            }
            InetAddress address=InetAddress.getByAddress(ipv4);
            if (!address.isSiteLocalAddress()) throw new IOException();
            return new Ticket(address,u.getPort(),fragment.substring(4,30),Base64.getUrlDecoder().decode(fragment.substring(31)));
        }
    }
    final Ticket ticket;
    final Socket raw = new Socket();
    private SSLSocket tls;
    private DataOutputStream out;
    int width,height,fps,mbps,codec,buffer;
    boolean audio, computerOnly, ready, telemetry, live, screenInfo;
    static final int RATE=8, SOUND=16, SIZE=32, FRAMES=64, MOBILE=RATE|SOUND|SIZE|FRAMES;
    static final int CAPABILITIES=11, APPLIED=12;
    final java.util.concurrent.atomic.AtomicReference<Change> pending=new java.util.concurrent.atomic.AtomicReference<>();

    static final class Change {
        int id,fields,width,height,fps,mbps,output;
        static Change read(DataInputStream in,boolean allowNative)throws IOException{
            Change q=new Change();
            q.id=in.readInt();q.fields=in.readUnsignedByte();
            q.width=in.readUnsignedShort();q.height=in.readUnsignedShort();
            q.fps=in.readUnsignedShort();q.mbps=in.readUnsignedShort();q.output=in.readUnsignedByte();
            if(q.fields==0 || (q.fields & ~MOBILE)!=0 || q.output>2 ||
                !CaptureSize.validLimit(q.width,q.height,allowNative) || q.fps<1 || q.fps>144 || q.mbps<1 || q.mbps>80)throw new IOException();
            return q;
        }
    }

    Wire(Ticket t){ticket=t;}
    void connect() throws Exception {
        raw.connect(new InetSocketAddress(ticket.host,ticket.port),4500);
        raw.setTcpNoDelay(true);
        raw.setSendBufferSize(256*1024);
        raw.setSoTimeout(6500);
        SSLContext context=SSLContext.getInstance("TLS");
        context.init(null,new X509TrustManager[]{new X509TrustManager(){
            public X509Certificate[] getAcceptedIssuers(){ return new X509Certificate[0]; }
            public void checkClientTrusted(X509Certificate[] chain,String algorithm)throws CertificateException{ throw new CertificateException(); }
            public void checkServerTrusted(X509Certificate[] chain,String algorithm)throws CertificateException{
                if (chain==null || chain.length!=1) throw new CertificateException();
                chain[0].checkValidity();
                try{
                    byte[] hash=MessageDigest.getInstance("SHA-256").digest(chain[0].getEncoded());
                    if (!MessageDigest.isEqual(hash,ticket.pin)) throw new CertificateException();
                }catch (java.security.NoSuchAlgorithmException e){throw new CertificateException(e);}
            }
        }},null);
        tls=(SSLSocket)context.getSocketFactory().createSocket(raw,ticket.host.getHostAddress(),ticket.port,true);
        tls.setEnabledProtocols(new String[]{"TLSv1.3"});
        tls.setSoTimeout(6500);
        tls.startHandshake();
        out=new DataOutputStream(new java.io.BufferedOutputStream(tls.getOutputStream(),16384));
        out.write(("AL01"+ticket.key).getBytes(StandardCharsets.US_ASCII));
        out.flush();
        DataInputStream in=new DataInputStream(tls.getInputStream());
        if (in.readInt()!=0x4f4b4159)throw new IOException();
        width=in.readUnsignedShort();height=in.readUnsignedShort();
        fps=in.readUnsignedShort();mbps=in.readUnsignedShort();
        codec=in.readUnsignedByte();
        int output=in.readUnsignedByte();
        if(output>2)throw new IOException();
        audio=output!=0;
        computerOnly=output==2;
        buffer=in.readUnsignedShort();
        telemetry=(buffer&0x8000)!=0;
        live=(buffer&0x4000)!=0;
        screenInfo=(buffer&0x2000)!=0;
        boolean nativeSize=screenInfo && (buffer&0x1000)!=0;
        buffer&=0x0fff;
        if (!CaptureSize.validLimit(width,height,false) || fps<1 || fps>144 ||
                mbps<1 || mbps>80 || (codec!=1 && codec!=2)) throw new IOException();
        if(nativeSize){width=0;height=0;}
        tls.setSoTimeout(0);
    }
    void metrics(int physical,int virtualHz,int fps,int writeMs,int rate,int motion)throws IOException{
        if(!telemetry)return;
        java.nio.ByteBuffer b=java.nio.ByteBuffer.allocate(12);
        for(int v:new int[]{physical,virtualHz,fps,writeMs,rate,motion}){
            b.putShort((short)Math.max(0,Math.min(65535,v)));
        }
        send(METRICS,0,b.array());
    }
    // 旧电脑只收原有八字节。新电脑同时获知屏幕、共享源与视频尺寸。
    void format(int w,int h,int codec,boolean sound,int fps,int panelW,int panelH,int captureW,int captureH)throws IOException{
        java.nio.ByteBuffer record=java.nio.ByteBuffer.allocate(screenInfo?16:8);
        record.putShort((short)w).putShort((short)h).put((byte)codec)
            .put((byte)(sound?(computerOnly?2:1):0)).putShort((short)fps);
        if(screenInfo)record.putShort((short)panelW).putShort((short)panelH)
            .putShort((short)captureW).putShort((short)captureH);
        send(FORMAT,0,record.array());
        if(!ready){
            // 等电脑窗口接好本机解码管线后再开始采集，避免初始化期间堆积旧画面。
            tls.setSoTimeout(10000);
            if(tls.getInputStream().read()!=1)throw new IOException();
            // 独占模式接收每秒一次的回执。网络无响应时也能及时释放本机媒体静音。
            tls.setSoTimeout(computerOnly||live?8500:0);
            ready=true;
        }
    }
    // 同一时刻只写一个访问单元。对小帧合并帧头与负载，大帧使用 TLS 自身的分段。
    private final byte[] header=new byte[13];
    synchronized void send(int kind,long pts,byte[] payload)throws IOException{
        if(out==null || raw.isClosed())throw new IOException();
        int length=payload==null?0:payload.length;
        if(length>8*1024*1024)throw new IOException();
        header[0]=(byte)kind;
        for(int i=0;i<4;i++)header[4-i]=(byte)(length>>>(8*i));
        for(int i=0;i<8;i++)header[12-i]=(byte)(pts>>>(8*i));
        out.write(header);
        if(length>0)out.write(payload);
        out.flush();
    }
    void announce(boolean audioReady)throws IOException{
        if(live)send(CAPABILITIES,0,new byte[]{(byte)(audioReady?MOBILE:MOBILE&~SOUND)});
    }
    void acknowledge(Change q,int changed)throws IOException{
        send(APPLIED,0,java.nio.ByteBuffer.allocate(5).putInt(q.id).put((byte)(q.fields&changed)).array());
    }
    void awaitEnd()throws IOException{
        DataInputStream in=new DataInputStream(tls.getInputStream());
        while(true){
            int type=in.read();
            if(type==2 && (computerOnly||live))continue;
            if(type!=3 || !live)return;
            Change q=Change.read(in,screenInfo);
            if(!pending.compareAndSet(null,q))acknowledge(q,0);
        }
    }
    public void close(){
        try{raw.close();}catch(Exception ignored){}
        if(tls!=null)try{tls.close();}catch(Exception ignored){}
    }
}
