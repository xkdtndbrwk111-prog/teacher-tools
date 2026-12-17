//go:build windows

package nativeboard

import("context";"time")

// One native operation owns the profile lock and exact approved USB mapping
// from TLS preflight through scan, explicit phone approval and protected
// commit. The UI must supply its own explicit approved phone-screen inputs;
// this is not a launcher/WebView command or permission to run ADB on a device.
func runTeacherQRWindows(ctx context.Context,profile string,phone teacherPhoneSetup,adb pairADB,approved bool,display teacherQRDisplay,confirm func(context.Context,string,string)bool)(result teacherEnrollmentState){
 if ctx.Err()!=nil{return teacherCancelled}
 if !teacherProfileDir(profile)||display==nil||confirm==nil{return teacherSetupRequired}
 setup,e:=approveTeacherPhoneSetup(phone,adb,approved);if e!=nil{return teacherSetupRequired}
 unlock,e:=LockProfile(profile);if e!=nil{return teacherRecovery};defer unlock()
 if !teacherProfileFresh(profile){return teacherRecovery}
 owner,link,e:=newApprovedWindowsADBLink(ctx,adb.PID,adb.Port,adb.Path,adb.Pin,adb.Serial)
 if owner!=nil{defer owner.close()}
 if link!=nil{defer func(){cleanup,stop:=context.WithTimeout(context.Background(),3*time.Second);defer stop();if link.Close(cleanup)!=nil{result=teacherRecovery}}()}
 // Allocation failures can be ambiguous. Never auto-retry or remove unknown forwards.
 if e!=nil||link==nil{return teacherRecovery}
 return runTeacherQRNative(ctx,profile,setup,link,display,confirm,commitUSBOnly(profile),func(c Credential,p usbOnlyProfile,boot string)error{return sealTeacherEnrollment(profile,c,p,boot)})
}
