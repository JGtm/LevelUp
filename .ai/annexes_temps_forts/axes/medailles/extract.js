'use strict';
// Evenements d'armes, de medailles, d'equipement et de vehicules des 30 matchs (lecture seule), etiquetes anonymes.
const L = require('./lib.js'); const { fs, path, num, arr, dernierAvant } = L;
const ACTIF = process.env.ACTIF_XUID;
const ids = require('../../vote/ids.local.json');
const M_PAR_UNITE = 3.048;
const out = {};
for (const [cle, matchId] of Object.entries(ids)) {
  const d = L.charger(matchId.slice(0, 8));
  const fi = d.frameIntervalMs || 33, origine = d.originMs, t0 = d.t0FilmMs;
  const S = (s) => Math.round(s * 1000 / fi);
  const roster = arr(d.roster);
  const equipeActif = (roster.find((r) => num(r.xuid) === ACTIF) || {}).team;
  const lib = new Map(); let na = 0, nv = 0;
  for (const r of [...roster].sort((a, b) => (a.filmIndex ?? 0) - (b.filmIndex ?? 0))) {
    const x = num(r.xuid);
    if (x === ACTIF) lib.set(x, 'A'); else if (r.team === equipeActif) lib.set(x, 'Al' + (++na)); else lib.set(x, 'Ad' + (++nv));
  }
  const equipeDe = new Map(roster.map((r) => [num(r.xuid), r.team]));
  const ctx = L.contexte(d);
  const pistes = arr(d.tracks).map((t) => { const pts = arr(t.points); return { slot: t.slot, team: t.team, xuid: num(t.xuid), pts, deb: t.startFrame ?? (pts.length ? pts[0].t : 0), fin: t.endFrame ?? (pts.length ? pts[pts.length - 1].t : 0) }; }).filter((p) => p.pts.length);
  const pistesDe = new Map(); for (const p of pistes) { if (!pistesDe.has(p.xuid)) pistesDe.set(p.xuid, []); pistesDe.get(p.xuid).push(p); }
  const pisteA = (x, t, tol = 3) => (pistesDe.get(x) || []).find((p) => t >= p.deb - tol && t <= p.fin + tol) || null;
  const posA = (p, t) => { if (!p) return null; const i = dernierAvant(p.pts, t); if (i < 0 || t - p.pts[i].t > 60) return null; return p.pts[i]; };
  const msJeu = (f) => f * fi + (Number.isFinite(origine) && Number.isFinite(t0) ? origine - t0 : 0);
  const kills = [], medailles = [], destr = [];
  for (const e of arr(d.eliminations)) {
    const K = num(e.xuid), V = e.victim ? num(e.victim) : null;
    if (!K || K === V) continue;
    if (V && equipeDe.get(K) !== undefined && equipeDe.get(K) === equipeDe.get(V)) continue;
    const t = e.t, sK = ctx.slotsDe.get(K) || new Set(), sV = V ? (ctx.slotsDe.get(V) || new Set()) : new Set();
    const pK = pisteA(K, t), pV = V ? pisteA(V, t, 6) : null;
    let dist = null;
    const a = posA(pK, t), b = pV ? posA(pV, t) : null;
    if (a && b) dist = Math.hypot(a.x - b.x, a.y - b.y, a.z - b.z) * M_PAR_UNITE;
    const eq = {};
    for (const g of arr(d.grappleLines)) if (sK.has(g.slot) && t >= g.t0 - S(1) && t <= g.t1 + S(3)) { eq.grappin = true; break; }
    for (const k of arr(d.knockbacks)) if (sK.has(k.by) && sV.has(k.slot) && t >= k.t && t - k.t <= S(3)) { eq.poussee = true; break; }
    for (const q of arr(d.equipmentEpisodes)) if (sK.has(q.slot) && t >= q.t0 && t <= q.t1 + S(3)) { eq.fam = eq.fam || []; eq.fam.push(q.fam); }
    let veh = null;
    for (const v of arr(d.vehicles)) { const r = arr(v.rides).find((r) => num(r.xuid) === K && t >= r.t0 && t <= r.t1); if (r) { veh = v.family || v.chassis; break; } }
    // tueur : kills de sa propre sequence (meme joueur dans les 6 s) calcule plus tard
    kills.push({ p: lib.get(K) || '?', v: V ? lib.get(V) || '?' : null, t, w: L.armeDe(d, ctx, K, V, t), hs: !!e.headshot, perf: !!e.perfect, dist: dist == null ? null : Math.round(dist * 10) / 10, eq, veh });
  }
  for (const m of arr(d.medals)) { const x = num(m.xuid); if (!x) continue; medailles.push({ p: lib.get(x) || '?', t: m.t, n: m.name, id: m.id }); }
  for (const v of arr(d.vehicles)) { const des = v.destruction; if (!des) continue; const x = num(des.by && des.by.xuid); if (!x) continue; destr.push({ p: lib.get(x) || '?', t: v.tEnd ?? v.t1, engin: v.family || v.chassis, occ: arr(des.killed).length }); }
  const fr = (f) => { const s = Math.max(Math.floor(msJeu(f) / 1000), 0); return `${Math.floor(s / 60)}:${String(s % 60).padStart(2, '0')}`; };
  out[cle] = { fi, nbJoueurs: roster.length, dureeS: Math.round(d.durationMs / 100) / 10, kills, medailles, destr, horloge: kills.slice(0, 0), _msDecalage: Number.isFinite(origine) && Number.isFinite(t0) ? origine - t0 : 0 };
}
fs.writeFileSync(path.join(__dirname, 'evenements.json'), JSON.stringify(out));
console.log('ok', Object.keys(out).length);
