/**
 * MatchHeader.replayLink.tsx — la porte d'entrée du rejeu 2D, et la SEULE.
 *
 * Extrait de MatchHeader.card.tsx, qui suit déjà ce découpage (`.perfRank`, `.utils`) et
 * approchait le seuil de 500 lignes.
 */
import { Link } from '@tanstack/react-router'

import { ReplayGenerateAction } from '@/features/_shared/replayGeneration/ReplayGenerateAction'
import { tokenCssVar } from '@/lib/accessibility'
import { formatMessage } from '@/lib/i18n/format'
import { commonManifest } from '@/lib/i18n/generated/common'
import { themedIconSrc } from '@/lib/themedIcon'
import { useTitleSlug } from '@/lib/title-routing'
import { useSettingsDraftStore } from '@/stores/settingsDraftStore'

import { MATCH_VIEW_TEXT, type MatchViewLocale } from './i18n'
import { ON_IMAGE_PENDING_CHIP_CLASS, onImageIconButtonClass, onImageTextButtonClass } from './MatchHeader.onImage'

interface ReplayLinkProps {
  /** `header.replay_available` : la PRÉSENCE de l'artefact, résolue par un os.Stat côté API. */
  available: boolean
  /** `header.has_replay_3d` : le match s'ouvre en 3D (rejeu 3D prêt dans la scène du bureau) : pastille « 3D » sur le bouton, lien en vue 3D. */
  available3D?: boolean
  matchId: string
  playerSlug: string
  locale: MatchViewLocale
  /** Posé sur le bandeau d'en-tête, toujours sombre : icône blanche, bouton du bandeau (`size` : 36 ou 32 px). */
  onImage?: { size: 'md' | 'sm' }
}

const REPLAY_LINK_CLASS =
  'inline-flex h-9 w-9 items-center justify-center rounded-md border border-border bg-transparent transition-colors hover:bg-accent hover:text-accent-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring'

/**
 * ReplayLink rend le lien vers le rejeu quand l'artefact existe ; sinon l'action de génération sous la
 * capacité `can_generate_replays` (bouton, puis pastille d'attente : `ReplayGenerateAction`) ; sinon RIEN.
 *
 * C'est tout l'objet du champ `replay_available` : la route de rejeu répond 404 quand aucun
 * artefact n'a été construit, et un lien qui mène à une page vide se lit comme une panne. Sans artefact
 * ni capacité de générer : aucun lien, et rien à expliquer.
 */
export function ReplayLink({ available, available3D = false, matchId, playerSlug, locale, onImage }: ReplayLinkProps) {
  const t = MATCH_VIEW_TEXT[locale]
  const titleSlug = useTitleSlug()
  // Le thème LOCAL, celui que le store a déjà tranché (`dark` | `light`) : l'icône est un
  // raster à deux variantes, elle ne peut pas se teinter comme un SVG en `currentColor`.
  const theme = useSettingsDraftStore((state) => state.localUiPrefs.theme)
  if (!available) {
    return (
      <ReplayGenerateAction
        variant="inline"
        playerSlug={playerSlug}
        matchId={matchId}
        triggerClassName={onImage ? onImageTextButtonClass(onImage.size) : undefined}
        pendingClassName={onImage ? ON_IMAGE_PENDING_CHIP_CLASS : undefined}
      />
    )
  }
  return (
    <Link
      to="/{-$lang}/t/$titleSlug/players/$playerSlug/matches/$matchId/replay"
      params={{ titleSlug, playerSlug, matchId }}
      {...(available3D ? { search: { view: '3d' as const } } : {})}
      title={available3D ? t.replayTooltip3D : t.replayTooltip}
      aria-label={available3D ? t.replayTooltip3D : t.replayTooltip}
      className={`${onImage ? onImageIconButtonClass(onImage.size) : REPLAY_LINK_CLASS}${available3D ? ' relative' : ''}`}
    >
      <img src={themedIconSrc('replay', onImage ? 'dark' : theme)} alt="" aria-hidden className="h-5 w-auto" />
      {available3D && (
        <span
          aria-hidden
          data-replay-3d-badge
          className="absolute -bottom-1 -right-1 rounded-sm px-[3px] text-[8px] font-bold leading-[10px]"
          style={{ backgroundColor: tokenCssVar('replay-3d'), color: tokenCssVar('replay-3d-text') }}
        >
          {formatMessage(commonManifest, 'common.replay3d.badge', locale)}
        </span>
      )}
    </Link>
  )
}
