'use strict';
// Bibliotheque jetable de l'axe « performance et domination » (lecture seule des artefacts de rejeu).
// Calcule, pour le joueur actif d'un match, des signaux a un instant T. Aucun nom, xuid ou identifiant de
// match n'est ecrit dans les sorties : le joueur actif est retrouve comme le xuid present dans tous les rosters.
//
// Formules reprises de LevelUp (le code Go fait foi) :
//  - FDA = ((frags + assistances/3) - morts) : analysis/indicators.go:38 (AggregateKDA, 1 match = valeur nette).
//    Ici « a l'instant » = la meme somme comptee jusqu'a T. Assistances : scoreActions assistPersonalScore
//    (decompte identique a l'API pour 2 matchs verifies : objectives[].stat == "assists").
//  - Avance d'equipe aux frags : analysis/comeback.go:79 BuildScoreSnapshots + :255 playerLead
//    (score d'equipe = frags de l'equipe ; avance = mon equipe - l'autre).
//  - Pas de 30 s du tire-a-la-corde : analysis/tug_of_war.go:15 (delta frags allies - ennemis par tranche).
//  - Cadence par minute : analysis/pooled_per_minute.go (somme / somme des minutes) -> ici frags / minutes jouees.
const fs = require('fs');
const path = require('path');
const zlib = require('zlib');

const RACINE = path.resolve(__dirname, '../../../..');
const DOSSIER = path.join(RACINE, 'data/cache/replays/halo_infinite');
const IDS = JSON.parse(fs.readFileSync(path.join(RACINE, '.ai/annexes_temps_forts/detecteur_large/ids.local.json'), 'utf8'));
const num = (x) => String(x == null ? '' : x).replace(/\D/g, '');
const arr = (x) => (Array.isArray(x) ? x : []);
const RARE = /sword|hammer|skewer|sniper|rocket|spnkr|fuel rod|hydra|cindershot|shock|ravager/i; // detecteur_large.js:57

function charger(index) {
  const id = IDS.find((x) => x.index === index).id_court;
  return JSON.parse(zlib.gunzipSync(fs.readFileSync(path.join(DOSSIER, id + '.json.gz'))));
}

// joueur actif = xuid present dans le roster de tous les matchs fournis
function trouverActif(docs) {
  let c = null;
  for (const d of docs) {
    const s = new Set(arr(d.roster).map((r) => num(r.xuid)));
    c = c ? new Set([...c].filter((x) => s.has(x))) : s;
  }
  if (!c || c.size !== 1) throw new Error('joueur actif ambigu : ' + (c ? c.size : 0));
  return [...c][0];
}

function dernierAvant(a, t, cle = 't') {
  let lo = 0, hi = a.length - 1, res = -1;
  while (lo <= hi) { const m = (lo + hi) >> 1; if (a[m][cle] <= t) { res = m; lo = m + 1; } else hi = m - 1; }
  return res;
}

function modele(d, ACTIF) {
  const fi = d.frameIntervalMs || 33;
  const off = d.originMs - d.t0FilmMs; // ms de match = t*fi + off
  const kick = Math.round(-off / fi);  // image du coup d'envoi
  const finImg = d.frameCount - 1;
  const S = (s) => Math.round((s * 1000) / fi);
  const sec = (t) => (t - kick) * fi / 1000; // secondes de match
  const roster = arr(d.roster);
  const equipeDe = new Map(roster.map((r) => [num(r.xuid), r.team]));
  const mon = equipeDe.get(ACTIF);
  const filmIndexActif = (roster.find((r) => num(r.xuid) === ACTIF) || {}).filmIndex;
  const presence = arr((roster.find((r) => num(r.xuid) === ACTIF) || {}).presence);
  // eliminations propres (hors tir ami et suicide)
  const elims = arr(d.eliminations).slice().sort((a, b) => a.t - b.t);
  const kills = new Map(); // xuid -> [t]
  const teamKills = new Map(); // team -> [t]
  const deaths = new Map(); // xuid -> [t] (victime d'une elimination)
  for (const e of elims) {
    const K = num(e.xuid), V = e.victim ? num(e.victim) : null;
    if (V) { if (!deaths.has(V)) deaths.set(V, []); deaths.get(V).push(e.t); }
    if (!K || !V || K === V) continue;
    if (equipeDe.get(K) !== undefined && equipeDe.get(K) === equipeDe.get(V)) continue;
    if (!kills.has(K)) kills.set(K, []);
    kills.get(K).push(e.t);
    const te = equipeDe.get(K);
    if (!teamKills.has(te)) teamKills.set(te, []);
    teamKills.get(te).push(e.t);
  }
  const assists = new Map(); // xuid -> [t]
  const points = new Map(); // xuid -> [{t,points}]
  for (const a of arr(d.scoreActions)) {
    const x = num(a.xuid); if (!x) continue;
    if (a.name === 'assistPersonalScore') { if (!assists.has(x)) assists.set(x, []); assists.get(x).push(a.t); }
    if (!points.has(x)) points.set(x, []);
    points.get(x).push({ t: a.t, p: a.points || 0 });
  }
  // morts neutres (environnement) du joueur
  const neutres = {};
  for (const n of arr(d.neutralDeaths)) {
    const x = num(n.xuid); if (!x) continue;
    (neutres[x] = neutres[x] || []).push(Math.round((n.feedMs - d.originMs) / fi));
  }
  const mortsDe = (x) => [...(deaths.get(x) || []), ...(neutres[x] || [])].sort((a, b) => a - b);
  const casesDe = (m, x) => m.get(x) || [];
  const compte = (a, t0, t1) => { let n = 0; for (const t of a) if (t >= t0 && t <= t1) n++; return n; };
  // FDA a l'instant, borne basse exclue (t0) et borne haute incluse (t1) : ((frags + assists/3) - morts)
  const fda = (x, t0, t1) => compte(casesDe(kills, x), t0 + 1, t1) + compte(casesDe(assists, x), t0 + 1, t1) / 3 - compte(mortsDe(x), t0 + 1, t1);

  // vies du joueur actif : [debut, fin] ; debut = coup d'envoi ou respawn apres la mort precedente
  const mortsA = mortsDe(ACTIF);
  const cds = arr(d.respawnCountdowns).filter((c) => c.filmIndex === filmIndexActif);
  const minResp = (d.rules && d.rules.minRespawnS) || 5;
  const vies = [];
  let debut = kick;
  for (const m of mortsA) {
    if (m < kick) continue;
    vies.push({ d: debut, f: m });
    let best = null;
    for (const c of cds) if (Math.abs(c.from - m) <= 60 && (!best || Math.abs(c.from - m) < Math.abs(best.from - m))) best = c;
    debut = best ? best.to : m + S(minResp);
  }
  const finPres = presence.length ? Math.min(finImg, presence[presence.length - 1].to) : finImg;
  vies.push({ d: debut, f: Math.max(debut, finPres) });
  const dureesVies = vies.map((v) => (v.f - v.d) * fi / 1000).filter((x) => x > 0);
  const vieMoyenne = dureesVies.length ? dureesVies.reduce((a, b) => a + b, 0) / dureesVies.length : null;
  const vieDe = (t) => { for (const v of vies) if (t >= v.d - 3 && t <= v.f + 3) return v; return null; };

  // degats infliges (shield + body) par un joueur dans une fenetre
  const degats = arr(d.damage).slice().sort((a, b) => a.t - b.t);
  const degatsDe = (x, t0, t1) => {
    let s = 0;
    for (let i = dernierAvant(degats, t0 - 1) + 1; i < degats.length && degats[i].t <= t1; i++) {
      const g = degats[i]; if (num(g.attacker) === x) s += (g.shield || 0) + (g.body || 0);
    }
    return s;
  };
  const pointsDe = (x, t0, t1) => { let s = 0; for (const p of points.get(x) || []) if (p.t >= t0 && p.t <= t1) s += p.p; return s; };

  // armes puissantes ramassees par le joueur actif
  const pick = arr(d.pickups).filter((p) => num(p.xuid) === ACTIF && p.kind === 'weapon' && RARE.test(String(p.family || '').replace(/_/g, ' ')))
    .map((p) => ({ t: p.t, fam: p.family, w: p.w, slot: p.slot })).sort((a, b) => a.t - b.t);
  const lachers = arr(d.weaponChanges).filter((w) => w.kind === 'dropped');

  // objectifs : zones (owner = equipe), drapeaux (porte par l'equipe adverse du drapeau)
  const zones = arr(d.zoneStates);
  const drap = arr(d.flagCarries);
  const modeObjectif = zones.length ? 'zones' : drap.length ? 'drapeau' : null;
  const partObjectif = (t0, t1) => {
    if (!modeObjectif || t1 <= t0) return null;
    let tot = 0, mien = 0;
    if (modeObjectif === 'zones') {
      for (const z of zones) {
        tot += (t1 - t0);
        for (const sp of arr(z.spans)) { const a = Math.max(t0, sp.t0), b = Math.min(t1, sp.t1); if (b > a && sp.owner === mon) mien += (b - a); }
      }
    } else {
      // temps ou MON equipe porte le drapeau adverse (spans portes d'un drapeau d'une autre equipe)
      tot = (t1 - t0);
      for (const f of drap) if (f.team !== mon) for (const sp of arr(f.spans)) if (sp.state === 'carried') { const a = Math.max(t0, sp.t0), b = Math.min(t1, sp.t1); if (b > a) mien += (b - a); }
    }
    return tot > 0 ? mien / tot : null;
  };

  const tousXuid = roster.map((r) => num(r.xuid)).filter((x) => x);
  const actifs = (t) => tousXuid.filter((x) => {
    const r = roster.find((q) => num(q.xuid) === x);
    return arr(r.presence).some((p) => t >= p.from && t <= p.to);
  });
  const minutesJouees = Math.max(0.5, (finPres - kick) * fi / 60000);
  const tKillsActif = casesDe(kills, ACTIF);

  // signaux a l'instant T pour un moment [t0, t1] (t0 = debut du moment, T = dernier frag ou fin)
  function signaux(t0, T) {
    const o = {};
    const lieu = (a, b) => ({});
    // 1. FDA courant
    o.fda_avant = fda(ACTIF, kick - 1, t0 - 1);
    o.fda_a_T = fda(ACTIF, kick - 1, T);
    const autres = actifs(T).filter((x) => x !== ACTIF);
    const fdaAutres = autres.map((x) => fda(x, kick - 1, t0 - 1));
    const fdaAvAutres = fdaAutres.length ? Math.max(...fdaAutres) : null;
    o.fda_ecart_meilleur_avant = fdaAvAutres == null ? null : o.fda_avant - fdaAvAutres;
    o.fda_rang_avant = fdaAutres.length ? 1 + fdaAutres.filter((v) => v > o.fda_avant).length : null;
    o.fda_rang_equipe_avant = (() => {
      const eq = autres.filter((x) => equipeDe.get(x) === mon).map((x) => fda(x, kick - 1, t0 - 1));
      return eq.length ? 1 + eq.filter((v) => v > o.fda_avant).length : null;
    })();
    // 2. variation sur 30 / 60 s
    o.fda_var30_incl = fda(ACTIF, T - S(30) - 1, T);
    o.fda_var60_incl = fda(ACTIF, T - S(60) - 1, T);
    o.fda_var60_avant = fda(ACTIF, t0 - S(60) - 1, t0 - 1);
    o.fda_var120_avant = fda(ACTIF, t0 - S(120) - 1, t0 - 1);
    // 3. domination d'equipe (frags)
    const eqK = (te, a, b) => compte(teamKills.get(te) || [], a, b);
    const autreEq = [...teamKills.keys()].filter((te) => te !== mon);
    const opp = (a, b) => autreEq.reduce((s, te) => s + eqK(te, a, b), 0);
    o.equipe_avance_avant = eqK(mon, kick, t0 - 1) - opp(kick, t0 - 1);
    const totAvant = eqK(mon, kick, t0 - 1) + opp(kick, t0 - 1);
    o.equipe_avance_part_avant = totAvant ? o.equipe_avance_avant / totAvant : null;
    o.equipe_avance_a_T = eqK(mon, kick, T) - opp(kick, T);
    o.equipe_var60_avant = (eqK(mon, t0 - S(60), t0 - 1) - opp(t0 - S(60), t0 - 1));
    o.equipe_var60_incl = (eqK(mon, T - S(60), T) - opp(T - S(60), T));
    const kEq60 = eqK(mon, T - S(60), T);
    o.part_equipe_60 = kEq60 > 0 ? compte(tKillsActif, T - S(60), T) / kEq60 : null;
    // 4. rythme local contre moyenne du match
    const kpmMatch = tKillsActif.length / minutesJouees;
    o.kpm_match = kpmMatch;
    const fen = (a, b) => (b - a) * fi / 60000;
    o.kpm60_avant_ratio = kpmMatch > 0 ? (compte(tKillsActif, t0 - S(60), t0 - 1) / fen(t0 - S(60), t0)) / kpmMatch : null;
    o.kpm60_incl_ratio = kpmMatch > 0 ? (compte(tKillsActif, T - S(60), T) / fen(T - S(60), T)) / kpmMatch : null;
    const dmgMatch = degatsDe(ACTIF, kick, finPres) / minutesJouees;
    o.dpm60_avant_ratio = dmgMatch > 0 ? (degatsDe(ACTIF, t0 - S(60), t0 - 1) / fen(t0 - S(60), t0)) / dmgMatch : null;
    o.dpm60_incl_ratio = dmgMatch > 0 ? (degatsDe(ACTIF, T - S(60), T) / fen(T - S(60), T)) / dmgMatch : null;
    const ptsMatch = pointsDe(ACTIF, kick, finPres) / minutesJouees;
    o.spm60_avant_ratio = ptsMatch > 0 ? (pointsDe(ACTIF, t0 - S(60), t0 - 1) / fen(t0 - S(60), t0)) / ptsMatch : null;
    o.spm60_incl_ratio = ptsMatch > 0 ? (pointsDe(ACTIF, T - S(60), T) / fen(T - S(60), T)) / ptsMatch : null;
    o.degats_30_incl = degatsDe(ACTIF, T - S(30), T);
    o.degats_10_incl = degatsDe(ACTIF, T - S(10), T);
    o.degats_20_incl = degatsDe(ACTIF, T - S(20), T);
    o.degats_30_ratio = dmgMatch > 0 ? o.degats_30_incl / (dmgMatch * 0.5) : null; // contre le degat moyen d'une tranche de 30 s du match
    o.degats_30_avant = degatsDe(ACTIF, t0 - S(30), t0 - 1);
    o.morts_120_avant = compte(mortsDe(ACTIF), t0 - S(120), t0 - 1);
    o.avancement = (T - kick) / Math.max(1, finPres - kick);
    // 5. vie
    const v = vieDe(t0);
    o.vie_age_s = v ? Math.max(0, (t0 - v.d) * fi / 1000) : null;
    o.vie_age_ratio = v && vieMoyenne ? o.vie_age_s / vieMoyenne : null;
    o.vie_frags_avant = v ? compte(tKillsActif, v.d, t0 - 1) : null;
    o.vie_moyenne_s = vieMoyenne;
    // 6. arme puissante
    const pv = v ? pick.filter((p) => p.t >= v.d - 3 && p.t <= T) : [];
    const encore = pv.filter((p) => !lachers.some((l) => l.t > p.t && l.t <= T && String(l.w || '').toLowerCase() === String(p.w || '').toLowerCase().slice(0, 8)));
    o.arme_puissante_vie = pv.length ? 1 : 0;
    o.arme_puissante_tenue = encore.length ? 1 : 0;
    o.arme_puissante_tenue_s = encore.length ? (T - Math.min(...encore.map((p) => p.t))) * fi / 1000 : 0;
    o.arme_puissante_90s = pick.filter((p) => p.t >= T - S(90) && p.t <= T).length;
    // 7. objectif
    o.objectif_part_60 = partObjectif(T - S(60), T);
    o.objectif_part_avant_60 = partObjectif(t0 - S(60), t0 - 1);
    return o;
  }
  return { kick, fi, finImg, finPres, signaux, tKillsActif, sec, minutesJouees, nbVies: vies.length, vieMoyenne,
    modeObjectif, kills: tKillsActif.length, morts: mortsA.length, assists: casesDe(assists, ACTIF).length, S, mon };
}

module.exports = { charger, trouverActif, modele, num, arr };
