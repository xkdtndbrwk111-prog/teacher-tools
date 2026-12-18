//go:build windows

package nativeboard

import("encoding/json";"errors";"os";"path/filepath")

var windowsProtectedFiles=protectedFiles{load:loadProtected,save:saveProtected}

// F6: the single forward this profile owns, so a later instance can remove
// exactly that leftover after a crash. Never another serial, port or remote.
type ownedForward struct{Version int `json:"version"`;Serial string `json:"serial"`;Local string `json:"local"`}
func loadOwnedForward(profile,serial string)(string,error){
 raw,e:=loadProtected(filepath.Join(profile,"forward.dat"));if errors.Is(e,os.ErrNotExist){return "",nil};if e!=nil{return "",errProfileHold};defer clear(raw)
 var f ownedForward
 if !strictObject(raw,[]string{"version","serial","local"},&f)||f.Version!=1||f.Serial!=serial||!adbLocalPort(f.Local){return "",errProfileHold}
 return f.Local,nil
}
func ownedForwardRecorder(profile,serial string)func(string)error{
 path:=filepath.Join(profile,"forward.dat")
 return func(local string)error{
  if local==""{if e:=os.Remove(path);e!=nil&&!errors.Is(e,os.ErrNotExist){return e};return nil}
  if !adbLocalPort(local){return errProfileHold}
  raw,e:=json.Marshal(ownedForward{1,serial,local});if e!=nil{return e};defer clear(raw)
  return saveProtected(path,raw)
 }
}
func profileTuning(profile string)(transportTuning,error){return loadTransportTuning(filepath.Join(profile,"transport-tuning.json"))}
