/**
 * AscensionParcoursTab — onglet « Parcours » : ce que le joueur a accompli. Le serveur sert tout dans une
 * réponse (`GET /players/{slug}/ascension/journey`). Ordre des blocs : note et événements sur 12 mois,
 * prestige et prestige des amis, défis du jeu, journal, records, activité et séries, prochains jalons.
 *
 * Le filtre par genre et la taille du journal sont demandés au serveur (`useJournalWindow`). Le paramètre d'adresse `evenement` (`<genre>` ou `<genre>:<identifiant>`) désigne une ligne du journal,
 * un genre à filtrer, le bloc des défis du jeu (`defi`) ou celui du prestige (`niveau`).
 */
import { useEffect, useRef } from 'react'
import { useSearch } from '@tanstack/react-router'
import { Notice } from '@/components/ui/notice'
import { useAppShellStore } from '@/stores/appShellStore'
import { ParcoursActivity } from './parcours/ParcoursActivity'
import { ParcoursGame } from './parcours/ParcoursGame'
import { ParcoursJournal } from './parcours/ParcoursJournal'
import { ParcoursMilestones } from './parcours/ParcoursMilestones'
import { ParcoursFriends, ParcoursPrestige } from './parcours/ParcoursPrestige'
import { ParcoursRating } from './parcours/ParcoursRating'
import { ParcoursRecords } from './parcours/ParcoursRecords'
import { journalKinds, targetBlock, targetFromSearch } from './parcours/parcours_logic'
import { useAscensionJourney } from './parcours/queries'
import { useJournalWindow } from './parcours/useJournalWindow'
import { useParcoursI18n } from './parcours/useParcoursI18n'

export function AscensionParcoursTab() {
  const playerSlug = useAppShellStore((s) => s.currentPlayer?.player_slug ?? '')
  const { t } = useParcoursI18n()
  const search = useSearch({ strict: false }) as {
    evenement?: string
    selectedObjectiveId?: string
    selectedChallengeId?: string
  }
  const target = targetFromSearch(search)
  const journal = useJournalWindow(target)
  const { data, isLoading, isError } = useAscensionJourney(playerSlug, journal.limit, journalKinds(journal.filter))
  const block = targetBlock(target, data?.events ?? [])
  const gameRef = useRef<HTMLDivElement>(null)
  const prestigeRef = useRef<HTMLDivElement>(null)

  const ready = data != null
  useEffect(() => {
    if (!ready) return
    const node = block === 'game' ? gameRef.current : block === 'prestige' ? prestigeRef.current : null
    node?.scrollIntoView?.({ behavior: 'smooth', block: 'start' })
  }, [ready, block])

  if (!playerSlug) {
    return <p className="p-6 text-sm text-muted-foreground">{t('ascension_parcours.state.no_player')}</p>
  }
  if (isError) {
    return (
      <Notice tone="error" title={t('ascension_parcours.state.error_title')}>
        {t('ascension_parcours.state.error_description')}
      </Notice>
    )
  }
  if (isLoading || !data) {
    return <p className="text-sm text-muted-foreground">{t('ascension_parcours.state.loading')}</p>
  }
  const events = data.events ?? []
  return (
    <div className="space-y-6">
      <ParcoursRating journey={data} />
      <div className="grid gap-6 @grille-lg/page:grid-cols-2">
        <div ref={prestigeRef}>
          <ParcoursPrestige prestige={data.prestige} />
        </div>
        <ParcoursFriends prestige={data.prestige} />
      </div>
      <ParcoursGame ref={gameRef} weeks={data.game_challenges ?? []} targeted={block === 'game'} />
      <ParcoursJournal
        events={events}
        target={target}
        filter={journal.filter}
        onFilter={journal.setFilter}
        hasMore={journal.hasMore(events.length)}
        onMore={journal.more}
      />
      <div className="grid gap-6 @grille-lg/page:grid-cols-2">
        <ParcoursRecords records={data.records ?? []} />
        <ParcoursActivity journey={data} />
      </div>
      <ParcoursMilestones milestones={data.next_milestones ?? []} />
    </div>
  )
}
