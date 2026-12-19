package nativeboard

import (
 "context"
 "errors"
 "strings"
 "time"
)

// USB auto-pairing (PO 2026-12-20), board side of the contract with P5:
//
//   POST /board/v1/pair/usb-request           body {"boardId":"<48 hex>"}
//     200 {"requestId":"<48 hex>","claim":"<64 hex>"}   phone shows the request
//     409 this class already has a board (replace it on the phone first)
//     404/405 phone app without USB registration
//   GET  /board/v1/pair/usb-request/<requestId>
//     200 {"requestId":"<same>","state":"pending|approved|rejected|expired|replace-required"}
//     404 unknown or expired request
//   then the existing POST /board/v1/pair/claim {"requestId","claim"}.
//
// Sent only over the approved ADB forward to the phone loopback board
// listener, pinned to P5's certificate (same client as every board request).
// The body is the board's public identity only, as the code request today;
// no code, token, key or class secret. The phone approval gates the claim.
const usbPairPath="pair/usb-request"

func(c *Client)RequestUSBPair(ctx context.Context)(PairRequest,error){
 var out PairRequest
 e:=c.call(ctx,usbPairPath,map[string]string{"boardId":c.credential.BoardID},false,&out)
 if e==nil&&(!hexN(out.RequestID,48)||!hexN(out.Claim,64)){e=errors.New("invalid usb pair response")}
 return out,e
}
var usbPairStates=map[string]bool{"pending":true,"approved":true,"rejected":true,"expired":true,"replace-required":true}
func(c *Client)USBPairStatus(ctx context.Context,requestID string)(string,error){
 if !hexN(requestID,48){return "",errors.New("invalid usb pair request")}
 var v struct{RequestID string `json:"requestId"`;State string `json:"state"`}
 if e:=c.call(ctx,usbPairPath+"/"+requestID,nil,false,&v);e!=nil{return "",e}
 if v.RequestID!=requestID||!usbPairStates[v.State]{return "",errors.New("invalid usb pair status")}
 return v.State,nil
}
func usbPairRequestStage(e error)error{
 var h HTTPError
 if errors.As(e,&h){
  switch h.Status{
  case 409:return pairStage(PairStageReplace)
  case 404,405:return pairStage(PairStagePhoneUpdate)
  }
  return pairStage(PairStageFailed)
 }
 return pairStage(PairStageP5)
}
// Polls until the phone decides. Only "approved" leads to the one claim;
// a claim P5 answered but the board rejects is final. Transport errors are
// retried inside the window (the phone may be busy); timeout = no approval.
func awaitUSBPairApproval(window context.Context,client *Client,req PairRequest)(Credential,error){
 for{
  st,e:=client.USBPairStatus(window,req.RequestID)
  var h HTTPError
  switch{
  case e==nil&&st=="approved":
   claimed,ce:=client.ClaimPair(window,req)
   if ce==nil{return claimed,nil}
   if strings.Contains(ce.Error(),"claimed board identity")||errors.As(ce,&h){return Credential{},pairStage(PairStageFailed)}
  case e==nil&&st=="rejected":return Credential{},pairStage(PairStageRejected)
  case e==nil&&st=="expired":return Credential{},pairStage(PairStageExpired)
  case e==nil&&st=="replace-required":return Credential{},pairStage(PairStageReplace)
  case e!=nil&&errors.As(e,&h)&&h.Status==404:return Credential{},pairStage(PairStageExpired)
  }
  select{case <-window.Done():return Credential{},pairStage(PairStageApproval);case <-time.After(usbOnlyClaimPoll):}
 }
}
