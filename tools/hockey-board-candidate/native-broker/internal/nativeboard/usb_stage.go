package nativeboard

import("fmt";"os";"sync")

// Field diagnostics (2026-12-19): fixed, non-secret USB stage names on the
// broker's stderr as "NATIVE_BOARD_USB <stage>". The launcher pipe forwards
// only lines of exactly this shape to board-pair.log. A stage is printed when
// it differs from the previous one of its kind (the part before the first
// "-": usb, mode, return, hold, start), so a steady state does not repeat
// every observation. Never a serial, port, address, boot, fence, token or error text.
var usbStageMu sync.Mutex
var usbStageLast=map[string]string{}
var usbStageSink=func(s string){fmt.Fprintln(os.Stderr,"NATIVE_BOARD_USB "+s)}
func validUSBStage(s string)bool{
 if len(s)<1||len(s)>40{return false}
 for _,c:=range s{if !(c>='a'&&c<='z'||c>='0'&&c<='9'||c=='-'){return false}}
 return true
}
func usbStage(s string){
 if !validUSBStage(s){return}
 usbStageMu.Lock();defer usbStageMu.Unlock()
 kind:=s;for i,c:=range s{if c=='-'{kind=s[:i];break}}
 if usbStageLast[kind]==s{return}
 usbStageLast[kind]=s;usbStageSink(s)
}
// Coordinator mode names are fixed identifiers already ("usb", "checking",
// "supabase", "waiting-usb", "returning", "hold", "switching").
func usbModeStage(mode string){if mode!=""{usbStage("mode-"+mode)}}
