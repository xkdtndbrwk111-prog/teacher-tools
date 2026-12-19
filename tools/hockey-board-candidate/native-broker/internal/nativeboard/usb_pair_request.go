package nativeboard

import (
 "context"
 "errors"
 "strings"
 "time"
)

// USB auto-pairing (PO 2026-12-20), board side of the P5 contract
// (P5 7717be82, shared notes usb-auto-pairing-contract-20261220.md):
//
//   POST /board/v1/pair/usb-request           body {"boardId":"<48 hex>"}
//     200 {"requestId":"<48 hex>","claim":"<64 hex>","state":"waiting-phone","expiresIn":120}
//     409 pairing busy (another USB request or a code window is open)
//     403 pairing unavailable, 400 bad body; 404/405 phone app without USB requests
//   GET  /board/v1/pair/usb-request/<requestId>
//     200 {"state":"waiting-phone|approved|rejected|expired"} (unknown id = expired)
//   then the existing POST /board/v1/pair/claim {"requestId","claim"}.
//
// Sent only over the approved ADB forward to the phone loopback listener,
// pinned to P5's certificate (same client as every board request). The body
// is the board's public identity only. The claim secret stays in memory and
// is sent unchanged at claim; it is never printed, logged or saved. The phone
// shows its own replace dialog if the class already has a board.
const usbPairPath="pair/usb-request"

func(c *Client)RequestUSBPair(ctx context.Context)(PairRequest,error){
 var out PairRequest
 e:=c.call(ctx,usbPairPath,map[string]string{"boardId":c.credential.BoardID},false,&out)
 if e==nil&&(!hexN(out.RequestID,48)||!hexN(out.Claim,64)){e=errors.New("invalid usb pair response")}
 return out,e
}
var usbPairStates=map[string]bool{"waiting-phone":true,"approved":true,"rejected":true,"expired":true}
func(c *Client)USBPairStatus(ctx context.Context,requestID string)(string,error){
 if !hexN(requestID,48){return "",errors.New("invalid usb pair request")}
 var v struct{RequestID string `json:"requestId"`;State string `json:"state"`}
 if e:=c.call(ctx,usbPairPath+"/"+requestID,nil,false,&v);e!=nil{return "",e}
 if (v.RequestID!=""&&v.RequestID!=requestID)||!usbPairStates[v.State]{return "",errors.New("invalid usb pair status")}
 return v.State,nil
}
func usbPairRequestStage(e error)error{
 var h HTTPError
 if errors.As(e,&h){
  switch h.Status{
  case 409:return pairStage(PairStagePhoneBusy)
  case 404,405:return pairStage(PairStagePhoneUpdate)
  }
  return pairStage(PairStageFailed)
 }
 return pairStage(PairStageP5)
}
// Hook (PO decision pending, not built): a further confirmation of the
// request to the phone app after usb-request succeeds, e.g. a fixed shell
// broadcast of the request ID. nil = none; an error ends pairing (P5 drops
// the unconfirmed request at expiry).
var usbPairConfirmRequest func(ctx context.Context,requestID string)error
// Polls until the phone decides. Only "approved" leads to the one claim;
// a claim P5 answered but the board rejects is final. Transport errors are
// retried inside the window (the phone may be busy); timeout = no approval.
func awaitUSBPairApproval(window context.Context,client *Client,req PairRequest)(Credential,error){
 if usbPairConfirmRequest!=nil{if e:=usbPairConfirmRequest(window,req.RequestID);e!=nil{return Credential{},pairStage(PairStageFailed)}}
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
  case e!=nil&&errors.As(e,&h)&&h.Status==404:return Credential{},pairStage(PairStageExpired)
  }
  select{case <-window.Done():return Credential{},pairStage(PairStageApproval);case <-time.After(usbOnlyClaimPoll):}
 }
}
