//go:build windows

package nativeboard

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTeacherEnrollmentWindowsLocked(t *testing.T) {
	for _,tc:=range []struct{
		name string
		want teacherEnrollmentState
		providers,pairs int
	}{
		{"success",teacherRegistered,1,1},
		{"uncertain",teacherRecovery,1,1},
		{"provider-error",teacherSetupRequired,1,0},
		{"provider-cancel",teacherCancelled,1,0},
		{"existing-attempt",teacherRecovery,0,0},
		{"existing-credential",teacherRecovery,0,0},
		{"already-locked",teacherRecovery,0,0},
		{"pre-cancel",teacherCancelled,0,0},
		{"invalid-code",teacherSetupRequired,0,0},
		{"missing-profile",teacherSetupRequired,0,0},
		{"wrong-profile",teacherSetupRequired,0,0},
		{"no-confirm",teacherSetupRequired,0,0},
	}{
		t.Run(tc.name,func(t *testing.T){
			root:=canonTemp(t)
			profile:=filepath.Join(root,teacherProfileName)
			if tc.name=="wrong-profile"{profile=filepath.Join(root,"usb-only-native-profile")}
			if tc.name!="missing-profile"{if err:=os.Mkdir(profile,0700);err!=nil{t.Fatal(err)}}
			if tc.name=="existing-attempt"{if !reserveTeacherEnrollment(profile){t.Fatal("fixture reserve")}}
			if tc.name=="existing-credential"{if err:=os.WriteFile(filepath.Join(profile,"board.dat"),[]byte("sentinel"),0600);err!=nil{t.Fatal(err)}}
			var busyRelease func()
			if tc.name=="already-locked"{
				var err error
				busyRelease,err=LockProfile(profile);if err!=nil{t.Fatal(err)}
				defer func(){if busyRelease!=nil{busyRelease()}}()
			}
			ctx,cancel:=context.WithCancel(context.Background());defer cancel()
			if tc.name=="pre-cancel"{cancel()}
			code:="01234567";if tc.name=="invalid-code"{code="123"}
			providers,pairs:=0,0
			mustLock:=func(){
				release,err:=LockProfile(profile)
				if err==nil{release();t.Fatal("profile not exclusively owned")}
			}
			setup:=teacherApprovedSetup{
				Endpoint:"192.168.72.3:28864",Pin:strings.Repeat("a",64),BoardID:strings.Repeat("b",48),ClassID:"class-1",Boot:strings.Repeat("c",48),
				ADB:pairADB{PID:1234,Port:5037,Path:filepath.Join(root,"adb.exe"),Pin:strings.Repeat("d",64),Serial:"SYNTHETIC123"},
			}
			provider:=func(context.Context)(teacherApprovedSetup,error){
				providers++;mustLock()
				if tc.name=="provider-error"{return setup,errors.New("fixture")}
				if tc.name=="provider-cancel"{cancel()}
				return setup,nil
			}
			pair:=func(_ context.Context,q usbOnlyPairInput,boot string)teacherEnrollmentState{
				pairs++;mustLock()
				if q.Code!=code||q.BoardID!=setup.BoardID||boot!=setup.Boot{t.Fatal("setup not forwarded")}
				// A second invocation, even before the reservation, must
				// not reach its provider or attempt a duplicate pairing.
				if runTeacherWindowsLocked(context.Background(),profile,code,provider,func(context.Context,usbOnlyPairInput,string)teacherEnrollmentState{
					t.Fatal("concurrent pairing");return teacherRecovery
				})!=teacherRecovery{t.Fatal("concurrent invocation not held")}
				if !reserveTeacherEnrollment(profile){t.Fatal("fixture reserve")}
				if tc.name=="uncertain"{return teacherRecovery}
				if !finishTeacherEnrollment(profile){t.Fatal("fixture finish")}
				return teacherRegistered
			}
			var got teacherEnrollmentState
			if tc.name=="no-confirm"{
				got=runTeacherWindowsEnrollment(ctx,profile,code,provider,nil)
			}else{
				got=runTeacherWindowsLocked(ctx,profile,code,provider,pair)
			}
			if got!=tc.want||providers!=tc.providers||pairs!=tc.pairs{t.Fatalf("state=%s providers=%d pairs=%d",got,providers,pairs)}
			if busyRelease!=nil{mustLock();busyRelease();busyRelease=nil}
			if tc.name=="existing-credential"{
				raw,err:=os.ReadFile(filepath.Join(profile,"board.dat"));if err!=nil||string(raw)!="sentinel"{t.Fatal("prior credential changed")}
			}
			if tc.name=="missing-profile"{
				if _,err:=os.Lstat(profile);!os.IsNotExist(err){t.Fatal("missing profile created")}
				return
			}
			if tc.name=="pre-cancel"||tc.name=="invalid-code"||tc.name=="wrong-profile"||tc.name=="no-confirm"{
				if _,err:=os.Lstat(filepath.Join(profile,"native-owner.lock"));!os.IsNotExist(err){t.Fatal("invalid input acquired lock")}
			}
			release,err:=LockProfile(profile);if err!=nil{t.Fatal("lock leaked",err)};release()
			if tc.name=="success"||tc.name=="uncertain"{
				if runTeacherWindowsLocked(context.Background(),profile,code,provider,pair)!=teacherRecovery||providers!=1||pairs!=1{t.Fatal("durable attempt replayed")}
			}
		})
	}
}
