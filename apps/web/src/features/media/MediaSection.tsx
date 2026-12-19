/**
 * MediaSection — la section Médias : son en-tête de page (titre, chapeau, onglets « Galerie » et « Temps
 * forts ») et l'onglet choisi.
 *
 * L'en-tête est posé ICI et non par `SectionHeader` (`headerInLayout`) : l'onglet « Temps forts » dépend de la
 * capacité `highlights` du titre, et les deux onglets partagent UNE route, distingués par le paramètre de
 * recherche `onglet` (la ligne d'onglets de `PageHeader` sait le lire). L'onglet choisi vit donc dans l'URL :
 * le retour du navigateur, le rechargement et le lien partagé le restaurent.
 *
 * « Galerie » est la page Médias, avec une pastille du nombre de clips en file (clips des temps forts) quand il y en a.
 * Sans la capacité `highlights`, l'onglet « Temps forts » n'existe pas, et une URL qui le demande retombe sur la galerie.
 */
import { useMemo } from 'react'
import { useParams } from '@tanstack/react-router'

import { PageHeader } from '@/components/foundations/PageHeader'
import type { PageHeaderTab } from '@/components/foundations/pageHeaderLogic'
import { TabBadgePill } from '@/components/ui/tab-badge-pill'
import { useClipQueueBadge, useClipsText } from '@/features/_shared/clips/useClips'
import { useCapability } from '@/lib/capabilities/capabilities'
import { formatMessage } from '@/lib/i18n/format'
import { commonManifest } from '@/lib/i18n/generated/common'
import { useAppShellStore } from '@/stores/appShellStore'

import { HighlightsTab } from './highlights/HighlightsTab'
import { HIGHLIGHTS_TEXT } from './highlights/i18n'
import { MediaPage } from './MediaPage'

/** Valeur du paramètre `onglet` qui désigne l'onglet « Temps forts » ; absent, c'est la galerie. */
export const MEDIA_TAB_HIGHLIGHTS = 'temps-forts'

const MEDIA_ROUTE = '/{-$lang}/t/$titleSlug/players/$playerSlug/media' as const

export function MediaSection({ tab }: { tab?: typeof MEDIA_TAB_HIGHLIGHTS }) {
  const { playerSlug } = useParams({ from: MEDIA_ROUTE })
  const locale = useAppShellStore((s) => s.locale)
  const t = HIGHLIGHTS_TEXT[locale]
  const hasHighlights = useCapability('highlights')
  const queued = useClipQueueBadge()
  const clipsText = useClipsText()
  const showHighlights = hasHighlights && tab === MEDIA_TAB_HIGHLIGHTS
  const tabs = useMemo<PageHeaderTab[]>(
    () => [
      {
        key: 'galerie',
        label: t.tabs.gallery,
        to: MEDIA_ROUTE,
        // Les clips en file : le même compteur que les onglets de l'administration.
        badge:
          queued.count > 0 ? (
            <TabBadgePill count={queued.count} token="info" pulse={queued.rendering} label={clipsText.galleryBadge(queued.count)} />
          ) : undefined,
      },
      {
        key: 'temps-forts',
        label: t.tabs.highlights,
        to: MEDIA_ROUTE,
        search: { onglet: MEDIA_TAB_HIGHLIGHTS },
        capability: 'highlights',
      },
    ],
    [t, queued.count, queued.rendering, clipsText],
  )
  const title = formatMessage(commonManifest, 'common.nav.section_media', locale)
  return (
    <>
      <PageHeader
        title={title}
        lead={formatMessage(commonManifest, 'common.page_lead.media', locale)}
        // Sans la capacité, pas d'onglets : la ligne vide reste réservée, la page est celle d'avant.
        tabs={hasHighlights ? tabs : undefined}
        tabsAriaLabel={t.tabs.ariaLabel}
      />
      {showHighlights ? <HighlightsTab playerSlug={playerSlug} /> : <MediaPage />}
    </>
  )
}
