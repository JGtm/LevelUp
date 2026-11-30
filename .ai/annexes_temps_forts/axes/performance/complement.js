'use strict';
// Complements de l'axe performance : sous-ensembles (frag isole, serie), moments dedoubles v1/v2, note par match, tables binaires.
// Lit signaux_votes.json (produit par analyse_performance.js) et perf_par_match.json (lecture seule de la base, une valeur par match).
const fs = require('fs');
const R = JSON.parse(fs.readFileSync(__dirname + '/signaux_votes.json', 'utf8'));
const PERF = JSON.parse(fs.readFileSync(__dirname + '/perf_par_match.json', 'utf8'));
for (const r of R) { r.perf_match = PERF[r.match].performance; r.dom_match = PERF[r.match].dominance_flag; }
const ok = (x) => x != null && isFinite(x);
const auc = (pos, neg) => { pos = pos.filter(ok); neg = neg.filter(ok); if (!pos.length || !neg.length) return null; let s = 0; for (const p of pos) for (const n of neg) s += p > n ? 1 : p === n ? 0.5 : 0; return s / (pos.length * neg.length); };
const med = (a) => { a = a.filter(ok).sort((p, q) => p - q); if (!a.length) return null; const k = a.length >> 1; return a.length % 2 ? a[k] : (a[k - 1] + a[k]) / 2; };
const f = (x, d = 2) => (x == null ? '-' : x.toFixed(d));
const bon = (r) => r.vote === 'bon';

// moments dedoubles : memes (match, T a 8 s pres) vus par la v1 et la v2
function dedupe(rows) {
  const out = []; const par = {};
  for (const r of rows) (par[r.match] = par[r.match] || []).push(r);
  for (const k of Object.keys(par)) {
    const a = par[k].slice().sort((x, y) => x.T_s - y.T_s); let g = [];
    const clore = () => { if (!g.length) return; const nb = g.filter(bon).length; const rep = { ...g[0], vote: nb * 2 >= g.length ? 'bon' : (g.some((x) => x.vote === 'moyen') ? 'moyen' : 'nul'), taille_groupe: g.length }; out.push(rep); g = []; };
    for (const r of a) { if (g.length && r.T_s - g[g.length - 1].T_s > 8) clore(); g.push(r); }
    clore();
  }
  return out;
}
const CLES = ['fda_avant', 'fda_a_T', 'fda_rang_avant', 'fda_var30_incl', 'fda_var60_avant', 'equipe_avance_avant', 'equipe_var60_avant', 'kpm60_avant_ratio', 'dpm60_avant_ratio', 'spm60_avant_ratio',
  'degats_10_incl', 'degats_30_incl', 'degats_30_ratio', 'vie_age_s', 'vie_age_ratio', 'morts_120_avant', 'arme_puissante_vie', 'objectif_part_60', 'perf_match', 'avancement'];
function tableau(titre, rows) {
  const nb = rows.filter(bon).length;
  console.log(`\n== ${titre} : n=${rows.length}, bon=${nb} (${(100 * nb / rows.length).toFixed(0)} %), moyen=${rows.filter((r) => r.vote === 'moyen').length}, nul=${rows.filter((r) => r.vote === 'nul').length}`);
  for (const k of CLES) {
    const p = rows.filter(bon).map((r) => r[k]), n = rows.filter((r) => !bon(r)).map((r) => r[k]);
    console.log(' ', k.padEnd(22), 'med bon', f(med(p)).padStart(7), 'reste', f(med(n)).padStart(7), 'AUC', f(auc(p, n)));
  }
}
tableau('tous les votes', R);
tableau('frag isole (1 frag)', R.filter((r) => r.nb_frags <= 1));
tableau('serie (2 frags ou plus)', R.filter((r) => r.nb_frags >= 2));
const D = dedupe(R);
tableau('moments dedoubles (v1/v2 fondus)', D);
tableau('moments dedoubles, frag isole', D.filter((r) => r.nb_frags <= 1));

// part de « bon » par nombre de frags
for (const n of [1, 2, 3]) { const s = R.filter((r) => (n === 3 ? r.nb_frags >= 3 : r.nb_frags === n)); console.log(`\nfrags=${n === 3 ? '3+' : n} : n=${s.length}, bon ${s.filter(bon).length}`); }

// table binaire : une regle, ses votes
function regle(nom, pred, rows = R) {
  const t = rows.filter(pred); const b = t.filter(bon).length;
  console.log(`regle ${nom.padEnd(52)} feu ${String(t.length).padStart(3)}  bon ${String(b).padStart(2)}  precision ${t.length ? (100 * b / t.length).toFixed(0) : '-'} %  rappel bon ${(100 * b / rows.filter(bon).length).toFixed(0)} %  (base ${(100 * rows.filter(bon).length / rows.length).toFixed(0)} %)`);
}
console.log('');
regle('arme puissante ramassee dans la vie', (r) => r.arme_puissante_vie === 1);
regle('arme puissante dans les 90 s', (r) => r.arme_puissante_90s >= 1);
regle('fda avant <= -2 (en deficit)', (r) => r.fda_avant <= -2);
regle('fda avant <= -2 ET frag isole', (r) => r.fda_avant <= -2 && r.nb_frags <= 1);
regle('fda avant >= +2 (en reussite)', (r) => r.fda_avant >= 2);
regle('degats 30 s >= 460', (r) => r.degats_30_incl >= 460);
regle('degats 30 s >= 460 ET frag isole', (r) => r.degats_30_incl >= 460 && r.nb_frags <= 1);
regle('degats 30 s >= 3 x tranche moyenne', (r) => r.degats_30_ratio >= 3);
regle('equipe menee de >= 4 frags avant', (r) => r.equipe_avance_avant <= -4);
regle('equipe en avance de >= 4 frags avant', (r) => r.equipe_avance_avant >= 4);
regle('vie longue (>= 60 s avant le moment)', (r) => r.vie_age_s >= 60);
regle('vie fraiche (< 8 s avant le moment)', (r) => r.vie_age_s < 8);
regle('vie_age_ratio >= 1.5', (r) => r.vie_age_ratio >= 1.5);
regle('fda var 30 s >= +2 (inclut le moment)', (r) => r.fda_var30_incl >= 2);
regle('fda var 30 s >= +1.33', (r) => r.fda_var30_incl >= 1.33);
regle('objectif tenu >= 60 % (objectif seulement)', (r) => r.objectif_part_60 >= 0.6, R.filter((r) => ok(r.objectif_part_60)));
regle('rang fda avant = dernier de son equipe', (r) => r.fda_rang_equipe_avant >= 4);

// note par match
console.log('\nPar match : note de performance, part de bon, part de nul');
const par = {}; for (const r of R) (par[r.match] = par[r.match] || []).push(r);
const mm = Object.keys(par).sort().map((k) => ({ k, perf: PERF[k].performance, fl: PERF[k].dominance_flag, n: par[k].length, bon: par[k].filter(bon).length, nul: par[k].filter((r) => r.vote === 'nul').length }));
for (const m of mm) console.log(' ', m.k, 'perf', m.perf, 'flag', m.fl, 'n', m.n, 'bon', m.bon, 'nul', m.nul, 'part bon', (m.bon / m.n).toFixed(2));
function pearson(a, b) { const n = a.length, ma = a.reduce((x, y) => x + y) / n, mb = b.reduce((x, y) => x + y) / n; let s = 0, sa = 0, sb = 0; for (let i = 0; i < n; i++) { s += (a[i] - ma) * (b[i] - mb); sa += (a[i] - ma) ** 2; sb += (b[i] - mb) ** 2; } return s / Math.sqrt(sa * sb); }
console.log('correlation (12 matchs) note de performance x part de bon :', pearson(mm.map((m) => m.perf), mm.map((m) => m.bon / m.n)).toFixed(2));
const rang = (a) => a.map((v) => a.filter((x) => x < v).length + 0.5 * (a.filter((x) => x === v).length - 1));
console.log('correlation de rang (Spearman) :', pearson(rang(mm.map((m) => m.perf)), rang(mm.map((m) => m.bon / m.n))).toFixed(2));
console.log('sans M30 (11 matchs) :', pearson(mm.filter((m) => m.k !== 'M30').map((m) => m.perf), mm.filter((m) => m.k !== 'M30').map((m) => m.bon / m.n)).toFixed(2));
