package io.airlink.lan;

import java.io.ByteArrayInputStream;
import java.io.DataInputStream;
import java.io.IOException;

public final class LiveSettingsTest {
    static Wire.Change parse(byte[] b) throws IOException{
        return Wire.Change.read(new DataInputStream(new ByteArrayInputStream(b)),true);
    }
    public static void main(String[] args)throws Exception{
        byte[] b={0,0,0,49,120,0,0,0,0,0,120,0,32,2};
        Wire.Change v=parse(b);
        if(v.id!=49||v.fields!=120||v.width!=0||v.height!=0||v.fps!=120||v.mbps!=32||v.output!=2)throw new AssertionError();
        try{
            Wire.Change.read(new DataInputStream(new ByteArrayInputStream(b)),false);
            throw new AssertionError("未协商原生档时不可下发零尺寸");
        }catch(IOException expected){}
        byte[] fixed=b.clone();
        fixed[5]=7;fixed[6]=(byte)128;fixed[7]=4;fixed[8]=56;
        Wire.Change f=parse(fixed);
        if(f.width!=1920||f.height!=1080)throw new AssertionError("固定档错误");
        for(int i:new int[]{4,5,7,9,11,13}){
            byte[] invalid=b.clone();
            invalid[i]=(byte)255;
            try{parse(invalid);throw new AssertionError("接受了非法选项");}catch(IOException expected){}
        }
        System.out.println("Live settings packet and 6 invalid inputs passed");
    }
}
