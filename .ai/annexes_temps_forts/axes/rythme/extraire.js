'use strict';
// Etape 1 : par match, calcule les series et contextes necessaires, ecrit sortie/matchs.json (aucun id, aucun xuid).
const fs = require('fs'), path = require('path');
const L = require('./lib');
const actif = L.trouverActif();
const D = L.chargerDetecteur(actif);
const cartes = D.cartesParIdCourt();
const out = [];
for (const it of L.ids()) {
  const d = L.charger(it.id_court);
  const r = D.analyser(d, it.id_court, cartes);
  if (!r || r.ecart) { console.error('ecarte', it.index); continue; }
  const sec = (f) => r.msJeu(f) / 1000;
  const fi = r.fi;
  // fin du match : dernier echantillon d'horloge ou dernier point de score
  const rc = (d.roundClock || []).slice().sort((a, b) => a.t - b.t);
  const lastScoreT = Math.max(...r.totaux.map((x) => (x.total.length ? x.total[x.total.length - 1].t : 0)));
  const lastRC = rc.length ? rc[rc.length - 1].t : 0;
  const tEnd = Math.max(sec(lastRC), sec(lastScoreT));
  const limite = r.limiteS > 0 ? r.limiteS : null;
  let objectif = r.objectif;
  if (!objectif) { const f = r.monEtAutre(1e9); objectif = Math.max(f.mine, f.theirs); }
  // actes de l'actif qui marquent pour son equipe
  const actes = [];
  for (const m of r.moments) for (const a of m.actes) {
    if (!(a.genre === 'kill' || a.nom === 'capture_de_drapeau')) continue;
    const av = r.monEtAutre(a.t - 1), ap = r.monEtAutre(a.t + r.S(0.5));
    actes.push({ t: a.t, ts: sec(a.t), kind: a.genre === 'kill' ? 'frag' : 'capture', marque: ap.mine > av.mine && !(r.mode === 'Bases' && a.genre === 'kill'), avant: [av.mine, av.theirs], apres: [ap.mine, ap.theirs] });
  }
  actes.sort((a, b) => a.t - b.t);
  const f = r.monEtAutre(1e9);
  const flips = r.flips.map((x) => ({ ts: sec(x.t), t: x.t, pourActif: x.equipe === r.equipeActif }));
  // temps de la limite d'horloge : debut de la prolongation = instant ou l'horloge atteint 0 (modes a limite)
  const finReg = limite ? (() => { const z = rc.find((x) => x.limit > 0 && x.left <= 0.5); return z ? sec(z.t) : null; })() : null;
  const evl = r.evLobby.map((e) => [Math.round(e.ms / 100) / 10, e.w]);
  out.push({ evl,
    index: it.index, mode: r.mode, objectif, victoire: r.victoire, finalMine: f.mine, finalTheirs: f.theirs, tEnd, limite, finReg,
    prolongation: limite && tEnd > limite + 5, nFlips: r.nFlips, intensiteMatch: r.intensiteMatch, nJoueurs: r.nJoueurs, maxPace: r.maxPace,
    fi, cb: r.cb.map((p) => p.pace), profil: r.profil.norm, dureeMs: r.dureeMs, nGroupes: r.moments.length, nActes: actes.length,
    flips, actes,
    // groupes : fenetre de moment comme les candidats (3 s avant, 2 s apres), pour mesurer la frequence de chaque signal
    groupes: r.moments.map((m) => ({ t0: m.t0, t1: m.t1, nKills: m.nKills, iLoc: m.iLoc })),
    // series de score (par 1 s) pour calculer les ecarts sans relire les artefacts
    score: (() => { const n = Math.ceil(tEnd) + 2; const s = []; for (let i = 0; i <= n; i++) { const fr = Math.round(((i * 1000) - (r.msJeu(0))) / fi); const v = r.monEtAutre(fr); s.push([v.mine, v.theirs]); } return s; })(),
    ms0: r.msJeu(0),
  });
}
fs.mkdirSync(path.join(__dirname, 'sortie'), { recursive: true });
fs.writeFileSync(path.join(__dirname, 'sortie/matchs.json'), JSON.stringify(out));
console.log(out.length, 'matchs ; actif trouve (non ecrit)');
for (const m of out) console.log(m.index, m.mode, 'cible', m.objectif, 'fin', Math.round(m.tEnd), 'limite', m.limite && Math.round(m.limite), 'finReg', m.finReg && Math.round(m.finReg), 'prol', m.prolongation, 'final', m.finalMine + '-' + m.finalTheirs, m.victoire ? 'V' : 'D', 'flips', m.nFlips, 'actes', m.nActes, 'groupes', m.nGroupes);
