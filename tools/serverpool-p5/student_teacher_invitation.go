package main

import(
 auth "hoja.local/game-center-student-auth-candidate"
 "hoja.local/game-center-student-auth-candidate/policy"
)

// Explicit optional read composition. No teacher offer is inferred from a
// leisure quote, client input, or host status. This does not grant admission,
// charge, preempt a game, or start a host.
type studentTeacherInvitationAuthority struct{
 studentProjectionAuthority
 registration *auth.Service
 policy *policy.Store
}
func(a studentTeacherInvitationAuthority)TeacherInvitation(p auth.Principal)(policy.TeacherInvitation,error){
 if a.registration==nil||a.policy==nil{return policy.TeacherInvitation{},errPreparation}
 before,e:=a.registration.RegistrationEvidence(p);if e!=nil{return policy.TeacherInvitation{},errPreparation}
 v,e:=a.policy.TeacherOfferFor(p,before.RosterRevision);if e!=nil{return policy.TeacherInvitation{},errPreparation}
 after,e:=a.registration.RegistrationEvidence(p)
 if e!=nil||before!=after{return policy.TeacherInvitation{},errPreparation}
 return v,nil
}
