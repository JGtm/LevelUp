'use strict';
// Agregats du parc (1 artefact a la fois) : medailles et armes, joueur actif et tous joueurs.
const L = require('./lib.js'); const { fs, path, num, arr } = L;
const ACTIF = process.env.ACTIF_XUID;
const out = { matchs: 0, matchsActif: 0, medAll: {}, medActif: {}, medAllJoueurMatchs: 0, armeAll: {}, armeActif: {}, killsAll: 0, killsActif: 0, medAllCount: {}, medActifCount: {}, medActifParMatch: [] };
const inc = (o, k, n = 1) => { o[k] = (o[k] || 0) + n; };
const fichiers = fs.readdirSync(L.ARTEFACTS).filter((f) => f.endsWith('.json.gz'));
let i = 0;
for (const f of fichiers) {
  let d;
  try { d = L.charger(f.replace('.json.gz', '')); } catch (e) { continue; }
  out.matchs++;
  const roster = arr(d.roster);
  const actifPresent = roster.some((r) => num(r.xuid) === ACTIF);
  if (actifPresent) out.matchsActif++;
  // medailles : par (joueur,match) -> set de noms
  const par = new Map();
  for (const m of arr(d.medals)) { const x = num(m.xuid); if (!x) continue; if (!par.has(x)) par.set(x, new Map()); const mm = par.get(x); mm.set(m.name, (mm.get(m.name) || 0) + 1); }
  out.medAllJoueurMatchs += roster.length;
  for (const [x, mm] of par) for (const [n, c] of mm) { inc(out.medAll, n); inc(out.medAllCount, n, c); if (x === ACTIF) { inc(out.medActif, n); inc(out.medActifCount, n, c); } }
  // armes
  const ctx = L.contexte(d);
  for (const e of arr(d.eliminations)) {
    const K = num(e.xuid), V = e.victim ? num(e.victim) : null; if (!K || !V || K === V) continue;
    const a = L.armeDe(d, ctx, K, V, e.t) || '(non lue)';
    inc(out.armeAll, a); out.killsAll++;
    if (K === ACTIF) { inc(out.armeActif, a); out.killsActif++; }
  }
  if (++i % 100 === 0) { console.error(i, '/', fichiers.length); }
  d = null; if (global.gc) global.gc();
}
fs.writeFileSync(path.join(__dirname, 'parc.json'), JSON.stringify(out, null, 1));
console.log('ok', out.matchs, out.matchsActif);
