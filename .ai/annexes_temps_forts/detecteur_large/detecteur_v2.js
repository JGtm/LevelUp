#!/usr/bin/env node
// Detecteur v2 JETABLE de temps forts (item 0.1 du plan des temps forts, deuxieme ronde).
//
// Difference avec detecteur_large.js (ronde 1, conserve) : on ne liste plus tout, on CLASSE et on COUPE.
// Pour le joueur actif seul, des moments marquants (environ 5 par match), le meilleur d'abord.
//
// REPRIS DE LEVELUP (portage fidele, JS jetable ; le code Go fait foi) :
//   - analysis/temporal/engagement_curve.go:46-103 (buildEngagementCurve) : fenetre glissante CENTREE de
//     90 s (engagement_score.go:30 DefaultWindowSeconds), echantillonnage 10 s (:34), rythme = somme des POIDS
//     des evenements / (fenetre en minutes) ; lobby = / nombre de joueurs ; extractWeightedPoints :105-114.
//   - analysis/temporal/engagement_calibration.go:34-36 DefaultEventWeights : objectif 1.5, assistance 0.5,
//     mort 0.0 (jamais comptee), defaut (frag, medaille) 1.0.
//   - analysis/temporal/engagement_score.go:~227 computeMatchIntensity : evenements du lobby / joueurs / minutes
//     (descripteur de chaos du match, brut, sans poids).
//   - analysis/narrative/intensity.go:44-110 ComputeMatchIntensityProfiles (N=10 tranches RELATIVES a la duree,
//     evenements bruts) et :117-135 NormalizeIntensityBuckets (valeur / maximum du profil).
// NON REPRIS : le score d'engagement lui-meme (residu joueur - attendu, percentile sur historique) : il juge la
// forme d'un joueur sur des dizaines de matchs, pas la valeur d'un instant.
//
// EMPRUNTS A csstat (docs/highlights-pipeline.md, idees seulement, aucun code) :
//   - score par frag, base 10 + bonus (section 2.3A) ; filtre d'admission : un frag nu ne fait pas un moment ;
//   - groupement avec rupture dure (la mort entre deux frags casse la serie, 2.2B) et ecart tolere ALLONGE par la
//     valeur du frag precedent (x1,5 si score >= 50, x1,25 si >= 30, plafond absolu, 2.3B) ;
//   - bonus de serie 2/3/4/5+ (3.2) ; bonus 1 contre X (3.3, ici adversaires proches contre allies proches) ;
//   - bonus de distance (3.4D) ; multiplicateur de moment du match (3.4C : ecart serre ET peu de points restants) ;
//   - score final par moment, seuil minimal, fusion de voisins seulement si le plus faible a >= 70 % du seuil (4.4) ;
//   - bornes dynamiques : avant/apres allonges par l'intensite normalisee (4.3).
//   NON PRIS : phases de manche (ouverture/mi/fin : pas de manches ici), rechargement, economie, tirs, VDM.
//
// Usage : ACTIF_XUID=<xuid> node --expose-gc detecteur_v2.js [--liste id8,...] [--sortie <dossier>]
// Lecture seule des artefacts. Aucun nom de joueur ni xuid dans les sorties.
'use strict';
const fs = require('fs');
const path = require('path');
const zlib = require('zlib');
const { performance } = require('perf_hooks');

const argv = process.argv.slice(2);
const opt = (k, d) => { const i = argv.indexOf('--' + k); return i >= 0 ? argv[i + 1] : d; };
const RACINE = path.resolve(__dirname, '../../..');
const DOSSIER_ARTEFACTS = opt('artefacts', path.join(RACINE, 'data/cache/replays/halo_infinite'));
const FICHIER_CARTES = opt('cartes', path.join(RACINE, 'data/titles/halo_infinite/reference/map_positions_jouees.json'));
const SORTIE = opt('sortie', __dirname);
const ACTIF = String(process.env.ACTIF_XUID || '').replace(/\D/g, '');
if (!ACTIF) { console.error('ACTIF_XUID manquant'); process.exit(2); }

// ---------- reglages ----------
const M_PAR_UNITE = 3.048;
const NB_MAX = 5;                 // moments gardes par match
const SCORE_MIN = 30;             // seuil minimal d'un moment (csstat MinScore, regle sur les donnees)
const NOTABLE_MIN = 15;           // points de caracteristiques notables pour qu'un moment existe
const BASE_KILL = 10;             // csstat 2.3A
const GAP_BASE_S = 6, GAP_MAX_S = 12;           // ecart entre deux actes du meme enchainement
const PRE_S = 3, POST_S = 2;
const SEUIL_BOUCLIER_ZERO = 0.02;
const SEUIL_DISTANCE_M = 30, SEUIL_DISTANCE_FORTE_M = 50; // 30 m : modificateur ; 50 m : notable (12 % puis 4 % des frags mesures)
const RAYON_ARENE_M = 18, RAYON_GRANDE_BATAILLE_M = 24;
const SEUIL_PORTAGE_S = 15;
const FENETRE_ARME_S = 2, FENETRE_POUSSEE_S = 3;
const FENETRE_ENGAGEMENT_S = 90, ECHANTILLON_S = 10;
const POIDS = { objectif: 1.5, assistance: 0.5, mort: 0.0, defaut: 1.0 };
const NB_TRANCHES = 10;
const POIDS_INTENSITE = 15;       // points x intensite locale normalisee [0..1]
let SEUIL_INTENSITE_LOCALE = 0.5; // remplace en main par la mediane de l'intensite locale des enchainements du joueur actif
const ECART_MIN_ENTRE_MOMENTS_S = 12;
const RARE_ARME = /empaleur|hydra|cr[ée]mateur|ravageur|combustible|fusil [ée]lectrique|sword|hammer|skewer/i;
// Occurrences de chaque medaille parmi les 1174 medailles des 30 matchs de la ronde 1 (a refaire en 0.3).
// Rare = au plus 17 occurrences (1,5 %) ; tres rare = au plus 5. Les medailles de serie (Triple, Overkill,
// Frenzy) sont exclues : le bonus de serie les couvre deja.
const MEDAILLES_COMPTE = { 117: 17, 91: 17, 65: 15, 36: 7, 168: 7, 78: 7, 100: 7, 88: 6, 72: 6, 38: 6, 75: 6, 79: 46, 108: 45, 141: 43, 109: 37, 131: 33, 74: 32, 71: 27, 98: 24, 135: 21, 134: 20, 140: 20, 32: 20, 121: 5, 110: 5, 156: 4, 106: 4,
  101: 4, 165: 4, 62: 3, 103: 3, 85: 3, 99: 3, 73: 3, 153: 2, 111: 2, 151: 1, 81: 1, 130: 1, 112: 1, 94: 1, 125: 1, 107: 1, 86: 1, 89: 1, 84: 1, 115: 1 };
// Noms francais des medailles (table medal_translations de metadata.duckdb, lue en lecture seule, appariee par nom anglais).
const MEDAILLES_FR = {"360":"360","Double Kill":"Double frag","Reversal":"Revirement","Gunslinger":"Flingueur","Killing Spree":"Folie meurtrière","From the Grave":"Frag d'outre-tombe","Back Smack":"Par derrière","No Scope":"Tir au jugé","Killjoy":"Abats, joie","Marksman":"Tireur d'élite","Snipe":"Sniper","Yard Sale":"Déstockage","Perfect":"Parfait","Last Shot":"Chargeur vide","Boxer":"Boxeur","Rifleman":"Tirailleur","Stick":"Collage","Quick Draw":"Plus vite que votre ombre","Off the Rack":"Rodage","Shot Caller":"Décisionnaire","Steaktacular":"À table","Triple Kill":"Triple frag","Guardian Angel":"Ange gardien","Odin's Raven":"Corbeau d'Odin","Wingman":"Ailier","Stopped Short":"Interception","Counter-snipe":"Sniper snipé","Sharpshooter":"Tireur d'élite","Whiplash":"Élan brisé","Harpoon":"Harponneur","Bomber":"Bombardier","Goal Line Stand":"Prise de risque","Warrior":"Guerrier","Bank Shot":"Ricochet","Splatter":"Écrasement","Hail Mary":"Belle cloche","Kong":"Kong","Breacher":"Déblayage","Spotter":"Œil de lynx","Sneak King":"Furet","Bulltrue":"Sur le fil","Tag & Bag":"Marqueur","Grenadier":"Grenadier","Clock Stop":"Coup d'arrêt","Overkill":"À la chaîne","Fire & Forget":"Tirer et oublier","Killing Frenzy":"Massacre","Always Rotating":"Zonard","Bodyguard":"Garde du corps","Hold This":"Jonglage","Ballista":"Empaleur","Remote Detonation":"Grenadier","Fastball":"Boulet de canon","Nade Shot":"Finisseur","Cluster Luck":"La chance","Mind the Gap":"Attention à la marche !","Boom Block":"As de la parade","Achilles Spine":"Talon d'Achille"};
const MEDAILLES_DE_SERIE = new Set([1, 2, 10, 0]);

const OBJ_NOMS = { flagCaptureScore: 'capture_de_drapeau', flagReturnScore: 'retour_de_drapeau', flagRunnerKillScore: 'elimination_du_porteur',
  flagStealScore: 'vol_de_drapeau', areaCapturedContributingPlayerResponse: 'zone_prise', areaSecuredPlayerResponse: 'zone_securisee',
  ghostDestroyResponse: 'vehicule_detruit', ghostHijackResponse: 'vehicule_pris' };
const OBJ_POINTS = { capture_de_drapeau: 40, retour_de_drapeau: 12, elimination_du_porteur: 15, vol_de_drapeau: 6, zone_prise: 5,
  zone_securisee: 8, vehicule_detruit: 12, vehicule_pris: 8 };
// Seuls ces actes comptent comme "notables" a eux seuls ; zone_prise/securisee ne le sont que dans un match serre.
const OBJ_NOTABLES = new Set(['capture_de_drapeau', 'retour_de_drapeau', 'elimination_du_porteur', 'vehicule_detruit']);

const num = (x) => String(x == null ? '' : x).replace(/\D/g, '');
const arr = (x) => (Array.isArray(x) ? x : []);
const r1 = (x) => Math.round(x * 10) / 10;
function dernierAvant(a, t, cle = 't') { let lo = 0, hi = a.length - 1, res = -1; while (lo <= hi) { const m = (lo + hi) >> 1; if (a[m][cle] <= t) { res = m; lo = m + 1; } else hi = m - 1; } return res; }
function mediane(v) { if (!v.length) return null; const s = [...v].sort((a, b) => a - b); const m = s.length >> 1; return s.length % 2 ? s[m] : (s[m - 1] + s[m]) / 2; }

function cartesParIdCourt() {
  const out = {};
  try { const j = JSON.parse(fs.readFileSync(FICHIER_CARTES, 'utf8')); for (const m of Object.values(j.maps || {})) for (const id of arr(m.matchs)) out[id] = m.carte; } catch (e) { /* facultatif */ }
  return out;
}
function libelleMode(d) {
  const pref = new Set();
  for (const o of arr(d.rules && d.rules.options)) if (o.name) pref.add(o.name.split('_')[0]);
  if (pref.has('CTFOptions') || arr(d.flagCarries).length) return 'Capture du drapeau';
  if (pref.has('StrongholdsOptions') || arr(d.zoneStates).length) return 'Bases';
  return 'Assassin';
}

// ---------- portage de LevelUp : courbe d'engagement et intensite ----------
// events : [{ms, w}] ; renvoie les echantillons {ms, pace} (engagement_curve.go:46-103, sans l'attendu).
function courbe(events, n, finMs) {
  const demi = (FENETRE_ENGAGEMENT_S * 1000) / 2, fenMin = FENETRE_ENGAGEMENT_S / 60;
  const pts = []; const nPts = Math.floor(finMs / (ECHANTILLON_S * 1000)) + 1;
  for (let i = 0; i < nPts; i++) {
    const t = i * ECHANTILLON_S * 1000; let somme = 0;
    for (const e of events) if (e.ms >= t - demi && e.ms <= t + demi) somme += e.w;
    pts.push({ ms: t, pace: n > 0 ? somme / n / fenMin : 0 });
  }
  return pts;
}
// intensity.go:44-110 : N tranches relatives a la duree, evenements bruts ; :117-135 normalisation par le maximum.
function profilTranches(msEvenements, dureeMs, nb = NB_TRANCHES) {
  const b = new Array(nb).fill(0);
  for (const t of msEvenements) { let k = dureeMs > 0 ? Math.floor((nb * t) / dureeMs) : 0; k = Math.max(0, Math.min(nb - 1, k)); b[k]++; }
  const mx = Math.max(0, ...b);
  return { buckets: b, norm: b.map((v) => (mx ? v / mx : 0)) };
}

function analyser(d, idCourt, cartes) {
  const fi = d.frameIntervalMs || 33;
  const origine = d.originMs, t0Film = d.t0FilmMs;
  const horlogeOk = Number.isFinite(origine) && Number.isFinite(t0Film);
  const decalage = horlogeOk ? origine - t0Film : 0;
  const msJeu = (f) => f * fi + decalage;
  const mmss = (s) => `${Math.floor(Math.max(s, 0) / 60)}:${String(Math.floor(Math.max(s, 0) % 60)).padStart(2, '0')}`;
  const clock = (f) => mmss(Math.floor(msJeu(f) / 1000));
  const S = (s) => Math.round((s * 1000) / fi);

  const roster = arr(d.roster);
  const equipeActif = (roster.find((r) => num(r.xuid) === ACTIF) || {}).team;
  if (equipeActif === undefined) return null;
  const presenceActif = arr((roster.find((r) => num(r.xuid) === ACTIF) || {}).presence).reduce((a, p) => a + (p.to - p.from), 0);
  if (presenceActif * fi < 60000) return { ecart: 'joueur actif présent moins d une minute' };
  const equipeDe = new Map(roster.map((r) => [num(r.xuid), r.team]));
  const nJoueurs = roster.length;

  // pistes
  const pistes = arr(d.tracks).map((t) => { const pts = arr(t.points); return { slot: t.slot, team: t.team, xuid: num(t.xuid), pts, deb: t.startFrame ?? (pts.length ? pts[0].t : 0), fin: t.endFrame ?? (pts.length ? pts[pts.length - 1].t : 0) }; }).filter((p) => p.pts.length);
  const pistesDe = new Map(), slotsDe = new Map();
  for (const p of pistes) { if (!pistesDe.has(p.xuid)) pistesDe.set(p.xuid, []); pistesDe.get(p.xuid).push(p); if (!slotsDe.has(p.xuid)) slotsDe.set(p.xuid, new Set()); slotsDe.get(p.xuid).add(p.slot); }
  const pisteA = (x, t, tol = 3) => (pistesDe.get(x) || []).find((p) => t >= p.deb - tol && t <= p.fin + tol) || null;
  const posA = (p, t) => { if (!p) return null; const i = dernierAvant(p.pts, t); if (i < 0 || t - p.pts[i].t > 60) return null; return p.pts[i]; };
  const vitalsParSlot = new Map();
  for (const v of arr(d.vitals)) { if (!vitalsParSlot.has(v.slot)) vitalsParSlot.set(v.slot, []); vitalsParSlot.get(v.slot).push(v); }
  for (const a of vitalsParSlot.values()) a.sort((x, y) => x.t - y.t);
  const lireVitals = (slot, t) => { const a = vitalsParSlot.get(slot); if (!a) return null; const i = dernierAvant(a, t); return i < 0 ? null : { sh: a[i].sh, hp: a[i].hp }; };
  const lirePoints = (p, t) => {
    if (!p) return null; let sh, hp;
    for (let k = dernierAvant(p.pts, t); k >= 0 && (sh === undefined || hp === undefined); k--) { if (sh === undefined && p.pts[k].sh !== undefined) sh = p.pts[k].sh; if (hp === undefined && p.pts[k].hp !== undefined) hp = p.pts[k].hp; }
    return sh === undefined && hp === undefined ? null : { sh, hp };
  };
  const nomArme = (w) => { if (!w) return null; const L = d.weaponLabels || {}; const e = L[w] || L[String(w).slice(0, 10)] || L[String(w).slice(0, 10).toUpperCase()]; return e ? { fr: e.fr || e.en, en: e.en || e.fr } : null; };
  const degats = arr(d.damage).slice().sort((a, b) => a.t - b.t);
  const coups = arr(d.hits).slice().sort((a, b) => a.t - b.t);

  // score, horloge
  const totaux = arr(d.scoreTimeline && d.scoreTimeline.teams).map((t) => ({ id: t.teamId, total: arr(t.total).slice().sort((a, b) => a.t - b.t) }));
  const objectif = (d.scoreTimeline && d.scoreTimeline.targetScore) || null;
  const scoreA = (t) => totaux.map((x) => { const i = dernierAvant(x.total, t); return { id: x.id, v: i < 0 ? 0 : x.total[i].v }; });
  const monEtAutre = (t) => { const s = scoreA(t); const m = s.find((x) => x.id === equipeActif); const o = s.filter((x) => x.id !== equipeActif).sort((a, b) => b.v - a.v)[0]; return { mine: m ? m.v : 0, theirs: o ? o.v : 0 }; };
  const horloge = arr(d.roundClock).slice().sort((a, b) => a.t - b.t);
  // `left` DECOMPTE seulement quand `limit` > 0 ; sans limite (Bases : limit 0) il compte le temps ECOULE : pas de temps restant.
  const limiteS = horloge.length ? horloge[horloge.length - 1].limit : null;
  const restantA = (t) => { if (!(limiteS > 0)) return null; const i = dernierAvant(horloge, t); return i < 0 ? null : horloge[i].left; };
  const finale = monEtAutre(1e9);
  const victoire = finale.mine > finale.theirs;

  // ---------- evenements du lobby pour l'engagement ----------
  const elims = arr(d.eliminations).slice().sort((a, b) => a.t - b.t);
  const evLobby = []; // {ms, w}
  for (const e of elims) {
    const K = num(e.xuid), V = e.victim ? num(e.victim) : '';
    if (!V || K === V) continue;
    if (K && equipeDe.get(K) !== undefined && equipeDe.get(K) === equipeDe.get(V)) continue;
    evLobby.push({ ms: msJeu(e.t), w: POIDS.defaut });
  }
  for (const m of arr(d.medals)) evLobby.push({ ms: msJeu(m.t), w: POIDS.defaut });
  for (const a of arr(d.scoreActions)) {
    if (a.name === 'assistPersonalScore' || a.name === 'markAssistPersonalScore') evLobby.push({ ms: msJeu(a.t), w: POIDS.assistance });
    else if (OBJ_NOTABLES.has(OBJ_NOMS[a.name]) || OBJ_NOMS[a.name]) evLobby.push({ ms: msJeu(a.t), w: POIDS.objectif });
  }
  const finMs = Math.max(msJeu(d.frameCount || 0), ...evLobby.map((e) => e.ms), 1);
  const cb = courbe(evLobby, nJoueurs, finMs);
  const maxPace = Math.max(0, ...cb.map((p) => p.pace));
  const meanLobby = cb.length ? cb.reduce((a, p) => a + p.pace, 0) / cb.length : 0;
  const intensiteMatch = nJoueurs > 0 && finMs > 0 ? evLobby.length / nJoueurs / (finMs / 60000) : 0; // computeMatchIntensity
  const intensiteLocale = (f) => { if (!maxPace) return 0; const i = Math.max(0, Math.min(cb.length - 1, Math.round(msJeu(f) / (ECHANTILLON_S * 1000)))); return cb[i].pace / maxPace; };
  const profil = profilTranches(evLobby.map((e) => Math.max(e.ms, 0)), finMs);
  const tranche = (f) => Math.max(0, Math.min(NB_TRANCHES - 1, Math.floor((NB_TRANCHES * Math.max(msJeu(f), 0)) / finMs)));

  // ---------- tolerances de score (momentum, csstat 3.4C adapte) ----------
  const tol = objectif ? {
    s2: Math.max(1, Math.ceil(0.05 * objectif)), l2: Math.max(1, Math.ceil(0.08 * objectif)),
    s15: Math.max(1, Math.ceil(0.10 * objectif)), l15: Math.max(2, Math.ceil(0.16 * objectif)),
  } : null;
  function momentum(t) {
    const sc = monEtAutre(t); const rest = restantA(t);
    let mult = 1, raison = null;
    if (tol) {
      const lead = Math.max(sc.mine, sc.theirs), diff = Math.abs(sc.mine - sc.theirs), left = objectif - lead;
      if (diff <= tol.s2 && left <= tol.l2) { mult = 2; raison = 'balle_de_match'; }
      else if (diff <= tol.s15 && left <= tol.l15) { mult = 1.5; raison = 'fin_serree'; }
    }
    if (mult < 1.5 && rest != null && rest <= 60 && Math.abs(sc.mine - sc.theirs) <= (tol ? tol.s15 : 2)) { mult = 1.5; raison = 'derniere_minute_serree'; }
    // un score serre ne vaut un multiplicateur qu'en FIN de partie : moins de 3 min, ou point suivant proche de la victoire
    const lead = Math.max(sc.mine, sc.theirs);
    const late = (rest != null && rest <= 180) || (objectif && (lead / objectif >= 0.85 || objectif - lead <= tol.l2));
    if (!late) { mult = 1; raison = null; }
    return { mult, raison, late: !!late, ...sc, rest };
  }

  // ---------- actes du joueur actif ----------
  const mortsActif = elims.filter((e) => e.victim && num(e.victim) === ACTIF).map((e) => e.t);
  const actes = []; // {t, genre:'kill'|'obj', score, notable, mod, feat:{...}, info}
  const stats = { distances: [], frags: 0, bouclierZero: 0, surbouclier: 0, vieLue: 0, arme: 0, distance: 0 };
  for (const e of elims) {
    const K = num(e.xuid), V = e.victim ? num(e.victim) : null;
    if (K !== ACTIF || !V || V === K) continue;
    if (equipeDe.get(V) === equipeActif) continue;
    const t = e.t; stats.frags++;
    const pK = pisteA(K, t), pV = pisteA(V, t, 6);
    const feat = {}; const mod = {}; const info = { tete: !!e.headshot };
    // vie : surbouclier (> 100 %) n'est PAS une vie basse
    const vie = (pK && lireVitals(pK.slot, t)) || lirePoints(pK, t);
    if (vie && vie.sh !== undefined) {
      stats.vieLue++;
      if (vie.sh > 1.001) stats.surbouclier++;
      else if (vie.sh <= SEUIL_BOUCLIER_ZERO) { stats.bouclierZero++; mod.vie_basse = (vie.hp !== undefined && vie.hp < 0.5) ? 10 : 4; info.bouclier_zero = true; }
    }
    // rapport de force
    const pa = posA(pK, t);
    if (pa) {
      let adv = 0, alli = 0; const rayon = roster.length > 12 ? RAYON_GRANDE_BATAILLE_M : RAYON_ARENE_M;
      for (const p of pistes) {
        if (p === pK || p.xuid === K || p.xuid === V || t < p.deb || t > p.fin) continue;
        const q = posA(p, t); if (!q) continue;
        if (Math.hypot(q.x - pa.x, q.y - pa.y, q.z - pa.z) * M_PAR_UNITE > rayon) continue;
        if (p.team === pK.team) alli++; else adv++;
      }
      if (adv >= 2 && adv > alli) { feat.rapport_de_force = adv >= 4 ? 40 : adv === 3 ? 25 : 15; info.adversaires = adv; info.allies = alli; }
    }
    // distance
    if (pa && pV) { const q = posA(pV, t); if (q) { stats.distance++; const dm = Math.hypot(q.x - pa.x, q.y - pa.y, q.z - pa.z) * M_PAR_UNITE; info.distance_m = r1(dm); stats.distances.push(Math.round(dm)); if (dm >= 60) feat.distance = 22; else if (dm >= SEUIL_DISTANCE_FORTE_M) feat.distance = 15; else if (dm >= SEUIL_DISTANCE_M) mod.distance_30 = 8; } }
    // arme (modificateur, pas notable seul)
    let w = null;
    const sK = slotsDe.get(K) || new Set(), sV = slotsDe.get(V) || new Set();
    for (let i = dernierAvant(degats, t); i >= 0 && t - degats[i].t <= S(FENETRE_ARME_S); i--) { const g = degats[i]; if (sK.has(g.by) && sV.has(g.slot) && g.w) { w = g.w; break; } }
    if (!w) for (let i = dernierAvant(coups, t); i >= 0 && t - coups[i].t <= S(FENETRE_ARME_S); i--) { const h = coups[i]; if (num(h.shooter) === K && num(h.victim) === V && h.w) { w = h.w; break; } }
    if (w) { stats.arme++; const n = nomArme(w); info.arme = n && n.fr; if (n && RARE_ARME.test(`${n.en || ''} ${n.fr || ''}`)) mod.arme_rare = 8; }
    // equipement (modificateur)
    for (const g of arr(d.grappleLines)) if (sK.has(g.slot) && t >= g.t0 && t <= g.t1 + S(2)) { mod.equipement = 3; info.grappin = true; break; }
    for (const k of arr(d.knockbacks)) if (sK.has(k.by) && sV.has(k.slot) && t >= k.t && t - k.t <= S(FENETRE_POUSSEE_S)) { mod.equipement = 3; info.poussee = true; break; }
    if (e.headshot) mod.tete = 3;
    actes.push({ t, genre: 'kill', feat, mod, info });
  }
  // objectifs
  const carries = [];
  for (const f of arr(d.flagCarries)) for (const s of arr(f.spans)) if (s.state === 'carried' && s.xuid && num(s.xuid) === ACTIF) carries.push(s);
  for (const a of arr(d.scoreActions)) {
    if (num(a.xuid) !== ACTIF) continue;
    const nom = OBJ_NOMS[a.name]; if (!nom) continue;
    const feat = {}; const info = { action: nom };
    if (nom === 'capture_de_drapeau') {
      const fin = carries.filter((s) => s.t1 <= a.t + 30 && s.t1 >= a.t - 120).sort((x, y) => y.t1 - x.t1)[0];
      if (fin) { let deb = fin.t0; for (const s of carries.sort((x, y) => y.t1 - x.t1)) if (s.t1 <= deb && deb - s.t1 <= S(5) && s.t1 > deb - S(120)) deb = s.t0; info.portage_s = r1((a.t - deb) * fi / 1000); if (info.portage_s >= SEUIL_PORTAGE_S) feat.portage_long = 8; }
    }
    feat.objectif = OBJ_POINTS[nom];
    actes.push({ t: a.t, genre: 'obj', feat, mod: {}, info, nom });
  }
  actes.sort((a, b) => a.t - b.t);

  // medailles de l'actif
  const medaillesActif = arr(d.medals).filter((m) => num(m.xuid) === ACTIF).map((m) => ({ t: m.t, id: m.id, nom: m.name }));

  // ---------- point decisif (moments cles du score) ----------
  const flips = []; // tous les changements de meneur du match
  if (totaux.length >= 2 && objectif) {
    const pts = []; for (const x of totaux) for (const p of x.total) pts.push({ t: p.t, id: x.id }); pts.sort((a, b) => a.t - b.t);
    let meneur = null;
    for (const p of pts) {
      const s = scoreA(p.t).sort((a, b) => b.v - a.v);
      const nm = s[0].v > s[1].v ? s[0].id : null;
      if (nm !== null && meneur !== null && nm !== meneur) flips.push({ t: p.t, equipe: nm, lead: s[0].v });
      if (nm !== null) meneur = nm;
    }
  }
  const dernierFlip = flips.length ? flips[flips.length - 1] : null;
  const clutchDe = (a) => { // un acte du joueur actif qui marque (frag, capture) et change l'issue
    if (!objectif || !tol) return null;
    if (!(a.genre === 'kill' || a.nom === 'capture_de_drapeau')) return null;
    const av = monEtAutre(a.t - 1), ap = monEtAutre(a.t + S(0.5));
    if (ap.mine === av.mine) return null; // l'acte n'a pas marque pour son equipe
    const margeAvant = av.theirs - av.mine;
    const o = { avant: [av.mine, av.theirs], apres: [ap.mine, ap.theirs] };
    if (ap.mine >= objectif && victoire) {
      const serre = (ap.mine - ap.theirs) <= Math.max(2, tol.s15);
      return { type: 'point_de_la_victoire', serre, bonus: serre ? 40 : 0, ...o };
    }
    if (av.mine <= av.theirs && ap.mine > ap.theirs && margeAvant <= tol.s15 && ap.mine / objectif >= 0.5 && victoire) {
      const dernier = dernierFlip && dernierFlip.t === a.t;
      const final = ap.mine / objectif >= 0.7;
      return { type: av.mine === av.theirs ? 'prise_de_l_avantage' : 'retournement', dernier_changement: !!dernier, bonus: dernier ? 35 : (final ? 20 : 12), ...o };
    }
    return null;
  };
  const statClutch = { pointFinalActif: 0, pointFinalActifSerre: 0, margesFinales: Math.abs(finale.mine - finale.theirs), flips: flips.length, flipsSerresFin: 0, flipsActif: 0, flipsActifVictoire: 0, flipsEquipeActif: 0 };
  for (const f of flips) {
    const proche = actes.find((a) => Math.abs(a.t - f.t) <= 2);
    const av = monEtAutre(f.t - 1); const serre = tol && Math.abs(av.mine - av.theirs) <= tol.s15 && f.lead / objectif >= 0.5;
    if (serre) { statClutch.flipsSerresFin++; if (f.equipe === equipeActif) statClutch.flipsEquipeActif++; if (proche && f.equipe === equipeActif) { statClutch.flipsActif++; if (victoire) statClutch.flipsActifVictoire++; } }
  }

  for (const a of actes) { const c = clutchDe(a); if (c && c.type === 'point_de_la_victoire') { statClutch.pointFinalActif++; if (c.serre) statClutch.pointFinalActifSerre++; } }

  // ---------- contexte juste avant ----------
  const zones = arr(d.zoneStates).map((z) => ({ lettre: String.fromCharCode(65 + (z.letterRank || 0)), spans: arr(z.spans).slice().sort((a, b) => a.t0 - b.t0) }));
  const portages = [];
  for (const f of arr(d.flagCarries)) for (const s of arr(f.spans)) if (s.state === 'carried' && s.xuid) portages.push({ t0: s.t0, equipe: equipeDe.get(num(s.xuid)) });
  const actionsObj = arr(d.scoreActions).filter((a) => a.name === 'flagCaptureScore' && equipeDe.get(num(a.xuid)) !== undefined);
  function avant(t) {
    const phrases = [];
    for (const z of zones) {
      for (let i = 1; i < z.spans.length; i++) {
        const s = z.spans[i], p = z.spans[i - 1];
        if (s.t0 <= t && s.t0 >= t - S(25) && s.owner !== p.owner) {
          if (p.owner === equipeActif && s.owner !== equipeActif) phrases.push(`après la perte de la zone ${z.lettre}`);
          else if (s.owner === equipeActif) phrases.push(`après la prise de la zone ${z.lettre}`);
        }
      }
    }
    const capAdv = actionsObj.filter((a) => a.t <= t && a.t >= t - S(30) && equipeDe.get(num(a.xuid)) !== equipeActif).sort((a, b) => b.t - a.t)[0];
    if (capAdv) phrases.push(`après une capture adverse ${Math.round((t - capAdv.t) * fi / 1000)} s plus tôt`);
    else {
      const vol = portages.filter((p) => p.t0 <= t && p.t0 >= t - S(20) && p.equipe !== undefined).sort((a, b) => b.t0 - a.t0)[0];
      if (vol) phrases.push(vol.equipe === equipeActif ? 'alors que son équipe vient de prendre le drapeau adverse' : 'alors que le drapeau de son équipe vient d’être pris');
    }
    const mort = mortsActif.filter((x) => x <= t && t - x <= S(15)).sort((a, b) => b - a)[0];
    if (mort !== undefined) phrases.push(`${Math.max(1, Math.round((t - mort) * fi / 1000))} s après sa dernière mort`);
    if (objectif) {
      const a0 = monEtAutre(t - S(30)), a1 = monEtAutre(t - 1);
      const dm = a1.mine - a0.mine, dt = a1.theirs - a0.theirs, seuil = Math.max(2, Math.round(0.05 * objectif));
      if (dt - dm >= seuil) phrases.push(`après ${dt} point${dt > 1 ? 's' : ''} marqué${dt > 1 ? 's' : ''} par l’adversaire en 30 s (contre ${dm})`);
      else if (dm - dt >= seuil) phrases.push(`après ${dm} point${dm > 1 ? 's' : ''} marqué${dm > 1 ? 's' : ''} par son équipe en 30 s (contre ${dt})`);
    }
    if (!phrases.length) {
      const mort0 = mortsActif.filter((x) => x <= t).sort((a, b) => b - a)[0];
      phrases.push(mort0 === undefined ? 'sans mourir depuis le début du match' : `sans mourir depuis ${mmss(Math.round((t - mort0) * fi / 1000))}`);
      if (objectif) { const a0 = monEtAutre(t - S(60)), a1 = monEtAutre(t - 1); if (a1.mine - a0.mine || a1.theirs - a0.theirs) phrases.push(`sur la dernière minute : +${a1.mine - a0.mine} pour son équipe, +${a1.theirs - a0.theirs} pour l’adversaire`); }
    }
    return phrases.slice(0, 2);
  }

  // ---------- enchainements : groupement des actes ----------
  const scoreActe = (a) => BASE_KILL * (a.genre === 'kill' ? 1 : 0) + Object.values(a.feat).reduce((x, y) => x + y, 0) + Object.values(a.mod).reduce((x, y) => x + y, 0);
  const groupes = []; let cur = null;
  const mortEntre = (t0, t1) => mortsActif.some((m) => m > t0 && m < t1);
  for (const a of actes) {
    if (!cur) { cur = [a]; continue; }
    const prev = cur[cur.length - 1];
    let gap = GAP_BASE_S; const sp = scoreActe(prev);
    if (sp >= 50) gap = Math.min(gap * 1.5, GAP_MAX_S); else if (sp >= 30) gap = Math.min(gap * 1.25, GAP_MAX_S);
    if (mortEntre(prev.t, a.t) || a.t - prev.t > S(gap)) { groupes.push(cur); cur = [a]; } else cur.push(a);
  }
  if (cur) groupes.push(cur);

  const moments = [];
  for (const g of groupes) {
    const kills = g.filter((a) => a.genre === 'kill');
    const t0 = g[0].t, t1 = g[g.length - 1].t;
    const mom = momentum(t1);
    const notables = {}; const modif = {}; let base = 0;
    for (const a of g) {
      if (a.genre === 'kill') base += BASE_KILL;
      for (const [k, v] of Object.entries(a.feat)) {
        if (k === 'objectif') { if (OBJ_NOTABLES.has(a.nom) || mom.mult > 1) notables.objectif = (notables.objectif || 0) + v; else modif.objectif = (modif.objectif || 0) + v; }
        else notables[k] = (notables[k] || 0) + v;
      }
      for (const [k, v] of Object.entries(a.mod)) modif[k] = (modif[k] || 0) + v;
    }
    const n = kills.length;
    const serie = n >= 5 ? 60 : n === 4 ? 35 : n === 3 ? 20 : n === 2 ? 10 : 0;
    if (n >= 3) notables.serie = serie; else if (serie) modif.serie = serie;
    // medailles rares tenues dans la fenetre
    const med = medaillesActif.filter((m) => m.t >= t0 - S(1) && m.t <= t1 + S(2));
    const meds = [];
    for (const m of med) {
      const c = MEDAILLES_COMPTE[m.id]; if (c === undefined || MEDAILLES_DE_SERIE.has(m.id)) continue;
      if (c <= 17) notables.medaille = Math.max(notables.medaille || 0, c <= 5 ? 22 : 15); else modif.medaille_de_style = 8;
      meds.push(MEDAILLES_FR[m.nom] || m.nom);
    }
    // fin de partie serree
    if (mom.mult > 1) modif.fin_de_partie_serree = 8;
    const finSerree = mom.mult > 1 && mom.late;
    // point decisif : le plus fort des actes du groupe
    let clutch = null;
    for (const a of g) { const c = clutchDe(a); if (c && (!clutch || c.bonus > clutch.bonus)) clutch = c; }
    const iLoc = Math.max(intensiteLocale(t0), intensiteLocale(t1));
    moments.push({ finSerree, t0, t1, nKills: n, notables, modif, base, mom, clutch, iLoc, meds, actes: g, tranche: tranche(t1) });
  }
  const dureeMs = finMs;
  return { moments, stats, statClutch, nJoueurs, intensiteMatch, meanLobby, maxPace, profil, dureeMs, victoire, objectif, horlogeOk,
    mode: libelleMode(d), carte: cartes[idCourt] || null, fi, clock, S, mmss, avant, monEtAutre, restantA, msJeu, limiteS, nFlips: flips.length,
    terrain: d.bounds ? [Math.round((d.bounds.maxX - d.bounds.minX) * M_PAR_UNITE), Math.round((d.bounds.maxY - d.bounds.minY) * M_PAR_UNITE)] : null,
    durationS: r1(d.durationMs / 1000), intensiteTotale: evLobby.length };
}

// ---------- score, gating par l'intensite, selection ----------
function evaluer(m, intenseMatch) {
  const clutchBrut = m.clutch ? m.clutch.bonus : 0;
  const intenseLoc = m.iLoc >= SEUIL_INTENSITE_LOCALE;
  // ronde 3 : un point decisif du joueur actif est TOUJOURS retenu (plus de filtre d'intensite) ; la fin serree intense reste filtree
  const clutchRetenu = clutchBrut;
  const notables = { ...m.notables }; if (clutchRetenu) notables.point_decisif = clutchRetenu;
  const finRetenue = m.finSerree && intenseMatch && intenseLoc;
  if (finRetenue) notables.fin_serree_intense = 15;
  const featNotable = Object.values(notables).reduce((a, b) => a + b, 0);
  // seconde voie : deux caracteristiques mineures dont une "principale" (serie de 2, tir a 30 m ou plus, medaille de style)
  const principales = ['serie', 'distance_30', 'medaille_de_style'].filter((k) => m.modif[k]).length;
  const auxiliaires = ['vie_basse', 'arme_rare'].filter((k) => m.modif[k]).length;
  const notableMineur = principales >= 2 || (principales >= 1 && auxiliaires >= 1);
  const notable = featNotable >= NOTABLE_MIN || notableMineur || clutchRetenu > 0;
  // les modificateurs (vie basse, arme, equipement, tete...) ne comptent que si le moment est notable
  const modif = notable ? Object.values(m.modif).reduce((a, b) => a + b, 0) : 0;
  const inten = POIDS_INTENSITE * m.iLoc;
  const brut = m.base + featNotable + modif + inten;
  const score = brut * m.mom.mult;
  // genre = plus grosse contribution
  const contrib = { clutch: clutchRetenu, objectif: (notables.objectif || 0) + (m.modif.objectif || 0), multi: (notables.serie || 0) + (m.modif.serie || 0) + Math.max(0, m.nKills - 1) * 10,
    distance: (notables.distance || 0) + (m.modif.distance_30 || 0), autre: (notables.rapport_de_force || 0) + (notables.medaille || 0) + modif };
  // genre par ordre de priorite : point decisif ou fin serree intense > objectif > serie (2 frags ou plus) > distance > autre
  let genre = 'autre';
  if (clutchRetenu || finRetenue) genre = 'clutch';
  else if (notables.objectif) genre = 'objectif';
  else if (m.nKills >= 2) genre = 'multi';
  else if (notables.distance || m.modif.distance_30) genre = 'distance';
  return { notable, notableMineur: notableMineur && featNotable < NOTABLE_MIN, finRetenue, finBrute: !!m.finSerree, score: Math.round(score * 10) / 10, brut: Math.round(brut * 10) / 10, intenseLoc, clutchBrut, clutchRetenu, genre, notables, inten: Math.round(inten * 10) / 10 };
}

function decrire(m, ev, ctx) {
  const { S, fi, mmss } = ctx;
  const kills = m.actes.filter((a) => a.genre === 'kill'), objs = m.actes.filter((a) => a.genre === 'obj');
  const p = [];
  const dureeS = r1((m.t1 - m.t0) * fi / 1000);
  const dist0 = Math.max(0, ...kills.map((a) => a.info.distance_m || 0));
  const seulPorteur = kills.length === 1 && objs.some((a) => a.nom === 'elimination_du_porteur' && Math.abs(a.t - kills[0].t) <= 2);
  if (kills.length >= 2) p.push(`Série de ${kills.length} éliminations en ${dureeS} s`);
  else if (kills.length === 1 && !seulPorteur) p.push(dist0 >= SEUIL_DISTANCE_M ? `Élimination à ${Math.round(dist0)} m` : 'Élimination');
  const lib = { capture_de_drapeau: 'capture de drapeau', retour_de_drapeau: 'retour de drapeau', elimination_du_porteur: 'élimination du porteur du drapeau', vol_de_drapeau: 'vol de drapeau', zone_prise: 'prise de zone', zone_securisee: 'zone sécurisée', vehicule_detruit: 'destruction d’un véhicule', vehicule_pris: 'prise d’un véhicule' };
  const o = objs.filter((a) => OBJ_NOTABLES.has(a.nom) || ev.notables.objectif).sort((a, b) => (OBJ_POINTS[b.nom] || 0) - (OBJ_POINTS[a.nom] || 0))[0] || objs[0];
  if (o) { let s = lib[o.nom]; if (o.info.portage_s) s += ` après un portage de ${o.info.portage_s} s`; p.push(p.length ? `avec ${s}` : s.charAt(0).toUpperCase() + s.slice(1)); }
  if (seulPorteur && !o) p.push('Élimination');
  const det = [];
  const dist = Math.max(0, ...kills.map((a) => a.info.distance_m || 0)); if (dist >= SEUIL_DISTANCE_M && kills.length >= 2) det.push(`dont une à ${Math.round(dist)} m`);
  const adv = Math.max(0, ...kills.map((a) => a.info.adversaires || 0)); if (adv >= 2) { const al = Math.max(...kills.filter((a) => a.info.adversaires === adv).map((a) => a.info.allies || 0)); det.push(`${al + 1} contre ${adv} à proximité`); }
  if (ev.notables.medaille || m.meds.length) det.push(`médaille${m.meds.length > 1 ? 's' : ''} ${[...new Set(m.meds)].map((x) => `« ${x} »`).join(', ')}`);
  const armes = [...new Set(kills.filter((a) => a.mod.arme_rare).map((a) => a.info.arme).filter(Boolean))]; if (armes.length) det.push(`à l’arme « ${armes[0]} »`);
  if (kills.some((a) => a.info.bouclier_zero) && ev.notable) det.push('avec le bouclier à zéro');
  let c = m.clutch && ev.clutchRetenu ? ({ point_de_la_victoire: 'le point de la victoire', retournement: m.clutch.dernier_changement ? 'le point qui renverse le score pour de bon' : 'un point qui renverse le score', prise_de_l_avantage: m.clutch.dernier_changement ? 'le point qui donne l’avantage pour de bon' : 'un point qui donne l’avantage' }[m.clutch.type]) : null;
  let t = p.join(' ');
  if (det.length) t += (t ? ', ' : '') + det.join(', ');
  if (c) t += `${t ? ' : ' : ''}${c}`;
  if (!t) t = 'Moment à vérifier';
  t = t.charAt(0).toUpperCase() + t.slice(1) + '.';
  // situation : score et temps restant a la fin du moment
  const mm = m.mom;
  const sit = [`score ${mm.mine}-${mm.theirs}`];
  if (mm.rest != null) { if (mm.rest < 1 && ctx.limiteS && ctx.msJeu(m.t1) / 1000 > ctx.limiteS + 1) sit.push('prolongation'); else sit.push(`${mmss(Math.round(mm.rest))} restantes`); }
  const marq = { balle_de_match: 'fin de partie très serrée', fin_serree: 'fin de partie serrée', derniere_minute_serree: 'dernière minute serrée' }[mm.raison]; if (marq) sit.push(marq);
  let sitTxt = sit.join(', ');
  const av = ctx.avant(m.t0);
  return { t, situation: sitTxt.charAt(0).toUpperCase() + sitTxt.slice(1) + '.', avant: av.length ? `Juste avant : ${av.join(', ')}.` : '' };
}

// ---------- programme principal ----------
function main() {
  const t00 = performance.now();
  const ids = JSON.parse(fs.readFileSync(path.join(__dirname, 'ids.local.json'), 'utf8'));
  const cartes = cartesParIdCourt();
  const brut = [];
  for (const it of ids) {
    const f = path.join(DOSSIER_ARTEFACTS, it.id_court + '.json.gz');
    let d = JSON.parse(zlib.gunzipSync(fs.readFileSync(f)).toString('utf8'));
    const r = analyser(d, it.id_court, cartes); d = null; if (global.gc) global.gc();
    if (!r || r.ecart) { console.error('écarté', it.index, r && r.ecart); continue; }
    brut.push({ index: it.index, r });
  }
  const medianeIntensite = mediane(brut.map((b) => b.r.intensiteMatch));
  SEUIL_INTENSITE_LOCALE = mediane([].concat(...brut.map((b) => b.r.moments.map((m) => m.iLoc))));
  const matchs = []; const agr = { detailPointDecisif: [], groupes: 0, notables: 0, notablesParVoieMineure: 0, groupesVieBasse: 0, groupesVieBasseNotables: 0, pointDecisifBrut: 0, pointDecisifRetenu: 0, finSerreeBrute: 0, finSerreeRetenue: 0, finSerreeIntenseLoc: 0, groupesIntenseLoc: 0, matchsIntenses: 0 };
  for (const { index, r } of brut) {
    const intenseMatch = r.intensiteMatch >= medianeIntensite;
    const evals = r.moments.map((m) => ({ m, ev: evaluer(m, intenseMatch) }));
    const notables = evals.filter((x) => x.ev.notable).sort((a, b) => b.ev.score - a.ev.score);
    if (process.env.DEBUG) console.error(index, r.mode, notables.map((x) => x.ev.score + ':' + Object.keys(x.ev.notables).join('+') + (x.ev.clutchBrut ? '[c' + x.ev.clutchBrut + (x.ev.clutchRetenu ? '' : '-') + ']' : '')).join(' | '), '| moments', r.moments.length);
    // 1) moments qui PASSENT le seuil (notables, score >= SCORE_MIN, ou point decisif), le point decisif d'abord pour la separation
    const ecarte = (liste, x) => liste.some((y) => Math.abs(y.m.t0 - x.m.t0) < r.S(ECART_MIN_ENTRE_MOMENTS_S)); // voisin plus faible : fusion (csstat 4.4)
    const passent = [];
    const ordreSeparation = notables.filter((x) => x.ev.clutchRetenu > 0).concat(notables.filter((x) => !(x.ev.clutchRetenu > 0)));
    for (const x of ordreSeparation) {
      if (!(x.ev.clutchRetenu > 0) && x.ev.score < SCORE_MIN) continue;
      if (ecarte(passent, x)) continue;
      passent.push(x);
    }
    passent.sort((a, b) => b.ev.score - a.ev.score);
    const gardes = passent.slice(0, NB_MAX);
    const nPassent = gardes.length;
    // 2) complements : les meilleurs moments SOUS le seuil, jusqu'a NB_MAX (ronde 3 : mesurer ce que le seuil rate)
    const reste = evals.filter((x) => !passent.includes(x)).sort((a, b) => b.ev.score - a.ev.score);
    for (const x of reste) {
      if (gardes.length >= NB_MAX) break;
      if (ecarte(gardes, x)) continue;
      gardes.push(x);
    }
    // stats d'instinct
    agr.matchsIntenses += intenseMatch ? 1 : 0;
    for (const x of evals) {
      agr.groupes++; if (x.ev.notable) agr.notables++; if (x.ev.notableMineur) agr.notablesParVoieMineure++;
      if (x.m.iLoc >= SEUIL_INTENSITE_LOCALE) agr.groupesIntenseLoc++;
      if (x.m.modif.vie_basse) { agr.groupesVieBasse++; if (x.ev.notable) agr.groupesVieBasseNotables++; }
      if (x.m.clutch && x.m.clutch.bonus > 0) { agr.detailPointDecisif.push({ match: index, type: x.m.clutch.type, matchIntense: intenseMatch, intensiteLocale: Math.round(x.m.iLoc * 100) / 100 }); agr.pointDecisifBrut++; if (x.ev.clutchRetenu > 0) agr.pointDecisifRetenu++; }
      if (x.ev.finBrute) { agr.finSerreeBrute++; if (x.m.iLoc >= SEUIL_INTENSITE_LOCALE) agr.finSerreeIntenseLoc++; if (x.ev.finRetenue) agr.finSerreeRetenue++; }
    }
    const cands = gardes.map((x, i) => {
      const m = x.m; const deb = Math.max(0, m.t0 - r.S(PRE_S * (1 + m.iLoc))); const fin = m.t1 + r.S(POST_S * (1 + 0.7 * m.iLoc));
      const txt = decrire(m, x.ev, r);
      return {
        id: `M${String(index).padStart(2, '0')}-C${String(i + 1).padStart(2, '0')}`, rang: i + 1, passe_le_seuil: i < nPassent, genre: x.ev.genre, score: x.ev.score,
        debut: r.clock(deb), fin: r.clock(fin), duree_s: r1((fin - deb) * r.fi / 1000), image_debut: deb, image_fin: fin,
        eliminations: m.nKills, description: txt.t, situation: txt.situation, avant: txt.avant,
        intensite_locale: Math.round(m.iLoc * 100) / 100, tranche_dixieme: m.tranche + 1, momentum: m.mom.mult,
        signaux: Object.keys({ ...x.ev.notables }).concat(Object.keys(m.modif).filter((k) => x.ev.notable && !x.ev.notables[k])),
        point_decisif: m.clutch ? { ...m.clutch, retenu: x.ev.clutchRetenu > 0 } : null,
        parts: { base: m.base, notables: x.ev.notables, modificateurs: m.modif, intensite: x.ev.inten, multiplicateur: m.mom.mult },
      };
    });
    matchs.push({
      index, mode: r.mode, carte: r.carte, terrain_m: r.terrain, duree_s: r.durationS, nb_joueurs: r.nJoueurs, objectif_score: r.objectif, victoire: r.victoire,
      intensite_match: Math.round(r.intensiteMatch * 100) / 100, match_intense: intenseMatch, tranches: r.profil.norm.map((v) => Math.round(v * 100) / 100),
      passent_le_seuil: nPassent, complements: cands.length - nPassent, detectes: notables.length, proposes: cands.length, candidats: cands,
      stats: r.stats, changements_de_meneur: r.nFlips, point_decisif_stats: r.statClutch,
    });
  }
  const meta = {
    genere_par: 'detecteur_v2.js (item 0.1, rondes 2 et 3, jetable)', nb_matchs: matchs.length, duree_totale_s: r1((performance.now() - t00) / 1000),
    mediane_intensite_match: Math.round(medianeIntensite * 100) / 100,
    reglages: { NB_MAX, SCORE_MIN, NOTABLE_MIN, BASE_KILL, GAP_BASE_S, GAP_MAX_S, PRE_S, POST_S, SEUIL_DISTANCE_M, SEUIL_DISTANCE_FORTE_M, POIDS, FENETRE_ENGAGEMENT_S, ECHANTILLON_S, NB_TRANCHES, POIDS_INTENSITE, SEUIL_INTENSITE_LOCALE, ECART_MIN_ENTRE_MOMENTS_S },
    seuil_intensite_locale: Math.round(SEUIL_INTENSITE_LOCALE * 100) / 100,
    agregats: agr,
  };
  fs.writeFileSync(path.join(SORTIE, 'candidats_v2.json'), JSON.stringify({ meta, matchs }, null, 1) + '\n');
  fs.writeFileSync(path.join(SORTIE, 'candidats_v2.md'), rapportMd(meta, matchs));
  console.log(`ok : ${matchs.length} matchs, ${meta.duree_totale_s} s`);
  const parGenre = {}; let tot = 0; for (const m of matchs) for (const c of m.candidats) { parGenre[c.genre] = (parGenre[c.genre] || 0) + 1; tot++; }
  const nb = matchs.map((m) => m.proposes).sort((a, b) => a - b);
  console.log('moments par match min/med/max', nb[0], mediane(nb), nb[nb.length - 1], 'total', tot, parGenre);
}

function rapportMd(meta, matchs) {
  const L = ['# Détecteur v2 : moments marquants du joueur actif', ''];
  const nb = matchs.map((m) => m.proposes);
  const genres = {}; let tot = 0; for (const m of matchs) for (const c of m.candidats) { genres[c.genre] = (genres[c.genre] || 0) + 1; tot++; }
  L.push(`${meta.nb_matchs} matchs. Moments par match : minimum ${Math.min(...nb)}, médiane ${mediane(nb)}, maximum ${Math.max(...nb)} (total ${tot}).`, '');
  L.push('| Genre | Moments | Part |', '|---|---:|---:|');
  for (const [g, n] of Object.entries(genres).sort((a, b) => b[1] - a[1])) L.push(`| ${g} | ${n} | ${Math.round(100 * n / tot)} % |`);
  const a = meta.agregats;
  const T = { fl: 0, se: 0, eq: 0, av: 0, pf: 0, pfs: 0, vic: 0 };
  for (const m of matchs) { const q = m.point_decisif_stats; T.fl += q.flips; T.se += q.flipsSerresFin; T.eq += q.flipsEquipeActif; T.av += q.flipsActif; T.pf += q.pointFinalActif; T.pfs += q.pointFinalActifSerre; T.vic += m.victoire ? 1 : 0; }
  const fr = matchs.reduce((x, m) => x + m.stats.frags, 0), vl = matchs.reduce((x, m) => x + m.stats.vieLue, 0), bz = matchs.reduce((x, m) => x + m.stats.bouclierZero, 0), sb = matchs.reduce((x, m) => x + m.stats.surbouclier, 0);
  L.push('', '## Ce que disent les données de l’instinct « clutch » et « bouclier à zéro »', '');
  L.push(`- Changements de meneur au score : ${T.fl} sur ${matchs.length} matchs (${(T.fl / matchs.length).toFixed(1)} par match). Dans la partie finale et serrée : ${T.se}. Pris par l’équipe du joueur actif : ${T.eq}. Pris par un acte du joueur actif lui-même : ${T.av}.`);
  L.push(`- Point de la victoire marqué par le joueur actif : ${T.pf} fois sur ${T.vic} victoires, dont ${T.pfs} dans un match serré.`);
  L.push(`- Points décisifs stricts détectés avant filtre d’intensité : ${a.pointDecisifBrut}, gardés après filtre : ${a.pointDecisifRetenu}. « Fin de partie serrée » : ${a.finSerreeBrute} enchaînements, ${a.finSerreeRetenue} gardés après filtre d’intensité.`);
  L.push(`- L’intensité n’accompagne pas le score serré : ${Math.round(100 * a.finSerreeIntenseLoc / Math.max(1, a.finSerreeBrute))} % des enchaînements de fin serrée sont dans une zone intense, contre ${Math.round(100 * a.groupesIntenseLoc / Math.max(1, a.groupes))} % de tous les enchaînements.`);
  L.push(`- Bouclier : ${bz} éliminations sur ${vl} (bouclier lu) se font à zéro, soit ${Math.round(100 * bz / Math.max(1, vl))} % ; ${sb} sont faites avec un surbouclier (au-dessus de 100 %), non comptées comme vie basse. Enchaînements avec un bouclier à zéro : ${a.groupesVieBasse}, retenus seulement parce qu’ils portent autre chose de notable : ${a.groupesVieBasseNotables}.`);
  L.push('', '## Détail', '');
  for (const m of matchs) {
    L.push(`### Match ${String(m.index).padStart(2, '0')} : ${m.carte || 'carte inconnue'}, ${m.mode}, ${m.victoire ? 'victoire' : 'défaite'}, ${m.nb_joueurs} joueurs`, '');
    L.push(`Intensité du match ${m.intensite_match} (${m.match_intense ? "au-dessus de" : "sous"} la médiane). Tranches normalisées : ${m.tranches.join(' ')}. ${m.proposes} moments sur ${m.detectes} notables.`, '');
    for (const c of m.candidats) L.push(`- n°${c.rang} [${c.genre}, ${c.score}] ${c.debut} à ${c.fin} : ${c.description} ${c.situation} ${c.avant}`);
    L.push('');
  }
  return L.join('\n') + '\n';
}

main();
