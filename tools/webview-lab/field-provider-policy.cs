using System;
using System.Text.RegularExpressions;

// Narrow, opt-in field provider policy. Top-level dashboard remains loopback-only.
// Never allow the published mini-game until its board-origin contract is migrated.
internal static class FieldProviderPolicy {
    static bool Https(string raw,out Uri u){
        return Uri.TryCreate(raw,UriKind.Absolute,out u)&&u.Scheme=="https"&&u.Port==443&&u.UserInfo==""&&!raw.Contains("\\");
    }
    static bool Domain(string host,string domain){
        return host==domain||host.EndsWith("."+domain,StringComparison.Ordinal);
    }
    internal static bool Frame(string raw){
        Uri u;if(!Https(raw,out u))return false;
        if(u.Host=="canva.link")return Regex.IsMatch(u.AbsolutePath,@"\A/[A-Za-z0-9_-]+/?\z");
        if(u.Host=="www.canva.com"||u.Host=="canva.com")
            return Regex.IsMatch(u.AbsolutePath,@"\A/(?:design/[A-Za-z0-9_-]+/[A-Za-z0-9_-]+/view|d/[A-Za-z0-9_-]+)/?\z");
        return (u.Host=="www.youtube.com"||u.Host=="www.youtube-nocookie.com")&&Regex.IsMatch(u.AbsolutePath,@"\A/embed/[A-Za-z0-9_-]{11}\z");
    }
    internal static bool Resource(string raw,string method,bool document){
        if(document)return method=="GET"&&Frame(raw);
        Uri u;if(!Https(raw,out u))return false;
        bool provider=u.Host=="www.canva.com"||u.Host=="canva.com"||u.Host=="www.youtube.com"||u.Host=="www.youtube-nocookie.com";
        bool cdn=Domain(u.Host,"canva.cn")||Domain(u.Host,"canva.com")||Domain(u.Host,"canvausercontent.com")||Domain(u.Host,"canvacdn.com")||Domain(u.Host,"ytimg.com")||Domain(u.Host,"googlevideo.com");
        // Resource hosts are providers and their content CDNs, not arbitrary
        // Google accounts, analytics, private hosts or all of github.io.
        if(method=="GET"||method=="HEAD")return provider||cdn||u.Host=="canva.link";
        return method=="POST"&&provider&&(u.Host.EndsWith("canva.com",StringComparison.Ordinal)||u.AbsolutePath.StartsWith("/youtubei/v1/",StringComparison.Ordinal));
    }
    // BUG-010: only the public game's published RPC contract; no arbitrary REST or storage access.
    internal static bool GameHof(string raw,string method,string requestOrigin,string preflightMethod,bool document){
        Uri u;
        if(document||requestOrigin!="https://xkdtndbrwk111-prog.github.io"||!Https(raw,out u)||u.Host!="aolfbqfchzipyevtdhdy.supabase.co"||u.Query!=""||u.Fragment!="")return false;
        if(method!="POST"&&(method!="OPTIONS"||preflightMethod!="POST"))return false;
        return Regex.IsMatch(u.AbsolutePath,@"\A/rest/v1/rpc/hof_(?:create_class|board|week|teacher_check|add_match|add_team_record|add_record|clear_seat|set_recording|recent|delete_record|delete_class)\z");
    }
    internal static bool BoardDocument(string raw,string origin){
        return raw==origin+"/"||raw==origin+"/index.html";
    }
    internal static bool ExternalLink(string raw){
        Uri u;if(!Https(raw,out u))return false;
        // Explicit public links from the board, not private or local destinations.
        return u.Host=="canva.link"||u.Host=="www.canva.com"||u.Host=="canva.com"||
            u.Host=="open-meteo.com"||u.Host=="api.met.no"||u.Host=="docs.api.met.no"||
            u.Host=="creativecommons.org"||u.Host=="www.youtube.com"||u.Host=="youtu.be"||
            u.Host=="docs.google.com"||u.Host=="xkdtndbrwk111-prog.github.io"||u.Host=="www.neis.go.kr"||u.Host=="neis.go.kr";
    }
    internal static string BoardSaveExtension(string uri,string suggested,string mime,string origin){
        if(uri==null||!uri.StartsWith("blob:"+origin+"/",StringComparison.Ordinal)||!Regex.IsMatch(uri.Substring(("blob:"+origin+"/").Length),@"\A[0-9a-fA-F-]{36}\z"))return null;
        string ext=System.IO.Path.GetExtension(suggested).ToLowerInvariant(),type=(mime??"").Split(';')[0].Trim().ToLowerInvariant();
        if(ext==".ttbackup")return ext;
        if(ext==".png"&&type=="image/png"||ext==".json"&&type=="application/json"||ext==".csv"&&type=="text/csv")return ext;
        return null;
    }
    internal static bool Backup(string uri,string suggested,string origin){
        return uri!=null&&uri.StartsWith("blob:"+origin+"/",StringComparison.Ordinal)&&Regex.IsMatch(uri.Substring(("blob:"+origin+"/").Length),@"\A[0-9a-fA-F-]{36}\z")&&String.Equals(System.IO.Path.GetExtension(suggested),".ttbackup",StringComparison.OrdinalIgnoreCase);
    }
#if FIELD_POLICY_TEST
    static void Expect(bool value,string message){if(!value)throw new Exception(message);}
    static int Main(){
        Expect(Frame("https://www.canva.com/design/abc/xyz/view?embed"),"Canva view");
        Expect(Frame("https://www.youtube.com/embed/sVoh_DAt9is"),"YouTube embed");
        foreach(string bad in new[]{"http://www.youtube.com/embed/sVoh_DAt9is","https://www.youtube.com.evil.example/embed/sVoh_DAt9is","https://www.canva.com/design/abc/xyz/edit","https://user@www.canva.com/design/abc/xyz/view","https://www.canva.com:444/design/abc/xyz/view","https://xkdtndbrwk111-prog.github.io/hoja-minigames/","http://127.0.0.1:17439/"})Expect(!Frame(bad),"Frame accepted "+bad);
        Expect(Resource("https://r1.googlevideo.com/videoplayback","GET",false),"Media CDN");
        Expect(Resource("https://www.youtube.com/youtubei/v1/player","POST",false),"Player API");
        Expect(!Resource("https://www.youtube.com/upload","POST",false),"Upload");
        Expect(!Resource("https://ytimg.com.evil.example/a","GET",false),"Suffix guard");
        Expect(!Resource("https://accounts.google.com/","GET",false),"Account domain");
        Expect(!Resource("https://www.canva.com/design/abc/xyz/edit","GET",true),"Document editor");
        string o="http://127.0.0.1:17451",b="blob:"+o+"/00000000-0000-0000-0000-000000000000";
        Expect(Backup(b,"board.ttbackup",o),"Backup");
        Expect(!Backup(b,"board.exe",o)&&!Backup(b.Replace("17451","17439"),"board.ttbackup",o),"Backup scope");
        string hof="https://aolfbqfchzipyevtdhdy.supabase.co/rest/v1/rpc/hof_board",game="https://xkdtndbrwk111-prog.github.io";
        Expect(GameHof(hof,"POST",game,"",false)&&GameHof(hof,"OPTIONS",game,"POST",false),"HOF RPC and preflight");
        Expect(!GameHof(hof,"GET",game,"",false)&&!GameHof(hof,"POST",o,"",false)&&!GameHof(hof,"POST",game,"",true)&&!GameHof(hof,"OPTIONS",game,"DELETE",false),"HOF method and origin");
        Expect(!GameHof(hof.Replace("hof_board","other_rpc"),"POST",game,"",false)&&!GameHof(hof+"?x=1","POST",game,"",false)&&!GameHof(hof.Replace(".supabase.co",".supabase.co.evil.example"),"POST",game,"",false),"HOF exact host and RPC");
        Expect(BoardDocument(o+"/",o)&&!BoardDocument(o+"/presentation/index.html",o),"board document scope");
        Expect(ExternalLink("https://canva.link/test")&&!ExternalLink("https://canva.link.evil.example/test")&&!ExternalLink("file:///C:/Windows/notepad.exe")&&!ExternalLink("https://user@canva.link/test"),"external link scope");
        Expect(BoardSaveExtension(b,"paint.png","image/png",o)==".png"&&BoardSaveExtension(b,"settings.json","application/json",o)==".json"&&BoardSaveExtension(b,"laps.csv","text/csv;charset=utf-8",o)==".csv","board exports");
        Expect(BoardSaveExtension(b,"paint.exe","image/png",o)==null&&BoardSaveExtension(b,"paint.png","text/html",o)==null&&BoardSaveExtension(b.Replace("17451","17439"),"paint.png","image/png",o)==null,"export denial");
        // Phase 8A: exhaustive positive RPC contract and negative cross-origin/method matrix.
        string rpcBase="https://aolfbqfchzipyevtdhdy.supabase.co/rest/v1/rpc/";
        foreach(string name in new[]{"create_class","board","week","teacher_check","add_match","add_team_record","add_record","clear_seat","set_recording","recent","delete_record","delete_class"}){
            string rpc=rpcBase+"hof_"+name;
            Expect(GameHof(rpc,"POST",game,"",false),"HOF POST "+name);
            Expect(GameHof(rpc,"OPTIONS",game,"POST",false),"HOF preflight "+name);
            foreach(string verb in new[]{"GET","HEAD","PUT","PATCH","DELETE"})Expect(!GameHof(rpc,verb,game,"",false),"HOF denied method "+verb+" "+name);
            Expect(!GameHof(rpc,"POST","", "",false)&&!GameHof(rpc,"POST","null","",false)&&!GameHof(rpc,"POST",o,"",false),"HOF denied origin "+name);
            Expect(!GameHof(rpc,"POST",game,"",true)&&!GameHof(rpc+"/","POST",game,"",false)&&!GameHof(rpc+"#fragment","POST",game,"",false),"HOF document/path scope "+name);
        }
        Expect(BoardSaveExtension(b,"backup.ttbackup","application/octet-stream",o)==".ttbackup","Existing backup compatibility");
        Expect(BoardSaveExtension(b,"PAINT.PNG","image/png",o)==".png","Case-insensitive export extension");
        foreach(string badUri in new[]{"data:image/png;base64,AAAA",o+"/paint.png","blob:https://example.com/00000000-0000-0000-0000-000000000000",b+"?x=1",b+"#x"})
            Expect(BoardSaveExtension(badUri,"paint.png","image/png",o)==null,"Export denied URI "+badUri);
        Expect(BoardSaveExtension(b,"settings.json","text/html",o)==null&&BoardSaveExtension(b,"laps.csv","application/json",o)==null&&BoardSaveExtension(b,"file.html","text/html",o)==null,"Export extension/MIME mismatch");
        Expect(!BoardDocument(o+"/?x=1",o)&&!BoardDocument(o+"/index.html#x",o)&&!BoardDocument("http://127.0.0.1:17439/",o),"Exact board document");
        Expect(!ExternalLink("http://www.canva.com/")&&!ExternalLink("https://www.canva.com:444/")&&!ExternalLink("https://127.0.0.1/"),"External protocol/port/host restrictions");
        Console.WriteLine("PASS field provider and backup capability policy");
        return 0;
    }
#endif
}
