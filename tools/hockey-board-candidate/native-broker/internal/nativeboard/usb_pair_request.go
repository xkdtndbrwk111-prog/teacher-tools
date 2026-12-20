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
// Shell attestation (PO 2026-12-20, P5 bc6bf3b5 / phone 6ac9435c): right
// after the 200 the board sends the request ID, and only the ID, to the phone
// app with a fixed adb shell broadcast on the approved serial. The app shows
// the request only for an ID received that way. "Broadcast completed" proves
// nothing: the request is attested when P5 still reports waiting-phone after
// its grace (usbAttestGrace); an unattested request expires before that. One
// new request + broadcast is the single retry; then the teacher is asked to
// check the phone app (PAIR_PHONE_CHECK). There is no path without it.
var(
 usbAttestSettle=12*time.Second  // P5 drops unattested requests after 10 s
 usbAttestRetryDelay=2*time.Second
)
const usbAttestAttempts=2
func usbPairWithAttestation(ctx context.Context,client *Client,attest func(context.Context,string)error,requested func(string))(Credential,error){
 if attest==nil{return Credential{},pairStage(PairStageFailed)}
 window,cancel:=context.WithTimeout(ctx,usbOnlyClaimWindow);defer cancel()
 for attempt:=0;attempt<usbAttestAttempts;attempt++{
  if attempt>0{select{case <-window.Done():return Credential{},pairStage(PairStageApproval);case <-time.After(usbAttestRetryDelay):}}
  req,e:=client.RequestUSBPair(window);if e!=nil{return Credential{},usbPairRequestStage(e)}
  started:=time.Now()
  if requested!=nil{requested(req.RequestID)}
  bctx,bcancel:=context.WithTimeout(window,10*time.Second);e=attest(bctx,req.RequestID);bcancel()
  if e!=nil{continue}
  claimed,attested,e:=awaitUSBPairApproval(window,client,req,started)
  if e==nil{return claimed,nil}
  if attested||PairStage(e)!=PairStageExpired{return Credential{},e}
 }
 return Credential{},pairStage(PairStagePhoneCheck)
}
// Polls until the phone decides. Only "approved" leads to the one claim;
// a claim P5 answered but the board rejects is final. Transport errors are
// retried inside the window (the phone may be busy); timeout = no approval.
// attested: waiting-phone was still reported after the attestation grace.
func awaitUSBPairApproval(window context.Context,client *Client,req PairRequest,started time.Time)(Credential,bool,error){
 attested:=false
 for{
  st,e:=client.USBPairStatus(window,req.RequestID)
  var h HTTPError
  switch{
  case e==nil&&st=="waiting-phone":if time.Since(started)>=usbAttestSettle{attested=true}
  case e==nil&&st=="approved":
   claimed,ce:=client.ClaimPair(window,req)
   if ce==nil{return claimed,true,nil}
   if strings.Contains(ce.Error(),"claimed board identity")||errors.As(ce,&h){return Credential{},true,pairStage(PairStageFailed)}
  case e==nil&&st=="rejected":return Credential{},true,pairStage(PairStageRejected)
  case e==nil&&st=="expired":return Credential{},attested,pairStage(PairStageExpired)
  case e!=nil&&errors.As(e,&h)&&h.Status==404:return Credential{},attested,pairStage(PairStageExpired)
  }
  select{case <-window.Done():return Credential{},attested,pairStage(PairStageApproval);case <-time.After(usbOnlyClaimPoll):}
 }
}
// The fixed broadcast for one request ID on the approved serial. Output is
// checked only for adb/am errors; delivery is proven by the P5 state.
func attestUSBPairRequest(ctx context.Context,run adbRun,serial,requestID string)error{
 if run==nil||!adbSafeSerial(serial)||!hexN(requestID,48){return errors.New("attestation unavailable")}
 out,e:=run(ctx,"-s",serial,"hoja-pair-attest",requestID);if e!=nil{return errors.New("attestation not sent")}
 if strings.Contains(out,"Error")||strings.Contains(out,"Exception")||!strings.Contains(out,"Broadcast completed"){return errors.New("attestation not sent")}
 return nil
}
