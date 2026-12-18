package main
import("strings";"testing")
func TestEndpointsAndDistinctCredentials(t *testing.T){for _,x:=range []string{"0.0.0.0:28862","127.0.0.1:28862","8.8.8.8:28862","192.168.0.2:0","localhost:28862"}{if endpoint(x,true){t.Fatal(x)}};if !endpoint("192.168.1.2:28862",true)||!endpoint("127.0.0.1:28780",false)||endpoint("192.168.1.2:28862",false){t.Fatal("endpoint policy")}
 c:=Config{"127.0.0.1:28780",strings.Repeat("a",48),"127.0.0.1:28880",strings.Repeat("b",48),"192.168.1.2:28862",strings.Repeat("c",48),"s25",strings.Repeat("d",48)}
 if _,e:=newBridge(c);e!=nil{t.Fatal(e)};c.GameToken=c.P5Token;if _,e:=newBridge(c);e==nil{t.Fatal("shared credential accepted")}
}
