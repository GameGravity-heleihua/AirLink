package io.airlink.lan;

// 用模拟的媒体流覆盖正常退出、断线、用户改音量和系统拒绝等分支。
public final class MediaSilenceTest {
    static final class Device implements MediaSilence.Stream {
        boolean muted,fixed,denied;
        int requests;
        public boolean fixed(){return fixed;}
        public boolean muted(){return muted;}
        public void mute(boolean value){
            requests++;
            if(denied)throw new SecurityException();
            if(!fixed)muted=value;
        }
    }
    private static void check(boolean ok){if(!ok)throw new AssertionError();}
    public static void main(String[] args){
        Device speaker=new Device();
        MediaSilence lease=new MediaSilence(speaker);
        check(lease.begin() && speaker.muted && speaker.requests==1);
        lease.close();
        lease.close();
        check(!speaker.muted && speaker.requests==2 && !lease.begin());

        Device silent=new Device();
        silent.muted=true;
        lease=new MediaSilence(silent);
        check(lease.begin());
        lease.close();
        check(silent.muted && silent.requests==0);

        Device manual=new Device();
        lease=new MediaSilence(manual);
        check(lease.begin());
        manual.muted=false;
        check(!lease.stillMuted());
        manual.muted=true;
        lease.close();
        check(manual.muted && manual.requests==1);

        Device fixed=new Device();
        fixed.fixed=true;
        lease=new MediaSilence(fixed);
        check(!lease.begin() && fixed.requests==0);

        Device forbidden=new Device();
        forbidden.denied=true;
        lease=new MediaSilence(forbidden);
        check(!lease.begin() && !forbidden.muted);
        lease.close();

        Device cancelled=new Device();
        lease=new MediaSilence(cancelled);
        lease.close();
        check(!lease.begin() && cancelled.requests==0);

        Device live=new Device();
        class Output implements PlaybackRoute.Capture{
            boolean running;
            public boolean start(){running=true;return true;}
            public void pause(){running=false;}
        }
        Output out=new Output();
        PlaybackRoute route=new PlaybackRoute(out,new MediaSilence(live));
        check(route.set(1) && out.running && !live.muted);
        check(route.set(2) && out.running && live.muted);
        check(route.set(1) && out.running && !live.muted);
        check(route.set(2) && route.set(0) && !out.running && !live.muted);
        check(route.set(2) && out.running && live.muted);
        live.muted=false;
        check(route.userChanged() && route.current()==1);
        check(route.set(2) && live.muted);
        route.close();
        check(!live.muted && !route.set(2));
        System.out.println("Media restoration and live switching passed");
    }
}
