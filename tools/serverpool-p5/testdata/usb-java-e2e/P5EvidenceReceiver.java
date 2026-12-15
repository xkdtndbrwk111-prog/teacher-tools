package kr.hoja.usbsession;

import java.util.*;
import java.util.regex.Pattern;
import static kr.hoja.usbsession.UsbSessionController.*;

/** Local-only P5 response gate. Created only by the future private supervisor
 * after verifying its owned P5 process and approved pairing. No UI/Intent,
 * public endpoint or network operations here. Single service thread only. */
public final class P5EvidenceReceiver {
    private static final long FRESH_MS=8_000;
    private static final String SOURCE="authenticated-usb-loopback";
    private static final Set<String> KEYS=Set.of("attempt","boardId","classId","p5Boot","epoch","sequence","ageMs","source");
    private static final Pattern FIELD=Pattern.compile("[ \\t\\r\\n]*\"([A-Za-z][A-Za-z0-9]*)\"[ \\t\\r\\n]*:[ \\t\\r\\n]*(\"[A-Za-z0-9_-]+\"|0|[1-9][0-9]{0,18})[ \\t\\r\\n]*");
    private final UsbSessionController core;
    private final UUID attempt;
    private final Identity identity;
    private final long ownerGeneration;
    private long sequence,epoch,serial;
    private Ticket pending;
    private boolean armed,closed;
    public record Ticket(long serial,long startedAt) {}

    public P5EvidenceReceiver(UsbSessionController core,Identity approved,long generation) {
        this.core=Objects.requireNonNull(core);
        this.identity=Objects.requireNonNull(approved);
        this.attempt=Objects.requireNonNull(core.attempt());
        if(generation<=0 || core.phase()!=Phase.WAIT_BOARD ||
            !approved.board().matches("[a-f0-9]{48}") ||
            !approved.boot().matches("[a-f0-9]{48}") ||
            !approved.classroom().matches("[A-Za-z0-9_-]{1,80}"))
            throw new IllegalArgumentException("invalid local scope");
        this.ownerGeneration=generation;
    }
    public String scopeBody() {
        return "{\"attempt\":\""+attempt+"\",\"boardId\":\""+identity.board()
            +"\",\"classId\":\""+identity.classroom()+"\",\"p5Boot\":\""+identity.boot()+"\"}";
    }
    private boolean current(long now,long generation) {
        core.tick(now);
        return !closed && generation==ownerGeneration && attempt.equals(core.attempt())
            && (core.phase()==Phase.WAIT_BOARD || core.phase()==Phase.ACTIVE);
    }
    // Caller must obtain HTTP 200 with exact success body from its verified
    // private P5 admin client. Acknowledgement is not board authentication.
    public boolean armed(long now,long generation,String body) {
        if(armed||!current(now,generation)||body==null||!body.strip().equals("{\"ok\":true}")) return false;
        armed=true;
        return true;
    }
    public Ticket beginRead(long now,long generation) {
        if(!armed||!current(now,generation)||pending!=null||serial==Long.MAX_VALUE)return null;
        pending=new Ticket(++serial,now);
        return pending;
    }
    public void cancel(Ticket ticket) {
        if(pending!=null && pending==ticket) pending=null;
    }
    public void close(){closed=true;pending=null;}
    public boolean accept(Ticket ticket,long now,long generation,String json) {
        if(ticket==null||ticket!=pending)return false;
        pending=null;
        if(!current(now,generation)||now<ticket.startedAt()||now-ticket.startedAt()>=FRESH_MS)return false;
        Map<String,String> fields=parse(json);
        if(fields==null)return false;
        if(!quoted(fields,"attempt",attempt.toString())||
           !quoted(fields,"boardId",identity.board())||
           !quoted(fields,"classId",identity.classroom())||
           !quoted(fields,"p5Boot",identity.boot())||
           !quoted(fields,"source",SOURCE))return false;
        long e=number(fields,"epoch"),s=number(fields,"sequence"),age=number(fields,"ageMs");
        if(e<=0||s<=sequence||age<0||age>=FRESH_MS)return false;
        // Full round-trip overestimates response age. Add one ms for Go's
        // duration truncation. Re-reading the same sequence cannot renew.
        long bound=age+(now-ticket.startedAt())+1;
        if(bound>=FRESH_MS)return false;
        if(epoch!=0 && epoch!=e) {
            close();core.boardRejected(now,attempt);return false;
        }
        if(!core.boardProof(now,new Proof(attempt,s,identity,Source.AUTHENTICATED_USB_LOOPBACK),bound))return false;
        epoch=e;sequence=s;
        return true;
    }
    private static boolean quoted(Map<String,String> fields,String key,String expected){
        return ("\""+expected+"\"").equals(fields.get(key));
    }
    private static long number(Map<String,String> fields,String key){
        try{return Long.parseLong(fields.get(key));}catch(NumberFormatException e){return -1;}
    }
    // P5's exact contract uses only ASCII identifier strings and integers.
    // Reject duplicates, unknown fields, escaping, float/coerced values,
    // trailing data, or oversized replies instead of guessing their meaning.
    private static Map<String,String> parse(String raw){
        if(raw==null||raw.length()>2048)return null;
        String body=raw.replaceAll("^[ \\t\\r\\n]+|[ \\t\\r\\n]+$","");
        if(!body.startsWith("{")||!body.endsWith("}"))return null;
        String[] parts=body.substring(1,body.length()-1).split(",",-1);
        if(parts.length!=KEYS.size())return null;
        Map<String,String> result=new HashMap<>();
        for(String part:parts){
            var m=FIELD.matcher(part);
            if(!m.matches()||!KEYS.contains(m.group(1))||result.putIfAbsent(m.group(1),m.group(2))!=null)return null;
        }
        return result;
    }
}
