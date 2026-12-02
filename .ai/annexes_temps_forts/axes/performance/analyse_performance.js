'use strict';
// Analyse jetable de l'axe performance et domination. Lecture seule. Sorties : signaux_votes.json, resultats.json.
const fs = require('fs');
const L = require('./lib_perf.js');
const V = require('../../verite_terrain.json');
const C1 = require('../../detecteur_large/candidats.json');
const C2 = require('../../detecteur_large/candidats_v2.json');

const idx = [...Array(30)].map((_, i) => i + 1);
const docs = {}; for (const i of idx) docs[i] = L.charger(i);
const ACTIF = L.trouverActif(Object.values(docs));
const mods = {}; for (const i of idx) mods[i] = L.modele(docs[i], ACTIF);

// ---------- candidats votes ----------
const lignes = [];
for (const v of V.votes) {
  const i = +v.match.slice(1);
  const c = (v.version === 1 ? C1 : C2).matchs.find((m) => m.index === i).candidats.find((k) => k.id === v.candidat);
  const m = mods[i];
  const kills = m.tKillsActif.filter((t) => t >= c.image_debut && t <= c.image_fin);
  const T = kills.length ? kills[kills.length - 1] : c.image_fin;
  const s = m.signaux(c.image_debut, T);
  lignes.push({ match: v.match, version: v.version, vote: v.vote, genre: v.genre || null, debut: v.debut, T_s: +m.sec(T).toFixed(1), nb_frags: kills.length, ...s });
}
if (!process.env.SUB) fs.writeFileSync(__dirname + '/signaux_votes.json', JSON.stringify(lignes, null, 1));
const SUB = process.env.SUB; // 'single' : frags isoles seulement
if (SUB === 'single') { for (let i = lignes.length - 1; i >= 0; i--) if (lignes[i].nb_frags > 1) lignes.splice(i, 1); }

// ---------- population neutre : tous les frags du joueur actif sur 30 matchs ----------
const pop = [];
for (const i of idx) {
  const m = mods[i];
  for (const t of m.tKillsActif) {
    // le moment « type » d'un frag isole : debut = T - 3 s (marge avant du detecteur, PRE_S = 3)
    pop.push({ match: i, t, T_s: m.sec(t), ...m.signaux(t - m.S(3), t) });
  }
}

if (!process.env.SUB) fs.writeFileSync(__dirname + '/population_frags.json', JSON.stringify(pop.map((p) => ({ ...p, match: 'M' + String(p.match).padStart(2, '0') })), null, 0));
// ---------- statistiques ----------
const ok = (x) => x != null && isFinite(x);
const med = (a) => { a = a.filter(ok).sort((p, q) => p - q); if (!a.length) return null; const k = a.length >> 1; return a.length % 2 ? a[k] : (a[k - 1] + a[k]) / 2; };
function auc(pos, neg) { // P(pos > neg) + 0.5 P(egal)
  pos = pos.filter(ok); neg = neg.filter(ok);
  if (!pos.length || !neg.length) return null;
  let s = 0; for (const p of pos) for (const n of neg) s += p > n ? 1 : p === n ? 0.5 : 0; return s / (pos.length * neg.length);
}
function aucBoot(rows, key, posF, negF, B = 400) { // bootstrap par match (12 grappes)
  const par = {}; for (const r of rows) (par[r.match] = par[r.match] || []).push(r);
  const ks = Object.keys(par); const res = [];
  let seed = 12345; const rnd = () => (seed = (seed * 1664525 + 1013904223) % 4294967296) / 4294967296;
  for (let b = 0; b < B; b++) {
    const rs = []; for (let j = 0; j < ks.length; j++) rs.push(...par[ks[(rnd() * ks.length) | 0]]);
    const a = auc(rs.filter(posF).map((r) => r[key]), rs.filter(negF).map((r) => r[key])); if (a != null) res.push(a);
  }
  res.sort((x, y) => x - y); return res.length ? [res[Math.floor(res.length * 0.05)], res[Math.floor(res.length * 0.95)]] : null;
}
function meilleurSeuil(rows, key, posF, negF, dir) {
  const vals = [...new Set(rows.map((r) => r[key]).filter(ok))].sort((a, b) => a - b);
  const P = rows.filter(posF).filter((r) => ok(r[key])), N = rows.filter(negF).filter((r) => ok(r[key]));
  let best = null;
  for (const th of vals) {
    const f = (r) => (dir > 0 ? r[key] >= th : r[key] <= th);
    const tpr = P.filter(f).length / P.length, fpr = N.filter(f).length / N.length;
    const J = tpr - fpr;
    const feu = P.filter(f).length + N.filter(f).length;
    if (feu >= 8 && (!best || J > best.J)) best = { th, tpr, fpr, J, precision: P.filter(f).length / feu, feu };
  }
  return best;
}
const SIGNAUX = ['fda_avant', 'fda_a_T', 'fda_ecart_meilleur_avant', 'fda_rang_avant', 'fda_rang_equipe_avant', 'fda_var30_incl', 'fda_var60_incl', 'fda_var60_avant', 'fda_var120_avant',
  'equipe_avance_avant', 'equipe_avance_part_avant', 'equipe_avance_a_T', 'equipe_var60_avant', 'equipe_var60_incl', 'part_equipe_60',
  'kpm60_avant_ratio', 'kpm60_incl_ratio', 'dpm60_avant_ratio', 'dpm60_incl_ratio', 'spm60_avant_ratio', 'spm60_incl_ratio', 'degats_30_incl', 'degats_10_incl', 'degats_20_incl', 'degats_30_ratio', 'degats_30_avant', 'morts_120_avant', 'avancement',
  'vie_age_s', 'vie_age_ratio', 'vie_frags_avant', 'arme_puissante_vie', 'arme_puissante_tenue', 'arme_puissante_tenue_s', 'arme_puissante_90s',
  'objectif_part_60', 'objectif_part_avant_60', 'nb_frags'];
const bon = (r) => r.vote === 'bon', pasBon = (r) => r.vote !== 'bon', moy = (r) => r.vote === 'moyen', nul = (r) => r.vote === 'nul';
const res = { n: { bon: lignes.filter(bon).length, moyen: lignes.filter(moy).length, nul: lignes.filter(nul).length }, signaux: {} };
for (const k of SIGNAUX) {
  const a = auc(lignes.filter(bon).map((r) => r[k]), lignes.filter(pasBon).map((r) => r[k]));
  const dir = a == null ? 1 : a >= 0.5 ? 1 : -1;
  const th = meilleurSeuil(lignes, k, bon, pasBon, dir);
  const ci = aucBoot(lignes, k, bon, pasBon);
  const popVals = pop.map((r) => r[k]).filter(ok);
  let tir = null;
  if (th) {
    const f = (r) => ok(r[k]) && (dir > 0 ? r[k] >= th.th : r[k] <= th.th);
    const feu = pop.filter(f); const parMatch = [];
    for (const i of idx) { // instants distincts : tirs a plus de 10 s l'un de l'autre
      const ts = feu.filter((r) => r.match === i).map((r) => r.T_s).sort((x, y) => x - y); let n = 0, last = -1e9;
      for (const t of ts) if (t - last > 10) { n++; last = t; } parMatch.push(n);
    }
    tir = { part_des_frags: feu.length / pop.length, moments_par_match: parMatch.reduce((x, y) => x + y, 0) / idx.length, matchs_avec_au_moins_1: parMatch.filter((x) => x > 0).length };
  }
  res.signaux[k] = {
    mediane: { bon: med(lignes.filter(bon).map((r) => r[k])), moyen: med(lignes.filter(moy).map((r) => r[k])), nul: med(lignes.filter(nul).map((r) => r[k])) },
    n_valeurs: lignes.filter((r) => ok(r[k])).length,
    auc_bon_contre_reste: a, auc_ic90_matchs: ci, auc_bon_contre_moyen: auc(lignes.filter(bon).map((r) => r[k]), lignes.filter(moy).map((r) => r[k])),
    sens: dir > 0 ? '>=' : '<=', seuil: th, population_mediane: med(popVals), tir_sur_30_matchs: tir,
  };
}
res.pop = { frags: pop.length, matchs: idx.length };
fs.writeFileSync(__dirname + (SUB ? '/resultats_' + SUB + '.json' : '/resultats.json'), JSON.stringify(res, null, 1));
const f = (x, d = 2) => (x == null ? '  -  ' : (typeof x === 'number' ? x.toFixed(d) : String(x)));
console.log('n', JSON.stringify(res.n), 'pop frags', pop.length);
console.log('signal'.padEnd(26), 'nVal', 'med bon/moy/nul'.padEnd(22), 'AUC  [ic90]', 'AUCvsMoy', 'seuil  tpr  fpr  prec feu | tir:%frags mom/match matchs');
for (const k of SIGNAUX) {
  const r = res.signaux[k], t = r.seuil, u = r.tir_sur_30_matchs;
  console.log(k.padEnd(26), String(r.n_valeurs).padStart(3), `${f(r.mediane.bon)}/${f(r.mediane.moyen)}/${f(r.mediane.nul)}`.padEnd(22), f(r.auc_bon_contre_reste), r.auc_ic90_matchs ? `[${f(r.auc_ic90_matchs[0])},${f(r.auc_ic90_matchs[1])}]` : '', f(r.auc_bon_contre_moyen),
    t ? `${r.sens}${f(t.th)} ${f(t.tpr)} ${f(t.fpr)} ${f(t.precision)} ${t.feu}` : '-', u ? `| ${f(u.part_des_frags)} ${f(u.moments_par_match)} ${u.matchs_avec_au_moins_1}` : '');
}
