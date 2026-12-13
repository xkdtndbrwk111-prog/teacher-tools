// Private child-process pipe endpoint. No LAN or localhost listening socket.
package main
import("flag";"fmt";"os";"path/filepath";"hoja-p5-main/internal/nativeboard")
func run()error{
 profile:=flag.String("profile","","trusted native profile directory");flag.Parse()
 if *profile==""||!filepath.IsAbs(*profile)||flag.NArg()!=0{return fmt.Errorf("native profile required")}
 release,e:=nativeboard.LockProfile(*profile);if e!=nil{return e};defer release()
 b,e:=nativeboard.OpenBroker(*profile);if e!=nil{return e};defer b.Close()
 return b.Serve(os.Stdin,os.Stdout)
}
func main(){if run()!=nil{fmt.Fprintln(os.Stderr,"NATIVE_BOARD_UNAVAILABLE");os.Exit(1)}}
