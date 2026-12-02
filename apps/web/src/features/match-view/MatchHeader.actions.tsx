/**
 * MatchHeaderActions — les boutons du bandeau d'en-tête du match : favori, rejeu (lien ou action de génération),
 * copie de l'identifiant, Halo Waypoint, exclusion et réactivation avec son dialogue de confirmation.
 *
 * Le composant porte son propre état (mutations, copie, dialogue) : la carte d'en-tête et la barre repliée en
 * montent chacune un, sans partager d'état. Un profil en lecture seule (ami) n'a ni favori ni exclusion.
 *
 * Le dialogue d'exclusion est rendu dans `document.body` : la barre repliée se cache (`inert`, `invisible`,
 * décalée par une transformation) dès que la page remonte, et un dialogue resté dans elle disparaîtrait sans
 * être fermé. Hors de la barre, il ne dépend plus de sa visibilité. Les événements React remontent encore
 * jusqu'au composant : l'état d'ouverture et la mutation restent ici.
 */
import { useState } from 'react'
import { createPortal } from 'react-dom'
import { toast } from 'sonner'
import { AlertDialog } from '@/components/ui/alert-dialog'
import { useCopyToClipboard } from '@/lib/clipboard/useCopyToClipboard'
import { useCanWritePlayer } from '@/lib/players/playerWriteAccess'
import { useSetMatchExclusion } from '@/features/match-history/queries'
import type { MatchViewHeader as MatchViewHeaderData } from '@/lib/api/types'
import { MATCH_VIEW_TEXT, type MatchViewLocale, type MatchViewText } from './i18n'
import { onImageIconButtonClass } from './MatchHeader.onImage'
import { ReplayLink } from './MatchHeader.replayLink'
import { WaypointLink } from './MatchHeader.waypointLink'
import { useToggleMatchFavorite } from './queries'

interface MatchHeaderActionsProps {
  header: MatchViewHeaderData
  matchId: string
  playerSlug: string
  locale: MatchViewLocale
  /** 36 px dans la carte, 32 px dans la barre repliée. */
  size: 'md' | 'sm'
}

function errorCode(err: unknown): string | null {
  if (err && typeof err === 'object' && 'code' in err) {
    const c = (err as { code?: unknown }).code
    if (typeof c === 'string') return c
  }
  return null
}

interface ActionsPartProps {
  header: MatchViewHeaderData
  matchId: string
  playerSlug: string
  t: MatchViewText
  size: 'md' | 'sm'
}

/** Étoile favori ; le parent ne la monte pas sur un profil en lecture seule. */
function FavoriteButton({ header, matchId, playerSlug, t, size }: ActionsPartProps) {
  const favoriteMutation = useToggleMatchFavorite(playerSlug, matchId)
  const favoriteLabel = header.is_favorite ? t.removeFavorite : t.addFavorite
  return (
    <button
      type="button"
      onClick={() => favoriteMutation.mutate(!header.is_favorite)}
      disabled={favoriteMutation.isPending}
      className={onImageIconButtonClass(size)}
      aria-label={favoriteLabel}
      title={favoriteLabel}
    >
        {header.is_favorite ? (
          <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 20" fill="#f59e0b" className="h-5 w-5" aria-hidden="true"> {/* color-allow(hex): amber gold pour étoile favori — CLAUDE.md règle 12 (warning/amber UI générique) */}
            <path d="M9.049 2.927c.3-.921 1.603-.921 1.902 0l1.07 3.292a1 1 0 00.95.69h3.462c.969 0 1.371 1.24.588 1.81l-2.8 2.034a1 1 0 00-.364 1.118l1.07 3.292c.3.921-.755 1.688-1.54 1.118l-2.8-2.034a1 1 0 00-1.175 0l-2.8 2.034c-.784.57-1.838-.197-1.539-1.118l1.07-3.292a1 1 0 00-.364-1.118L2.98 8.72c-.783-.57-.38-1.81.588-1.81h3.461a1 1 0 00.951-.69l1.07-3.292z" />
          </svg>
        ) : (
          <svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" strokeWidth={1.5} stroke="#f59e0b" className="h-5 w-5" aria-hidden="true"> {/* color-allow(hex): amber gold pour étoile favori (outline) — CLAUDE.md règle 12 */}
            <path strokeLinecap="round" strokeLinejoin="round" d="M11.48 3.499a.562.562 0 011.04 0l2.125 5.111a.563.563 0 00.475.345l5.518.442c.499.04.701.663.321.988l-4.204 3.602a.563.563 0 00-.182.557l1.285 5.385a.562.562 0 01-.84.61l-4.725-2.885a.563.563 0 00-.586 0L6.982 20.54a.562.562 0 01-.84-.61l1.285-5.386a.562.562 0 00-.182-.557l-4.204-3.602a.562.562 0 01.321-.988l5.518-.442a.563.563 0 00.475-.345L11.48 3.5z" />
          </svg>
        )}
    </button>
  )
}

/** Copie de l'identifiant du match, avec la coche transitoire (mécanique partagée : lib/clipboard). */
function CopyIdButton({ matchId, t, size }: Pick<ActionsPartProps, 'matchId' | 't' | 'size'>) {
  const { copy, copied } = useCopyToClipboard()
  return (
    <button
      type="button"
      onClick={() => void copy(matchId)}
      title={t.copyTooltip}
      aria-label={copied ? t.copied : t.copyShort}
      className={onImageIconButtonClass(size)}
    >
        {copied ? (
          <svg xmlns="http://www.w3.org/2000/svg" className="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth="2.5" aria-hidden="true">
            <path strokeLinecap="round" strokeLinejoin="round" d="M5 13l4 4L19 7" />
          </svg>
        ) : (
          <svg xmlns="http://www.w3.org/2000/svg" className="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth="2" aria-hidden="true">
            <path strokeLinecap="round" strokeLinejoin="round" d="M8 5H6a2 2 0 00-2 2v12a2 2 0 002 2h10a2 2 0 002-2V7a2 2 0 00-2-2h-2M8 5a2 2 0 002 2h2a2 2 0 002-2M8 5a2 2 0 012-2h2a2 2 0 012 2" />
          </svg>
        )}
    </button>
  )
}

/** Le dialogue d'exclusion et de réactivation, rendu dans `document.body` (voir l'en-tête du fichier). */
function ExclusionDialog({
  header,
  t,
  open,
  busy,
  onOpenChange,
  onConfirm,
}: {
  header: MatchViewHeaderData
  t: MatchViewText
  open: boolean
  busy: boolean
  onOpenChange: (open: boolean) => void
  onConfirm: () => void
}) {
  return createPortal(
    <AlertDialog
      open={open}
      onOpenChange={onOpenChange}
      title={header.is_excluded ? t.reactivateConfirmTitle : t.excludeConfirmTitle}
      description={header.is_excluded ? t.reactivateConfirmBody : t.excludeConfirmBody}
      confirmLabel={header.is_excluded ? t.reactivate : t.excludeShort}
      cancelLabel={t.cancelAction}
      destructive={!header.is_excluded}
      busy={busy}
      onConfirm={onConfirm}
    />,
    document.body,
  )
}

/** Bouton d'exclusion ou de réactivation, avec sa mutation et son dialogue de confirmation ; absent d'un profil en lecture seule. */
function ExclusionControl({ header, matchId, playerSlug, t, size }: ActionsPartProps) {
  const excludeMutation = useSetMatchExclusion(playerSlug)
  const [dialogOpen, setDialogOpen] = useState(false)

  // Un match classé (CSR officiel) ne peut pas être exclu — defense-in-depth :
  // le backend renvoie 422 si l'appel passe quand même, on intercepte côté UI
  // pour griser le bouton et expliquer la raison via tooltip.
  const blockedByRanked = header.is_ranked && !header.is_excluded

  function handleConfirm() {
    excludeMutation.mutate(
      { matchId, excluded: !header.is_excluded },
      {
        // Invalidations gérées au niveau de la mutation (matchHistory + matchView).
        onSuccess: () => setDialogOpen(false),
        onError: (err: unknown) => {
          setDialogOpen(false)
          if (errorCode(err) === 'ranked_not_excludable') {
            toast.error(t.excludeErrorRanked)
          } else {
            toast.error(t.excludeErrorGeneric)
          }
        },
      },
    )
  }

  return (
    <>
      <button
        type="button"
        onClick={() => {
          if (!blockedByRanked) setDialogOpen(true)
        }}
        disabled={excludeMutation.isPending || blockedByRanked}
        title={blockedByRanked ? t.excludeRankedDenied : header.is_excluded ? t.reactivateTooltip : t.excludeTooltip}
        aria-label={header.is_excluded ? t.reactivate : t.excludeShort}
        className={onImageIconButtonClass(size, header.is_excluded ? 'neutral' : 'destructive')}
      >
        {header.is_excluded ? (
          <svg xmlns="http://www.w3.org/2000/svg" className="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth="2" aria-hidden="true">
            <path strokeLinecap="round" strokeLinejoin="round" d="M9 15L3 9m0 0l6-6M3 9h12a6 6 0 010 12h-3" />
          </svg>
        ) : (
          <svg xmlns="http://www.w3.org/2000/svg" className="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth="2" aria-hidden="true">
            <path strokeLinecap="round" strokeLinejoin="round" d="M18.364 18.364A9 9 0 005.636 5.636m12.728 12.728A9 9 0 015.636 5.636m12.728 12.728L5.636 5.636" />
          </svg>
        )}
      </button>
      <ExclusionDialog
        header={header}
        t={t}
        open={dialogOpen}
        busy={excludeMutation.isPending}
        onOpenChange={setDialogOpen}
        onConfirm={handleConfirm}
      />
    </>
  )
}

export function MatchHeaderActions({ header, matchId, playerSlug, locale, size }: MatchHeaderActionsProps) {
  const t = MATCH_VIEW_TEXT[locale]
  // Profil d'un ami (lecture seule) : ni favori ni exclusion (le serveur les refuse).
  const canWrite = useCanWritePlayer(playerSlug)
  const part = { header, matchId, playerSlug, t, size }

  return (
    <div className="flex shrink-0 items-center gap-1.5">
      {canWrite && <FavoriteButton {...part} />}
      <ReplayLink
        available={header.replay_available === true}
        available3D={header.has_replay_3d === true}
        matchId={matchId}
        playerSlug={playerSlug}
        locale={locale}
        onImage={{ size }}
      />
      <CopyIdButton matchId={matchId} t={t} size={size} />
      <WaypointLink matchId={matchId} playerSlug={playerSlug} locale={locale} onImage={{ size }} />
      {canWrite && <ExclusionControl {...part} />}
    </div>
  )
}
