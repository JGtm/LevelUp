'use strict';
const fs = require('fs'), path = require('path');
const { cand, groupes, actes, med, M } = require('./analyse');
const CLASSES = ['bon', 'moyen', 'nul'];
const FEATS = ['dFin', 'dernieres30', 'dernieres60', 'dernieres120', 'tauxMatch',
  'serre0', 'serre1', 'serreFinal', 'gainAdv', 'marque', 'pointVictoire', 'retournement', 'priseAvantage', 'egalisation',
  'serieAdv30', 'serieAdv60', 'reponseALaSerie', 'deficitMax', 'remontee', 'flips120', 'flipsMatch', 'flipDansFenetre',
  'pace', 'paceLoc', 'paceRang', 'paceSaut60', 'paceVsMoyenne', 'tranche', 'intensiteMatch', 'matchIntense',
  'clutch30', 'clutch60', 'finSerreMarque', 'densAvant30', 'densAvant30Rel', 'montee', 'densApres', 'densApresRel', 'dens30', 'dens30Rel', 'dens30Saut', 'duree', 'gainAdvParS', 'avanceeScore', 'tardSerre', 'tardSerreMarque'];
function auc(pos, neg) { if (!pos.length || !neg.length) return null; let s = 0; for (const p of pos) for (const n of neg) s += p > n ? 1 : p === n ? 0.5 : 0; return s / (pos.length * neg.length); }
function aucParMatch(rows, feat) { // AUC intra-match : paires (bon, non bon) du meme match seulement
  let s = 0, n = 0;
  const ms = [...new Set(rows.map((r) => r.match))];
  for (const mm of ms) { const rr = rows.filter((r) => r.match === mm); for (const p of rr.filter((r) => r.vote === 'bon')) for (const q of rr.filter((r) => r.vote !== 'bon')) { s += p.f[feat] > q.f[feat] ? 1 : p.f[feat] === q.f[feat] ? 0.5 : 0; n++; } }
  return n ? { auc: s / n, paires: n } : null;
}
let graine = 12345; const rnd = () => { graine = (graine * 1664525 + 1013904223) % 4294967296; return graine / 4294967296; };
function ic(rows, feat, B = 1000) { // IC 95 % bootstrap de l'AUC bon vs reste
  const v = []; for (let b = 0; b < B; b++) { const rs = rows.map(() => rows[Math.floor(rnd() * rows.length)]); const a = auc(rs.filter((r) => r.vote === 'bon').map((r) => r.f[feat]), rs.filter((r) => r.vote !== 'bon').map((r) => r.f[feat])); if (a != null) v.push(a); }
  v.sort((a, b) => a - b); return [v[Math.floor(0.025 * v.length)], v[Math.floor(0.975 * v.length)]];
}
const isBin = (vals) => vals.every((v) => v === 0 || v === 1);
function meilleurSeuil(rows, feat, binaire) {
  const pos = rows.filter((r) => r.vote === 'bon'), neg = rows.filter((r) => r.vote !== 'bon');
  const vals = binaire ? [1] : [...new Set(rows.map((r) => r.f[feat]))].filter((v) => v != null).sort((a, b) => a - b);
  let best = null;
  for (const dir of binaire ? ['>='] : ['>=', '<=']) for (const t of vals) {
    const hit = (r) => (dir === '>=' ? r.f[feat] >= t : r.f[feat] <= t);
    const tp = pos.filter(hit).length, fp = neg.filter(hit).length;
    if (tp + fp < 5 || tp + fp > rows.length - 5) continue;
    const J = tp / pos.length - fp / neg.length;
    if (!best || J > best.J) best = { dir, t, tp, fp, n: tp + fp, J, precision: tp / (tp + fp), rappel: tp / pos.length, tauxFaux: fp / neg.length, hit };
  }
  return best;
}
const r2 = (x) => (x == null ? null : Math.round(x * 100) / 100);
const res = [];
for (const feat of FEATS) {
  const o = { feat }; const vals = cand.map((r) => r.f[feat]); o.binaire = isBin(vals);
  for (const c of CLASSES) o['med_' + c] = r2(med(cand.filter((r) => r.vote === c).map((r) => r.f[feat])));
  if (o.binaire) for (const c of CLASSES) { const rr = cand.filter((r) => r.vote === c); o['n_' + c] = rr.filter((r) => r.f[feat] === 1).length; }
  const pos = cand.filter((r) => r.vote === 'bon').map((r) => r.f[feat]);
  o.auc = r2(auc(pos, cand.filter((r) => r.vote !== 'bon').map((r) => r.f[feat])));
  const c95 = ic(cand, feat); o.auc_ic = [r2(c95[0]), r2(c95[1])];
  o.auc_nul = r2(auc(pos, cand.filter((r) => r.vote === 'nul').map((r) => r.f[feat])));
  o.auc_v1 = r2(auc(cand.filter((r) => r.version === 1 && r.vote === 'bon').map((r) => r.f[feat]), cand.filter((r) => r.version === 1 && r.vote !== 'bon').map((r) => r.f[feat])));
  o.auc_v2 = r2(auc(cand.filter((r) => r.version === 2 && r.vote === 'bon').map((r) => r.f[feat]), cand.filter((r) => r.version === 2 && r.vote !== 'bon').map((r) => r.f[feat])));
  const im = aucParMatch(cand, feat); o.auc_intra = im && r2(im.auc); o.paires = im && im.paires;
  const b = meilleurSeuil(cand, feat, o.binaire);
  if (b) {
    o.seuil = `${b.dir} ${r2(b.t)}`; o.tp = b.tp; o.fp = b.fp; o.n = b.n; o.precision = r2(b.precision); o.rappel = r2(b.rappel); o.taux_faux = r2(b.tauxFaux); o.J = r2(b.J);
    const f = (r) => b.hit(r);
    const nb = (c) => cand.filter((r) => r.vote === c && f(r)).length;
    o.hit = { bon: nb('bon'), moyen: nb('moyen'), nul: nb('nul') };
    o.groupes_part = r2(groupes.filter(f).length / groupes.length); o.matchs = new Set(groupes.filter(f).map((r) => r.match)).size; o.par_match = r2(groupes.filter(f).length / M.length);
  }
  res.push(o);
}
fs.writeFileSync(path.join(__dirname, 'sortie/separation.json'), JSON.stringify(res, null, 1));
const cols = ['feat', 'med_bon', 'med_moyen', 'med_nul', 'n_bon', 'n_moyen', 'n_nul', 'auc', 'auc_ic', 'auc_nul', 'auc_v1', 'auc_v2', 'auc_intra', 'seuil', 'tp', 'fp', 'precision', 'rappel', 'taux_faux', 'J', 'groupes_part', 'matchs'];
console.log(cols.join('\t'));
for (const o of res) console.log(cols.map((c) => (o[c] == null ? '' : Array.isArray(o[c]) ? o[c].join('..') : o[c])).join('\t'));
console.log('classes', CLASSES.map((c) => c + '=' + cand.filter((r) => r.vote === c).length).join(' '), 'base bon', r2(cand.filter((r) => r.vote === 'bon').length / cand.length));
