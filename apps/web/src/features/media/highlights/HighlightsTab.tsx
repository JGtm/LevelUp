/**
 * HighlightsTab — l'onglet « Temps forts » de la page Médias : la liste, sur plusieurs matchs, des moments
 * marquants détectés dans les rejeux.
 *
 * Barre de filtres : celle de l'Escouade et de l'Explorer (`useLocalFilterBar` : période, saison, expérience,
 * playlists, modes) avec la composition — le joueur actif fixe et ses coéquipiers — et les sessions, solo et escouade
 * (`HighlightsBarExtras`). La composition d'arrivée est celle que la page Escouade a retenue pour ce joueur : les
 * coéquipiers déjà choisis qui sont des amis sont cochés. Les moments listés sont ceux du joueur actif et de ceux de ces
 * coéquipiers qui sont ses amis : le serveur ne liste pas un coéquipier hors amis. Le sélecteur ne propose donc que des
 * amis, et une composition mémorisée à l'Escouade perd ses non-amis (ni cochés, ni envoyés) sans toucher à l'Escouade.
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
import { resoudreComposition } from '@/features/_shared/compositionResolve'
import { useLocalFilterBar } from '@/features/_shared/useLocalFilterBar'
import { MAX_SELECTION } from '@/features/squad/colors'
import { readStoredTeammates } from '@/features/squad/squadSelectionStorage'
import { useCompositionOptions } from '@/features/squad/useCompositionOptions'
import { useAppShellStore } from '@/stores/appShellStore'

import { HighlightsBarExtras } from './HighlightsBarExtras'
import { HighlightsResults } from './HighlightsResults'
import { amisSeulement, coequipiersAmis, repartirSessions, sessionsDuSelecteur, videDuSelecteur } from './highlightsLogic'
import { HIGHLIGHTS_TEXT } from './i18n'
import { useHighlightsList } from './useHighlightsList'

export function HighlightsTab({ playerSlug }: { playerSlug: string }) {
  const locale = useAppShellStore((s) => s.locale)
  const t = HIGHLIGHTS_TEXT[locale]
  const composition = useCompositionOptions(playerSlug)
  const [teammates, setTeammates] = useState<string[]>(() => readStoredTeammates(playerSlug).slice(0, MAX_SELECTION))
  const [soloSessions, setSoloSessions] = useState<string[]>([])
  const [squadSessions, setSquadSessions] = useState<string[]>([])

  // Les amis seuls : tant que la liste n'est pas lue, la composition attend (voir `attend`) ; ensuite elle perd ses non-amis.
  const { chargees, amis, amisIllisibles } = composition
  const retenus = useMemo(() => (chargees ? coequipiersAmis(teammates, amis) : teammates), [chargees, teammates, amis])
  const { options, annuaire, joueurXuid } = composition
  const propositions = useMemo(
    () => ({ options: amisSeulement(options, amis), annuaire, joueurXuid }),
    [options, annuaire, joueurXuid, amis],
  )
  const vide = chargees ? videDuSelecteur(propositions.options.length, amis, amisIllisibles) : null

  const { bar, committedFilterContext, hasActiveFilters } = useLocalFilterBar({
    playerSlug,
    labels: t.filterLabels,
    // Sessions et composition sont des filtres à part entière : ils comptent dans « y a-t-il un filtre
    // actif ? » et le même bouton de remise à zéro les vide.
    extrasActifs: soloSessions.length + squadSessions.length > 0 || retenus.length > 0,
    onResetExtras: () => {
      setSoloSessions([])
      setSquadSessions([])
      setTeammates([])
    },
    extras: ({ sessionOptions }) => {
      const sessions = sessionsDuSelecteur(sessionOptions)
      return (
        <HighlightsBarExtras
          playerSlug={playerSlug}
          locale={locale}
          t={t}
          sessions={sessions}
          sessionMatchCounts={new Map(sessionOptions.map((s) => [s.label, s.match_count_filtered]))}
          pickedSessions={[...soloSessions, ...squadSessions]}
          onSessionsChange={(labels) => {
            const parts = repartirSessions(labels, sessionOptions)
            setSoloSessions(parts.solo)
            setSquadSessions(parts.squad)
          }}
          teammates={retenus}
          onTeammatesChange={setTeammates}
          composition={propositions}
          vide={vide}
        />
      )
    },
  })

  const resolved = useMemo(() => resoudreComposition(retenus, composition.annuaire), [retenus, composition.annuaire])
  // Tant que l'annuaire n'est pas chargé, la composition attend ; une fois chargé, un nom intraduisible
  // est une composition impossible.
  const attend = teammates.length > 0 && !composition.chargees
  const inconnus = composition.chargees ? resolved.inconnus : []
  const scope = useMemo(
    () => ({ filters: committedFilterContext, soloSessions, squadSessions, teammateXuids: resolved.xuids }),
    [committedFilterContext, soloSessions, squadSessions, resolved.xuids],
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
