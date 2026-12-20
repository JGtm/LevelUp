/**
 * MatchStatCards — composants KPI pour le Match View.
 *
 * C6 : MatchVsStatCard      — extrait dans MatchVsStatCard.tsx (règle 500 lignes)
 * C7 : MatchSummaryCardsSection — grille 4 cartes onglet Résumé
 *
 * NATIVE_COMPONENTS item C7 (C6 : voir MatchVsStatCard.tsx).
 */
import type { MatchExpectedStats, MatchSummaryKpis } from '@/lib/api/types'
import { formatDurationMShort } from '@/lib/formatters'
import {
  formatOffensiveConversion,
  formatDefensiveResistance,
  combatYieldToken,
} from '@/lib/formatters/combatYield'
import { formatMessage } from '@/lib/i18n/format'
import { matchViewManifest, type MatchViewManifestKey } from '@/lib/i18n/generated/match_view'
import { useAppShellStore } from '@/stores/appShellStore'
import { useProvidesDamageTaken, useProvidesTeamMmr } from '@/lib/damage/effectiveHp'
import { MatchVsStatCard } from './MatchVsStatCard'

// Tooltip "Vie moy." : MatchSummaryKpis n'expose la vie moyenne qu'en chaîne M:SS
// (pas de champ secondes) : on la reparse pour le formatter canonique
// formatDurationMShort ("1:05" -> "1m05s"), levant l'ambiguïté d'un MM:SS.
function avgLifeTitle(mmss?: string | null): string | undefined {
  if (!mmss?.includes(':')) return undefined
  const [m, s] = mmss.split(':').map(Number)
  const short = formatDurationMShort(m * 60 + s)
  return short === '-' ? undefined : short
}

// ---------------------------------------------------------------------------
// C7 — MatchSummaryCardsSection (grille cartes onglet Résumé)
// ---------------------------------------------------------------------------

interface MatchSummaryCardsSectionProps {
  kpis: MatchSummaryKpis
  expectedStats: MatchExpectedStats
  /** Rendement (OffensiveConversion) du joueur — ligne is_me du scoreboard. */
  offensiveConversion?: number | null
  /** Résistance (DefensiveResistance) du joueur — ligne is_me du scoreboard. */
  defensiveResistance?: number | null
  /** Dégâts/frag (DamageDealt / kills) du joueur — sous-valeur du Rendement, comme la hero KPI accueil. */
  damagePerKill?: number | null
  /** Dégâts/mort (DamageTaken / morts) du joueur — sous-valeur de la Résistance. */
  damagePerDeath?: number | null
}

export function MatchSummaryCardsSection({
  kpis,
  expectedStats,
  offensiveConversion,
  defensiveResistance,
  damagePerKill,
  damagePerDeath,
}: MatchSummaryCardsSectionProps) {
  const { expected_kills, expected_deaths, expected_assists } = expectedStats
  const locale = useAppShellStore((s) => s.locale)
  const t = (key: MatchViewManifestKey, vars?: Record<string, unknown>) =>
    formatMessage(matchViewManifest, key, locale, vars)
  // false (Halo 5 : API sans damage_taken) → Résistance non calculable : carte N/A
  // (au lieu de 0% trompeur), sans sous-valeur dégâts/mort ni accent rouge.
  // Défaut true (Infinite) → carte Résistance inchangée.
  const providesDamageTaken = useProvidesDamageTaken()
  // Capability MMR d'équipe : Halo 5 ne porte PAS de MMR (carnage cryptum sans
  // MMR équipe/adverse → no_team_mmr). On masque entièrement la card MMR pour
  // les titres sans la capability (au lieu d'afficher une card vide/à tiret).
  const providesTeamMmr = useProvidesTeamMmr()

  // Dégâts/frag (Rendement) et dégâts/mort (Résistance), arrondis comme l'Explorer
  // et la hero KPI de l'accueil. Affichés en sous-valeur sous le pourcentage.
  const dmgPerKillLabel =
    damagePerKill != null && Number.isFinite(damagePerKill)
      ? t('match_view.cards.yield_dmg_per_kill', { n: Math.round(damagePerKill) })
      : undefined
  const dmgPerDeathLabel =
    providesDamageTaken && damagePerDeath != null && Number.isFinite(damagePerDeath)
      ? t('match_view.cards.yield_dmg_per_death', { n: Math.round(damagePerDeath) })
      : undefined

  // expected K/D : valeurs du back directement. Pour Halo 5 (pas d'API skill), elles
  // viennent du modèle local count∝durée (TrueSkill 2-like, validé +13%/+5% sur 3135
  // matchs) ; sinon de l'API skill. Le flag locally_estimated pilote le label.
  const killsDelta =
    kpis.kills != null && expected_kills != null ? kpis.kills - expected_kills : null

  const deathsDelta =
    kpis.deaths != null && expected_deaths != null ? kpis.deaths - expected_deaths : null

  const assistsDelta =
    kpis.assists != null && expected_assists != null ? kpis.assists - expected_assists : null

  // « Estimé localement » : flag backend — les expected K/D viennent du modèle
  // local count∝durée (Halo 5, pas d'API skill), pas de l'API. On le signale
  // honnêtement plutôt que de les présenter au même rang que des valeurs API.
  const locallyEstimated = expectedStats.locally_estimated ?? false

  return (
    <div className="space-y-2">
      {/* Répartition fluide : auto-fit + minmax(1fr) → les cartes RÉELLEMENT
          rendues se partagent équitablement la largeur, sans trous quand des
          cartes sont masquées (H5 : pas de MMR/Résistance). */}
      <div className="grid grid-cols-[repeat(auto-fit,minmax(9rem,1fr))] gap-3">
      {providesTeamMmr && (
        <MatchVsStatCard
          label={t('match_view.cards.mmr_team_vs_enemy')}
          primary={kpis.team_mmr ?? null}
          secondary={kpis.enemy_mmr ?? null}
          primaryLabel={t('match_view.cards.label_ally')}
          secondaryLabel={t('match_view.cards.label_enemy')}
          delta={kpis.delta_mmr ?? null}
          lowerIsBetter={false}
          precision={0}
        />
      )}
      <MatchVsStatCard
        label={t('match_view.cards.frags_vs_expected')}
        primary={kpis.kills ?? null}
        secondary={expected_kills != null ? Math.round(expected_kills) : null}
        primaryLabel={t('match_view.cards.label_real')}
        secondaryLabel={t('match_view.cards.label_expected')}
        delta={killsDelta}
        lowerIsBetter={false}
        precision={0}
      />
      <MatchVsStatCard
        label={t('match_view.cards.deaths_vs_expected')}
        primary={kpis.deaths ?? null}
        secondary={expected_deaths != null ? Math.round(expected_deaths) : null}
        primaryLabel={t('match_view.cards.label_real')}
        secondaryLabel={t('match_view.cards.label_expected')}
        delta={deathsDelta}
        lowerIsBetter={true}
        precision={0}
      />
      <MatchVsStatCard
        label={t('match_view.cards.assists_vs_expected')}
        primary={kpis.assists ?? null}
        secondary={expected_assists != null ? Math.round(expected_assists) : null}
        primaryLabel={t('match_view.cards.label_real')}
        secondaryLabel={t('match_view.cards.label_expected')}
        delta={assistsDelta}
        lowerIsBetter={false}
        precision={0}
      />
      <MatchVsStatCard
        label={t('match_view.cards.avg_life')}
        primary={kpis.average_life ?? null}
        primaryTitle={avgLifeTitle(kpis.average_life)}
        fixedAccent="divergent-neutral"
      />
      {/* Aide ⓘ : un pourcentage rapporté à une vie de Spartan ne se lit pas sans sa
          définition. MÊME texte que les cartes Escouade, moins la mention des zones de
          fond — il n'y en a pas sur une tuile KPI. */}
      <MatchVsStatCard
        label={t('match_view.cards.rendement')}
        primary={formatOffensiveConversion(offensiveConversion)}
        primaryLabel={dmgPerKillLabel}
        fixedAccent={combatYieldToken(offensiveConversion, null)}
        help={t('match_view.cards.rendement_help')}
      />
      {providesDamageTaken && (
        <MatchVsStatCard
          label={t('match_view.cards.resistance')}
          primary={formatDefensiveResistance(defensiveResistance)}
          primaryLabel={dmgPerDeathLabel}
          fixedAccent={combatYieldToken(null, defensiveResistance)}
          help={t('match_view.cards.resistance_help')}
        />
      )}
      </div>
      {locallyEstimated && (
        <p
          className="text-2xs italic text-muted-foreground"
          title={t('match_view.cards.locally_estimated_hint')}
        >
          {t('match_view.cards.locally_estimated')}
        </p>
      )}
    </div>
  )
}
