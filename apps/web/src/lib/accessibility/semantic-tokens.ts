/**
 * semantic-tokens.ts — Contrat central de la couche accessibilité.
 *
 * Chaque SemanticToken est un rôle fonctionnel (ex: 'outcome-win').
 * Les palettes font correspondre chaque token à un hex. Les composants
 * et les scales n'utilisent jamais de hex directement — uniquement des tokens.
 *
 * CSS var associée : --ac-<token>  (préfixe "ac" pour "accessibility")
 */

export type SemanticToken =
  // ── Outcomes (4) ───────────────────────────────────────────────────────────
  | 'outcome-win'
  | 'outcome-loss'
  | 'outcome-draw'
  | 'outcome-dnf'

  // ── Perf / qualité — 5 tiers ordinaux (1=meilleur, 5=pire) ────────────────
  // Réutilisés par perfScale, accuracyScale, kdScale, progressScale
  | 'perf-tier-1'
  | 'perf-tier-2'
  | 'perf-tier-3'
  | 'perf-tier-4'
  | 'perf-tier-5'

  // ── Divergent — indicateurs signés (pos/neutre/neg) ────────────────────────
  | 'divergent-pos'
  | 'divergent-neutral'
  | 'divergent-neg'

  // ── Objectif SANS CAMP (1) ─────────────────────────────────────────────────
  //
  // L'encre d'une zone, d'une base ou d'un socle que PERSONNE ne tient. Elle existe à part de
  // `divergent-neutral` pour une raison mesurable (retour utilisateur du 2026-09-08 : « sur les
  // bases, quand elles sont neutres, on a toujours un bleu neutre ») : sur la palette PAR DÉFAUT
  // `divergent-neutral` vaut `#60A5FA`, un BLEU — et sur une carte où « allié » se dit déjà en
  // bleu, un neutre bleu ne se distingue pas. Les palettes daltoniennes, elles, le rendent déjà
  // gris ; le défaut n'existait donc que sur la palette par défaut, ce qui explique qu'il ait
  // survécu aux relectures.
  //
  // ACHROMATIQUE DANS TOUTES LES PALETTES, ET C'EST SA DÉFINITION : « aucun camp » n'a pas de
  // direction à porter. Aucune palette n'a de raison de lui donner une teinte.
  | 'zone-neutral'

  // ── Rôle « ni MVP ni LVP » (1) ─────────────────────────────────────────────
  // Troisième couleur des graphes de rôles : MVP prend `outcome-win`, LVP `outcome-loss`, le reste
  // du temps prend ce gris. Jeton à part de `zone-neutral` (autre rôle : objectif sans camp). Une
  // valeur par palette, la même dans les deux thèmes ; garde-rail : roleNoneToken.test.ts.
  | 'role-none'

  // ── Statuts UI (4) ─────────────────────────────────────────────────────────
  | 'success'
  | 'warning'
  | 'info'
  | 'destructive'

  // ── Comparaisons (3) ───────────────────────────────────────────────────────
  | 'compare-a'
  | 'compare-b'
  | 'compare-c'

  // ── Joueurs d'escouade (4) — identité d'un joueur dans TOUTE l'app ─────────
  // 1 = joueur principal, 2..4 = coéquipiers dans l'ordre de sélection.
  // Famille dédiée (et non des tokens empruntés à d'autres rôles) : ces quatre
  // couleurs sont verrouillées par un garde-rail dédié (contraste ≥ 3:1 sur les
  // deux surfaces produit + écart perceptuel toutes-paires, y compris sous
  // simulation daltonisme) — cf. squadPlayerTokens.test.ts.
  // Source unique d'affectation : `features/squad/colors.ts`.
  | 'squad-player-1'
  | 'squad-player-2'
  | 'squad-player-3'
  | 'squad-player-4'

  // ── Séries de charts (8 max — pile sur Okabe-Ito) ─────────────────────────
  | 'chart-series-1'
  | 'chart-series-2'
  | 'chart-series-3'
  | 'chart-series-4'
  | 'chart-series-5'
  | 'chart-series-6'
  | 'chart-series-7'
  | 'chart-series-8'

  // ── Bonus (1) — cœur de la faille du rejeu 2D (useReplayInks, RIFT_CORE_TOKEN) ─
  // Jusqu'au 2026-09-17 il colorait aussi le segment « assistances » des charts
  // squad/timeseries : ce rôle est passé à `stat-assists` (famille des stats de combat).
  | 'bonus'

  // ── Stats de combat (5) — famille DÉDIÉE (2026-09-17) ─────────────────────
  // Frags, morts, assistances, et SENS d'une assistance entre le joueur et un autre
  // (reçue : l'autre te sert ; donnée : tu le sers). Avant cette famille, chaque page
  // empruntait un rôle voisin (issue, palier de performance, série de graphique, info,
  // comparaison) : cinq teintes d'assistances selon la page, et l'ambre « reçue »
  // identique au joueur d'escouade 2. Valeurs validées palette par palette avec
  // l'utilisateur (PLAN_COULEURS_STATS_COMBAT_2026-09-17) et verrouillées par
  // combatStatTokens.test.ts. RÈGLE : une couleur qui dit « frag / mort / assistance »
  // passe par ces jetons ; une couleur d'équipe, de joueur ou d'issue reste la sienne.
  // La PART de dégâts d'une assistance se dit en tons de la couleur du sens (trois
  // clarté OKLCH du jeton, calculées par `tokenTone`, jamais des opacités), jamais par une
  // autre teinte.
  | 'stat-kills'
  | 'stat-deaths'
  | 'stat-assists'
  | 'assist-received'
  | 'assist-given'

  // ── Précision (3) — barre des tirs du bloc « Précision » ──────────────────
  // `precision-head` : touches à la tête (rose) ; `precision-body` : touches au corps, ou toutes les
  // touches d'une arme sans tête et d'un titre sans tête (bleu) ; `precision-unknown` : touches dont la
  // zone est inconnue (gris). Le manqué est la piste (`bg-muted`), pas un jeton. Garde-fou :
  // precisionTokens.test.ts (3:1 sur la carte et la piste des deux thèmes, séparation sous daltonisme).
  | 'precision-head'
  | 'precision-body'
  | 'precision-unknown'

  // ── Rareté (1) — accent "légendaire", réutilisable hors Battlepass ─────────
  // PAS un doublon de `rarity.ts` (qui reste la SEULE source des 5 teintes de
  // rareté GameCMS, exception tolérée règle couleurs) : `legendary` est un accent
  // générique pour tout état "rare/précieux" qui n'est PAS une rareté de reward
  // (ex. encadré du surbouclier au rejeu 2D — un sur-bouclier est un état de jeu
  // rare et précieux, pas un item du Battlepass). Un seul token, pas cinq : les
  // autres paliers de rareté n'ont pas d'usage hors Battlepass à ce jour.
  | 'legendary'

  // ── Repère « rejeu 3D » des listes (2) — pastille ambre posée dans la colonne « Rejeu » ──
  // `replay-3d` est le fond de la pastille, `replay-3d-text` le texte posé dessus (même couple que les
  // badges narratifs). Dit « le rejeu 3D de ce match est prêt » : jamais une gravité (`warning`).
  | 'replay-3d'
  | 'replay-3d-text'

  // ── Extrême rare (1) — le sommet d'une rampe d'intensité ──────────────────
  // Accent VIOLET pour ce qui sort de l'ordinaire par le HAUT, au-delà de la zone
  // « chaude » : le dernier palier d'une carte de chaleur, là où une poignée de
  // cellules concentre ce que le reste de la carte n'a pas. Même statut générique
  // que `legendary` (un rôle, pas un composant) : `legendary` dit « rare et
  // précieux », `extreme` dit « rare et intense » — un pic, pas un trésor.
  // PAS un token de la famille `heatmap-*` : ces six-là forment des rampes fermées
  // à deux bouts (cold/hot, freq-low/high, divergent-low/high) et sont remappées
  // ensemble ; celui-ci est un troisième point, réutilisable hors heatmap.
  // Composition de la rampe qui l'emploie : `heatmapRampTokens('intensity')`.
  | 'extreme'

  // ── Badges narratifs — fond (7) ────────────────────────────────────────────
  | 'narrative-dominant'
  | 'narrative-humiliation'
  | 'narrative-remontada'
  | 'narrative-debacle'
  | 'narrative-contre-remontada'
  | 'narrative-sabordage'
  | 'narrative-abnegation'

  // ── Badges encounter (4 + 5 solid hub Relations) ───────────────────────────
  | 'narrative-encounter-ally-plus'
  | 'narrative-encounter-tough-enemy'
  | 'narrative-encounter-coriace'
  | 'narrative-encounter-ordinal'
  | 'narrative-encounter-duo-gagnant'
  | 'narrative-encounter-cameleon'
  | 'narrative-encounter-de-longue-date'
  | 'narrative-encounter-recrue'
  | 'narrative-encounter-proie-favorite'
  | 'narrative-encounter-cross-game'

  // ── Badges narratifs — texte (7) ───────────────────────────────────────────
  // Texte sur fond coloré — calculé pour assurer le contraste WCAG AA
  | 'narrative-dominant-text'
  | 'narrative-humiliation-text'
  | 'narrative-remontada-text'
  | 'narrative-debacle-text'
  | 'narrative-contre-remontada-text'
  | 'narrative-sabordage-text'
  | 'narrative-abnegation-text'

  // ── Classes de frags (11) — sunburst « Répartition des frags » ─────────────
  // Famille DÉDIÉE (2026-08-29) : les classes empruntaient des tokens d'autres
  // gammes (perf-tier, narrative, chart-series…) choisis pour leur distance sur la
  // palette DÉFAUT — mais les palettes daltoniennes replient plusieurs de ces
  // tokens sur la MÊME teinte (Okabe-Ito : lourde ≡ grenade ≡ équipement sur le
  // Reddish Purple, épaule ≡ environnement sur le Sky Blue ; Cividis : deux paires
  // exactes aussi). Une famille dédiée permet d'accorder chaque palette SANS
  // toucher aux tokens partagés. Garde-rail par palette : fragClass.guard.test.ts.
  | 'frag-shoulder'
  | 'frag-sidearm'
  | 'frag-heavy'
  | 'frag-melee'
  | 'frag-grenade'
  | 'frag-spartan-ability'
  | 'frag-vehicle'
  | 'frag-turret'
  | 'frag-equipment'
  | 'frag-environmental'
  | 'frag-unattributed'

  // ── Ressources de la carte (4) — onglet Emprise de l'Escouade (2026-09-26) ──
  // Famille DÉDIÉE (décision D9 du plan « Emprise ») : bonus (camouflage +
  // surbouclier), armes spéciales (socles de puissance), véhicules, armes de
  // râtelier. La couleur NOMME une ressource (pastille devant chaque nom) ; le
  // camp se lit aux couleurs d'équipe, jamais à ces jetons.
  | 'resource-powerup'
  | 'resource-power-weapon'
  | 'resource-vehicle'
  | 'resource-rack'

  // ── Rôles d'objectif (3) — Prendre / Défendre / Tenir (2026-09-26) ──────────
  // Famille DÉDIÉE (D9) : la couleur IDENTIFIE un rôle, elle ne juge rien (ni
  // gamme ordinale ni gamme de statut). Remplace l'emprunt `chart-series-1..3`.
  | 'objective-role-take'
  | 'objective-role-defend'
  | 'objective-role-hold'

  // ── Rôles de portée (3) — Ligne de front / Polyvalent / Tireur d'élite (2026-11-14) ──
  // Rampe ORDINALE chaude -> neutre -> froide du ruban « Rôles de portée » (Escouade ›
  // Synergies) : du tiers bas au tiers haut de l'écart au lobby. Elle ordonne, elle ne juge pas
  // (aucune teinte n'est « bonne »). Garde-fou : rangeRoleTokens.test.ts.
  | 'range-role-front'
  | 'range-role-mid'
  | 'range-role-far'

  // ── Heatmaps (6) ──────────────────────────────────────────────────────────
  // cold/hot + divergent : rampes À CONNOTATION (win-rate, K/D → bien/mal).
  // freq-low/high : rampe NEUTRE mono-teinte pour les heatmaps de FRÉQUENCE
  // (intensité d'activité, sans jugement bien/mal). Cf. RelationsMomentsHeatmap.
  | 'heatmap-cold'
  | 'heatmap-hot'
  | 'heatmap-divergent-low'
  | 'heatmap-divergent-high'
  | 'heatmap-freq-low'
  | 'heatmap-freq-high'

  // ── Fond de carte « Relief » et cerne des pions (3) — rejeu 2D, Tactique, Occupation ──
  // `map-relief-base` : la teinte de base de la rampe du fond Relief,
  // UNE valeur par palette et la même dans les deux thèmes ; la rampe de clarté (bas sombre, haut
  // clair) s'en tire par `reliefRamp.ts`, jamais en jetons de plus. Les deux autres sont le CERNE
  // DEUX TONS des pions : bande sombre contre le noyau, filet clair au bord ; mêmes
  // valeurs partout (`palettes/_mapMarkerOutline.ts`). Garde-fou : mapReliefTokens.test.ts.
  | 'map-relief-base'
  | 'marker-outline-band'
  | 'marker-outline-rim'

  // ── Équipes (2) — couleurs configurables via les settings d'accessibilité ─
  // Correspondent aux couleurs d'outline choisies par l'utilisateur in-game.
  | 'team-ally'
  | 'team-enemy'

/** Nom CSS var pour un token : `--ac-outcome-win`, `--ac-perf-tier-1`, etc. */
export function tokenVar(token: SemanticToken): string {
  return `--ac-${token}`
}

/** Valeur CSS var à utiliser dans `style={{ color: ... }}` */
export function tokenCssVar(token: SemanticToken): string {
  return `var(--ac-${token})`
}

/** Une palette = hex pour chaque token. */
export type Palette = Record<SemanticToken, string>

/** Liste exhaustive de tous les tokens — utilisée pour les tests de couverture. */
export const ALL_TOKENS: readonly SemanticToken[] = [
  'outcome-win', 'outcome-loss', 'outcome-draw', 'outcome-dnf',
  'perf-tier-1', 'perf-tier-2', 'perf-tier-3', 'perf-tier-4', 'perf-tier-5',
  'divergent-pos', 'divergent-neutral', 'divergent-neg',
  'zone-neutral', 'role-none',
  'success', 'warning', 'info', 'destructive',
  'compare-a', 'compare-b', 'compare-c',
  'squad-player-1', 'squad-player-2', 'squad-player-3', 'squad-player-4',
  'chart-series-1', 'chart-series-2', 'chart-series-3', 'chart-series-4',
  'chart-series-5', 'chart-series-6', 'chart-series-7', 'chart-series-8',
  'bonus',
  'stat-kills', 'stat-deaths', 'stat-assists', 'assist-received', 'assist-given',
  'precision-head', 'precision-body', 'precision-unknown',
  'legendary',
  'replay-3d', 'replay-3d-text',
  'extreme',
  'narrative-dominant', 'narrative-humiliation', 'narrative-remontada',
  'narrative-debacle', 'narrative-contre-remontada',
  'narrative-sabordage', 'narrative-abnegation',
  'narrative-dominant-text', 'narrative-humiliation-text', 'narrative-remontada-text',
  'narrative-debacle-text', 'narrative-contre-remontada-text',
  'narrative-sabordage-text', 'narrative-abnegation-text',
  'narrative-encounter-ally-plus', 'narrative-encounter-tough-enemy',
  'narrative-encounter-coriace', 'narrative-encounter-ordinal',
  'narrative-encounter-duo-gagnant', 'narrative-encounter-cameleon',
  'narrative-encounter-de-longue-date', 'narrative-encounter-recrue',
  'narrative-encounter-proie-favorite', 'narrative-encounter-cross-game',
  'frag-shoulder', 'frag-sidearm', 'frag-heavy', 'frag-melee', 'frag-grenade',
  'frag-spartan-ability', 'frag-vehicle', 'frag-turret', 'frag-equipment',
  'frag-environmental', 'frag-unattributed',
  'resource-powerup', 'resource-power-weapon', 'resource-vehicle', 'resource-rack',
  'objective-role-take', 'objective-role-defend', 'objective-role-hold',
  'range-role-front', 'range-role-mid', 'range-role-far',
  'heatmap-cold', 'heatmap-hot', 'heatmap-divergent-low', 'heatmap-divergent-high',
  'heatmap-freq-low', 'heatmap-freq-high',
  'map-relief-base', 'marker-outline-band', 'marker-outline-rim',
  'team-ally', 'team-enemy',
] as const
