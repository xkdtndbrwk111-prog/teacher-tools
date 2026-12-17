package nativeboard

import (
	"context"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

func TestTeacherEnrollmentCandidate(t *testing.T) {
	for _, tc := range []struct {
		name, failure string
		want teacherEnrollmentState
		requests, claims, commits int32
	}{
		{"success", "", teacherRegistered, 1, 1, 1},
		{"cancel before request", "pre-cancel", teacherCancelled, 0, 0, 0},
		{"cancel after request", "cancel", teacherRecovery, 1, 0, 0},
		{"missing trusted boot", "no-boot", teacherSetupRequired, 0, 0, 0},
		{"wrong pin", "pin", teacherRecovery, 0, 0, 0},
		{"request failure", "request", teacherRecovery, 1, 0, 0},
		{"claim 403", "denied", teacherRecovery, 1, 1, 0},
		{"lost claim reply", "lost", teacherRecovery, 1, 1, 0},
		{"different class", "class", teacherRecovery, 1, 1, 0},
		{"different board", "board", teacherRecovery, 1, 1, 0},
		{"commit failure", "commit", teacherRecovery, 1, 1, 1},
		{"me failure", "me", teacherRecovery, 1, 1, 1},
		{"wrong boot", "boot", teacherRecovery, 1, 1, 1},
		{"seal failure", "seal", teacherRecovery, 1, 1, 1},
		{"existing profile", "existing", teacherRecovery, 0, 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const ip = "192.168.72.3"
			cert := privateBoardTLS(t, ip, false)
			sum := sha256.Sum256(cert.Certificate[0])
			board, boot, token := strings.Repeat("a", 48), strings.Repeat("b", 48), strings.Repeat("c", 64)
			q := usbOnlyPairInput{Endpoint: ip+":28864", Pin: hex.EncodeToString(sum[:]), BoardID: board, ClassID: "class-1", Code: "01234567",
				ADB: pairADB{PID: 1234, Port: 5037, Path: filepath.Join(t.TempDir(), "adb.exe"), Pin: strings.Repeat("d", 64), Serial: "SYNTHETIC123"}}
			var requests, claims, commits atomic.Int32
			var approved atomic.Bool
			s := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request) {
				switch r.URL.Path {
				case "/board/v1/pair/request":
					requests.Add(1)
					if tc.failure=="request" {http.Error(w,"unavailable",403);return}
					_ = json.NewEncoder(w).Encode(PairRequest{strings.Repeat("e",48),strings.Repeat("f",64)})
				case "/board/v1/pair/claim":
					claims.Add(1)
					if !approved.Load() || tc.failure=="denied" {http.Error(w,"unavailable",403);return}
					if tc.failure=="lost" {c,_,e:=w.(http.Hijacker).Hijack();if e==nil{_ = c.Close()};return}
					b, cls := board,"class-1"
					if tc.failure=="class" {cls="other"}
					if tc.failure=="board" {b=strings.Repeat("1",48)}
					_ = json.NewEncoder(w).Encode(map[string]string{"token":token,"boardId":b,"classId":cls,"classLabel":"Synthetic"})
				case "/board/v1/me":
					if commits.Load()!=1 || tc.failure=="me" || r.Header.Get("Authorization")!="Bearer "+token {http.Error(w,"denied",403);return}
					_ = json.NewEncoder(w).Encode(Identity{board,"class-1","Synthetic"})
				case "/board/v1/current":
					b:=boot;if tc.failure=="boot"{b=strings.Repeat("2",48)}
					_ = json.NewEncoder(w).Encode(map[string]any{"kind":"board-current-v1","p5Boot":b,"revision":1,"expectedRevision":1,"controlReady":true,"room":nil,"rooms":[]any{},"pending":[]any{}})
				default: http.NotFound(w,r)
				}
			}))
			s.TLS=&tls.Config{Certificates:[]tls.Certificate{cert}};s.StartTLS();defer s.Close()
			link:=&testBoardLink{server:s.Listener.Addr().String()}
			root,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil{t.Fatal(e)}
			profile:=filepath.Join(root,teacherProfileName);if e=os.Mkdir(profile,0700);e!=nil{t.Fatal(e)}
			if tc.failure=="existing" {if e=os.WriteFile(filepath.Join(profile,"board.dat"),[]byte("sentinel"),0600);e!=nil{t.Fatal(e)}}
			if tc.failure=="no-boot"{boot=""}
			if tc.failure=="pin"{q.Pin=strings.Repeat("0",64)}
			ctx,cancel:=context.WithCancel(context.Background());defer cancel()
			if tc.failure=="pre-cancel"{cancel()}
			confirm:=func(_ context.Context,b,cls string)bool{
				if b!=board || cls!="class-1" || requests.Load()!=1 || claims.Load()!=0 {t.Fatal("incorrect confirmation scope/order")}
				if tc.failure=="cancel"{return false}
				approved.Store(true);return true
			}
			commit:=func(c Credential,p usbOnlyProfile)error{
				commits.Add(1)
				if c.Token!=token || !p.valid(c){t.Fatal("invalid protected-commit input")}
				if tc.failure=="commit"{return errors.New("fixture failure")};return nil
			}
			seal:=func(c Credential,p usbOnlyProfile,b string)error{if c.Token!=token || !p.valid(c) || b!=boot {t.Fatal("invalid seal input")};if tc.failure=="seal"{return errors.New("fixture seal failure")};return nil}
			got:=teacherPairOnce(ctx,profile,q,boot,link,confirm,commit,seal)
			if got!=tc.want || requests.Load()!=tc.requests || claims.Load()!=tc.claims || commits.Load()!=tc.commits {
				t.Fatalf("state=%s request=%d claim=%d commit=%d",got,requests.Load(),claims.Load(),commits.Load())
			}
			if tc.failure=="existing" {v,e:=os.ReadFile(filepath.Join(profile,"board.dat"));if e!=nil || string(v)!="sentinel"{t.Fatal("existing profile changed")}}
			if tc.want==teacherRegistered || (tc.want==teacherRecovery && tc.failure!="existing") {
				marker,e:=os.ReadFile(filepath.Join(profile,"teacher-enrollment-attempt"))
				wantMarker:="reserved\n"
				if tc.want==teacherRegistered {wantMarker+="verified\n"}
				if e!=nil || string(marker)!=wantMarker {t.Fatal("incorrect durable attempt marker")}
				// Simulated new invocation/restart on the same directory. The
				// reservation prevents a second request even after a lost reply.
				if teacherPairOnce(context.Background(),profile,q,boot,link,confirm,commit,seal)!=teacherRecovery || requests.Load()!=tc.requests || claims.Load()!=tc.claims {t.Fatal("attempt was replayed")}
			}
		})
	}
}

func TestTeacherEnrollmentStartupBootFence(t *testing.T) {
	approved:=strings.Repeat("a",48)
	health:=usbHealth{kind:usbAvailable,state:transportState{Boot:approved}}
	if teacherStartupHealth(health,approved).kind!=usbAvailable {t.Fatal("exact boot refused")}
	if teacherStartupHealth(health,strings.Repeat("b",48)).kind!=usbUnverified {t.Fatal("changed boot accepted")}
	if teacherStartupHealth(health,"").kind!=usbAvailable {t.Fatal("legacy behavior changed")}
	for _,kind:=range []usbHealthKind{usbUnavailable,usbUnverified}{
		if teacherStartupHealth(usbHealth{kind:kind},approved).kind!=kind {t.Fatal("loss classification changed")}
	}
}
