package studentauth
import "testing"
func TestExtraScopedGameCapacity(t *testing.T){
 for _,x:=range []struct{host,id string;good,bad int}{{"infinite-stairs","stairs",22,23},{"fish-bread","shop",4,3},{"dance","dance",2,4}}{
  if extraScopedCandidate{if ExtraScopedGameID(x.host)!=x.id||!StudentScopedGameCapacity(x.id,x.good)||StudentScopedGameCapacity(x.id,x.bad){t.Fatal(x)}}else if ExtraScopedGameID(x.host)!=""||StudentScopedGameCapacity(x.id,x.good){t.Fatal("default enabled",x)}
 }
 if !StudentScopedGameCapacity("bubble",22)||!StudentScopedGameCapacity("hockey",22)||StudentScopedGameCapacity("hockey",3)||StudentScopedGameCapacity("jump",2){t.Fatal("existing capacities")}
}
