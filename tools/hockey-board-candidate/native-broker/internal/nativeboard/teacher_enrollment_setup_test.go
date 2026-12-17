package nativeboard

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"
)

func TestTeacherEnrollmentPreparedSetup(t *testing.T) {
	for _, tc := range []struct {
		name string
		want teacherEnrollmentState
		providers, pairs int
	}{
		{"approved", teacherRegistered, 1, 1},
		{"pair-recovery", teacherRecovery, 1, 1},
		{"no-provider", teacherSetupRequired, 0, 0},
		{"no-pair", teacherSetupRequired, 0, 0},
		{"pre-cancel", teacherCancelled, 0, 0},
		{"invalid-code", teacherSetupRequired, 0, 0},
		{"unicode-code", teacherSetupRequired, 0, 0},
		{"provider-error", teacherSetupRequired, 1, 0},
		{"provider-cancel", teacherCancelled, 1, 0},
		{"missing-boot", teacherSetupRequired, 1, 0},
		{"missing-pin", teacherSetupRequired, 1, 0},
		{"wrong-port", teacherSetupRequired, 1, 0},
		{"public-endpoint", teacherSetupRequired, 1, 0},
		{"bad-board", teacherSetupRequired, 1, 0},
		{"bad-class", teacherSetupRequired, 1, 0},
		{"bad-owner", teacherSetupRequired, 1, 0},
		{"bad-serial", teacherSetupRequired, 1, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			setup := teacherApprovedSetup{
				Endpoint: "192.168.72.3:28864",
				Pin: strings.Repeat("a",64), BoardID: strings.Repeat("b",48),
				ClassID: "class-1", Boot: strings.Repeat("c",48),
				ADB: pairADB{PID:1234,Port:5037,Path:filepath.Join(t.TempDir(),"adb.exe"),Pin:strings.Repeat("d",64),Serial:"SYNTHETIC123"},
			}
			code := "01234567"
			providers,pairs := 0,0
			var provider teacherSetupProvider = func(got context.Context)(teacherApprovedSetup,error){
				providers++
				if got != ctx {t.Fatal("unexpected provider context")}
				switch tc.name {
				case "provider-error": return setup,errors.New("fixture")
				case "provider-cancel": cancel()
				case "missing-boot": setup.Boot=""
				case "missing-pin": setup.Pin=""
				case "wrong-port": setup.Endpoint="192.168.72.3:28866"
				case "public-endpoint": setup.Endpoint="198.51.100.7:28864"
				case "bad-board": setup.BoardID="different"
				case "bad-class": setup.ClassID="class / other"
				case "bad-owner": setup.ADB.PID=0
				case "bad-serial": setup.ADB.Serial=""
				}
				return setup,nil
			}
			var pair teacherPreparedPair = func(got context.Context, q usbOnlyPairInput, boot string)teacherEnrollmentState{
				pairs++
				if got!=ctx||q.Endpoint!=setup.Endpoint||q.Pin!=setup.Pin||q.BoardID!=setup.BoardID||q.ClassID!=setup.ClassID||q.ADB!=setup.ADB||q.Code!=code||boot!=setup.Boot {t.Fatal("setup changed")}
				if tc.name=="pair-recovery"{return teacherRecovery}
				return teacherRegistered
			}
			switch tc.name {
			case "no-provider": provider=nil
			case "no-pair": pair=nil
			case "pre-cancel": cancel()
			case "invalid-code": code="123"
			case "unicode-code": code="１２３４５６７８"
			}
			got:=runTeacherPreparedEnrollment(ctx,code,provider,pair)
			if got!=tc.want||providers!=tc.providers||pairs!=tc.pairs{t.Fatalf("state=%s providers=%d pairs=%d",got,providers,pairs)}
		})
	}
}
