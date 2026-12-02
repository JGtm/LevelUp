'use strict';
// Chargement JETABLE de detecteur_v2.js (lecture seule, aucun fichier modifie) : le source est lu, l'appel final a main() est
// retire et le retour de analyser() est elargi (courbe d'engagement, evenements du lobby, changements de meneur) en memoire.
// Rien n'est re-porte : la courbe d'engagement, l'intensite par tranches et la logique de score viennent du detecteur v2.
const fs = require('fs'), path = require('path'), zlib = require('zlib');
const RACINE = path.resolve(__dirname, '../../../..');
const DOS = path.join(RACINE, 'data/cache/replays/halo_infinite');
const ANNEXE = path.join(RACINE, '.ai/annexes_temps_forts');
const num = (x) => String(x == null ? '' : x).replace(/\D/g, '');

function chargerDetecteur(actif) {
  process.env.ACTIF_XUID = actif;
  const src0 = path.join(ANNEXE, 'detecteur_large/detecteur_v2.js');
  let t = fs.readFileSync(src0, 'utf8').replace(/^#!.*\n/, '');
  if (!/\nmain\(\);\s*$/.test(t)) throw new Error('main() final introuvable');
  t = t.replace(/\nmain\(\);\s*$/, '\n');
  if (!t.includes('return { moments, stats,')) throw new Error('retour de analyser introuvable');
  t = t.replace('return { moments, stats,', 'return { cb, evLobby, flips, totaux, equipeActif, moments, stats,');
  t += '\nreturn { analyser, courbe, profilTranches, mediane, cartesParIdCourt, ECHANTILLON_S, FENETRE_ENGAGEMENT_S };';
  const fn = new Function('require', 'process', '__dirname', '__filename', 'module', t);
  return fn(require, process, path.dirname(src0), src0, {});
}
function ids() { return JSON.parse(fs.readFileSync(path.join(ANNEXE, 'detecteur_large/ids.local.json'), 'utf8')); }
function charger(idCourt) { return JSON.parse(zlib.gunzipSync(fs.readFileSync(path.join(DOS, idCourt + '.json.gz')))); }
function trouverActif() {
  const cnt = new Map();
  for (const it of ids()) { const d = charger(it.id_court); for (const x of new Set((d.roster || []).map((r) => num(r.xuid)))) cnt.set(x, (cnt.get(x) || 0) + 1); }
  const top = [...cnt.entries()].sort((a, b) => b[1] - a[1]);
  if (top[0][1] !== ids().length) console.error('attention : aucun xuid commun a tous les matchs', top[0][1]);
  return top[0][0];
}
module.exports = { RACINE, DOS, ANNEXE, num, chargerDetecteur, ids, charger, trouverActif };
