package nativeboard

import (
 "context"
 "strings"
)

// Phone presence for the board's one-time notice "휴대폰이 연결되었습니다 ·
// 등록하기" (PO 2026-12-20). Read-only: exactly one authorized USB device on
// the approved ADB server (same identity check as pairing), then the fixed
// package-path query for the HOJA classroom app. Nothing is forwarded,
// installed or sent to P5; the result is one fixed word.
const(
 USBPhoneHOJA="HOJA"   // one authorized USB phone with the HOJA classroom app
 USBPhoneOther="OTHER" // one authorized USB phone without it
 USBPhoneNone="NONE"   // no approved ADB, no / several / unauthorized devices
)
func classifyUSBPhone(ctx context.Context,run adbRun)string{
 if run==nil{return USBPhoneNone}
 _,transport,e:=adbUSBIdentity(ctx,run);if e!=nil{return USBPhoneNone}
 out,e:=run(ctx,"-t",transport,"hoja-app-present");if e!=nil{return USBPhoneNone}
 // "package:/data/app/.../base.apk" when installed; nothing otherwise.
 out=strings.TrimSpace(out)
 if strings.HasPrefix(out,"package:")&&!strings.ContainsAny(out,"\r\n")&&strings.HasSuffix(out,".apk"){return USBPhoneHOJA}
 return USBPhoneOther
}
