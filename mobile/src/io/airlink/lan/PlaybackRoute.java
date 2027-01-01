package io.airlink.lan;

// 同一轮共享只使用用户最初授权的应用声音。停止传声后暂停 AudioRecord，
// 恢复时仍使用原录音对象，不申请新的输入源。
final class PlaybackRoute implements AutoCloseable {
    interface Capture {
        boolean start();
        void pause();
    }
    private final Capture capture;
    private final MediaSilence media;
    private volatile int current;
    private boolean closed;
    private volatile long epoch;

    PlaybackRoute(Capture capture,MediaSilence media){
        this.capture=capture;
        this.media=media;
    }
    int current(){return current;}
    long epoch(){return epoch;}
    synchronized boolean set(int output){
        if(closed || output<0 || output>2)return false;
        if(output==current)return true;
        try{
            if(current==0 && output!=0 && !capture.start())return false;
            if(output==2 && !media.begin()){
                if(current==0)capture.pause();
                return false;
            }
            if(current==2 && !media.release())return false;
            int old=current;
            current=output;
            if(output==0||old==0)epoch++;
            if(output==0)capture.pause();
            return true;
        }catch(RuntimeException unavailable){return false;}
    }
    synchronized boolean userChanged(){
        if(!closed && current==2 && !media.stillMuted()){
            current=1;
            return true;
        }
        return false;
    }
    @Override public synchronized void close(){
        closed=true;
        media.close();
    }
}
