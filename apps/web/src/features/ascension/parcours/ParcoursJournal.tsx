/**
 * ParcoursJournal — « Journal du parcours » : tous les événements au même endroit (objectifs, arcs,
 * records, jalons, séries, paliers, défis du jeu), filtrables par genre. La ligne que l'adresse désigne
 * (`evenement=<genre>:<identifiant>`) est mise en évidence et amenée à l'écran.
 */
import { useEffect, useRef } from 'react'
import { Button } from '@/components/ui/button'
import { EmptyStateNotice } from '@/components/ui/empty-state'
import { Segmented, type SegmentedOption } from '@/components/ui/segmented'
import { ChartCard } from '@/components/ui/chart-card'
import type { AscensionJourneyEvent } from '../types'
import {
  EVENT_KINDS,
  filterEvents,
  findTargetEvent,
  kindLabelKey,
  shortDate,
  type JournalFilter,
  type TargetEvent,
} from './parcours_logic'
import { useParcoursI18n } from './useParcoursI18n'

interface ParcoursJournalProps {
  events: readonly AscensionJourneyEvent[]
  target: TargetEvent | null
  /** Genre filtré ; le serveur ne sert déjà que ce genre. */
  filter: JournalFilter
  onFilter: (filter: JournalFilter) => void
  /** Vrai quand le serveur peut en servir davantage que ce que la page montre. */
  hasMore: boolean
  onMore: () => void
}

export function ParcoursJournal({ events, target, filter, onFilter, hasMore, onMore }: ParcoursJournalProps) {
  const { t, intlTag } = useParcoursI18n()
  const targeted = findTargetEvent(events, target)
  const targetedRef = useRef<HTMLLIElement>(null)
  const visible = filterEvents(events, filter)

  const targetedKey = targeted ? `${targeted.kind}:${targeted.id}` : null
  useEffect(() => {
    if (targetedKey) targetedRef.current?.scrollIntoView?.({ behavior: 'smooth', block: 'center' })
  }, [targetedKey])

  const options: SegmentedOption<JournalFilter>[] = [
    { value: 'all', label: t('ascension_parcours.journal.filter_all') },
    ...EVENT_KINDS.map((k) => ({ value: k, label: t(kindLabelKey(k)) })),
  ]
  return (
    <ChartCard
      testId="parcours-journal"
      title={t('ascension_parcours.journal.title')}
      info={t('ascension_parcours.journal.info')}
      trailing={<Segmented options={options} value={filter} onChange={onFilter} ariaLabel={t('ascension_parcours.journal.filter_label')} />}
    >
      {visible.length === 0 ? (
        <EmptyStateNotice
          title={t('ascension_parcours.journal.empty_title')}
          description={t(
            filter === 'all' ? 'ascension_parcours.journal.empty_description' : 'ascension_parcours.journal.empty_filtered_description',
          )}
        />
      ) : (
        <ul className="-m-3">
          {visible.map((e) => {
            const isTarget = targeted != null && e.kind === targeted.kind && e.id === targeted.id
            return (
              <li
                key={`${e.kind}:${e.id}`}
                ref={isTarget ? targetedRef : undefined}
                data-testid={`event-${e.kind}-${e.id}`}
                data-targeted={isTarget ? 'true' : undefined}
                className={`grid grid-cols-[4.5rem_6.5rem_1fr] items-baseline gap-x-3 border-t border-border px-3 py-2 text-sm first:border-t-0 ${
                  isTarget ? 'bg-muted ring-2 ring-inset ring-primary' : ''
                }`}
              >
                <span className="tabular-nums text-xs text-muted-foreground">{shortDate(e.date, intlTag)}</span>
                <span className="text-xs text-muted-foreground">{t(kindLabelKey(e.kind))}</span>
                <span className="min-w-0">
                  <span className="text-foreground">{e.label}</span>
                  {e.detail && <span className="block text-xs text-muted-foreground">{e.detail}</span>}
                </span>
              </li>
            )
          })}
        </ul>
      )}
      {hasMore && (
        <div className="mt-4 text-center">
          <Button size="sm" variant="outline" onClick={onMore}>
            {t('ascension_parcours.journal.more')}
          </Button>
        </div>
      )}
    </ChartCard>
  )
}
