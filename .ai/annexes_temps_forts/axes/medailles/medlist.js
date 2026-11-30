'use strict';
const R = require('./votes_features.json'); const A = require('./analyse.js');
const c = {};
for (const r of R) for (const n of r.f.m_noms) { c[n] = c[n] || { bon: 0, moyen: 0, nul: 0 }; c[n][r.vote]++; }
const rows = Object.entries(c).map(([n, v]) => ({ n, ...v, t: v.bon + v.moyen + v.nul, diff: (A.meta.get(n) || {}).diff, type: (A.meta.get(n) || {}).type, g: A.gFreq(n), p: A.pFreq(n) })).sort((a, b) => b.t - a.t);
console.log('medaille | bon moyen nul | diff type | freq globale | freq perso');
for (const r of rows) console.log(r.n.padEnd(16), r.bon, r.moyen, r.nul, '|', r.diff, r.type, '|', (r.g * 100).toFixed(1) + '%', '|', (r.p * 100).toFixed(1) + '%');
// candidats sans medaille / avec : k_n
const grp = (f) => { const o = { bon: 0, moyen: 0, nul: 0 }; for (const r of R.filter(f)) o[r.vote]++; const t = o.bon + o.moyen + o.nul; return JSON.stringify(o) + ' n=' + t + ' P(bon)=' + (t ? (o.bon / t).toFixed(2) : '-'); };
console.log('k>=2', grp((r) => r.f.k_n >= 2)); console.log('k==1', grp((r) => r.f.k_n === 1)); console.log('k==0', grp((r) => r.f.k_n === 0));
console.log('k==1 & medaille', grp((r) => r.f.k_n === 1 && r.f.m_any)); console.log('k==1 & sans medaille', grp((r) => r.f.k_n === 1 && !r.f.m_any));
console.log('k>=2 & medaille', grp((r) => r.f.k_n >= 2 && r.f.m_any)); console.log('k>=2 & sans medaille', grp((r) => r.f.k_n >= 2 && !r.f.m_any));
const nonmulti = (r) => r.f.m_noms.some((n) => !['multikill', 'spree'].includes((A.meta.get(n) || {}).type));
console.log('medaille hors multikill/spree', grp(nonmulti));
console.log('  ... et k==1', grp((r) => nonmulti(r) && r.f.k_n === 1));
console.log('medaille multikill/spree seule', grp((r) => r.f.m_any && !nonmulti(r)));
console.log('aucune medaille', grp((r) => !r.f.m_any));
