/* MySurf : photo du code source, avec l'outil de MyCode (code-shot.js). */
const LANGUES = [["html", "HTML"], ["css", "CSS"], ["js", "JavaScript"], ["texte", "Texte"]], LARGE = 140;
const MOTS = /^(?:async|await|break|case|catch|class|const|continue|default|delete|do|else|export|extends|false|finally|for|from|function|if|import|in|instanceof|let|new|null|of|return|static|super|switch|this|throw|true|try|typeof|undefined|var|void|while|yield)$/;

/* découpe du code en morceaux colorés : [type, texte] */
function js(t, o) {
  const r = /(\/\*[\s\S]*?(?:\*\/|$)|\/\/[^\n]*)|(`(?:\\[\s\S]|[^\\`])*`?|"(?:\\.|[^\\"\n])*"?|'(?:\\.|[^\\'\n])*'?)|(\b\d[\w.]*)|([A-Za-z_$][\w$]*)|([^\sA-Za-z_$\d"'`/]+|\/)|(\s+)/g;
  for (const m of t.matchAll(r)) o.push([m[1] ? "comment" : m[2] ? "string" : m[3] ? "number" : m[4] ? (MOTS.test(m[4]) ? "keyword" : "") : m[5] ? "delimiter" : "", m[0]]);
}
function css(t, o) {
  let d = 0; const r = /(\/\*[\s\S]*?(?:\*\/|$))|("(?:\\.|[^\\"\n])*"?|'(?:\\.|[^\\'\n])*'?)|(@[\w-]+)|(#[\da-fA-F]{3,8}\b|-?\d*\.?\d+(?:[a-z]+|%)?)|(--?[\w-]+|[A-Za-z_][\w-]*)|([\s\S])/g;
  for (const m of t.matchAll(r)) { if (m[6] === "{") d++; else if (m[6] === "}") d = Math.max(0, d - 1); const s = t.slice(m.index + m[0].length); o.push([m[1] ? "comment" : m[2] ? "string" : m[3] ? "keyword" : m[4] && (d || m[4][0] !== "#") ? "number" : m[5] || m[4] ? (d && /^\s*:(?!:)/.test(s) && !/^[^;{}]*\{/.test(s) ? "attribute.name" : d ? "" : "tag") : /\s/.test(m[6]) ? "" : "delimiter", m[0]]); }
}
function html(t, o) {
  const r = /(<!--[\s\S]*?(?:-->|$))|(<![^>]*>?)|(<\/?)([A-Za-z][\w:-]*)((?:"[^"]*"|'[^']*'|[^"'>])*)(>?)|([^<]+|<)/g; let m;
  while ((m = r.exec(t))) {
    if (m[1]) o.push(["comment", m[1]]); else if (m[2]) o.push(["meta", m[2]]); else if (m[7]) o.push(["", m[7]]);
    else {
      o.push(["delimiter", m[3]], ["tag", m[4]]); for (const a of m[5].matchAll(/(\s+)|("[^"]*"?|'[^']*'?)|(=)|([^\s="']+)/g)) o.push([a[2] ? "attribute.value" : a[3] ? "delimiter" : a[4] ? "attribute.name" : "", a[0]]); if (m[6]) o.push(["delimiter", m[6]]);
      const n = m[4].toLowerCase(); if (m[3] === "<" && (n === "script" || n === "style")) { const f = t.toLowerCase().indexOf("</" + n, r.lastIndex), x = t.slice(r.lastIndex, f < 0 ? undefined : f); (n === "style" ? css : js)(x, o); r.lastIndex += x.length; }
    }
  }
}
function jetons(t, l) { // même forme que l'éditeur de MyCode : une liste de { offset, type } par ligne
  const o = [], s = [[]]; let c = 0; if (l === "html") html(t, o); else if (l === "css") css(t, o); else if (l === "js") js(t, o); else o.push(["", t]);
  for (const [type, x] of o) x.split("\n").forEach((p, i) => { if (i) { s.push([]); c = 0; } if (p) { s.at(-1).push({ offset: c, type }); c += p.length; } });
  return s.map(x => (x.length ? x : [{ offset: 0, type: "" }]));
}
/* les pages compactées ont des lignes sans fin : on les coupe après une balise ou un espace */
function plie(t) {
  return t.replace(/\r\n?/g, "\n").split("\n").flatMap(l => { const r = [], d = /^\s*/.exec(l)[0].slice(0, 40); while (l.length > LARGE && r.length < 400) { let i = Math.max(l.lastIndexOf("><", LARGE - 1) + 1, l.lastIndexOf(" ", LARGE)); if (i < LARGE / 2) i = LARGE; r.push(l.slice(0, i)); l = d + "  " + l.slice(i).trimStart(); } r.push(l); return r; }).slice(0, 401);
}

export class PhotoChild extends JSWindowActorChild {
  handleEvent() {
    const d = this.document; if (!d.documentURI.startsWith("view-source:") || !d.getElementById("viewsource") || d.getElementById("ms-photo")) return;
    const b = d.createElement("button"), S = "http://www.w3.org/2000/svg", s = d.createElementNS(S, "svg"), p = d.createElementNS(S, "path"); b.id = "ms-photo"; b.type = "button"; b.title = "Faire une image de ce code, ou de la partie sélectionnée"; s.setAttribute("viewBox", "0 0 24 24");
    p.setAttribute("d", "M9 3 7.200 5H4a2 2 0 0 0-2 2v12a2 2 0 0 0 2 2h16a2 2 0 0 0 2-2V7a2 2 0 0 0-2-2h-3.200L15 3zm3 15a5 5 0 1 1 0-10 5 5 0 0 1 0 10zm0-2a3 3 0 1 0 0-6 3 3 0 0 0 0 6z"); s.append(p); b.append(s, "Photo du code"); b.addEventListener("mousedown", e => e.preventDefault()); b.addEventListener("click", () => this.ouvre()); d.body.append(b);
  }
  ouvre() {
    const w = this.contentWindow, d = this.document; if (d.querySelector(".shot-back")) return; const s = w.getSelection().toString(), t = s.trim() ? s : [...d.body.childNodes].filter(n => n.id !== "ms-photo" && !n.classList?.contains("shot-back")).map(n => n.textContent).join(""); if (!t.trim()) { this.dit("Il n’y a pas de code ici."); return; }
    const u = d.documentURI.slice(12), l = plie(t); let titre = "code"; try { const x = new URL(u), f = decodeURIComponent(x.pathname.split("/").pop() || ""); titre = f || x.hostname || "code"; } catch (e) {}
    const lang = /\.css(\?|#|$)/i.test(u) ? "css" : /\.(m?js|json)(\?|#|$)/i.test(u) ? "js" : "html", win = {};
    Services.scriptloader.loadSubScript("chrome://mysurf/content/code-shot.js", { window: win, document: d, Path2D: w.Path2D, localStorage: { getItem: () => Services.prefs.getStringPref("mysurf.photo", ""), setItem: (k, v) => this.sendAsyncMessage("reglage", v) } });
    const octets = b => new Promise((ok, non) => { const f = new w.FileReader(); f.onload = () => ok(f.result); f.onerror = non; f.readAsArrayBuffer(b); });
    win.FxCodeShot.open({ monaco: { editor: { tokenize: jetons }, languages: { getLanguages: () => LANGUES.map(([id, n]) => ({ id, aliases: [n] })) } }, text: l.slice(0, 400).join("\n"), lang, title: titre.slice(0, 80), tabSize: 4, saveLabel: "Enregistrer dans MyDrive",
      copy: async b => this.sendQuery("copie", await octets(b)), down: async (b, nom) => this.sendQuery("range", { nom, buf: await octets(b) }).catch(() => this.dit("L’image n’a pas pu être enregistrée.")), save: async (b, nom) => { await this.sendQuery("drive", { nom, buf: await octets(b) }).catch(e => { throw new Error(String(e.message || "").replace(/^Error: /, "") || "Enregistrement impossible."); }); }, toast: x => this.dit(x) });
    if (l.length > 400) this.dit("Code très long : l’image montre les 400 premières lignes. Sélectionne une partie pour la choisir.");
  }
  dit(t) { this.sendAsyncMessage("dit", String(t)); }
}

export class PhotoParent extends JSWindowActorParent {
  async receiveMessage({ name, data }) {
    if (!this.manager?.documentURI?.schemeIs("view-source")) return null; const f = this.browsingContext.topChromeWindow.MySurfFenetre;
    switch (name) {
      case "dit": f.dit(String(data).slice(0, 200)); return null;
      case "reglage": Services.prefs.setStringPref("mysurf.photo", String(data).slice(0, 500)); return null;
      case "copie": {
        const i = Cc["@mozilla.org/image/tools;1"].getService(Ci.imgITools).decodeImageFromArrayBuffer(data, "image/png"), t = Cc["@mozilla.org/widget/transferable;1"].createInstance(Ci.nsITransferable);
        t.init(null); t.addDataFlavor("application/x-moz-nativeimage"); t.setTransferData("application/x-moz-nativeimage", i); Services.clipboard.setData(t, null, Services.clipboard.kGlobalClipboard); return true;
      }
      case "range": {
        const { Downloads } = ChromeUtils.importESModule("resource://gre/modules/Downloads.sys.mjs"), n = String(data.nom).replace(/[^\w.-]+/g, "-").slice(0, 100), d = await Downloads.getPreferredDownloadsDirectory();
        // comme un vrai téléchargement : visible dans la barre du bas et la page Téléchargements
        const tmp = await IOUtils.createUniqueFile(PathUtils.tempDir, n); await IOUtils.write(tmp, new Uint8Array(data.buf));
        const cible = await IOUtils.createUniqueFile(d, n), dl = await Downloads.createDownload({ source: { url: PathUtils.toFileURI(tmp) }, target: { path: cible } });
        try { (await Downloads.getList(Downloads.PUBLIC)).add(dl); await dl.start(); } finally { IOUtils.remove(tmp, { ignoreAbsent: true }).catch(() => {}); }
        f.dit("Image enregistrée : " + cible); return true;
      }
      case "drive": { const { Compte } = ChromeUtils.importESModule("chrome://mysurf/content/compte.sys.mjs"); await Compte.attend(); await Compte.envoie(String(data.nom).slice(0, 120), data.buf); return true; }
    }
    return null;
  }
}
