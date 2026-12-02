/**
 * HighlightsResults — ce que l'onglet « Temps forts » montre sous sa barre de filtres : l'attente, l'échec, le
 * bloc d'état vide (affiché, en pointillé, jamais une action impossible), ou le tableau avec ses lignes
 * discrètes (matchs encore sans temps forts, périmètre tronqué). Sous le tableau, la barre d'action des clips : elle n'existe
 * que sur une instance qui rend des clips.
 */
import { Card, CardContent } from '@/components/ui/card'
import { EmptyStateNotice } from '@/components/ui/empty-state'
import { ClipActionBar } from '@/features/_shared/clips/ClipActionBar'

import { HighlightsTable } from './HighlightsTable'
import type { HighlightsText } from './i18n'
import type { useHighlightsList } from './useHighlightsList'

export interface HighlightsResultsProps {
  playerSlug: string
  t: HighlightsText
  list: ReturnType<typeof useHighlightsList>
  /** Un filtre, une session ou un coéquipier restreint la lecture : l'état vide le dit autrement. */
  filtersActive: boolean
  /** Coéquipiers de la composition que la page ne sait pas traduire : la lecture est arrêtée. */
  unknownTeammates: readonly string[]
}

const NOTE_CLASS = 'px-1 text-xs text-muted-foreground'

export function HighlightsResults({ playerSlug, t, list, filtersActive, unknownTeammates }: HighlightsResultsProps) {
  const { query, rows, page, setPage, sorting, setSorting } = list
  if (unknownTeammates.length > 0) {
    return (
      <p role="status" data-testid="highlights-unknown-teammates" className={NOTE_CLASS}>
        {t.unknownTeammates(unknownTeammates.join(', '))}
      </p>
    )
  }
  const data = query.data
  if (!data) {
    if (query.isError) {
      return (
        <p role="alert" className="text-sm text-destructive">
          {t.error}
        </p>
      )
    }
    // Composition en cours de traduction, ou première lecture : une attente, jamais l'état vide.
    return (
      <p role="status" className="text-sm text-muted-foreground">
        {t.loading}
      </p>
    )
  }

  const { summary } = data
  const notes = (
    <>
      {summary.matches_awaiting_highlights > 0 && (
        <p className={NOTE_CLASS} data-testid="highlights-awaiting">
          {t.awaiting(summary.matches_awaiting_highlights)}
        </p>
      )}
      {summary.truncated && (
        <p role="status" className="px-1 text-xs text-warning" data-testid="highlights-truncated">
          {t.truncated}
        </p>
      )}
    </>
  )

  if (summary.total_moments === 0) {
    const vide = filtersActive ? t.emptyFiltered : t.emptyNone
    return (
      <>
        <Card data-testid="highlights-empty">
          <CardContent className="pt-4">
            <EmptyStateNotice title={vide.title} description={vide.description} />
          </CardContent>
        </Card>
        {notes}
      </>
    )
  }

  return (
    <>
      <div className={`transition-opacity ${query.isPlaceholderData ? 'opacity-70' : 'opacity-100'}`}>
        <HighlightsTable
          playerSlug={playerSlug}
          t={t}
          rows={rows}
          total={summary.total_moments}
          page={page}
          onPageChange={setPage}
          sorting={sorting}
          onSortingChange={setSorting}
          sortFields={data.available_sort_fields ?? []}
          footer={<span>{t.count(summary.total_moments, summary.matches_with_moments)}</span>}
        />
      </div>
      {/* La barre d'action des clips : sous le tableau, collée au bas de la zone de défilement. */}
      <ClipActionBar playerSlug={playerSlug} sticky />
      {notes}
    </>
  )
}
