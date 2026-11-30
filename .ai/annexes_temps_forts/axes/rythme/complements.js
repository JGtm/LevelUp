'use strict';
const { M, cand, groupes, actes, med } = require('./analyse');
const mmss = (s) => `${Math.floor(s / 60)}:${String(Math.floor(s % 60)).padStart(2, '0')}`;
const pct = (x) => Math.round(x * 100) + ' %';
function table(nom, pred, ref = cand) {
  const h = ref.filter(pred), c = (v) => h.filter((r) => r.vote === v).length;
  const nb = cand.filter(pred);
  const k = (v) => nb.filter((r) => r.vote === v).length;
  const gr = groupes.filter(pred);
  console.log(`${nom}\tvotes: bon ${k('bon')} moyen ${k('moyen')} nul ${k('nul')} (${nb.length})\tprecision ${nb.length ? pct(k('bon') / nb.length) : '-'}\tgroupes ${gr.length}/${groupes.length} (${(gr.length / M.length).toFixed(1)}/match, ${new Set(gr.map((g) => g.match)).size} matchs)`);
}
console.log('--- seuils ronds');
for (const t of [-0.1, 0, 0.05, 0.1, 0.2]) table(`montee >= ${t}`, (r) => r.f.montee >= t);
for (const t of [0, 0.04, 0.1, 0.2]) table(`paceSaut60 >= ${t}`, (r) => r.f.paceSaut60 >= t);
for (const t of [0.2, 0.37, 0.5]) table(`dens30Saut >= ${t}`, (r) => r.f.dens30Saut >= t);
for (const t of [1.5, 2, 2.5]) table(`pace >= ${t}`, (r) => r.f.pace >= t);
table('paceRang >= 0.9', (r) => r.f.paceRang >= 0.9);
table('paceRang >= 0.75', (r) => r.f.paceRang >= 0.75);
table('paceLoc >= 0.9', (r) => r.f.paceLoc >= 0.9);
table('matchIntense', (r) => r.f.matchIntense === 1);
table('dernieres30', (r) => r.f.dernieres30 === 1);
table('dernieres60', (r) => r.f.dernieres60 === 1);
table('dernieres60 & serre0<=0.10', (r) => r.f.dernieres60 && r.f.serre0 <= 0.10);
table('dernieres60 & serre0<=0.10 & marque', (r) => r.f.dernieres60 && r.f.serre0 <= 0.10 && r.f.marque);
table('dernieres120 & serre0<=0.10', (r) => r.f.dernieres120 && r.f.serre0 <= 0.10);
table('serre0<=0.04', (r) => r.f.serre0 <= 0.04);
table('serre0<=0.10', (r) => r.f.serre0 <= 0.10);
table('tardSerre (>=70% score, ecart<=10%)', (r) => r.f.tardSerre === 1);
table('retournement (egalise/prend avantage)', (r) => r.f.retournement === 1);
table('reponse a une serie adverse', (r) => r.f.reponseALaSerie === 1);
table('serieAdv60rel >= 0.1', (r) => r.f.serieAdv60rel >= 0.1);
table('remontee', (r) => r.f.remontee === 1);
table('enProlongation', (r) => r.f.enProlongation === 1);
table('flipDansFenetre', (r) => r.f.flipDansFenetre === 1);
table('flipsMatch >= 3', (r) => r.f.flipsMatch >= 3);
table('flips120 >= 1', (r) => r.f.flips120 >= 1);
table('mode Assassin', (r) => r.mode === 'Assassin');
console.log('--- controle duree : montee par strate de duree');
const AUC = (p, n) => { let s = 0; for (const a of p) for (const b of n) s += a > b ? 1 : a === b ? 0.5 : 0; return s / (p.length * n.length); };
for (const [nom, f] of [['duree<5.1', (r) => r.f.duree < 5.1], ['duree>=5.1', (r) => r.f.duree >= 5.1]]) {
  const rr = cand.filter(f); const b = rr.filter((r) => r.vote === 'bon'), o = rr.filter((r) => r.vote !== 'bon');
  console.log(nom, 'n', rr.length, 'bon', b.length, 'AUC montee', AUC(b.map((r) => r.f.montee), o.map((r) => r.f.montee)).toFixed(2), 'paceSaut60', AUC(b.map((r) => r.f.paceSaut60), o.map((r) => r.f.paceSaut60)).toFixed(2), 'dens30Saut', AUC(b.map((r) => r.f.dens30Saut), o.map((r) => r.f.dens30Saut)).toFixed(2));
}
const rr = cand.filter((r) => r.f.dFin > 30); const b = rr.filter((r) => r.vote === 'bon'), o = rr.filter((r) => r.vote !== 'bon');
console.log('densApresRel hors 30 dernieres s, AUC (bon plus haut)', AUC(b.map((r) => r.f.densApresRel), o.map((r) => r.f.densApresRel)).toFixed(2));
console.log('--- prolongation et fin chronometree');
for (const m of M.filter((m) => m.limite)) {
  const mk = 'M' + String(m.index).padStart(2, '0');
  const cs = cand.filter((c) => c.match === mk);
  console.log(mk, m.mode, 'prolongation', m.prolongation, 'finReg', m.finReg && mmss(m.finReg), 'fin', mmss(m.tEnd), 'actes marquants', m.actes.filter((a) => a.marque).map((a) => mmss(a.ts) + ' ' + a.avant.join('-') + '>' + a.apres.join('-')).join(' ; ') || '-', '| votes', cs.map((c) => mmss(c.a) + ':' + c.vote).join(' '));
}
console.log('--- repartition des votes par tiers de match');
for (const [lo, hi] of [[0, 1 / 3], [1 / 3, 2 / 3], [2 / 3, 1.01]]) { const rr = cand.filter((r) => r.f.tauxMatch >= lo && r.f.tauxMatch < hi); console.log(lo.toFixed(2), 'n', rr.length, 'bon', rr.filter((r) => r.vote === 'bon').length, 'moyen', rr.filter((r) => r.vote === 'moyen').length, 'nul', rr.filter((r) => r.vote === 'nul').length); }
// frequence des signaux de clutch sur les 30 matchs, au niveau des actes marquants
console.log('--- frequence du clutch sur les 30 matchs (actes marquants de l actif)');
const A = actes; const mt = (p) => new Set(A.filter(p).map((x) => x.match)).size;
const strict = (x, d) => x.f.dFin <= d && x.f.serre0 <= 0.10 && (x.f.retournement || x.f.pointVictoire);
for (const d of [30, 60]) console.log('fenetre', d, 's : actes marquants', A.filter((x) => x.f.dFin <= d).length, 'matchs', mt((x) => x.f.dFin <= d), '| et ecart<=10% :', A.filter((x) => x.f.dFin <= d && x.f.serre0 <= 0.10).length, 'acte(s) dans', mt((x) => x.f.dFin <= d && x.f.serre0 <= 0.10), 'matchs | et gagne/retourne :', A.filter((x) => strict(x, d)).length, 'actes dans', mt((x) => strict(x, d)), 'matchs');
console.log('retournements (egalise/prend avantage) n importe quand :', A.filter((x) => x.f.retournement).length, 'dans', mt((x) => x.f.retournement), 'matchs ; ceux de la 2e moitie', A.filter((x) => x.f.retournement && x.f.tauxMatch >= 0.5).length);
for (const x of A.filter((x) => x.f.retournement)) console.log('  M' + String(x.match).padStart(2, '0'), mmss(x.ts), 'dFin', Math.round(x.f.dFin), 'serre0', x.f.serre0.toFixed(2), x.f.priseAvantage ? 'prise avantage' : 'egalisation');
console.log('matchs finis a +-10 % de l objectif :', M.filter((m) => Math.abs(m.finalMine - m.finalTheirs) / m.objectif <= 0.10).length, 'dont gagnes', M.filter((m) => Math.abs(m.finalMine - m.finalTheirs) / m.objectif <= 0.10 && m.victoire).length);
console.log('matchs de moins de 3 pts d ecart final (Assassin) :', M.filter((m) => m.mode === 'Assassin' && Math.abs(m.finalMine - m.finalTheirs) <= 3).map((m) => 'M' + m.index).join(' '));
console.log('modes :', JSON.stringify(M.reduce((a, m) => (a[m.mode] = (a[m.mode] || 0) + 1, a), {})));
console.log('candidats votes par mode :', JSON.stringify(cand.reduce((a, c) => (a[c.mode] = (a[c.mode] || 0) + 1, a), {})));
