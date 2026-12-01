/**
 * CareerTopEncountersSection — « Joueurs les plus croisés » : une carte de section au titre neutre
 * (l'aide, dont l'exclusion des amis configurés, est en ⓘ) qui porte `MatchEncountersTable`, le
 * même tableau pleine largeur que l'historique de rencontre de la page Match, avec trois réglages :
 *  - hideCardWrapper : la carte de section fournit déjà le cadre et le titre ;
 *  - onPlayerClick : navigation vers Explorer mode joueur (au lieu du repli de navigation interne,
 *    sans sens hors page Match) ;
 *  - showAssists={false} : le chargeur de cette section (`CareerService.GetTopEncounters`, côté Go)
 *    ne pose JAMAIS le bloc `assists` sur ses lignes — la colonne n'afficherait que des « — », avec
 *    une infobulle d'en-tête et un tri sans objet.
 *
 * Le tableau est posé bord à bord dans la carte (aucune marge, aucun second cadre) ; la carte rogne
 * ses coins arrondis (`overflow-hidden`).
 *
 * Dix résultats au plus, amis configurés (FriendGamertags) exclus côté backend.
 */
import { useNavigate, useParams } from '@tanstack/react-router'
import { useTitleSlug } from '@/lib/title-routing'
import { MatchEncountersTable } from '@/features/match-view/MatchEncountersTable'
import { EmptyStateNotice } from '@/components/ui/empty-state'
import { SectionCard } from '@/components/ui/section-card'
import { Spinner } from '@/components/ui/spinner'
import { titleWithInfo } from '@/components/ui/title-with-info'
import { useCareerTopEncounters } from './queries'
import { careerManifest } from '@/lib/i18n/generated/career'
import type { ManifestLocale } from '@/lib/i18n/format'
import { useAppShellStore } from '@/stores/appShellStore'

export function CareerTopEncountersSection() {
  const { playerSlug } = useParams({ strict: false }) as { playerSlug: string }
  const locale = useAppShellStore((s) => s.locale) as ManifestLocale
  const t = (key: keyof typeof careerManifest) => careerManifest[key][locale]
  const navigate = useNavigate()
  const titleSlug = useTitleSlug()

  const { data, isLoading, isError } = useCareerTopEncounters(playerSlug)
  const items = data?.items ?? []

  const handlePlayerClick = (gamertag: string) => {
    void navigate({
      to: '/{-$lang}/t/$titleSlug/players/$playerSlug/explorer',
      params: { titleSlug, playerSlug },
      search: { mode: 'player', target: gamertag },
    })
  }

  return (
    <SectionCard
      title={t('career.top_encounters.section_title')}
      label={t('career.top_encounters.section_title')}
      titleAdornment={titleWithInfo(t('career.top_encounters.info'))}
      className="overflow-hidden"
    >
      {isLoading && (
        <div className="flex h-24 items-center justify-center">
          <Spinner size="md" />
        </div>
      )}
      {isError && <p className="p-3 text-sm text-destructive">{t('career.errors.load_progression_failed')}</p>}
      {!isLoading && !isError && items.length === 0 && (
        <EmptyStateNotice
          className="m-3"
          title={t('career.top_encounters.empty_title')}
          description={t('career.top_encounters.empty')}
        />
      )}
      {!isLoading && !isError && items.length > 0 && (
        <MatchEncountersTable
          rows={items}
          locale={locale}
          onPlayerClick={handlePlayerClick}
          hideCardWrapper
          showAssists={false}
        />
      )}
    </SectionCard>
  )
}
