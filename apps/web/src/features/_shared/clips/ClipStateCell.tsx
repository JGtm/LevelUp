/**
 * ClipStateCell — LE SYMBOLE DE LA COLONNE « ÉTAT » d'un moment, avec son infobulle : pas de clip (un tiret), en attente
 * (sablier), en cours (anneau d'avancement), en pause pendant une partie ou une préparation (triangle d'avertissement),
 * échec (croix rouge), annulé (croix grise), prêt (pellicule verte). Pictogrammes de la vue 3D et couleurs des badges d'état
 * de l'administration. Le sens tient aussi dans le nom accessible : la couleur ne le porte jamais seule.
 */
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

/** La colonne « État » d'un moment : lit elle-même le clip du moment, pour que les colonnes d'un tableau restent stables. */
export function ClipMomentStateCell({ matchId, momentId }: { matchId: string; momentId: string }) {
  const support = useClipSupport()
  return <ClipStateCell job={support.jobOf(matchId, momentId)} t={support.t} />
}
