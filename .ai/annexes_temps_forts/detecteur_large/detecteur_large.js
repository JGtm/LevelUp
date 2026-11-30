#!/usr/bin/env node
// Detecteur large JETABLE de temps forts (item 0.1 du plan des temps forts).
//
// Lit des artefacts de rejeu en lecture seule, un a la fois, et liste TOUS les moments candidats
// plausibles, sans seuil de qualite : chaque signal a un critere de declenchement volontairement
// large, et sa valeur brute est rangee pour que l'item 0.3 la regle. Aucune ecriture hors du dossier
// de sortie. Aucun nom de joueur, prenom ou xuid dans les sorties.
//
// Usage :
//   ACTIF_XUID=<xuid> node --expose-gc detecteur_large.js [--n 30] [--liste id8,id8,...]
//     [--artefacts <dossier>] [--manifestes <dossier>] [--cartes <fichier>] [--sortie <dossier>]
//
// Selection des matchs (sans base de donnees) : le rejeu ne porte pas la date du match. La recence est
// donc APPROCHEE par la date de modification du manifeste de film (`film_manifests/<id8>.json`),
// la plus recente d'abord ; chaque artefact retenu doit nommer le joueur actif dans son roster.
// `--liste` force une liste exacte d'identifiants courts (ordre conserve).

'use strict';
const fs = require('fs');
const path = require('path');
const zlib = require('zlib');
const { performance } = require('perf_hooks');

// ---------- arguments ----------
const argv = process.argv.slice(2);
const opt = (k, d) => { const i = argv.indexOf('--' + k); return i >= 0 ? argv[i + 1] : d; };
const RACINE = path.resolve(__dirname, '../../..');
const DOSSIER_ARTEFACTS = opt('artefacts', path.join(RACINE, 'data/cache/replays/halo_infinite'));
const DOSSIER_MANIFESTES = opt('manifestes', path.join(RACINE, 'data/cache/film_manifests'));
const FICHIER_CARTES = opt('cartes', path.join(RACINE, 'data/titles/halo_infinite/reference/map_positions_jouees.json'));
const SORTIE = opt('sortie', __dirname);
const N = Number(opt('n', '30'));
const LISTE = opt('liste', null);
const ACTIF = String(process.env.ACTIF_XUID || '').replace(/\D/g, '');
if (!ACTIF) { console.error('ACTIF_XUID manquant'); process.exit(2); }

// ---------- constantes (reglages larges, a regler en 0.3) ----------
const M_PAR_UNITE = 3.048;            // unites du jeu -> metres (analysis/gameunits)
const FENETRE_FUSION_S = 6;           // deux evenements du meme joueur a moins de 6 s se fondent
const MARGE_AVANT_S = 3;
const MARGE_APRES_S = 2;
const SEUIL_BOUCLIER = 0.25;          // vie_basse : bouclier <= 25 % ou vie < 100 %
const SEUIL_DISTANCE_M = 30;          // distance : tir a 30 m ou plus
const RAYON_ARENE_M = 18;             // portee du radar en arene (coordination.APortee)
const RAYON_GRANDE_BATAILLE_M = 24;   // ... et en grande bataille (effectif > 12)
const SEUIL_PORTAGE_S = 15;           // objectif : portage de drapeau de 15 s ou plus
const FENETRE_ARME_S = 2;             // arme : dernier tir de l'auteur dans les 2 s
const FENETRE_POUSSEE_S = 3;
const TRANCHE_DENSITE_S = 10;
const SERRE_RATIO = 0.10;             // moment : ecart <= 10 % de l'objectif
const FIN_RATIO = 0.85;               // moment : meneur a 85 % de l'objectif ou plus
const DERNIERE_MINUTE_S = 60;
const RARE_ARME = /sword|hammer|skewer|sniper|rocket|spnkr|fuel rod|hydra|cindershot|shock|ravager/i;

const SIGNAUX = ['medaille', 'vie_basse', 'rapport_de_force', 'serie', 'distance', 'arme', 'objectif',
  'moment_du_match', 'point_decisif', 'equipement', 'vehicule', 'densite'];
// Signaux qui peuvent creer un candidat seuls ; les deux autres ne font que decorer.
const DECORATIFS = new Set(['moment_du_match', 'densite']);

// ---------- utilitaires ----------
const num = (x) => String(x == null ? '' : x).replace(/\D/g, '');
const arr = (x) => (Array.isArray(x) ? x : []);
const r1 = (x) => Math.round(x * 10) / 10;
const r2 = (x) => Math.round(x * 100) / 100;

function dernierAvant(a, t, cle = 't') { // dernier element dont cle <= t (a trie), sinon -1
  let lo = 0, hi = a.length - 1, res = -1;
  while (lo <= hi) { const m = (lo + hi) >> 1; if (a[m][cle] <= t) { res = m; lo = m + 1; } else hi = m - 1; }
  return res;
}
function mediane(v) { if (!v.length) return null; const s = [...v].sort((a, b) => a - b); const m = s.length >> 1; return s.length % 2 ? s[m] : (s[m - 1] + s[m]) / 2; }

// ---------- selection des matchs ----------
function choisirCandidats() {
  if (LISTE) return LISTE.split(',').map((s) => s.trim()).filter(Boolean).map((id) => ({ id, mtime: null }));
  return fs.readdirSync(DOSSIER_MANIFESTES).filter((f) => f.endsWith('.json'))
    .map((f) => ({ id: f.slice(0, -5), mtime: fs.statSync(path.join(DOSSIER_MANIFESTES, f)).mtimeMs }))
    .filter((c) => fs.existsSync(path.join(DOSSIER_ARTEFACTS, c.id + '.json.gz')))
    .sort((a, b) => b.mtime - a.mtime || (a.id < b.id ? -1 : 1));
}

function cartesParIdCourt() {
  const out = {};
  try {
    const j = JSON.parse(fs.readFileSync(FICHIER_CARTES, 'utf8'));
    for (const m of Object.values(j.maps || {})) for (const id of arr(m.matchs)) out[id] = m.carte;
  } catch (e) { console.error('cartes illisibles :', e.message); }
  return out;
}

// ---------- modele d'un match ----------
function libelleMode(d) {
  const pref = new Set();
  for (const o of arr(d.rules && d.rules.options)) if (o.name) pref.add(o.name.split('_')[0]);
  if (pref.has('CTFOptions') || arr(d.flagCarries).length) return { mode: 'Capture du drapeau', source: 'options' };
  if (pref.has('StrongholdsOptions') || arr(d.zoneStates).length) return { mode: 'Bases', source: 'options' };
  if (pref.has('SlayerOptions')) return { mode: 'Assassin', source: 'options' };
  const noms = new Set(arr(d.scoreActions).map((a) => a.name));
  const objectifs = [...noms].filter((n) => /^(flag|area|ball|oddball|bomb|skull|stockpile|power|capture)/i.test(n));
  if (!objectifs.length) return { mode: 'Assassin', source: 'deduit (aucune option nommee, aucun point d\'objectif)' };
  return { mode: 'Mode non identifie', source: 'inconnu' };
}

function analyser(d, idCourt, cartes) {
  const fi = d.frameIntervalMs || 33;
  const origine = d.originMs, t0Film = d.t0FilmMs;
  const horlogeOk = Number.isFinite(origine) && Number.isFinite(t0Film);
  const msJeu = (f) => f * fi + (horlogeOk ? origine - t0Film : 0);
  const clock = (f) => {
    const s = Math.max(Math.floor(msJeu(f) / 1000), 0);
    return `${Math.floor(s / 60)}:${String(s % 60).padStart(2, '0')}`;
  };
  const S = (s) => Math.round((s * 1000) / fi); // secondes -> images

  // --- roster et libelles anonymes ---
  const roster = arr(d.roster);
  const equipeActif = (roster.find((r) => num(r.xuid) === ACTIF) || {}).team;
  const libelle = new Map(); let nAllie = 0, nAdv = 0;
  for (const r of [...roster].sort((a, b) => (a.filmIndex ?? 0) - (b.filmIndex ?? 0))) {
    const x = num(r.xuid);
    if (x === ACTIF) libelle.set(x, 'Joueur actif');
    else if (r.team === equipeActif) libelle.set(x, `Allié ${++nAllie}`);
    else libelle.set(x, `Adversaire ${++nAdv}`);
  }
  if (!libelle.has(ACTIF)) return null;
  const presenceActif = arr((roster.find((r) => num(r.xuid) === ACTIF) || {}).presence).reduce((a, p) => a + (p.to - p.from), 0);
  if (presenceActif * fi < 60000) return { ecart: 'joueur actif présent moins d une minute' };
  const equipeDe = new Map(roster.map((r) => [num(r.xuid), r.team]));

  // --- pistes ---
  const pistes = arr(d.tracks).map((t) => {
    const pts = arr(t.points);
    return {
      slot: t.slot, team: t.team, xuid: num(t.xuid), pts,
      deb: t.startFrame ?? (pts.length ? pts[0].t : 0),
      fin: t.endFrame ?? (pts.length ? pts[pts.length - 1].t : 0),
    };
  }).filter((p) => p.pts.length);
  const pistesDe = new Map();
  for (const p of pistes) { if (!pistesDe.has(p.xuid)) pistesDe.set(p.xuid, []); pistesDe.get(p.xuid).push(p); }
  const slotsDe = new Map();
  for (const p of pistes) { if (!slotsDe.has(p.xuid)) slotsDe.set(p.xuid, new Set()); slotsDe.get(p.xuid).add(p.slot); }
  const pisteA = (x, t, tol = 3) => (pistesDe.get(x) || []).find((p) => t >= p.deb - tol && t <= p.fin + tol) || null;
  const posA = (p, t) => {
    if (!p) return null; const i = dernierAvant(p.pts, t);
    if (i < 0 || t - p.pts[i].t > 60) return null;
    return p.pts[i];
  };
  const finDeVie = (x, t) => { const p = pisteA(x, t, 0); return p ? p.fin : null; };

  // --- vie et bouclier : calque dense `vitals` (par emplacement) et points de piste ---
  const vitalsParSlot = new Map();
  for (const v of arr(d.vitals)) { if (!vitalsParSlot.has(v.slot)) vitalsParSlot.set(v.slot, []); vitalsParSlot.get(v.slot).push(v); }
  for (const a of vitalsParSlot.values()) a.sort((x, y) => x.t - y.t);
  const lireVitals = (slot, t) => {
    const a = vitalsParSlot.get(slot); if (!a) return null;
    const i = dernierAvant(a, t); if (i < 0) return null;
    return { sh: a[i].sh, hp: a[i].hp, age: t - a[i].t };
  };
  const lirePoints = (p, t) => {
    if (!p) return null;
    let i = dernierAvant(p.pts, t), sh, hp, ash, ahp;
    for (let k = i; k >= 0 && (sh === undefined || hp === undefined); k--) {
      if (sh === undefined && p.pts[k].sh !== undefined) { sh = p.pts[k].sh; ash = t - p.pts[k].t; }
      if (hp === undefined && p.pts[k].hp !== undefined) { hp = p.pts[k].hp; ahp = t - p.pts[k].t; }
    }
    return sh === undefined && hp === undefined ? null : { sh, hp, age: Math.max(ash ?? 0, ahp ?? 0) };
  };

  // --- armes : nom francais d'un condensat ---
  const nomArme = (w) => {
    if (!w) return null; const L = d.weaponLabels || {};
    const e = L[w] || L[String(w).slice(0, 10)] || L[String(w).slice(0, 10).toUpperCase()];
    return e ? { fr: e.fr || e.en, en: e.en || e.fr } : { fr: null, en: null, hash: w };
  };
  const degats = arr(d.damage).slice().sort((a, b) => a.t - b.t);
  const coups = arr(d.hits).slice().sort((a, b) => a.t - b.t);

  // --- score et horloge ---
  const totaux = arr(d.scoreTimeline && d.scoreTimeline.teams).map((t) => ({ id: t.teamId, total: arr(t.total).slice().sort((a, b) => a.t - b.t) }));
  const objectif = d.scoreTimeline && d.scoreTimeline.targetScore;
  const scoreA = (t) => totaux.map((x) => { const i = dernierAvant(x.total, t); return { id: x.id, v: i < 0 ? 0 : x.total[i].v }; });
  const horloge = arr(d.roundClock).slice().sort((a, b) => a.t - b.t);
  const limiteS = horloge.length ? horloge[horloge.length - 1].limit : null;
  const restantA = (t) => { const i = dernierAvant(horloge, t); return i < 0 ? null : horloge[i].left; };

  const evenements = [];  // evenements atomiques d'un joueur : {x, t0, t1, genre, signaux:{nom:valeurs}, info}
  const stats = {
    eliminations: 0, sansTueur: 0, sansVictime: 0, equipe: 0,
    vie: { vitals: 0, points: 0, deux: 0, aucune: 0, accord: 0, desaccord: 0 },
    arme: { damage: 0, hits: 0, aucune: 0 }, distance: { mesuree: 0, absente: 0 },
    rapport: { mesure: 0, absent: 0 }, horlogeOk,
  };
  const ev = (x, t0, t1, genre, signaux, info = {}) => evenements.push({ x, t0, t1, genre, signaux, info });
  const rayonM = roster.length > 12 ? RAYON_GRANDE_BATAILLE_M : RAYON_ARENE_M;

  // --- 1. eliminations ---
  const elims = arr(d.eliminations).slice().sort((a, b) => a.t - b.t);
  const mortsDe = new Map(); // xuid -> images de mort
  for (const e of elims) if (e.victim) { const v = num(e.victim); if (!mortsDe.has(v)) mortsDe.set(v, []); mortsDe.get(v).push(e.t); }
  const killsParJoueur = new Map();
  for (const e of elims) {
    stats.eliminations++;
    const K = num(e.xuid), V = e.victim ? num(e.victim) : null;
    if (!K) { stats.sansTueur++; continue; }
    if (!V) stats.sansVictime++;
    if (V && equipeDe.get(K) !== undefined && equipeDe.get(K) === equipeDe.get(V) && K !== V) { stats.equipe++; continue; }
    if (K === V) continue;
    const t = e.t;
    const pK = pisteA(K, t), pV = V ? pisteA(V, t, 6) : null;
    const sig = {};
    const info = { tete: !!e.headshot };

    // vie_basse
    const vv = pK ? lireVitals(pK.slot, t) : null, vp = lirePoints(pK, t);
    if (vv && vp) { stats.vie.deux++; if (Math.abs((vv.sh ?? 0) - (vp.sh ?? vv.sh ?? 0)) < 0.1) stats.vie.accord++; else stats.vie.desaccord++; }
    else if (vv) stats.vie.vitals++; else if (vp) stats.vie.points++; else stats.vie.aucune++;
    const vie = vv || vp;
    if (vie) { stats.vie.lues = (stats.vie.lues || 0) + 1; if (vie.age * fi > 3000) stats.vie.vieilles3s = (stats.vie.vieilles3s || 0) + 1; }
    if (vie && ((vie.sh !== undefined && vie.sh <= SEUIL_BOUCLIER) || (vie.hp !== undefined && vie.hp < 1))) {
      sig.vie_basse = { bouclier: vie.sh !== undefined ? Math.round(vie.sh * 1000) / 1000 : null, vie: vie.hp !== undefined ? Math.round(vie.hp * 1000) / 1000 : null, source: vv ? 'vitals' : 'points', age_lecture_s: r1(vie.age * fi / 1000) };
    }

    // rapport de force
    const pa = posA(pK, t);
    if (pa) {
      let adv = 0, alli = 0;
      for (const p of pistes) {
        if (p === pK || p.xuid === K || p.xuid === V) continue;
        if (t < p.deb || t > p.fin) continue;
        const q = posA(p, t); if (!q) continue;
        const dm = Math.hypot(q.x - pa.x, q.y - pa.y, q.z - pa.z) * M_PAR_UNITE;
        if (dm > rayonM) continue;
        if (p.team === pK.team) alli++; else adv++;
      }
      stats.rapport.mesure++;
      if (adv >= 2 && adv > alli) sig.rapport_de_force = { adversaires_proches: adv, allies_proches: alli, rayon_m: rayonM };
    } else stats.rapport.absent++;

    // distance
    if (V && pa && pV) {
      const q = posA(pV, t);
      if (q) {
        const dm = Math.hypot(q.x - pa.x, q.y - pa.y, q.z - pa.z) * M_PAR_UNITE;
        stats.distance.mesuree++; info.distance_m = r1(dm);
        if (dm >= SEUIL_DISTANCE_M) sig.distance = { metres: r1(dm) };
      } else stats.distance.absente++;
    } else if (V) stats.distance.absente++;

    // arme (dernier tir de l'auteur sur la victime dans les 2 s)
    let w = null, src = null;
    if (V) {
      const sK = slotsDe.get(K) || new Set(), sV = slotsDe.get(V) || new Set();
      for (let i = dernierAvant(degats, t); i >= 0 && t - degats[i].t <= S(FENETRE_ARME_S); i--) {
        const g = degats[i]; if (sK.has(g.by) && sV.has(g.slot) && g.w) { w = g.w; src = 'damage'; break; }
      }
      if (!w) for (let i = dernierAvant(coups, t); i >= 0 && t - coups[i].t <= S(FENETRE_ARME_S); i--) {
        const h = coups[i]; if (num(h.shooter) === K && num(h.victim) === V && h.w) { w = h.w; src = 'hits'; break; }
      }
    }
    if (w) {
      stats.arme[src]++;
      const n = nomArme(w); info.arme = n && n.fr;
      if (n && RARE_ARME.test(`${n.en || ''} ${n.fr || ''}`)) sig.arme = { arme: n.fr || n.en, source: src };
    } else stats.arme.aucune++;

    // equipement : grappin, poussee, equipement actif
    const sK = slotsDe.get(K) || new Set(), sV = V ? (slotsDe.get(V) || new Set()) : new Set();
    const eq = [];
    for (const g of arr(d.grappleLines)) if (sK.has(g.slot) && t >= g.t0 && t <= g.t1 + S(2)) { eq.push({ type: 'grappin', depuis_s: r1((t - g.t0) * fi / 1000) }); break; }
    for (const k of arr(d.knockbacks)) if (sK.has(k.by) && sV.has(k.slot) && t >= k.t && t - k.t <= S(FENETRE_POUSSEE_S)) { eq.push({ type: 'poussee', avant_s: r1((t - k.t) * fi / 1000) }); break; }
    for (const q of arr(d.equipmentEpisodes)) if (sK.has(q.slot) && t >= q.t0 && t <= q.t1) { eq.push({ type: 'equipement_actif', famille: q.fam }); break; }
    if (eq.length) sig.equipement = { usages: eq };

    // vehicule : a bord au moment de l'elimination
    for (const veh of arr(d.vehicles)) {
      const ride = arr(veh.rides).find((r) => num(r.xuid) === K && t >= r.t0 && t <= r.t1);
      if (ride) { sig.vehicule = { type: 'a_bord', engin: veh.family || veh.chassis }; break; }
    }

    ev(K, t, t, 'elimination', sig, { ...info, victime: V ? libelle.get(V) || null : null });
    if (!killsParJoueur.has(K)) killsParJoueur.set(K, []);
    killsParJoueur.get(K).push(evenements[evenements.length - 1]);
  }

  // serie : eliminations du meme joueur separees de 6 s ou moins, par chaines de 2 ou plus
  for (const ks of killsParJoueur.values()) {
    ks.sort((a, b) => a.t0 - b.t0);
    let ch = [ks[0]];
    const clore = () => {
      if (ch.length >= 2) {
        const ec = []; for (let i = 1; i < ch.length; i++) ec.push((ch[i].t0 - ch[i - 1].t0) * fi / 1000);
        const val = { taille: ch.length, duree_s: r1((ch[ch.length - 1].t0 - ch[0].t0) * fi / 1000), ecart_max_s: r1(Math.max(...ec)) };
        for (const e of ch) e.signaux.serie = val;
      }
    };
    for (let i = 1; i < ks.length; i++) {
      if (ks[i].t0 - ks[i - 1].t0 <= S(FENETRE_FUSION_S)) ch.push(ks[i]); else { clore(); ch = [ks[i]]; }
    }
    clore();
  }

  // --- 2. medailles ---
  const nbMedailles = arr(d.medals).length;
  for (const m of arr(d.medals)) {
    const x = num(m.xuid); if (!x) continue;
    ev(x, m.t, m.t, 'medaille', { medaille: { id: m.id, nom: m.name } });
  }

  // --- 3. objectifs ---
  const cap = arr(d.scoreActions).filter((a) => a.name === 'flagCaptureScore');
  const carriesParXuid = new Map();
  for (const f of arr(d.flagCarries)) for (const s of arr(f.spans)) if (s.state === 'carried' && s.xuid) {
    const x = num(s.xuid); if (!carriesParXuid.has(x)) carriesParXuid.set(x, []); carriesParXuid.get(x).push({ ...s, drapeau: f.team });
  }
  for (const a of carriesParXuid.values()) a.sort((p, q) => p.t0 - q.t0);
  const chaine = (x, tFin) => { // portage continu (trous <= 5 s) du meme joueur qui se termine pres de tFin
    const a = carriesParXuid.get(x) || []; let i = -1;
    for (let k = 0; k < a.length; k++) if (a[k].t1 <= tFin + 30 && a[k].t1 >= tFin - 120) i = k;
    if (i < 0) return null; let deb = a[i].t0;
    for (let k = i - 1; k >= 0 && deb - a[k].t1 <= S(5); k--) deb = a[k].t0;
    return deb;
  };
  const portagesCaptures = new Set();
  for (const a of cap) {
    const x = num(a.xuid); if (!x) continue;
    const deb = chaine(x, a.t);
    const dur = deb == null ? null : r1((a.t - deb) * fi / 1000);
    if (deb != null) portagesCaptures.add(x + ':' + deb);
    ev(x, deb ?? a.t, a.t, 'objectif', { objectif: { action: 'capture_de_drapeau', points: a.points, portage_s: dur } });
  }
  for (const a of arr(d.scoreActions)) {
    const x = num(a.xuid); if (!x) continue;
    const m = { flagReturnScore: 'retour_de_drapeau', flagRunnerKillScore: 'elimination_du_porteur', flagStealScore: 'vol_de_drapeau',
      areaCapturedContributingPlayerResponse: 'zone_prise', areaSecuredPlayerResponse: 'zone_securisee' }[a.name];
    if (m) ev(x, a.t, a.t, 'objectif', { objectif: { action: m, points: a.points } });
  }
  for (const [x, a] of carriesParXuid) { // longs portages sans capture
    let k = 0;
    while (k < a.length) {
      let deb = a[k].t0, fin = a[k].t1, j = k + 1;
      while (j < a.length && a[j].t0 - fin <= S(5)) { fin = a[j].t1; j++; }
      const dur = (fin - deb) * fi / 1000;
      if (dur >= SEUIL_PORTAGE_S && !portagesCaptures.has(x + ':' + deb)) ev(x, deb, fin, 'objectif', { objectif: { action: 'portage_long_sans_capture', portage_s: r1(dur) } });
      k = j;
    }
  }
  const objetsAbsents = {};
  for (const k of ['bombArmings', 'skullCarries']) objetsAbsents[k] = arr(d[k]).length;

  // --- 4. destruction de vehicule ---
  for (const veh of arr(d.vehicles)) {
    const des = veh.destruction; if (!des) continue;
    const x = num(des.by && des.by.xuid); if (!x) continue;
    const t = veh.tEnd ?? veh.t1;
    ev(x, t, t, 'vehicule', { vehicule: { type: 'destruction', engin: veh.family || veh.chassis, occupants_elimines: arr(des.killed).length } });
  }

  // --- 5. point decisif : changement de meneur et dernier point ---
  if (totaux.length >= 2 && objectif) {
    const pts = [];
    for (const x of totaux) for (const p of x.total) pts.push({ t: p.t, id: x.id });
    pts.sort((a, b) => a.t - b.t);
    let meneur = null; const courants = Object.fromEntries(totaux.map((x) => [x.id, 0]));
    const changements = [];
    for (const p of pts) {
      courants[p.id] = (totaux.find((x) => x.id === p.id).total.find((q) => q.t === p.t) || {}).v ?? courants[p.id];
      const vals = Object.entries(courants).sort((a, b) => b[1] - a[1]);
      const nm = vals[0][1] > vals[1][1] ? vals[0][0] : null;
      if (nm !== null && meneur !== null && nm !== meneur) changements.push({ t: p.t, id: Number(nm), score: { ...courants } });
      if (nm !== null) meneur = nm;
    }
    const joueurDu = (t, idEquipe) => {
      const e = elims.find((q) => Math.abs(q.t - t) <= 2 && num(q.xuid) && equipeDe.get(num(q.xuid)) === idEquipe);
      if (e) return num(e.xuid);
      const a = arr(d.scoreActions).find((q) => Math.abs(q.t - t) <= 2 && num(q.xuid) && equipeDe.get(num(q.xuid)) === idEquipe && /Score$/.test(q.name) && !/assist|markAssist/i.test(q.name));
      return a ? num(a.xuid) : null;
    };
    for (const c of changements) {
      const lead = Math.max(...Object.values(c.score));
      if (lead / objectif < 0.5) continue; // au tout debut, un changement de meneur ne dit rien
      const x = joueurDu(c.t, c.id);
      if (x) ev(x, c.t, c.t, 'decisif', { point_decisif: { type: 'changement_de_meneur', score: Object.values(c.score), objectif } });
      else stats.decisifNonAttribue = (stats.decisifNonAttribue || 0) + 1;
    }
    const finale = totaux.map((x) => ({ id: x.id, v: x.total.length ? x.total[x.total.length - 1].v : 0, t: x.total.length ? x.total[x.total.length - 1].t : 0 })).sort((a, b) => b.v - a.v);
    if (finale[0] && finale[1] && finale[0].v > finale[1].v) {
      const x = joueurDu(finale[0].t, finale[0].id);
      if (x) ev(x, finale[0].t, finale[0].t, 'decisif', { point_decisif: { type: 'dernier_point_du_vainqueur', score: [finale[0].v, finale[1].v], objectif } });
      else stats.decisifNonAttribue = (stats.decisifNonAttribue || 0) + 1;
    }
  }

  // --- 6. densite d'action : tranches de 10 s (eliminations, medailles, morts neutres) ---
  const tranche = S(TRANCHE_DENSITE_S);
  const cases = new Map();
  const compte = (t) => { const k = Math.floor(t / tranche); cases.set(k, (cases.get(k) || 0) + 1); };
  for (const e of elims) compte(e.t);
  for (const m of arr(d.medals)) compte(m.t);
  for (const n of arr(d.neutralDeaths)) compte(Math.round((n.feedMs - (horlogeOk ? origine : 0)) / fi));
  const valeurs = [...cases.values()].sort((a, b) => a - b);
  const p90 = valeurs.length ? valeurs[Math.min(valeurs.length - 1, Math.floor(valeurs.length * 0.9))] : 0;
  const densiteA = (t) => cases.get(Math.floor(t / tranche)) || 0;

  // --- moment du match : decore chaque evenement ---
  const momentA = (t) => {
    const sc = scoreA(t).map((x) => x.v).sort((a, b) => b - a);
    const rest = restantA(t);
    const v = {}; let tire = false;
    if (objectif && sc.length >= 2) {
      const ecart = sc[0] - sc[1];
      v.ecart = ecart; v.objectif = objectif;
      if (ecart / objectif <= SERRE_RATIO && sc[0] / objectif >= 0.5) { v.serre = true; tire = true; }
      if (sc[0] / objectif >= FIN_RATIO) { v.fin_de_partie = true; tire = true; }
    }
    if (rest != null) {
      v.restant_s = r1(rest);
      if (rest <= DERNIERE_MINUTE_S) { v.derniere_minute = true; tire = true; }
    }
    if (limiteS && msJeu(t) / 1000 > limiteS + 1) { v.prolongation = true; tire = true; }
    return tire ? v : null;
  };

  // --- fusion par joueur en candidats ---
  const parJoueur = new Map();
  for (const e of evenements) {
    if (!Object.keys(e.signaux).some((s) => !DECORATIFS.has(s))) continue;
    if (!parJoueur.has(e.x)) parJoueur.set(e.x, []);
    parJoueur.get(e.x).push(e);
  }
  const candidats = [];
  for (const [x, es] of parJoueur) {
    es.sort((a, b) => a.t0 - b.t0 || a.t1 - b.t1);
    let cur = null;
    const pousser = () => { if (cur) candidats.push(cur); };
    for (const e of es) {
      if (cur && e.t0 - cur.fin <= S(FENETRE_FUSION_S)) { cur.evs.push(e); cur.fin = Math.max(cur.fin, e.t1); }
      else { pousser(); cur = { x, evs: [e], deb: e.t0, fin: e.t1 }; }
    }
    pousser();
  }

  const out = candidats.map((c) => {
    const signaux = {};
    for (const e of c.evs) for (const [n, v] of Object.entries(e.signaux)) { (signaux[n] = signaux[n] || []).push(v); }
    let debut = Math.max(0, c.deb - S(MARGE_AVANT_S)), fin = c.fin + S(MARGE_APRES_S);
    const vie = finDeVie(c.x, c.fin); let coupeMort = false;
    if (vie != null && vie < fin) { fin = Math.max(vie, c.fin); coupeMort = true; }
    const milieu = Math.round((debut + fin) / 2);
    const mom = momentA(c.fin);
    if (mom) signaux.moment_du_match = [mom];
    const dens = Math.max(densiteA(c.deb), densiteA(c.fin));
    if (p90 > 0 && dens >= p90 && dens >= 3) signaux.densite = [{ evenements_10s: dens, p90 }];
    const elimsC = c.evs.filter((e) => e.genre === 'elimination');
    const sigFinal = Object.entries(signaux).map(([nom, valeurs]) => ({ nom, valeurs }));
    const cand = {
      joueur: libelle.get(c.x) || 'Joueur inconnu',
      debut: clock(debut), fin: clock(fin), duree_s: r1((fin - debut) * fi / 1000),
      image_debut: debut, image_fin: fin, coupe_a_la_mort: coupeMort,
      eliminations: elimsC.length,
      signaux: sigFinal,
    };
    cand.description = decrire(cand, signaux, c, elimsC, fi, clock);
    return cand;
  }).sort((a, b) => a.image_debut - b.image_debut || (a.joueur < b.joueur ? -1 : 1));

  const modeInfo = libelleMode(d);
  return {
    candidats: out, stats, objetsAbsents, nbMedailles, p90, nbRoster: roster.length,
    mode: modeInfo.mode, modeSource: modeInfo.source, carte: cartes[idCourt] || null,
    dureeS: r1(d.durationMs / 1000), objectif: objectif ?? null, horlogeOk,
    terrain: d.bounds ? [Math.round((d.bounds.maxX - d.bounds.minX) * M_PAR_UNITE), Math.round((d.bounds.maxY - d.bounds.minY) * M_PAR_UNITE)] : null,
  };
}

// ---------- description d'un candidat, une ligne, sans anglicisme ----------
function decrire(c, sig, cand, elimsC, fi, clock) {
  const p = [];
  const n = elimsC.length;
  if (n >= 2) p.push(`Série de ${n} éliminations en ${sig.serie ? sig.serie[0].duree_s : '?'} s`);
  else if (n === 1) p.push('Élimination');
  const obj = (sig.objectif || [])[0];
  if (obj) {
    const lib = { capture_de_drapeau: 'Capture de drapeau', retour_de_drapeau: 'Retour de drapeau', elimination_du_porteur: 'Élimination du porteur du drapeau',
      vol_de_drapeau: 'Vol de drapeau', zone_prise: 'Prise de zone', zone_securisee: 'Zone sécurisée', portage_long_sans_capture: 'Long portage de drapeau sans capture' }[obj.action];
    p.push(n ? `avec ${lib.toLowerCase()}` : lib);
    if (obj.portage_s) p[p.length - 1] += ` (portage de ${obj.portage_s} s)`;
  }
  const veh = (sig.vehicule || []).find((v) => v.type === 'destruction');
  if (veh) p.push(`${p.length ? 'et ' : ''}destruction d'un véhicule${veh.occupants_elimines ? ` (${veh.occupants_elimines} occupant${veh.occupants_elimines > 1 ? 's' : ''} éliminé${veh.occupants_elimines > 1 ? 's' : ''})` : ''}`);
  const dec = (sig.point_decisif || [])[0];
  if (dec) p.push(`${p.length ? 'qui est ' : 'Point '}${dec.type === 'changement_de_meneur' ? 'celui qui change le meneur du score' : 'le dernier point du vainqueur'}`);
  const det = [];
  if (sig.vie_basse) { const v = sig.vie_basse.map((x) => x.bouclier).filter((x) => x != null); det.push(v.length ? `bouclier à ${Math.round(Math.min(...v) * 100)} %` : 'vie entamée'); }
  if (sig.rapport_de_force) { const s = sig.rapport_de_force.reduce((a, b) => (b.adversaires_proches > a.adversaires_proches ? b : a)); det.push(`${s.allies_proches + 1} contre ${s.adversaires_proches} à proximité`); }
  if (sig.distance) det.push(`à ${Math.max(...sig.distance.map((x) => x.metres))} m`);
  if (sig.arme) det.push(`à l'arme « ${sig.arme[0].arme} »`);
  if (sig.equipement) { const t = new Set(sig.equipement.flatMap((e) => e.usages.map((u) => u.type))); const l = []; if (t.has('grappin')) l.push('au grappin'); if (t.has('poussee')) l.push('après une projection de la victime'); if (t.has('equipement_actif')) l.push('avec un équipement actif'); det.push(l.join(', ')); }
  if (sig.vehicule && sig.vehicule.some((v) => v.type === 'a_bord')) det.push('depuis un véhicule');
  if (sig.medaille) det.push(`médaille${sig.medaille.length > 1 ? 's' : ''} ${[...new Set(sig.medaille.map((m) => `« ${m.nom} »`))].join(', ')}`);
  let t = p.join(' ');
  if (det.length) t += (t ? ', ' : '') + det.join(', ');
  const m = (sig.moment_du_match || [])[0];
  if (m) { const l = []; if (m.serre) l.push('score serré'); if (m.fin_de_partie) l.push('fin de partie'); if (m.derniere_minute) l.push('dernière minute'); if (m.prolongation) l.push('prolongation'); t += ` (${l.join(', ')})`; }
  if (!t) t = 'Moment à vérifier';
  return t.charAt(0).toUpperCase() + t.slice(1) + '.';
}

// ---------- programme principal ----------
function main() {
  const debut = performance.now();
  const cartes = cartesParIdCourt();
  const candidatsListe = choisirCandidats();
  const retenus = [], ecartes = [];
  const matchs = [];
  const ids = [];
  const tempsParMatch = [];
  let rssMax = 0;

  for (const c of candidatsListe) {
    if (retenus.length >= N) break;
    const f = path.join(DOSSIER_ARTEFACTS, c.id + '.json.gz');
    if (!fs.existsSync(f)) { ecartes.push({ raison: 'artefact absent' }); continue; }
    const t0 = performance.now();
    let d = JSON.parse(zlib.gunzipSync(fs.readFileSync(f)).toString('utf8'));
    const tLecture = performance.now() - t0;
    const t1 = performance.now();
    const r = analyser(d, c.id, cartes);
    const tCalcul = performance.now() - t1;
    const matchId = d.matchId;
    const octets = fs.statSync(f).size;
    d = null;
    if (global.gc) global.gc();
    rssMax = Math.max(rssMax, process.resourceUsage().maxRSS / 1024);
    if (!r || r.ecart) { ecartes.push({ raison: r ? r.ecart : 'joueur actif absent du roster' }); continue; }
    const idx = retenus.length + 1;
    const n2 = String(idx).padStart(2, '0');
    r.candidats.forEach((x, i) => { x.id = `M${n2}-C${String(i + 1).padStart(2, '0')}`; });
    const dateProxy = c.mtime ? new Date(c.mtime).toISOString().slice(0, 16).replace('T', ' ') : null;
    retenus.push(c.id);
    ids.push({ index: idx, id_court: c.id, match_id: matchId });
    tempsParMatch.push({ index: idx, lecture_ms: Math.round(tLecture), calcul_ms: Math.round(tCalcul), octets_compresses: octets });
    matchs.push({
      index: idx,
      nom: `Match ${n2} : ${r.carte || (r.terrain ? `terrain ${r.terrain[0]} x ${r.terrain[1]} m` : 'terrain inconnu')}, ${r.mode}, film du ${dateProxy || 'date inconnue'}`,
      carte: r.carte, terrain_m: r.terrain, mode: r.mode, mode_source: r.modeSource,
      date_film_telecharge_approx: dateProxy,
      date_du_match: null,
      duree_s: r.dureeS, nb_joueurs: r.nbRoster, objectif_score: r.objectif, horloge_etablie: r.horlogeOk,
      candidats: r.candidats,
      comptes: {
        total: r.candidats.length,
        joueur_actif: r.candidats.filter((x) => x.joueur === 'Joueur actif').length,
        par_signal: Object.fromEntries(SIGNAUX.map((s) => [s, r.candidats.filter((x) => x.signaux.some((q) => q.nom === s)).length])),
        par_signal_joueur_actif: Object.fromEntries(SIGNAUX.map((s) => [s, r.candidats.filter((x) => x.joueur === 'Joueur actif' && x.signaux.some((q) => q.nom === s)).length])),
      },
      lectures: { ...r.stats, medailles: r.nbMedailles, objets_absents: r.objetsAbsents, p90_densite: r.p90 },
    });
  }

  const dureeS = (performance.now() - debut) / 1000;
  const rssFinal = process.resourceUsage().maxRSS / 1024;
  const meta = {
    genere_par: 'detecteur_large.js (item 0.1, jetable)',
    selection: LISTE ? 'liste fournie' : 'les plus recents par date de modification du manifeste de film (approximation : le rejeu ne porte pas la date du match)',
    nb_matchs: matchs.length, ecartes: ecartes.length, ecartes_detail: ecartes.length ? ecartes.map((e) => e.raison).join(' ; ') : 'aucun',
    duree_totale_s: r1(dureeS), memoire_pic_mo: Math.round(Math.max(rssMax, rssFinal)),
    temps_moyen_lecture_ms: Math.round(tempsParMatch.reduce((a, b) => a + b.lecture_ms, 0) / (tempsParMatch.length || 1)),
    temps_moyen_calcul_ms: Math.round(tempsParMatch.reduce((a, b) => a + b.calcul_ms, 0) / (tempsParMatch.length || 1)),
    temps_max_calcul_ms: Math.max(0, ...tempsParMatch.map((x) => x.calcul_ms)),
    reglages: { SEUIL_BOUCLIER, SEUIL_DISTANCE_M, RAYON_ARENE_M, RAYON_GRANDE_BATAILLE_M, FENETRE_FUSION_S, MARGE_AVANT_S, MARGE_APRES_S, SEUIL_PORTAGE_S, SERRE_RATIO, FIN_RATIO, DERNIERE_MINUTE_S },
    temps_par_match: tempsParMatch,
  };
  fs.writeFileSync(path.join(SORTIE, 'candidats.json'), JSON.stringify({ meta, matchs }, null, 1) + '\n');
  fs.writeFileSync(path.join(SORTIE, 'ids.local.json'), JSON.stringify(ids, null, 1) + '\n');
  fs.writeFileSync(path.join(SORTIE, 'candidats.md'), rapportMd(meta, matchs));
  console.log(`ok : ${matchs.length} matchs, ${(dureeS).toFixed(1)} s, pic ${meta.memoire_pic_mo} Mo`);
}

function stat(v) { const s = [...v].sort((a, b) => a - b); return { min: s[0], med: mediane(s), max: s[s.length - 1] }; }

function rapportMd(meta, matchs) {
  const L = [];
  L.push('# Détecteur large : moments candidats', '');
  L.push(`Sortie jetable de l'item 0.1. ${meta.nb_matchs} matchs, aucun seuil de qualité : chaque signal se déclenche sur un critère large et sa valeur brute est rangée dans \`candidats.json\`.`, '');
  L.push('## Sélection des matchs', '');
  L.push('Les identifiants des matchs sont dans `ids.local.json`, fichier LOCAL qui ne doit pas être versionné (un `.gitignore` du dossier l exclut).', '');
  L.push(`Sélection : ${meta.selection}. Écartés : ${meta.ecartes_detail}. La date du match n'existe pas dans le rejeu : les dates ci-dessous sont celles du **film téléchargé**, approximatives, et plusieurs films ont le même jour (téléchargement groupé).`, '');
  L.push('## Mesures de la passe', '');
  L.push(`- Durée totale : ${meta.duree_totale_s} s pour ${meta.nb_matchs} matchs (lecture moyenne ${meta.temps_moyen_lecture_ms} ms, détection moyenne ${meta.temps_moyen_calcul_ms} ms, maximum ${meta.temps_max_calcul_ms} ms).`);
  L.push(`- Pic de mémoire du processus : ${meta.memoire_pic_mo} Mo.`, '');
  const tot = matchs.map((m) => m.comptes.total), act = matchs.map((m) => m.comptes.joueur_actif);
  const st = stat(tot), sa = stat(act);
  L.push('## Candidats par match', '');
  L.push(`- Tous les joueurs du film : minimum ${st.min}, médiane ${st.med}, maximum ${st.max}.`);
  L.push(`- Joueur actif seul : minimum ${sa.min}, médiane ${sa.med}, maximum ${sa.max}.`, '');
  L.push('## Signaux : nombre de candidats où chacun s\'est déclenché (30 matchs)', '');
  L.push('| Signal | Tous les joueurs | Joueur actif |', '|---|---:|---:|');
  for (const s of SIGNAUX) L.push(`| ${s} | ${matchs.reduce((a, m) => a + m.comptes.par_signal[s], 0)} | ${matchs.reduce((a, m) => a + m.comptes.par_signal_joueur_actif[s], 0)} |`);
  L.push('');
  L.push('## Les matchs, du plus riche au plus pauvre en candidats du joueur actif', '');
  L.push('| Rang | Match | Joueur actif | Tous | ' + SIGNAUX.join(' | ') + ' |', '|---:|---|---:|---:|' + SIGNAUX.map(() => '---:').join('|') + '|');
  [...matchs].sort((a, b) => b.comptes.joueur_actif - a.comptes.joueur_actif || b.comptes.total - a.comptes.total).forEach((m, i) => {
    L.push(`| ${i + 1} | ${m.nom} (${m.nb_joueurs} joueurs, ${Math.floor(m.duree_s / 60)}:${String(Math.round(m.duree_s % 60)).padStart(2, '0')}) | ${m.comptes.joueur_actif} | ${m.comptes.total} | ` + SIGNAUX.map((s) => m.comptes.par_signal_joueur_actif[s]).join(' | ') + ' |');
  });
  L.push('', 'Les colonnes de signaux comptent les candidats du joueur actif.', '');
  L.push('## Détail par match', '');
  for (const m of matchs) {
    L.push(`### ${m.nom}`, '');
    L.push(`${m.nb_joueurs} joueurs, ${Math.floor(m.duree_s / 60)}:${String(Math.round(m.duree_s % 60)).padStart(2, '0')}, ${m.comptes.total} candidats dont ${m.comptes.joueur_actif} pour le joueur actif. Mode : ${m.mode_source}.`, '');
    const parS = SIGNAUX.filter((s) => m.comptes.par_signal[s]).map((s) => `${s} ${m.comptes.par_signal[s]}`);
    L.push(`Par signal (tous joueurs) : ${parS.join(', ') || 'aucun'}.`, '');
    const av = m.candidats.filter((c) => c.joueur === 'Joueur actif');
    if (av.length) {
      L.push('Joueur actif :', '');
      for (const c of av) L.push(`- ${c.id} ${c.debut} à ${c.fin} (${c.duree_s} s) [${c.signaux.map((s) => s.nom).join(', ')}] ${c.description}`);
      L.push('');
    }
  }
  return L.join('\n') + '\n';
}

main();
