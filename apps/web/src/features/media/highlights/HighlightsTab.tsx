/**
 * HighlightsTab — l'onglet « Temps forts » de la page Médias : la liste, sur plusieurs matchs, des moments
 * marquants détectés dans les rejeux.
 *
 * Barre de filtres : celle de l'Escouade et de l'Explorer (`useLocalFilterBar` : période, saison, expérience,
 * playlists, modes) avec la composition — le joueur actif fixe et ses coéquipiers — et les sessions
 * (`HighlightsBarExtras`). La composition d'arrivée est celle que la page Escouade a retenue pour ce joueur : les
 * coéquipiers déjà choisis sont cochés. Les moments listés sont ceux du joueur actif et de ceux de ces coéquipiers qui sont
 * ses amis : le serveur ne liste pas un coéquipier hors amis.
 *
 * Le périmètre part au serveur avec le même `filters` que l'Explorer ; la composition y part en xuids. Un
 * coéquipier que l'annuaire ne sait pas traduire arrête la lecture (l'ignorer rendrait une liste différente de
 * celle que la barre annonce) et le dit.
 *
 * LES CLIPS (`_shared/clips`) : une case à cocher avant « Rejeu » et la colonne « État » du clip avant « Joueur »
 * (`clipColumns`), et sous le tableau la barre d'action « Générer les clips ». Sans la capacité de rendu des clips, la page
 * dit que la génération demande l'application de bureau ; avec elle mais sans le droit de générer, l'état de la file se lit seul.
 */
import { useMemo, useState } from 'react'

import { ClipAvailabilityNotice } from '@/features/_shared/clips/ClipAvailabilityNotice'
import { resoudreComposition, sessionsProposees } from '@/features/_shared/compositionResolve'
import { useLocalFilterBar } from '@/features/_shared/useLocalFilterBar'
import { MAX_SELECTION } from '@/features/squad/colors'
import { readStoredTeammates } from '@/features/squad/squadSelectionStorage'
import { useCompositionOptions } from '@/features/squad/useCompositionOptions'
import { useAppShellStore } from '@/stores/appShellStore'

import { HighlightsBarExtras } from './HighlightsBarExtras'
import { HighlightsResults } from './HighlightsResults'
import { HIGHLIGHTS_TEXT } from './i18n'
import { useHighlightsList } from './useHighlightsList'

export function HighlightsTab({ playerSlug }: { playerSlug: string }) {
  const locale = useAppShellStore((s) => s.locale)
  const t = HIGHLIGHTS_TEXT[locale]
  const composition = useCompositionOptions(playerSlug)
  const [teammates, setTeammates] = useState<string[]>(() => readStoredTeammates(playerSlug).slice(0, MAX_SELECTION))
  const [pickedSessions, setPickedSessions] = useState<string[]>([])

  const { bar, committedFilterContext, hasActiveFilters } = useLocalFilterBar({
    playerSlug,
    labels: t.filterLabels,
    // Sessions et composition sont des filtres à part entière : ils comptent dans « y a-t-il un filtre
    // actif ? » et le même bouton de remise à zéro les vide.
    extrasActifs: pickedSessions.length > 0 || teammates.length > 0,
    onResetExtras: () => {
      setPickedSessions([])
      setTeammates([])
    },
    extras: ({ sessionOptions }) => {
      const sessions = sessionsProposees(sessionOptions, false)
      return (
        <HighlightsBarExtras
          playerSlug={playerSlug}
          locale={locale}
          t={t}
          sessions={sessions}
          sessionMatchCounts={new Map(sessionOptions.map((s) => [s.label, s.match_count_filtered]))}
          pickedSessions={pickedSessions}
          onSessionsChange={setPickedSessions}
          teammates={teammates}
          onTeammatesChange={setTeammates}
          composition={composition}
        />
      )
    },
  })

  const resolved = useMemo(() => resoudreComposition(teammates, composition.annuaire), [teammates, composition.annuaire])
  // Tant que l'annuaire n'est pas chargé, la composition attend ; une fois chargé, un nom intraduisible
  // est une composition impossible.
  const attend = teammates.length > 0 && !composition.chargees
  const inconnus = composition.chargees ? resolved.inconnus : []
  const scope = useMemo(
    () => ({ filters: committedFilterContext, soloSessions: pickedSessions, teammateXuids: resolved.xuids }),
    [committedFilterContext, pickedSessions, resolved.xuids],
  )
  const list = useHighlightsList(playerSlug, scope, !attend && inconnus.length === 0)

  return (
    <div className="flex flex-col gap-3" data-testid="highlights-tab">
      {bar}
      <div className="flex flex-col gap-3 px-6 pb-6">
        <ClipAvailabilityNotice />
        <HighlightsResults
          playerSlug={playerSlug}
          t={t}
          list={list}
          filtersActive={hasActiveFilters}
          unknownTeammates={inconnus}
        />
      </div>
    </div>
  )
}
