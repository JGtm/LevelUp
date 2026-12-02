/**
 * clipStateText — LE LIBELLÉ ET LE TON D'UN ÉTAT DE CLIP, hors de tout composant : l'infobulle de la colonne « État »
 * (dite aussi aux lecteurs d'écran), et la couleur du symbole. Les tons sont ceux des badges d'état de l'administration
 * (`statusDisplay`) : info pour ce qui attend ou travaille, succès pour le prêt, destructif pour l'échec, avertissement
 * pour la pause, neutre pour l'annulé.
 */
import type { ClipCellState } from './clipStateLogic'
import { jobPercent } from './clipStateLogic'
import type { ClipsText } from './i18n'
import type { ClipJobView } from './types'

/** L'infobulle d'un état : la phrase de la langue, complétée du texte du serveur quand il en donne un. */
export function clipStateLabel(t: ClipsText, job: ClipJobView | undefined): string {
  if (!job) return t.state.none
  switch (job.state) {
    case 'queued':
      return t.state.queued(job.position)
    case 'paused':
      // Le serveur dit ce qui retient la file (partie en cours, préparation 3D, place) : mieux que la phrase générale.
      return job.message || t.state.paused
    case 'running':
      return t.state.running(jobPercent(job))
    case 'ready':
      return t.state.ready
    case 'failed':
      return job.message ? `${t.state.failed} ${job.message}` : t.state.failed
    case 'cancelled':
      return t.state.cancelled
  }
}

/** La classe de couleur du symbole d'un état (jetons sémantiques de l'application). */
export function clipStateToneClass(state: ClipCellState): string {
  switch (state) {
    case 'queued':
    case 'running':
      return 'text-info'
    case 'ready':
      return 'text-success'
    case 'failed':
      return 'text-destructive'
    case 'paused':
      return 'text-warning'
    case 'cancelled':
    case 'none':
      return 'text-muted-foreground'
  }
}
