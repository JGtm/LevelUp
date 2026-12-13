/**
 * palettes/okabe-ito.ts — Palette Okabe-Ito (2008).
 *
 * 8 couleurs distinguables par les principaux types de daltonisme
 * (protanopie, deutéranopie, tritanopie).
 *
 * Référence : Okabe M. & Ito K. (2008) "Color Universal Design (CUD)"
 * https://jfly.uni-koeln.de/color/
 *
 * Couleurs brutes :
 *   Black        #000000
 *   Orange       #E69F00
 *   Sky Blue     #56B4E9
 *   Bluish Green #009E73
 *   Yellow       #F0E442
 *   Blue         #0072B2
 *   Vermillion   #D55E00
 *   Reddish Pur  #CC79A7
 *
 * ⚠️  Ce fichier est la SEULE exception à la règle "zéro magic hex" —
 *     c'est sa raison d'être. Ne jamais importer ce fichier depuis un composant.
 */
import type { Palette } from '../semantic-tokens'
import { ENCOUNTER_BADGE_COLORS } from './_encounterColors'
import { MAP_MARKER_OUTLINE } from './_mapMarkerOutline'

export const okabePalette: Palette = {
  // ── Perf tiers — ordinal 5 niveaux, ramp divergent bleu→jaune→vermillion ──
  // Re-mappé v2 : axe blue/orange (Wong 2011, Nature Methods) — l'ancien ramp
  // green→...→vermillion collapsait sur l'axe de confusion deutan.
  'perf-tier-1': '#0072B2', // Blue       — excellent
  'perf-tier-2': '#56B4E9', // Sky Blue
  'perf-tier-3': '#F0E442', // Yellow     — milieu (point neutre)
  'perf-tier-4': '#E69F00', // Orange
  'perf-tier-5': '#D55E00', // Vermillion — pire

  // ── Outcomes — axe blue/vermillion daltonisme-safe ─────────────────────────
  // Trade-off conscient : "win" est bleu (pas vert) sur cette palette ;
  // les composants conservent des indices secondaires (icônes, signes).
  'outcome-win':  '#0072B2', // Blue
  'outcome-loss': '#D55E00', // Vermillion
  'outcome-draw': '#F0E442', // Yellow (libère Sky Blue trop proche du Blue)
  // DNF = pas de résultat → teinte désaturée, comme dans Cividis (#575C6D).
  // Okabe-Ito n'a pas de gris canonique ; on éclaircit ce gris-bleu pour tenir
  // ≥ 3:1 sur les deux surfaces. Libère le Reddish Purple, qui servait aussi à
  // narrative-humiliation : deux verdicts de match ne peuvent plus être confondus.
  'outcome-dnf':  '#6E7B8B', // Gris-bleu désaturé

  // ── Divergent — axe blue/vermillion (Brewer RdBu inversé) ──────────────────
  'divergent-pos':     '#0072B2', // Blue
  'divergent-neutral': '#888888', // Gris (pas de connotation directionnelle)
  'divergent-neg':     '#D55E00', // Vermillion

  // ── Objectif sans camp ─────────────────────────────────────────────────────
  'zone-neutral': '#888888', // Même gris : « aucun camp » n'a pas de direction non plus

  // ── Rôle « ni MVP ni LVP » ─────────────────────────────────────────────────
  'role-none': '#888888', // gris

  // ── Statuts UI ─────────────────────────────────────────────────────────────
  'success':     '#009E73', // Bluish Green (statut UI conventionnel — non binaire)
  'warning':     '#E69F00', // Orange
  'info':        '#56B4E9', // Sky Blue
  'destructive': '#D55E00', // Vermillion

  // ── Comparaisons ───────────────────────────────────────────────────────────
  'compare-a': '#0072B2', // Blue
  'compare-b': '#CC79A7', // Reddish Purple
  'compare-c': '#009E73', // Bluish Green

  // ── Joueurs d'escouade ─────────────────────────────────────────────────────
  // Contrainte du garde-rail (squadPlayerTokens.test.ts) : contraste ≥ 3:1 sur
  // les DEUX surfaces produit + ΔE OKLab toutes-paires ≥ 15 en vision normale
  // et ≥ 8 sous protanopie/deutéranopie. Deux teintes brutes ne peuvent pas
  // servir telles quelles, on garde la teinte et on baisse la luminosité :
  //   - Orange #E69F00 est trop clair (2.21 seulement sur la surface claire) ;
  //     Vermillion, qui passerait, est déjà outcome-loss / team-enemy → un
  //     coéquipier prendrait la couleur du camp adverse dans la vue Match ;
  //   - Reddish Purple #CC79A7 brut tombe à ΔE deutan 7.5 contre Bluish Green.
  // Le set retenu vaut ΔE min 17.4 (normal) / 9.6 (protan) / 10.5 (deutan) et
  // n'entre en collision avec aucun token outcome/narratif de cette palette.
  'squad-player-1': '#0072B2', // Blue                      — joueur principal
  'squad-player-2': '#B77E00', // Orange assombri  (× 0.60) — coéquipier 1
  'squad-player-3': '#8E5374', // Reddish Purple assombri   — coéquipier 2
  'squad-player-4': '#009E73', // Bluish Green              — coéquipier 3

  // ── Chart series — réordonnées pour distance maximale en deutan ────────────
  // 2 premières séries = paire la plus discriminable (Blue/Orange).
  // À 4 séries : Blue/Orange/SkyBlue/Vermillion — toutes paires ≥ 30 ΔE en deutan.
  // Black retiré (invisible sur fond sombre) → remplacé par gris clair en s8.
  'chart-series-1': '#0072B2', // Blue
  'chart-series-2': '#E69F00', // Orange
  'chart-series-3': '#56B4E9', // Sky Blue
  'chart-series-4': '#D55E00', // Vermillion
  'chart-series-5': '#009E73', // Bluish Green
  'chart-series-6': '#F0E442', // Yellow
  'chart-series-7': '#CC79A7', // Reddish Purple
  'chart-series-8': '#BBBBBB', // Gris clair (substitut de Black)

  // ── Bonus (cœur de la faille du rejeu ; ex-assistances, cf. stat-assists) — Reddish Purple : distinct du perf-tier-3 jaune et
  //     des joueurs squad (bleu/vert). Pas de collision en Okabe-Ito.
  'bonus': '#CC79A7', // Reddish Purple
  // Stats de combat (2026-09-17) — ΔE ≥ 15 et daltonisme ≥ 8 ; contraste exigé sur UNE
  // surface (bleu ciel et orange ne tiennent pas 3:1 sur fond clair sans collision).
  'stat-kills': '#008E68',      // Bluish Green assombri (× 0.90)
  'stat-deaths': '#D55E00',     // Vermillion
  'stat-assists': '#56B4E9',    // Sky Blue
  'assist-received': '#E69F00', // Orange
  'assist-given': '#CC79A7',    // Reddish Purple

  // ── Précision — barre des tirs (precisionTokens.test.ts) ──
  'precision-head':    '#D55E00', // Vermillion — tête (le Reddish Purple se confondait avec le bleu en protanopie)
  'precision-body':    '#0B7AC0', // Blue éclairci — corps (3:1 sur la piste sombre)
  'precision-unknown': '#888888', // gris neutre — zone inconnue

  // ── Rareté — accent légendaire (encadré surbouclier du rejeu 2D, etc.) ──────
  // Yellow : le plus "or" du set CVD-safe, et DISTINCT de `warning` (Orange) —
  // contrairement au défaut (où warning et perf-tier-3 partagent déjà l'ambre),
  // Okabe-Ito n'a que 8 teintes fixes : on évite ici une collision évitable.
  'legendary': '#F0E442', // Yellow
  // Repère « rejeu 3D » des listes : Orange d'Okabe-Ito, texte noir
  'replay-3d': '#E69F00', 'replay-3d-text': '#000000',

  // ── Extrême rare — Reddish Purple, la 8e couleur d'Okabe-Ito ──────────────
  // Elle ne collapse sur aucun des deux axes de confusion (protan/deutan) avec le
  // Blue et le Vermillion qui la précèdent sur la rampe d'intensité.
  'extreme': '#CC79A7', // Reddish Purple

  // ── Badges narratifs ────────────────────────────────────────────────────────
  // Texte calculé pour contraste WCAG AA sur le fond correspondant
  'narrative-dominant':              '#009E73', // Bluish Green
  'narrative-dominant-text':         '#000000', // noir sur vert clair
  'narrative-humiliation':           '#CC79A7', // Reddish Purple
  'narrative-humiliation-text':      '#000000', // noir (luminosité 0.62 > 0.45)
  'narrative-remontada':             '#56B4E9', // Sky Blue (remplace navy #0072B2 risqué)
  'narrative-remontada-text':        '#000000', // noir sur bleu ciel
  // Vermillion BRUT est déjà outcome-loss / team-enemy / divergent-neg : une
  // débâcle est un verdict qui se superpose à une défaite, les deux ne peuvent
  // pas porter exactement le même fond (même raison que outcome-dnf ↔
  // narrative-humiliation ci-dessus). Okabe-Ito n'ayant que 8 teintes toutes
  // affectées, on garde la teinte et on baisse la luminosité — technique déjà
  // employée pour squad-player-2 (« Orange assombri × 0.60 »). × 0.75 ici.
  'narrative-debacle':               '#A04700', // Vermillion assombri (× 0.75)
  'narrative-debacle-text':          '#FFFFFF', // blanc sur vermillion sombre (6.2) — noir tombe à 3.40
  'narrative-contre-remontada':      '#E69F00', // Orange (remplace cyan #33D6FF trop proche)
  'narrative-contre-remontada-text': '#000000', // noir sur orange
  // Blue BRUT est outcome-win : un badge de défaite ne peut pas porter la couleur de
  // la victoire. Les 8 teintes étant affectées, même technique que narrative-debacle :
  // teinte gardée, luminosité baissée. Reddish Purple × 0.60 — assez sombre pour ne
  // pas se confondre avec narrative-humiliation (Reddish Purple brut).
  'narrative-sabordage':             '#7A4964', // Reddish Purple assombri (× 0.60)
  'narrative-sabordage-text':        '#FFFFFF',
  // Yellow BRUT est outcome-draw : couleur propre par la même technique (× 0.75).
  'narrative-abnegation':            '#B4AB32', // Yellow assombri (× 0.75)
  'narrative-abnegation-text':       '#000000',

  // ── Badges encounter — axe blue/vermillion daltonisme-safe ────────────────
  // (set sombre distinct AA-blanc, palette-invariant — cf. _encounterColors.ts ;
  //  les teintes Okabe claires échouaient le texte blanc ; labels disambiguent)
  ...ENCOUNTER_BADGE_COLORS,


  // ── Classes de frags — famille dédiée (2026-08-29) ─────────────────────────
  // AVANT cette famille, les tokens empruntés collapsaient : lourde ≡ grenade ≡
  // équipement (#CC79A7) et épaule ≡ environnement (#56B4E9) — 5 classes du
  // sunburst sur 2 teintes pour les daltoniens. 11 classes > 8 teintes Okabe :
  // on garde les 8 teintes et on AJOUTE des dérivés de luminosité (technique déjà
  // employée : squad-player-2/3, narrative-debacle) — la clarté survit aux
  // simulations protan/deutan, et le double encodage (labels, anneaux, légende)
  // porte le sens (P1.2).
  'frag-shoulder':        '#56B4E9', // Sky Blue
  'frag-sidearm':         '#F0E442', // Yellow
  'frag-heavy':           '#CC79A7', // Reddish Purple
  'frag-melee':           '#BBBBBB', // gris clair
  'frag-grenade':         '#E69F00', // Orange (l'ambre du défaut)
  'frag-spartan-ability': '#0072B2', // Blue
  // Véhicule et tourelle ÉCHANGÉS le 2026-09-26 (D9) : véhicule = orange des véhicules.
  'frag-vehicle':         '#A04700', // Vermillion assombri (× 0.75) (= resource-vehicle)
  'frag-turret':          '#009E73', // Bluish Green
  'frag-equipment':       '#8E5374', // Reddish Purple assombri (dérivé squad-player-3)
  'frag-environmental':   '#013A63', // Blue assombri (dérivé heatmap-freq-low)
  'frag-unattributed':    '#888888', // gris neutre (résidu)

  // ── Ressources de la carte (D9, 2026-09-26) — teintes déjà présentes ici ─────
  // Validateur dataviz (toutes paires) : AUCUN jeu de 4 teintes de cette palette ne
  // passe tout. Retenu : pire ΔE normal 18,7, CVD 7,6 (bande 6-8, légale : chaque
  // ressource est nommée) ; seul écart, le Reddish Purple sort de la bande de clarté
  // du thème sombre de 0,009 (L 0,679 > 0,67) — plus clair, donc toujours lisible.
  // L'alternative sans pourpre (ocre #B77E00) tombait à ΔE 14,5 entre armes
  // spéciales et véhicules, deux ressources voisines : écartée.
  'resource-powerup':      '#009E73', // Bluish Green
  'resource-power-weapon': '#CC79A7', // Reddish Purple (= frag-heavy)
  'resource-vehicle':      '#A04700', // Vermillion assombri (= frag-vehicle)
  'resource-rack':         '#0072B2', // Blue

  // ── Rôles d'objectif (D9) — validateur : tout passe, clair et sombre ─────────
  'objective-role-take':   '#0072B2', // Blue
  'objective-role-defend': '#009E73', // Bluish Green
  'objective-role-hold':   '#B77E00', // Orange assombri (× 0.60, = squad-player-2)

  // ── Rôles de portée — rampe ordinale chaude -> neutre -> froide (rangeRoleTokens.test.ts) ──
  'range-role-front': '#D55E00', // Vermillion — Ligne de front
  'range-role-mid':   '#888888', // Gris — Polyvalent
  'range-role-far':   '#0072B2', // Blue — Tireur d'élite

  // ── Heatmaps — axe blue/vermillion ────────────────────────────────────────
  'heatmap-cold':           '#D55E00', // Vermillion — mauvais
  'heatmap-hot':            '#0072B2', // Blue       — bon
  'heatmap-divergent-low':  '#D55E00', // K/D bas
  'heatmap-divergent-high': '#0072B2', // K/D haut
  'heatmap-freq-low':       '#013A63', // fréquence faible — bleu sombre (neutre, mono-teinte)
  'heatmap-freq-high':      '#56B4E9', // fréquence forte  — Sky Blue    (neutre, mono-teinte)

  // ── Fond Relief et cerne des pions ──────────────────────────────────
  'map-relief-base': '#7559B5', // Violet
  ...MAP_MARKER_OUTLINE,

  // ── Équipes — axe Blue/Vermillion daltonisme-safe ──────────────────────────
  'team-ally':  '#0072B2', // Blue       — overridable via settings accessibilité
  'team-enemy': '#D55E00', // Vermillion — overridable via settings accessibilité
}
