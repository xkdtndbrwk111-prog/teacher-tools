// Package relay defines a synthetic-only candidate wire contract.
// It is not a network client, authentication, authorization, P5 adapter,
// durable receipt store, or permission to transfer real classroom data.
package relay

import (
 "bytes"
 "encoding/hex"
 "encoding/json"
 "errors"
 "io"
 "strings"
 "unicode/utf8"
)

const MaxFrame=2048
const Version=1
type Frame struct {
 V int
 Kind string
 SessionID string
 CommandID string
 RoomID string
 Boot string
 Revision uint64
 Action string
 Game string
 Seats int
 DurationMS int
 Status string
}
func id(s string)bool{
 if len(s)!=48||strings.ToLower(s)!=s{return false}
 _,e:=hex.DecodeString(s);return e==nil
}
func game(s string,seats,ms int)bool{
 switch s{
 case "puzzle-bubble":return seats>=2&&seats<=22&&ms>=10000&&ms<=300000
 case "air-hockey":return seats>=2&&seats<=22&&seats%2==0&&ms==90000
 }
 return false
}
func rawObject(b []byte)(map[string]json.RawMessage,error){
 if len(b)==0||len(b)>MaxFrame||!utf8.Valid(b){return nil,errors.New("invalid frame")}
 d:=json.NewDecoder(bytes.NewReader(b));t,e:=d.Token();if e!=nil||t!=json.Delim('{'){return nil,errors.New("invalid frame")}
 m:=map[string]json.RawMessage{}
 for d.More(){t,e=d.Token();k,ok:=t.(string);if e!=nil||!ok||k==""{return nil,errors.New("invalid field")};if _,ok=m[k];ok{return nil,errors.New("duplicate field")};var v json.RawMessage;if d.Decode(&v)!=nil{return nil,errors.New("invalid value")};m[k]=v}
 t,e=d.Token();if e!=nil||t!=json.Delim('}')||d.Decode(new(any))!=io.EOF{return nil,errors.New("invalid frame")};return m,nil
}
func Decode(b []byte)(Frame,error){
 fail:=errors.New("unsupported or invalid relay frame")
 var f Frame;m,e:=rawObject(b);if e!=nil{return f,fail}
 take:=func(k string,dst any)bool{v,ok:=m[k];if !ok||bytes.Equal(v,[]byte("null"))||json.Unmarshal(v,dst)!=nil{return false};delete(m,k);return true}
 if !take("v",&f.V)||f.V!=Version||!take("kind",&f.Kind)||!take("sessionId",&f.SessionID)||!id(f.SessionID)||!take("commandId",&f.CommandID)||!id(f.CommandID){return Frame{},fail}
 switch f.Kind{
 case "ping":
 case "pong":
 case "command":
  if !take("action",&f.Action)||!take("boot",&f.Boot)||!id(f.Boot)||!take("revision",&f.Revision)||f.Revision==0||f.Revision>9007199254740991{return Frame{},fail}
  switch f.Action{
  case "open":
   if !take("game",&f.Game)||!take("seats",&f.Seats)||!take("durationMs",&f.DurationMS)||!game(f.Game,f.Seats,f.DurationMS){return Frame{},fail}
  case "setup","ready","start":
   if !take("roomId",&f.RoomID)||!id(f.RoomID){return Frame{},fail}
  default:return Frame{},fail
  }
 case "receipt-query":
 case "receipt":
  if !take("boot",&f.Boot)||!id(f.Boot)||!take("status",&f.Status){return Frame{},fail}
  switch f.Status{
  case "pending","committed":
   if !take("roomId",&f.RoomID)||!id(f.RoomID)||!take("action",&f.Action){return Frame{},fail}
   switch f.Action{case "open","setup","ready","start":default:return Frame{},fail}
  case "missing","abandoned":
  default:return Frame{},fail
  }
 default:return Frame{},fail
 }
 if len(m)!=0{return Frame{},fail}
 return f,nil
}
