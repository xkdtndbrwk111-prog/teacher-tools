//go:build macstandin

package nativeboard

import "encoding/json"

// Test-only proof for a dropped reply: the exact sealed request is a command,
// and its authenticated reply identifies the same boot, command, room, action,
// and committed state. Never log raw request, reply, key or session.
func macCommittedReply(c *minimalClient, request, response []byte, action string) bool {
 if c==nil{return false}
 plain,e:=minimalOpen(c.send,c.aad(),request);if e!=nil{return false};defer clear(plain)
 var q minimalRequest
 if json.Unmarshal(plain,&q)!=nil||q.Kind!="command"||q.Action!=action||!hexN(q.ID,48)||!hexN(q.Command,48)||q.Epoch==nil||*q.Epoch==0{return false}
 if action!="setup"&&action!="ready"&&action!="start"{return false}
 reply,e:=minimalOpen(c.recv,c.aad(),response);if e!=nil{return false};defer clear(reply)
 var v minimalReply
 if minimalDecode(reply,&v)!=nil||v.ID!=q.ID||v.Status!="ok"||v.Receipt==nil||v.State!=nil||v.Fence!=nil{return false}
 receipt,e:=c.validateReceipt(*v.Receipt,q.Command)
 return e==nil&&receipt.State=="committed"&&receipt.RoomID==q.Room&&receipt.Action==q.Action
}
