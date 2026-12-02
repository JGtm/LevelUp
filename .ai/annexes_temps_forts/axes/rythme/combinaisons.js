'use strict';
// Combinaisons de signaux et desaccords avec les votes (axe rythme / clutch). Lecture seule.
const path = require('path');
const { cand } = require('./analyse');
const ANN = path.resolve(__dirname, '../..');
const c1 = require(path.join(ANN, 'detecteur_large/candidats.json')), c2 = require(path.join(ANN, 'detecteur_large/candidats_v2.json'));
const sig = {}, desc = {};
for (const m of c1.matchs) for (const c of m.candidats) { sig[c.id] = new Set(c.signaux.map((s) => s.nom)); desc[c.id] = c.description; }
for (const m of c2.matchs) for (const c of m.candidats) { sig[c.id] = new Set(c.signaux); desc[c.id] = c.description; }
const mmss = (s) => `${Math.floor(s / 60)}:${String(Math.floor(s % 60)).padStart(2, '0')}`;
const pct = (x) => Math.round(x * 100) + ' %';
for (const c of cand) {
  const s = sig[c.id];
  c.f.distance = s.has('distance') ? 1 : 0;
  c.f.medailleRare = (s.has('medaille') || s.has('medaille_de_style')) ? 1 : 0;
  c.f.vieBasse = s.has('vie_basse') ? 1 : 0;
}
console.log('signaux croises presents :', ['distance', 'medailleRare', 'vieBasse'].map((k) => k + '=' + cand.filter((c) => c.f[k]).length).join(' '));
function tab(nom, pred) {
  const h = cand.filter(pred), k = (v) => h.filter((c) => c.vote === v).length;
  const nonH = cand.filter((c) => !pred(c));
  const bonH = k('bon') / Math.max(1, h.length), bonN = nonH.filter((c) => c.vote === 'bon').length / Math.max(1, nonH.length);
  console.log(`${nom}\tbon ${k('bon')} moyen ${k('moyen')} nul ${k('nul')} (n=${h.length})\tbon% ${pct(bonH)} contre ${pct(bonN)} hors regle\t${(h.length / cand.length * 100).toFixed(0)} % des candidats`);
}
const milieu = (c) => c.f.tauxMatch >= 1 / 3 && c.f.tauxMatch < 2 / 3;
console.log('--- combinaisons de l axe');
tab('A. ecart<=10% ET montee>=0.1', (c) => c.f.serre0 <= 0.10 && c.f.montee >= 0.1);
tab('B. ecart<=4% ET montee>=0', (c) => c.f.serre0 <= 0.04 && c.f.montee >= 0);
tab('C. tiers median ET ecart<=10%', (c) => milieu(c) && c.f.serre0 <= 0.10);
tab('D. montee>=0.2 ET dens30Saut>=0.2', (c) => c.f.montee >= 0.2 && c.f.dens30Saut >= 0.2);
tab('E. match intense ET ecart<=10%', (c) => c.f.matchIntense && c.f.serre0 <= 0.10);
tab('F. tiers median ET montee>=0.1', (c) => milieu(c) && c.f.montee >= 0.1);
console.log('--- combinaisons avec un signal d un autre axe');
tab('X0. distance seule', (c) => c.f.distance);
tab('X0. medaille (rare ou de style) seule', (c) => c.f.medailleRare);
tab('X0. vie basse (bouclier a 0) seule', (c) => c.f.vieBasse);
tab('X1. ecart<=10% ET distance', (c) => c.f.serre0 <= 0.10 && c.f.distance);
tab('X2. ecart<=10% ET (distance OU medaille OU vie basse)', (c) => c.f.serre0 <= 0.10 && (c.f.distance || c.f.medailleRare || c.f.vieBasse));
tab('X3. montee>=0.1 ET (distance OU medaille)', (c) => c.f.montee >= 0.1 && (c.f.distance || c.f.medailleRare));
tab('X4. montee>=0.1 ET vie basse', (c) => c.f.montee >= 0.1 && c.f.vieBasse);
tab('X5. (distance OU medaille) hors fin de partie (dFin>120)', (c) => (c.f.distance || c.f.medailleRare) && c.f.dFin > 120);
tab('X6. tiers median ET (distance OU medaille)', (c) => milieu(c) && (c.f.distance || c.f.medailleRare));
tab('X7. tiers median ET ecart<=10% ET (distance OU medaille)', (c) => milieu(c) && c.f.serre0 <= 0.10 && (c.f.distance || c.f.medailleRare));

// modele lineaire : regression logistique, validation en laissant un match de cote
const KEYS = ['montee', 'serre0', 'paceSaut60', 'dens30Saut', 'tauxMatch', 'matchIntense', 'duree'];
const mu = {}, sd = {};
for (const k of KEYS) { const v = cand.map((c) => c.f[k]); mu[k] = v.reduce((a, b) => a + b, 0) / v.length; sd[k] = Math.sqrt(v.reduce((a, b) => a + (b - mu[k]) ** 2, 0) / v.length) || 1; }
const X = (c, keys) => [1, ...keys.map((k) => (c.f[k] - mu[k]) / sd[k])];
function entrainer(rows, keys) {
  const w = new Array(keys.length + 1).fill(0);
  for (let it = 0; it < 600; it++) {
    const g = new Array(w.length).fill(0);
    for (const r of rows) { const x = X(r, keys); const p = 1 / (1 + Math.exp(-x.reduce((a, v, i) => a + v * w[i], 0))); const y = r.vote === 'bon' ? 1 : 0; for (let i = 0; i < w.length; i++) g[i] += (p - y) * x[i]; }
    for (let i = 0; i < w.length; i++) w[i] -= 0.05 * (g[i] / rows.length + 0.05 * (i ? w[i] : 0));
  }
  return w;
}
const AUC = (p, n) => { let s = 0; for (const a of p) for (const b of n) s += a > b ? 1 : a === b ? 0.5 : 0; return s / (p.length * n.length); };
function lomo(keys) {
  for (const m of new Set(cand.map((c) => c.match))) {
    const w = entrainer(cand.filter((c) => c.match !== m), keys);
    for (const c of cand.filter((c) => c.match === m)) { const x = X(c, keys); c.hors = 1 / (1 + Math.exp(-x.reduce((a, v, i) => a + v * w[i], 0))); }
  }
  return AUC(cand.filter((c) => c.vote === 'bon').map((c) => c.hors), cand.filter((c) => c.vote !== 'bon').map((c) => c.hors));
}
console.log('--- modele lineaire, AUC en laissant un match de cote (bon contre reste)');
const jeux = { 'montee+ecart': ['montee', 'serre0'], 'montee+ecart+position': ['montee', 'serre0', 'tauxMatch'], 'rythme complet (5 signaux)': ['montee', 'serre0', 'paceSaut60', 'dens30Saut', 'tauxMatch'], 'complet + duree + intensite du match': KEYS };
for (const [nom, k] of Object.entries(jeux)) console.log(nom, lomo(k).toFixed(2));
lomo(jeux['rythme complet (5 signaux)']);
const tri = cand.slice().sort((a, b) => a.hors - b.hors);
const rg = new Map(tri.map((c, i) => [c.id + c.version, (i + 1) / cand.length]));
const show = (c) => `${c.id} (v${c.version}) ${mmss(c.a)}-${mmss(c.b)} vote ${c.vote} ; rang stat ${Math.round(rg.get(c.id + c.version) * 100)} % ; ecart ${(c.f.serre0 * 100).toFixed(0)} % obj, montee ${c.f.montee.toFixed(2)}, saut ${c.f.paceSaut60.toFixed(2)}, dFin ${Math.round(c.f.dFin)} s :: ${desc[c.id]}`;
console.log('--- 14 NUL, classes par la stat de l axe (rang 100 % = le mieux note par la stat)');
for (const c of cand.filter((c) => c.vote === 'nul').sort((a, b) => b.hors - a.hors)) console.log(show(c));
console.log('--- BON que la stat place le plus bas');
for (const c of cand.filter((c) => c.vote === 'bon').sort((a, b) => a.hors - b.hors).slice(0, 6)) console.log(show(c));
console.log('--- BON/MOYEN/NUL par quintile de la stat (valeurs hors match)');
for (let q = 0; q < 5; q++) { const r = tri.slice(Math.floor(q * tri.length / 5), Math.floor((q + 1) * tri.length / 5)); console.log('quintile', q + 1, 'n', r.length, 'bon', r.filter((c) => c.vote === 'bon').length, 'moyen', r.filter((c) => c.vote === 'moyen').length, 'nul', r.filter((c) => c.vote === 'nul').length); }
const wFull = entrainer(cand, jeux['rythme complet (5 signaux)']);
console.log('poids standardises [const, montee, ecart, saut60, dens30Saut, position]', wFull.map((x) => x.toFixed(2)).join(' '));
