package io.airlink.lan;

// 只接管本次投屏主动设置的媒体静音，保持系统的原音量和用户手动调整。
final class MediaSilence implements AutoCloseable {
    interface Stream {
        boolean muted();
        boolean fixed();
        void mute(boolean value);
    }
    private final Stream stream;
    private boolean changed, closed;

    MediaSilence(Stream stream){this.stream=stream;}

    synchronized boolean begin(){
        if(closed)return false;
        try{
            if(stream.muted())return true;
            if(stream.fixed())return false;
            changed=true;
            stream.mute(true);
            if(stream.muted())return true;
        }catch(RuntimeException ignored){}
        release();
        return false;
    }

    synchronized boolean stillMuted(){
        if(closed)return false;
        try{
            if(stream.muted())return true;
            // 一旦用户自己解除静音，结束时也不覆盖后续的音量选择。
            changed=false;
            return false;
        }catch(RuntimeException ignored){return false;}
    }

    @Override public synchronized void close(){
        closed=true;
        release();
    }

    synchronized boolean release(){
        if(!changed)return true;
        try{
            if(stream.muted())stream.mute(false);
            if(stream.muted())return false;
            changed=false;
            return true;
        }catch(RuntimeException ignored){
            // 服务退出时还有一次释放机会。
            return false;
        }
    }
}
