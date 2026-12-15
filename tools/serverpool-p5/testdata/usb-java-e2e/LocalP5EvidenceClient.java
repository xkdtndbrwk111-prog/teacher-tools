package kr.hoja.usbsession;

import java.io.*;
import java.net.*;
import java.nio.charset.StandardCharsets;
import java.util.Objects;
import java.util.function.BooleanSupplier;

/** Dedicated local P5 admin transport, not included in the no-network service lab.
 * Call only off the UI thread, from the trusted local P5 process owner.
 * The owner guard must verify that the launched P5 generation is still owned,
 * ready, and the fixed local endpoint is trusted. This client cannot prove
 * process identity by itself. No token provisioning, logging, redirects,
 * arbitrary URL, external connection or fallback.
 */
public final class LocalP5EvidenceClient {
    public enum Operation { ARM, READ, CLEAR }
    public record Reply(int status,String body) {
        public boolean ok(){return status==200;}
    }
    private final String token;
    private final BooleanSupplier ownerStillTrusted;
    public LocalP5EvidenceClient(String localAdminToken,BooleanSupplier ownerStillTrusted) {
        if(localAdminToken==null||!localAdminToken.matches("[a-f0-9]{48}"))
            throw new IllegalArgumentException("invalid local admin credential");
        this.token=localAdminToken;
        this.ownerStillTrusted=Objects.requireNonNull(ownerStillTrusted);
    }
    private void checkOwner() throws IOException {
        if(!ownerStillTrusted.getAsBoolean())throw new IOException("local P5 unavailable");
    }
    public Reply call(Operation op,P5EvidenceReceiver scope) throws IOException {
        Objects.requireNonNull(scope);
        String path=switch(Objects.requireNonNull(op)){
            case ARM -> "/v1/usb-session/arm";
            case READ -> "/v1/usb-session/read";
            case CLEAR -> "/v1/usb-session/clear";
        };
        checkOwner();
        HttpURLConnection c=(HttpURLConnection)new URL("http://127.0.0.1:28780"+path)
            .openConnection(Proxy.NO_PROXY);
        c.setInstanceFollowRedirects(false);
        c.setConnectTimeout(1000);c.setReadTimeout(1000);
        c.setUseCaches(false);
        byte[] body=scope.scopeBody().getBytes(StandardCharsets.UTF_8);
        try{
            c.setRequestMethod("POST");c.setRequestProperty("Authorization","Bearer "+token);
            c.setRequestProperty("Content-Type","application/json");
            c.setRequestProperty("Connection","close");
            c.setDoOutput(true);c.setFixedLengthStreamingMode(body.length);
            checkOwner();
            try(OutputStream out=c.getOutputStream()){out.write(body);}
            int code=c.getResponseCode();
            checkOwner();
            if(code!=200)return new Reply(code,"");
            String type=c.getContentType();
            if(type==null||!type.equalsIgnoreCase("application/json"))throw new IOException("invalid local P5 response");
            try(InputStream in=c.getInputStream();ByteArrayOutputStream out=new ByteArrayOutputStream()){
                byte[] buf=new byte[512];
                for(int n;(n=in.read(buf))!=-1;){
                    if(out.size()+n>2048)throw new IOException("oversized local P5 response");
                    out.write(buf,0,n);
                }
                checkOwner();
                return new Reply(code,out.toString(StandardCharsets.UTF_8));
            }
        }finally{c.disconnect();}
    }
}
