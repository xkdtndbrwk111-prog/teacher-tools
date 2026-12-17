//go:build windows

package nativeboard

import("context";"time")

// Private composition only; caller owns existing profile lock, verifies
// trusted setup and scan completion, and still performs explicit approval.
func pairTeacherQRWindows(ctx context.Context,profile string,offer *teacherQRProofOffer,setup teacherApprovedSetup,confirm func(context.Context,string,string)bool)teacherEnrollmentState{
 if offer==nil||!teacherProfileDir(profile)||!validQRSetup(setup)||confirm==nil{return teacherSetupRequired}
 if !teacherProfileFresh(profile){offer.cancel();return teacherRecovery}
 return offer.enroll(ctx,setup,func(window context.Context,s teacherApprovedSetup,proof string)teacherEnrollmentState{
  a:=s.ADB;owner,link,e:=newApprovedWindowsADBLink(window,a.PID,a.Port,a.Path,a.Pin,a.Serial)
  if owner!=nil{defer owner.close()}
  if link!=nil{defer func(){cleanup,stop:=context.WithTimeout(context.Background(),3*time.Second);defer stop();_ = link.Close(cleanup)}()}
  if e!=nil||link==nil{return teacherSetupRequired}
  return teacherPairProofOnce(window,profile,s,proof,link,confirm,commitUSBOnly(profile),func(c Credential,p usbOnlyProfile,boot string)error{return sealTeacherEnrollment(profile,c,p,boot)})
 })
}
