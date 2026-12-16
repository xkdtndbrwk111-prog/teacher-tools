//go:build windows

package main
import("flag";"fmt";"io";"os";"hoja-p5-main/internal/nativeboard")
func main(){
 fs:=flag.NewFlagSet("fieldpair",flag.ContinueOnError);fs.SetOutput(io.Discard)
 profile:=fs.String("profile","","prepared dual profile");output:=fs.String("output","","private field inputs")
 if fs.Parse(os.Args[1:])!=nil||*profile==""||*output==""||fs.NArg()!=0{fmt.Fprintln(os.Stderr,"FIELD_PAIR_HOLD arguments");os.Exit(1)}
 release,e:=nativeboard.LockProfile(*profile);if e!=nil{fmt.Fprintln(os.Stderr,"FIELD_PAIR_HOLD profile lock");os.Exit(1)}
 e=nativeboard.FieldPair(*profile,*output,os.Stdin,os.Stdout);release()
 if e!=nil{fmt.Fprintln(os.Stderr,"FIELD_PAIR_HOLD no automatic retry; inspect private recovery");os.Exit(1)}
}
