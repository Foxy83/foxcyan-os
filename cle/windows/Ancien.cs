using System;
using System.Collections.Generic;
using System.ComponentModel;
using System.Diagnostics;
using System.Drawing;
using System.Drawing.Drawing2D;
using System.Drawing.Text;
using System.IO;
using System.Management;
using System.Net;
using System.Runtime.InteropServices;
using System.Security.Cryptography;
using System.Text.RegularExpressions;
using System.Threading;
using System.Windows.Forms;
using Microsoft.Win32.SafeHandles;

namespace FoxcyanOSUsb
{
    static class Native
    {
        public const uint GENERIC_READ = 0x80000000;
        public const uint GENERIC_WRITE = 0x40000000;
        public const uint FILE_SHARE_READ = 0x00000001;
        public const uint FILE_SHARE_WRITE = 0x00000002;
        public const uint OPEN_EXISTING = 3;
        public const uint FILE_FLAG_WRITE_THROUGH = 0x80000000;
        public const uint FSCTL_LOCK_VOLUME = 0x00090018;
        public const uint FSCTL_DISMOUNT_VOLUME = 0x00090020;

        [DllImport("kernel32.dll", SetLastError = true, CharSet = CharSet.Unicode)]
        public static extern SafeFileHandle CreateFile(
            string lpFileName, uint dwDesiredAccess, uint dwShareMode,
            IntPtr lpSecurityAttributes, uint dwCreationDisposition,
            uint dwFlagsAndAttributes, IntPtr hTemplateFile);

        [DllImport("kernel32.dll", SetLastError = true)]
        public static extern bool DeviceIoControl(
            SafeFileHandle hDevice, uint dwIoControlCode,
            IntPtr lpInBuffer, uint nInBufferSize,
            IntPtr lpOutBuffer, uint nOutBufferSize,
            out uint lpBytesReturned, IntPtr lpOverlapped);

        [DllImport("user32.dll")]
        public static extern bool ReleaseCapture();
        [DllImport("user32.dll")]
        public static extern IntPtr SendMessage(IntPtr hWnd, int msg, int wp, int lp);

        [DllImport("dwmapi.dll")]
        public static extern int DwmSetWindowAttribute(IntPtr hwnd, int attr, ref int attrValue, int attrSize);
    }

    static class Gfx
    {
        public static GraphicsPath RoundRect(RectangleF r, float rad)
        {
            var p = new GraphicsPath();
            float d = rad * 2f;
            if (d > r.Width) d = r.Width;
            if (d > r.Height) d = r.Height;
            p.AddArc(r.X, r.Y, d, d, 180, 90);
            p.AddArc(r.Right - d, r.Y, d, d, 270, 90);
            p.AddArc(r.Right - d, r.Bottom - d, d, d, 0, 90);
            p.AddArc(r.X, r.Bottom - d, d, d, 90, 90);
            p.CloseFigure();
            return p;
        }
    }

    class NeonButton : Control
    {
        public bool Primary;
        public bool DangerStyle;
        float hover = 0f;
        bool isOver = false;
        System.Windows.Forms.Timer anim;

        public NeonButton(string text, bool primary)
        {
            Text = text;
            Primary = primary;
            DoubleBuffered = true;
            SetStyle(ControlStyles.SupportsTransparentBackColor | ControlStyles.AllPaintingInWmPaint | ControlStyles.UserPaint, true);
            BackColor = Color.Transparent;
            Cursor = Cursors.Hand;
            Font = new Font("Segoe UI", primary ? 10f : 9f, primary ? FontStyle.Bold : FontStyle.Regular);
            anim = new System.Windows.Forms.Timer { Interval = 16 };
            anim.Tick += (s, e) =>
            {
                float target = isOver && Enabled ? 1f : 0f;
                hover += (target - hover) * 0.22f;
                if (Math.Abs(target - hover) < 0.01f) { hover = target; anim.Stop(); }
                Invalidate();
            };
        }

        protected override void OnMouseEnter(EventArgs e) { isOver = true; anim.Start(); base.OnMouseEnter(e); }
        protected override void OnMouseLeave(EventArgs e) { isOver = false; anim.Start(); base.OnMouseLeave(e); }
        protected override void OnEnabledChanged(EventArgs e) { Invalidate(); base.OnEnabledChanged(e); }

        protected override void OnPaint(PaintEventArgs e)
        {
            var g = e.Graphics;
            g.SmoothingMode = SmoothingMode.AntiAlias;
            g.TextRenderingHint = TextRenderingHint.ClearTypeGridFit;
            var rect = new RectangleF(1, 1, Width - 3, Height - 3);
            using (var path = Gfx.RoundRect(rect, 11f))
            {
                if (!Enabled)
                {
                    using (var br = new SolidBrush(Color.FromArgb(14, 34, 44))) g.FillPath(br, path);
                    using (var pen = new Pen(Color.FromArgb(30, 62, 76), 1f)) g.DrawPath(pen, path);
                    TextRenderer.DrawText(g, Text, Font, ClientRectangle, Color.FromArgb(88, 122, 134),
                        TextFormatFlags.HorizontalCenter | TextFormatFlags.VerticalCenter);
                    return;
                }
                if (Primary)
                {
                    int g2 = (int)(229 + hover * 22);
                    using (var br = new LinearGradientBrush(rect,
                        Color.FromArgb(0, Math.Min(255, g2), 255),
                        Color.FromArgb((int)(hover * 60), Math.Min(255, 200 + (int)(hover * 45)), 240), 15f))
                        g.FillPath(br, path);
                    if (hover > 0.05f)
                        using (var pen = new Pen(Color.FromArgb((int)(hover * 190), 160, 250, 255), 1.8f))
                            g.DrawPath(pen, path);
                    TextRenderer.DrawText(g, Text, Font, ClientRectangle, Color.FromArgb(2, 22, 27),
                        TextFormatFlags.HorizontalCenter | TextFormatFlags.VerticalCenter);
                }
                else
                {
                    int r = DangerStyle ? (int)(38 + hover * 40) : (int)(14 + hover * 12);
                    int gr = DangerStyle ? (int)(18 + hover * 10) : (int)(38 + hover * 24);
                    int bl = DangerStyle ? (int)(26 + hover * 14) : (int)(50 + hover * 28);
                    using (var br = new SolidBrush(Color.FromArgb(r, gr, bl))) g.FillPath(br, path);
                    Color bd = DangerStyle
                        ? Color.FromArgb((int)(110 + hover * 130), 255, 92, 114)
                        : Color.FromArgb((int)(85 + hover * 160), 0, 229, 255);
                    using (var pen = new Pen(bd, 1.2f)) g.DrawPath(pen, path);
                    TextRenderer.DrawText(g, Text, Font, ClientRectangle,
                        DangerStyle ? Color.FromArgb(255, 160, 174) : Color.FromArgb(228, 248, 252),
                        TextFormatFlags.HorizontalCenter | TextFormatFlags.VerticalCenter);
                }
            }
        }
    }

    class NeonProgress : Control
    {
        public float Target = 0f;
        float current = 0f;
        float shimmer = 0f;

        public NeonProgress()
        {
            DoubleBuffered = true;
            SetStyle(ControlStyles.SupportsTransparentBackColor, true);
            BackColor = Color.Transparent;
        }

        public void Tick()
        {
            current += (Target - current) * 0.14f;
            if (Math.Abs(Target - current) < 0.0005f) current = Target;
            shimmer = (shimmer + 0.018f) % 1.6f;
            Invalidate();
        }

        protected override void OnPaint(PaintEventArgs e)
        {
            var g = e.Graphics;
            g.SmoothingMode = SmoothingMode.AntiAlias;
            var r = new RectangleF(0.5f, 0.5f, Width - 1.5f, Height - 1.5f);
            using (var bg = Gfx.RoundRect(r, r.Height / 2f))
            {
                using (var br = new SolidBrush(Color.FromArgb(12, 36, 46))) g.FillPath(br, bg);
                using (var pen = new Pen(Color.FromArgb(65, 0, 229, 255), 1f)) g.DrawPath(pen, bg);

                float fillW = Math.Max(0, r.Width * Math.Max(0f, Math.Min(1f, current)));
                if (fillW > 2f)
                {
                    g.SetClip(bg);
                    var fr = new RectangleF(r.X, r.Y, fillW, r.Height);
                    using (var fp = Gfx.RoundRect(fr, r.Height / 2f))
                    using (var lbr = new LinearGradientBrush(fr, Color.FromArgb(0, 172, 193), Color.FromArgb(95, 242, 255), 0f))
                    {
                        g.FillPath(lbr, fp);
                        // Reflet lumineux glissant
                        float sx = -60f + shimmer * (Width + 120f);
                        using (var sh = new LinearGradientBrush(new RectangleF(sx - 50, 0, 100, Height),
                            Color.FromArgb(0, 255, 255, 255), Color.FromArgb(115, 255, 255, 255), 0f))
                        {
                            sh.SetBlendTriangularShape(0.5f);
                            g.FillRectangle(sh, sx - 50, 0, 100, Height);
                        }
                    }
                    g.ResetClip();
                }
            }
        }
    }

    class NeonToggle : Control
    {
        public bool Checked { get { return isChecked; } set { if (isChecked != value) { isChecked = value; anim.Start(); Invalidate(); } } }
        bool isChecked = false;
        float pos = 0f;
        System.Windows.Forms.Timer anim;

        public NeonToggle(string text)
        {
            Text = text;
            DoubleBuffered = true;
            SetStyle(ControlStyles.SupportsTransparentBackColor | ControlStyles.AllPaintingInWmPaint | ControlStyles.UserPaint, true);
            BackColor = Color.Transparent;
            Cursor = Cursors.Hand;
            Font = new Font("Segoe UI", 9.2f);
            anim = new System.Windows.Forms.Timer { Interval = 16 };
            anim.Tick += (s, e) =>
            {
                float t = isChecked ? 1f : 0f;
                pos += (t - pos) * 0.24f;
                if (Math.Abs(t - pos) < 0.01f) { pos = t; anim.Stop(); }
                Invalidate();
            };
            Click += (s, e) => { if (Enabled) Checked = !Checked; };
        }

        protected override void OnPaint(PaintEventArgs e)
        {
            var g = e.Graphics;
            g.SmoothingMode = SmoothingMode.AntiAlias;
            g.TextRenderingHint = TextRenderingHint.ClearTypeGridFit;
            var track = new RectangleF(1, (Height - 20) / 2f, 38, 20);
            using (var tp = Gfx.RoundRect(track, 10f))
            {
                int r = (int)(20 - pos * 20), gr = (int)(54 + pos * 175), bl = (int)(66 + pos * 189);
                using (var br = new SolidBrush(Color.FromArgb(r, gr, bl))) g.FillPath(br, tp);
                using (var pen = new Pen(Color.FromArgb(pos > 0.5f ? 210 : 85, 0, 229, 255), 1.1f)) g.DrawPath(pen, tp);
            }
            float kx = 3.5f + pos * 18f;
            float ky = (Height - 15) / 2f;
            using (var kbr = new SolidBrush(pos > 0.5f ? Color.FromArgb(2, 22, 27) : Color.FromArgb(228, 246, 250)))
                g.FillEllipse(kbr, kx, ky, 15, 15);
            TextRenderer.DrawText(g, Text, Font, new Rectangle(48, 0, Width - 48, Height),
                isChecked ? Color.FromArgb(0, 229, 255) : Color.FromArgb(255, 204, 128),
                TextFormatFlags.VerticalCenter | TextFormatFlags.EndEllipsis);
        }
    }

    class NeonDropdown : Control
    {
        public List<object> Items = new List<object>();
        public int SelectedIndex = -1;
        public object SelectedItem { get { return SelectedIndex >= 0 && SelectedIndex < Items.Count ? Items[SelectedIndex] : null; } }
        float hover = 0f;
        bool isOver = false;
        System.Windows.Forms.Timer anim;
        ContextMenuStrip menu;

        public NeonDropdown()
        {
            DoubleBuffered = true;
            SetStyle(ControlStyles.SupportsTransparentBackColor | ControlStyles.AllPaintingInWmPaint | ControlStyles.UserPaint, true);
            BackColor = Color.Transparent;
            Cursor = Cursors.Hand;
            Font = new Font("Segoe UI", 9.3f);
            anim = new System.Windows.Forms.Timer { Interval = 16 };
            anim.Tick += (s, e) =>
            {
                float t = isOver && Enabled ? 1f : 0f;
                hover += (t - hover) * 0.22f;
                if (Math.Abs(t - hover) < 0.01f) { hover = t; anim.Stop(); }
                Invalidate();
            };
            menu = new ContextMenuStrip { ShowImageMargin = false, BackColor = Color.FromArgb(8, 26, 36), ForeColor = Color.FromArgb(236, 250, 255) };
            menu.Renderer = new DarkMenuRenderer();
            Click += (s, e) => OpenMenu();
        }

        void OpenMenu()
        {
            if (!Enabled || Items.Count == 0) return;
            menu.Items.Clear();
            for (int i = 0; i < Items.Count; i++)
            {
                int idx = i;
                var mi = new ToolStripMenuItem(Items[i].ToString()) { ForeColor = Color.FromArgb(236, 250, 255), BackColor = Color.FromArgb(8, 26, 36) };
                mi.Click += (s, e) => { SelectedIndex = idx; Invalidate(); };
                menu.Items.Add(mi);
            }
            menu.MinimumSize = new Size(Width, 0);
            menu.Show(this, new Point(0, Height + 4));
        }

        protected override void OnMouseEnter(EventArgs e) { isOver = true; anim.Start(); base.OnMouseEnter(e); }
        protected override void OnMouseLeave(EventArgs e) { isOver = false; anim.Start(); base.OnMouseLeave(e); }

        protected override void OnPaint(PaintEventArgs e)
        {
            var g = e.Graphics;
            g.SmoothingMode = SmoothingMode.AntiAlias;
            g.TextRenderingHint = TextRenderingHint.ClearTypeGridFit;
            var r = new RectangleF(0.5f, 0.5f, Width - 1.5f, Height - 1.5f);
            using (var p = Gfx.RoundRect(r, 10f))
            {
                using (var br = new SolidBrush(Color.FromArgb(10 + (int)(hover * 6), 28 + (int)(hover * 12), 38 + (int)(hover * 14))))
                    g.FillPath(br, p);
                using (var pen = new Pen(Color.FromArgb((int)(90 + hover * 140), 0, 229, 255), 1.2f))
                    g.DrawPath(pen, p);
            }
            string txt = SelectedItem != null ? SelectedItem.ToString() : "Aucune clé USB détectée — branche ta clé (détection auto)";
            TextRenderer.DrawText(g, txt, Font, new Rectangle(12, 0, Width - 38, Height),
                SelectedItem is UsbDisk ? Color.FromArgb(236, 250, 255) : Color.FromArgb(156, 190, 202),
                TextFormatFlags.VerticalCenter | TextFormatFlags.EndEllipsis);
            // Flèche cyan anti-aliasée
            using (var pen = new Pen(Color.FromArgb(0, 229, 255), 2f) { StartCap = LineCap.Round, EndCap = LineCap.Round })
            {
                float cx = Width - 18, cy = Height / 2f - 2;
                g.DrawLine(pen, cx - 5, cy, cx, cy + 5);
                g.DrawLine(pen, cx, cy + 5, cx + 5, cy);
            }
        }

        class DarkMenuRenderer : ToolStripProfessionalRenderer
        {
            protected override void OnRenderMenuItemBackground(ToolStripItemRenderEventArgs e)
            {
                using (var br = new SolidBrush(e.Item.Selected ? Color.FromArgb(0, 155, 180) : Color.FromArgb(8, 26, 36)))
                    e.Graphics.FillRectangle(br, new Rectangle(Point.Empty, e.Item.Size));
            }
            protected override void OnRenderToolStripBorder(ToolStripRenderEventArgs e)
            {
                using (var pen = new Pen(Color.FromArgb(120, 0, 229, 255), 1f))
                    e.Graphics.DrawRectangle(pen, 0, 0, e.AffectedBounds.Width - 1, e.AffectedBounds.Height - 1);
            }
        }
    }

    class FoxMiniGame : Control
    {
        // Portage exact 1:1 de surf.foxcyan.fr/jeu/renard.js ("Le renard et le berger")
        const int H = 112;
        const int SOL = 96;
        int W = 320;

        class Sprite
        {
            public Bitmap Bmp;
            public string[] Lines;
            public int W { get { return Bmp.Width; } }
            public int H { get { return Bmp.Height; } }
        }
        struct Obs { public char K; public double X, P; }
        struct Part { public double X, Y, VX, VY, T; }
        struct Mou { public double X, Y; }

        static readonly Dictionary<char, Color> PAL = new Dictionary<char, Color>
        {
            { 'c', Color.FromArgb(0x00, 0xe5, 0xff) },
            { 'd', Color.FromArgb(0x00, 0x89, 0xa3) },
            { 'w', Color.FromArgb(0xea, 0xfc, 0xff) },
            { 'k', Color.FromArgb(0x02, 0x14, 0x1a) },
            { 'g', Color.FromArgb(0x7f, 0xb4, 0xc1) },
            { 'b', Color.FromArgb(0x3d, 0x74, 0x82) },
            { 's', Color.FromArgb(0xbf, 0xe9, 0xf1) }
        };

        static readonly string[] F0 = {
            "..............c...c..", "..............cc.cc..", ".ddd..........ccccc..",
            "wdccd.........cckccc.", "wwdcccd......cccccccc", ".wdcccccccccccccccwwk",
            "..dcccccccccccccccw..", "....ccccccccccccww...", "....cccccccccccww....",
            "....cccccccccccw....."
        };
        static readonly string[] D0 = {
            "ww..............", "www.b..........w", "bwwbbb........bw", "bkbbbbb......bb.",
            "wwwbbbbbbbbbbbb.", "kwwwbbbbbbbbbbb.", "..wwwbbbbbbbbb..", "...wwwbbbbbbbw.."
        };
        static readonly string[] BERGER_L = {
            ".www.......", "ww.w..bbbb.", "w..w.bbbbbb", "...w.gssssg", "...w..sksk.",
            "...w..ssss.", "...w..wwww.", "...w.bgggb.", "...wbbgggbb", "...wsbggbbb",
            "...ws.gggbb", "...w..gggbb", "...w.ggggbb", "...w.ggggb.", "...w.bbbbb.",
            "...w.ggggg.", "...w.ggggg.", "...w.ggggg.", "...w.ggggg.", "...w.gg.gg.",
            "...w.gg.gg.", "...w.gg.gg.", "...w.bb.bb.", "...w.bb.bb.", "...wbbbbbb."
        };
        static readonly string[] MOUTON_L = {
            "..wwwww..", ".wwwwwwwg", "wwwwwwwgk", "wwwwwwwgg", ".wwwwwww.", "..g..g..."
        };

        static readonly int[] DIGITS = { 31599, 11415, 29671, 29647, 23497, 31183, 31215, 29257, 31727, 31695 };

        Sprite[] sRenard, sChien;
        Sprite sSaut, sKo, sBerger, sMouton;
        Bitmap frameBuf;
        Random rnd = new Random();

        double jx, jy, jv, vit, dist, pro, jt, tenu, choc, flash, reste;
        bool bas, touche, neufRec;
        string etat = "pret";
        int record = 0, lastScore = 0;
        List<Obs> obs = new List<Obs>();
        List<Part> part = new List<Part>();
        Mou[] mou;
        int[,] etoiles;

        static string[] Concat(string[] a, string[] b)
        {
            var r = new string[a.Length + b.Length];
            Array.Copy(a, r, a.Length);
            Array.Copy(b, 0, r, a.Length, b.Length);
            return r;
        }

        static Sprite MakeSprite(string[] lines)
        {
            int w = 0;
            for (int i = 0; i < lines.Length; i++) if (lines[i].Length > w) w = lines[i].Length;
            var bmp = new Bitmap(w, lines.Length, System.Drawing.Imaging.PixelFormat.Format32bppArgb);
            for (int y = 0; y < lines.Length; y++)
            {
                string row = lines[y];
                for (int x = 0; x < row.Length; x++)
                {
                    Color col;
                    if (PAL.TryGetValue(row[x], out col)) bmp.SetPixel(x, y, col);
                }
            }
            return new Sprite { Bmp = bmp, Lines = lines };
        }

        public FoxMiniGame()
        {
            DoubleBuffered = true;
            SetStyle(ControlStyles.SupportsTransparentBackColor | ControlStyles.AllPaintingInWmPaint | ControlStyles.UserPaint, true);
            BackColor = Color.Transparent;
            Cursor = Cursors.Hand;

            var r0 = Concat(F0, new[] { "...cc.cc....cc.cc....", "..cc...cc..cc...cc...", "..d.....d..d.....d..." });
            var r1 = Concat(F0, new[] { "....cccc....cccc.....", "....cc.cc...cc.cc....", ".....d..d....d..d...." });
            var saut = Concat(F0, new[] { "..ccc......cccc......", ".dd...........dd.....", "....................." });
            var koHead = (string[])F0.Clone();
            koHead[3] = "wdccd.........cwkwcc.";
            var ko = Concat(koHead, new[] { "...cc.cc....cc.cc....", "..cc...cc..cc...cc...", "..d.....d..d.....d..." });

            sRenard = new[] { MakeSprite(r0), MakeSprite(r1) };
            sSaut = MakeSprite(saut);
            sKo = MakeSprite(ko);
            sChien = new[]
            {
                MakeSprite(Concat(D0, new[] { "...ww.bb..bb.ww.", "..ww...bb.b...w.", "..w.....b.w...w." })),
                MakeSprite(Concat(D0, new[] { "....wwbb..bbww..", "....w.bb..bb.w..", "....w..b...b.w.." }))
            };
            sBerger = MakeSprite(BERGER_L);
            sMouton = MakeSprite(MOUTON_L);

            etoiles = new int[40, 3];
            for (int i = 0; i < 40; i++) { etoiles[i, 0] = (i * 83) % 640; etoiles[i, 1] = (i * 37) % 52 + 4; etoiles[i, 2] = (i % 4 != 0) ? 35 : 80; }

            Neuf();
            obs.Add(new Obs { K = 'c', X = 120, P = 0 });
            obs.Add(new Obs { K = 'b', X = 210, P = 0 });

            MouseDown += (s, e) => { if (e.Button == MouseButtons.Left) Appuie(); };
            MouseUp += (s, e) => { if (e.Button == MouseButtons.Left) Relache(); };
        }

        void Neuf()
        {
            jx = 0; jy = 0; jv = 0; vit = 100; dist = 0; pro = 130; jt = 0; tenu = 0; choc = 0; flash = 0; bas = false;
            obs.Clear();
            part.Clear();
            mou = new[] { new Mou { X = 120, Y = 74 }, new Mou { X = 260, Y = 70 } };
        }

        public void Appuie()
        {
            if (etat == "pret" || etat == "ko") { Partir(); return; }
            if (etat == "jeu" && jy >= 0) { jv = -196; tenu = 0.24; touche = true; Poudre(5); }
        }

        public void Relache() { touche = false; }
        public void Descend() { if (etat == "jeu" && jy < 0) bas = true; }

        void Partir()
        {
            if (etat == "ko" && choc > 0) return;
            Neuf();
            etat = "jeu";
            jv = -196;
            tenu = 0;
            touche = false;
            neufRec = false;
            Invalidate();
        }

        void Poudre(int n)
        {
            for (int i = 0; i < n; i++)
                part.Add(new Part { X = 30 + rnd.NextDouble() * 12, Y = SOL - 1, VX = -30 - rnd.NextDouble() * 50, VY = -rnd.NextDouble() * 40, T = 0.4 });
        }

        void Pousse()
        {
            double n = dist / 10.0, a = rnd.NextDouble();
            string k = n > 120 && a < 0.36 ? "b" : n > 260 && a > 0.72 ? "cc" : "c";
            double x = jx + W + 20;
            double p = k == "b" ? 0 : 14 + rnd.NextDouble() * 16;
            obs.Add(new Obs { K = k == "b" ? 'b' : 'c', X = x, P = p });
            if (k == "cc") obs.Add(new Obs { K = 'c', X = x + 19, P = p });
            pro = jx + vit * (1.0 + rnd.NextDouble() * 0.9) + (k == "b" ? 40 : 12);
        }

        static bool Touchent(string[] a, double ax, double ay, string[] b, double bx, double by)
        {
            int obx = (int)Math.Round(bx - ax), oby = (int)Math.Round(by - ay), n = 0;
            int y0 = Math.Max(0, oby), y1 = Math.Min(10, oby + b.Length);
            for (int y = y0; y < y1; y++)
            {
                if (y >= a.Length) continue;
                string r = a[y], q = b[y - oby];
                int x0 = Math.Max(2, obx), x1 = Math.Min(r.Length, obx + q.Length);
                for (int x = x0; x < x1; x++)
                    if (r[x] != '.' && q[x - obx] != '.' && ++n > 3) return true;
            }
            return false;
        }

        void Pas(double d)
        {
            jt += d;
            if (etat != "jeu")
            {
                if (choc > 0) choc -= d;
                for (int i = part.Count - 1; i >= 0; i--) { var p = part[i]; p.T -= d; part[i] = p; }
                return;
            }
            vit = Math.Min(250, 100 + dist * 0.018);
            jx += vit * d;
            dist += vit * d;
            int av = (int)Math.Floor((dist - vit * d) / 1000.0), ap = (int)Math.Floor(dist / 1000.0);
            if (ap > av) flash = 0.9;
            if (flash > 0) flash -= d;
            if (jx > pro) Pousse();

            if (touche && tenu > 0 && jv < 0) { tenu -= d; jv += 300 * d; }
            else jv += (bas ? 2100 : 860) * d;
            jy += jv * d;
            if (jy >= 0) { if (jv > 120) Poudre(4); jy = 0; jv = 0; bas = false; }

            for (int i = obs.Count - 1; i >= 0; i--)
            {
                var o = obs[i]; o.X -= o.P * d;
                if (o.X <= jx - 30) obs.RemoveAt(i); else obs[i] = o;
            }
            for (int i = part.Count - 1; i >= 0; i--)
            {
                var p = part[i]; p.X += p.VX * d; p.Y += p.VY * d; p.VY += 160 * d; p.T -= d;
                if (p.T <= 0) part.RemoveAt(i); else part[i] = p;
            }

            double fx = 22, fy = SOL - 13 + jy;
            for (int i = 0; i < obs.Count; i++)
            {
                var o = obs[i];
                var s = o.K == 'b' ? sBerger : sChien[0];
                double bx = o.X - jx;
                if (bx < fx + 21 && bx + s.W > fx && Touchent(sRenard[0].Lines, fx, fy, s.Lines, bx, SOL - s.H))
                {
                    etat = "ko";
                    choc = 0.45;
                    lastScore = (int)Math.Floor(dist / 10.0);
                    neufRec = lastScore > record;
                    if (neufRec) record = lastScore;
                    return;
                }
            }
        }

        public void Tick(float dt)
        {
            if (etat == "jeu" || choc > 0)
            {
                reste += Math.Min(0.05, dt);
                while (reste > 1.0 / 120.0) { Pas(1.0 / 120.0); reste -= 1.0 / 120.0; }
                Invalidate();
            }
        }

        static void Chiffres(Graphics g, int n, int x, int y, Color col)
        {
            string s = n.ToString().PadLeft(5, '0');
            using (var br = new SolidBrush(col))
                for (int i = 0; i < s.Length; i++)
                {
                    int mask = DIGITS[s[i] - '0'];
                    for (int b = 0; b < 15; b++)
                        if (((mask >> (14 - b)) & 1) != 0)
                            g.FillRectangle(br, x + i * 5 + (b % 3), y + (b / 3), 1, 1);
                }
        }

        void Colline(Graphics g, int y, double a, double f, double v, Color col)
        {
            using (var br = new SolidBrush(col))
                for (int x = 0; x < W; x += 2)
                {
                    double u = (x + jx * v) * f;
                    int h = (int)Math.Round(Math.Sin(u) * a + Math.Sin(u * 2.3 + 1) * a * 0.45);
                    g.FillRectangle(br, x, y + h, 2, H);
                }
        }

        void RenderFrame()
        {
            int targetW = Math.Max(200, Math.Min(560, (int)Math.Round((double)H * Width / Math.Max(1, Height))));
            if (frameBuf == null || frameBuf.Width != targetW)
            {
                W = targetW;
                if (frameBuf != null) frameBuf.Dispose();
                frameBuf = new Bitmap(W, H, System.Drawing.Imaging.PixelFormat.Format32bppRgb);
            }
            using (var g = Graphics.FromImage(frameBuf))
            {
                g.SmoothingMode = SmoothingMode.None;
                g.InterpolationMode = InterpolationMode.NearestNeighbor;
                g.PixelOffsetMode = PixelOffsetMode.Half;

                int n = (int)Math.Floor(dist / 10.0);
                bool nuit = ((n / 500) % 2) == 1;
                if (choc > 0) g.TranslateTransform((float)((rnd.NextDouble() - 0.5) * 4 * choc), (float)((rnd.NextDouble() - 0.5) * 4 * choc));

                Color sky = nuit ? Color.FromArgb(0x01, 0x05, 0x08) : Color.FromArgb(0x03, 0x15, 0x1b);
                using (var br = new SolidBrush(sky)) g.FillRectangle(br, -4, -4, W + 8, H + 8);

                for (int i = 0; i < 40; i++)
                {
                    int sx = (int)((((etoiles[i, 0] - jx * 0.03) % 640) + 640) % 640);
                    if (sx < W)
                    {
                        int alpha = (int)(etoiles[i, 2] * (nuit ? 2.55 : 1.27));
                        using (var br = new SolidBrush(Color.FromArgb(alpha, 0xea, 0xfc, 0xff)))
                            g.FillRectangle(br, sx, etoiles[i, 1], 1, 1);
                    }
                }

                int lx = (int)(W * 0.78);
                using (var br = new SolidBrush(nuit ? Color.FromArgb(0xbf, 0xe9, 0xf1) : Color.FromArgb(0x00, 0xe5, 0xff)))
                    for (int i = -9; i <= 9; i++) { int rx = (int)Math.Round(Math.Sqrt(81 - i * i)); g.FillRectangle(br, lx - rx, 27 + i, rx * 2, 1); }
                if (nuit)
                    using (var br = new SolidBrush(sky))
                        for (int i = -8; i <= 8; i++) { int rx = (int)Math.Round(Math.Sqrt(64 - i * i)); g.FillRectangle(br, lx + 5 - rx, 24 + i, rx * 2, 1); }

                Colline(g, 70, 8, 0.021, 0.08, nuit ? Color.FromArgb(0x03, 0x22, 0x2b) : Color.FromArgb(0x06, 0x36, 0x42));
                Colline(g, 82, 5, 0.034, 0.22, nuit ? Color.FromArgb(0x02, 0x19, 0x20) : Color.FromArgb(0x04, 0x26, 0x2f));

                for (int k = 0; k < mou.Length; k++)
                {
                    double mx = mou[k].X - jx * 0.22;
                    if (mx < -12) mou[k].X += W + 60 + k * 50;
                    else
                    {
                        var cm = new System.Drawing.Imaging.ColorMatrix { Matrix33 = 0.4f };
                        using (var ia = new System.Drawing.Imaging.ImageAttributes())
                        {
                            ia.SetColorMatrix(cm);
                            g.DrawImage(sMouton.Bmp, new Rectangle((int)mx, 74 + k * 4, sMouton.W, sMouton.H), 0, 0, sMouton.W, sMouton.H, GraphicsUnit.Pixel, ia);
                        }
                    }
                }

                using (var br = new SolidBrush(Color.FromArgb(0x02, 0x0d, 0x11))) g.FillRectangle(br, -4, SOL, W + 8, 40);
                using (var br = new SolidBrush(Color.FromArgb(0x00, 0xe5, 0xff))) g.FillRectangle(br, -4, SOL, W + 8, 1);
                using (var br = new SolidBrush(Color.FromArgb(0x0c, 0x55, 0x63)))
                    for (int i = 0; i < 40; i++)
                    {
                        int gx = (int)((((i * 47 - jx) % (40 * 47)) + 40 * 47) % (40 * 47));
                        if (gx < W)
                        {
                            g.FillRectangle(br, gx, SOL + 3 + (i * 7) % 11, 2 + (i % 4), 1);
                            if (i % 3 == 0) { g.FillRectangle(br, gx + 9, SOL - 2, 1, 2); g.FillRectangle(br, gx + 11, SOL - 3, 1, 3); }
                        }
                    }

                for (int i = 0; i < obs.Count; i++)
                {
                    var o = obs[i];
                    var s = o.K == 'b' ? sBerger : sChien[((int)(jt * 9)) % 2];
                    int oy = SOL - s.H + (o.K == 'b' && etat == "jeu" ? ((((int)(jt * 5)) % 2) * -1 + 1) : 0);
                    g.DrawImageUnscaled(s.Bmp, (int)Math.Round(o.X - jx), oy);
                }

                using (var br = new SolidBrush(Color.FromArgb(0x5f, 0xc3, 0xd3)))
                    for (int i = 0; i < part.Count; i++)
                        if (part[i].T > 0) g.FillRectangle(br, (int)part[i].X, (int)part[i].Y, 1, 1);

                var fs = etat == "ko" ? sKo : jy < 0 ? sSaut : sRenard[etat == "jeu" ? ((int)(jt * 11)) % 2 : 0];
                g.DrawImageUnscaled(fs.Bmp, 22, (int)Math.Round(SOL - 13 + jy));

                g.ResetTransform();
                if (record > 0) Chiffres(g, record, W - 62, 5, Color.FromArgb(0x5f, 0x97, 0xa3));
                if (!(flash > 0 && (((int)(flash * 8)) % 2 == 1))) Chiffres(g, n, W - 30, 5, Color.FromArgb(0xea, 0xfc, 0xff));
            }
        }

        protected override void OnPaint(PaintEventArgs e)
        {
            RenderFrame();
            var g = e.Graphics;
            var r = new RectangleF(0.5f, 0.5f, Width - 1.5f, Height - 1.5f);
            using (var clip = Gfx.RoundRect(r, 14f))
            {
                g.SetClip(clip);
                g.InterpolationMode = InterpolationMode.NearestNeighbor;
                g.PixelOffsetMode = PixelOffsetMode.Half;
                g.DrawImage(frameBuf, new Rectangle(0, 0, Width, Height));

                if (etat == "pret" || (etat == "ko" && choc <= 0))
                {
                    g.SmoothingMode = SmoothingMode.AntiAlias;
                    g.TextRenderingHint = TextRenderingHint.ClearTypeGridFit;
                    string title = etat == "pret" ? "Saute !" : (neufRec ? "Nouveau record !" : "Attrapé !");
                    string sub = etat == "pret"
                        ? "Espace ou clic. Un appui court passe un chien, un appui long passe le berger."
                        : string.Format("{0} points · Record : {1} — Espace ou clic pour rejouer", lastScore, record);
                    using (var ft = new Font("Segoe UI", 14f, FontStyle.Bold))
                    using (var fs = new Font("Segoe UI", 8.5f))
                    {
                        var rt = new Rectangle(8, 12, Width - 16, 28);
                        TextRenderer.DrawText(g, title, ft, new Rectangle(rt.X + 1, rt.Y + 1, rt.Width, rt.Height), Color.FromArgb(2, 8, 11), TextFormatFlags.HorizontalCenter | TextFormatFlags.VerticalCenter);
                        TextRenderer.DrawText(g, title, ft, rt, (etat == "ko" && neufRec) ? Color.FromArgb(0, 229, 255) : Color.FromArgb(238, 252, 255), TextFormatFlags.HorizontalCenter | TextFormatFlags.VerticalCenter);
                        var rs = new Rectangle(12, 42, Width - 24, 22);
                        TextRenderer.DrawText(g, sub, fs, new Rectangle(rs.X + 1, rs.Y + 1, rs.Width, rs.Height), Color.FromArgb(2, 8, 11), TextFormatFlags.HorizontalCenter | TextFormatFlags.VerticalCenter);
                        TextRenderer.DrawText(g, sub, fs, rs, Color.FromArgb(207, 231, 237), TextFormatFlags.HorizontalCenter | TextFormatFlags.VerticalCenter);
                    }
                }

                g.ResetClip();
                g.SmoothingMode = SmoothingMode.AntiAlias;
                using (var pen = new Pen(Color.FromArgb(128, 0, 229, 255), 1.3f)) g.DrawPath(pen, clip);
            }
        }
    }

    class UsbDisk
    {
        public int Index;
        public string Model;
        public long Size;
        public List<string> Letters = new List<string>();
        public override string ToString()
        {
            string l = Letters.Count > 0 ? " (" + string.Join(", ", Letters.ToArray()) + ")" : "";
            double gb = Size / 1073741824.0;
            return string.Format("Disque {0} — {1}{2} — {3:0.0} Go", Index, Model, l, gb);
        }
    }

    class IsoInfo
    {
        public string Version = "";
        public string Name = "";
        public string Url = "";
        public long Size = 0;
        public string Sha256 = "";
    }

    struct Particle { public float X, Y, VX, VY, R, A; }

    class NeonDialog : Form
    {
        public enum Kind { Info, Warning, Error, Success }
        readonly Kind kind;
        readonly string titleTxt, bodyTxt, highlightTxt;
        System.Windows.Forms.Timer fade;

        NeonDialog(string title, string body, Kind k, bool confirm, string okText, string cancelText, string highlight)
        {
            kind = k;
            titleTxt = title;
            bodyTxt = body;
            highlightTxt = highlight ?? "";
            FormBorderStyle = FormBorderStyle.None;
            StartPosition = FormStartPosition.CenterParent;
            ShowInTaskbar = false;
            DoubleBuffered = true;
            BackColor = Color.FromArgb(4, 13, 19);
            ForeColor = Color.FromArgb(236, 250, 255);
            Font = new Font("Segoe UI", 9.5f);
            KeyPreview = true;
            Opacity = 0;

            int w = 468;
            int bodyH = TextRenderer.MeasureText(body, new Font("Segoe UI", 9.5f), new Size(w - 56, 400), TextFormatFlags.WordBreak).Height;
            int hiH = string.IsNullOrEmpty(highlightTxt) ? 0 : 46;
            int h = Math.Max(198, 126 + bodyH + hiH);
            ClientSize = new Size(w, h);

            var btnClose = new NeonButton("✕", false) { Location = new Point(w - 44, 12), Size = new Size(30, 26), DangerStyle = true };
            btnClose.Click += (s, e) => { DialogResult = DialogResult.Cancel; Close(); };
            Controls.Add(btnClose);

            int by = h - 52;
            if (confirm)
            {
                var btnYes = new NeonButton(okText, true) { Location = new Point(26, by), Size = new Size(256, 36) };
                btnYes.Click += (s, e) => { DialogResult = DialogResult.Yes; Close(); };
                var btnNo = new NeonButton(cancelText, false) { Location = new Point(294, by), Size = new Size(148, 36), DangerStyle = false };
                btnNo.Click += (s, e) => { DialogResult = DialogResult.No; Close(); };
                Controls.AddRange(new Control[] { btnYes, btnNo });
            }
            else
            {
                var btnOk = new NeonButton(okText, true) { Location = new Point(w - 156, by), Size = new Size(130, 36) };
                btnOk.Click += (s, e) => { DialogResult = DialogResult.OK; Close(); };
                Controls.Add(btnOk);
            }

            KeyDown += (s, e) =>
            {
                if (e.KeyCode == Keys.Escape) { DialogResult = confirm ? DialogResult.No : DialogResult.OK; Close(); }
                else if (e.KeyCode == Keys.Enter) { DialogResult = confirm ? DialogResult.Yes : DialogResult.OK; Close(); }
            };
            MouseDown += (s, e) => { if (e.Button == MouseButtons.Left && e.Y < 50) { Native.ReleaseCapture(); Native.SendMessage(Handle, 0xA1, 2, 0); } };

            fade = new System.Windows.Forms.Timer { Interval = 16 };
            fade.Tick += (s, e) => { Opacity = Math.Min(1.0, Opacity + 0.14); if (Opacity >= 1.0) fade.Stop(); };
            Shown += (s, e) =>
            {
                try { int pref = 2; Native.DwmSetWindowAttribute(Handle, 33, ref pref, sizeof(int)); } catch { }
                fade.Start();
            };
        }

        Color Accent()
        {
            if (kind == Kind.Warning) return Color.FromArgb(255, 196, 61);
            if (kind == Kind.Error) return Color.FromArgb(255, 92, 114);
            if (kind == Kind.Success) return Color.FromArgb(52, 211, 153);
            return Color.FromArgb(0, 229, 255);
        }

        protected override void OnPaint(PaintEventArgs e)
        {
            var g = e.Graphics;
            g.SmoothingMode = SmoothingMode.AntiAlias;
            g.TextRenderingHint = TextRenderingHint.ClearTypeGridFit;
            Color ac = Accent();

            g.Clear(Color.FromArgb(4, 13, 19));
            using (var gp = new GraphicsPath())
            {
                gp.AddEllipse(Width / 2 - 190, -90, 380, 180);
                using (var pgb = new PathGradientBrush(gp))
                {
                    pgb.CenterColor = Color.FromArgb(46, ac.R, ac.G, ac.B);
                    pgb.SurroundColors = new[] { Color.FromArgb(0, ac.R, ac.G, ac.B) };
                    g.FillEllipse(pgb, Width / 2 - 190, -90, 380, 180);
                }
            }
            using (var pen = new Pen(Color.FromArgb(145, ac.R, ac.G, ac.B), 1.5f))
                g.DrawRectangle(pen, 0.5f, 0.5f, Width - 1.5f, Height - 1.5f);

            // Badge icône vectorielle
            var ir = new RectangleF(24, 16, 28, 28);
            using (var br = new SolidBrush(Color.FromArgb(36, ac.R, ac.G, ac.B))) g.FillEllipse(br, ir);
            using (var pen = new Pen(ac, 1.5f)) g.DrawEllipse(pen, ir);
            using (var fIco = new Font("Segoe UI", 11.5f, FontStyle.Bold))
                TextRenderer.DrawText(g, kind == Kind.Warning ? "!" : kind == Kind.Error ? "✕" : kind == Kind.Success ? "✓" : "i",
                    fIco, Rectangle.Round(ir), ac, TextFormatFlags.HorizontalCenter | TextFormatFlags.VerticalCenter);

            using (var fTitle = new Font("Segoe UI", 11.5f, FontStyle.Bold))
                TextRenderer.DrawText(g, titleTxt, fTitle, new Rectangle(62, 16, Width - 114, 28),
                    Color.FromArgb(242, 252, 255), TextFormatFlags.VerticalCenter | TextFormatFlags.EndEllipsis);

            using (var pen = new Pen(Color.FromArgb(38, ac.R, ac.G, ac.B), 1f))
                g.DrawLine(pen, 24, 52, Width - 24, 52);

            int y = 64;
            if (!string.IsNullOrEmpty(highlightTxt))
            {
                var hr = new RectangleF(26, y, Width - 52, 36);
                using (var hp = Gfx.RoundRect(hr, 10f))
                {
                    using (var hbr = new SolidBrush(Color.FromArgb(10, 30, 40))) g.FillPath(hbr, hp);
                    using (var hpen = new Pen(Color.FromArgb(110, ac.R, ac.G, ac.B), 1.1f)) g.DrawPath(hpen, hp);
                }
                using (var fHi = new Font("Segoe UI", 9.2f, FontStyle.Bold))
                    TextRenderer.DrawText(g, highlightTxt, fHi, new Rectangle(36, y, Width - 72, 36),
                        ac, TextFormatFlags.VerticalCenter | TextFormatFlags.EndEllipsis);
                y += 46;
            }

            using (var fBody = new Font("Segoe UI", 9.5f))
                TextRenderer.DrawText(g, bodyTxt, fBody, new Rectangle(28, y, Width - 56, Height - y - 62),
                    Color.FromArgb(206, 232, 240), TextFormatFlags.WordBreak);
        }

        public static void Show(IWin32Window owner, string title, string body, Kind kind = Kind.Info, string okText = "Compris")
        {
            using (var d = new NeonDialog(title, body, kind, false, okText, "", "")) d.ShowDialog(owner);
        }

        public static bool Confirm(IWin32Window owner, string title, string body, Kind kind = Kind.Warning, string okText = "Continuer", string cancelText = "Annuler", string highlight = "")
        {
            using (var d = new NeonDialog(title, body, kind, true, okText, cancelText, highlight)) return d.ShowDialog(owner) == DialogResult.Yes;
        }
    }

    public class MainForm : Form
    {
        static readonly Color Bg = Color.FromArgb(3, 11, 16);
        static readonly Color Cyan = Color.FromArgb(0, 229, 255);
        static readonly Color TextMain = Color.FromArgb(236, 250, 255);
        static readonly Color TextMuted = Color.FromArgb(148, 184, 196);

        Label lblVersion, lblStatus, lblDetail, lblPct;
        NeonDropdown cmbUsb;
        NeonButton btnRefresh, btnLocalIso, btnStart, btnCancel;
        NeonToggle chkConfirm;
        NeonProgress bar;
        FoxMiniGame foxGame;
        IsoInfo remoteInfo;
        string localIsoPath = "";
        string activeWorkDir = "";
        volatile bool cancelFlag = false;
        bool busy = false;
        int currentPhase = 0; // 0=idle, 1=dl, 2=sha, 3=flash, 4=done
        float tickTime = 0f;
        Particle[] parts;
        System.Windows.Forms.Timer animTimer;
        int usbPollTicks = 0;
        int lastUsbCount = -1;

        public MainForm()
        {
            ServicePointManager.SecurityProtocol = (SecurityProtocolType)3072 | SecurityProtocolType.Tls12;
            Text = "FoxcyanOS — Créateur de clé USB";
            FormBorderStyle = FormBorderStyle.None;
            ClientSize = new Size(620, 676);
            KeyPreview = true;
            StartPosition = FormStartPosition.CenterScreen;
            BackColor = Bg;
            ForeColor = TextMain;
            Font = new Font("Segoe UI", 9.5f);
            DoubleBuffered = true;
            Opacity = 0;
            try { Icon = Icon.ExtractAssociatedIcon(Application.ExecutablePath); } catch { }

            var rnd = new Random(42);
            parts = new Particle[26];
            for (int i = 0; i < parts.Length; i++)
                parts[i] = new Particle
                {
                    X = (float)rnd.NextDouble() * 620f,
                    Y = (float)rnd.NextDouble() * 676f,
                    VX = (float)(rnd.NextDouble() - 0.5) * 0.45f,
                    VY = (float)(rnd.NextDouble() - 0.5) * 0.35f,
                    R = 1.4f + (float)rnd.NextDouble() * 2.2f,
                    A = 0.18f + (float)rnd.NextDouble() * 0.38f
                };

            // Boutons titre (minimiser / fermer)
            var btnMin = new NeonButton("—", false) { Location = new Point(534, 12), Size = new Size(34, 28) };
            btnMin.Click += (s, e) => WindowState = FormWindowState.Minimized;
            var btnClose = new NeonButton("✕", false) { Location = new Point(574, 12), Size = new Size(34, 28), DangerStyle = true };
            btnClose.Click += (s, e) =>
            {
                if (!busy || NeonDialog.Confirm(this, "Opération en cours", "Une opération est en cours sur ta clé USB.\nEs-tu sûr de vouloir quitter maintenant ?", NeonDialog.Kind.Warning, "Oui, quitter", "Rester"))
                {
                    cancelFlag = true;
                    Close();
                }
            };

            // Carte 1 : Source ISO
            lblVersion = new Label
            {
                Text = "Connexion à os.foxcyan.fr…",
                ForeColor = TextMain,
                BackColor = Color.Transparent,
                Location = new Point(40, 160),
                Size = new Size(375, 42)
            };
            btnLocalIso = new NeonButton("Choisir un .iso local", false) { Location = new Point(430, 162), Size = new Size(150, 34) };
            btnLocalIso.Click += (s, e) => PickLocalIso();

            // Carte 2 : Clé USB (100 % custom néon, zéro bordure blanche)
            cmbUsb = new NeonDropdown { Location = new Point(40, 258), Size = new Size(424, 34) };
            btnRefresh = new NeonButton("Actualiser", false) { Location = new Point(474, 258), Size = new Size(106, 34) };
            btnRefresh.Click += (s, e) => LoadUsbDrives(true);

            chkConfirm = new NeonToggle("Je comprends que toutes les données de cette clé USB seront effacées.")
            {
                Location = new Point(40, 300),
                Size = new Size(540, 24)
            };

            // Progression
            lblStatus = new Label
            {
                Text = "Prêt à créer ta clé FoxcyanOS.",
                ForeColor = TextMain,
                BackColor = Color.Transparent,
                Font = new Font("Segoe UI", 10f, FontStyle.Bold),
                Location = new Point(28, 352),
                Size = new Size(490, 22)
            };
            lblPct = new Label
            {
                Text = "0 %",
                ForeColor = Cyan,
                BackColor = Color.Transparent,
                Font = new Font("Segoe UI", 10f, FontStyle.Bold),
                TextAlign = ContentAlignment.MiddleRight,
                Location = new Point(520, 352),
                Size = new Size(72, 22)
            };
            lblDetail = new Label
            {
                Text = "Branche une clé USB de 16 Go minimum pour commencer.",
                ForeColor = TextMuted,
                BackColor = Color.Transparent,
                Location = new Point(28, 376),
                Size = new Size(564, 20)
            };
            bar = new NeonProgress { Location = new Point(28, 404), Size = new Size(564, 14) };

            foxGame = new FoxMiniGame { Location = new Point(28, 430), Size = new Size(564, 174) };

            btnStart = new NeonButton("Créer la clé USB FoxcyanOS", true) { Location = new Point(28, 618), Size = new Size(412, 40) };
            btnStart.Click += (s, e) => StartProcess();
            btnCancel = new NeonButton("Annuler", false) { Location = new Point(452, 618), Size = new Size(140, 40), Enabled = false, DangerStyle = true };
            btnCancel.Click += (s, e) => { cancelFlag = true; btnCancel.Enabled = false; SetStatus("Annulation en cours…", "", -1); };

            Controls.AddRange(new Control[] { btnMin, btnClose, lblVersion, btnLocalIso, cmbUsb, btnRefresh, chkConfirm, lblStatus, lblPct, lblDetail, bar, foxGame, btnStart, btnCancel });

            bool keyHeld = false;
            KeyDown += (s, e) =>
            {
                if (e.KeyCode == Keys.Space || e.KeyCode == Keys.Up || e.KeyCode == Keys.W)
                {
                    if (!keyHeld) { keyHeld = true; foxGame.Appuie(); }
                    e.Handled = true; e.SuppressKeyPress = true;
                }
                else if (e.KeyCode == Keys.Down)
                {
                    foxGame.Descend();
                    e.Handled = true; e.SuppressKeyPress = true;
                }
            };
            KeyUp += (s, e) =>
            {
                if (e.KeyCode == Keys.Space || e.KeyCode == Keys.Up || e.KeyCode == Keys.W)
                {
                    keyHeld = false; foxGame.Relache();
                }
            };
            MouseDown += (s, e) => { if (e.Button == MouseButtons.Left && e.Y < 56) { Native.ReleaseCapture(); Native.SendMessage(Handle, 0xA1, 2, 0); } };

            animTimer = new System.Windows.Forms.Timer { Interval = 16 };
            animTimer.Tick += (s, e) =>
            {
                if (Opacity < 1.0) Opacity = Math.Min(1.0, Opacity + 0.08);
                tickTime += 0.025f;
                for (int i = 0; i < parts.Length; i++)
                {
                    parts[i].X = (parts[i].X + parts[i].VX + 620f) % 620f;
                    parts[i].Y = (parts[i].Y + parts[i].VY + 676f) % 676f;
                }
                bar.Tick();
                foxGame.Tick(0.016f);
                if (!busy && ++usbPollTicks >= 180) { usbPollTicks = 0; LoadUsbDrives(false); }
                Invalidate();
            };

            Shown += (s, e) =>
            {
                try { int pref = 2; Native.DwmSetWindowAttribute(Handle, 33, ref pref, sizeof(int)); } catch { }
                CleanupStaleTempDirs();
                animTimer.Start();
                LoadUsbDrives(true);
                FetchRemoteInfo();
            };
            FormClosing += (s, e) =>
            {
                cancelFlag = true;
                if (!string.IsNullOrEmpty(activeWorkDir)) CleanupTempDir(activeWorkDir);
            };
        }

        protected override void OnPaint(PaintEventArgs e)
        {
            var g = e.Graphics;
            g.SmoothingMode = SmoothingMode.AntiAlias;
            g.TextRenderingHint = TextRenderingHint.ClearTypeGridFit;

            // Fond sombre + halo cyan respirant
            g.Clear(Bg);
            float pulse = 0.5f + 0.5f * (float)Math.Sin(tickTime);
            using (var gp = new GraphicsPath())
            {
                gp.AddEllipse(140, -90, 460, 260);
                using (var pgb = new PathGradientBrush(gp))
                {
                    pgb.CenterColor = Color.FromArgb((int)(36 + pulse * 20), 0, 229, 255);
                    pgb.SurroundColors = new[] { Color.FromArgb(0, 0, 229, 255) };
                    g.FillEllipse(pgb, 140, -90, 460, 260);
                }
            }

            // Particules cyan discrètes
            for (int i = 0; i < parts.Length; i++)
            {
                var p = parts[i];
                using (var br = new SolidBrush(Color.FromArgb((int)(p.A * 255), 0, 229, 255)))
                    g.FillEllipse(br, p.X, p.Y, p.R, p.R);
            }

            // Bordure néon de la fenêtre
            using (var pen = new Pen(Color.FromArgb(95, 0, 229, 255), 1.5f))
                g.DrawRectangle(pen, 0.5f, 0.5f, Width - 1.5f, Height - 1.5f);

            // En-tête + marque FoxcyanOS
            using (var br = new SolidBrush(Cyan)) g.FillEllipse(br, 26, 20, 10, 10);
            using (var fTop = new Font("Segoe UI", 9.5f, FontStyle.Bold))
                g.DrawString("FoxcyanOS · Créateur de clé USB", fTop, Brushes.White, 44, 17);
            using (var pen = new Pen(Color.FromArgb(35, 0, 229, 255), 1f))
                g.DrawLine(pen, 24, 50, Width - 24, 50);

            // Titre principal + sous-titre
            using (var fH1 = new Font("Segoe UI", 17f, FontStyle.Bold))
            using (var brC = new SolidBrush(Cyan))
                g.DrawString("Installer FoxcyanOS sur une clé USB", fH1, brC, 26, 62);
            using (var fSub = new Font("Segoe UI", 9.2f))
            using (var brM = new SolidBrush(TextMuted))
                g.DrawString("Téléchargement automatique, vérification SHA-256 et écriture bootable en un clic.", fSub, brM, 28, 94);

            // Pastilles d'étapes
            string[] steps = { "1. Téléchargement", "2. SHA-256", "3. Clé USB" };
            for (int i = 0; i < 3; i++)
            {
                var sr = new RectangleF(28 + i * 192, 118, 180, 22);
                bool active = currentPhase == i + 1;
                bool done = currentPhase > i + 1;
                using (var sp = Gfx.RoundRect(sr, 11))
                {
                    using (var sbr = new SolidBrush(active ? Color.FromArgb(48, 0, 229, 255) : done ? Color.FromArgb(36, 52, 211, 153) : Color.FromArgb(11, 30, 40)))
                        g.FillPath(sbr, sp);
                    using (var spen = new Pen(active ? Cyan : done ? Color.FromArgb(52, 211, 153) : Color.FromArgb(40, 0, 229, 255), 1f))
                        g.DrawPath(spen, sp);
                    TextRenderer.DrawText(g, (done ? "✓ " : "") + steps[i], new Font("Segoe UI", 8.5f, active || done ? FontStyle.Bold : FontStyle.Regular),
                        Rectangle.Round(sr), active ? Cyan : done ? Color.FromArgb(94, 242, 184) : TextMuted,
                        TextFormatFlags.HorizontalCenter | TextFormatFlags.VerticalCenter);
                }
            }

            // Cartes glassmorphism arrondies
            DrawCard(g, new RectangleF(28, 150, 564, 62));
            DrawCard(g, new RectangleF(28, 224, 564, 110));
            using (var fLbl = new Font("Segoe UI", 9f, FontStyle.Bold))
            using (var brM = new SolidBrush(TextMuted))
                g.DrawString("Clé USB de destination (16 Go minimum recommandés)", fLbl, brM, 40, 236);
        }

        void DrawCard(Graphics g, RectangleF r)
        {
            using (var path = Gfx.RoundRect(r, 14f))
            {
                using (var br = new SolidBrush(Color.FromArgb(205, 8, 26, 35))) g.FillPath(br, path);
                using (var pen = new Pen(Color.FromArgb(60, 0, 229, 255), 1f)) g.DrawPath(pen, path);
            }
        }

        void SetStatus(string main, string detail, int progress, int phase = -1)
        {
            if (InvokeRequired) { BeginInvoke((Action)(() => SetStatus(main, detail, progress, phase))); return; }
            lblStatus.Text = main;
            lblDetail.Text = detail;
            if (phase >= 0) currentPhase = phase;
            if (progress >= 0)
            {
                bar.Target = Math.Max(0f, Math.Min(1f, progress / 1000f));
                lblPct.Text = string.Format("{0:0} %", progress / 10.0);
            }
        }

        void FetchRemoteInfo()
        {
            ThreadPool.QueueUserWorkItem(_ =>
            {
                try
                {
                    using (var wc = new WebClient())
                    {
                        wc.Headers[HttpRequestHeader.UserAgent] = "FoxcyanOS-USB/2.0";
                        string json = wc.DownloadString("https://os.foxcyan.fr/telecharger/info.json");
                        var info = new IsoInfo
                        {
                            Version = JsonStr(json, "version"),
                            Name = JsonStr(json, "nom"),
                            Url = JsonStr(json, "url"),
                            Size = JsonLong(json, "taille"),
                            Sha256 = JsonStr(json, "sha256")
                        };
                        if (string.IsNullOrEmpty(info.Url)) throw new Exception("Aucune image publiée.");
                        remoteInfo = info;
                        BeginInvoke((Action)(() =>
                        {
                            if (string.IsNullOrEmpty(localIsoPath))
                                lblVersion.Text = string.Format("FoxcyanOS {0}  •  {1:0.0} Go\nSource : os.foxcyan.fr (téléchargement automatique)", info.Version, info.Size / 1073741824.0);
                        }));
                    }
                }
                catch (Exception ex)
                {
                    BeginInvoke((Action)(() =>
                    {
                        if (string.IsNullOrEmpty(localIsoPath))
                            lblVersion.Text = "Serveur indisponible (" + ex.Message + ")\nTu peux sélectionner un fichier .iso local.";
                    }));
                }
            });
        }

        static string JsonStr(string json, string key)
        {
            var m = Regex.Match(json, "\"" + key + "\"\\s*:\\s*\"((?:\\\\.|[^\"])*)\"");
            return m.Success ? m.Groups[1].Value.Replace("\\/", "/") : "";
        }
        static long JsonLong(string json, string key)
        {
            var m = Regex.Match(json, "\"" + key + "\"\\s*:\\s*(\\d+)");
            long v; return m.Success && long.TryParse(m.Groups[1].Value, out v) ? v : 0;
        }

        void PickLocalIso()
        {
            using (var ofd = new OpenFileDialog { Filter = "Image ISO (*.iso)|*.iso", Title = "Choisir l'image FoxcyanOS (.iso)" })
            {
                if (ofd.ShowDialog(this) == DialogResult.OK)
                {
                    localIsoPath = ofd.FileName;
                    var fi = new FileInfo(localIsoPath);
                    lblVersion.Text = string.Format("Image locale : {0}  •  {1:0.0} Go\nPrête à être écrite sur la clé USB.", fi.Name, fi.Length / 1073741824.0);
                }
            }
        }

        void LoadUsbDrives(bool force)
        {
            var list = new List<UsbDisk>();
            try
            {
                using (var searcher = new ManagementObjectSearcher("SELECT Index, Model, Size, InterfaceType, MediaType FROM Win32_DiskDrive WHERE InterfaceType='USB'"))
                {
                    foreach (ManagementObject disk in searcher.Get())
                    {
                        string mt = (disk["MediaType"] ?? "").ToString().ToLowerInvariant();
                        if (mt.Contains("fixed") && !mt.Contains("removable") && !mt.Contains("external")) continue;
                        var u = new UsbDisk
                        {
                            Index = Convert.ToInt32(disk["Index"]),
                            Model = (disk["Model"] ?? "Clé USB").ToString().Trim(),
                            Size = disk["Size"] != null ? Convert.ToInt64(disk["Size"]) : 0
                        };
                        using (var parts = new ManagementObjectSearcher("ASSOCIATORS OF {Win32_DiskDrive.DeviceID='\\\\.\\PHYSICALDRIVE" + u.Index + "'} WHERE AssocClass=Win32_DiskDriveToDiskPartition"))
                        {
                            foreach (ManagementObject p in parts.Get())
                            {
                                using (var logs = new ManagementObjectSearcher("ASSOCIATORS OF {Win32_DiskPartition.DeviceID='" + p["DeviceID"] + "'} WHERE AssocClass=Win32_LogicalDiskToPartition"))
                                {
                                    foreach (ManagementObject l in logs.Get())
                                    {
                                        string id = (l["DeviceID"] ?? "").ToString();
                                        if (!string.IsNullOrEmpty(id)) u.Letters.Add(id);
                                    }
                                }
                            }
                        }
                        if (u.Size > 0) list.Add(u);
                    }
                }
            }
            catch { }
            if (!force && list.Count == lastUsbCount) return;
            lastUsbCount = list.Count;
            cmbUsb.Items.Clear();
            foreach (var u in list) cmbUsb.Items.Add(u);
            if (cmbUsb.Items.Count > 0) cmbUsb.SelectedIndex = 0;
            else { cmbUsb.Items.Add("Aucune clé USB détectée — branche ta clé (détection auto)"); cmbUsb.SelectedIndex = 0; }
            cmbUsb.Invalidate();
        }

        void StartProcess()
        {
            if (busy) return;
            var disk = cmbUsb.SelectedItem as UsbDisk;
            if (disk == null)
            {
                NeonDialog.Show(this, "Aucune clé USB détectée", "Branche une clé USB de 16 Go minimum — elle sera détectée automatiquement.", NeonDialog.Kind.Warning);
                return;
            }
            if (string.IsNullOrEmpty(localIsoPath) && remoteInfo == null)
            {
                NeonDialog.Show(this, "Image manquante", "Attends la détection de la dernière version de FoxcyanOS ou choisis un fichier .iso local.", NeonDialog.Kind.Warning);
                return;
            }
            long needSize = !string.IsNullOrEmpty(localIsoPath) ? new FileInfo(localIsoPath).Length : remoteInfo.Size;
            if (disk.Size < needSize)
            {
                NeonDialog.Show(this, "Clé USB trop petite", string.Format("Cette clé USB ({0:0.0} Go) est trop petite pour l'image FoxcyanOS ({1:0.0} Go).\nUtilise une clé d'au moins 16 Go.", disk.Size / 1073741824.0, needSize / 1073741824.0), NeonDialog.Kind.Error);
                return;
            }
            if (!chkConfirm.Checked)
            {
                NeonDialog.Show(this, "Confirmation requise", "Active le bouton de confirmation avant de lancer la création de ta clé USB.", NeonDialog.Kind.Warning);
                return;
            }
            if (!NeonDialog.Confirm(this, "Confirmer l'effacement", "DERNIÈRE CONFIRMATION\n\nToutes les données présentes sur cette clé USB seront définitivement effacées.\nVeux-tu continuer ?", NeonDialog.Kind.Warning, "Oui, effacer et créer", "Annuler", disk.ToString()))
                return;

            busy = true;
            cancelFlag = false;
            btnStart.Enabled = btnRefresh.Enabled = btnLocalIso.Enabled = cmbUsb.Enabled = chkConfirm.Enabled = false;
            btnCancel.Enabled = true;

            ThreadPool.QueueUserWorkItem(_ => RunPipeline(disk));
        }

        static void CleanupTempDir(string dir)
        {
            if (string.IsNullOrEmpty(dir)) return;
            for (int i = 0; i < 6; i++)
            {
                try
                {
                    if (!Directory.Exists(dir)) return;
                    Directory.Delete(dir, true);
                    return;
                }
                catch { Thread.Sleep(250); }
            }
        }

        static void CleanupStaleTempDirs()
        {
            try
            {
                foreach (string d in Directory.GetDirectories(Path.GetTempPath(), "FoxcyanOS-USB-*"))
                    try { Directory.Delete(d, true); } catch { }
            }
            catch { }
        }

        void RunPipeline(UsbDisk disk)
        {
            string workDir = "";
            try
            {
                string isoFile = localIsoPath;
                if (string.IsNullOrEmpty(isoFile))
                {
                    workDir = Path.Combine(Path.GetTempPath(), "FoxcyanOS-USB-" + Guid.NewGuid().ToString("N").Substring(0, 8));
                    Directory.CreateDirectory(workDir);
                    activeWorkDir = workDir;
                    isoFile = Path.Combine(workDir, remoteInfo.Name);
                    DownloadWithResume(remoteInfo, isoFile);
                    if (cancelFlag) throw new OperationCanceledException();
                    if (!string.IsNullOrEmpty(remoteInfo.Sha256))
                    {
                        VerifySha256(isoFile, remoteInfo.Sha256);
                        if (cancelFlag) throw new OperationCanceledException();
                    }
                }
                FlashToUsb(isoFile, disk, workDir);
                if (cancelFlag) throw new OperationCanceledException();
                if (!string.IsNullOrEmpty(workDir))
                {
                    SetStatus("Nettoyage des fichiers temporaires…", "Suppression de l'image ISO et du dossier temporaire…", 990, 3);
                    CleanupTempDir(workDir);
                    activeWorkDir = "";
                }
                SetStatus("Terminé ! Ta clé USB FoxcyanOS est prête.", "Fichiers temporaires supprimés. Redémarre et choisis la clé (F12 / F8 / Suppr).", 1000, 4);
                BeginInvoke((Action)(() => NeonDialog.Show(this, "Clé USB FoxcyanOS prête !", "Ta clé USB FoxcyanOS est prête !\n\nL'image temporaire a été supprimée automatiquement pour libérer l'espace sur ton PC.\nRedémarre ton PC et choisis la clé USB dans le menu de démarrage (F12, F8 ou Suppr).\n\nAstuce : si un écran rouge « Secure Boot Violation » apparaît (fréquent sur les PC plus anciens), ouvre le BIOS (F2 / Suppr), passe « Secure Boot » sur Disabled, puis appuie sur F10 pour enregistrer.", NeonDialog.Kind.Success, "Super !")));
            }
            catch (OperationCanceledException)
            {
                SetStatus("Opération annulée.", "Les fichiers temporaires ont été supprimés.", 0, 0);
            }
            catch (Exception ex)
            {
                SetStatus("Erreur : " + ex.Message, "", 0, 0);
                BeginInvoke((Action)(() => NeonDialog.Show(this, "Erreur", "Une erreur est survenue :\n\n" + ex.Message, NeonDialog.Kind.Error, "Fermer")));
            }
            finally
            {
                if (!string.IsNullOrEmpty(workDir))
                {
                    CleanupTempDir(workDir);
                    activeWorkDir = "";
                }
                busy = false;
                BeginInvoke((Action)(() =>
                {
                    btnStart.Enabled = btnRefresh.Enabled = btnLocalIso.Enabled = cmbUsb.Enabled = chkConfirm.Enabled = true;
                    btnCancel.Enabled = false;
                    LoadUsbDrives(true);
                }));
            }
        }

        void DownloadWithResume(IsoInfo info, string dest)
        {
            long existing = File.Exists(dest) ? new FileInfo(dest).Length : 0;
            if (existing == info.Size && info.Size > 0)
            {
                SetStatus("Image déjà téléchargée, vérification…", dest, 330, 2);
                return;
            }
            if (existing > info.Size) { File.Delete(dest); existing = 0; }

            var req = (HttpWebRequest)WebRequest.Create(info.Url);
            req.UserAgent = "FoxcyanOS-USB/2.0";
            if (existing > 0) req.AddRange(existing);
            using (var resp = (HttpWebResponse)req.GetResponse())
            {
                bool append = resp.StatusCode == HttpStatusCode.PartialContent && existing > 0;
                long total = info.Size > 0 ? info.Size : (append ? existing + resp.ContentLength : resp.ContentLength);
                long done = append ? existing : 0;
                using (var src = resp.GetResponseStream())
                using (var dst = new FileStream(dest, append ? FileMode.Append : FileMode.Create, FileAccess.Write, FileShare.None, 1048576))
                {
                    byte[] buf = new byte[1048576];
                    var sw = Stopwatch.StartNew();
                    long lastBytes = done, lastMs = 0;
                    int r;
                    while ((r = src.Read(buf, 0, buf.Length)) > 0)
                    {
                        if (cancelFlag) return;
                        dst.Write(buf, 0, r);
                        done += r;
                        long ms = sw.ElapsedMilliseconds;
                        if (ms - lastMs >= 200 || done == total)
                        {
                            double mbps = (done - lastBytes) / 1048576.0 / Math.Max(0.05, (ms - lastMs) / 1000.0);
                            lastBytes = done; lastMs = ms;
                            int pct = total > 0 ? (int)(done * 330L / total) : 0;
                            SetStatus("Téléchargement de FoxcyanOS…",
                                string.Format("{0:0.00} / {1:0.00} Go  •  {2:0.0} Mo/s", done / 1073741824.0, total / 1073741824.0, mbps), pct, 1);
                        }
                    }
                }
            }
        }

        void VerifySha256(string path, string expected)
        {
            long total = new FileInfo(path).Length, done = 0;
            using (var sha = SHA256.Create())
            using (var fs = new FileStream(path, FileMode.Open, FileAccess.Read, FileShare.Read, 1048576))
            {
                byte[] buf = new byte[1048576];
                int r;
                var sw = Stopwatch.StartNew();
                long lastMs = 0;
                while ((r = fs.Read(buf, 0, buf.Length)) > 0)
                {
                    if (cancelFlag) return;
                    sha.TransformBlock(buf, 0, r, null, 0);
                    done += r;
                    if (sw.ElapsedMilliseconds - lastMs >= 180 || done == total)
                    {
                        lastMs = sw.ElapsedMilliseconds;
                        int pct = 330 + (int)(done * 170L / Math.Max(1, total));
                        SetStatus("Vérification de l'intégrité (SHA-256)…",
                            string.Format("{0:0} % vérifié", done * 100.0 / Math.Max(1, total)), pct, 2);
                    }
                }
                sha.TransformFinalBlock(new byte[0], 0, 0);
                string actual = BitConverter.ToString(sha.Hash).Replace("-", "").ToLowerInvariant();
                if (!actual.Equals(expected.Trim().ToLowerInvariant(), StringComparison.Ordinal))
                {
                    try { File.Delete(path); } catch { }
                    throw new Exception("L'image téléchargée est corrompue (SHA-256 différent). Relance pour retélécharger.");
                }
            }
        }

        void FlashToUsb(string isoFile, UsbDisk disk, string workDir)
        {
            SetStatus("Préparation de la clé USB…", "Démontage et nettoyage des partitions…", 500, 3);
            var volHandles = new List<SafeFileHandle>();
            try
            {
                foreach (string letter in disk.Letters)
                {
                    var vh = Native.CreateFile("\\\\.\\" + letter, Native.GENERIC_READ | Native.GENERIC_WRITE,
                        Native.FILE_SHARE_READ | Native.FILE_SHARE_WRITE, IntPtr.Zero, Native.OPEN_EXISTING, 0, IntPtr.Zero);
                    if (!vh.IsInvalid)
                    {
                        uint ret;
                        Native.DeviceIoControl(vh, Native.FSCTL_LOCK_VOLUME, IntPtr.Zero, 0, IntPtr.Zero, 0, out ret, IntPtr.Zero);
                        Native.DeviceIoControl(vh, Native.FSCTL_DISMOUNT_VOLUME, IntPtr.Zero, 0, IntPtr.Zero, 0, out ret, IntPtr.Zero);
                        volHandles.Add(vh);
                    }
                }
                string baseDir = !string.IsNullOrEmpty(workDir) ? workDir : Path.GetTempPath();
                string script = Path.Combine(baseDir, "fos_dp_" + Guid.NewGuid().ToString("N") + ".txt");
                File.WriteAllText(script, "select disk " + disk.Index + "\r\nclean\r\n");
                try
                {
                    using (var p = Process.Start(new ProcessStartInfo("diskpart.exe", "/s \"" + script + "\"") { CreateNoWindow = true, UseShellExecute = false }))
                        p.WaitForExit(30000);
                }
                finally { try { File.Delete(script); } catch { } }
                Thread.Sleep(800);

                using (var dh = Native.CreateFile("\\\\.\\PhysicalDrive" + disk.Index,
                    Native.GENERIC_READ | Native.GENERIC_WRITE,
                    Native.FILE_SHARE_READ | Native.FILE_SHARE_WRITE,
                    IntPtr.Zero, Native.OPEN_EXISTING, Native.FILE_FLAG_WRITE_THROUGH, IntPtr.Zero))
                {
                    if (dh.IsInvalid) throw new Win32Exception(Marshal.GetLastWin32Error(), "Impossible d'ouvrir le disque USB en écriture.");
                    long total = new FileInfo(isoFile).Length, done = 0;
                    using (var src = new FileStream(isoFile, FileMode.Open, FileAccess.Read, FileShare.Read, 1048576))
                    using (var dst = new FileStream(dh, FileAccess.Write, 1048576))
                    {
                        byte[] buf = new byte[1048576];
                        var sw = Stopwatch.StartNew();
                        long lastBytes = 0, lastMs = 0;
                        int r;
                        while ((r = src.Read(buf, 0, buf.Length)) > 0)
                        {
                            if (cancelFlag) return;
                            int writeLen = r;
                            if (writeLen % 4096 != 0)
                            {
                                int aligned = ((writeLen + 4095) / 4096) * 4096;
                                Array.Clear(buf, writeLen, aligned - writeLen);
                                writeLen = aligned;
                            }
                            dst.Write(buf, 0, writeLen);
                            done += r;
                            long ms = sw.ElapsedMilliseconds;
                            if (ms - lastMs >= 200 || done == total)
                            {
                                double mbps = (done - lastBytes) / 1048576.0 / Math.Max(0.05, (ms - lastMs) / 1000.0);
                                lastBytes = done; lastMs = ms;
                                int pct = 500 + (int)(done * 500L / Math.Max(1, total));
                                SetStatus("Écriture de FoxcyanOS sur la clé USB…",
                                    string.Format("{0:0.00} / {1:0.00} Go  •  {2:0.0} Mo/s — ne débranche pas la clé !", done / 1073741824.0, total / 1073741824.0, mbps), pct, 3);
                            }
                        }
                        dst.Flush();
                    }
                }
            }
            finally
            {
                foreach (var vh in volHandles) { try { vh.Dispose(); } catch { } }
            }
        }

        [STAThread]
        static void Main()
        {
            Application.EnableVisualStyles();
            Application.SetCompatibleTextRenderingDefault(false);
            Application.Run(new MainForm());
        }
    }
}
