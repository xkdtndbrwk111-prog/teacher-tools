package nativeboard

import (
 "context"
 "crypto/rand"
 "crypto/sha256"
 "encoding/hex"
 "errors"
 "sync"
 "time"
)

// Candidate protocol with P5 teacherQR opt-in. QR contains a public
// commitment; the actual randomly generated proof stays in this native
// object and is transmitted only through the independently pinned board link.
type teacherQRProofOffer struct{
 mu sync.Mutex
 setup teacherApprovedSetup
 proof string
 deadline time.Time
 closed bool
}
func validQRSetup(s teacherApprovedSetup)bool{
 return validTeacherPairInputs(usbOnlyPairInput{Endpoint:s.Endpoint,Pin:s.Pin,BoardID:s.BoardID,ClassID:s.ClassID,ADB:s.ADB,Code:"00000000"},s.Boot)
}
func teacherQRCommitment(proof string,s teacherApprovedSetup)string{
 digest:=sha256.Sum256([]byte(teacherQRPrefix+proof+":"+s.BoardID+":"+s.ClassID+":"+s.Boot))
 return teacherQRPrefix+hex.EncodeToString(digest[:])
}
func newTeacherQRProofOffer(s teacherApprovedSetup)(*teacherQRProofOffer,string,error){
 if !validQRSetup(s){return nil,"",errTeacherQR}
 var raw [32]byte
 if _,e:=rand.Read(raw[:]);e!=nil{return nil,"",errTeacherQR}
 proof:=hex.EncodeToString(raw[:]);clear(raw[:])
 return &teacherQRProofOffer{setup:s,proof:proof,deadline:time.Now().Add(teacherQRTTL)},teacherQRCommitment(proof,s),nil
}
func(o *teacherQRProofOffer) cancel(){
 o.mu.Lock();defer o.mu.Unlock();o.closed=true;o.proof="";o.setup=teacherApprovedSetup{}
}
// Trusted native adapter confirms phone scan/arm and freshly verifies
// approved setup before calling. Consume even when outcome is ambiguous.
// Board-side TTL is independent of the P5 server's 90s scan-arm window.
func(o *teacherQRProofOffer) enroll(ctx context.Context,s teacherApprovedSetup,run func(context.Context,teacherApprovedSetup,string)teacherEnrollmentState)teacherEnrollmentState{
 o.mu.Lock()
 ok:=!o.closed&&time.Now().Before(o.deadline)&&s==o.setup&&validQRSetup(s)&&run!=nil
 proof:=o.proof;deadline:=o.deadline;o.closed=true;o.proof="";o.setup=teacherApprovedSetup{}
 o.mu.Unlock()
 if ctx.Err()!=nil{return teacherCancelled}
 if !ok||!hexN(proof,64){return teacherSetupRequired}
 window,cancel:=context.WithDeadline(ctx,deadline);defer cancel()
 if window.Err()!=nil{return teacherCancelled}
 return run(window,s,proof)
}
func(c *Client) requestTeacherQR(ctx context.Context,s teacherApprovedSetup,proof string)(PairRequest,error){
 var out PairRequest
 if !validQRSetup(s)||!hexN(proof,64)||c.credential!=(Credential{Endpoint:s.Endpoint,Pin:s.Pin,BoardID:s.BoardID}){return out,errors.New("invalid QR pairing input")}
 err:=c.call(ctx,"pair/qr/request",map[string]string{"proof":proof,"boardId":s.BoardID,"classId":s.ClassID,"p5Boot":s.Boot},false,&out)
 if err==nil&&(!hexN(out.RequestID,48)||!hexN(out.Claim,64)){err=errors.New("invalid QR pairing response")}
 return out,err
}
// Same durable attempt marker, explicit phone approval, single claim,
// protected commit and seal. Unlike the preliminary old-code QR candidate,
// verify boot using the authenticated read-only transport/state route;
// /current requires a fence and must not be used before activation.
func teacherPairProofOnce(ctx context.Context,profile string,s teacherApprovedSetup,proof string,link boardLink,confirm func(context.Context,string,string)bool,commit usbOnlyCommit,seal func(Credential,usbOnlyProfile,string)error)teacherEnrollmentState{
 if !validQRSetup(s)||!hexN(proof,64)||link==nil||confirm==nil||commit==nil||seal==nil{return teacherSetupRequired}
 if ctx.Err()!=nil{return teacherCancelled}
 c:=Credential{Endpoint:s.Endpoint,Pin:s.Pin,BoardID:s.BoardID}
 client,e:=newBoardLinkClient(c,link);if e!=nil{return teacherSetupRequired};defer client.Close()
 if !reserveTeacherEnrollment(profile){return teacherRecovery}
 window,cancel:=context.WithTimeout(ctx,teacherQRTTL);defer cancel()
 req,e:=client.requestTeacherQR(window,s,proof);if e!=nil{return teacherRecovery}
 if !confirm(window,s.BoardID,s.ClassID)||window.Err()!=nil{return teacherRecovery}
 claimed,e:=client.ClaimPair(window,req);if e!=nil||claimed.BoardID!=s.BoardID||claimed.ClassID!=s.ClassID||claimed.Token==""{return teacherRecovery}
 a:=s.ADB;p:=usbOnlyProfile{1,a.PID,a.Port,a.Path,a.Pin,a.Serial,claimed.BoardID,claimed.ClassID}
 if !p.valid(claimed)||commit(claimed,p)!=nil{return teacherRecovery}
 verified,e:=newBoardLinkClient(claimed,link);if e!=nil{return teacherRecovery};defer verified.Close()
 state,e:=verified.readTransportState(window)
 // P5 claim deletes any old fence; nonempty fence indicates unexpected
 // concurrent activation, not permission to adopt another transport.
 if e!=nil||state.Boot!=s.Boot||state.Fence!=(transportFence{}){return teacherRecovery}
 if seal(claimed,p,s.Boot)!=nil||!finishTeacherEnrollment(profile){return teacherRecovery}
 return teacherRegistered
}
