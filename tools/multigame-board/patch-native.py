"""Inject only into the exact archived native server in a disposable test build."""
import sys
from pathlib import Path
p=Path(sys.argv[1]);out=Path(sys.argv[2]);s=p.read_text(encoding="utf-8-sig")
def replace(old,new):
    global s
    assert s.count(old)==1,old
    s=s.replace(old,new)
replace(" static void Serve(TcpClient c){",Path(__file__).with_name("native-direct.cs").read_text(encoding="utf-8")+"\n static void Serve(TcpClient c){")
replace("   int length=0;\n   string cl=Get(h,\"Content-Length\");","""#if HOJA_MULTIGAME_TEST
   if(path.StartsWith("/api/multigame/",StringComparison.Ordinal)&&req[0]=="POST")write=true;
#endif
   int length=0;
   string cl=Get(h,"Content-Length");""")
replace('   if(coinWrites&&(path=="/api/photos"||path=="/api/photos/pick"||path=="/photo"))','''#if HOJA_MULTIGAME_TEST
   if(path.StartsWith("/api/multigame/",StringComparison.Ordinal)){MultigameDirect(s,path,req[0],site,origin,payload);return;}
#endif
   if(coinWrites&&(path=="/api/photos"||path=="/api/photos/pick"||path=="/photo"))''')
# Guard request body before allocation; route never takes LocalGate.
replace('   byte[] payload=new byte[length];','''#if HOJA_MULTIGAME_TEST
   if(path.StartsWith("/api/multigame/",StringComparison.Ordinal)&&length>65536){Json(s,"400 Bad Request","{\\"error\\":\\"request size\\"}");return;}
#endif
   byte[] payload=new byte[length];''')
out.write_text(s,encoding="utf-8")
print("PASS exact isolated native source patch (test define only)")
