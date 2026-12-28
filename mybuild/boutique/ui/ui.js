'use strict';
const NOM = 'Arcade', $ = q => document.querySelector(q);
const h = (n, a, ...e) => { const x = document.createElement(n); for (const k in a || {}) { const v = a[k]; if (v == null || v === false) continue; if (k.startsWith('on')) x.addEventListener(k.slice(2), v); else if (k in x && k !== 'list') x[k] = v; else x.setAttribute(k, v === true ? '' : v); if (k === 'class') x.className = v; } x.append(...e.flat(9).filter(v => v != null && v !== false)); return x; };
const met = (x, ...e) => x.replaceChildren(...e.flat(9).filter(v => v != null && v !== false));
const ICO = { joue: '<path class="pl" d="M7 4.5v15l12-7.5z"/>', tele: '<path d="M12 4v11M7 11l5 5 5-5M5 20h14"/>', ouvre: '<path d="M7 17L17 7M9 7h8v8"/>', stop: '<path class="pl" d="M6 6h12v12H6z"/>' };
const ico = n => { const s = h('span', { class: 'ic' }); s.innerHTML = '<svg viewBox="0 0 24 24" aria-hidden="true">' + ICO[n] + '</svg>'; return s.firstChild; };
let [jeton, depart] = location.hash.slice(1).split(','); try { jeton ? sessionStorage.setItem('j', jeton) : jeton = sessionStorage.getItem('j') || ''; } catch (e) {} history.replaceState(null, '', '/');
const api = async (a, d) => { const r = await fetch('/api/' + a, { method: 'POST', headers: { 'X-Boutique': jeton }, body: JSON.stringify(d || {}) }), j = await r.json().catch(() => ({})); if (!r.ok) throw new Error(j.message || NOM + ' ne répond pas.'); return j; };
let tm; const dit = (t, bon) => { const d = $('#dit'); d.textContent = t; d.className = 'on' + (bon ? ' bon' : ''); clearTimeout(tm); tm = setTimeout(() => { d.className = ''; }, 5500); };
const tente = async f => { try { return await f(); } catch (e) { dit(e.message); } };
const oct = n => n >= 1073741824 ? (n / 1073741824).toFixed(1).replace('.', ',') + ' Go' : n >= 1048576 ? Math.round(n / 1048576) + ' Mo' : Math.max(1, Math.round(n / 1024)) + ' Ko';
const date = s => new Date(/Z|\+/.test(s) ? s : s.replace(' ', 'T') + 'Z'), jour = d => { const t = date(d), j = Math.round((new Date().setHours(0, 0, 0, 0) - new Date(t).setHours(0, 0, 0, 0)) / 864e5); return j <= 0 ? 'Aujourd’hui' : j === 1 ? 'Hier' : j < 7 ? 'Il y a ' + j + ' jours' : t.toLocaleDateString('fr-FR', { day: 'numeric', month: 'long', ...(t.getFullYear() !== new Date().getFullYear() ? { year: 'numeric' } : {}) }); };
const duree = s => s < 60 ? 'Moins d’une minute' : s < 3600 ? Math.round(s / 60) + ' min' : (s / 3600).toFixed(1).replace('.', ',').replace(',0', '') + ' h';
const GENRES = { arcade: 'Arcade', platformer: 'Plateforme', aventure: 'Aventure', shooter: 'Tir', rpg: 'Jeu de rôle', puzzle: 'Réflexion', course: 'Course', autre: 'Autres' }, CATS = { creer: 'Créer', jeux: 'Jouer', parler: 'Échanger', travail: 'Organiser', medias: 'Regarder et écouter', outils: 'Outils' };

let S = { installes: {}, temps: {}, file: [], parties: {}, compte: {}, reglages: {}, presentes: {} }, cat = null, applis = null, biblio = null, souciA = '', genreA = '', souci = '', ou = 'magasin', arg = '', genre = '', cherche = '', fiches = {}, disN = 0;
const liste = () => cat || [], estA = id => !!(S.presentes[id] || (S.installes[id] || {}).appli || (applis || []).some(j => j.id === id)), trouve = id => (applis || []).find(j => j.id === id) || liste().find(j => j.id === id) || (biblio || []).find(j => j.id === id) || (S.installes[id] && { ...S.installes[id], hors: true, version: S.installes[id].version });
const tache = id => S.file.find(t => t.id === id), inst = id => S.installes[id], sys = () => S.systeme === 'windows' ? 'windows' : 'linux';
const image = (j, x) => { const z = h('div', { class: 'im' }, h('span', { 'aria-hidden': 'true' }, j.emoji || '')); z.style.setProperty('--im', /^#[0-9a-f]{3,8}$/i.test(j.couleur || '') ? 'color-mix(in srgb,' + j.couleur + ' 45%,#03151b)' : '#0b3d4b'); if (j.image) z.append(h('img', { src: j.image, alt: '', loading: x ? 'eager' : 'lazy', onerror: e => e.target.remove() })); return z; };
const tuile = j => h('div', { class: 'tu' + (j.pleine ? ' pl' : '') }, h('img', { src: j.image, alt: '', onerror: e => e.target.remove() }));

/* ---- ce qu'on peut faire avec un jeu ou une application */
function actions(j, grand) {
  const A = !estA(j.id);
  const i = inst(j.id), t = tache(j.id), k = grand ? ' g' : '', ici = S.presentes[j.id];
  if (S.parties[j.id] != null) return [h('button', { class: 'b' + k, onclick: () => tente(() => api('arrete', { id: j.id })) }, ico('stop'), 'Arrêter')];
  if (t && !(t.maj && i && t.etat !== 'installe')) return [h('button', { class: 'b' + k, onclick: () => va('telecharge') }, t.etat === 'erreur' ? 'Voir le souci' : t.pause ? 'En pause' : t.etat === 'installe' ? 'Installation…' : t.etat === 'attend' ? 'En attente' : h('span', { 'data-pc': j.id }, pc(t)))];
  const o = [];
  if (i || ici) { o.push(h('button', { class: 'b ' + (A ? 'v' : 'p') + k, onclick: () => lance(j) }, ico(A ? 'joue' : 'ouvre'), A ? 'Jouer' : 'Ouvrir')); if (i && i.vise) o.push(h('button', { class: 'b' + k, onclick: () => installe(j, true) }, 'Mettre à jour')); return o; }
  if (j.pose) o.push(h('button', { class: 'b p' + k, onclick: () => installe(j) }, ico('tele'), 'Installer'));
  if (j.web) o.push(h('button', { class: 'b ' + (j.pose ? '' : 'v') + k, onclick: () => lance(j) }, ico('joue'), j.pose ? 'Jouer sans installer' : 'Jouer'));
  if (!o.length) o.push(j.page ? h('button', { class: 'b' + k, onclick: () => tente(() => api('va', { lien: j.page })) }, 'Voir sa page') : h('button', { class: 'b' + k, disabled: true }, sys() === 'windows' ? 'Pas encore pour Windows' : 'Pas encore pour Linux'));
  return o;
}
const pc = t => t.total ? Math.floor(100 * t.fait / t.total) + ' %' : 'Préparation';
const lance = j => tente(async () => { dit(j.titre + (estA(j.id) ? ' s’ouvre…' : ' se lance…'), true); await api('lance', { id: j.id }); await tour(); });
async function installe(j, maj) {
  const A = !estA(j.id);
  if (maj || !A && j.genreA === 'web') return tente(async () => { await api('installe', { id: j.id }); await tour(); });
  const l = await tente(() => api('lieux')); if (!l) return; const d = $('#dlg'), choix = S.reglages.lieu && l.some(x => x.chemin === S.reglages.lieu) ? S.reglages.lieu : l[0].chemin;
  met(d, h('div', null, h('h2', null, 'Installer ' + j.titre), h('p', { class: 'd' }, oct(j.pose.taille) + ' à télécharger' + (j.version ? ', version ' + j.version : '') + '.'),
    h('div', { class: 'rs' }, l.map(x => h('label', null, h('input', { type: 'radio', name: 'li', value: x.chemin, checked: x.chemin === choix }), h('span', null, x.nom, h('small', null, x.chemin)), h('span', { class: 'd' }, oct(x.libre) + ' libres')))),
    A && !j.officiel ? h('p', { class: 'av' }, 'Ce jeu a été publié par ' + j.auteur + ', un membre de PowerUp. ' + (sys() === 'linux' ? 'Arcade l’isole de tes fichiers personnels.' : 'Installe-le seulement si tu lui fais confiance : sur Windows, un jeu peut accéder à tes fichiers.')) : null,
    h('div', { class: 'fin' }, h('button', { class: 'b n', onclick: () => d.close() }, 'Annuler'), h('button', { class: 'b p', onclick: () => { const lieu = d.querySelector('input:checked').value; d.close(); tente(async () => { await api('installe', { id: j.id, lieu }); await tour(); dit('Le téléchargement a commencé.', true); }); } }, 'Installer'))));
  d.showModal();
}
function desinstalle(j) { const A = !estA(j.id), d = $('#dlg'); met(d, h('div', null, h('h2', null, 'Désinstaller ' + j.titre + ' ?'), h('p', { class: 'd' }, A ? 'Le jeu reste dans ta bibliothèque, et tes parties sauvegardées restent sur ce PC.' : 'Tu pourras la réinstaller quand tu veux.'), h('div', { class: 'fin' }, h('button', { class: 'b n', onclick: () => d.close() }, 'Annuler'), h('button', { class: 'b p', onclick: () => { d.close(); tente(async () => { await api('retire', { id: j.id }); await tour(); dit(j.titre + ' est désinstallé.', true); }); } }, 'Désinstaller')))); d.showModal(); }

/* ---- pages */
const PAGES = { magasin: 'Jeux', applis: 'Applis', biblio: 'Bibliothèque', telecharge: 'Téléchargements', reglages: 'Paramètres' }, CHERCHE = ['magasin', 'applis', 'biblio'];
met($('#nav'), Object.entries(PAGES).map(([k, n]) => h('button', { 'data-p': k, onclick: () => va(k) }, n, k === 'telecharge' ? h('i', { hidden: true }) : null)));
function va(p, a) { ou = p; arg = a || ''; if (!CHERCHE.includes(p)) { cherche = ''; $('#ch input').value = ''; } $('#page').scrollTop = 0; peins(); charge(); if (arg) fiche(arg); $('#page').focus(); }
async function charge() {
  await Promise.all([api('catalogue').then(d => { cat = d.jeux.map(jeuxA); souci = ''; }, e => { souci = e.message; }), api('applis').then(d => { applis = d.applis.filter(a => a.id !== 'arcade' && a.id !== 'myapps').map(appliA); souciA = ''; }, e => { souciA = e.message; })]);
  if (S.compte.relie) { try { biblio = (await api('biblio')).jeux.map(jeuxA); } catch (e) {} } else biblio = []; peins();
}
const jeuxA = j => ({ ...j, id: j.pub, pose: (j.pc || {})[sys()] || null }), appliA = a => { const x = a[sys()]; return { ...a, titre: a.nom, image: a.icone, accroche: a.phrase, genre: a.cat, genreA: a.genre, web: '', pose: a.genre === 'web' ? { taille: 0 } : x && x.url ? x : null }; };
async function fiche(id) { if (estA(id)) return; try { const f = await api('fiche', { id }); fiches[id] = f; if (arg === id) peins(); } catch (e) { if (!fiches[id] && !inst(id)) dit(e.message); } }
const ouvreF = j => va(estA(j.id) ? 'applis' : ou === 'biblio' ? 'biblio' : 'magasin', j.id);
const carte = j => h('button', { class: 'ca', onclick: () => ouvreF(j) }, h('div', { class: 'im-b' }, (() => { const z = image(j); const i = inst(j.id); if (i || tache(j.id)) z.append(h('em', { class: 'et' + (i ? ' i' : '') }, S.parties[j.id] != null ? 'En cours' : i && i.vise ? 'Mise à jour' : i ? 'Installé' : 'Téléchargement')); return z; })()), h('div', null, h('b', null, j.titre), h('small', null, [GENRES[j.genre] || 'Jeu', j.auteur].filter(Boolean).join(' · '))));
const ligneA = j => h('button', { onclick: () => ouvreF(j) }, tuile(j), h('div', null, h('b', null, j.titre), h('small', null, j.accroche)), inst(j.id) || S.presentes[j.id] ? h('em', { class: 'i' }, (inst(j.id) || {}).vise ? 'À mettre à jour' : 'Installée') : tache(j.id) ? h('em', null, h('span', { 'data-pc': j.id }, pc(tache(j.id)))) : null);
const vide = (t, p, b) => h('div', { class: 'vide' }, h('h2', null, t), p ? h('p', null, p) : null, b);
const correspond = j => !cherche || (j.titre + ' ' + (j.auteur || '') + ' ' + (j.accroche || '') + ' ' + (GENRES[j.genre] || CATS[j.genre] || '')).toLowerCase().normalize('NFD').replace(/[\u0300-\u036f]/g, '').includes(cherche);

const ajoute = () => !S.menu ? h('div', { class: 'ban' }, h('span', null, 'Ajoute Arcade à ton menu pour le retrouver et recevoir ses mises à jour.'), h('button', { class: 'b p', onclick: () => tente(async () => { await api('menu'); await tour(); dit('Arcade est dans ton menu.', true); }) }, 'Ajouter')) : null;
const coupe = t => h('div', { class: 'z' }, vide('Pas de connexion', t, h('button', { class: 'b p', onclick: charge }, 'Réessayer'))), perdue = p => h('div', { class: 'z' }, vide('Introuvable', '', h('button', { class: 'b', onclick: () => va(p) }, 'Retour')));
const filtre = (l, noms, g, pose, tous) => { const gs = [...new Set(l.map(j => j.genre))].filter(x => noms[x]); return gs.length > 1 ? h('div', { class: 'fl' }, h('button', { class: g ? '' : 'on', onclick: () => { pose(''); peins(); } }, tous), gs.map(x => h('button', { class: x === g ? 'on' : '', onclick: () => { pose(x); peins(); } }, noms[x]))) : null; };
function pTrouve() {
  const a = (applis || []).filter(correspond), l = liste().filter(correspond), J = l.length ? h('section', null, h('h2', null, 'Jeux'), h('div', { class: 'gr' }, l.map(carte))) : null, P = a.length ? h('section', null, h('h2', null, 'Applis'), h('div', { class: 'ap' }, a.map(ligneA))) : null;
  return h('div', { class: 'z' }, h('h1', null, 'Résultats'), ou === 'applis' ? [P, J] : [J, P], J || P ? null : vide('Rien ne correspond', 'Essaie avec un autre mot.'));
}
function pMagasin() {
  if (arg) { const j = trouve(arg); return j ? pFiche(j, true) : cat ? perdue('magasin') : null; }
  if (cherche) return pTrouve();
  if (!cat) return souci ? coupe(souci) : h('div', { class: 'z' });
  const l = liste(), f = genre ? l.filter(j => j.genre === genre) : l, u = l.find(j => j.avant) || l[0], rec = [...l].sort((a, b) => a.cree < b.cree ? 1 : -1);
  if (!u) return h('div', { class: 'z' }, ajoute(), vide('Aucun jeu pour l’instant', 'Les jeux publiés sur PowerUp arrivent ici.'));
  return h('div', { class: 'z' }, ajoute(), h('div', { class: 'une' }, image(u, true), h('div', null, h('h1', null, u.titre), h('p', null, u.accroche), h('div', { class: 'bs' }, actions(u, true), h('button', { class: 'b n', onclick: () => ouvreF(u) }, 'En savoir plus')))), h('section', null, h('h2', null, genre ? GENRES[genre] : 'Tous les jeux'), filtre(l, GENRES, genre, g => { genre = g; }, 'Tous'), h('div', { class: 'gr' }, f.map(carte))), !genre && l.length > 8 ? h('section', null, h('h2', null, 'Derniers arrivés'), h('div', { class: 'gr' }, rec.slice(0, 8).map(carte))) : null);
}
function pApplis() {
  if (arg) { const j = trouve(arg); return j ? pAppli(j) : applis ? perdue('applis') : null; }
  if (cherche) return pTrouve();
  if (!applis) return souciA ? coupe(souciA) : h('div', { class: 'z' });
  const l = applis, u = l.find(a => a.avant), ici = l.filter(j => inst(j.id) || S.presentes[j.id]), m = ici.filter(j => (inst(j.id) || {}).vise), gs = Object.keys(CATS).filter(g => l.some(j => j.genre === g));
  return h('div', { class: 'z' }, ajoute(), m.length ? h('div', { class: 'ban' }, h('span', null, m.length === 1 ? m[0].titre + ' a une mise à jour.' : m.length + ' applis ont une mise à jour.'), h('button', { class: 'b p', onclick: () => tente(async () => { for (const j of m) await api('installe', { id: j.id }); await tour(); }) }, 'Tout mettre à jour')) : null,
    u && !genreA ? h('div', { class: 'une a' }, tuile(u), h('div', null, h('h1', null, u.titre), h('p', null, u.accroche), h('div', { class: 'bs' }, actions(u, true), h('button', { class: 'b n', onclick: () => ouvreF(u) }, 'En savoir plus')))) : null,
    filtre(l, CATS, genreA, g => { genreA = g; }, 'Toutes'), !genreA && ici.length ? h('section', null, h('h2', null, 'Installées'), h('div', { class: 'ap' }, ici.map(ligneA))) : null,
    genreA ? h('div', { class: 'ap' }, l.filter(j => j.genre === genreA).map(ligneA)) : gs.map(g => h('section', null, h('h2', null, CATS[g]), h('div', { class: 'ap' }, l.filter(j => j.genre === g).map(ligneA)))));
}
function pFiche(j, retour) {
  const f = fiches[j.id] || {}, i = inst(j.id), t = S.temps[j.id], b = (biblio || []).find(x => x.id === j.id), tps = Math.max(t ? t.secondes : 0, b ? b.temps || 0 : 0), der = t && t.dernier || b && b.dernier, moi = S.compte.relie; let n = 0;
  const no = h('div', { class: 'no', role: 'group', 'aria-label': 'Ta note' }, [1, 2, 3, 4, 5].map(k => h('button', { 'aria-label': k + ' sur 5', onclick: () => { n = k; [...no.children].forEach((e, x) => e.classList.toggle('on', x < k)); } }, '★'))), av = h('textarea', { placeholder: 'Ton avis (facultatif)', maxLength: 1000 });
  return h('div', { class: 'fi' }, h('div', { class: 'hr' }, image(j, true), h('div', null, retour ? h('div', null, h('button', { class: 'b n', onclick: () => va('magasin') }, '‹ Jeux')) : null, h('h1', null, j.titre), h('p', { class: 'd' }, [j.auteur, GENRES[j.genre], j.note ? '★ ' + String(j.note).replace('.', ',') : ''].filter(Boolean).join(' · ')))),
    h('div', { class: 'jo' }, actions(j, true), h('dl', null, tps ? h('div', null, h('dt', null, 'Temps de jeu'), h('dd', null, duree(tps))) : null, der ? h('div', null, h('dt', null, 'Dernière partie'), h('dd', null, jour(der))) : null, i ? h('div', null, h('dt', null, 'Sur le disque'), h('dd', null, oct(i.taille))) : j.pose ? h('div', null, h('dt', null, 'À télécharger'), h('dd', null, oct(j.pose.taille))) : null),
      h('div', { class: 'bs' }, moi && !b && !i ? h('button', { class: 'b', onclick: () => tente(async () => { await api('range', { id: j.id, op: 'garde' }); await charge(); dit('Ajouté à ta bibliothèque.', true); }) }, 'Garder dans ma bibliothèque') : null, i || b ? h('button', { class: 'b', onclick: () => plus(j, i, b) }, 'Gérer') : null)),
    h('div', { class: 'co' }, h('div', null, j.accroche || f.texte ? h('section', null, h('h2', null, 'Le jeu'), h('p', null, f.texte || j.accroche)) : null, f.versions && f.versions.length ? h('section', null, h('h2', null, 'Nouveautés'), f.versions.slice(0, 4).map(v => h('div', null, h('b', null, 'Version ' + v.version), h('span', { class: 'd' }, ', ' + jour(v.le).toLowerCase()), h('p', null, v.texte)))) : null,
      f.avis && f.avis.length ? h('section', null, h('h2', null, 'Avis des joueurs'), f.avis.map(v => h('div', null, h('b', null, v.nom), h('span', { class: 'd' }, '  ' + '★'.repeat(v.note)), v.texte ? h('p', null, v.texte) : null))) : null,
      moi && (t || b && b.dernier) ? h('section', null, h('h2', null, 'Ton avis'), no, av, h('div', null, h('button', { class: 'b', onclick: () => n ? tente(async () => { await api('note', { id: j.id, note: n, texte: av.value }); dit('Merci, ton avis est en ligne.', true); fiche(j.id); }) : dit('Choisis d’abord une note.') }, 'Publier'))) : null),
      h('div', null, h('section', null, h('h2', null, 'Classement'), f.scores && f.scores.length ? h('ol', { class: 'li' }, f.scores.map((s, k) => h('li', { class: s.moi ? 'moi' : '' }, h('span', { class: 'rg' }, k + 1), h('b', null, s.nom), h('span', null, s.score.toLocaleString('fr-FR'))))) : h('p', { class: 'd' }, 'Pas encore de score.')),
        f.succes && f.succes.length ? h('section', null, h('h2', null, 'Tes succès'), h('ul', { class: 'li' }, f.succes.map(s => h('li', null, h('b', null, '🏆 ' + s.titre), h('span', null, jour(s.le)))))) : null,
        h('section', null, h('ul', { class: 'li' }, j.version ? h('li', null, h('b', null, 'Version'), h('span', null, j.version)) : null, h('li', null, h('b', null, 'Se joue'), h('span', null, [j.pc && j.pc.windows ? 'Windows' : '', j.pc && j.pc.linux ? 'Linux' : '', j.web ? 'En ligne' : ''].filter(Boolean).join(', ') || (sys() === 'windows' ? 'Windows' : 'Linux')))), f.page ? h('div', null, h('button', { class: 'b', onclick: () => tente(() => api('va', { lien: f.page })) }, 'Voir sur PowerUp')) : null))));
}
function plus(j, i, b) {
  const d = $('#dlg'), l = (t, f) => h('button', { class: 'b', onclick: () => { d.close(); f(); } }, t);
  met(d, h('div', null, h('h2', null, j.titre), h('div', { class: 'rs' }, i ? [l('Ouvrir le dossier', () => tente(() => api('dossier', { id: j.id }))), l('Mettre un raccourci sur le bureau', () => tente(async () => { await api('raccourci', { id: j.id }); dit('Le raccourci est sur ton bureau.', true); })), l('Désinstaller', () => desinstalle(j))] : null, b ? [l(b.favori ? 'Retirer des favoris' : 'Mettre en favori', () => tente(async () => { await api('range', { id: j.id, op: 'favori' }); charge(); })), i ? null : l('Retirer de la bibliothèque', () => tente(async () => { await api('range', { id: j.id, op: 'retire' }); await charge(); }))] : null), h('div', { class: 'fin' }, h('button', { class: 'b n', onclick: () => d.close() }, 'Fermer')))); d.showModal();
}
function pAppli(j) {
  const i = inst(j.id);
  return h('div', { class: 'z' }, h('div', null, h('button', { class: 'b n', onclick: () => va(ou) }, '‹ ' + PAGES[ou])), h('div', { class: 'tete' }, tuile(j), h('div', null, h('h1', null, j.titre), h('p', { class: 'd' }, j.accroche), h('div', { class: 'bs' }, actions(j, true), i ? h('button', { class: 'b', onclick: () => plusA(j) }, 'Gérer') : null))), j.images && j.images.length ? h('div', { class: 'vu', tabIndex: 0 }, j.images.map(s => h('img', { src: s, alt: 'Aperçu de ' + j.titre, onerror: e => e.target.remove() }))) : null,
    h('div', { class: 'co co-a' }, h('div', null, j.texte ? h('section', null, h('h2', null, 'À propos'), h('p', null, j.texte)) : null, j.nouveautes ? h('section', null, h('h2', null, 'Dans la version ' + j.version), h('p', null, j.nouveautes)) : null), h('div', null, h('ul', { class: 'li' }, h('li', null, h('b', null, 'Par'), h('span', null, j.auteur || 'Foxcyan')), j.genreA === 'web' ? h('li', null, h('b', null, 'Type'), h('span', null, 'Application en ligne')) : h('li', null, h('b', null, 'Version'), h('span', null, j.version || '')), i ? h('li', null, h('b', null, 'Sur le disque'), h('span', null, oct(i.taille))) : j.pose && j.pose.taille ? h('li', null, h('b', null, 'À télécharger'), h('span', null, oct(j.pose.taille))) : null, S.presentes[j.id] && !i ? h('li', null, h('b', null, 'Mises à jour'), h('span', null, sys() === 'linux' ? 'Avec le système' : 'Toute seule')) : null))));
}
function plusA(j) { const d = $('#dlg'), l = (t, f) => h('button', { class: 'b', onclick: () => { d.close(); f(); } }, t); met(d, h('div', null, h('h2', null, j.titre), h('div', { class: 'rs' }, l('Mettre un raccourci sur le bureau', () => tente(async () => { await api('raccourci', { id: j.id }); dit('Le raccourci est sur ton bureau.', true); })), l('Ouvrir le dossier', () => tente(() => api('dossier', { id: j.id }))), l('Désinstaller', () => desinstalle(j))), h('div', { class: 'fin' }, h('button', { class: 'b n', onclick: () => d.close() }, 'Fermer')))); d.showModal(); }
function pBiblio() {
  const ids = new Map(); for (const j of biblio || []) ids.set(j.id, j); for (const id in S.installes) if (!ids.has(id) && !S.installes[id].appli) ids.set(id, trouve(id)); for (const id in S.temps) if (!ids.has(id) && liste().some(j => j.id === id)) ids.set(id, trouve(id));
  const l = [...ids.values()].filter(Boolean).filter(correspond), recent = j => Math.max(...[(S.temps[j.id] || {}).dernier, j.dernier].filter(Boolean).map(d => +date(d)), 0); l.sort((a, b) => recent(b) - recent(a) || a.titre.localeCompare(b.titre));
  if (!l.length && !arg) return h('div', { class: 'z' }, invite(), vide(cherche ? 'Rien ne correspond' : 'Ta bibliothèque est vide', cherche ? '' : 'Installe un jeu, ou lance-le en ligne : il arrive ici.', cherche ? null : h('button', { class: 'b p', onclick: () => va('magasin') }, 'Voir les jeux')));
  const j = trouve(arg) || l[0], G = [['Favoris', x => x.favori], ['Installés', x => !x.favori && inst(x.id)], ['Dans la bibliothèque', x => !x.favori && !inst(x.id)]];
  if (!fiches[j.id] && !fiche['vu' + j.id]) { fiche['vu' + j.id] = 1; const a = arg; arg = j.id; fiche(j.id); if (!a) arg = j.id; }
  return h('div', { class: 'bi' }, h('aside', null, G.map(([n, f]) => { const m = l.filter(f); return m.length ? [h('h3', null, n), m.map(x => h('button', { class: (x.id === j.id ? 'on ' : '') + (inst(x.id) ? '' : 'pas'), title: x.titre, onclick: () => va('biblio', x.id) }, image(x), h('span', null, x.titre), S.parties[x.id] != null || (inst(x.id) || {}).vise ? h('em') : null))] : null; }), (P => P.length ? [h('h3', null, 'Applis'), P.map(x => h('button', { title: x.titre, onclick: () => va('applis', x.id) }, tuile(x), h('span', null, x.titre), (inst(x.id) || {}).vise ? h('em') : null))] : null)((applis || []).filter(j => (inst(j.id) || S.presentes[j.id]) && correspond(j)))), h('div', { id: 'fd' }, S.compte.relie ? null : h('div', { class: 'z' }, invite()), pFiche(j)));
}
const invite = () => S.compte.relie ? null : h('div', { class: 'ban' }, h('span', null, 'Connecte ton Foxcyan ID pour retrouver ta bibliothèque, tes parties et tes succès sur tous tes PC.'), h('button', { class: 'b p', onclick: connecte }, 'Se connecter'));
function pTelecharge() {
  const l = S.file, vi = (j, a) => a ? tuile(j) : image(j);
  return h('div', { class: 'z' }, h('h1', null, 'Téléchargements'), l.length ? h('div', { class: 'rs' }, l.map(t => { const j = trouve(t.id) || { titre: t.titre, image: t.image, id: t.id }; return h('div', { class: 'te' }, vi(j, t.appli || estA(t.id)), h('div', null, h('h2', null, t.titre), t.etat === 'erreur' ? h('p', { class: 'er' }, t.erreur) : h('p', { class: 'd', 'data-et': t.id }, texteT(t)), h('progress', { max: 1000, value: t.total ? 1000 * t.fait / t.total : 0, 'data-pr': t.id, 'aria-label': 'Avancement' })), h('div', { class: 'bs' }, t.etat === 'installe' ? null : t.etat === 'erreur' ? h('button', { class: 'b p', onclick: () => tente(async () => { await api('reprend', { id: t.id }); tour(); }) }, 'Réessayer') : t.pause ? h('button', { class: 'b p', onclick: () => tente(async () => { await api('reprend', { id: t.id }); tour(); }) }, 'Reprendre') : h('button', { class: 'b', onclick: () => tente(async () => { await api('pause', { id: t.id }); tour(); }) }, 'Pause'), t.etat === 'installe' ? null : h('button', { class: 'b n', onclick: () => tente(async () => { await api('annule', { id: t.id }); tour(); }) }, 'Annuler'))); })) : vide('Rien à télécharger', 'Tes jeux et tes applis sont à jour.'));
}
const reste = t => { const s = t.vitesse > 0 ? (t.total - t.fait) / t.vitesse : 0; return s > 5400 ? ', encore ' + Math.round(s / 3600) + ' h' : s > 90 ? ', encore ' + Math.round(s / 60) + ' min' : s > 0 ? ', encore ' + Math.ceil(s) + ' s' : ''; };
const texteT = t => t.pause ? 'En pause, ' + oct(t.fait) + ' sur ' + oct(t.total) : t.etat === 'installe' ? 'Installation…' : t.etat === 'attend' ? 'En attente' : t.fait || t.vitesse ? oct(t.fait) + ' sur ' + oct(t.total) + (t.vitesse ? ', ' + (t.vitesse / 1048576).toFixed(1).replace('.', ',') + ' Mo/s' + reste(t) : '') : 'Préparation…';
let ls = null; function pReglages() {
  const r = S.reglages, g = x => tente(async () => { await api('reglages', { reglages: { ...S.reglages, ...x } }); await tour(); }); if (!ls) api('lieux').then(l => { ls = l; if (ou === 'reglages') peins(); }).catch(() => {}); const la = ls && ls.some(x => x.chemin === r.lieu) ? r.lieu : ls && ls[0].chemin;
  return h('div', { class: 'z' }, h('h1', null, 'Paramètres'), h('section', null, h('h2', null, 'Où installer tes jeux et tes applis'), h('div', { class: 'rs' }, (ls || []).map(x => h('label', null, h('input', { type: 'radio', name: 'lr', checked: x.chemin === la, onchange: () => g({ lieu: x.chemin }) }), h('span', null, x.nom, h('small', null, x.chemin.replace(/[\\/]Jeux$/, ''))), h('span', { class: 'd' }, oct(x.libre) + ' libres'))))),
    h('section', null, h('h2', null, 'Mises à jour'), h('div', { class: 'rs' }, h('label', null, h('input', { type: 'checkbox', checked: r.auto, onchange: e => g({ auto: e.target.checked }) }), h('span', null, 'Mettre mes jeux et mes applis à jour automatiquement', h('small', null, 'Pendant que ' + NOM + ' est ouvert.'))), h('label', null, h('input', { type: 'checkbox', checked: r.raccourcis, onchange: e => g({ raccourcis: e.target.checked }) }), h('span', null, 'Ajouter les jeux au menu des applications')))),
    h('section', null, h('h2', null, 'Foxcyan ID'), S.compte.relie ? h('div', { class: 'ban' }, h('span', null, 'Connecté en tant que ' + (S.compte.nom || S.compte.pseudo) + '.'), h('button', { class: 'b', onclick: () => tente(async () => { await api('deconnecte'); biblio = []; await tour(); charge(); }) }, 'Se déconnecter')) : invite()), h('p', { class: 'd' }, NOM + ' ' + (S.version || '')));
}
let anciens = [0, 0]; function peins() {
  const p = $('#page'), y = p.scrollTop, fd = $('#fd'), y2 = fd ? fd.scrollTop : 0, foc = document.activeElement && document.activeElement.tagName === 'TEXTAREA'; if (foc) return;
  for (const b of document.querySelectorAll('#nav [data-p]')) { b.classList.toggle('on', b.dataset.p === ou); if (b.dataset.p === ou) b.setAttribute('aria-current', 'page'); else b.removeAttribute('aria-current'); }
  const c = ou + arg; met(p, { magasin: pMagasin, applis: pApplis, biblio: pBiblio, telecharge: pTelecharge, reglages: pReglages }[ou]()); if (c === anciens[0]) { p.scrollTop = y; const n = $('#fd'); if (n) n.scrollTop = y2; } anciens[0] = c;
}
$('#ch input').addEventListener('input', e => { cherche = e.target.value.trim().toLowerCase().normalize('NFD').replace(/[\u0300-\u036f]/g, ''); if (!CHERCHE.includes(ou)) ou = 'magasin'; if (ou !== 'biblio') arg = ''; peins(); });
addEventListener('contextmenu', e => { if (!e.target.closest('input,textarea')) e.preventDefault(); }); addEventListener('dragstart', e => e.preventDefault());

/* ---- Foxcyan ID */
const connecte = () => tente(async () => { await api('connecte'); await tour(); });
function moi() {
  const c = S.compte, z = $('#moi'), d = $('#dlg'); 
  met(z, c.relie ? h('button', { title: c.nom || c.pseudo, onclick: () => va('reglages') }, h('span', null, c.nom || c.pseudo || 'Foxcyan ID'), c.avatar ? h('img', { src: c.avatar, alt: '' }) : h('i', null, (c.nom || c.pseudo || 'F')[0].toUpperCase())) : h('button', { class: 'p', onclick: connecte }, h('span', null, 'Se connecter')));
  if (c.code && !(d.open && d.dataset.code)) { met(d, h('div', null, h('h2', null, 'Confirme dans ton navigateur'), h('p', { class: 'd' }, 'Une page Foxcyan vient de s’ouvrir. Vérifie qu’elle affiche ce code, puis accepte.'), h('strong', null, c.code), h('div', { class: 'fin' }, h('button', { class: 'b n', onclick: () => { delete d.dataset.code; d.close(); tente(async () => { await api('annule_code'); tour(); }); } }, 'Annuler')))); if (!d.open) d.showModal(); d.dataset.code = 1; }
  else if (!c.code && d.dataset.code) { delete d.dataset.code; d.close(); }
  if (c.erreur) dit(c.erreur);
}
let perdu = 0, sig = '', sigC = '', pret = false; async function tour() {
  let s; try { s = await api('etat'); perdu = 0; } catch (e) { if (++perdu === 3) dit(NOM + ' est fermé. Relance-le pour continuer.'); return; }
  s.presentes = s.presentes || {}; S = s; const c = JSON.stringify(s.compte); if (c !== sigC) { const avant = sigC; sigC = c; moi(); if (pret && s.compte.relie && avant && !JSON.parse(avant).relie) dit('Bienvenue ' + (s.compte.nom || s.compte.pseudo) + '.', true); if (pret) charge(); }
  if (s.dit.n !== disN) { if (pret) { dit(s.dit.texte, !/fermé/.test(s.dit.texte)); if (arg) fiche(arg); } disN = s.dit.n; }
  const g = JSON.stringify([s.installes, Object.keys(s.parties), s.file.map(t => [t.id, t.pause, t.etat, t.erreur]), s.presentes, s.reglages, s.menu, s.neuve]); if (g !== sig) { sig = g; if (pret) peins(); }
  for (const t of s.file) { for (const e of document.querySelectorAll('[data-pc="' + t.id + '"]')) e.textContent = pc(t); for (const e of document.querySelectorAll('[data-et="' + t.id + '"]')) e.textContent = texteT(t); for (const e of document.querySelectorAll('[data-pr="' + t.id + '"]')) e.value = t.total ? 1000 * t.fait / t.total : 0; }
  const n = $('#nav i'); n.hidden = !s.file.length; n.textContent = s.file.length; const b = $('#bas'), t = s.file.find(t => t.etat === 'telecharge' || t.etat === 'installe');
  if (s.neuve) { b.hidden = false; if (b.dataset.k !== 'n') { b.dataset.k = 'n'; met(b, h('b', null, NOM + ' ' + s.neuve + ' est prêt'), h('span'), h('b', null, 'Relancer')); b.onclick = () => { api('relance').catch(() => {}); setTimeout(() => window.close(), 300); }; } }
  else if (t && ou !== 'telecharge') { b.hidden = false; if (b.dataset.k !== t.id) { b.dataset.k = t.id; met(b, h('b', null, t.titre), h('progress', { max: 1000, 'data-pr': t.id, 'aria-label': 'Avancement' }), h('span', { 'data-et': t.id })); b.onclick = () => va('telecharge'); } b.querySelector('progress').value = t.total ? 1000 * t.fait / t.total : 0; b.querySelector('span').textContent = texteT(t); } else b.hidden = true;
}
(async () => { await tour(); pret = true; peins(); await charge(); setInterval(tour, 700); setInterval(charge, 1200000); if (depart) lance({ id: depart, titre: (trouve(depart) || {}).titre || NOM }); })();
