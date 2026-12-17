//go:build windows

package nativeboard

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTeacherEnrollmentProtectedStartup(t *testing.T) {
	for _,mode:=range []string{"valid","no-marker","reserved","marker-only","no-seal","corrupt-seal","changed-token","changed-profile","copied-profile","wrong-dir"} {
		t.Run(mode,func(t *testing.T){
			profile:=filepath.Join(canonTemp(t),teacherProfileName)
			if err:=os.Mkdir(profile,0700);err!=nil{t.Fatal(err)}
			release,err:=LockProfile(profile);if err!=nil{t.Fatal(err)};defer release()
			c:=Credential{"192.168.0.20:28864",strings.Repeat("a",64),strings.Repeat("b",48),strings.Repeat("c",64),"class-1","Synthetic"}
			p:=usbOnlyProfile{1,1234,5037,filepath.Join(os.TempDir(),"adb.exe"),strings.Repeat("d",64),"SYNTHETIC123",c.BoardID,c.ClassID}
			boot:=strings.Repeat("e",48)
			if !reserveTeacherEnrollment(profile){t.Fatal("reservation rejected")}
			if mode!="marker-only"{
				if err=commitUSBOnly(profile)(c,p);err!=nil{t.Fatal("protected commit",err)}
				if mode!="no-seal"&&mode!="reserved"{
					if err=sealTeacherEnrollment(profile,c,p,boot);err!=nil{t.Fatal("seal",err)}
				}
			}
			if mode!="reserved" && !finishTeacherEnrollment(profile){t.Fatal("marker finish")}
			if mode=="no-marker"{if err=os.Remove(filepath.Join(profile,teacherMarkerName));err!=nil{t.Fatal(err)}}
			if mode=="corrupt-seal"{if err=os.WriteFile(filepath.Join(profile,teacherSealName),[]byte("invalid"),0600);err!=nil{t.Fatal(err)}}
			if mode=="changed-token"{next:=c;next.Token=strings.Repeat("f",64);if err=SaveCredential(filepath.Join(profile,"board.dat"),next);err!=nil{t.Fatal(err)}}
			if mode=="changed-profile"{next:=p;next.Serial="OTHER123";if err=commitUSBOnly(profile)(c,next);err!=nil{t.Fatal(err)}}
			if mode=="copied-profile"||mode=="wrong-dir"{
				name:=teacherProfileName;if mode=="wrong-dir"{name="usb-only-native-profile"}
				other:=filepath.Join(canonTemp(t),name);if err=os.Mkdir(other,0700);err!=nil{t.Fatal(err)}
				for _,n:=range []string{"board.dat","usb.dat",teacherSealName,teacherMarkerName}{raw,e:=os.ReadFile(filepath.Join(profile,n));if e!=nil{t.Fatal(e)};if e=os.WriteFile(filepath.Join(other,n),raw,0600);e!=nil{t.Fatal(e)}}
				profile=other
			}
			got,usb,b,e:=loadTeacherUSBProfile(profile)
			if mode=="valid"{
				if e!=nil||got!=c||usb!=p||b!=boot{t.Fatal("protected restart not verified",e)}
				for _,name:=range []string{"board.dat","usb.dat",teacherSealName}{
					raw,e:=os.ReadFile(filepath.Join(profile,name));if e!=nil||bytes.Contains(raw,[]byte(c.Token))||bytes.Contains(raw,[]byte(boot)){t.Fatal("plaintext or missing protected file")}
				}
			}else if e==nil{t.Fatal("incomplete/altered profile accepted")}
			if !teacherProfileReserved(profile){t.Fatal("legacy guard not set")}
			if b,e:=OpenBroker(profile);e==nil||b!=nil{t.Fatal("legacy LAN profile adopted")}
			if b,e:=OpenUSBOnlyBroker(profile);e==nil||b!=nil{t.Fatal("legacy USB profile adopted")}
			if b,e:=OpenDualBroker(profile);e==nil||b!=nil{t.Fatal("legacy dual profile adopted")}
			if mode!="valid"{if b,e:=openTeacherUSBOnlyBroker(profile);e==nil||b!=nil{t.Fatal("invalid candidate activated")}}
		})
	}
}
