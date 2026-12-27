// fausse bibliothèque Razer : note ce qu'elle reçoit
#include <windows.h>
#include <stdio.h>
typedef struct { wchar_t t[256], d[1024], n[256], c[256]; DWORD a, g; } I;
static void n(const char *f, ...) { FILE *h = fopen("C:\\chroma.txt", "a"); va_list v; va_start(v, f); vfprintf(h, f, v); va_end(v); fclose(h); }
#define X __declspec(dllexport)
X LONG InitSDK(I *i) { n("init [%ls] [%ls] [%ls] [%ls] %lx %lu\n", i->t, i->d, i->n, i->c, i->a, i->g); return 0; }
X LONG UnInit(void) { n("fin\n"); return 0; }
static LONG e(const char *q, int t, DWORD *p, int g) { n("%s %d %lx %lx dernier %lx\n", q, t, p[0], p[1], g ? p[g-1] : 0); return 0; }
X LONG CreateKeyboardEffect(int t, DWORD *p, void *i) { return e("clavier", t, p, t == 2 ? 132 : 0); }
X LONG CreateMouseEffect(int t, DWORD *p, void *i) { return e("souris", t, p, t == 8 ? 63 : 0); }
X LONG CreateMousepadEffect(int t, DWORD *p, void *i) { return e("tapis", t, p, 0); }
X LONG CreateHeadsetEffect(int t, DWORD *p, void *i) { return e("casque", t, p, 0); }
X LONG CreateKeypadEffect(int t, DWORD *p, void *i) { return e("pave", t, p, 0); }
X LONG CreateChromaLinkEffect(int t, DWORD *p, void *i) { return e("lien", t, p, 0); }
