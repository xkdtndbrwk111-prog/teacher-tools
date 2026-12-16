package main

import (
 "errors"
 "fmt"
 "net"
 "testing"
)
func TestRelayFailureStageSanitized(t *testing.T) {
 for _,v := range []struct{err error; want string}{
 {fmt.Errorf("wrapped: %w",&net.DNSError{Err:"sensitive",Name:"secret.example"}),"dns"},
 {errors.New("secret raw error"),"connect_or_tls"},
 } {
 if got:=relayFailureStage(classifyRelayDial(v.err));got!=v.want{t.Fatalf("stage %q, want %q",got,v.want)}
 }
 for e,w:=range map[error]string{errRelayUpgrade:"upgrade",errRelayJoin:"join",errPrivateRelay:"session_or_stream"}{
 if got:=relayFailureStage(e);got!=w{t.Fatalf("stage %q, want %q",got,w)}
 }
}
