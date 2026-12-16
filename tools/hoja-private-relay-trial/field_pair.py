"""Interactive local Windows field pairing; no secrets on argv or console."""
import argparse,getpass,json,os,re,secrets,subprocess,sys
from pathlib import Path
def main():
    a=argparse.ArgumentParser()
    for k in ("root","adb-path","adb-pid","adb-pin","adb-port","serial"): a.add_argument("--"+k,required=True)
    v=a.parse_args()
    if os.name!="nt" or not sys.stdin.isatty() or os.environ.get("GITHUB_ACTIONS"): raise ValueError()
    root=Path(v.root).resolve(strict=True)
    kit=Path(__file__).resolve().parent
    subprocess.run(["powershell.exe","-NoProfile","-File",str(kit/"Check-FieldRoot.ps1"),"-TrialRoot",str(root)],check=True)
    endpoint=input("Phone logical endpoint (private IPv4:28864): ").strip()
    pin=input("Phone TLS certificate SHA256, read independently: ").strip().lower().replace(":","")
    class_id=input("Exact class ID displayed by the NEW phone candidate: ").strip()
    if class_id!="win-field-20261216a": raise ValueError("scope mismatch")
    if input("Confirm phone displays Windows 시험 학급 (yes): ").strip()!="yes": raise ValueError("scope not confirmed")
    board=secrets.token_hex(24)
    print("New board ID: "+board,flush=True)
    code=getpass.getpass("One-time pairing code (8 digits, not recorded): ")
    if not re.fullmatch(r"[0-9]{8}",code): raise ValueError()
    q={"endpoint":endpoint,"pin":pin,"boardId":board,"classId":class_id,"code":code,
       "adb":{"adbPid":int(v.adb_pid),"adbPort":int(v.adb_port),"adbPath":str(Path(v.adb_path).resolve(strict=True)),"adbPin":v.adb_pin,"serial":v.serial}}
    raw=bytearray(json.dumps(q,separators=(",",":")).encode());q.clear();del code
    try:
        result=subprocess.run([str(kit/"hoja-fieldpair.exe"),"--profile",str(root/"dual-native-profile"),"--output",str(root/"field-inputs")],input=raw,timeout=160)
        if result.returncode or not (root/"field-inputs"/"pairing-ready.flag").is_file(): raise ValueError()
    finally:
        raw[:]=bytes(len(raw))
if __name__=="__main__":
    try: main()
    except (ValueError,OSError,subprocess.SubprocessError,KeyboardInterrupt):
        print("FIELD_PAIR_HOLD; inspect only private staging, no automatic retry.",file=sys.stderr);sys.exit(1)
