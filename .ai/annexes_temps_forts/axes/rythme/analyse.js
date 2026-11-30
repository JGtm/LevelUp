'use strict';
const fs = require('fs'), path = require('path');
const { featFenetre } = require('./features');
const M = JSON.parse(fs.readFileSync(path.join(__dirname, 'sortie/matchs.json'), 'utf8'));
const ANN = path.resolve(__dirname, '../..');
const V = JSON.parse(fs.readFileSync(path.join(ANN, 'verite_terrain.json'), 'utf8')).votes;
const c1 = JSON.parse(fs.readFileSync(path.join(ANN, 'detecteur_large/candidats.json'), 'utf8'));
const c2 = JSON.parse(fs.readFileSync(path.join(ANN, 'detecteur_large/candidats_v2.json'), 'utf8'));
const byId = { 1: {}, 2: {} };
for (const m of c1.matchs) for (const c of m.candidats) byId[1][c.id] = c;
for (const m of c2.matchs) for (const c of m.candidats) byId[2][c.id] = c;
const med = (v) => { const s = v.slice().sort((a, b) => a - b); const k = s.length >> 1; return s.length ? (s.length % 2 ? s[k] : (s[k - 1] + s[k]) / 2) : null; };
const medIntMatch = med(M.map((m) => m.intensiteMatch));
const parIndex = {}; for (const m of M) parIndex[m.index] = m;
const sec = (m, f) => (f * m.fi + m.ms0) / 1000;

// ----- candidats votes
const cand = [];
for (const v of V) {
  const m = parIndex[Number(v.match.slice(1))];
  const o = byId[v.version][v.candidat];
  const a = sec(m, o.image_debut), b = sec(m, o.image_fin);
  cand.push({ match: v.match, id: v.candidat, version: v.version, vote: v.vote, mode: m.mode, a, b, f: featFenetre(m, a, b, medIntMatch) });
}
// ----- populations de reference : tous les enchainements de l'actif des 30 matchs (fenetre comme un candidat : 3 s avant, 2 s apres)
const groupes = [];
for (const m of M) for (const g of m.groupes) {
  const a = sec(m, g.t0) - 3, b = sec(m, g.t1) + 2;
  groupes.push({ match: m.index, mode: m.mode, a, b, f: featFenetre(m, a, b, medIntMatch) });
}
// ----- actes de l'actif qui marquent (tous les matchs) : fenetre de l'acte seul
const actes = [];
for (const m of M) for (const x of m.actes) if (x.marque) { const a = x.ts - 3, b = x.ts + 2; actes.push({ match: m.index, mode: m.mode, ts: x.ts, kind: x.kind, f: featFenetre(m, a, b, medIntMatch) }); }
fs.writeFileSync(path.join(__dirname, 'sortie/candidats_signaux.json'), JSON.stringify({ medIntMatch, cand, groupes: groupes.length, actes: actes.length }));
module.exports = { M, cand, groupes, actes, med, medIntMatch, sec };
if (require.main === module) {
  console.log('candidats', cand.length, 'groupes', groupes.length, 'actes marquants', actes.length);
}
