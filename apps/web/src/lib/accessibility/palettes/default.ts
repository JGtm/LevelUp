/**
 * palettes/default.ts — Palette "baseline" de l'app.
 *
 * Extraction exacte des hex utilisés avant la migration accessibilité.
 * Sources : perf-color.ts, outcome-color.ts, match-card-presentation.ts,
 *           match-card.tsx, delta-card.tsx, HomePage.tsx, timeseries-heatmap.tsx.
 *
 * ⚠️  Ce fichier est la SEULE exception à la règle "zéro magic hex" —
 *     c'est sa raison d'être. Ne jamais importer ce fichier depuis un composant.
 */
import type { Palette } from '../semantic-tokens'
import { ENCOUNTER_BADGE_COLORS } from './_encounterColors'
import { MAP_MARKER_OUTLINE } from './_mapMarkerOutline'

export const defaultPalette: Palette = {
  // ── Perf tiers (source : perf-color.ts) ────────────────────────────────────
  'perf-tier-1': '#10B981', // ≥80 — Excellent (emerald-500)
  'perf-tier-2': '#06B6D4', // ≥65 — Bon      (cyan-500)
  'perf-tier-3': '#F59E0B', // ≥50 — Correct  (amber-500)
  'perf-tier-4': '#F97316', // ≥35 — Faible   (orange-500)
  'perf-tier-5': '#EF4444', // <35 — Mauvais  (red-500)

  // ── Outcomes (source : outcome-color.ts) ───────────────────────────────────
  'outcome-win':  '#10B981', // emerald-500
  'outcome-loss': '#EF4444', // red-500
  'outcome-draw': '#3B82F6', // blue-500
  'outcome-dnf':  '#8B5CF6', // violet-500

  // ── Divergent (source : match-card.tsx, delta-card.tsx) ────────────────────
  'divergent-pos':     '#22C55E', // green-500
  // Bleu (blue-400) — décision produit 2026-08-27 : retour au bleu historique pour
  // la Résistance défensive, jugé plus lisible que le gris #8A9099 essayé le
  // 2026-08-04 (le gris se confondait avec les libellés muted voisins). Les 3
  // palettes daltoniennes gardent leur gris à ce poste (neutre sans direction).
  'divergent-neutral': '#60A5FA',
  'divergent-neg':     '#EF4444', // red-500

  // ── Objectif sans camp ─────────────────────────────────────────────────────
  // Gris (gray-400). C'EST LE SEUL POSTE OÙ CETTE PALETTE NE SUIT PAS `divergent-neutral`, et
  // c'est délibéré : le bleu ci-dessus est bon pour une jauge signée, il est mauvais sur une
  // CARTE où « allié » se dit déjà en bleu (retour utilisateur du 2026-09-08). Les trois
  // palettes daltoniennes rendaient déjà `divergent-neutral` gris — elles n'avaient donc pas le
  // défaut, et donnent ici la même valeur qu'elles utilisent déjà pour « pas de direction ».
  'zone-neutral': '#9CA3AF',

  // ── Rôle « ni MVP ni LVP » ─────────────────────────────────────────────────
  'role-none': '#808080', // gris neutre, plus foncé que zone-neutral : 3:1 sur la carte claire et séparé du vert MVP sous deutéranopie

  // ── Statuts UI ─────────────────────────────────────────────────────────────
  'success':     '#10B981',
  'warning':     '#F59E0B',
  'info':        '#3B82F6',
  'destructive': '#EF4444',

  // ── Comparaisons (approximations des OKLCh de globals.css) ─────────────────
  // Consommateurs vérifiés le 2026-08-04 : page Compare (ComparePage, CompareBar,
  // CompareMirrorRow) + chaînes LUSR de la Carrière (features/career/lusr-chains.ts).
  'compare-a': '#818CF8', // oklch(0.65 0.15 250) ≈ indigo-400
  'compare-b': '#D97706', // oklch(0.70 0.15 55)  ≈ amber-600
  'compare-c': '#10B981', // oklch(0.72 0.15 160) ≈ emerald-500

  // ── Joueurs d'escouade — 4 teintes franches, une par joueur ───────────────
  // Choix produit : bleu (joueur principal) puis ambre / magenta / cyan.
  // Contraste ≥ 3:1 sur les deux surfaces produit et écart perceptuel
  // toutes-paires vérifiés par squadPlayerTokens.test.ts.
  'squad-player-1': '#2563EB', // bleu    — joueur principal (blue-600)
  'squad-player-2': '#D97706', // ambre   — coéquipier 1     (amber-600)
  'squad-player-3': '#DB2777', // magenta — coéquipier 2     (pink-600)
  'squad-player-4': '#0891B2', // cyan    — coéquipier 3     (cyan-600)

  // ── Chart series — palette bleue/indigo actuelle ────────────────────────────
  'chart-series-1': '#93C5FD', // oklch(0.81 0.10 252) ≈ blue-300
  'chart-series-2': '#6366F1', // oklch(0.62 0.19 260) ≈ indigo-500
  'chart-series-3': '#4F46E5', // oklch(0.55 0.22 263) ≈ indigo-600
  'chart-series-4': '#4338CA', // oklch(0.49 0.22 264) ≈ indigo-700
  'chart-series-5': '#3730A3', // oklch(0.42 0.18 266) ≈ indigo-800
  'chart-series-6': '#10B981', // emerald — 6e série
  'chart-series-7': '#F59E0B', // amber   — 7e série
  'chart-series-8': '#EC4899', // pink    — 8e série

  // ── Bonus — violet (cœur de la faille du rejeu ; ex-assistances, cf. stat-assists) ─
  // (joueurs + opposés). N'utilise PAS chart-series-7 (== perf-tier-3 ambre = joueur 3).
  'bonus': '#A855F7', // violet-500 (teinte 271°)
  // Stats de combat (2026-09-17) — contraste 3:1 sur les deux surfaces, ΔE ≥ 15, daltonisme ≥ 8.
  'stat-kills': '#059669',      // emerald-600
  'stat-deaths': '#F43F5E',     // rose-500
  'stat-assists': '#0284C7',    // sky-600
  'assist-received': '#A16207', // yellow-700 — « il te sert »
  'assist-given': '#7C3AED',    // violet-600 — « tu le sers »

  // ── Précision — barre des tirs (precisionTokens.test.ts) ──
  'precision-head':    '#EA299B', // rose vif — tête (3:1 sur la piste sombre, la valeur #C0267E de la maquette y tombe à 2,75:1)
  'precision-body':    '#2F6FE0', // bleu — corps
  'precision-unknown': '#6E7069', // gris neutre — zone inconnue (le gris ardoise se confondait avec le rose en deutéranopie)

  // ── Rareté — accent légendaire (encadré surbouclier du rejeu 2D, etc.) ──────
  // Aligné sur le "Légendaire" du Battlepass (rarity.ts : bg/glow amber-400,
  // rgba(251,191,36)) pour que "légendaire" désigne la MÊME teinte partout dans
  // l'app. Distinct de `warning` (#F59E0B, amber-500) : un ton plus clair/doré,
  // moins orangé — les deux ne se confondent pas côte à côte.
  'legendary': '#FBBF24', // amber-400
  // Repère « rejeu 3D » des listes : pastille ambre et son texte (la pastille porte le texte, contraste ≥ 4.5)
  'replay-3d': '#F59E0B', 'replay-3d-text': '#1C1917',

  // ── Extrême rare — l'accent violet du sommet d'une rampe d'intensité ──────
  // Fuchsia plutôt que purple : le violet prolonge le ROUGE vers le magenta, ce qui
  // se lit comme « au-delà du chaud » sur la rampe d'intensité. Et il ne double pas
  // la valeur de `bonus` (#A855F7), le cœur de la faille du rejeu.
  'extreme': '#C026D3', // fuchsia-600

  // ── Badges narratifs (source : match-card-presentation.ts) ─────────────────
  // Couleurs ajustées pour atteindre WCAG AA (≥ 4.5:1) — cf. wcagContrast.test.ts
  'narrative-dominant':             '#00DC82',
  'narrative-dominant-text':        '#052E16',
  'narrative-humiliation':          '#7C3AED', // violet-600 (foncé) au lieu de violet-500 — contraste blanc 5.6
  'narrative-humiliation-text':     '#F8FAFC',
  'narrative-remontada':            '#0072B2',
  'narrative-remontada-text':       '#F8FAFC',
  'narrative-debacle':              '#D55E00',
  'narrative-debacle-text':         '#000000', // noir sur orange (5.4) — crème ne passait pas AA (3.64)
  'narrative-contre-remontada':     '#33D6FF',
  'narrative-contre-remontada-text':'#082F49',
  'narrative-sabordage':            '#BE185D', // rose-700 — défaite au score, domination aux frags
  'narrative-sabordage-text':       '#FFFFFF',
  'narrative-abnegation':           '#A3E635', // lime-400 — victoire au score, écrasés aux frags (couleur propre)
  'narrative-abnegation-text':      '#1A2E05',

  // ── Badges encounter (source : narrative/encounter.go ColorToken) ──────────
  // (set sombre distinct AA-blanc, palette-invariant — cf. _encounterColors.ts)
  ...ENCOUNTER_BADGE_COLORS,


  // ── Classes de frags — famille dédiée (2026-08-29) ─────────────────────────
  // Valeurs = EXACTEMENT celles que résolvaient les anciens tokens empruntés
  // (perf-tier-2, chart-series-6/8/7/5, narrative-humiliation/-debacle/-remontada,
  // compare-a, extreme, divergent-neutral) : zéro changement à l'écran sur la
  // palette défaut — SAUF frag-spartan-ability, seul écart volontaire : l'ancien
  // compare-a (#818CF8, indigo-400) valait ΔE 6,89 (< seuil 8) contre
  // frag-unattributed (#60A5FA) — la paire « héritée » exemptée au guard du
  // 2026-08-29 matin. La famille dédiée la RÉSOUT (indigo-500, plus saturé et
  // plus sombre) au lieu de l'exempter.
  'frag-shoulder':        '#06B6D4', // cyan-500
  'frag-sidearm':         '#10B981', // émeraude
  'frag-heavy':           '#7C3AED', // violet-600
  'frag-melee':           '#EC4899', // rose
  'frag-grenade':         '#F59E0B', // ambre
  'frag-spartan-ability': '#6366F1', // indigo-500 (cf. note ci-dessus)
  // Véhicule et tourelle ÉCHANGÉS le 2026-09-26 (D9, plan Emprise) : le véhicule
  // prend l'orange de `resource-vehicle`, même couleur d'une page à l'autre.
  'frag-vehicle':         '#D55E00', // orange brûlé (= resource-vehicle)
  'frag-turret':          '#3730A3', // indigo-800
  'frag-equipment':       '#C026D3', // fuchsia-600
  'frag-environmental':   '#0072B2', // bleu profond
  'frag-unattributed':    '#60A5FA', // bleu-400 neutre (résidu)

  // ── Ressources de la carte (D9, 2026-09-26) — validateur dataviz, clair et
  // sombre, toutes paires : seule la paire bonus ↔ râtelier reste sous 15 de ΔE
  // (13,7), ACCEPTÉE : les deux ne sont jamais voisines et toujours nommées.
  'resource-powerup':      '#0D9488', // sarcelle — camouflage + surbouclier
  'resource-power-weapon': '#7C3AED', // violet — armes spéciales (= frag-heavy)
  'resource-vehicle':      '#D55E00', // orange — véhicules (= frag-vehicle)
  'resource-rack':         '#0072B2', // bleu — armes de râtelier

  // ── Rôles d'objectif (D9) — toutes vérifications passées, clair et sombre ──
  'objective-role-take':   '#6366F1', // indigo — Prendre
  'objective-role-defend': '#0891B2', // cyan-600 — Défendre
  'objective-role-hold':   '#A924BD', // magenta — Tenir

  // ── Rôles de portée — rampe ordinale chaude -> neutre -> froide, clair et sombre (rangeRoleTokens.test.ts) ──
  'range-role-front': '#D9480F', // orange brûlé — Ligne de front
  'range-role-mid':   '#868E96', // gris — Polyvalent
  'range-role-far':   '#1C7ED6', // bleu — Tireur d'élite

  // ── Heatmaps (source : timeseries-heatmap.tsx, heatmapChart.ts) ────────────
  'heatmap-cold':           '#EF4444', // mauvais — rouge
  'heatmap-hot':            '#10B981', // bon     — vert
  'heatmap-divergent-low':  '#FF4B4B', // K/D bas
  'heatmap-divergent-high': '#00DC82', // K/D haut
  'heatmap-freq-low':       '#1E3A5F', // fréquence faible — bleu sombre (neutre)
  'heatmap-freq-high':      '#60A5FA', // fréquence forte  — bleu vif   (neutre)

  // ── Fond Relief et cerne des pions ──────────────────────────────────
  'map-relief-base': '#3F7D8F', // Pétrole
  ...MAP_MARKER_OUTLINE,

  // ── Équipes — défauts "Red vs Blue" classique Halo ─────────────────────────
  'team-ally':  '#3B82F6', // bleu  — overridable via settings accessibilité
  'team-enemy': '#EF4444', // rouge — overridable via settings accessibilité
}
