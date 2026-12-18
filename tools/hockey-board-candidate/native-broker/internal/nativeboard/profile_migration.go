package nativeboard

import("bytes";"encoding/json";"errors";"fmt";"os";"time")

// Automatic v1 -> v2 profile migration (PO 2026-12-18).
//
//   1. The v1 record is parsed strictly and converted in memory first; a
//      record that cannot be converted, or whose ADB digest is not in the
//      approved inventory, stops with errProfileHold. No file is written.
//   2. The original protected bytes are copied to <name>.v1.bak and read back
//      byte-identical before the live file is touched.
//   3. The v2 record replaces the live file atomically (saveProtected) and is
//      read back and re-validated.
//   4. Interrupted runs resume: live v2 is used as is; live v1 with an equal
//      backup redoes step 3; an unreadable live file with a valid v1 backup
//      is rebuilt from the backup (conversion is deterministic).
//   5. Anything ambiguous (backup differs from the live v1, unknown version,
//      readback mismatch) is HOLD. The board is never re-paired and no
//      operational file (board.dat, intent.dat, games, results, ledger) is
//      modified or deleted; backups are never deleted automatically.
type protectedFiles struct{
 load func(string)([]byte,error)
 save func(string,[]byte)error
}
type profileMigration struct{
 path string
 files protectedFiles
 convert func(v1 []byte)([]byte,error) // strict v1 -> v2, inventory-checked
 accept func(v2 []byte)error           // strict v2 validation
}
func profileVersion(raw []byte)(int,bool){
 var v struct{Version json.RawMessage `json:"version"`}
 if json.Unmarshal(raw,&v)!=nil||len(v.Version)==0{return 0,false}
 var n int;if json.Unmarshal(v.Version,&n)!=nil{return 0,false};return n,true
}
func holdf(format string,a ...any)error{return fmt.Errorf("%w: "+format,append([]any{errProfileHold},a...)...)}
func(p profileMigration)run()([]byte,error){
 backup:=p.path+".v1.bak"
 live,le:=p.files.load(p.path)
 if le!=nil&&!errors.Is(le,os.ErrNotExist){
  // Unreadable live file: only an intact v1 backup can resume migration.
  old,be:=p.files.load(backup);if be!=nil{return nil,holdf("profile unreadable and no backup")}
  defer clear(old)
  if v,ok:=profileVersion(old);!ok||v!=1{return nil,holdf("backup is not a v1 profile")}
  return p.finish(old)
 }
 if le!=nil{return nil,le} // not provisioned: caller's ordinary refusal
 defer clear(live)
 v,ok:=profileVersion(live);if !ok{return nil,holdf("profile version unreadable")}
 switch v{
 case 2:
  if e:=p.accept(live);e!=nil{return nil,holdf("v2 profile rejected")}
  return bytes.Clone(live),nil
 case 1:
  if old,e:=p.files.load(backup);e==nil{
   eq:=bytes.Equal(old,live);clear(old)
   if !eq{return nil,holdf("existing v1 backup differs from live profile")}
   return p.finish(live)
  }else if !errors.Is(e,os.ErrNotExist){return nil,holdf("v1 backup unreadable")}
  // Validate and convert before writing anything.
  if _,e:=p.convert(live);e!=nil{return nil,e}
  if e:=p.files.save(backup,live);e!=nil{return nil,holdf("backup write failed")}
  back,e:=p.files.load(backup);if e!=nil||!bytes.Equal(back,live){clear(back);return nil,holdf("backup verification failed")}
  clear(back)
  return p.finish(live)
 default:
  return nil,holdf("unknown profile version %d",v)
 }
}
func(p profileMigration)finish(v1 []byte)([]byte,error){
 next,e:=p.convert(v1);if e!=nil{return nil,e}
 if e=p.accept(next);e!=nil{clear(next);return nil,holdf("converted profile rejected")}
 if e=p.files.save(p.path,next);e!=nil{clear(next);return nil,holdf("v2 write failed")}
 back,e:=p.files.load(p.path)
 if e!=nil||!bytes.Equal(back,next)||p.accept(back)!=nil{clear(back);clear(next);return nil,holdf("v2 readback failed")}
 clear(back)
 return next,nil
}
// ---- usb-only ----
type usbOnlyProfileV1 struct{
 Version int `json:"version"`
 ADBPID uint32 `json:"adbPid"`
 ADBPort int `json:"adbPort"`
 ADBPath string `json:"adbPath"`
 ADBPin string `json:"adbPin"`
 Serial string `json:"serial"`
 Board string `json:"board"`
 Class string `json:"class"`
}
func usbOnlyMigration(path string,c Credential,files protectedFiles)profileMigration{
 return profileMigration{path:path,files:files,
  convert:func(raw []byte)([]byte,error){
   var o usbOnlyProfileV1
   if !strictObject(raw,[]string{"version","adbPid","adbPort","adbPath","adbPin","serial","board","class"},&o)||o.Version!=1||o.ADBPID==0{return nil,holdf("usb-only v1 profile invalid")}
   n:=usbOnlyProfile{2,o.ADBPort,o.ADBPath,o.ADBPin,o.Serial,o.Board,o.Class}
   if !n.valid(c){return nil,holdf("usb-only profile does not match the paired board")}
   if !adbHashApproved(n.ADBPin){return nil,holdf("ADB digest not in approved inventory")}
   return json.Marshal(n)
  },
  accept:func(raw []byte)error{
   var n usbOnlyProfile
   if !strictObject(raw,usbOnlyProfileKeys,&n)||!n.valid(c){return errUSBOnlyProfile};return nil
  }}
}
// ---- dual ----
type dualProfileV1 struct{
 Version int `json:"version"`
 ADBPID uint32 `json:"adbPid"`
 ADBPort int `json:"adbPort"`
 ADBPath string `json:"adbPath"`
 ADBPin string `json:"adbPin"`
 Serial string `json:"serial"`
 Endpoint string `json:"endpoint"`
 Publishable string `json:"publishable"`
 JWT string `json:"jwt"`
 Session string `json:"session"`
 Board string `json:"board"`
 Boot string `json:"boot"`
 Key string `json:"key"`
}
var dualProfileV1Keys=[]string{"version","adbPid","adbPort","adbPath","adbPin","serial","endpoint","publishable","jwt","session","board","boot","key"}
func parseDualProfileV1(raw []byte)(dualProfileV1,bool){
 var o dualProfileV1
 ok:=strictObject(raw,dualProfileV1Keys,&o)&&o.Version==1&&o.ADBPID!=0&&hexN(o.Boot,48)
 return o,ok
}
func dualMigration(path string,c Credential,files protectedFiles)profileMigration{
 return profileMigration{path:path,files:files,
  convert:func(raw []byte)([]byte,error){
   o,ok:=parseDualProfileV1(raw);if !ok{return nil,holdf("dual v1 profile invalid")}
   // An expired relay JWT is allowed: it disables only the backup path.
   n:=dualProfile{2,o.ADBPort,o.ADBPath,o.ADBPin,o.Serial,o.Endpoint,o.Publishable,o.JWT,o.Session,o.Board,o.Key}
   if !n.valid(c,time.Now()){return nil,holdf("dual profile does not match the paired board")}
   if !adbHashApproved(n.ADBPin){return nil,holdf("ADB digest not in approved inventory")}
   return json.Marshal(n)
  },
  accept:func(raw []byte)error{_,e:=parseDualProfile(raw,c);return e}}
}
