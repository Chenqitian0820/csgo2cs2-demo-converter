using System;
using System.Collections.Generic;
using System.Diagnostics;
using System.Drawing;
using System.Drawing.Drawing2D;
using System.IO;
using System.Reflection;
using System.Text;
using System.Threading;
using System.Windows.Forms;

[assembly: AssemblyTitle("CS:GO → CS2 Demo Converter")]
[assembly: AssemblyDescription("Apple-inspired Windows desktop interface")]
[assembly: AssemblyVersion("0.1.14.0")]
[assembly: AssemblyFileVersion("0.1.14.0")]

namespace Csgo2Cs2Gui
{
    internal static class Program
    {
        [STAThread]
        private static void Main()
        {
            Application.EnableVisualStyles();
            Application.SetCompatibleTextRenderingDefault(false);
            Application.Run(new MainForm());
        }
    }

    // An Apple-inspired desktop layout, implemented using normal Windows controls.
    // Native window chrome, file dialogs, keyboard navigation and DPI scaling remain.
    internal static class Palette
    {
        internal static readonly Color White = Color.White;
        internal static readonly Color Canvas = Color.FromArgb(245, 245, 247);
        internal static readonly Color Ink = Color.FromArgb(29, 29, 31);
        internal static readonly Color Muted = Color.FromArgb(110, 110, 115);
        internal static readonly Color Line = Color.FromArgb(218, 218, 222);
        internal static readonly Color Blue = Color.FromArgb(0, 113, 227);
        internal static readonly Color Green = Color.FromArgb(32, 116, 65);
        internal static readonly Color Red = Color.FromArgb(180, 44, 49);

        internal static GraphicsPath Round(RectangleF r, float radius)
        {
            GraphicsPath p = new GraphicsPath();
            float d = Math.Min(radius * 2f, Math.Min(r.Width, r.Height));
            if (d <= 0) { p.AddRectangle(r); return p; }
            p.AddArc(r.Left, r.Top, d, d, 180, 90);
            p.AddArc(r.Right - d, r.Top, d, d, 270, 90);
            p.AddArc(r.Right - d, r.Bottom - d, d, d, 0, 90);
            p.AddArc(r.Left, r.Bottom - d, d, d, 90, 90);
            p.CloseFigure();
            return p;
        }
    }

    internal sealed class SoftButton : Button
    {
        private readonly bool primary;
        private bool hot;
        private bool down;

        internal SoftButton(string caption, bool isPrimary)
        {
            primary = isPrimary;
            Text = caption;
            AccessibleName = caption;
            FlatStyle = FlatStyle.Flat;
            FlatAppearance.BorderSize = 0;
            UseVisualStyleBackColor = false;
            Cursor = Cursors.Hand;
            BackColor = Palette.White;
            ForeColor = primary ? Palette.White : Palette.Ink;
            Font = new Font("Microsoft YaHei UI", primary ? 11F : 9F,
                primary ? FontStyle.Bold : FontStyle.Regular, GraphicsUnit.Point);
            SetStyle(ControlStyles.UserPaint | ControlStyles.AllPaintingInWmPaint |
                     ControlStyles.OptimizedDoubleBuffer | ControlStyles.ResizeRedraw, true);
        }

        protected override void OnMouseEnter(EventArgs e) { base.OnMouseEnter(e); hot = true; Invalidate(); }
        protected override void OnMouseLeave(EventArgs e) { base.OnMouseLeave(e); hot = false; down = false; Invalidate(); }
        protected override void OnMouseDown(MouseEventArgs e) { base.OnMouseDown(e); down = e.Button == MouseButtons.Left; Invalidate(); }
        protected override void OnMouseUp(MouseEventArgs e) { base.OnMouseUp(e); down = false; Invalidate(); }
        protected override void OnEnabledChanged(EventArgs e) { base.OnEnabledChanged(e); down = false; Invalidate(); }
        protected override void OnGotFocus(EventArgs e) { base.OnGotFocus(e); Invalidate(); }
        protected override void OnLostFocus(EventArgs e) { base.OnLostFocus(e); Invalidate(); }

        protected override void OnPaint(PaintEventArgs e)
        {
            Graphics g = e.Graphics;
            g.Clear(Parent == null ? BackColor : Parent.BackColor);
            g.SmoothingMode = SmoothingMode.AntiAlias;
            bool highContrast = SystemInformation.HighContrast;
            Color fill, ink, edge;
            if (highContrast)
            {
                fill = Enabled ? SystemColors.Control : SystemColors.Window;
                ink = Enabled ? SystemColors.ControlText : SystemColors.GrayText;
                edge = SystemColors.WindowText;
            }
            else if (!Enabled)
            {
                fill = Color.FromArgb(235, 235, 239);
                ink = Palette.Muted;
                edge = Color.FromArgb(228, 228, 232);
            }
            else if (primary)
            {
                fill = down ? Color.FromArgb(0, 89, 184) : hot ? Color.FromArgb(0, 100, 204) : Palette.Blue;
                edge = fill;
                ink = Palette.White;
            }
            else
            {
                fill = down ? Color.FromArgb(223, 223, 229) : hot ? Color.FromArgb(235, 235, 239) : Palette.Canvas;
                edge = Palette.Line;
                ink = Palette.Ink;
            }
            RectangleF r = new RectangleF(2, 2, Width - 5, Height - 5);
            if (r.Width <= 0 || r.Height <= 0) return;
            using (GraphicsPath path = Palette.Round(r, Math.Min(12f, Height * .25f)))
            using (SolidBrush brush = new SolidBrush(fill))
            using (Pen pen = new Pen(edge))
            {
                g.FillPath(brush, path);
                g.DrawPath(pen, path);
            }
            TextRenderer.DrawText(g, Text, Font, ClientRectangle, ink,
                TextFormatFlags.HorizontalCenter | TextFormatFlags.VerticalCenter | TextFormatFlags.SingleLine | TextFormatFlags.EndEllipsis);
            if (Focused && ShowFocusCues)
            {
                using (GraphicsPath outline = Palette.Round(new RectangleF(0.8f, 0.8f, Width - 2.6f, Height - 2.6f), 12))
                using (Pen pen = new Pen(highContrast ? SystemColors.Highlight : Palette.Blue, 1.6f))
                    g.DrawPath(pen, outline);
            }
        }
    }

    internal sealed class Field : Panel
    {
        internal TextBox Editor { get; private set; }

        internal Field(string name)
        {
            BackColor = Palette.White;
            Dock = DockStyle.Fill;
            Margin = new Padding(0, 0, 5, 0);
            TabStop = false;
            SetStyle(ControlStyles.UserPaint | ControlStyles.AllPaintingInWmPaint |
                     ControlStyles.OptimizedDoubleBuffer | ControlStyles.ResizeRedraw, true);
            Editor = new TextBox();
            Editor.BorderStyle = BorderStyle.None;
            Editor.BackColor = Palette.White;
            Editor.ForeColor = Palette.Ink;
            Editor.AccessibleName = name;
            Editor.Font = new Font("Microsoft YaHei UI", 9.5F, FontStyle.Regular, GraphicsUnit.Point);
            Editor.Enter += delegate { Invalidate(); };
            Editor.Leave += delegate { Invalidate(); };
            Editor.EnabledChanged += delegate { Invalidate(); };
            Controls.Add(Editor);
            Click += delegate { Editor.Focus(); };
        }

        protected override void OnLayout(LayoutEventArgs e)
        {
            base.OnLayout(e);
            if (Editor != null)
                Editor.SetBounds(11, Math.Max(2, (Height - Editor.PreferredHeight) / 2), Math.Max(1, Width - 22), Editor.PreferredHeight);
        }

        protected override void OnPaint(PaintEventArgs e)
        {
            e.Graphics.Clear(Parent == null ? Palette.White : Parent.BackColor);
            e.Graphics.SmoothingMode = SmoothingMode.AntiAlias;
            if (Width < 4 || Height < 4) return;
            using (GraphicsPath p = Palette.Round(new RectangleF(1, 1, Width - 3, Height - 3), 9))
            using (SolidBrush b = new SolidBrush(Palette.White))
            using (Pen pen = new Pen(Editor.Focused ? Palette.Blue : Palette.Line, Editor.Focused ? 1.5f : 1f))
            {
                e.Graphics.FillPath(b, p);
                e.Graphics.DrawPath(pen, p);
            }
        }
    }

    // An indeterminate indicator: the CLI does not expose a reliable percent.
    internal sealed class ActivityBar : Control
    {
        private readonly System.Windows.Forms.Timer timer;
        private int position;
        internal ActivityBar()
        {
            SetStyle(ControlStyles.UserPaint | ControlStyles.AllPaintingInWmPaint |
                     ControlStyles.OptimizedDoubleBuffer | ControlStyles.ResizeRedraw, true);
            Height = 5;
            TabStop = false;
            AccessibleName = "转换任务活动指示器";
            timer = new System.Windows.Forms.Timer();
            timer.Interval = 24;
            timer.Tick += delegate { position = (position + 3) % 140; Invalidate(); };
        }
        protected override void OnVisibleChanged(EventArgs e)
        {
            base.OnVisibleChanged(e);
            if (timer != null) timer.Enabled = Visible;
        }
        protected override void OnPaint(PaintEventArgs e)
        {
            e.Graphics.Clear(BackColor);
            if (Width < 5 || Height < 2) return;
            e.Graphics.SmoothingMode = SmoothingMode.AntiAlias;
            using (GraphicsPath p = Palette.Round(new RectangleF(0, 0, Width, Height), Height / 2f))
            using (SolidBrush track = new SolidBrush(Palette.Line))
            using (SolidBrush fill = new SolidBrush(Palette.Blue))
            {
                e.Graphics.FillPath(track, p);
                e.Graphics.SetClip(p);
                float w = Math.Max(24, Width * .30f);
                float x = (Width + w) * position / 140f - w;
                e.Graphics.FillRectangle(fill, x, 0, w, Height);
                e.Graphics.ResetClip();
            }
        }
        protected override void Dispose(bool disposing)
        {
            if (disposing && timer != null) timer.Dispose();
            base.Dispose(disposing);
        }
    }

    internal sealed class MainForm : Form
    {
        private static readonly Color TextMain = Palette.Ink;
        private static readonly Color TextMuted = Palette.Muted;
        private static readonly Color Accent = Palette.Blue;
        private static readonly Color OkColor = Palette.Green;
        private static readonly Color ErrColor = Palette.Red;

        private static readonly string[] InspectModes = { "off", "knife", "all", "none" };
        private TextBox txtInput, txtDonor, txtOutput, txtMap, txtLog;
        private CheckBox chkVerify;
        private ComboBox cboInspect;
        private Button btnInput, btnDonor, btnAutoDonor, btnOutput, btnStart, btnCancel, btnOpenFolder, btnHelp, btnCopyLog;
        private ActivityBar progress;
        private Label lblStatus;
        private ToolTip tips;
        private Process proc;
        private bool cancelled;
        private bool findingDonor;
        private string lastErrorLog;
        private string currentInput;

        public MainForm()
        {
            Text = "CS:GO → CS2 Demo 转译器";
            AutoScaleDimensions = new SizeF(96F, 96F);
            AutoScaleMode = AutoScaleMode.Dpi;
            Font = new Font("Microsoft YaHei UI", 9.5F, FontStyle.Regular, GraphicsUnit.Point);
            ClientSize = new Size(1060, 760);
            MinimumSize = new Size(900, 728);
            StartPosition = FormStartPosition.CenterScreen;
            BackColor = Palette.Canvas;
            ForeColor = TextMain;
            TrySetIcon();
            SuspendLayout();
            BuildUi();
            ResumeLayout(true);
            FormClosing += OnFormClosing;
            Shown += delegate
            {
                Rectangle work = Screen.FromControl(this).WorkingArea;
                if (Size.Width > work.Width || Size.Height > work.Height)
                {
                    MinimumSize = new Size(Math.Min(MinimumSize.Width, work.Width), Math.Min(MinimumSize.Height, work.Height));
                    Size = new Size(Math.Min(Size.Width, work.Width), Math.Min(Size.Height, work.Height));
                    Location = new Point(work.Left + (work.Width - Width) / 2, work.Top + (work.Height - Height) / 2);
                }
                btnInput.Focus();
            };
        }

        private void TrySetIcon()
        {
            try
            {
                string ico = Path.Combine(Application.StartupPath, "csgo2cs2.ico");
                if (File.Exists(ico)) Icon = new Icon(ico);
            }
            catch { }
        }

        private static Label LabelOf(string text, float size, bool bold, Color color)
        {
            Label l = new Label();
            l.Text = text;
            l.Font = new Font("Microsoft YaHei UI", size, bold ? FontStyle.Bold : FontStyle.Regular, GraphicsUnit.Point);
            l.ForeColor = color;
            l.BackColor = Color.Transparent;
            l.Dock = DockStyle.Fill;
            l.Margin = Padding.Empty;
            l.TextAlign = ContentAlignment.MiddleLeft;
            return l;
        }

        private static TableLayoutPanel Table(int cols, int rows, Color color)
        {
            TableLayoutPanel t = new TableLayoutPanel();
            t.BackColor = color;
            t.ColumnCount = cols;
            t.RowCount = rows;
            t.Dock = DockStyle.Fill;
            t.Margin = Padding.Empty;
            return t;
        }

        private static void Row(TableLayoutPanel t, int px) { t.RowStyles.Add(new RowStyle(SizeType.Absolute, px)); }
        private static void Col(TableLayoutPanel t, int px) { t.ColumnStyles.Add(new ColumnStyle(SizeType.Absolute, px)); }
        private static void FillRow(TableLayoutPanel t) { t.RowStyles.Add(new RowStyle(SizeType.Percent, 100)); }
        private static void FillCol(TableLayoutPanel t) { t.ColumnStyles.Add(new ColumnStyle(SizeType.Percent, 100)); }

        private Button ButtonOf(string caption, bool primary, EventHandler handler)
        {
            Button b = new SoftButton(caption, primary);
            b.Dock = DockStyle.Fill;
            b.Margin = new Padding(2, 1, 2, 1);
            if (handler != null) b.Click += handler;
            return b;
        }

        private static Panel Hairline()
        {
            Panel p = new Panel();
            p.BackColor = Palette.Line;
            p.Dock = DockStyle.Fill;
            p.Margin = Padding.Empty;
            return p;
        }

        private TableLayoutPanel FileRow(string name, string hint, out TextBox editor, Button a, Button b)
        {
            TableLayoutPanel row = Table(1, 3, Palette.White);
            FillCol(row);
            Row(row, 23); Row(row, 38); Row(row, 24);
            Label label = LabelOf(name, 10.5F, true, TextMain);
            row.Controls.Add(label, 0, 0);
            TableLayoutPanel input = Table(b == null ? 2 : 3, 1, Palette.White);
            FillCol(input); Col(input, 91);
            if (b != null) Col(input, 91);
            FillRow(input);
            Field field = new Field(name);
            editor = field.Editor;
            input.Controls.Add(field, 0, 0);
            input.Controls.Add(a, 1, 0);
            if (b != null) input.Controls.Add(b, 2, 0);
            row.Controls.Add(input, 0, 1);
            Label description = LabelOf(hint, 8.5F, false, TextMuted);
            description.AutoEllipsis = true;
            row.Controls.Add(description, 0, 2);
            return row;
        }

        private void BuildUi()
        {
            tips = new ToolTip();
            TableLayoutPanel root = Table(1, 7, Palette.Canvas);
            FillCol(root);
            Row(root, 112); Row(root, 1); Row(root, 315); Row(root, 1);
            Row(root, 91); FillRow(root); Row(root, 52);
            root.MinimumSize = new Size(820, 650);
            AutoScroll = true;
            Controls.Add(root);

            // Wide, uninterrupted header, with a single lightweight help action.
            TableLayoutPanel head = Table(2, 2, Palette.Canvas);
            head.Padding = new Padding(32, 17, 32, 15);
            FillCol(head); Col(head, 116);
            Row(head, 47); FillRow(head);
            head.Controls.Add(LabelOf("Demo 转译器", 27F, true, TextMain), 0, 0);
            head.Controls.Add(LabelOf("CS:GO  →  CS2   /   录像重建", 11F, false, TextMuted), 0, 1);
            btnHelp = ButtonOf("使用说明", false, OnOpenHelp);
            btnHelp.Margin = new Padding(4, 6, 0, 5);
            head.Controls.Add(btnHelp, 1, 0);
            Label version = LabelOf("v0.1.14 · 实验版", 8.5F, false, TextMuted);
            version.TextAlign = ContentAlignment.MiddleCenter;
            head.Controls.Add(version, 1, 1);
            root.Controls.Add(head, 0, 0);
            root.Controls.Add(Hairline(), 0, 1);

            TableLayoutPanel body = Table(3, 1, Palette.White);
            body.Padding = new Padding(32, 16, 32, 13);
            body.ColumnStyles.Add(new ColumnStyle(SizeType.Percent, 64F));
            Col(body, 1);
            body.ColumnStyles.Add(new ColumnStyle(SizeType.Percent, 36F));
            FillRow(body);
            root.Controls.Add(body, 0, 2);

            TableLayoutPanel files = Table(1, 5, Palette.White);
            files.Padding = new Padding(0, 0, 24, 0);
            FillCol(files);
            Row(files, 31); Row(files, 85); Row(files, 85); Row(files, 85); FillRow(files);
            files.Controls.Add(LabelOf("录像文件", 14F, true, TextMain), 0, 0);
            btnInput = ButtonOf("选择…", false, OnPickInput);
            btnDonor = ButtonOf("选择…", false, OnPickDonor);
            btnAutoDonor = ButtonOf("自动查找", false, OnAutoDonor);
            btnOutput = ButtonOf("另存为…", false, OnPickOutput);
            files.Controls.Add(FileRow("CS:GO 源录像", "拖入或选择 .dem 文件，自动识别地图。", out txtInput, btnInput, null), 0, 1);
            files.Controls.Add(FileRow("CS2 模板录像", "可留空自动查找；推荐较新且同地图的 .dem。", out txtDonor, btnDonor, btnAutoDonor), 0, 2);
            files.Controls.Add(FileRow("输出文件", "默认保存为原文件名-cs2.dem。", out txtOutput, btnOutput, null), 0, 3);
            body.Controls.Add(files, 0, 0);
            Panel divider = Hairline();
            divider.Margin = new Padding(0, 7, 0, 7);
            body.Controls.Add(divider, 1, 0);

            TableLayoutPanel settings = Table(1, 10, Palette.White);
            settings.Padding = new Padding(24, 0, 0, 0);
            FillCol(settings);
            Row(settings, 31); Row(settings, 23); Row(settings, 38); Row(settings, 24);
            Row(settings, 23); Row(settings, 36); Row(settings, 22); Row(settings, 32); Row(settings, 43); FillRow(settings);
            settings.Controls.Add(LabelOf("转换设置", 14F, true, TextMain), 0, 0);
            settings.Controls.Add(LabelOf("目标地图", 10.5F, true, TextMain), 0, 1);
            Field map = new Field("目标地图");
            map.Margin = Padding.Empty;
            txtMap = map.Editor;
            settings.Controls.Add(map, 0, 2);
            settings.Controls.Add(LabelOf("默认与源录像一致。", 8.5F, false, TextMuted), 0, 3);
            settings.Controls.Add(LabelOf("武器检视", 10.5F, true, TextMain), 0, 4);
            cboInspect = new ComboBox();
            cboInspect.Dock = DockStyle.Fill;
            cboInspect.Margin = new Padding(1, 3, 1, 3);
            cboInspect.DropDownStyle = ComboBoxStyle.DropDownList;
            cboInspect.FlatStyle = FlatStyle.Flat;
            cboInspect.BackColor = Palette.Canvas;
            cboInspect.ForeColor = TextMain;
            cboInspect.AccessibleName = "武器检视模式";
            cboInspect.Items.AddRange(new object[] { "仅原始检视（推荐）", "补全刀具检视", "补全所有武器检视", "关闭所有检视" });
            cboInspect.SelectedIndex = 0;
            settings.Controls.Add(cboInspect, 0, 5);
            settings.Controls.Add(LabelOf("按原录像信号重建动作。", 8.5F, false, TextMuted), 0, 6);
            chkVerify = new CheckBox();
            chkVerify.Text = "转换后进行结构校验";
            chkVerify.Checked = true;
            chkVerify.AutoSize = false;
            chkVerify.Dock = DockStyle.Fill;
            chkVerify.Margin = Padding.Empty;
            chkVerify.ForeColor = TextMain;
            chkVerify.BackColor = Palette.White;
            chkVerify.FlatStyle = FlatStyle.Standard;
            settings.Controls.Add(chkVerify, 0, 7);
            Label verifyNote = LabelOf("结构校验通过后，仍需在 CS2 中实机播放检验。", 8.5F, false, TextMuted);
            verifyNote.TextAlign = ContentAlignment.TopLeft;
            settings.Controls.Add(verifyNote, 0, 8);
            body.Controls.Add(settings, 2, 0);
            root.Controls.Add(Hairline(), 0, 3);

            // A single primary call to action, and a contextual status/progress strip.
            TableLayoutPanel action = Table(4, 2, Palette.Canvas);
            action.Padding = new Padding(32, 10, 32, 8);
            FillCol(action); Col(action, 130); Col(action, 80); Col(action, 165);
            Row(action, 45); FillRow(action);
            lblStatus = LabelOf("就绪 · 请选择 CS:GO 源录像", 10F, true, TextMuted);
            lblStatus.AutoEllipsis = true;
            action.Controls.Add(lblStatus, 0, 0);
            btnOpenFolder = ButtonOf("打开输出位置", false, OnOpenFolder);
            btnCancel = ButtonOf("取消", false, OnCancel);
            btnCancel.Enabled = false;
            btnStart = ButtonOf("开始转译", true, OnStart);
            action.Controls.Add(btnOpenFolder, 1, 0);
            action.Controls.Add(btnCancel, 2, 0);
            action.Controls.Add(btnStart, 3, 0);
            progress = new ActivityBar();
            progress.BackColor = Palette.Canvas;
            progress.Dock = DockStyle.Fill;
            progress.Margin = new Padding(2, 10, 3, 7);
            progress.Visible = false;
            action.Controls.Add(progress, 0, 1);
            action.SetColumnSpan(progress, 4);
            root.Controls.Add(action, 0, 4);

            // Generous, resizable log region with one copy action.
            TableLayoutPanel logs = Table(2, 2, Palette.Canvas);
            logs.Padding = new Padding(32, 0, 32, 0);
            FillCol(logs); Col(logs, 104);
            Row(logs, 37); FillRow(logs);
            logs.Controls.Add(LabelOf("运行日志", 13F, true, TextMain), 0, 0);
            btnCopyLog = ButtonOf("复制日志", false, OnCopyLog);
            btnCopyLog.Margin = new Padding(2, 3, 0, 3);
            btnCopyLog.Enabled = false;
            logs.Controls.Add(btnCopyLog, 1, 0);
            Panel logBox = new Panel();
            logBox.Dock = DockStyle.Fill;
            logBox.Margin = Padding.Empty;
            logBox.BackColor = Palette.White;
            logBox.BorderStyle = BorderStyle.FixedSingle;
            logBox.Padding = new Padding(12, 10, 6, 8);
            txtLog = new TextBox();
            txtLog.Dock = DockStyle.Fill;
            txtLog.Multiline = true;
            txtLog.ReadOnly = true;
            txtLog.ScrollBars = ScrollBars.Both;
            txtLog.WordWrap = false;
            txtLog.BackColor = Palette.White;
            txtLog.ForeColor = Color.FromArgb(66, 66, 69);
            txtLog.Font = new Font("Consolas", 9.5F, FontStyle.Regular, GraphicsUnit.Point);
            txtLog.BorderStyle = BorderStyle.None;
            txtLog.AccessibleName = "运行日志";
            txtLog.Text = "等待转译任务。";
            txtLog.TextChanged += delegate { btnCopyLog.Enabled = txtLog.TextLength > 0 && txtLog.Text != "等待转译任务。"; };
            logBox.Controls.Add(txtLog);
            logs.Controls.Add(logBox, 0, 1);
            logs.SetColumnSpan(logBox, 2);
            root.Controls.Add(logs, 0, 5);

            Label footer = LabelOf("社区实验工具 · 非 Valve 官方。请保留原始录像，转换结果需在 CS2 中实机验证。", 8.5F, false, TextMuted);
            footer.Margin = new Padding(32, 4, 32, 4);
            root.Controls.Add(footer, 0, 6);

            tips.SetToolTip(txtInput, "源录像必须是解压后的 HL2DEMO 文件。");
            tips.SetToolTip(txtDonor, "模板必须是 CS2 的 PBDEMS2 录像，程序不会修改模板。");
            tips.SetToolTip(btnAutoDonor, "搜索常见 Steam / 录像目录中的可用 CS2 模板。");
            tips.SetToolTip(txtMap, "可改为 CS2 中实际存在的地图名。");
            tips.SetToolTip(chkVerify, "重新解析生成的容器，无法代替真实 CS2 客户端加载。");
            tips.SetToolTip(cboInspect, "默认只回放原始检视。补全模式会在缺少信号时合成检视；关闭模式也会关闭原始检视。");
            tips.SetToolTip(lblStatus, lblStatus.Text);
            lblStatus.TextChanged += delegate { tips.SetToolTip(lblStatus, lblStatus.Text); };
            txtInput.AllowDrop = true;
            txtInput.DragEnter += delegate(object s, DragEventArgs e) {
                if (!txtInput.Enabled || !e.Data.GetDataPresent(DataFormats.FileDrop)) return;
                string[] paths = e.Data.GetData(DataFormats.FileDrop) as string[];
                if (paths != null && paths.Length == 1) e.Effect = DragDropEffects.Copy;
            };
            txtInput.DragDrop += delegate(object s, DragEventArgs e) {
                string[] paths = e.Data.GetData(DataFormats.FileDrop) as string[];
                if (txtInput.Enabled && paths != null && paths.Length == 1) ApplyInput(paths[0]);
            };
            txtInput.Leave += delegate {
                string path = txtInput.Text.Trim();
                if (path.Length > 0 && path != currentInput && File.Exists(path)) ApplyInput(path);
            };
        }

        private void OnCopyLog(object sender, EventArgs e)
        {
            try
            {
                if (txtLog.TextLength > 0) Clipboard.SetText(txtLog.Text);
            }
            catch (Exception ex)
            {
                MessageBox.Show(this, ex.Message, "无法复制日志", MessageBoxButtons.OK, MessageBoxIcon.Warning);
            }
        }

        private string CliPath
        {
            get { return Path.Combine(Application.StartupPath, "csgo2cs2.exe"); }
        }

        private static string Quote(string s)
        {
            return "\"" + s.Replace("\"", "\\\"") + "\"";
        }

        private static string ReadCsgoMapName(string path)
        {
            using (FileStream fs = new FileStream(path, FileMode.Open, FileAccess.Read, FileShare.ReadWrite))
            {
                byte[] h = new byte[1072];
                int n = fs.Read(h, 0, h.Length);
                if (n < 12 || Encoding.ASCII.GetString(h, 0, 8) != "HL2DEMO\0")
                    throw new InvalidDataException("这不是未压缩的 CS:GO HL2DEMO 录像（若为压缩包请先解压）。");
                int protocol = BitConverter.ToInt32(h, 8);
                if (protocol < 3 || protocol > 4)
                    throw new InvalidDataException("不支持的 HL2DEMO 协议版本：" + protocol.ToString());
                if (n < 796)
                    throw new InvalidDataException("录像头不完整。");
                string map = Encoding.ASCII.GetString(h, 536, 260);
                int z = map.IndexOf('\0');
                if (z >= 0) map = map.Substring(0, z);
                map = map.Trim();
                if (map.Length == 0) throw new InvalidDataException("录像头里的地图名为空。");
                return map;
            }
        }

        private void OnPickInput(object sender, EventArgs e)
        {
            using (OpenFileDialog dlg = new OpenFileDialog())
            {
                dlg.Title = "选择 CS:GO 源录像（HL2DEMO）";
                dlg.Filter = "CS:GO 录像 (*.dem)|*.dem|所有文件 (*.*)|*.*";
                dlg.RestoreDirectory = true;
                if (txtInput.Text.Length > 0)
                {
                    try { dlg.InitialDirectory = Path.GetDirectoryName(txtInput.Text); } catch { }
                }
                if (dlg.ShowDialog(this) != DialogResult.OK) return;
                ApplyInput(dlg.FileName);
            }
        }

        private bool ApplyInput(string path)
        {
            try
            {
                string map = ReadCsgoMapName(path);
                currentInput = path;
                txtInput.Text = path;
                txtMap.Text = map;
                txtOutput.Text = Path.Combine(Path.GetDirectoryName(path),
                    Path.GetFileNameWithoutExtension(path) + "-cs2.dem");
                lblStatus.Text = "已选择源录像 · " + map;
                lblStatus.ForeColor = TextMuted;
                return true;
            }
            catch (Exception ex)
            {
                lblStatus.Text = "无法读取源录像";
                lblStatus.ForeColor = ErrColor;
                MessageBox.Show(this, "无法读取这个录像：\n" + ex.Message,
                    "不是有效的 CS:GO 录像", MessageBoxButtons.OK, MessageBoxIcon.Warning);
                return false;
            }
        }

        private void OnPickDonor(object sender, EventArgs e)
        {
            using (OpenFileDialog dlg = new OpenFileDialog())
            {
                dlg.Title = "选择一份较新的 CS2 录像作为模板（PBDEMS2）";
                dlg.Filter = "CS2 录像 (*.dem)|*.dem|所有文件 (*.*)|*.*";
                dlg.RestoreDirectory = true;
                if (dlg.ShowDialog(this) == DialogResult.OK) txtDonor.Text = dlg.FileName;
            }
        }

        private void OnAutoDonor(object sender, EventArgs e)
        {
            if (findingDonor || proc != null) return;
            if (!File.Exists(CliPath)) { ShowCliMissing(); return; }
            string args = "find-donor";
            if (txtInput.Text.Length > 0) args += " --input " + Quote(txtInput.Text);
            lblStatus.Text = "正在自动查找 CS2 模板录像…";
            lblStatus.ForeColor = Accent;
            findingDonor = true;
            SetRunning(true);
            btnCancel.Enabled = false;

            Thread worker = new Thread(delegate()
            {
                string found = null;
                string error = null;
                bool timedOut = false;
                try
                {
                    ProcessStartInfo psi = new ProcessStartInfo(CliPath, args);
                    psi.UseShellExecute = false;
                    psi.CreateNoWindow = true;
                    psi.RedirectStandardOutput = true;
                    psi.RedirectStandardError = true;
                    psi.StandardOutputEncoding = Encoding.UTF8;
                    psi.StandardErrorEncoding = Encoding.UTF8;
                    psi.WorkingDirectory = Application.StartupPath;
                    using (Process p = new Process())
                    {
                        p.StartInfo = psi;
                        StringBuilder output = new StringBuilder();
                        StringBuilder errors = new StringBuilder();
                        p.OutputDataReceived += delegate(object o, DataReceivedEventArgs evt) { if (evt.Data != null) output.AppendLine(evt.Data); };
                        p.ErrorDataReceived += delegate(object o, DataReceivedEventArgs evt) { if (evt.Data != null) errors.AppendLine(evt.Data); };
                        p.Start();
                        p.BeginOutputReadLine();
                        p.BeginErrorReadLine();
                        if (!p.WaitForExit(20000))
                        {
                            timedOut = true;
                            try { p.Kill(); } catch { }
                        }
                        else
                        {
                            p.WaitForExit();
                            string[] paths = output.ToString().Split(new char[] { '\r', '\n' }, StringSplitOptions.RemoveEmptyEntries);
                            if (p.ExitCode == 0 && paths.Length > 0 && File.Exists(paths[0].Trim()))
                                found = paths[0].Trim();
                            else error = errors.ToString().Trim();
                        }
                    }
                }
                catch (Exception ex) { error = ex.Message; }

                try
                {
                    BeginInvoke((MethodInvoker)delegate
                    {
                        findingDonor = false;
                        SetRunning(false);
                        if (found != null)
                        {
                            txtDonor.Text = found;
                            lblStatus.Text = "已找到模板 · " + Path.GetFileName(found);
                            lblStatus.ForeColor = OkColor;
                        }
                        else
                        {
                            lblStatus.Text = timedOut ? "查找超时，请手动选择模板。" : "未找到可用模板，请手动选择 CS2 录像。";
                            lblStatus.ForeColor = TextMuted;
                            if (!String.IsNullOrEmpty(error)) AppendLog(error);
                        }
                    });
                }
                catch { }
            });
            worker.IsBackground = true;
            worker.Start();
        }

        private void OnPickOutput(object sender, EventArgs e)
        {
            using (SaveFileDialog dlg = new SaveFileDialog())
            {
                dlg.Title = "选择输出位置";
                dlg.Filter = "CS2 录像 (*.dem)|*.dem|所有文件 (*.*)|*.*";
                dlg.AddExtension = true;
                dlg.DefaultExt = "dem";
                dlg.OverwritePrompt = false;
                dlg.RestoreDirectory = true;
                if (txtOutput.Text.Length > 0)
                {
                    try
                    {
                        dlg.InitialDirectory = Path.GetDirectoryName(txtOutput.Text);
                        dlg.FileName = Path.GetFileName(txtOutput.Text);
                    }
                    catch { }
                }
                if (dlg.ShowDialog(this) == DialogResult.OK) txtOutput.Text = dlg.FileName;
            }
        }

        private void OnOpenFolder(object sender, EventArgs e)
        {
            try
            {
                if (txtOutput.Text.Length > 0 && File.Exists(txtOutput.Text))
                    Process.Start("explorer.exe", "/select," + Quote(txtOutput.Text));
                else
                {
                    string dir = Path.GetDirectoryName(txtOutput.Text);
                    if (dir.Length > 0 && Directory.Exists(dir)) Process.Start("explorer.exe", Quote(dir));
                    else MessageBox.Show(this, "还没有可打开的输出目录。", "提示", MessageBoxButtons.OK, MessageBoxIcon.Information);
                }
            }
            catch (Exception ex) { MessageBox.Show(this, ex.Message, "无法打开目录", MessageBoxButtons.OK, MessageBoxIcon.Warning); }
        }

        private void OnOpenHelp(object sender, EventArgs e)
        {
            try
            {
                string readme = Path.GetFullPath(Path.Combine(Application.StartupPath, "..", "README.md"));
                if (File.Exists(readme)) Process.Start(new ProcessStartInfo(readme) { UseShellExecute = true });
                else MessageBox.Show(this, "没有在程序上一级目录找到 README.md。", "提示", MessageBoxButtons.OK, MessageBoxIcon.Information);
            }
            catch (Exception ex) { MessageBox.Show(this, ex.Message, "无法打开说明", MessageBoxButtons.OK, MessageBoxIcon.Warning); }
        }

        private void OnStart(object sender, EventArgs e)
        {
            if (proc != null || findingDonor)
            {
                MessageBox.Show(this, "已有转译任务正在运行。", "提示", MessageBoxButtons.OK, MessageBoxIcon.Information);
                return;
            }
            string input = txtInput.Text.Trim();
            string donor = txtDonor.Text.Trim();
            string output = txtOutput.Text.Trim();
            string map = txtMap.Text.Trim();
            if (input.Length == 0 || !File.Exists(input))
            {
                MessageBox.Show(this, "请先选择存在的 CS:GO 源录像。", "缺少源录像", MessageBoxButtons.OK, MessageBoxIcon.Warning);
                return;
            }
            if (currentInput != input)
            {
                if (!ApplyInput(input)) return;
                output = txtOutput.Text.Trim();
                map = txtMap.Text.Trim();
            }
            if (output.Length == 0)
            {
                MessageBox.Show(this, "请指定输出 .dem 路径。", "缺少输出路径", MessageBoxButtons.OK, MessageBoxIcon.Warning);
                return;
            }
            if (map.Length == 0)
            {
                MessageBox.Show(this, "目标地图不能为空。", "缺少地图", MessageBoxButtons.OK, MessageBoxIcon.Warning);
                return;
            }
            try
            {
                string normalizedOutput = Path.GetFullPath(output);
                if (String.Equals(Path.GetFullPath(input), normalizedOutput, StringComparison.OrdinalIgnoreCase) ||
                    (donor.Length > 0 && String.Equals(Path.GetFullPath(donor), normalizedOutput, StringComparison.OrdinalIgnoreCase)))
                {
                    MessageBox.Show(this, "输出文件不能覆盖源录像或模板录像。", "请更换输出位置", MessageBoxButtons.OK, MessageBoxIcon.Warning);
                    return;
                }
            }
            catch (Exception ex)
            {
                MessageBox.Show(this, ex.Message, "文件路径无效", MessageBoxButtons.OK, MessageBoxIcon.Warning);
                return;
            }
            if (File.Exists(output))
            {
                DialogResult r = MessageBox.Show(this, "输出文件已经存在：\n" + output + "\n\n是否覆盖它？", "确认覆盖", MessageBoxButtons.YesNo, MessageBoxIcon.Question);
                if (r != DialogResult.Yes) return;
            }
            if (!File.Exists(CliPath))
            {
                ShowCliMissing();
                return;
            }
            if (donor.Length > 0 && !File.Exists(donor))
            {
                MessageBox.Show(this, "指定的 CS2 模板录像不存在：\n" + donor, "模板不存在", MessageBoxButtons.OK, MessageBoxIcon.Warning);
                return;
            }

            StringBuilder args = new StringBuilder();
            args.Append("convert -i ").Append(Quote(input));
            args.Append(" -o ").Append(Quote(output));
            args.Append(" -map ").Append(Quote(map));
            if (donor.Length > 0) args.Append(" -d ").Append(Quote(donor));
            args.Append(" --force");
            args.Append(chkVerify.Checked ? " --verify" : " --no-verify");
            args.Append(" -synthetic-inspect ").Append(InspectModes[Math.Max(0, cboInspect.SelectedIndex)]);

            cancelled = false;
            lastErrorLog = output + ".convert.log";
            txtLog.Clear();
            AppendLog("$ csgo2cs2 " + args.ToString());
            lblStatus.Text = "正在转译 · 大型录像可能需要几分钟";
            lblStatus.ForeColor = Accent;
            SetRunning(true);

            try
            {
                ProcessStartInfo psi = new ProcessStartInfo(CliPath, args.ToString());
                psi.UseShellExecute = false;
                psi.CreateNoWindow = true;
                psi.RedirectStandardOutput = true;
                psi.RedirectStandardError = true;
                psi.StandardOutputEncoding = Encoding.UTF8;
                psi.StandardErrorEncoding = Encoding.UTF8;
                psi.WorkingDirectory = Application.StartupPath;
                proc = new Process();
                proc.StartInfo = psi;
                proc.EnableRaisingEvents = true;
                proc.OutputDataReceived += delegate(object s, DataReceivedEventArgs ev) { if (ev.Data != null) AppendLog(ev.Data); };
                proc.ErrorDataReceived += delegate(object s, DataReceivedEventArgs ev) { if (ev.Data != null) AppendLog(ev.Data); };
                proc.Exited += delegate
                {
                    Process p = proc;
                    Thread t = new Thread(delegate()
                    {
                        try { if (p != null) p.WaitForExit(); } catch { }
                        try { BeginInvoke((MethodInvoker)delegate { FinishRun(p); }); } catch { }
                    });
                    t.IsBackground = true;
                    t.Start();
                };
                proc.Start();
                proc.BeginOutputReadLine();
                proc.BeginErrorReadLine();
            }
            catch (Exception ex)
            {
                AppendLog("无法启动转换程序：" + ex.Message);
                lblStatus.Text = "无法启动转换程序。";
                lblStatus.ForeColor = ErrColor;
                SetRunning(false);
                if (proc != null) { try { proc.Dispose(); } catch { } proc = null; }
            }
        }

        private void SetRunning(bool running)
        {
            txtInput.Enabled = !running;
            txtDonor.Enabled = !running;
            txtOutput.Enabled = !running;
            txtMap.Enabled = !running;
            chkVerify.Enabled = !running;
            cboInspect.Enabled = !running;
            btnInput.Enabled = !running;
            btnDonor.Enabled = !running;
            btnAutoDonor.Enabled = !running;
            btnOutput.Enabled = !running;
            btnStart.Enabled = !running;
            btnCancel.Enabled = running;
            progress.Visible = running;
        }

        private void FinishRun(Process p)
        {
            int code = -1;
            try { if (p != null) code = p.ExitCode; } catch { }
            if (p != null) { try { p.Dispose(); } catch { } }
            proc = null;
            SetRunning(false);
            if (cancelled)
            {
                lblStatus.Text = "已取消 · 原录像保留";
                lblStatus.ForeColor = Accent;
                AppendLog("已取消。");
                return;
            }
            if (code == 0)
            {
                lblStatus.Text = "转译完成 · 请在 CS2 中验证播放";
                lblStatus.ForeColor = OkColor;
                AppendLog("转译完成。输出文件：" + txtOutput.Text);
            }
            else
            {
                lblStatus.Text = "转译失败（退出码 " + code + "）· 请查看日志";
                lblStatus.ForeColor = ErrColor;
                AppendLog("转换失败，退出码 " + code + "。完整引擎日志：" + lastErrorLog);
                MessageBox.Show(this,
                    "转译失败，退出码 " + code + "。\n\n请查看窗口里的日志；完整引擎日志在：\n" + lastErrorLog,
                    "转译未完成", MessageBoxButtons.OK, MessageBoxIcon.Error);
            }
        }

        private void AppendLog(string line)
        {
            if (line == null) return;
            try
            {
                if (IsDisposed || !IsHandleCreated) return;
                if (InvokeRequired)
                {
                    BeginInvoke((MethodInvoker)delegate { AppendLog(line); });
                    return;
                }
                if (txtLog.IsDisposed) return;
                if (txtLog.Text == "等待转译任务。") txtLog.Clear();
                txtLog.AppendText(line + Environment.NewLine);
            }
            catch { }
        }

        private void OnCancel(object sender, EventArgs e)
        {
            if (proc == null || cancelled) return;
            cancelled = true;
            btnCancel.Enabled = false;
            lblStatus.Text = "正在取消……";
            lblStatus.ForeColor = Accent;
            try
            {
                int pid = proc.Id;
                ProcessStartInfo psi = new ProcessStartInfo("taskkill", "/PID " + pid + " /T /F");
                psi.UseShellExecute = false;
                psi.CreateNoWindow = true;
                using (Process k = Process.Start(psi)) { if (k != null) k.WaitForExit(5000); }
            }
            catch (Exception ex) { AppendLog("取消失败：" + ex.Message); }
        }

        private void OnFormClosing(object sender, FormClosingEventArgs e)
        {
            if (proc != null && !cancelled)
            {
                DialogResult r = MessageBox.Show(this, "转译仍在进行，确定要退出并取消吗？", "退出", MessageBoxButtons.YesNo, MessageBoxIcon.Question);
                if (r != DialogResult.Yes) { e.Cancel = true; return; }
                OnCancel(null, EventArgs.Empty);
            }
        }

        private void ShowCliMissing()
        {
            MessageBox.Show(this,
                "找不到 csgo2cs2.exe。请保持 bin 目录的内容完整（GUI、CLI、引擎和图标需放在同一目录）。",
                "程序文件不完整", MessageBoxButtons.OK, MessageBoxIcon.Error);
        }
    }
}
