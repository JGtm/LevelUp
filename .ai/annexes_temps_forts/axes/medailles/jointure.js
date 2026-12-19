'use strict';
const { fs, path, num } = require('./lib.js');
const T = path.join(__dirname, '..', '..');
const V = require(T + '/verite_terrain.json').votes;
const c1 = require(T + '/detecteur_large/candidats.json').matchs, c2 = require(T + '/detecteur_large/candidats_v2.json').matchs;
const ev = require('./evenements.json');
const lab = (j) => j === 'Joueur actif' ? 'A' : j.startsWith('Allié') ? 'Al' + j.split(' ')[1] : j.startsWith('Adversaire') ? 'Ad' + j.split(' ')[1] : '?';
const res = [];
for (const v of V) {
  const idx = Number(v.match.slice(1));
  const src = (v.version === 1 ? c1 : c2).find((m) => m.index === idx);
  const c = src.candidats.find((x) => x.id === v.candidat);
  if (!c) { console.error('introuvable', v.candidat, v.version); continue; }
  const p = v.version === 1 ? lab(c.joueur) : 'A';
  res.push({ match: v.match, version: v.version, id: v.candidat, vote: v.vote, genre: v.genre || null, p, d0: c.image_debut, d1: c.image_fin, nbElim: c.eliminations, desc: c.description, signaux: v.signaux });
}
// validation : nombre de kills du joueur dans la fenetre vs eliminations declarees (v1)
let ok = 0, ko = 0;
for (const r of res) {
  const E = ev[r.match]; const n = E.kills.filter((k) => k.p === r.p && k.t >= r.d0 && k.t <= r.d1).length;
  r.kills_fenetre = n;
  if (r.version === 1) { if (n === r.nbElim) ok++; else { ko++; if (ko < 6) console.error('ecart', r.id, n, r.nbElim, r.desc); } }
}
console.log('v1 : coherents', ok, 'ecarts', ko, 'total', res.length);
fs.writeFileSync(path.join(__dirname, 'jointure.json'), JSON.stringify(res));
