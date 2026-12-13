using System;
using System.Collections.Generic;
using System.Drawing;
using System.Net;
using System.Net.Sockets;
using System.Windows.Forms;
using System.Threading.Tasks;

// Teacher-only native controls. Never copy pairing codes or pins into WebView.
// This form is a candidate component, not yet installed in the production launcher.
internal sealed class HojaNativePairDialog : Form {
 readonly HojaNativePipe pipe;
 readonly TextBox endpoint=new TextBox(),pin=new TextBox(),code=new TextBox();
 readonly Label status=new Label();
 readonly Button request=new Button(),claim=new Button(),close=new Button();
 bool pending,busy;
 public HojaNativePairDialog(HojaNativePipe p){
  pipe=p;Text="호자보드 · 메인 서버 연결";StartPosition=FormStartPosition.CenterParent;
  FormBorderStyle=FormBorderStyle.FixedDialog;MaximizeBox=false;MinimizeBox=false;
  ClientSize=new Size(540,310);Font=new Font("맑은 고딕",10);
  var layout=new TableLayoutPanel{Dock=DockStyle.Fill,Padding=new Padding(18),ColumnCount=2,RowCount=6};
  layout.ColumnStyles.Add(new ColumnStyle(SizeType.Absolute,125));layout.ColumnStyles.Add(new ColumnStyle(SizeType.Percent,100));
  Controls.Add(layout);Add(layout,0,"서버 주소",endpoint);Add(layout,1,"인증서 지문",pin);Add(layout,2,"일회용 코드",code);
  endpoint.MaxLength=21;pin.MaxLength=64;code.MaxLength=8;code.UseSystemPasswordChar=true;
  status.AutoSize=false;status.Dock=DockStyle.Fill;status.Text="S25에서 확인한 사설 IP:포트, SHA-256 지문, 일회용 코드를 입력하세요.";layout.Controls.Add(status,0,3);layout.SetColumnSpan(status,2);
  request.Text="연결 요청";claim.Text="승인 확인";close.Text="닫기";claim.Enabled=false;
  var buttons=new FlowLayoutPanel{Dock=DockStyle.Fill,AutoSize=true};buttons.Controls.AddRange(new Control[]{request,claim,close});layout.Controls.Add(buttons,0,4);layout.SetColumnSpan(buttons,2);
  layout.RowStyles.Add(new RowStyle(SizeType.Absolute,36));layout.RowStyles.Add(new RowStyle(SizeType.Absolute,36));layout.RowStyles.Add(new RowStyle(SizeType.Absolute,36));layout.RowStyles.Add(new RowStyle(SizeType.Percent,100));layout.RowStyles.Add(new RowStyle(SizeType.Absolute,44));
  request.Click+=async(s,e)=>await Request();claim.Click+=async(s,e)=>await Claim();close.Click+=(s,e)=>Close();FormClosing+=(s,e)=>{if(busy)e.Cancel=true;};FormClosed+=(s,e)=>{pin.Clear();code.Clear();};
 }
 static void Add(TableLayoutPanel l,int row,string title,TextBox box){var label=new Label{Text=title,AutoSize=true,Anchor=AnchorStyles.Left};box.Dock=DockStyle.Fill;l.Controls.Add(label,0,row);l.Controls.Add(box,1,row);}
 static bool Hex(string v,int len){if(v.Length!=len)return false;foreach(char c in v)if(!((c>='0'&&c<='9')||(c>='a'&&c<='f')))return false;return true;}
 internal static bool Valid(string ep,string fp,string c){
  string[] parts=ep.Split(':');IPAddress ip;int port;
  if(parts.Length!=2||!IPAddress.TryParse(parts[0],out ip)||ip.AddressFamily!=AddressFamily.InterNetwork||ip.ToString()!=parts[0]||!int.TryParse(parts[1],out port)||port<1024||port>65535||port.ToString()!=parts[1]||!Hex(fp,64)||c.Length!=8)return false;
  byte[] a=ip.GetAddressBytes();if(!(a[0]==10||a[0]==192&&a[1]==168||a[0]==172&&a[1]>=16&&a[1]<=31))return false;
  foreach(char x in c)if(x<'0'||x>'9')return false;return true;
 }
 void Busy(bool value){busy=value;request.Enabled=!value&&!pending;claim.Enabled=!value&&pending;close.Enabled=!value;endpoint.Enabled=pin.Enabled=code.Enabled=!value&&!pending;}
 async Task Request(){
  if(busy||pending)return;string ep=endpoint.Text.Trim(),fp=pin.Text.Trim().ToLowerInvariant(),c=code.Text.Trim();
  if(!Valid(ep,fp,c)){status.Text="주소, 지문, 8자리 코드 형식을 확인하세요.";return;}
  Busy(true);try{
   var d=await pipe.PairRequest(ep,fp,c) as Dictionary<string,object>;
   if(d==null||!d.ContainsKey("boardId")||!Hex(d["boardId"] as string??"",48))throw new InvalidOperationException();
   pending=true;code.Clear();status.Text="S25에서 아래 보드 ID와 자기 학급을 확인하여 승인하세요.\r\n"+d["boardId"];
  }catch{status.Text="연결 요청 실패. 서버 주소와 지문, 코드 유효기간을 확인하세요.";}finally{Busy(false);}
 }
 async Task Claim(){
  if(busy||!pending)return;bool success=false;Busy(true);try{await pipe.PairClaim();success=true;}
  catch{status.Text="아직 승인이 확인되지 않았거나 연결 요청이 만료됐습니다. S25에서 확인하세요. 필요하면 창을 닫고 새 코드로 연결하세요.";}finally{Busy(false);}
  if(success){DialogResult=DialogResult.OK;Close();}
 }
}
