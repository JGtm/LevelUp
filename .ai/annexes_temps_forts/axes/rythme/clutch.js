'use strict';
const { M, cand, actes, sec } = require('./analyse');
const mmss = (s) => `${Math.floor(s / 60)}:${String(Math.floor(s % 60)).padStart(2, '0')}`;
const rows = [];
for (const m of M) for (const x of m.actes) {
  if (!x.marque) continue;
  const dFin = m.tEnd - x.ts; if (dFin > 120) continue;
  const obj = m.objectif;
  const serreAvant = Math.abs(x.avant[0] - x.avant[1]) / obj;
  const v = cand.filter((c) => c.match === 'M' + String(m.index).padStart(2, '0') && x.ts >= c.a - 0.2 && x.ts <= c.b + 0.2).map((c) => c.vote);
  rows.push({ M: 'M' + String(m.index).padStart(2, '0'), mode: m.mode, inst: mmss(x.ts), dFin: Math.round(dFin), avant: x.avant.join('-'), apres: x.apres.join('-'), serre: Math.round(serreAvant * 100) / 100,
    vic: m.victoire ? 'V' : 'D', typeAct: x.kind, votes: v.join('/') || '-', win: m.victoire && x.apres[0] > x.apres[1] && x.apres[0] === m.finalMine && x.ts >= m.actes.filter((y) => y.marque).reduce((a, y) => Math.max(a, y.ts), 0) - 0.1 ? 'pt_vict' : '' });
}
console.log(rows.length);
for (const r of rows.sort((a, b) => a.dFin - b.dFin)) console.log(Object.values(r).join('\t'));
