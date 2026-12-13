package main

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"strconv"
	"time"
)

const gameControlPath="/pool/v1/control"

type ControlReceipt struct {
	CommandID string `json:"commandId"`
	Server string `json:"server"`
	Room string `json:"room"`
	Action string `json:"action"`
	HostBoot string `json:"hostBoot"`
	PayloadSHA256 string `json:"payloadSha256"`
	Status string `json:"status"`
	Payload json.RawMessage `json:"payload,omitempty"`
}
type controlRequest struct {
	Schema int `json:"schema"`
	ServerID string `json:"serverId"`
	HostBoot string `json:"hostBoot"`
	CommandID string `json:"commandId"`
	Nonce string `json:"nonce"`
	IssuedAt int64 `json:"issuedAt"`
	ExpiresAt int64 `json:"expiresAt"`
	Action string `json:"action"`
	ReservationID string `json:"reservationId"`
	Payload json.RawMessage `json:"payload"`
	PayloadSHA256 string `json:"payloadSha256"`
	MAC string `json:"mac"`
}
type controlResponse struct {
	Schema int `json:"schema"`
	ServerID string `json:"serverId"`
	HostBoot string `json:"hostBoot"`
	CommandID string `json:"commandId"`
	Status string `json:"status"`
	Payload json.RawMessage `json:"payload"`
	PayloadSHA256 string `json:"payloadSha256"`
	MAC string `json:"mac"`
	RequestMAC string `json:"requestMac"`
}
func validControlEndpoint(addr string,allowLoopback ...bool) bool {
	h,p,e:=net.SplitHostPort(addr);if e!=nil{return false}
	ip,e:=netip.ParseAddr(h);n,ne:=strconv.Atoi(p)
	allowed:=e==nil&&ip.Is4()&&ip.IsPrivate()
	if !allowed&&len(allowLoopback)>0&&allowLoopback[0]&&e==nil{allowed=ip.IsLoopback()}
	return allowed&&ne==nil&&n>=1024&&n<=65535&&strconv.Itoa(n)==p
}
func randomControlID()(string,error){var b [24]byte;if _,e:=rand.Read(b[:]);e!=nil{return "",e};return hex.EncodeToString(b[:]),nil}
func controlDigest(raw []byte)string{h:=sha256.Sum256(raw);return hex.EncodeToString(h[:])}
func signControlRequest(q *controlRequest,key []byte)error{
	if len(key)!=32||q.Schema!=1||!hex48(q.CommandID)||!hex48(q.Nonce)||!hex48(q.HostBoot)||!validID(q.ServerID)||!hex48(q.ReservationID)||len(q.Payload)==0||q.Payload[0]!='{'||!json.Valid(q.Payload){return errors.New("invalid control request")}
	q.PayloadSHA256=controlDigest(q.Payload)
	canonical,e:=json.Marshal([]any{"hoja-pool-control-v1","POST",gameControlPath,q.Schema,q.ServerID,q.HostBoot,q.CommandID,q.Nonce,q.IssuedAt,q.ExpiresAt,q.Action,q.ReservationID,q.PayloadSHA256});if e!=nil{return e}
	m:=hmac.New(sha256.New,key);_,_=m.Write(canonical);q.MAC=hex.EncodeToString(m.Sum(nil));return nil
}
func verifyBoundControlResponse(raw,key []byte,q controlRequest)(controlResponse,error){
	bad:=func()(controlResponse,error){return controlResponse{},errors.New("invalid bound game-control response")}
	if len(raw)==0||len(raw)>140000||len(key)!=32||!hex64(q.MAC)||uniqueControlJSON(raw)!=nil{return bad()}
	var fields map[string]json.RawMessage;if json.Unmarshal(raw,&fields)!=nil||len(fields)!=9{return bad()}
	allowed:=map[string]bool{"schema":true,"serverId":true,"hostBoot":true,"commandId":true,"status":true,"payload":true,"payloadSha256":true,"mac":true,"requestMac":true}
	for k:=range fields{if !allowed[k]{return bad()}}
	var r controlResponse;d:=json.NewDecoder(bytes.NewReader(raw));d.DisallowUnknownFields()
	if d.Decode(&r)!=nil||d.Decode(new(any))!=io.EOF||r.Schema!=1||r.ServerID!=q.ServerID||r.HostBoot!=q.HostBoot||r.CommandID!=q.CommandID||r.RequestMAC!=q.MAC||r.Status==""||len(r.Status)>32||len(r.Payload)==0||len(r.Payload)>131072||r.Payload[0]!='{'||!hex64(r.PayloadSHA256)||!hex64(r.MAC){return bad()}
	if controlDigest(r.Payload)!=r.PayloadSHA256{return bad()}
	canonical,e:=json.Marshal([]any{"hoja-pool-control-response-v1",r.Schema,r.ServerID,r.HostBoot,r.CommandID,r.Status,r.PayloadSHA256,r.RequestMAC});if e!=nil{return bad()}
	m:=hmac.New(sha256.New,key);_,_=m.Write(canonical);given,e:=hex.DecodeString(r.MAC);if e!=nil||!hmac.Equal(given,m.Sum(nil)){return bad()}
	return r,nil
}
func uniqueControlJSON(raw []byte)error{
	d:=json.NewDecoder(bytes.NewReader(raw));d.UseNumber()
	var walk func()error
	walk=func()error{
		t,e:=d.Token();if e!=nil{return e};delim,ok:=t.(json.Delim);if !ok{return nil}
		switch delim{
		case '{':
			seen:=map[string]bool{};for d.More(){k,e:=d.Token();if e!=nil{return e};s,ok:=k.(string);if !ok||seen[s]{return errors.New("duplicate JSON key")};seen[s]=true;if e=walk();e!=nil{return e}}
			end,e:=d.Token();if e!=nil||end!=json.Delim('}'){return errors.New("invalid JSON object")}
		case '[':
			for d.More(){if e:=walk();e!=nil{return e}};end,e:=d.Token();if e!=nil||end!=json.Delim(']'){return errors.New("invalid JSON array")}
		default:return errors.New("invalid JSON delimiter")
		};return nil
	}
	if e:=walk();e!=nil{return e};if _,e:=d.Token();e!=io.EOF{return errors.New("trailing JSON")};return nil
}
func validControlReceipt(r ControlReceipt)bool{
	if !hex48(r.CommandID)||!validID(r.Server)||!hex48(r.Room)||!hex48(r.HostBoot)||!hex64(r.PayloadSHA256){return false}
	switch r.Action{case "setup","prepare","resultAck":default:return false}
	switch r.Status{case "pending":return len(r.Payload)==0;case "ok","rejected":return len(r.Payload)>0&&len(r.Payload)<=131072&&json.Valid(r.Payload);default:return false}
}
func (m *Main) callGameControl(server,room,action string,payload json.RawMessage,commandID string,expected ...Session)(controlResponse,error){
	var zero controlResponse
	m.mu.RLock();sess,ok:=m.sessions[server];en,found:=m.cfg.Servers[server];now:=m.now();m.mu.RUnlock()
	if !ok||!found||!m.liveAt(sess,now)||!validControlEndpoint(en.ControlEndpoint,m.cfg.AllowLoopback){return zero,errors.New("game control host offline or not enrolled")}
	if len(expected)>0&&(sess.Boot!=expected[0].Boot||sess.Epoch!=expected[0].Epoch||sess.Endpoint!=expected[0].Endpoint){return zero,errors.New("host identity changed before control request")}
	studentHost,studentPort,err:=net.SplitHostPort(sess.Endpoint);if err!=nil{return zero,errors.New("invalid authenticated student endpoint")}
	controlHost,controlPort,err:=net.SplitHostPort(en.ControlEndpoint);if err!=nil||controlHost!=studentHost||controlPort==studentPort{return zero,errors.New("control endpoint does not match authenticated host")}
	key,err:=base64.StdEncoding.DecodeString(en.ControlSecret);if err!=nil||len(key)!=32{return zero,errors.New("invalid game control key")}
	if len(payload)==0||payload[0]!='{'||len(payload)>65536||!json.Valid(payload){return zero,errors.New("invalid game control payload")}
	if commandID==""{commandID,err=randomControlID();if err!=nil{return zero,err}}
	nonce,err:=randomControlID();if err!=nil{return zero,err}
	q:=controlRequest{Schema:1,ServerID:server,HostBoot:sess.Boot,CommandID:commandID,Nonce:nonce,IssuedAt:now.UnixMilli(),ExpiresAt:now.Add(4*time.Second).UnixMilli(),Action:action,ReservationID:room,Payload:append(json.RawMessage(nil),payload...)}
	if err=signControlRequest(&q,key);err!=nil{return zero,err}
	body,err:=json.Marshal(q);if err!=nil{return zero,err}
	pin,err:=hex.DecodeString(en.ControlPin);if err!=nil||len(pin)!=32{return zero,errors.New("invalid game control certificate pin")}
	transport:=&http.Transport{Proxy:nil,DisableKeepAlives:true,TLSHandshakeTimeout:2*time.Second,ResponseHeaderTimeout:3*time.Second,TLSClientConfig:&tls.Config{MinVersion:tls.VersionTLS12,InsecureSkipVerify:true,ServerName:controlHost,VerifyConnection:func(cs tls.ConnectionState)error{
		if len(cs.PeerCertificates)==0{return errors.New("missing game control certificate")}
		cert:=cs.PeerCertificates[0];if cert.VerifyHostname(controlHost)!=nil||now.Before(cert.NotBefore)||!now.Before(cert.NotAfter){return errors.New("game control certificate identity invalid")}
		sum:=sha256.Sum256(cert.Raw);if !hmac.Equal(sum[:],pin){return errors.New("game control certificate pin mismatch")};return nil
	}}}
	client:=&http.Client{Transport:transport,Timeout:4*time.Second,CheckRedirect:func(*http.Request,[]*http.Request)error{return errors.New("game control redirect denied")}}
	defer transport.CloseIdleConnections()
	ctx,cancel:=context.WithTimeout(context.Background(),4*time.Second);defer cancel()
	req,err:=http.NewRequestWithContext(ctx,"POST","https://"+en.ControlEndpoint+gameControlPath,bytes.NewReader(body));if err!=nil{return zero,err}
	req.Header.Set("Content-Type","application/json")
	res,err:=client.Do(req);if err!=nil{return zero,fmt.Errorf("game control unavailable: %w",err)};defer res.Body.Close()
	raw,err:=io.ReadAll(io.LimitReader(res.Body,140001));if err!=nil||len(raw)>140000||res.StatusCode!=200{return zero,errors.New("game control HTTP response rejected")}
	response,err:=verifyBoundControlResponse(raw,key,q);if err!=nil{return zero,err};m.mu.RLock();current:=m.sessions[server];live:=m.liveLocked(server);m.mu.RUnlock();if !live||current.Boot!=sess.Boot||current.Epoch!=sess.Epoch||current.Endpoint!=sess.Endpoint{return zero,errors.New("host identity changed during control request")};return response,nil
}
func (m *Main) liveAt(s Session,now time.Time)bool{return now.UnixMilli()>=s.Seen&&now.UnixMilli()-s.Seen<=15000}
func canonicalControlPayload(v any)(json.RawMessage,error){b,e:=json.Marshal(v);return json.RawMessage(b),e}
func parseControlAccepted(p json.RawMessage)bool{var v struct{Accepted bool `json:"accepted"`};return json.Unmarshal(p,&v)==nil&&v.Accepted}
func controlError(status string)error{return fmt.Errorf("game control action %s",status)}
func controlSessionID(p json.RawMessage)(string,error){var v struct{SessionID string `json:"sessionId"`};if json.Unmarshal(p,&v)!=nil||!hex48(v.SessionID){return "",errors.New("invalid game control session receipt")};return v.SessionID,nil}
func controlResultID(session string)string{return session+"-1"}
func controlNow()time.Time{return time.Now()}