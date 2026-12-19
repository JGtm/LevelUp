/**
 * ClipStateCell — LE SYMBOLE DE LA COLONNE « ÉTAT » d'un moment, avec son infobulle : pas de clip (un tiret), en attente
 * (sablier), en cours (anneau d'avancement), en pause pendant une partie ou une préparation (triangle d'avertissement),
 * échec (croix rouge), annulé (croix grise), prêt (pellicule verte). Pictogrammes de la vue 3D et couleurs des badges d'état
 * de l'administration. Le sens tient aussi dans le nom accessible : la couleur ne le porte jamais seule.
 */
import { useState } from 'react'

import { GifHoverThumbnail } from '@/components/ui/gif-hover-thumbnail'
import { ProgressRing, Scene3dIcon } from '@/features/_shared/replay3d/scene3dIcons'
import { FilmIcon } from '@/components/icons/lucide'

import { cellStateOf } from './clipStateLogic'
import { clipStateLabel, clipStateToneClass } from './clipStateText'
import type { ClipsText } from './i18n'
import type { ClipJobView } from './types'
import { useClipSupport } from './useClips'

function StateSymbol({ job }: { job: ClipJobView | undefined }) {
  const state = cellStateOf(job)
  switch (state) {
    case 'queued':
      return <Scene3dIcon name="queued" />
    case 'running':
      return <ProgressRing progress={job?.progress ?? 0} />
    case 'paused':
      return <Scene3dIcon name="warning" />
    case 'failed':
    case 'cancelled':
      return <Scene3dIcon name="failed" />
    case 'ready':
      return <FilmIcon className="h-4 w-4 shrink-0" />
    case 'none':
      return <span aria-hidden="true">-</span>
  }
}

export function ClipStateCell({ job, t }: { job: ClipJobView | undefined; t: ClipsText }) {
  const label = clipStateLabel(t, job)
  return (
    <span
      role="img"
      aria-label={label}
      title={label}
      data-clip-state={cellStateOf(job)}
      className={`inline-flex h-4 w-5 items-center justify-center align-middle ${clipStateToneClass(cellStateOf(job))}`}
    >
      <StateSymbol job={job} />
    </span>
  )
}

/**
 * La miniature animée d'un clip prêt : figée au repos, animée au survol et au focus (`GifHoverThumbnail`, comme la galerie).
 * Ce n'est ni un bouton ni un lien : le focus ne sert qu'à l'animer au clavier.
 */
function ClipThumbnail({ url, label }: { url: string; label: string }) {
  const [active, setActive] = useState(false)
  return (
    <span
      role="img"
      aria-label={label}
      tabIndex={0}
      className="relative inline-block h-7 w-12 shrink-0 overflow-hidden rounded-sm bg-muted align-middle"
      onMouseEnter={() => setActive(true)}
      onMouseLeave={() => setActive(false)}
      onFocus={() => setActive(true)}
      onBlur={() => setActive(false)}
    >
      <GifHoverThumbnail src={url} isActive={active} className="absolute inset-0 h-full w-full" />
    </span>
  )
}

/**
 * La colonne « État » d'un moment : lit elle-même le clip du moment, pour que les colonnes d'un tableau restent stables.
 * Un clip prêt qui a une miniature la montre à côté du symbole ; sans miniature, le symbole seul.
 */
export function ClipMomentStateCell({ matchId, momentId }: { matchId: string; momentId: string }) {
  const support = useClipSupport()
  const job = support.jobOf(matchId, momentId)
  const url = job?.state === 'ready' ? job.thumbnail_url : undefined
  return (
    <span className="inline-flex items-center gap-2">
      <ClipStateCell job={job} t={support.t} />
      {url ? <ClipThumbnail url={url} label={support.t.preview} /> : null}
    </span>
  )
}
