'use strict';
const { fs, path } = require('./lib.js'); const R = require('./votes_features.json');
const med = (a) => { a = a.filter((x) => x != null).sort((x, y) => x - y); if (!a.length) return '-'; const m = a.length >> 1; return (a.length % 2 ? a[m] : (a[m - 1] + a[m]) / 2).toFixed(2); };
const sub = process.argv[2] || 'tous';
const rows = R.filter((r) => sub === 'tous' ? true : sub === 'A' ? r.p === 'A' : sub === 'v1' ? r.version === 1 : sub === 'v2' ? r.version === 2 : true);
const cl = { bon: rows.filter((r) => r.vote === 'bon'), moyen: rows.filter((r) => r.vote === 'moyen'), nul: rows.filter((r) => r.vote === 'nul') };
console.log('SOUS-ENSEMBLE', sub, 'n=', rows.length, 'bon', cl.bon.length, 'moyen', cl.moyen.length, 'nul', cl.nul.length, 'taux bon', (cl.bon.length / rows.length).toFixed(2));
const bools = Object.keys(R[0].f).filter((k) => typeof R[0].f[k] === 'boolean');
console.log('signal | n | %bon_avec | %moyen | %nul | P(bon|signal) | P(bon|non signal)');
const out = [];
for (const k of bools) {
  const s = rows.filter((r) => r.f[k]); const ns = rows.filter((r) => !r.f[k]);
  const rate = (c) => (cl[c].length ? cl[c].filter((r) => r.f[k]).length / cl[c].length : 0);
  const pb = s.length ? s.filter((r) => r.vote === 'bon').length / s.length : null;
  const pn = ns.length ? ns.filter((r) => r.vote === 'bon').length / ns.length : null;
  out.push({ k, n: s.length, b: rate('bon'), m: rate('moyen'), nu: rate('nul'), pb, pn });
}
for (const o of out) console.log(o.k.padEnd(18), String(o.n).padStart(3), (o.b * 100).toFixed(0).padStart(4), (o.m * 100).toFixed(0).padStart(4), (o.nu * 100).toFixed(0).padStart(4), o.pb == null ? '  -' : o.pb.toFixed(2), o.pn == null ? '  -' : o.pn.toFixed(2));
console.log('--- numeriques (mediane par classe)');
for (const k of ['m_n', 'm_distinctes', 'm_diff_max', 'm_g_min', 'm_p_min', 'k_n', 'd_max', 'w_part_min', 'hs_n']) console.log(k.padEnd(14), 'bon', med(cl.bon.map((r) => r.f[k])), 'moyen', med(cl.moyen.map((r) => r.f[k])), 'nul', med(cl.nul.map((r) => r.f[k])));
