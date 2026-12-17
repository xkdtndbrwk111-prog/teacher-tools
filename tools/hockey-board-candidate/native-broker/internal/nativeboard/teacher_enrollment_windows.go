//go:build windows

package nativeboard

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

// Protected, profile-bound completion record. It contains no plaintext token
// on disk. DPAPI CurrentUser does not defend against arbitrary code running
// as that same trusted Windows user; the native host is the trust boundary.
type teacherEnrollmentSeal struct {
	Version int `json:"version"`
	Boot string `json:"boot"`
	Digest string `json:"digest"`
}

func teacherSealDigest(profile string, c Credential, p usbOnlyProfile, boot string) string {
	raw, err := json.Marshal(struct {
		Profile string
		Credential Credential
		USB usbOnlyProfile
		Boot string
	}{filepath.Clean(profile),c,p,boot})
	if err != nil { return "" }
	defer clear(raw)
	h := sha256.Sum256(raw)
	return hex.EncodeToString(h[:])
}

func sealTeacherEnrollment(profile string, c Credential, p usbOnlyProfile, boot string) error {
	if !teacherProfileDir(profile) || teacherMarker(profile)!="reserved\n" || !p.valid(c) || !hexN(boot,48) {
		return errUSBOnlyProfile
	}
	// The existing CurrentUser protected commit must be readable and exact
	// before anything may be marked complete.
	savedC,savedP,err:=loadUSBOnly(profile)
	if err!=nil || savedC!=c || savedP!=p {return errUSBOnlyProfile}
	path:=filepath.Join(profile,teacherSealName)
	if _,err=os.Lstat(path); !os.IsNotExist(err) {return errUSBOnlyProfile}
	raw,err:=json.Marshal(teacherEnrollmentSeal{1,boot,teacherSealDigest(profile,c,p,boot)})
	if err!=nil{return errUSBOnlyProfile}
	defer clear(raw)
	return saveProtected(path,raw)
}

// A plain completion marker alone can never activate a profile. Require
// exact CurrentUser protected binding, canonical path, and both credential
// records. The caller holds LockProfile through the full broker lifetime.
func loadTeacherUSBProfile(profile string)(Credential,usbOnlyProfile,string,error){
	fail:=func()(Credential,usbOnlyProfile,string,error){return Credential{},usbOnlyProfile{},"",errUSBOnlyProfile}
	if !teacherProfileDir(profile)||teacherMarker(profile)!="reserved\nverified\n"{return fail()}
	for _,name:=range []string{"board.dat","usb.dat",teacherSealName}{
		info,err:=os.Lstat(filepath.Join(profile,name))
		if err!=nil||!info.Mode().IsRegular(){return fail()}
	}
	c,p,err:=loadUSBOnly(profile);if err!=nil{return fail()}
	raw,err:=loadProtected(filepath.Join(profile,teacherSealName));if err!=nil{return fail()};defer clear(raw)
	var seal teacherEnrollmentSeal
	if !strictObject(raw,[]string{"version","boot","digest"},&seal)||seal.Version!=1||!hexN(seal.Boot,48)||!hexN(seal.Digest,64)||seal.Digest!=teacherSealDigest(profile,c,p,seal.Boot){return fail()}
	return c,p,seal.Boot,nil
}

// Private native composition, not yet a CLI or WebView operation. q and boot
// must come from the trusted setup provider and teacher-confirmed phone;
// merely seeing a USB device is insufficient. Caller holds LockProfile.
func pairTeacherWindows(ctx context.Context,profile string,q usbOnlyPairInput,expectedBoot string,confirm func(context.Context,string,string)bool) teacherEnrollmentState {
	if !teacherProfileDir(profile)||!validTeacherPairInputs(q,expectedBoot)||confirm==nil{return teacherSetupRequired}
	if ctx.Err()!=nil{return teacherCancelled}
	if !teacherProfileFresh(profile) {return teacherRecovery}
	a:=q.ADB
	owner,link,err:=newApprovedWindowsADBLink(ctx,a.PID,a.Port,a.Path,a.Pin,a.Serial)
	if owner!=nil{defer owner.close()}
	if link!=nil{defer func(){cleanup,stop:=context.WithTimeout(context.Background(),3*time.Second);defer stop();_ = link.Close(cleanup)}()}
	if err!=nil||link==nil{return teacherSetupRequired}
	return teacherPairOnce(ctx,profile,q,expectedBoot,link,confirm,commitUSBOnly(profile),func(c Credential,p usbOnlyProfile,boot string)error{
		return sealTeacherEnrollment(profile,c,p,boot)
	})
}

// Not wired to a launcher yet. Readiness still depends on the existing
// pinned ADB owner, live P5 identity, USB fence and journal reconciliation.
func openTeacherUSBOnlyBroker(profile string)(*Broker,error){
	c,p,boot,err:=loadTeacherUSBProfile(profile)
	if err!=nil{return nil,err}
	return openUSBOnlyBrokerWithProfile(profile,c,p,boot)
}
