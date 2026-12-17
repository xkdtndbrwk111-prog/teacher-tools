using System;
using System.Diagnostics;
using System.Drawing;
using System.Windows.Forms;

// Display-only candidate. The trusted native owner must provide the exact
// matrix for its current authenticated-setup offer and the remaining TTL.
// Neither this dialog nor its bitmap can register a phone.
internal static class TeacherQrBitmap {
    internal static Bitmap Create(string[] rows, int scale) {
        if(rows==null || rows.Length<21 || rows.Length>177 || (rows.Length-21)%4!=0 || scale<1 || scale>24)
            throw new ArgumentException("QR matrix");
        int n=rows.Length;
        foreach(string row in rows) {
            if(row==null||row.Length!=n) throw new ArgumentException("QR row");
            foreach(char value in row) if(value!='0'&&value!='1') throw new ArgumentException("QR cell");
        }
        var bmp=new Bitmap((n+8)*scale,(n+8)*scale);
        using(var g=Graphics.FromImage(bmp)) {
            g.Clear(Color.White);
            for(int y=0;y<n;y++)for(int x=0;x<n;x++)if(rows[y][x]=='1')
                g.FillRectangle(Brushes.Black,(x+4)*scale,(y+4)*scale,scale,scale);
        }
        return bmp;
    }
}

internal sealed class TeacherQrDisplayDialog : Form {
    readonly Stopwatch elapsed=Stopwatch.StartNew();
    readonly TimeSpan remaining;
    readonly Action cancelOffer;
    readonly Timer timer=new Timer();
    readonly Label status=new Label();
    readonly PictureBox picture=new PictureBox();
    Bitmap bitmap;
    bool closedOffer;
    internal TeacherQrDisplayDialog(string[] rows, TimeSpan trustedRemaining, Action cancelNativeOffer) {
        if(trustedRemaining<=TimeSpan.Zero||trustedRemaining>TimeSpan.FromSeconds(90)||cancelNativeOffer==null)
            throw new ArgumentException("QR offer");
        remaining=trustedRemaining;cancelOffer=cancelNativeOffer;
        bitmap=TeacherQrBitmap.Create(rows,Math.Max(1,420/(rows.Length+8)));
        Text="교실 서버 연결"; Font=new Font("맑은 고딕",12);
        StartPosition=FormStartPosition.CenterParent; FormBorderStyle=FormBorderStyle.FixedDialog;
        MaximizeBox=MinimizeBox=false; ClientSize=new Size(660,610);
        var layout=new TableLayoutPanel{Dock=DockStyle.Fill,Padding=new Padding(18),ColumnCount=1,RowCount=4};
        layout.RowStyles.Add(new RowStyle(SizeType.Absolute,56));
        layout.RowStyles.Add(new RowStyle(SizeType.Percent,100));
        layout.RowStyles.Add(new RowStyle(SizeType.Absolute,44));
        layout.RowStyles.Add(new RowStyle(SizeType.Absolute,48));
        Controls.Add(layout);
        layout.Controls.Add(new Label{Text="서버폰 앱에서 아래 QR을 읽어 주세요.",Dock=DockStyle.Fill,TextAlign=ContentAlignment.MiddleCenter},0,0);
        picture.BackColor=Color.White;picture.Dock=DockStyle.Fill;picture.SizeMode=PictureBoxSizeMode.CenterImage;picture.Image=bitmap;
        layout.Controls.Add(picture,0,1);
        status.Dock=DockStyle.Fill;status.TextAlign=ContentAlignment.MiddleCenter;
        layout.Controls.Add(status,0,2);
        var close=new Button{Text="닫기",Dock=DockStyle.Fill};close.Click+=(s,e)=>Close();layout.Controls.Add(close,0,3);
        timer.Interval=250;timer.Tick+=(s,e)=>RefreshDeadline();
        Shown+=(s,e)=>{RefreshDeadline();if(!closedOffer)timer.Start();};
        FormClosed+=(s,e)=>EndOffer();
    }
    void RefreshDeadline(){
        double seconds=(remaining-elapsed.Elapsed).TotalSeconds;
        if(seconds<=0){EndOffer();status.Text="QR이 만료되었습니다. 다시 연결을 시작해 주세요.";return;}
        status.Text="남은 시간 "+Math.Ceiling(seconds)+"초";
    }
    void EndOffer(){
        if(closedOffer)return;
        closedOffer=true;timer.Stop();picture.Image=null;
        if(bitmap!=null){bitmap.Dispose();bitmap=null;}
        // Close the source offer; never automatically issue another one.
        try{cancelOffer();}catch{status.Text="연결 상태를 확인해 주세요.";}
    }
    protected override void Dispose(bool disposing){
        if(disposing){EndOffer();timer.Dispose();}
        base.Dispose(disposing);
    }
}
