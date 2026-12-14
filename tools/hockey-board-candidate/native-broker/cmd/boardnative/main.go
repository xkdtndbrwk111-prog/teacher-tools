// Private child-process pipe endpoint. No LAN or localhost listening socket.
package main
import("flag";"fmt";"io";"os";"path/filepath";"hoja-p5-main/internal/nativeboard")
// Fixed diagnostic stage names only. Never print paths, command lines,
// credentials, input frames, or upstream errors.
func run(args []string)string{
 fs:=flag.NewFlagSet("boardnative",flag.ContinueOnError);fs.SetOutput(io.Discard)
 profile:=fs.String("profile","","trusted native profile directory")
 dual:=fs.Bool("dual-trial",false,"explicit isolated dual transport trial")
 provision:=fs.Bool("dual-provision",false,"explicit protected local trial profile setup from stdin")
 pair:=fs.Bool("dual-provision-pair",false,"explicit paired synthetic profile and phone handoff from stdin")
 if fs.Parse(args)!=nil||*profile==""||!filepath.IsAbs(*profile)||fs.NArg()!=0||(*dual&&(*provision||*pair))||(*provision&&*pair){return "PROFILE_ARGUMENT"}
 release,e:=nativeboard.LockProfile(*profile);if e!=nil{return "PROFILE_LOCK"};defer release()
 if *pair{if nativeboard.ProvisionDualPair(*profile,os.Stdin)!=nil{return "PROFILE_OPEN"};return ""}
 if *provision{if nativeboard.ProvisionDualProfile(*profile,os.Stdin)!=nil{return "PROFILE_OPEN"};return ""}
 var b *nativeboard.Broker
 if *dual{b,e=nativeboard.OpenDualBroker(*profile)}else{b,e=nativeboard.OpenBroker(*profile)};if e!=nil{return "PROFILE_OPEN"};defer b.Close()
 if b.Serve(os.Stdin,os.Stdout)!=nil{return "PIPE_FRAME"}
 return ""
}
func main(){if stage:=run(os.Args[1:]);stage!=""{fmt.Fprintln(os.Stderr,"NATIVE_BOARD_UNAVAILABLE "+stage);os.Exit(1)}}
