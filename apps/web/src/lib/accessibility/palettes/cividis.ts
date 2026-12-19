/**
 * palettes/cividis.ts — Palette Cividis (Nuñez et al. 2018).
 *
 * Palette séquentielle perceptuellement uniforme, conçue **explicitement**
 * pour la déficience visuelle des couleurs (CVD-safe). Monotone en luminance
 * (L*), idéale pour les ramps ordinaux (perf-tiers, heatmaps).
 *
 * Référence : Nuñez J. R., Anderton C. R., Renslow R. S. (2018)
 * "Optimizing colormaps with consideration for color vision deficiency
 *  to enable accurate interpretation of scientific data", PLOS ONE 13(7).
 *
 * Pour les couples binaires (win/loss, divergent, encounter, heatmap),
 * on utilise l'axe **blue/vermillion** — Cividis ne définit pas de
 * sémantique binaire, on emprunte la même bonne pratique que Okabe-Ito
 * (Wong 2011, Nature Methods).
 *
 * ⚠️  Ce fichier est la SEULE exception à la règle "zéro magic hex" —
 *     c'est sa raison d'être. Ne jamais importer ce fichier depuis un composant.
 */
import type { Palette } from '../semantic-tokens'
import { ENCOUNTER_BADGE_COLORS } from './_encounterColors'
import { MAP_MARKER_OUTLINE } from './_mapMarkerOutline'

// Échantillons Cividis aux positions t = 0.00, 0.10, 0.25, 0.40, 0.50, 0.60, 0.75, 0.90, 1.00
// Source : nuñez/cividis lookup table (PLOS ONE 2018, supplément S1)
const CIVIDIS_DARKEST = '#00224E' // t=0.00
const CIVIDIS_T10     = '#1B3158' // t=0.10
const CIVIDIS_T25     = '#3F4A6B' // t=0.25
const CIVIDIS_T40     = '#575C6D' // t=0.40
const CIVIDIS_MID     = '#7C7B78' // t=0.50
const CIVIDIS_T60     = '#928D6B' // t=0.60
const CIVIDIS_T75     = '#B6A855' // t=0.75
const CIVIDIS_T90     = '#E1C752' // t=0.90
const CIVIDIS_LIGHTEST = '#FEE838' // t=1.00

// Couples binaires — axe blue/vermillion daltonisme-safe (Okabe-Ito source)
const SAFE_BLUE = '#0072B2'
const SAFE_VERMILLION = '#D55E00'
const SAFE_GREY = '#888888'
// Reddish Purple d'Okabe-Ito : le troisième point de la rampe d'intensité (cf. 'extreme').
const SAFE_REDDISH_PURPLE = '#CC79A7'
// Vermillion assombri (× 0.75) — les 9 échantillons de la rampe Cividis sont tous
// déjà affectés (perf-tiers, séries, joueurs), et le vermillion BRUT porte déjà
// outcome-loss / team-enemy / divergent-neg. Une débâcle se superpose à une
// défaite : elle ne peut pas avoir exactement le même fond. On prolonge donc le
// même emprunt Okabe-Ito « couple binaire » d'un cran de luminosité, plutôt que
// de voler une valeur de la rampe séquentielle.
const SAFE_VERMILLION_DEEP = '#A04700'

// Sens d'assistance — seules valeurs de la palette qui doivent tenir 3:1 sur la surface
// claire ET sur la surface sombre tout en restant à ΔE ≥ 15 des trois autres jetons de
// stats de combat (bleu, vermillon, gris). Mesures du 2026-09-17 (surfaces `--card`
// #FCFDFF et #171717, ΔE OKLab × 100) :
//   ASSIST_RECEIVED_OLIVE : 5.59:1 clair, 3.15:1 sombre — ΔE 16.3 (gris), 19.4 (vermillon),
//     22.4 (bleu), 26.5 (pourpre). Bout CHAUD de la rampe Cividis, saturé et assombri
//     jusqu'à dégager le gris : la khaki de la rampe (T60 #928D6B) n'est qu'à ΔE 5.0.
//   ASSIST_GIVEN_PURPLE : 5.16:1 clair, 3.41:1 sombre — ΔE 18.3 (gris), 21.2 (vermillon),
//     21.5 (bleu). Cividis ne définit AUCUN pourpre (rampe bleu→jaune) et le Reddish
//     Purple d'Okabe-Ito échoue l'écart au gris (ΔE 12.9) : on reprend le Muted Purple de
//     Paul Tol, déjà la valeur d'`assist-given` dans `tol-bright.ts` — même jeton, même
//     couleur d'une palette à l'autre.
const ASSIST_RECEIVED_OLIVE = '#686B00'
const ASSIST_GIVEN_PURPLE = '#AA4499'

export const cividisPalette: Palette = {
  // ── Perf tiers — ramp Cividis monotone en L* (foncé = excellent) ───────────
  'perf-tier-1': CIVIDIS_DARKEST, // t=0.00 — excellent
  'perf-tier-2': CIVIDIS_T25,     // t=0.25
  'perf-tier-3': CIVIDIS_MID,     // t=0.50
  'perf-tier-4': CIVIDIS_T75,     // t=0.75
  'perf-tier-5': CIVIDIS_LIGHTEST, // t=1.00 — pire

  // ── Outcomes — axe blue/vermillion ────────────────────────────────────────
  'outcome-win':  SAFE_BLUE,
  'outcome-loss': SAFE_VERMILLION,
  'outcome-draw': CIVIDIS_LIGHTEST, // jaune Cividis (point neutre lumineux)
  'outcome-dnf':  CIVIDIS_T40,      // gris-bleu Cividis

  // ── Divergent ───────────────────────────────────────────────────────────────
  'divergent-pos':     SAFE_BLUE,
  'divergent-neutral': SAFE_GREY,
  'divergent-neg':     SAFE_VERMILLION,

  // ── Objectif sans camp ─────────────────────────────────────────────────────
  'zone-neutral':      SAFE_GREY,

  // ── Rôle « ni MVP ni LVP » ─────────────────────────────────────────────────
  'role-none':         SAFE_GREY,

  // ── Statuts UI ─────────────────────────────────────────────────────────────
  'success':     SAFE_BLUE,
  'warning':     CIVIDIS_T75, // ocre Cividis (entre jaune et orange)
  'info':        CIVIDIS_T40, // gris-bleu
  'destructive': SAFE_VERMILLION,

  // ── Comparaisons ───────────────────────────────────────────────────────────
  'compare-a': CIVIDIS_DARKEST,
  'compare-b': CIVIDIS_LIGHTEST,
  'compare-c': CIVIDIS_MID,     // t=0.50 — gris-brun neutre (troisième joueur)

  // ── Joueurs d'escouade — 4 pas de clarté réguliers (t = .25 / .50 / .75 / 1)
  // Cividis est une rampe séquentielle : l'identité par TEINTE y est impossible
  // par construction, les joueurs se distinguent par la clarté seule.
  'squad-player-1': CIVIDIS_T25,      // t=0.25 — joueur principal
  'squad-player-2': CIVIDIS_MID,      // t=0.50 — coéquipier 1
  'squad-player-3': CIVIDIS_T75,      // t=0.75 — coéquipier 2
  'squad-player-4': CIVIDIS_LIGHTEST, // t=1.00 — coéquipier 3

  // ── Chart series — alterne extrémités Cividis pour distinguer 2 séries voisines
  'chart-series-1': CIVIDIS_DARKEST,  // t=0.00
  'chart-series-2': CIVIDIS_LIGHTEST, // t=1.00
  'chart-series-3': CIVIDIS_T25,      // t=0.25
  'chart-series-4': CIVIDIS_T75,      // t=0.75
  'chart-series-5': CIVIDIS_T40,      // t=0.40
  'chart-series-6': CIVIDIS_T60,      // t=0.60
  'chart-series-7': CIVIDIS_T10,      // t=0.10
  'chart-series-8': CIVIDIS_T90,      // t=0.90

  // ── Bonus (cœur de la faille du rejeu ; ex-assistances, cf. stat-assists) — ocre Cividis : meilleur compromis distinct du set
  //     joueurs {navy, jaune, gris, bleu} et non-vermillon (≠ morts). Ramp
  //     séquentielle bleu→jaune : pas de pourpre possible (limite CVD assumée).
  'bonus': CIVIDIS_T75, // #B6A855 (ocre)
  // Stats de combat (2026-09-17) — ΔE ≥ 15 ET contraste ≥ 3:1 sur les DEUX surfaces.
  'stat-kills': SAFE_BLUE,
  'stat-deaths': SAFE_VERMILLION,
  'stat-assists': SAFE_GREY,
  // Les deux sens d'assistance prenaient les extrémités de la rampe (T90 jaune clair,
  // T10 bleu nuit). Une palette sert les DEUX thèmes — `applyPalette` écrit sur `:root` —
  // et ces extrémités s'effondrent sur une des deux surfaces : T90 tombait à 1.65:1 sur
  // fond clair, T10 à 1.39:1 sur fond sombre. Corrigé le 2026-09-17 : un jeton doit tenir
  // 3:1 des deux côtés, donc vivre à mi-luminance, où la rampe Cividis ne fournit que du
  // gris-olive trop proche de `stat-assists` (T60 olive : ΔE 5.0 du gris — écarté après
  // mesure). On prolonge donc l'emprunt hors rampe que ce fichier pratique déjà
  // (SAFE_BLUE, SAFE_VERMILLION, SAFE_REDDISH_PURPLE), en gardant la convention des
  // autres palettes : reçu = chaud, donné = pourpre.
  'assist-received': ASSIST_RECEIVED_OLIVE,
  'assist-given': ASSIST_GIVEN_PURPLE,

  // ── Précision — barre des tirs (precisionTokens.test.ts) ──
  'precision-head':    '#BE7C1C', // ocre — tête
  'precision-body':    '#0B7AC0', // bleu sûr éclairci — corps (3:1 sur la piste sombre)
  'precision-unknown': '#7D6D6E', // gris chaud — zone inconnue

  // ── Rareté — accent légendaire (encadré surbouclier du rejeu 2D, etc.) ──────
  // Extrémité chaude de la rampe (t=1.00) : la seule teinte "or" disponible dans
  // une palette séquentielle bleu→jaune. Déjà réutilisée par plusieurs tokens
  // (outcome-draw, narrative-dominant...) — même pattern de partage que le reste
  // de cette palette à 9 échantillons pour N rôles sémantiques.
  'legendary': CIVIDIS_LIGHTEST, // #FEE838, t=1.00
  // Repère « rejeu 3D » des listes : jaune clair, texte noir
  'replay-3d': CIVIDIS_LIGHTEST, 'replay-3d-text': '#000000',

  // ── Extrême rare — emprunt Okabe-Ito, comme les couples binaires ──────────
  // Les neuf échantillons Cividis sont déjà tous affectés, et Cividis ne définit
  // aucun violet : on prolonge l'emprunt « hors rampe » déjà fait pour blue /
  // vermillion plutôt que de voler une valeur à la rampe séquentielle.
  'extreme': SAFE_REDDISH_PURPLE,

  // ── Badges narratifs ────────────────────────────────────────────────────────
  // Texte calculé pour contraste WCAG AA (test automatique Phase C)
  'narrative-dominant':              CIVIDIS_LIGHTEST, // jaune clair
  'narrative-dominant-text':         '#000000',
  'narrative-humiliation':           CIVIDIS_DARKEST,  // bleu très foncé
  'narrative-humiliation-text':      '#FFFFFF',
  'narrative-remontada':             CIVIDIS_T25,      // bleu-gris foncé
  'narrative-remontada-text':        '#FFFFFF',
  'narrative-debacle':               SAFE_VERMILLION_DEEP, // vermillion assombri (≠ outcome-loss)
  'narrative-debacle-text':          '#FFFFFF',            // blanc sur vermillion sombre (6.2)
  'narrative-contre-remontada':      CIVIDIS_T75,      // ocre
  'narrative-contre-remontada-text': '#000000',
  // Couleur PROPRE (le Reddish Purple brut sert déjà extreme / frag-equipment) :
  // Reddish Purple × 0.60, même valeur que sur Okabe-Ito.
  'narrative-sabordage':             '#7A4964',
  'narrative-sabordage-text':        '#FFFFFF',
  // Couleur PROPRE : les jaunes de la rampe sont tous affectés ; Bluish Green
  // Okabe-Ito, absent de cette palette, se lit par sa luminosité (6.1 sur noir).
  'narrative-abnegation':            '#009E73',
  'narrative-abnegation-text':       '#000000',

  // ── Badges encounter — axe blue/vermillion ────────────────────────────────
  // (set sombre distinct AA-blanc, palette-invariant — cf. _encounterColors.ts ;
  //  labels disambiguent pour les daltoniens)
  ...ENCOUNTER_BADGE_COLORS,


  // ── Classes de frags — famille dédiée (2026-08-29) ─────────────────────────
  // AVANT cette famille : lourde ≡ capacité spartan (#00224E) et épaule ≡
  // environnement (#3F4A6B), collisions EXACTES. Cividis est une rampe
  // séquentielle : l'identité par TEINTE y est impossible par construction (cf.
  // squad-player-*) — l'identité vient de la CLARTÉ, ordonnée sur la rampe, plus
  // trois emprunts hors rampe (même doctrine que blue/vermillion/extreme).
  // Écarts plus serrés que sur les autres palettes, assumés : le double encodage
  // (labels + anneaux + légende, P1.2) porte le sens ; le garde-rail exige ΔE ≥ 5
  // ici (≥ 8 ailleurs), seuil documenté au test.
  'frag-heavy':           CIVIDIS_DARKEST,  // t=0.00
  'frag-shoulder':        CIVIDIS_T25,      // t=0.25
  // Véhicule et tourelle ÉCHANGÉS le 2026-09-26 (D9) : véhicule = orange des véhicules.
  'frag-turret':          CIVIDIS_T40,      // t=0.40
  'frag-unattributed':    CIVIDIS_MID,      // t=0.50 — gris-brun neutre (résidu)
  'frag-sidearm':         CIVIDIS_T60,      // t=0.60
  'frag-grenade':         CIVIDIS_T75,      // t=0.75 (l'ocre, écho de l'ambre)
  'frag-melee':           CIVIDIS_T90,      // t=0.90
  'frag-environmental':   CIVIDIS_LIGHTEST, // t=1.00 (identité par clarté, pas par teinte)
  'frag-spartan-ability': SAFE_BLUE,        // emprunt hors rampe
  'frag-vehicle':         SAFE_VERMILLION_DEEP, // (= resource-vehicle)
  'frag-equipment':       SAFE_REDDISH_PURPLE,

  // ── Ressources de la carte (D9, 2026-09-26) — teintes déjà présentes ici ─────
  // La rampe ne distingue que par la clarté : on reprend les emprunts hors rampe
  // de ce fichier. Validateur dataviz (toutes paires, clair et sombre) : tout passe ;
  // CVD 6,4 bleu ↔ pourpre (bande 6-8, légale : chaque ressource est nommée) et
  // vermillon sombre à 2,9:1 sur le thème sombre (libellés visibles).
  'resource-powerup':      '#009E73',            // Bluish Green (= narrative-abnegation)
  'resource-power-weapon': ASSIST_GIVEN_PURPLE,  // Tol Muted Purple
  'resource-vehicle':      SAFE_VERMILLION_DEEP, // (= frag-vehicle)
  'resource-rack':         SAFE_BLUE,

  // ── Rôles d'objectif (D9) — validateur : tout passe, clair et sombre ─────────
  'objective-role-take':   SAFE_BLUE,
  'objective-role-defend': '#009E73',              // Bluish Green
  'objective-role-hold':   ASSIST_RECEIVED_OLIVE,  // olive chaud

  // ── Rôles de portée — rampe ordinale chaude -> neutre -> froide (rangeRoleTokens.test.ts) ──
  'range-role-front': SAFE_VERMILLION, // Ligne de front
  'range-role-mid':   SAFE_GREY,       // Polyvalent
  'range-role-far':   SAFE_BLUE,       // Tireur d'élite

  // ── Heatmaps — axe blue/vermillion ────────────────────────────────────────
  'heatmap-cold':           SAFE_VERMILLION,
  'heatmap-hot':            SAFE_BLUE,
  'heatmap-divergent-low':  SAFE_VERMILLION,
  'heatmap-divergent-high': SAFE_BLUE,
  'heatmap-freq-low':       '#00204D', // fréquence faible — navy cividis (séquentiel CVD-safe)
  'heatmap-freq-high':      '#FFEA46', // fréquence forte  — jaune cividis (séquentiel CVD-safe)

  // ── Fond Relief et cerne des pions ──────────────────────────────────
  'map-relief-base': '#3F8C4F', // Vert
  ...MAP_MARKER_OUTLINE,

  // ── Équipes — axe blue/vermillion CVD-safe ─────────────────────────────────
  'team-ally':  SAFE_BLUE,       // overridable via settings accessibilité
  'team-enemy': SAFE_VERMILLION, // overridable via settings accessibilité
}
