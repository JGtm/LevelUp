/**
 * RelationsMomentsSection — section « Moments & Rivalités » (Phase 3a).
 *
 * Affichée en permanence : la donnée (heatmap relation × heure / jour / jour et moment +
 * cartes revanche) est chargée d'office via useRelationsMoments. Heatmap « Rythme des
 * rencontres » avec trois découpages, « Par jour et moment » ouvert par défaut. Frises + WR
 * glissant via wrappers existants. Strings via palmares.toml (FR/EN).
 */
import { Fragment, useMemo } from 'react'
import { useNavigate } from '@tanstack/react-router'
import { useTitleSlug } from '@/lib/title-routing'

import { Spinner } from '@/components/ui/spinner'
import type { FilterContextInput } from '@/lib/api/types'
import { useRelationsPrefsStore, type RelationsHeatmapMode } from '@/stores/relationsPrefsStore'

import type { PalmaresText } from './i18n'
import { useRelationsMoments } from './queries'
import { buildRelationsHeatmapView } from './relationsHeatmapView'
import { RelationsMomentsHeatmap, type HeatmapTooltipText } from './RelationsMomentsHeatmap'
import { RelationsRivalryCards } from './RelationsRivalryCards'

type MomentsText = PalmaresText['relations']['moments']

// Ordre des boutons du sélecteur de découpage (celui de la maquette validée).
const HEATMAP_MODES: readonly RelationsHeatmapMode[] = ['hour', 'day', 'daymoment']

const MODE_LABELS: Record<RelationsHeatmapMode, (t: MomentsText) => string> = {
  hour: (t) => t.heatmapByHour,
  day: (t) => t.heatmapByDay,
  daymoment: (t) => t.heatmapByDayMoment,
}

/** Bornes de chaque moment (la nuit suit le soir), sous la grille « Par jour et moment ». */
function MomentsLegend({ text }: { text: MomentsText }) {
  return (
    <dl
      className="grid grid-cols-[auto_1fr] gap-x-4 gap-y-1 rounded-lg border border-border bg-card p-4 text-sm"
      data-testid="palmares-heatmap-moments-legend"
    >
      {text.momentLabels.map((label, i) => (
        <Fragment key={label}>
          <dt className="font-medium text-foreground">{label}</dt>
          <dd className="text-muted-foreground">{text.momentHelp[i]}</dd>
        </Fragment>
      ))}
    </dl>
  )
}

interface Props {
  playerSlug: string
  filterContext: FilterContextInput
  filterHash: string
  text: MomentsText
}

export function RelationsMomentsSection({ playerSlug, filterContext, filterHash, text }: Props) {
  const { data, isLoading, isError } = useRelationsMoments(playerSlug, filterContext, filterHash, true)
  const mode = useRelationsPrefsStore((s) => s.heatmapMode)
  const setMode = useRelationsPrefsStore((s) => s.setHeatmapMode)
  const navigate = useNavigate()
  const titleSlug = useTitleSlug()

  // Clic sur un duel de la frise revanche → match view (playerSlug déjà en props).
  const onMatchClick = (matchId: string) => {
    void navigate({
      to: '/{-$lang}/t/$titleSlug/players/$playerSlug/matches/$matchId',
      params: { titleSlug, playerSlug, matchId },
    })
  }

  // Cellules, colonnes et titre d'axe du découpage choisi (logique pure : relationsHeatmapView).
  const view = useMemo(() => buildRelationsHeatmapView(mode, data, text), [mode, data, text])

  // Libellés du tooltip : l'étiquette du bucket suit le découpage (créneau / jour / jour et moment).
  const tooltipText: HeatmapTooltipText = {
    playerLabel: text.tooltipPlayer,
    bucketTypeLabel: view.bucketTypeLabel,
    matchesLabel: text.tooltipMatches,
    emptyCell: text.tooltipEmptyCell,
  }

  return (
    <>
      {/* Section « Rythme des rencontres » : heatmap relation × créneau */}
      <section className="flex flex-col gap-3" data-testid="palmares-relations-moments">
        <h2 className="text-base font-semibold text-foreground">{text.sectionTitle}</h2>
        {isLoading && (
          <div className="flex items-center justify-center py-12">
            <Spinner size="md" />
          </div>
        )}
        {!isLoading && (isError || !data) && (
          <p className="text-sm text-muted-foreground">{text.unavailable}</p>
        )}
        {!isLoading && data && (
          <div className="flex flex-col gap-2">
            <div
              className="inline-flex self-start rounded-lg border border-border bg-card p-0.5"
              data-testid="palmares-heatmap-mode"
            >
              {HEATMAP_MODES.map((m) => (
                <button
                  key={m}
                  type="button"
                  aria-pressed={mode === m}
                  onClick={() => setMode(m)}
                  className={`rounded-md px-3 py-1 text-xs font-medium transition-colors ${
                    mode === m ? 'bg-primary text-primary-foreground' : 'text-muted-foreground hover:text-foreground'
                  }`}
                >
                  {MODE_LABELS[m](text)}
                </button>
              ))}
            </div>
            <RelationsMomentsHeatmap
              cells={view.cells}
              bucketLabels={view.bucketLabels}
              emptyMessage={text.heatmapEmpty}
              tooltipText={tooltipText}
              dayMoment={view.dayMoment}
            />
            {mode === 'daymoment' && <MomentsLegend text={text} />}
          </div>
        )}
      </section>

      {/* Section « Rivaux » : cartes de rivaux (sœur de la précédente) */}
      {!isLoading && data && (
        <section className="flex flex-col gap-3">
          <h2 className="text-base font-semibold text-foreground">{text.rivalriesTitle}</h2>
          <RelationsRivalryCards rivalries={data.rivalries ?? []} t={text} onMatchClick={onMatchClick} />
        </section>
      )}
    </>
  )
}
