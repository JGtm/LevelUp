/**
 * SquadFragSection — regroupe les 3 blocs « frags » de l'Escouade.
 *
 * Parti de Contributions vers Synergies, puis vers l'onglet Usages (lot 3 « sections » du
 * 2026-09-22), il REVIENT sur Contributions (SquadContributionsPage, lot L2 du plan
 * PLAN_EMPRISE_ET_CARTES_DEPLACEES_2026-09-26), entre la rangée Stats par minute / Radar
 * synergie et la section Performance. Les trois blocs :
 *   1. Répartition des frags (barres empilées par classe, rendu DOM) —
 *      SquadFragBreakdownCard : comptes dans les segments, repli au-dessus de la barre,
 *      total au bout (lot L2 du plan PLAN_EMPRISE_ET_CARTES_DEPLACEES_2026-09-26).
 *   2. Outils de destruction (chaque frag nommé, D8) — SquadWeaponKillsChart alimenté par
 *      buildSquadToolRows sur `weapon_tools` : légende des joueurs, compte au bout de chaque
 *      barre, pastille de classe devant l'outil, part du joueur en infobulle.
 *   3. Précision (une fiche par joueur, lignes par rôle d'arme) — SquadPrecisionBlock, sous la
 *      Répartition quand la réponse porte des joueurs ; plan de l'affichage de la précision, 4.5.
 */
import { useCallback, useMemo } from 'react'
import { ChartLegend } from '@/components/charts/ChartLegend'
import { InfoTooltip } from '@/components/ui/info-tooltip'
import { formatMessage } from '@/lib/i18n/format'
import { commonManifest } from '@/lib/i18n/generated/common'
import { fragsManifest } from '@/lib/i18n/generated/frags'
import type { FragClassEntry, SquadPrecision, SquadWeaponTools } from '@/lib/api/types'
import { buildSquadToolRows, toolKindLabels } from './charts/squadFragTools'
import { SquadFragBreakdownCard } from './SquadFragBreakdownCard'
import { SquadPrecisionBlock } from './SquadPrecisionBlock'
import { SquadWeaponKillsChart } from './SquadWeaponKillsChart'
import type { SquadText } from './i18n'
import type { Locale } from '@/lib/i18n/locale'

interface SquadFragSectionProps {
  /** Répartition des frags PAR CLASSE par gamertag (agrégat serveur). */
  fragClassesByPlayer: Record<string, FragClassEntry[]>
  weaponTools: SquadWeaponTools | null | undefined
  /** Bloc « Précision » par joueur (réponse de la page) ; absent : pas de bloc. */
  precision?: SquadPrecision | null
  /** gamertag → couleur hex (getSquadPlayerColors). */
  playerColors: Record<string, string>
  /** Encre CSS d'un joueur (palette de la page, `useSquadPlayerPalette`) : fiches de la précision. */
  inkOf: (player: string) => string
  /** Emblème d'un joueur (fiches de la précision), quand la page le connaît. */
  emblemOf?: (player: string) => string | undefined
  /** Ordre stable des joueurs (main d'abord, puis coéquipiers). */
  playerOrder: string[]
  locale: Locale
  t: SquadText
}

export function SquadFragSection({
  fragClassesByPlayer,
  weaponTools,
  precision,
  playerColors,
  inkOf,
  emblemOf,
  playerOrder,
  locale,
  t,
}: SquadFragSectionProps) {
  const classLabel = useCallback(
    (c: string) => formatMessage(fragsManifest, `frags.class.${c}` as never, locale),
    [locale],
  )

  // « Outils de destruction » : les natures sans nom de registre sont nommées ici (le
  // serveur n'écrit aucun libellé) — manifeste `frags` pour la mêlée, les mécaniques et le
  // résidu, i18n Escouade pour les deux catégories de source du film.
  const toolRows = useMemo(
    () => buildSquadToolRows(weaponTools, { labels: toolKindLabels(locale, t.weaponKills) }),
    [weaponTools, locale, t.weaponKills],
  )

  const playerLegend = useMemo(
    () => (toolRows?.players ?? []).map((p) => ({ key: p, label: p, color: playerColors[p] ?? '' })),
    [toolRows, playerColors],
  )

  const breakdownCard = (
    <SquadFragBreakdownCard
      fragClassesByPlayer={fragClassesByPlayer}
      playerOrder={playerOrder}
      playerColors={playerColors}
      classLabel={classLabel}
      emptyTitle={formatMessage(commonManifest, 'common.charts.empty_title', locale)}
      t={t}
    />
  )

  const hasPrecision = (precision?.players ?? []).length > 0

  return (
    <section className="space-y-4">
      {/* Rangée 1 : Répartition, pleine largeur ; rangée 2 : Précision (une fiche par joueur) quand la
          réponse porte des joueurs. */}
      <div className="grid grid-cols-1 gap-4">{breakdownCard}</div>
      {hasPrecision && (
        <SquadPrecisionBlock precision={precision} playerOrder={playerOrder} inkOf={inkOf} emblemOf={emblemOf} locale={locale} />
      )}

      {/* Rangée 3 : Outils de destruction, seul sur sa rangée (pleine largeur). */}
      <SquadWeaponKillsChart
        title={
          <span className="flex items-center gap-1.5">
            {t.weaponKills.title}
            <InfoTooltip content={t.weaponKills.info} />
          </span>
        }
        emptyMessage={t.empty.noBlockData}
        data={toolRows}
        colorByPlayer={playerColors}
        valueText={t.weaponKills.killsShare}
        legend={
          playerLegend.length > 0 ? <ChartLegend items={playerLegend} ariaLabel={t.weaponKills.title} /> : undefined
        }
      />
    </section>
  )
}
