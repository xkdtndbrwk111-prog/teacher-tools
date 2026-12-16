package main

// Cross-mode allocation exclusion uses durable scoped student identity, not
// display names or seat numbers. Called inside the existing change lock.
// Neither offer expiry nor quarantine alone proves a prior attempt terminal.
func studentModeConflict(d persisted, old Room, next scopedAdmission, teacher bool) bool {
 g:=old.StudentGate
 if g==nil||g.Admission==nil||(g.Teacher!=nil)==teacher{return false}
 a:=g.Admission
 if a.School!=next.School||a.Class!=next.Class{return false}
 overlap:=false
 for _,p:=range a.Members{for _,q:=range next.Members{if p.StudentID==q.StudentID{overlap=true}}}
 if !overlap{return false}
 if cancelledBeforeBinding(d,old){return false}
 if g.Teacher!=nil&&g.TeacherAbort!=nil&&validTeacherAbort(d,old,*g.TeacherAbort){return false}
 if g.Teacher==nil&&g.Abort!=nil&&g.Abort.Status!=""&&validStudentAbort(old,*g.Abort){return false}
 if old.Complete&&!old.Active&&!old.Quarantined{
  x,ok:=d.Results[old.ResultID]
  if ok&&x.Acked&&studentACKAllowed(d,old,x.ID,x.GameDigest){return false}
 }
 return true
}
