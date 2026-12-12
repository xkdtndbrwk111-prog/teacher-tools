"""Read-only ADB inventory and parallel screen-off sampling; Python 3.9+ stdlib.
No install, settings changes, wake events, root, adb kill-server or global forwards.
Only synthetic LAN probe files/processes created by this invocation can be touched.
"""
import argparse, concurrent.futures as cf, datetime as dt, hashlib, ipaddress, json, pathlib, re, secrets, subprocess, sys, time

def stamp():
    return dt.datetime.now(dt.timezone.utc).isoformat()

def run(adb, *args, timeout=12):
    p = subprocess.run([adb, *args], capture_output=True, text=True, encoding="utf-8", errors="replace", timeout=timeout)
    if p.returncode:
        raise RuntimeError("ADB command failed (%d)" % p.returncode)
    return p.stdout.strip()

def serials(adb):
    rows = run(adb, "devices", "-l").splitlines()
    return [(x.split()[0], x.split()[1]) for x in rows if len(x.split()) >= 2 and x.split()[1] in ("device","unauthorized","offline","recovery","bootloader","sideload")]

def shell(adb, serial, command):
    return run(adb, "-s", serial, "shell", command)

def safe_shell(adb, serial, command):
    try: return shell(adb, serial, command)
    except (RuntimeError, OSError, subprocess.TimeoutExpired): return None

def alias(model):
    m = (model or "").strip().lower().replace("_", "-")
    if m == "pixel" or m == "pixel 1": return "pixel1"
    if "sm-f731" in m or "flip5" in m or "flip 5" in m: return "flip5"
    if "sm-s931" in m or m in ("galaxy s25","s25"): return "s25"
    return None

def prop(adb, serial, name):
    return safe_shell(adb, serial, "getprop "+name)

def integer(text, regex):
    m = re.search(regex, text or "", re.M)
    return int(m.group(1)) if m else None

def wlan_ip(adb, serial):
    raw = safe_shell(adb, serial, "ip -4 addr show wlan0")
    found = re.findall(r"\binet\s+([0-9.]+)/", raw or "")
    allowed = [x for x in found if private_ipv4(x)]
    return allowed[0] if len(allowed)==1 else None

def private_ipv4(value):
    try:
        ip=ipaddress.IPv4Address(value)
        return any(ip in ipaddress.IPv4Network(n) for n in ("10.0.0.0/8","172.16.0.0/12","192.168.0.0/16"))
    except (ValueError, TypeError): return False

def inventory(adb):
    rows = serials(adb)
    devices = []
    for serial, state in rows:
        if state != "device":
            devices.append({"alias":None,"adb_state":state})
            continue
        model=prop(adb,serial,"ro.product.model")
        if not alias(model):
            devices.append({"alias":None,"adb_state":"unrecognized","model":model})
            continue
        devices.append({"alias":alias(model),"adb_state":state,"model":model,
            "android":prop(adb,serial,"ro.build.version.release"),"sdk":prop(adb,serial,"ro.build.version.sdk"),
            "abi":prop(adb,serial,"ro.product.cpu.abilist"),"wifi_ipv4":wlan_ip(adb,serial),"_serial":serial})
    return devices

def selected(devices):
    result={}
    for d in devices:
        if d.get("adb_state")!="device" or not d.get("alias"): continue
        if d["alias"] in result: raise RuntimeError("duplicate model; disconnect extra device before running")
        result[d["alias"]]=d["_serial"]
    if set(result)!={"pixel1","flip5","s25"}:
        raise RuntimeError("expected exactly Pixel 1, Z Flip5 and S25 authorized; inventory first")
    return result

def public(d):
    return {k:v for k,v in d.items() if not k.startswith("_")}

def read_sample(adb, name, serial):
    start=time.monotonic()
    # Fixed commands only; never dump accounts, packages, logcat, or student data.
    power=safe_shell(adb,serial,"dumpsys power")
    battery=safe_shell(adb,serial,"dumpsys battery")
    uptime=safe_shell(adb,serial,"cat /proc/uptime")
    mem=safe_shell(adb,serial,"cat /proc/meminfo")
    if all(x is None for x in (power,battery,uptime,mem)):
        return {"at":stamp(),"device":name,"ok":False,"duration_ms":round((time.monotonic()-start)*1000)}
    wake=re.search(r"\bmWakefulness=(\w+)",power or "")
    display=re.search(r"Display Power: state=(ON|OFF|DOZE_SUSPEND|DOZE)",power or "")
    # Unknown is never treated as OFF. Dozing != full deep sleep.
    screen=display.group(1) if display else ("OFF" if wake and wake.group(1)=="Asleep" else "UNKNOWN")
    temp=integer(battery,r"^\s*temperature:\s*(-?\d+)")
    try: up=float(uptime.split()[0]) if uptime else None
    except (ValueError,IndexError): up=None
    return {"at":stamp(),"device":name,"ok":True,"complete":all(x is not None for x in (power,battery,uptime,mem)),
        "screen":screen,"wakefulness":wake.group(1) if wake else None,
        "battery_pct":integer(battery,r"^\s*level:\s*(\d+)"),"battery_c":temp/10 if temp is not None else None,
        "usb_power":bool(re.search(r"USB powered: true",battery)) if battery else None,
        "ac_power":bool(re.search(r"AC powered: true",battery)) if battery else None,
        "battery_status":integer(battery,r"^\s*status:\s*(\d+)"),
        "uptime_s":up,"mem_available_kib":integer(mem,r"^MemAvailable:\s+(\d+)"),
        "duration_ms":round((time.monotonic()-start)*1000)}

def write_row(f,row):
    f.write(json.dumps(row,ensure_ascii=False)+"\n");f.flush()

def monitor(adb, devices, output, minutes, interval):
    mapping=selected(devices)
    # New file only, so no silent append to old trial.
    counts={a:{"samples":0,"off":0,"other":0,"unknown":0,"failed":0,"incomplete":0,"reboots":0,"last_up":None} for a in mapping}
    with open(output,"x",encoding="utf-8") as f, cf.ThreadPoolExecutor(max_workers=3) as pool:
        write_row(f,{"type":"start","at":stamp(),"mode":"USB-ADB-observed; not independent Doze/Wi-Fi test",
            "minutes":minutes,"interval_s":interval,"devices":[public(d) for d in devices]})
        start=time.monotonic(); deadline=start+minutes*60; tick=0
        try:
            while True:
                futures=[pool.submit(read_sample,adb,a,s) for a,s in mapping.items()]
                for task in futures:
                    row=task.result();write_row(f,row);c=counts[row["device"]];c["samples"]+=1
                    if not row["ok"]: c["failed"]+=1;continue
                    if not row.get("complete"):c["incomplete"]+=1
                    screen=row.get("screen")
                    c["off" if screen=="OFF" else "unknown" if screen=="UNKNOWN" else "other"]+=1
                    up=row.get("uptime_s")
                    if up is not None and c["last_up"] is not None and up<c["last_up"]: c["reboots"]+=1
                    if up is not None:c["last_up"]=up
                if time.monotonic()>=deadline:break
                tick+=1
                target=min(deadline,start+tick*interval)
                if target<time.monotonic(): target=min(deadline,time.monotonic()+interval)
                time.sleep(max(0,target-time.monotonic()))
        finally:
            elapsed=time.monotonic()-start
            expected=int(minutes*60/interval)+1
            result={a:{k:v for k,v in c.items() if k!="last_up"} for a,c in counts.items()}
            # Sampled observation only; cannot prove uninterrupted screen-off or server reachability.
            for a,c in result.items():
                c["screen_off_samples_complete"]=(elapsed>=minutes*60 and c["samples"]>=expected and c["off"]==c["samples"] and not any(c[k] for k in ("failed","incomplete","reboots")))
            write_row(f,{"type":"summary","at":stamp(),"elapsed_s":round(elapsed,2),"expected_min_samples":expected,"devices":result,
                "qualification":"observational only; server health, battery-only deep idle, and real Wi-Fi unproven"})
            print(json.dumps(result,ensure_ascii=False,indent=2))

def validate_bin(path, expected):
    p=pathlib.Path(path)
    if not re.fullmatch(r"[a-f0-9]{64}",expected): raise ValueError("expected SHA256 required")
    if hashlib.sha256(p.read_bytes()).hexdigest()!=expected: raise ValueError("binary checksum mismatch")
    return p

def lan(adb, devices, args):
    mapping=selected(devices)
    binary=validate_bin(args.android_bin,args.sha256)
    if not private_ipv4(args.pc_ip): raise ValueError("use exact private PC IPv4")
    # Explicit private Wi-Fi addresses, no ADB forwards, no port change to existing apps.
    if args.pc_ip in [d.get("wifi_ipv4") for d in devices]: raise ValueError("PC and phone IP collide")
    if not 1024<=args.port<=65535:raise ValueError("port out of range")
    remote="/data/local/tmp/hoja-p6-"+secrets.token_hex(8)
    launched=[]
    try:
        for d in devices:
            a=d.get("alias")
            if a not in mapping:continue
            ip=d.get("wifi_ipv4")
            if not private_ipv4(ip):raise RuntimeError(a+": wlan0 IPv4 unavailable; do not guess")
            serial=mapping[a];token=secrets.token_hex(16)
            shell(adb,serial,"mkdir -m 700 "+remote)
            launched.append((a,serial,None))
            run(adb,"-s",serial,"push",str(binary),remote+"/probe",timeout=60)
            shell(adb,serial,"chmod 700 "+remote+"/probe")
            # Probe expires automatically; no process can restart game or access production data.
            raw=shell(adb,serial,remote+"/probe -bind "+ip+" -port "+str(args.port)+" -token "+token+" -ttl "+str(args.minutes*60)+" -name "+a+" >"+remote+"/probe.log 2>&1 & echo $!")
            if not re.fullmatch(r"\d+",raw):raise RuntimeError(a+": probe launch PID unavailable")
            pid=int(raw);launched[-1]=(a,serial,pid)
            time.sleep(.6)
            if not safe_shell(adb,serial,"grep -F PROBE_READY "+remote+"/probe.log"):raise RuntimeError(a+": probe readiness failed")
            # Ephemeral URL only on local console; no token/serial saved to logs.
            print(a+" iPad/PC Safari URL: http://"+ip+":"+str(args.port)+"/p/"+token,flush=True)
        print("Open each phone URL on wired desktop, Wi-Fi notebook, and both iPads. No ADB forwarding.")
        print("On desktop/notebook run the optional PC probe separately with its own private IPv4.")
        print("Ctrl+C stops only this trial. Probes also expire automatically.",flush=True)
        time.sleep(args.minutes*60)
    finally:
        for a,serial,pid in launched:
            try:
                # Confirm exact executable path before signalling; never kill by name or recycled PID.
                if pid is not None:
                    actual=safe_shell(adb,serial,"readlink /proc/"+str(pid)+"/exe")
                    if actual==remote+"/probe":
                        shell(adb,serial,"kill -TERM "+str(pid))
                        time.sleep(.2)
                    if safe_shell(adb,serial,"readlink /proc/"+str(pid)+"/exe")==remote+"/probe":
                        print(a+": cleanup pending until TTL; "+remote,file=sys.stderr);continue
                shell(adb,serial,"rm -f "+remote+"/probe "+remote+"/probe.log; rmdir "+remote)
            except Exception:print(a+": cleanup pending; isolated directory "+remote,file=sys.stderr)

def main():
    p=argparse.ArgumentParser(description=__doc__);p.add_argument("--adb",default="adb")
    sp=p.add_subparsers(dest="command",required=True)
    inv=sp.add_parser("inventory");inv.add_argument("--out")
    mon=sp.add_parser("monitor");mon.add_argument("--out",required=True);mon.add_argument("--minutes",type=int,default=60);mon.add_argument("--interval",type=int,default=30)
    lp=sp.add_parser("lan");lp.add_argument("--android-bin",required=True);lp.add_argument("--sha256",required=True);lp.add_argument("--pc-ip",required=True);lp.add_argument("--port",type=int,default=28861);lp.add_argument("--minutes",type=int,default=5)
    a=p.parse_args()
    if a.command=="monitor" and not (1<=a.minutes<=120 and 10<=a.interval<=60):p.error("invalid sampling duration/interval")
    if a.command=="lan" and not 1<=a.minutes<=15:p.error("invalid probe duration")
    devices=inventory(a.adb)
    if a.command=="inventory":
        payload={"at":stamp(),"devices":[public(d) for d in devices]}
        if a.out:
            with open(a.out,"x",encoding="utf-8") as f:json.dump(payload,f,ensure_ascii=False,indent=2)
        print(json.dumps(payload,ensure_ascii=False,indent=2))
        selected(devices)
    elif a.command=="monitor":monitor(a.adb,devices,a.out,a.minutes,a.interval)
    else:lan(a.adb,devices,a)

if __name__=="__main__":
    try:main()
    except KeyboardInterrupt:sys.exit(130)
    except (ValueError,RuntimeError,OSError,subprocess.TimeoutExpired) as e:
        print("HOLD: "+str(e),file=sys.stderr);sys.exit(1)
