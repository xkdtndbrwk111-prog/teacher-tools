package main

import "testing"

func TestStudentPreparationCrossModeAllocationConflict(t *testing.T){
 a:=scopedAdmission{School:"school1",Class:"class1",Members:[]scopedStudent{{StudentID:"s1",Number:1}}}
 next:=scopedAdmission{School:"school1",Class:"class1",Members:[]scopedStudent{{StudentID:"s1",Number:99}}}
 old:=Room{StudentGate:&studentResultGate{Admission:&a}}
 d:=persisted{}
 if !studentModeConflict(d,old,next,true){t.Fatal("paid allocation overlapped teacher")}
 old.Quarantined=true
 if !studentModeConflict(d,old,next,true){t.Fatal("quarantine released identity")}
 old.StudentGate.Abort=&studentAbort{Status:"refunded",ReceiptID:"fake"}
 if !studentModeConflict(d,old,next,true){t.Fatal("invalid abort released identity")}
 old.StudentGate.Abort=nil
 old.Complete=true;old.Quarantined=false
 if !studentModeConflict(d,old,next,true){t.Fatal("unsigned completion released identity")}
 old.StudentGate.Teacher=&teacherOfferBinding{}
 if !studentModeConflict(d,old,next,false){t.Fatal("teacher allocation overlapped paid")}
 if studentModeConflict(d,old,next,true){t.Fatal("same mode changed")}
 next.Class="class2"
 if studentModeConflict(d,old,next,false){t.Fatal("foreign class blocked")}
 next.Class="class1";next.Members[0].StudentID="s2";next.Members[0].Number=1
 if studentModeConflict(d,old,next,false){t.Fatal("seat number used as identity")}
}
