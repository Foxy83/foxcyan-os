using System;
using System.Collections.Generic;
using System.ComponentModel;
using System.IO;
using System.Runtime.InteropServices;
using System.Security.Cryptography;
using System.Text;
using System.Threading;
using Microsoft.Win32.SafeHandles;

namespace FoxcyanOSUsb
{
    /// <summary>Message prêt à être montré.</summary>
    public class Souci : Exception { public Souci(string m) : base(m) { } }

    /// <summary>Écrit une image sur un disque entier, puis relit le disque. Passe directement par Windows : la clé dit elle-même ce qu'elle refuse.</summary>
    public static class Disque
    {
        const uint LIRE = 0x80000000, ECRIRE = 0x40000000, PARTAGE = 3, OUVRIR = 3, DIRECT = 0x20000000;
        const uint LONGUEUR = 0x0007405C, ECRIVABLE = 0x00070024, SANS_PLAN = 0x0007C100, RELIRE = 0x00070140, PRESENT = 0x002D4800, VERROU = 0x00090018, DEMONTE = 0x00090020, OU = 0x00560000, GEOMETRIE = 0x000700A0;
        const int BLOC = 1 << 20;

        [DllImport("kernel32.dll", SetLastError = true, CharSet = CharSet.Unicode)]
        static extern SafeFileHandle CreateFile(string n, uint a, uint p, IntPtr s, uint c, uint f, IntPtr t);
        [DllImport("kernel32.dll", SetLastError = true)]
        static extern bool DeviceIoControl(SafeFileHandle h, uint c, byte[] e, int ne, byte[] s, int ns, out int r, IntPtr o);
        [DllImport("kernel32.dll", SetLastError = true)]
        static extern bool WriteFile(SafeFileHandle h, IntPtr b, int n, out int f, IntPtr o);
        [DllImport("kernel32.dll", SetLastError = true)]
        static extern bool ReadFile(SafeFileHandle h, IntPtr b, int n, out int f, IntPtr o);
        [DllImport("kernel32.dll", SetLastError = true)]
        static extern bool SetFilePointerEx(SafeFileHandle h, long d, IntPtr n, uint m);
        [DllImport("kernel32.dll", SetLastError = true)]
        static extern bool FlushFileBuffers(SafeFileHandle h);
        [DllImport("kernel32.dll", SetLastError = true)]
        static extern IntPtr VirtualAlloc(IntPtr a, UIntPtr n, uint t, uint p);
        [DllImport("kernel32.dll")]
        static extern bool VirtualFree(IntPtr a, UIntPtr n, uint t);
        [DllImport("kernel32.dll", SetLastError = true, CharSet = CharSet.Unicode)]
        static extern IntPtr FindFirstVolume(StringBuilder n, int l);
        [DllImport("kernel32.dll", SetLastError = true, CharSet = CharSet.Unicode)]
        static extern bool FindNextVolume(IntPtr h, StringBuilder n, int l);
        [DllImport("kernel32.dll")]
        static extern bool FindVolumeClose(IntPtr h);

        static bool Ordre(SafeFileHandle h, uint c, byte[] s, out int faute)
        {
            int r; bool ok = DeviceIoControl(h, c, null, 0, s, s == null ? 0 : s.Length, out r, IntPtr.Zero);
            faute = ok ? 0 : Marshal.GetLastWin32Error(); return ok;
        }

        static string Dit(int code, string quand)
        {
            string m;
            switch (code)
            {
                case 19: m = "La clé est protégée en écriture. Si c'est une carte ou une clé avec un petit loquet, déplace-le, puis réessaie."; break;
                case 5: m = "Windows ou un antivirus bloque l'écriture sur la clé. Ferme l'Explorateur et l'antivirus le temps de l'opération, puis réessaie."; break;
                case 21: case 1112: m = "Le lecteur est vide ou la clé ne répond pas. Débranche-la, rebranche-la, puis réessaie."; break;
                case 2: case 31: case 55: case 433: case 1167: case 6: m = "La clé a été débranchée ou a décroché. Branche-la directement sur le PC, sans rallonge ni hub, puis réessaie."; break;
                case 23: case 483: case 1117: case 27: m = "La clé est abîmée : elle ne garde plus ce qu'on y écrit. Essaie avec une autre."; break;
                case 1: m = "La clé ou le lecteur de cartes refuse d'écrire. Essaie un autre port USB, ou une autre clé."; break;
                default: m = new Win32Exception(code).Message; break;
            }
            return m + "\n\n(" + quand + ", code " + code + ")";
        }

        /// <summary>Tous les volumes posés sur ce disque, même ceux sans lettre.</summary>
        static List<string> Volumes(int disque)
        {
            var l = new List<string>(); var n = new StringBuilder(260); IntPtr f = FindFirstVolume(n, 260);
            if (f == new IntPtr(-1)) return l;
            do
            {
                string v = n.ToString().TrimEnd('\\');
                using (var h = CreateFile(v, 0, PARTAGE, IntPtr.Zero, OUVRIR, 0, IntPtr.Zero))
                {
                    if (h.IsInvalid) continue;
                    var b = new byte[8 + 24 * 16]; int e;
                    if (Ordre(h, OU, b, out e)) for (int i = 0; i < BitConverter.ToInt32(b, 0) && i < 16; i++) if (BitConverter.ToInt32(b, 8 + 24 * i) == disque) { l.Add(v); break; }
                }
            } while (FindNextVolume(f, n, 260));
            FindVolumeClose(f); return l;
        }

        static bool Place(SafeFileHandle h, long ou) { return SetFilePointerEx(h, ou, IntPtr.Zero, 0); }

        static SafeFileHandle Ouvre(string nom, uint option)
        {
            for (int i = 0; ; i++)
            {
                var h = CreateFile(nom, LIRE | ECRIRE, PARTAGE, IntPtr.Zero, OUVRIR, option, IntPtr.Zero);
                if (!h.IsInvalid) return h;
                int e = Marshal.GetLastWin32Error(); h.Dispose();
                if (i >= 12 || (e != 5 && e != 32 && e != 21)) throw new Souci(Dit(e, "ouverture"));
                Thread.Sleep(400);
            }
        }

        /// <summary>avance(relecture ?, octets faits, total). arret() est lu entre deux blocs.</summary>
        public static bool Ecris(string image, int disque, Action<bool, long, long> avance, Func<bool> arret)
        {
            string nom = "\\\\.\\PhysicalDrive" + disque; var volumes = new List<SafeFileHandle>(); SafeFileHandle d = null; IntPtr m = IntPtr.Zero; int e, n;
            try
            {
                foreach (string v in Volumes(disque))
                {
                    var h = CreateFile(v, LIRE | ECRIRE, PARTAGE, IntPtr.Zero, OUVRIR, 0, IntPtr.Zero);
                    if (h.IsInvalid) { h.Dispose(); continue; }
                    for (int i = 0; i < 12 && !Ordre(h, VERROU, null, out e); i++) { if (e == 1 || e == 21) break; Thread.Sleep(250); } // un lecteur vide ne se verrouille pas
                    Ordre(h, DEMONTE, null, out e); volumes.Add(h);
                }
                d = Ouvre(nom, DIRECT);
                if (!Ordre(d, PRESENT, null, out e) && (e == 21 || e == 1112)) throw new Souci(Dit(e, "lecteur"));
                if (!Ordre(d, ECRIVABLE, null, out e) && e == 19) throw new Souci(Dit(19, "protection"));
                var t = new byte[8]; if (!Ordre(d, LONGUEUR, t, out e)) throw new Souci(Dit(e, "taille"));
                long place = BitConverter.ToInt64(t, 0), total = new FileInfo(image).Length;
                if (place < total) throw new Souci("Cette clé est trop petite pour FoxcyanOS.");
                var geo = new byte[64]; int secteur = 512; if (Ordre(d, GEOMETRIE, geo, out e)) secteur = Math.Max(512, BitConverter.ToInt32(geo, 20)); if (secteur > BLOC || BLOC % secteur != 0) secteur = 4096;
                Ordre(d, SANS_PLAN, null, out e); Ordre(d, RELIRE, null, out e);
                m = VirtualAlloc(IntPtr.Zero, new UIntPtr(BLOC), 0x3000, 4); if (m == IntPtr.Zero) throw new Souci("Il n'y a plus assez de mémoire.");

                var tampon = new byte[BLOC]; var debut = new byte[BLOC]; byte[] attendu;
                using (var sha = SHA256.Create())
                using (var src = new FileStream(image, FileMode.Open, FileAccess.Read, FileShare.Read, BLOC))
                {
                    long ou = 0; bool simple = false;
                    while (ou < total)
                    {
                        if (arret()) return false;
                        int lu = 0, x; while (lu < BLOC && (x = src.Read(tampon, lu, BLOC - lu)) > 0) lu += x;
                        if (lu == 0) throw new Souci("L'image a changé pendant l'écriture. Recommence.");
                        sha.TransformBlock(tampon, 0, lu, null, 0);
                        int aligne = (lu + secteur - 1) / secteur * secteur; if (aligne > lu) Array.Clear(tampon, lu, aligne - lu);
                        // le tout début n'est écrit qu'à la fin : avant ça, Windows ne voit pas de partition et ne vient pas gêner
                        if (ou == 0) { Array.Copy(tampon, debut, BLOC); Array.Clear(tampon, 0, BLOC); }
                        Marshal.Copy(tampon, 0, m, aligne);
                        for (int essai = 0; ; essai++)
                        {
                            if (Place(d, ou) && WriteFile(d, m, aligne, out n, IntPtr.Zero) && n == aligne) break;
                            e = Marshal.GetLastWin32Error();
                            if ((e == 1 || e == 87 || e == 50) && !simple) { d.Dispose(); d = Ouvre(nom, 0); simple = true; continue; } // certains lecteurs refusent l'écriture directe
                            if (essai >= 4 || e == 19) throw new Souci(Dit(e, "écriture à " + (ou >> 20) + " Mo"));
                            Thread.Sleep(300 * (essai + 1));
                        }
                        ou += lu; avance(false, ou, total);
                    }
                    sha.TransformFinalBlock(new byte[0], 0, 0); attendu = sha.Hash;
                }
                Marshal.Copy(debut, 0, m, BLOC);
                if (!Place(d, 0) || !WriteFile(d, m, BLOC, out n, IntPtr.Zero) || n != BLOC) throw new Souci(Dit(Marshal.GetLastWin32Error(), "début de la clé"));
                FlushFileBuffers(d); // sans importance si le lecteur ne connaît pas cet ordre : tout est relu juste après
                d.Dispose(); d = Ouvre(nom, DIRECT);

                using (var sha = SHA256.Create())
                {
                    long ou = 0;
                    while (ou < total)
                    {
                        if (arret()) return false;
                        int utile = (int)Math.Min(BLOC, total - ou), aligne = (utile + secteur - 1) / secteur * secteur;
                        for (int essai = 0; ; essai++) { if (Place(d, ou) && ReadFile(d, m, aligne, out n, IntPtr.Zero) && n == aligne) break; e = Marshal.GetLastWin32Error(); if (essai >= 4) throw new Souci(Dit(e, "relecture à " + (ou >> 20) + " Mo")); Thread.Sleep(300 * (essai + 1)); }
                        Marshal.Copy(m, tampon, 0, utile); sha.TransformBlock(tampon, 0, utile, null, 0); ou += utile; avance(true, ou, total);
                    }
                    sha.TransformFinalBlock(new byte[0], 0, 0); var r = sha.Hash;
                    for (int i = 0; i < r.Length; i++) if (r[i] != attendu[i]) throw new Souci("La clé ne garde pas ce qu'on y écrit : elle est usée, ou plus petite qu'elle ne le dit. Essaie avec une autre.");
                }
                Ordre(d, RELIRE, null, out e);
                return true;
            }
            finally { if (d != null) d.Dispose(); foreach (var v in volumes) v.Dispose(); if (m != IntPtr.Zero) VirtualFree(m, UIntPtr.Zero, 0x8000); }
        }
    }
}
