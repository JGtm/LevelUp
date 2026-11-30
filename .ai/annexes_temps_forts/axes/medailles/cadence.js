'use strict';
const A = require('./analyse.js'); const EV = A.EV; const T = (n) => (A.meta.get(n) || {}).type;
const REAC = new Set(['Back Smack', 'Reversal', 'From the Grave', 'Off the Rack']);
const CUMUL = new Set(['Gunslinger', 'Marksman', 'Rifleman', 'Warrior', 'Boxer', 'Killing Spree', 'Killjoy', 'Steaktacular']);
const PREC_MED = new Set(['Snipe', 'No Scope', 'Counter-snipe', 'Perfect', 'Sharpshooter']);
const defs = {
  'medaille style/skill (hors 4 reactions)': { m: (m) => ['style', 'skill'].includes(T(m.n)) && !REAC.has(m.n) },
  'medaille style/skill (toutes)': { m: (m) => ['style', 'skill'].includes(T(m.n)) },
  'medaille precision (Snipe/NoScope/Counter-snipe/Perfect/Sharpshooter)': { m: (m) => PREC_MED.has(m.n) },
  'medaille Double Kill': { m: (m) => m.n === 'Double Kill' },
  'medaille Stopped Short / Tag & Bag / Yard Sale': { m: (m) => ['Stopped Short', 'Tag & Bag', 'Yard Sale'].includes(m.n) },
  'medaille cumul/reaction (a ne pas promouvoir)': { m: (m) => CUMUL.has(m.n) || REAC.has(m.n) },
  'medaille rare perso (<5% des matchs de l actif)': { m: (m) => A.pFreq(m.n) < 0.05 },
  'medaille rare globale (<3%)': { m: (m) => A.gFreq(m.n) < 0.03 },
  'frag >= 30 m': { k: (k) => k.dist != null && k.dist >= 30 },
  'frag >= 50 m': { k: (k) => k.dist != null && k.dist >= 50 },
  'frag >= 75 m': { k: (k) => k.dist != null && k.dist >= 75 },
  'frag sniper (S7 / fusil electrique)': { k: (k) => A.PRECISION.has(k.w) },
  'frag arme de pouvoir': { k: (k) => A.POUVOIR.has(k.w) },
  'frag avec equipement actif (3 s)': { k: (k) => k.eq.fam || k.eq.grappin || k.eq.poussee },
  'frag depuis un vehicule': { k: (k) => !!k.veh },
  'destruction de vehicule': { d: () => true },
};
const keys = Object.keys(EV);
console.log('regle | actif : total sur 30 matchs, par match (moy) | tous joueurs : total, par match');
for (const [nom, f] of Object.entries(defs)) {
  let ta = 0, tt = 0;
  for (const k of keys) {
    const E = EV[k];
    const lst = f.m ? E.medailles.filter(f.m) : f.k ? E.kills.filter(f.k) : E.destr.filter(f.d);
    tt += lst.length; ta += lst.filter((x) => x.p === 'A').length;
  }
  console.log(nom.padEnd(70), String(ta).padStart(4), (ta / keys.length).toFixed(2), '|', String(tt).padStart(4), (tt / keys.length).toFixed(2));
}
let ka = 0, kt = 0, kl = 0, kn = 0; for (const k of keys) { for (const x of EV[k].kills) { kt++; if (x.p === 'A') ka++; if (x.dist != null) kl++; if (x.w) kn++; } }
console.log('frags', ka, kt, 'avec distance', kl, 'avec arme', kn);
const fams = {}; for (const k of keys) for (const x of EV[k].kills) for (const f of x.eq.fam || []) fams[f] = (fams[f] || 0) + 1; console.log('familles equipement', JSON.stringify(fams));
const g = EV; let gr = 0, po = 0; for (const k of keys) for (const x of g[k].kills) { if (x.eq.grappin) gr++; if (x.eq.poussee) po++; } console.log('frags grappin', gr, 'poussee', po);
let vk = 0; for (const k of keys) for (const x of g[k].kills) if (x.veh) vk++; console.log('frags vehicule', vk);
