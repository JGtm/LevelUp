/**
 * MatchHighlightsSection — LA SECTION « TEMPS FORTS » DE L'ONGLET GÉNÉRAL de la page du match : une carte de section
 * REPLIÉE PAR DÉFAUT, posée juste sous le bloc Médias, dont le titre porte le nombre de moments (« Temps forts · 6 »).
 * Dépliée, elle montre le tableau des temps forts du match (`HighlightsTable`).
 *
 * LES TROIS ÉTATS DE LA ROUTE (`lib/highlights`) :
 *  - le titre n'a pas de temps forts (capacité absente, ou 503) : RIEN, pas même la carte ;
 *  - le match n'a pas de fichier de temps forts (404 : rien n'a été cherché) : la carte existe, sans compte, et dépliée dit
 *    « Temps forts pas encore calculés pour ce match » dans un bloc pointillé, sans action ;
 *  - le fichier est lu et ne porte aucun moment : la carte existe (« Temps forts · 0 »), et dépliée dit « Aucun moment
 *    marquant détecté » dans un bloc pointillé ;
 *  - un incident de lecture : la carte existe, et dépliée le dit comme tel (jamais l'état vide qui le déguiserait).
 *
 * LE REPLI EST UN BOUTON DANS LE TITRE (`aria-expanded`, `aria-controls`) : la carte garde le gabarit des autres
 * (`SectionCard`), réduite à son bandeau quand elle est repliée (`titleOnly`). L'état est celui de la visite : il ne se
 * retient pas d'un match à l'autre.
 *
 * LES CLIPS : la case à cocher en tête de chaque ligne et la colonne « État » avant « Joueur » (`matchClipColumns`, par
 * `extraColumns` du tableau), et sous le tableau la barre d'action « Générer les clips » restreinte aux moments de ce match.
 * Hors application de bureau, une phrase dit que la génération demande le poste : les temps forts restent consultables.
 */
import { useId, useMemo, useState } from 'react'

import { ClipActionBar } from '@/features/_shared/clips/ClipActionBar'
import { ClipAvailabilityNotice } from '@/features/_shared/clips/ClipAvailabilityNotice'
import { isMomentPicked, PICKED_ROW_CLASS, useClipSupport } from '@/features/_shared/clips/useClips'
import { EmptyStateNotice } from '@/components/ui/empty-state'
import { SectionCard } from '@/components/ui/section-card'
import { useMatchHighlights } from '@/lib/highlights/useMatchHighlights'
import { formatMessage } from '@/lib/i18n/format'
import { highlightsManifest, type HighlightsManifestKey } from '@/lib/i18n/generated/highlights'
import type { Locale } from '@/lib/i18n/locale'

import { HighlightsTable } from './HighlightsTable'
import { buildMatchClipColumns } from './matchClipColumns'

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
  const clips = useClipSupport()
  const moments = highlights.kind === 'ready' ? highlights.moments : null
  const { available, canGenerate, t: clipsText } = clips
  const extraColumns = useMemo(
    () => (moments ? buildMatchClipColumns({ matchId, moments, available, canGenerate, t: clipsText }) : []),
    [matchId, moments, available, canGenerate, clipsText],
  )
  if (highlights.kind === 'hidden') return null

  const text = (key: HighlightsManifestKey, vars?: Record<string, string | number>) =>
    formatMessage(highlightsManifest, key, locale, vars)
  // Le nombre n'est connu que pour une réponse lue : en chargement ou en échec, le titre est nu.
  const count = highlights.kind === 'ready' ? highlights.moments.length : highlights.kind === 'empty' ? 0 : null
  const base = count === null ? text('highlights.section.title') : text('highlights.section.title_count', { count })
  // Replié, le titre dit aussi combien de moments de ce match sont cochés.
  const picked = moments ? moments.filter((m) => isMomentPicked(clips, matchId, m.id)).length : 0
  const title = picked > 0 ? `${base} · ${clipsText.sectionPicked(picked)}` : base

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
            <div className="flex flex-col gap-3">
              <ClipAvailabilityNotice includeReadOnly={false} />
              <HighlightsTable
                moments={highlights.moments}
                playerSlug={playerSlug}
                matchId={matchId}
                replayAvailable={replayAvailable}
                replay3d={replay3d}
                locale={locale}
                extraColumns={extraColumns}
                rowClassName={(m) => (isMomentPicked(clips, matchId, m.id) ? PICKED_ROW_CLASS : undefined)}
              />
              <ClipActionBar playerSlug={playerSlug} scopeMatchId={matchId} />
            </div>
          )}
          {highlights.kind === 'empty' && (
            <EmptyStateNotice title={text('highlights.empty.title')} description={text('highlights.empty.description')} />
          )}
          {highlights.kind === 'pending' && (
            <EmptyStateNotice title={text('highlights.pending.title')} description={text('highlights.pending.description')} />
          )}
          {highlights.kind === 'error' && (
            <EmptyStateNotice title={text('highlights.error.title')} description={text('highlights.error.description')} />
          )}
        </div>
      )}
    </SectionCard>
  )
}
