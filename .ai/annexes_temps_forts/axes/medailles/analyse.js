'use strict';
const { fs, path } = require('./lib.js');
const J = require('./jointure.json'), EV = require('./evenements.json'), P = require('./parc.json');
const meta = new Map(fs.readFileSync(path.join(__dirname, 'medailles_meta.tsv'), 'utf8').trim().split('\n').slice(1).map((l) => { const r = l.split('\t'); return [r[5], { diff: r[1] === 'NULL' ? null : Number(r[1]), type: r[2] || null, fr: r[6] }]; }));
const gFreq = (n) => (P.medAll[n] || 0) / P.medAllJoueurMatchs;           // part des (joueur,match) avec cette medaille
const pFreq = (n) => (P.medActif[n] || 0) / P.matchsActif;                // part des matchs du joueur actif
const kRead = P.killsAll - (P.armeAll['(non lue)'] || 0), kReadA = P.killsActif - (P.armeActif['(non lue)'] || 0);
const wShare = (w) => (P.armeAll[w] || 0) / kRead;
const wShareA = (w) => (P.armeActif[w] || 0) / kReadA;
const POUVOIR = new Set(['M41 SPNKr', 'Fuel Rod SPNKr', 'MLRS-2 Hydra', 'Cindershot', 'Skewer', 'Energy Sword', 'Gravity Hammer']);
const PRECISION = new Set(['S7 Sniper', 'Shock Rifle']);
const SPECIALE = new Set(['Needler']);
const MELEE_MED = new Set(['Boxer', 'Back Smack', 'Ninja', 'Bulltrue', 'Whiplash']);
const quant = (a, q) => { const s = [...a].sort((x, y) => x - y); return s.length ? s[Math.min(s.length - 1, Math.floor(q * s.length))] : null; };

function features(r) {
  const E = EV[r.match], fi = E.fi, F1 = Math.round(1000 / fi);
  const kills = E.kills.filter((k) => k.p === r.p && k.t >= r.d0 && k.t <= r.d1);
  const meds = E.medailles.filter((m) => m.p === r.p && m.t >= r.d0 && m.t <= r.d1 + F1);
  const dest = E.destr.filter((x) => x.p === r.p && x.t >= r.d0 && x.t <= r.d1 + F1);
  const f = {};
  // ---- medailles ----
  const noms = [...new Set(meds.map((m) => m.n))];
  f.m_n = meds.length; f.m_distinctes = noms.length;
  f.m_any = meds.length > 0;
  const md = noms.map((n) => meta.get(n) || {});
  f.m_diff_max = md.length ? Math.max(...md.map((x) => x.diff ?? 0)) : null;
  f.m_diff_ge2 = md.some((x) => (x.diff ?? 0) >= 2);
  f.m_diff_ge1 = md.some((x) => (x.diff ?? 0) >= 1);
  f.m_style_skill = md.some((x) => x.type === 'style' || x.type === 'skill');
  f.m_g_min = noms.length ? Math.min(...noms.map(gFreq)) : null;
  f.m_p_min = noms.length ? Math.min(...noms.map(pFreq)) : null;
  f.m_rare_g = noms.some((n) => gFreq(n) < 0.01);
  f.m_rare_g2 = noms.some((n) => gFreq(n) < 0.03);
  f.m_rare_p = noms.some((n) => pFreq(n) < 0.05);
  f.m_combo2 = noms.length >= 2;
  f.m_hors_routine = noms.some((n) => !['Double Kill', 'Killing Spree', 'Killjoy', 'Reversal', 'Perfect', 'Marksman', 'Rifleman', 'Gunslinger', 'Warrior'].includes(n));
  f.m_snipe = noms.some((n) => ['Snipe', 'No Scope', 'Sharpshooter', 'Counter-snipe'].includes(n));
  f.m_melee = noms.some((n) => MELEE_MED.has(n));
  f.m_multi = noms.some((n) => (meta.get(n) || {}).type === 'multikill');
  f.m_veh = noms.some((n) => ['Splatter', 'Windshield Wiper', 'Skyjack', 'Autopilot Engaged', 'Tanker', 'Ballista', 'Pilot', 'Driver', 'Rideshare', 'Dogfight', 'Fire & Forget', 'Wheelman', 'Hail Mary'].includes(n) || (meta.get(n) || {}).fr === 'Chauffeur');
  f.m_noms = noms;
  // ---- armes ----
  const ws = kills.map((k) => k.w).filter(Boolean);
  f.k_n = kills.length; f.k_arme_lue = ws.length;
  f.w_pouvoir = ws.some((w) => POUVOIR.has(w));
  f.w_precision = ws.some((w) => PRECISION.has(w));
  f.w_speciale = ws.some((w) => SPECIALE.has(w));
  f.w_pouvoir_ou_precision = f.w_pouvoir || f.w_precision;
  f.w_rare = ws.some((w) => wShare(w) < 0.03);
  f.w_rare_perso = r.p === 'A' && ws.some((w) => wShareA(w) < 0.02);
  f.w_part_min = ws.length ? Math.min(...ws.map(wShare)) : null;
  const ds = kills.map((k) => k.dist).filter((x) => x != null);
  f.d_max = ds.length ? Math.max(...ds) : null;
  f.d_ge30 = ds.some((x) => x >= 30); f.d_ge50 = ds.some((x) => x >= 50); f.d_ge75 = ds.some((x) => x >= 75);
  f.hs = kills.some((k) => k.hs); f.hs_n = kills.filter((k) => k.hs).length;
  f.perfect = kills.some((k) => k.perf);
  f.arme_non_lue = kills.length > 0 && ws.length === 0;
  f.arme_noms = ws;
  // ---- equipement ----
  f.e_grappin = kills.some((k) => k.eq.grappin);
  f.e_poussee = kills.some((k) => k.eq.poussee);
  f.e_fam = kills.some((k) => k.eq.fam);
  f.e_fam_non_camo = kills.some((k) => (k.eq.fam || []).some((x) => x !== 'camo'));
  f.e_fams = [...new Set(kills.flatMap((k) => k.eq.fam || []))];
  f.e_any = f.e_grappin || f.e_poussee || f.e_fam;
  f.e_hors_fam = f.e_grappin || f.e_poussee;
  // ---- vehicules ----
  f.v_abord = kills.some((k) => k.veh);
  f.v_destruction = dest.length > 0;
  f.v_any = f.v_abord || f.v_destruction;
  return f;
}
module.exports = { features, meta, gFreq, pFreq, wShare, wShareA, POUVOIR, PRECISION, SPECIALE, MELEE_MED, quant, P, EV, J };
if (require.main === module) {
  const rows = J.map((r) => ({ ...r, f: features(r) }));
  fs.writeFileSync(path.join(__dirname, 'votes_features.json'), JSON.stringify(rows.map((r) => ({ id: r.id, version: r.version, vote: r.vote, genre: r.genre, p: r.p === 'A' ? 'A' : 'autre', f: r.f }))));
  console.log('rows', rows.length);
}
