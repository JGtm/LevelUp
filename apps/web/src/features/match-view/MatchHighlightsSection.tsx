/**
 * MatchHighlightsSection — LA SECTION « TEMPS FORTS » DE L'ONGLET GÉNÉRAL de la page du match : une carte de section
 * REPLIÉE PAR DÉFAUT, posée juste sous le bloc Médias, dont le titre porte le nombre de moments (« Temps forts · 6 »).
 * Dépliée, elle montre le tableau des temps forts du match (`HighlightsTable`).
 *
 * LES TROIS ÉTATS DE LA ROUTE (`lib/highlights`) :
 *  - le titre n'a pas de temps forts (capacité absente, ou 503) : RIEN, pas même la carte ;
 *  - le match n'en a aucun (404, ou liste vide) : la carte existe, et dépliée dit « Aucun moment marquant détecté »
 *    dans un bloc pointillé ;
 *  - un incident de lecture : la carte existe, et dépliée le dit comme tel (jamais l'état vide qui le déguiserait).
 *
 * LE REPLI EST UN BOUTON DANS LE TITRE (`aria-expanded`, `aria-controls`) : la carte garde le gabarit des autres
 * (`SectionCard`), réduite à son bandeau quand elle est repliée (`titleOnly`). L'état est celui de la visite : il ne se
 * retient pas d'un match à l'autre.
 *
 * LES COLONNES DES CLIPS (case, état, génération) ne sont pas là : elles viennent avec les clips, par
 * `extraColumns` du tableau.
 */
import { useId, useState } from 'react'

import { EmptyStateNotice } from '@/components/ui/empty-state'
import { SectionCard } from '@/components/ui/section-card'
import { useMatchHighlights } from '@/lib/highlights/useMatchHighlights'
import { formatMessage } from '@/lib/i18n/format'
import { highlightsManifest, type HighlightsManifestKey } from '@/lib/i18n/generated/highlights'
import type { Locale } from '@/lib/i18n/locale'

import { HighlightsTable } from './HighlightsTable'

export interface MatchHighlightsSectionProps {
  playerSlug: string
  matchId: string
  replayAvailable: boolean
  replay3d: boolean
  locale: Locale
}

export function MatchHighlightsSection({ playerSlug, matchId, replayAvailable, replay3d, locale }: MatchHighlightsSectionProps) {
  const highlights = useMatchHighlights(playerSlug, matchId)
  const [open, setOpen] = useState(false)
  const bodyId = useId()
  if (highlights.kind === 'hidden') return null

  const text = (key: HighlightsManifestKey, vars?: Record<string, string | number>) =>
    formatMessage(highlightsManifest, key, locale, vars)
  // Le nombre n'est connu que pour une réponse lue : en chargement ou en échec, le titre est nu.
  const count = highlights.kind === 'ready' ? highlights.moments.length : highlights.kind === 'empty' ? 0 : null
  const title = count === null ? text('highlights.section.title') : text('highlights.section.title_count', { count })

  return (
    <SectionCard
      title={title}
      label={text('highlights.section.title')}
      titleOnly={!open}
      titleAdornment={(label) => (
        <button
          type="button"
          onClick={() => setOpen((v) => !v)}
          aria-expanded={open}
          aria-controls={open ? bodyId : undefined}
          className="flex w-full items-center gap-2 text-left"
        >
          <span
            aria-hidden="true"
            className={`block h-2 w-2 flex-none border-b-2 border-r-2 border-current transition-transform ${open ? 'rotate-45' : '-rotate-45'}`}
          />
          <span>{label}</span>
        </button>
      )}
    >
      {open && (
        <div id={bodyId} className="p-3" data-testid="match-highlights-body">
          {highlights.kind === 'ready' && (
            <HighlightsTable
              moments={highlights.moments}
              playerSlug={playerSlug}
              matchId={matchId}
              replayAvailable={replayAvailable}
              replay3d={replay3d}
              locale={locale}
            />
          )}
          {highlights.kind === 'empty' && (
            <EmptyStateNotice title={text('highlights.empty.title')} description={text('highlights.empty.description')} />
          )}
          {highlights.kind === 'error' && (
            <EmptyStateNotice title={text('highlights.error.title')} description={text('highlights.error.description')} />
          )}
        </div>
      )}
    </SectionCard>
  )
}
