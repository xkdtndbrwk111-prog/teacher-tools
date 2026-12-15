package kr.hoja.usbsession;

import java.io.BufferedReader;
import java.io.InputStreamReader;
import static kr.hoja.usbsession.UsbSessionController.*;

/** Test driver: real fixed-loopback HTTP, synthetic device signals and clock.
 * Never used by Android APK or production. All credentials are CI-only. */
public final class EvidenceE2EDriver {
    private static final class MockPort implements Port {
        Journal journal=Journal.CLEAN; int on,off;
        public Journal readJournal(){return journal;}
        public boolean markPending(){journal=Journal.PENDING;return true;}
        public boolean requestOn(){on++;return true;}
        public boolean requestOff(){off++;return true;}
        public boolean clearPending(){journal=Journal.CLEAN;return true;}
    }
    public static void main(String[] args)throws Exception{
        if(args.length!=1)throw new IllegalArgumentException("boot required");
        MockPort port=new MockPort();
        UsbSessionController c=new UsbSessionController(port);
        Identity id=new Identity("synthetic-p5","a".repeat(48),"class-1",args[0]);
        c.permission(0,true);c.observe(0,new Usb(false,false,false));
        if(!c.arm(0,id,true,true))throw new AssertionError("core arm");
        c.observe(500,new Usb(true,true,false));
        c.observe(600,new Usb(true,true,true));
        P5EvidenceReceiver gate=new P5EvidenceReceiver(c,id,1);
        LocalP5EvidenceClient client=new LocalP5EvidenceClient("e".repeat(48),()->true);
        var armed=client.call(LocalP5EvidenceClient.Operation.ARM,gate);
        if(!armed.ok()||!gate.armed(610,1,armed.body()))throw new AssertionError("real P5 arm");
        System.out.println("READY");
        BufferedReader in=new BufferedReader(new InputStreamReader(System.in));
        for(String line;(line=in.readLine())!=null;){
            String[] parts=line.split(" ");
            String command=parts[0];long now=Long.parseLong(parts[1]);
            if(command.equals("READ")){
                var ticket=gate.beginRead(now,1);
                if(ticket==null)throw new AssertionError("read ticket");
                long start=System.nanoTime();
                var reply=client.call(LocalP5EvidenceClient.Operation.READ,gate);
                long rtt=Math.max(1,(System.nanoTime()-start+999999)/1000000);
                if(rtt>=1000)throw new AssertionError("local test RTT exceeded one second");
                long finish=now+rtt;
                boolean accepted=false;
                if(reply.ok())accepted=gate.accept(ticket,finish,1,reply.body());
                else gate.cancel(ticket);
                c.tick(finish);
                System.out.println("READ "+reply.status()+" "+accepted+" "+c.phase()+" "+port.off);
            }else if(command.equals("TICK")){
                c.tick(now);
                System.out.println("TICK "+c.phase()+" "+port.off);
            }else if(command.equals("CLEAR")){
                var reply=client.call(LocalP5EvidenceClient.Operation.CLEAR,gate);
                gate.close();
                System.out.println("CLEAR "+reply.status());
                return;
            }else throw new AssertionError("unknown command");
        }
    }
}
