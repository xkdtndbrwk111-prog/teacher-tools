package nativeboard

import (
	"context"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func qrFixture(t *testing.T) teacherApprovedSetup {
	return teacherApprovedSetup{
		Endpoint: "192.168.72.3:28864", Pin: strings.Repeat("a",64),
		BoardID: strings.Repeat("b",48), ClassID: "class-1", Boot: strings.Repeat("c",48),
		ADB: pairADB{PID:1234,Port:5037,Path:filepath.Join(t.TempDir(),"adb.exe"),Pin:strings.Repeat("d",64),Serial:"SYNTHETIC123"},
	}
}
func TestTeacherEnrollmentQRCanonical(t *testing.T) {
	setup := qrFixture(t)
	_, raw, err := newTeacherQRSession(setup)
	if err != nil || !validTeacherQRPayload(raw) { t.Fatal("valid offer rejected",err) }
	_, other, err := newTeacherQRSession(setup)
	if err != nil || raw == other { t.Fatal("nonce reuse") }
	for _, v := range []string{"", raw+" ", " "+raw, raw+"?code=01234567", strings.ToUpper(raw), "https://example.org/"+raw, teacherQRPrefix+strings.Repeat("g",64), teacherQRPrefix+strings.Repeat("0",63)} {
		if validTeacherQRPayload(v) { t.Fatal("noncanonical payload accepted") }
	}
	for _, v := range []string{setup.Endpoint, setup.Pin, setup.BoardID, setup.ClassID, setup.Boot, setup.ADB.Serial, setup.ADB.Path} {
		if strings.Contains(raw,v) { t.Fatal("setup data leaked") }
	}
	setup.Pin=""
	if _, _, err := newTeacherQRSession(setup); err == nil { t.Fatal("invalid setup issued offer") }
}
func TestTeacherEnrollmentQRSingleUse(t *testing.T) {
	for _, tc := range []string{"success","pair-recovery","expired","cancelled","context-cancel","wrong-qr","wrong-board","wrong-class","wrong-boot","wrong-pin","wrong-phone","wrong-owner","bad-code","no-pair"} {
		t.Run(tc,func(t *testing.T){
			setup := qrFixture(t)
			s, raw, err := newTeacherQRSession(setup)
			if err != nil { t.Fatal(err) }
			ctx,cancel := context.WithCancel(context.Background()); defer cancel()
			verified:=setup
			code:="01234567"
			calls:=0
			var pair teacherPreparedPair=func(_ context.Context,q usbOnlyPairInput,boot string)teacherEnrollmentState{
				calls++
				if q.BoardID!=setup.BoardID || q.ClassID!=setup.ClassID || q.ADB!=setup.ADB || q.Pin!=setup.Pin || q.Endpoint!=setup.Endpoint || q.Code!=code || boot!=setup.Boot { t.Fatal("pair input changed") }
				if tc=="pair-recovery" { return teacherRecovery }
				return teacherRegistered
			}
			want:=teacherSetupRequired
			switch tc {
			case "success": want=teacherRegistered
			case "pair-recovery": want=teacherRecovery
			case "expired": s.expires=time.Now().Add(-time.Second)
			case "cancelled": s.cancel()
			case "context-cancel": cancel(); want=teacherCancelled
			case "wrong-qr": _,raw,err=newTeacherQRSession(setup); if err!=nil{t.Fatal(err)}
			case "wrong-board": verified.BoardID=strings.Repeat("e",48)
			case "wrong-class": verified.ClassID="class-2"
			case "wrong-boot": verified.Boot=strings.Repeat("e",48)
			case "wrong-pin": verified.Pin=strings.Repeat("e",64)
			case "wrong-phone": verified.ADB.Serial="SYNTHETIC456"
			case "wrong-owner": verified.ADB.PID++
			case "bad-code": code="123"
			case "no-pair": pair=nil
			}
			if got:=s.enroll(ctx,raw,verified,code,pair);got!=want{t.Fatalf("got %s want %s",got,want)}
			expectedCalls:=0
			if want==teacherRegistered || want==teacherRecovery { expectedCalls=1 }
			if calls!=expectedCalls || !s.closed || s.payload!="" { t.Fatal("incorrect attempt state") }
			if got:=s.enroll(context.Background(),raw,setup,"01234567",pair);got!=teacherSetupRequired||calls!=expectedCalls{t.Fatal("replay accepted")}
		})
	}
}
func TestTeacherEnrollmentQRConcurrentReplay(t *testing.T) {
	setup:=qrFixture(t)
	s,raw,err:=newTeacherQRSession(setup);if err!=nil{t.Fatal(err)}
	var calls,accepted atomic.Int32
	pair:=func(context.Context,usbOnlyPairInput,string)teacherEnrollmentState{calls.Add(1);return teacherRegistered}
	var wg sync.WaitGroup
	for i:=0;i<32;i++ { wg.Add(1);go func(){defer wg.Done();if s.enroll(context.Background(),raw,setup,"01234567",pair)==teacherRegistered{accepted.Add(1)}}() }
	wg.Wait()
	if calls.Load()!=1||accepted.Load()!=1{t.Fatal("concurrent replay")}
}
