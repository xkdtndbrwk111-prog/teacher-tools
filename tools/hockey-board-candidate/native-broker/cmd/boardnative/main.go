// Private child-process pipe endpoint. No LAN or localhost listening socket.
package main
import("bufio";"flag";"fmt";"io";"os";"path/filepath";"strings";"hoja-p5-main/internal/nativeboard")
// Fixed diagnostic stage names only. Never print paths, command lines,
// credentials, input frames, or upstream errors.
func run(args []string)string{
 fs:=flag.NewFlagSet("boardnative",flag.ContinueOnError);fs.SetOutput(io.Discard)
 profile:=fs.String("profile","","trusted native profile directory")
 dual:=fs.Bool("dual-trial",false,"explicit isolated dual transport trial")
 provision:=fs.Bool("dual-provision",false,"explicit protected local trial profile setup from stdin")
 pair:=fs.Bool("dual-provision-pair",false,"explicit paired synthetic profile and phone handoff from stdin")
 usbOnly:=fs.Bool("usb-only-trial",false,"explicit isolated USB-only trial, no cloud connector")
 usbPair:=fs.Bool("usb-only-pair",false,"explicit USB-only pairing; non-secret inputs from stdin, DPAPI commit")
 nativePair:=fs.Bool("dual-native-pair",false,"explicit launcher-owned dual pairing over the approved ADB link; non-secret stage output only")
 diagnose:=fs.Bool("diagnose",false,"admin diagnostics: print non-secret fields of a paired profile; read-only, no lock")
 phoneProbe:=fs.Bool("usb-phone-probe",false,"is exactly one authorized USB phone with the HOJA classroom app on the approved ADB server; no profile, prints USB_PHONE HOJA|OTHER|NONE")
 adbApproved:=fs.Bool("adb-approved",false,"check one adb.exe SHA-256 from stdin against the approved inventory; no profile, no process")
 if fs.Parse(args)!=nil{return "PROFILE_ARGUMENT"}
 if *phoneProbe{
  if *profile!=""||fs.NArg()!=0||fs.NFlag()!=1{return "PROFILE_ARGUMENT"}
  fmt.Println("USB_PHONE "+nativeboard.ProbeUSBPhone(5037));return ""
 }
 if *adbApproved{
  // Inventory lookup only, before the launcher starts the kit's adb.exe.
  if *profile!=""||fs.NArg()!=0||fs.NFlag()!=1{return "PROFILE_ARGUMENT"}
  line,e:=bufio.NewReader(io.LimitReader(os.Stdin,128)).ReadString('\n')
  if (e!=nil&&e!=io.EOF)||!nativeboard.ADBDigestApproved(strings.TrimSpace(line)){return nativeboard.PairStageADBNotApproved}
  fmt.Println("ADB_APPROVED");return ""
 }
 if *profile==""||!filepath.IsAbs(*profile)||fs.NArg()!=0{return "PROFILE_ARGUMENT"}
 if *diagnose{
  if fs.NFlag()!=2{return "PROFILE_ARGUMENT"}
  for _,line:=range nativeboard.DescribeProfile(*profile){fmt.Println("DIAG "+line)}
  return ""
 }
 selected:=0;for _,v:=range []bool{*dual,*provision,*pair,*usbOnly,*usbPair,*nativePair}{if v{selected++}};if selected>1{return "PROFILE_ARGUMENT"}
 release,e:=nativeboard.LockProfile(*profile);if e!=nil{return "PROFILE_LOCK"};defer release()
 // Fixed stage names (PAIR_*) instead of one PROFILE_OPEN; same output format.
 if *nativePair{if e:=nativeboard.ProvisionDualNativePair(*profile,os.Stdin,os.Stdout);e!=nil{return nativeboard.PairStage(e)};return ""}
 if *usbPair{if nativeboard.ProvisionUSBOnlyPair(*profile,os.Stdin,os.Stdout)!=nil{return "PROFILE_OPEN"};return ""}
 if *pair{if nativeboard.ProvisionDualPair(*profile,os.Stdin)!=nil{return "PROFILE_OPEN"};return ""}
 if *provision{if nativeboard.ProvisionDualProfile(*profile,os.Stdin)!=nil{return "PROFILE_OPEN"};return ""}
 var b *nativeboard.Broker
 if *usbOnly{b,e=nativeboard.OpenUSBOnlyBroker(*profile)}else if *dual{b,e=nativeboard.OpenDualBroker(*profile)}else{b,e=nativeboard.OpenBroker(*profile)};if e!=nil{return nativeboard.BrokerOpenStage(e)};defer b.Close()
 if b.Serve(os.Stdin,os.Stdout)!=nil{return "PIPE_FRAME"}
 return ""
}
func main(){if stage:=run(os.Args[1:]);stage!=""{fmt.Fprintln(os.Stderr,"NATIVE_BOARD_UNAVAILABLE "+stage);os.Exit(1)}}
