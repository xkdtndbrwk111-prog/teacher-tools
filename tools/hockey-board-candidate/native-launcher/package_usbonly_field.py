"""USB-only kit layer over package_hockey_field.py output. NOT RELEASE, not an installer.

Args: <kit-dir from package_hockey_field.py (4-arg form)> <exact embedded HockeyBroker exe>
Adds the identical broker as hoja-board-usbonly.exe (pairing command only),
Run-USBOnly-Isolated.ps1 and USB_ONLY_FIELD_README.md; records hashes.
"""
import hashlib, json, shutil, sys
from pathlib import Path
kit, broker = Path(sys.argv[1]), Path(sys.argv[2])
root = Path(__file__).parent
inv = kit / "field-inventory.json"
manifest = json.loads(inv.read_text(encoding="utf-8"))
assert manifest["kind"] == "isolated-field-test-NOT-RELEASE" and manifest["publishReady"] is False
assert not manifest.get("dualTrial") and not (kit / "hoja-board-dual-provision.exe").exists()
shutil.copyfile(broker, kit / "hoja-board-usbonly.exe")
for name in ("Run-USBOnly-Isolated.ps1", "USB_ONLY_FIELD_README.md"):
    shutil.copyfile(root / name, kit / name)
raw = (kit / "hoja-board-usbonly.exe").read_bytes()
manifest["usbOnlyTrial"] = True
manifest["usbOnlyFiles"] = [dict(path="hoja-board-usbonly.exe", bytes=len(raw), sha256=hashlib.sha256(raw).hexdigest())]
manifest["usbOnlyScripts"] = [dict(path=n, sha256=hashlib.sha256((kit / n).read_bytes()).hexdigest()) for n in ("Run-USBOnly-Isolated.ps1", "USB_ONLY_FIELD_README.md")]
inv.write_text(json.dumps(manifest, indent=2), encoding="utf-8")
print("USB-only isolated kit ready; broker sha256 " + manifest["usbOnlyFiles"][0]["sha256"] + "; NOT RELEASE")
