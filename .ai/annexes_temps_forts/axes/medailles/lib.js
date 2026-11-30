'use strict';
// Utilitaires communs, jetables. Aucune ecriture hors de ce dossier. Aucun gamertag/xuid en sortie.
const fs = require('fs'), zlib = require('zlib'), path = require('path');
const RACINE = path.resolve(__dirname, '../../../..');
const ARTEFACTS = path.join(RACINE, 'data/cache/replays/halo_infinite');
const num = (x) => String(x == null ? '' : x).replace(/\D/g, '');
const arr = (x) => (Array.isArray(x) ? x : []);
function dernierAvant(a, t, cle = 't') { let lo = 0, hi = a.length - 1, res = -1; while (lo <= hi) { const m = (lo + hi) >> 1; if (a[m][cle] <= t) { res = m; lo = m + 1; } else hi = m - 1; } return res; }
function charger(id) { return JSON.parse(zlib.gunzipSync(fs.readFileSync(path.join(ARTEFACTS, id + '.json.gz')))); }
function nomArme(d, w) {
  if (!w) return null; const L = d.weaponLabels || {};
  const e = L[w] || L[String(w).slice(0, 10)] || L[String(w).slice(0, 10).toUpperCase()];
  return e ? (e.en || e.fr) : 'inconnue:' + String(w).slice(0, 10);
}
// arme d'une elimination : dernier tir de l'auteur sur la victime dans les 2 s (damage, puis hits)
function armeDe(d, ctx, K, V, t) {
  if (!V) return null;
  const fi = d.frameIntervalMs || 33, F = Math.round(2000 / fi);
  const sK = ctx.slotsDe.get(K) || new Set(), sV = ctx.slotsDe.get(V) || new Set();
  for (let i = dernierAvant(ctx.degats, t); i >= 0 && t - ctx.degats[i].t <= F; i--) {
    const g = ctx.degats[i]; if (sK.has(g.by) && sV.has(g.slot) && g.w) return nomArme(d, g.w);
  }
  for (let i = dernierAvant(ctx.coups, t); i >= 0 && t - ctx.coups[i].t <= F; i--) {
    const h = ctx.coups[i]; if (num(h.shooter) === K && num(h.victim) === V && h.w) return nomArme(d, h.w);
  }
  return null;
}
function contexte(d) {
  const slotsDe = new Map();
  for (const t of arr(d.tracks)) { const x = num(t.xuid); if (!slotsDe.has(x)) slotsDe.set(x, new Set()); slotsDe.get(x).add(t.slot); }
  return { slotsDe, degats: arr(d.damage).slice().sort((a, b) => a.t - b.t), coups: arr(d.hits).slice().sort((a, b) => a.t - b.t) };
}
module.exports = { fs, zlib, path, RACINE, ARTEFACTS, num, arr, dernierAvant, charger, nomArme, armeDe, contexte };
