package nativeboard

import (
 "context"
 "crypto/tls"
 "time"
)

// Phone-screen values entered and independently confirmed in the trusted
// native setup dialog. No QR, token, code, URL, or ADB data accepted here.
type teacherPhoneSetup struct { Endpoint, Pin, ClassID, Boot string }

// ADB owner metadata comes separately from the approved local provisioning
// layer. approval is explicit native operator confirmation, not USB presence.
// New board identity is generated only for the fresh candidate profile.
func approveTeacherPhoneSetup(phone teacherPhoneSetup, adb pairADB, approved bool)(teacherApprovedSetup,error){
 if !approved{return teacherApprovedSetup{},errTeacherQR}
 id,e:=ID();if e!=nil{return teacherApprovedSetup{},errTeacherQR}
 s:=teacherApprovedSetup{Endpoint:phone.Endpoint,Pin:phone.Pin,BoardID:id,ClassID:phone.ClassID,Boot:phone.Boot,ADB:adb}
 if !validQRSetup(s){return teacherApprovedSetup{},errTeacherQR}
 return s,nil
}

// The exact same transport/pin/SAN/time verification used for pairing,
// without an HTTP request or any P5 state change. The link is fixed by its
// native owner, no normal-network dial/fallback. Pair requests independently
// repeat TLS validation over the same owned mapping.
func verifyTeacherSetupTLS(ctx context.Context,s teacherApprovedSetup,link boardLink)error{
 if !validQRSetup(s)||ctx.Err()!=nil{return errTeacherQR}
 c,e:=newBoardLinkClient(Credential{Endpoint:s.Endpoint,Pin:s.Pin,BoardID:s.BoardID},link)
 if e!=nil{return errTeacherQR};defer c.Close()
 probe,stop:=context.WithTimeout(ctx,5*time.Second);defer stop()
 raw,e:=c.transport.DialContext(probe,"tcp",s.Endpoint)
 if e!=nil{return errTeacherQR};defer raw.Close()
 conn:=tls.Client(raw,c.transport.TLSClientConfig.Clone())
 if conn.HandshakeContext(probe)!=nil||probe.Err()!=nil{return errTeacherQR}
 return nil
}

// The native QR display owns the exact offer deadline. It returns true only
// after the teacher confirms the phone has scanned and accepted the request.
// This confirmation alone is NOT authorization: P5 verifies the private
// proof and requires a separate explicit phone approval before single claim.
type teacherQRDisplay func(context.Context,string,time.Time)bool

// Caller owns the fixed ADB mapping, exclusive profile lock and protected
// commit. No WebView entry, separate untrusted setup file, polling or retry.
// Cancellation before one request leaves no local reservation.
func runTeacherQRNative(ctx context.Context,profile string,s teacherApprovedSetup,link boardLink,display teacherQRDisplay,confirm func(context.Context,string,string)bool,commit usbOnlyCommit,seal func(Credential,usbOnlyProfile,string)error)teacherEnrollmentState{
 if ctx.Err()!=nil{return teacherCancelled}
 if !validQRSetup(s)||link==nil||display==nil||confirm==nil||commit==nil||seal==nil||!teacherProfileDir(profile){return teacherSetupRequired}
 if !teacherProfileFresh(profile){return teacherRecovery}
 if verifyTeacherSetupTLS(ctx,s,link)!=nil{if ctx.Err()!=nil{return teacherCancelled};return teacherSetupRequired}
 offer,payload,e:=newTeacherQRProofOffer(s);if e!=nil{return teacherSetupRequired};defer offer.cancel()
 window,stop:=context.WithDeadline(ctx,offer.deadline);defer stop()
 if !display(window,payload,offer.deadline)||window.Err()!=nil{return teacherCancelled}
 return offer.enroll(window,s,func(c context.Context,approved teacherApprovedSetup,proof string)teacherEnrollmentState{
  return teacherPairProofOnce(c,profile,approved,proof,link,confirm,commit,seal)
 })
}
