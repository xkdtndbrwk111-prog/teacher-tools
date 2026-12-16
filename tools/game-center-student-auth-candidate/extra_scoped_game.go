package studentauth
// Separately compiled qualification only; not a browser or policy opt-in.
func ExtraScopedGameID(host string)string{
 if !extraScopedCandidate{return ""}
 switch host{case "infinite-stairs":return "stairs";case "fish-bread":return "shop";case "dance":return "dance"};return ""
}
func StudentScopedGameKnown(id string)bool{
 switch id{case "bubble","hockey":return true;case "stairs","shop","dance":return extraScopedCandidate};return false
}
func StudentScopedGameCapacity(id string,n int)bool{
 if n<2||n>22||!StudentScopedGameKnown(id){return false}
 switch id{case "hockey":return n%2==0;case "shop":return n==2||n==4;case "dance":return n==2};return true
}
