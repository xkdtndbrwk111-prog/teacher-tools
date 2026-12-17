using System;
using System.Drawing;
using System.Threading;
using System.Threading.Tasks;
using System.Windows.Forms;

// Candidate native view only. The trusted native adapter must implement the
// delegate using the isolated Windows enrollment service. No WebView caller,
// endpoint, pin, boot, token, or device metadata is accepted by this dialog.
internal enum TeacherEnrollmentOutcome { SetupRequired, Cancelled, RecoveryRequired, Registered }
internal delegate Task<TeacherEnrollmentOutcome> TeacherEnrollmentRun(
    string code, Func<string, string, CancellationToken, Task<bool>> confirm, CancellationToken cancellation);

internal sealed class TeacherEnrollmentDialog : Form {
    readonly TeacherEnrollmentRun run;
    readonly TextBox code = new TextBox();
    readonly Label status = new Label();
    readonly Button start = new Button(), approve = new Button(), close = new Button();
    CancellationTokenSource life;
    TaskCompletionSource<bool> answer;
    bool entered, busy, confirmationSeen, closing;

    internal TeacherEnrollmentDialog(TeacherEnrollmentRun trustedNativeRun) {
        if (trustedNativeRun == null) throw new ArgumentNullException("trustedNativeRun");
        run = trustedNativeRun;
        Text = "교실 서버 연결";
        Font = new Font("맑은 고딕", 12);
        StartPosition = FormStartPosition.CenterParent;
        FormBorderStyle = FormBorderStyle.FixedDialog;
        MaximizeBox = MinimizeBox = false;
        ClientSize = new Size(620, 340);
        var layout = new TableLayoutPanel { Dock = DockStyle.Fill, Padding = new Padding(20), ColumnCount = 1, RowCount = 4 };
        layout.RowStyles.Add(new RowStyle(SizeType.Absolute, 46));
        layout.RowStyles.Add(new RowStyle(SizeType.Absolute, 46));
        layout.RowStyles.Add(new RowStyle(SizeType.Percent, 100));
        layout.RowStyles.Add(new RowStyle(SizeType.Absolute, 54));
        Controls.Add(layout);
        layout.Controls.Add(new Label { Text = "서버폰에 표시된 연결 코드 8자리", Dock = DockStyle.Fill }, 0, 0);
        code.MaxLength = 8; code.UseSystemPasswordChar = true; code.Dock = DockStyle.Fill;
        layout.Controls.Add(code, 0, 1);
        status.Text = "학교에서 승인된 서버폰을 연결한 상태로 진행하세요.";
        status.Dock = DockStyle.Fill; layout.Controls.Add(status, 0, 2);
        var buttons = new FlowLayoutPanel { Dock = DockStyle.Fill, AutoSize = true };
        start.Text = "연결 요청"; approve.Text = "폰에서 승인했어요"; close.Text = "닫기";
        foreach (Button button in new[] { start, approve, close }) { button.AutoSize = true; button.MinimumSize = new Size(116, 40); buttons.Controls.Add(button); }
        approve.Enabled = false; layout.Controls.Add(buttons, 0, 3);
        start.Click += async (s,e) => await BeginEnrollment();
        approve.Click += (s,e) => { approve.Enabled = false; if(answer != null) answer.TrySetResult(true); };
        close.Click += (s,e) => Close();
        FormClosing += (s,e) => {
            if (!busy) return;
            e.Cancel = true; closing = true; approve.Enabled = false; close.Enabled = false;
            status.Text = "연결 상태를 확인하고 있습니다. 잠시만 기다려 주세요.";
            if(answer != null) answer.TrySetResult(false);
            if(life != null) life.Cancel();
        };
        FormClosed += (s,e) => code.Clear();
    }

    internal static bool ValidCode(string value) {
        if(value == null || value.Length != 8) return false;
        foreach(char c in value) if(c<'0'||c>'9') return false;
        return true;
    }
    static bool SafeIdentity(string board, string cls) {
        if(board==null||board.Length!=48||String.IsNullOrEmpty(cls)||cls.Length>64) return false;
        foreach(char c in board) if(!((c>='0'&&c<='9')||(c>='a'&&c<='f'))) return false;
        foreach(char c in cls) if(!((c>='0'&&c<='9')||(c>='a'&&c<='z')||(c>='A'&&c<='Z')||c=='_'||c=='-')) return false;
        return true;
    }
    async Task<bool> Confirm(string board, string cls, CancellationToken cancellation) {
        // Always marshal the prompt to the native UI thread. No retries.
        if(IsDisposed || !IsHandleCreated || cancellation.IsCancellationRequested || !SafeIdentity(board,cls)) return false;
        var pending = new TaskCompletionSource<bool>(TaskCreationOptions.RunContinuationsAsynchronously);
        using(cancellation.Register(() => pending.TrySetResult(false))) {
            try {
                BeginInvoke((Action)(() => {
                    if(IsDisposed||!busy||closing||confirmationSeen||cancellation.IsCancellationRequested) { pending.TrySetResult(false); return; }
                    confirmationSeen = true; answer = pending;
                    status.Text = "서버폰에서 아래 보드 ID와 학급을 확인하고 승인하세요.\r\n\r\n"+board+"\r\n학급: "+cls;
                    approve.Enabled = true;
                }));
            } catch(InvalidOperationException) { return false; }
            return await pending.Task.ConfigureAwait(false);
        }
    }
    async Task BeginEnrollment() {
        if(entered || busy) return;
        if(!ValidCode(code.Text)) { status.Text = "연결 코드 8자리를 확인하세요."; return; }
        entered = busy = true; start.Enabled = false; code.Enabled = false;
        string value=code.Text; code.Clear();
        life = new CancellationTokenSource();
        TeacherEnrollmentOutcome outcome = TeacherEnrollmentOutcome.RecoveryRequired;
        try {
            status.Text = "연결 요청 중입니다.";
            var task = run(value, Confirm, life.Token);
            value = null;
            outcome = await task;
        } catch { outcome = TeacherEnrollmentOutcome.RecoveryRequired; }
        finally {
            value = null; code.Clear(); approve.Enabled = false;
            if(answer!=null) answer.TrySetResult(false);
            life.Dispose(); life = null; busy = false; close.Enabled = true;
        }
        if(outcome==TeacherEnrollmentOutcome.Registered && (!confirmationSeen || answer==null || !answer.Task.IsCompleted || !answer.Task.Result)) outcome=TeacherEnrollmentOutcome.RecoveryRequired;
        if(outcome==TeacherEnrollmentOutcome.Registered) {
            status.Text = "등록이 완료되었습니다. 연결 상태를 확인합니다.";
            DialogResult=DialogResult.OK; Close(); return;
        }
        // A consumed or uncertain attempt never becomes retryable in this
        // dialog. Native startup/profile recovery decides what happens next.
        status.Text = outcome==TeacherEnrollmentOutcome.SetupRequired ? "관리자에게 최초 연결 설정을 확인해 주세요."
            : outcome==TeacherEnrollmentOutcome.Cancelled ? "연결이 취소되었습니다."
            : "연결 확인이 필요합니다. 다시 요청하지 말고 관리자에게 확인해 주세요.";
        if(closing) Close();
    }
}
