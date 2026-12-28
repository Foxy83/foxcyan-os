'use strict';
/* Fenêtre d'un jeu en ligne : le jeu reste dans son bac à sable, Arcade garde ses parties, ses scores et ses succès. */
const [jeton, id] = location.hash.slice(1).split(','), jeu = document.querySelector('iframe'), boite = document.getElementById('dit'); history.replaceState(null, '', '/partie.html'); let t, r;
const api = (a, d) => fetch('/api/' + a, { method: 'POST', headers: { 'X-Boutique': jeton }, body: JSON.stringify({ id, ...d }) }).then(async x => { const j = await x.json(); if (!x.ok) throw new Error(j.message); return j; });
const dit = s => { boite.textContent = s; boite.className = 'on'; clearTimeout(t); t = setTimeout(() => { boite.className = ''; }, 3500); };
api('partie').then(p => { document.title = p.titre; jeu.src = p.adresse; jeu.addEventListener('load', () => jeu.focus()); }).catch(e => { boite.textContent = e.message; boite.className = 'on reste'; });
addEventListener('message', async ev => {
  const d = ev.data; if (ev.source !== jeu.contentWindow || !d || !d.pu) return;
  if (d.pu === 'charge') { let x = null; try { x = await api('partie_lis'); } catch (e) {} jeu.contentWindow.postMessage({ pu: 'charge', data: x && x.fichiers ? x : null }, '*'); }
  else if (d.pu === 'range' && d.data && d.data.fichiers) { clearTimeout(r); r = setTimeout(() => api('partie_garde', { data: { fichiers: d.data.fichiers } }).catch(() => {}), 1200); }
  else if (d.pu === 'trophee' && d.titre) { const titre = String(d.titre).slice(0, 60); try { const x = await api('trophee', { code: String(d.code || ''), titre }); if (x.nouveau) dit('🏆 Succès débloqué : ' + titre); } catch (e) { dit('🏆 ' + titre); } }
  else if (d.pu === 'score' && Number(d.score) > 0) { const n = Math.floor(Number(d.score)); try { await api('score', { score: n }); dit('Score enregistré : ' + n); } catch (e) { dit('Score : ' + n); } }
});
