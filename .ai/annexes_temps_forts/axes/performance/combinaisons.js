'use strict';
// Combinaisons de stats et desaccords avec les votes. Lit signaux_votes.json et population_frags.json.
const fs = require('fs');
const R = JSON.parse(fs.readFileSync(__dirname + '/signaux_votes.json', 'utf8'));
const P = JSON.parse(fs.readFileSync(__dirname + '/population_frags.json', 'utf8'));
const V = require('../../verite_terrain.json').votes;
const C2 = require('../../detecteur_large/candidats_v2.json');
R.forEach((r, i) => {
  const v = V[i]; r.desc = v.description;
  const m = /(\d+(?:\.\d+)?) m\b/.exec(v.description); r.dist_m = m ? +m[1] : null;
  r.medaille = /médaille/i.test(v.description) ? 1 : 0;
  r.fin = /fin de partie|dernière minute/i.test(v.description) ? 1 : 0;
  if (v.version === 2) { const c = C2.matchs.find((x) => x.index === +v.match.slice(1)).candidats.find((k) => k.id === v.candidat); r.intensite_locale = c.intensite_locale; }
});
const ok = (x) => x != null && isFinite(x);
const bon = (r) => r.vote === 'bon';
const base = R.filter(bon).length / R.length;
// nombre de moments par match d'une regle appliquee a la population de frags (instants distincts a plus de 10 s)
function tirPop(pred) {
  const par = {}; for (const r of P) if (pred(r)) (par[r.match] = par[r.match] || []).push(r.T_s);
  let n = 0; for (const k of Object.keys(par)) { const ts = par[k].sort((a, b) => a - b); let last = -1e9; for (const t of ts) if (t - last > 10) { n++; last = t; } }
  return { moments_par_match: n / 30, matchs: Object.keys(par).length, part_frags: P.filter(pred).length / P.length };
}
function regle(nom, pred, popPred, rows = R) {
  const t = rows.filter(pred), b = t.filter(bon).length, nb = rows.filter(bon).length;
  const seul = t.filter((r) => r.nb_frags <= 1);
  const tp = popPred ? tirPop(popPred) : null;
  console.log(`${nom.padEnd(60)} votes ${String(t.length).padStart(3)} bon ${String(b).padStart(2)} (${t.length ? (100 * b / t.length).toFixed(0) : '-'} %) rappel ${(100 * b / nb).toFixed(0)} % | dont frag isole ${seul.length} bon ${seul.filter(bon).length} | nul ${t.filter((r) => r.vote === 'nul').length}` +
    (tp ? ` | population : ${tp.moments_par_match.toFixed(2)} moments/match sur ${tp.matchs}/30 matchs` : ''));
}
console.log('base : bon', (100 * base).toFixed(0), '% sur', R.length, 'votes ; frags isoles :', (100 * R.filter((r) => r.nb_frags <= 1).filter(bon).length / R.filter((r) => r.nb_frags <= 1).length).toFixed(0), '%');
console.log('\n-- combinaisons de l axe');
regle('A  degats 30 s >= 3 x tranche ET fda avant <= -1 (redemption)', (r) => r.degats_30_ratio >= 3 && r.fda_avant <= -1, (r) => r.degats_30_ratio >= 3 && r.fda_avant <= -1);
regle('A2 degats 30 s >= 3 x tranche (seul)', (r) => r.degats_30_ratio >= 3, (r) => r.degats_30_ratio >= 3);
regle('B  degats 30 s >= 460 ET vie < 20 s (fraiche)', (r) => r.degats_30_incl >= 460 && r.vie_age_s < 20, (r) => r.degats_30_incl >= 460 && r.vie_age_s < 20);
regle('C  dpm creux (<= 0.5) ET distance < 30 m ou inconnue', (r) => r.dpm60_avant_ratio <= 0.5 && !(r.dist_m >= 30));
regle('C2 dpm creux (<= 0.5) ET distance >= 30 m', (r) => r.dpm60_avant_ratio <= 0.5 && r.dist_m >= 30);
regle('C3 distance >= 30 m (autre axe, reference)', (r) => r.dist_m >= 30);
console.log('\n-- croisement avec un autre axe');
regle('D  fin de match (>= 85 % du temps) ET match serre (|avance| <= 3)', (r) => r.avancement >= 0.85 && Math.abs(r.equipe_avance_avant) <= 3, (r) => r.avancement >= 0.85 && Math.abs(r.equipe_avance_avant) <= 3);
regle('D2 fin de match (>= 85 %) seul', (r) => r.avancement >= 0.85, (r) => r.avancement >= 0.85);
regle('D3 match serre (|avance| <= 3) seul', (r) => Math.abs(r.equipe_avance_avant) <= 3, (r) => Math.abs(r.equipe_avance_avant) <= 3);
regle('E  fin de match serree ET degats 30 s >= 300', (r) => r.avancement >= 0.85 && Math.abs(r.equipe_avance_avant) <= 3 && r.degats_30_incl >= 300, (r) => r.avancement >= 0.85 && Math.abs(r.equipe_avance_avant) <= 3 && r.degats_30_incl >= 300);
regle('F  intensite locale >= 0.73 (v2 seulement)', (r) => r.intensite_locale >= 0.73, null, R.filter((r) => r.version === 2));
regle('F2 intensite locale >= 0.73 ET degats 30 s >= 300 (v2)', (r) => r.intensite_locale >= 0.73 && r.degats_30_incl >= 300, null, R.filter((r) => r.version === 2));
regle('G  frag isole ET medaille ET degats 30 s >= 300', (r) => r.nb_frags <= 1 && r.medaille && r.degats_30_incl >= 300);
regle('G2 frag isole ET medaille', (r) => r.nb_frags <= 1 && r.medaille);
regle('H  frag isole ET fda avant <= -2 ET medaille', (r) => r.nb_frags <= 1 && r.fda_avant <= -2 && r.medaille);
regle('H2 frag isole ET fda avant <= -2', (r) => r.nb_frags <= 1 && r.fda_avant <= -2);

// ---- desaccords : note de performance simple = rang moyen de 4 signaux (plus haut = plus fort)
const cles = [['degats_30_ratio', 1], ['fda_var30_incl', 1], ['kpm60_incl_ratio', 1], ['fda_avant', -1]];
const rangs = {}; for (const [k, s] of cles) { const v = R.map((r) => r[k]).filter(ok).sort((a, b) => a - b); for (const r of R) { if (!ok(r[k])) continue; const lo = v.filter((x) => x < r[k]).length, eg = v.filter((x) => x === r[k]).length; const p = (lo + 0.5 * eg) / v.length; r['_' + k] = s > 0 ? p : 1 - p; } }
for (const r of R) { const a = cles.map(([k]) => r['_' + k]).filter(ok); r.note_perf = a.reduce((x, y) => x + y, 0) / a.length; }
const note = R.map((r) => r.note_perf).sort((a, b) => a - b);
const q = (p) => note[Math.floor(p * note.length)];
const hi = q(0.8), lo = q(0.2);
console.log('\n-- note de performance composite (rang moyen de : degats 30 s, variation FDA 30 s, cadence 60 s, creux de FDA avant) ; seuils haut', hi.toFixed(2), 'bas', lo.toFixed(2));
const fb = (a) => `bon ${a.filter(bon).length}/moyen ${a.filter((r) => r.vote === 'moyen').length}/nul ${a.filter((r) => r.vote === 'nul').length}`;
console.log('quintile haut :', fb(R.filter((r) => r.note_perf >= hi)), ' quintile bas :', fb(R.filter((r) => r.note_perf <= lo)), ' milieu :', fb(R.filter((r) => r.note_perf > lo && r.note_perf < hi)));
console.log('\nDesaccords A : votes NUL dont la note de performance est dans le tiers haut');
const t1 = q(0.66), t0 = q(0.33);
const fmt = (r) => `${r.match} ${r.debut.padEnd(5)} v${r.version} note ${r.note_perf.toFixed(2)} | degats30 ${r.degats_30_incl.toFixed(0)} (x${r.degats_30_ratio.toFixed(1)}) fda+30s ${r.fda_var30_incl.toFixed(1)} fda avant ${r.fda_avant.toFixed(1)} frags ${r.nb_frags} | ${r.desc.slice(0, 60)}`;
for (const r of R.filter((r) => r.vote === 'nul' && r.note_perf >= t1).sort((a, b) => b.note_perf - a.note_perf)) console.log(' ', fmt(r));
console.log('Desaccords B : votes NUL les plus proches du haut de classement (au cas ou) : classement des 14 nul par note');
console.log('  ', R.filter((r) => r.vote === 'nul').map((r) => r.note_perf.toFixed(2)).sort().join(' '));
console.log('Desaccords C : votes BON dont la note est dans le tiers bas');
for (const r of R.filter((r) => r.vote === 'bon' && r.note_perf <= t0).sort((a, b) => a.note_perf - b.note_perf)) console.log(' ', fmt(r));
console.log('Part de bon par tiers :', [[0, t0], [t0, t1], [t1, 2]].map(([a, b]) => { const s = R.filter((r) => r.note_perf >= a && r.note_perf < b || (b === 2 && r.note_perf >= a)); return `${s.length} (${fb(s)})`; }).join(' | '));
// desaccords sur 'moyen' tres forts
console.log('Votes MOYEN tres hauts (note >= 0.85) :');
for (const r of R.filter((r) => r.vote === 'moyen' && r.note_perf >= 0.85).sort((a, b) => b.note_perf - a.note_perf)) console.log(' ', fmt(r));

// ---- nul contre le reste : la note composite et l'avance d'equipe aident-elles a ECARTER ?
const aucf = (pos, neg) => { let s = 0; for (const p of pos) for (const n of neg) s += p > n ? 1 : p === n ? 0.5 : 0; return s / (pos.length * neg.length); };
const nulR = R.filter((r) => r.vote === 'nul'), resteR = R.filter((r) => r.vote !== 'nul');
console.log('\nAUC « nul est plus BAS que le reste » (1 - AUC du nul) : note composite', (1 - aucf(nulR.map((r) => r.note_perf), resteR.map((r) => r.note_perf))).toFixed(2),
  '; hors M30 :', (() => { const a = nulR.filter((r) => r.match !== 'M30'), b = resteR.filter((r) => r.match !== 'M30'); return (1 - aucf(a.map((r) => r.note_perf), b.map((r) => r.note_perf))).toFixed(2) + ' (nul ' + a.length + ')'; })());
console.log('AUC « nul a une avance d equipe plus HAUTE » :', aucf(nulR.map((r) => r.equipe_avance_avant), resteR.map((r) => r.equipe_avance_avant)).toFixed(2));
console.log('regle d ecartement : note <= 0.34 :', R.filter((r) => r.note_perf <= 0.34).length, 'votes retires, dont nul', R.filter((r) => r.note_perf <= 0.34 && r.vote === 'nul').length, 'bon', R.filter((r) => r.note_perf <= 0.34 && bon(r)).length);
