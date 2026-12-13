"""Bundle the existing offline QR vendor, retaining the original licenses.
No downloads, external service, or runtime import.
"""
from pathlib import Path
import re
def bundle(repo):
    folder=repo/"classroom/host/qr-vendor"
    names=["QRMode","QRErrorCorrectLevel","QRMaskPattern","QRMath","QRPolynomial","QRRSBlock","QRBitBuffer","QR8bitByte","QRUtil","index"]
    parts=["(function(root){'use strict';const mods=Object.create(null);"]
    for n in ("NOTICE.txt","LICENSE-APACHE-2.0.txt"):
        notice=(folder/n).read_text(encoding="utf-8").replace("*/","* /")
        parts.append("/*\n"+notice+"\n*/")
    done=set()
    for name in names:
        body=(folder/(name+".mjs")).read_text(encoding="utf-8")
        def resolve(m):
            assert m.group(1)==m.group(2) and m.group(2) in done
            return "const "+m.group(1)+"=mods["+repr(m.group(2))+"];"
        body=re.sub(r"(?m)^import (\w+) from './(\w+)\.mjs';\s*$",resolve,body)
        assert body.count("export default ")==1
        body=body.replace("export default ","return ")
        assert not re.search(r"(?m)^\s*(import|export)\s",body)
        parts.append("mods["+repr(name)+"]=(function(){\n"+body+"\n})();")
        done.add(name)
    parts.append("""root.HojaRoomQR=function(value){
 if(typeof value!=="string"||value.length>128||!/^http:\\/\\/[0-9.]+:[0-9]+\\/#entry=[a-f0-9]{48}$/.test(value))throw Error("invalid room invitation");
 const u=new URL(value),a=u.hostname.split(".").map(Number);
 if(a.length!==4||!a.every(n=>Number.isInteger(n)&&n>=0&&n<=255)||!(a[0]===10||a[0]===192&&a[1]===168||a[0]===172&&a[1]>=16&&a[1]<=31)||!u.port||Number(u.port)<1024)throw Error("invalid room endpoint");
 const q=new mods.index(-1,mods.QRErrorCorrectLevel.M);q.addData(value);q.make();
 const n=q.getModuleCount();return Array.from({length:n},(_,y)=>Array.from({length:n},(_,x)=>q.isDark(y,x)));
};})(typeof window==="undefined"?globalThis:window);""")
    result="\n".join(parts)
    assert "</script" not in result.lower()
    return result
if __name__=="__main__":
    import sys
    Path(sys.argv[1]).write_text(bundle(Path(__file__).resolve().parents[2]),encoding="utf-8")
