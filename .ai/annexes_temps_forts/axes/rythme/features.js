'use strict';
// Signaux de l'axe rythme / engagement / intensite / clutch, calcules sur une fenetre [a,b] (secondes d'horloge du match).
const clamp = (x, lo, hi) => Math.max(lo, Math.min(hi, x));
function scoreA(m, s) { const i = clamp(Math.floor(s), 0, m.score.length - 1); return m.score[i]; }
function featFenetre(m, a, b, medIntMatch) {
  const f = {};
  const tmid = (a + b) / 2;
  const obj = m.objectif || 1;
  // --- position dans le match
  f.dFin = Math.max(0, m.tEnd - b);
  f.dernieres30 = f.dFin <= 30 ? 1 : 0;
  f.dernieres60 = f.dFin <= 60 ? 1 : 0;
  f.dernieres120 = f.dFin <= 120 ? 1 : 0;
  f.restant = m.limite && !m.prolongation && m.finReg ? Math.max(0, m.finReg - b) : (m.limite ? 0 : null); // horloge de limite
  f.derniereMinuteHorloge = (m.limite && m.finReg && b >= m.finReg - 60) ? 1 : 0;
  f.enProlongation = (m.prolongation && m.finReg && a >= m.finReg - 1) ? 1 : 0;
  f.tauxMatch = tmid / m.tEnd;
  // --- score
  const s0 = scoreA(m, a - 1), s1 = scoreA(m, b + 0.5);
  f.marge0 = s0[0] - s0[1];
  f.serre0 = Math.abs(f.marge0) / obj;          // ecart relatif a l'objectif au debut de la fenetre
  f.serre1 = Math.abs(s1[0] - s1[1]) / obj;
  f.serreFinal = Math.abs(m.finalMine - m.finalTheirs) / obj;
  f.gain = s1[0] - s0[0];
  f.gainAdv = s1[1] - s0[1];
  // --- actes de l'actif qui marquent dans la fenetre
  const act = m.actes.filter((x) => x.marque && x.ts >= a - 0.1 && x.ts <= b + 0.1);
  f.marque = act.length ? 1 : 0;
  const lastScoreTs = Math.max(0, ...m.actes.filter((x) => x.marque).map((x) => x.ts));
  f.pointVictoire = act.some((x) => m.victoire && x.apres[0] > x.apres[1] && (x.apres[0] >= m.objectif || (x.ts >= lastScoreTs - 0.1 && m.finalMine === x.apres[0]))) ? 1 : 0;
  f.priseAvantage = act.some((x) => x.avant[0] <= x.avant[1] && x.apres[0] > x.apres[1]) ? 1 : 0;
  f.egalisation = act.some((x) => x.avant[0] < x.avant[1] && x.apres[0] === x.apres[1]) ? 1 : 0;
  f.retournement = (f.priseAvantage || f.egalisation) ? 1 : 0;
  // --- momentum : serie adverse avant la fenetre
  const r30 = [scoreA(m, a - 1), scoreA(m, a - 31)], r60 = [scoreA(m, a - 1), scoreA(m, a - 61)];
  f.serieAdv30 = ((r30[0][1] - r30[1][1]) - (r30[0][0] - r30[1][0]));  // points adverses moins points de l'equipe sur 30 s
  f.serieAdv60 = ((r60[0][1] - r60[1][1]) - (r60[0][0] - r60[1][0]));
  f.serieAdv60rel = f.serieAdv60 / obj;
  f.reponseALaSerie = (f.marque && f.serieAdv60 >= Math.max(2, 0.06 * obj)) ? 1 : 0;
  // --- avantage / deficit
  let defMax = 0; for (let s = 0; s <= Math.floor(a); s++) { const v = scoreA(m, s); defMax = Math.max(defMax, v[1] - v[0]); }
  f.deficitMax = defMax / obj;
  f.remontee = (defMax / obj >= 0.10 && (s1[0] - s1[1]) >= 0) ? 1 : 0;
  f.remonteeProche = (defMax / obj >= 0.10 && (s1[0] - s1[1]) >= 0 && f.serre1 <= 0.10) ? 1 : 0;
  f.flips120 = m.flips.filter((x) => x.ts >= b - 120 && x.ts <= b + 1).length;
  f.flipsMatch = m.nFlips;
  f.flipDansFenetre = m.flips.some((x) => x.ts >= a - 0.5 && x.ts <= b + 1) ? 1 : 0;
  // --- engagement (courbe LevelUp, fenetre 90 s centree, pas de 10 s)
  const cb = m.cb, n = cb.length;
  const idx = (s) => clamp(Math.round(s / 10), 0, n - 1);
  const p = cb[idx(tmid)], pPrev = cb[idx(tmid - 60)], pMax = m.maxPace || 1;
  const mean = cb.reduce((x, y) => x + y, 0) / n;
  f.pace = p;
  f.paceLoc = p / pMax;                                   // intensite locale (valeur / maximum du match)
  f.paceRang = cb.filter((v) => v <= p).length / n;       // rang dans le match (0..1)
  f.paceSaut60 = (p - pPrev) / pMax;                      // saut face a la minute precedente
  f.paceVsMoyenne = mean ? p / mean : 0;
  // --- densite d'evenements autour du moment (meme poids que la courbe d'engagement, fenetre courte)
  const dens = (c, demi) => m.evl.reduce((x, e) => x + (e[0] >= c - demi && e[0] <= c + demi ? e[1] : 0), 0) / m.nJoueurs / ((2 * demi) / 60);
  f.dens30 = dens(tmid, 15);
  f.dens30Rel = mean ? f.dens30 / mean : 0;
  f.dens30Saut = pMax ? (f.dens30 - dens(tmid - 60, 15)) / pMax : 0;
  const densI = (t0, t1) => m.evl.reduce((x, e) => x + (e[0] >= t0 && e[0] < t1 ? e[1] : 0), 0) / m.nJoueurs / ((t1 - t0) / 60);
  f.densAvant30 = densI(a - 30, a);                       // action du lobby dans les 30 s AVANT le moment (hors moment)
  f.densAvant30Rel = mean ? f.densAvant30 / mean : 0;
  f.montee = pMax ? (densI(a - 30, a) - densI(a - 90, a - 30)) / pMax : 0;   // montee d'action avant le moment
  f.densApres = densI(b, b + 30); f.densApresRel = mean ? f.densApres / mean : 0;
  f.duree = b - a;
  f.gainAdvParS = f.gainAdv / Math.max(1, f.duree);
  const prog = Math.max(s0[0], s0[1]) / obj;
  f.avanceeScore = prog;
  f.tardSerre = (prog >= 0.7 && f.serre0 <= 0.10) ? 1 : 0;
  f.tardSerreMarque = (f.tardSerre && f.marque) ? 1 : 0;
  // --- intensite par tranches (10 tranches relatives a la duree, normalisee)
  const tr = clamp(Math.floor(10 * tmid * 1000 / m.dureeMs), 0, 9);
  f.tranche = m.profil[tr];
  f.intensiteMatch = m.intensiteMatch;
  f.matchIntense = m.intensiteMatch >= medIntMatch ? 1 : 0;
  // --- clutch (definition du user), variantes
  const serreAct = Math.min(f.serre0, f.serre1);
  f.clutch30 = (f.dernieres30 && f.marque && f.serre0 <= 0.10 && (f.pointVictoire || f.retournement)) ? 1 : 0;
  f.clutch60 = (f.dernieres60 && f.marque && f.serre0 <= 0.10 && (f.pointVictoire || f.retournement)) ? 1 : 0;
  f.clutch60large = (f.dernieres60 && f.marque && f.serre0 <= 0.20) ? 1 : 0;
  f.clutch30sansCondition = (f.dernieres30 && f.marque && (f.pointVictoire || f.retournement)) ? 1 : 0;
  f.finSerreMarque = (f.dernieres60 && f.marque && f.serre0 <= 0.10) ? 1 : 0;
  return f;
}
module.exports = { featFenetre, scoreA, clamp };
