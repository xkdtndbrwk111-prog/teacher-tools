package nativeboard

// P4 ADB trust management (deploy prep §2.2 A5/A6). The approved inventory
// stays developer-managed and empty until a separately approved PR adds one
// entry; these tests guard its shape and that nothing at runtime can write it.

import (
 "encoding/json"
 "go/ast"
 "go/parser"
 "go/token"
 "os"
 "path/filepath"
 "regexp"
 "sort"
 "strings"
 "testing"
)

// "platform-tools <x.y.z> (approved <YYYY-MM-DD>, <approver>)"
var adbInventoryLabel=regexp.MustCompile(`^platform-tools ([0-9]{1,3}\.[0-9]{1,3}\.[0-9]{1,3}) \(approved (20[0-9]{2}-(0[1-9]|1[0-2])-(0[1-9]|[12][0-9]|3[01])), ([^()\x00-\x1f]{1,80})\)$`)

type adbInventoryEntry struct{
 SHA256 string `json:"sha256"`
 Version string `json:"version"`
 Approved string `json:"approved"`
 Approver string `json:"approver"`
}
func approvedADBEntries(t *testing.T)[]adbInventoryEntry{
 t.Helper()
 approvedADBInventoryMu.RLock();defer approvedADBInventoryMu.RUnlock()
 var out []adbInventoryEntry
 for k,v:=range approvedADBInventory{
  m:=adbInventoryLabel.FindStringSubmatch(v)
  if !hexN(k,64)||m==nil{p2Result(t,"P4-ADB-INVENTORY-FORMAT","FAIL","malformed entry");t.Fatalf("malformed inventory entry %q",k)}
  out=append(out,adbInventoryEntry{k,m[1],m[2],strings.TrimSpace(m[5])})
 }
 sort.Slice(out,func(i,j int)bool{return out[i].SHA256<out[j].SHA256})
 return out
}

func TestP4ADBInventoryFormat(t *testing.T){
 entries:=approvedADBEntries(t)
 versions:=map[string]bool{}
 for _,e:=range entries{
  if versions[e.Version]{p2Result(t,"P4-ADB-INVENTORY-FORMAT","FAIL","duplicate version "+e.Version);t.Fatal("one digest per platform-tools version")}
  versions[e.Version]=true
 }
 // Labels and keys that must never be accepted.
 for _,bad:=range []string{"platform-tools 35.0.2","platform-tools 35.0.2 (approved 2026-13-01, PO)","platform-tools v35 (approved 2026-12-18, PO)","platform-tools 35.0.2 (approved 2026-12-18, )","platform-tools 35.0.2 (approved 2026-12-18, a\nb)"}{
  if adbInventoryLabel.MatchString(bad){p2Result(t,"P4-ADB-INVENTORY-FORMAT","FAIL","bad label accepted");t.Fatal("label accepted",bad)}
 }
 if !adbInventoryLabel.MatchString("platform-tools 35.0.2 (approved 2026-12-18, PO+reviewer)"){t.Fatal("valid label rejected")}
 for _,bad:=range []string{strings.Repeat("A",64),strings.Repeat("a",63),strings.Repeat("g",64),""}{if adbHashApproved(bad){t.Fatal("malformed digest approved")}}
 // Optional machine-readable export for the manual verification job.
 if p:=os.Getenv("HOJA_ADB_INVENTORY_OUT");p!=""{
  b,_:=json.MarshalIndent(entries,"","  ")
  if e:=os.WriteFile(p,b,0600);e!=nil{t.Fatal(e)}
 }
 p2Result(t,"P4-ADB-INVENTORY-FORMAT","PASS","entries="+itoa(len(entries))+"_lowercase_sha256_versioned_dated_approver")
}

// No trust-on-first-use: outside adb_inventory.go and tests, no source may
// assign to, delete from, or replace the inventory map.
func TestP4ADBInventoryNoRuntimeWriter(t *testing.T){
 files,e:=filepath.Glob("*.go");if e!=nil||len(files)==0{t.Fatal("sources")}
 fset:=token.NewFileSet()
 for _,f:=range files{
  if strings.HasSuffix(f,"_test.go"){continue}
  node,e:=parser.ParseFile(fset,f,nil,0);if e!=nil{t.Fatal(f,e)}
  isInv:=func(x ast.Expr)bool{
   if ix,ok:=x.(*ast.IndexExpr);ok{x=ix.X}
   id,ok:=x.(*ast.Ident);return ok&&id.Name=="approvedADBInventory"
  }
  ast.Inspect(node,func(n ast.Node)bool{
   switch s:=n.(type){
   case *ast.AssignStmt:
    for _,l:=range s.Lhs{if isInv(l)&&!(f=="adb_inventory.go"&&s.Tok==token.DEFINE){p2Result(t,"P4-ADB-INVENTORY-NO-TOFU","FAIL",f);t.Errorf("%s writes the approved inventory",f)}}
   case *ast.CallExpr:
    if id,ok:=s.Fun.(*ast.Ident);ok&&(id.Name=="delete"||id.Name=="clear")&&len(s.Args)>0&&isInv(s.Args[0]){p2Result(t,"P4-ADB-INVENTORY-NO-TOFU","FAIL",f);t.Errorf("%s mutates the approved inventory",f)}
   }
   return true
  })
 }
 if !t.Failed(){p2Result(t,"P4-ADB-INVENTORY-NO-TOFU","PASS","no_runtime_writer_outside_declaration")}
}

func itoa(n int)string{b,_:=json.Marshal(n);return string(b)}
