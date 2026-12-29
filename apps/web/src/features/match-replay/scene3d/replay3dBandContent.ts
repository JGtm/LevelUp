/**
 * replay3dBandContent.ts — LE TEXTE, LA BARRE ET LES BOUTONS de chaque bandeau de la vue 3D (prototype validé L0.3),
 * en logique pure : `Replay3dBand` ne fait que les dessiner.
 */
import type { Scene3dText } from '../i18n/scene3d.i18n'
import { percentOf, type BandView } from './scene3dStageLogic'
import type { Replay3dCommands } from './useReplay3dPreparation'

export interface BandContent {
  title: string
  /** Avancement : une valeur de 0 à 1, `null` pour la barre indéterminée, absent sans barre. */
  progress?: number | null
  actions?: { label: string; onClick: () => void; primary?: boolean }[]
  /** Le rappel « la vue 2D reste disponible » accompagne tout bandeau d'attente ou d'échec. */
  note?: boolean
  /** Libellé du lien vers l’onglet Tâches de l’administration (file d’attente : le rang se suit là). */
  jobsLink?: string
  dotted?: boolean
}

/** pillOf : ce que la pastille de la génération dit, depuis le bandeau déployé ; absent hors génération. */
export function pillOf(band: BandView, t: Scene3dText): PillContent | null {
  if (band.kind !== 'building') return null
  const title = band.preparing ? t.preparing : t.building(percentOf(band.progress))
  return {
    title,
    progress: band.preparing ? null : band.progress,
    short: band.preparing ? t.preparingShort : t.percent(percentOf(band.progress)),
  }
}

/** La pastille : titre du bandeau, avancement (0 à 1, nul sans pourcentage) et texte court. */
export interface PillContent {
  title: string
  progress: number | null
  short: string
}

/** contentOf : le texte, la barre et les boutons de chaque bandeau. */
export function contentOf(band: BandView, t: Scene3dText, c: Replay3dCommands, onReduce?: () => void): BandContent {
  switch (band.kind) {
    case 'loading':
      return { title: t.loading, progress: null }
    case 'loadError':
      return { title: t.loadError, note: true }
    case 'documentError':
      return { title: t.documentError, note: true }
    case 'unavailable':
      return { title: t.unavailable, note: true }
    case 'starting':
      return { title: t.starting, progress: null, note: true }
    case 'queued':
      // Le téléchargement du jeu retient la demande : rien ne la ferait partir, seul le retrait reste offert.
      if (band.download) {
        return { title: band.download, note: true, actions: [{ label: t.removeFromQueue, onClick: () => c.cancel('standard') }] }
      }
      return {
        title: band.waiting ? t.queuedWaiting : t.queuedPosition(band.position),
        note: true,
        ...(band.waiting ? {} : { jobsLink: t.seeJobs }),
        actions: [
          ...(band.position === 1 && !band.waiting ? [] : [{ label: t.generateNow, onClick: () => c.prepare('standard'), primary: true }]),
          { label: t.removeFromQueue, onClick: () => c.cancel('standard') },
        ],
      }
    case 'building':
      return {
        title: band.preparing ? t.preparing : t.building(percentOf(band.progress)),
        progress: band.preparing ? null : band.progress,
        note: true,
        actions: [
          ...(onReduce ? [{ label: t.reduce, onClick: onReduce }] : []),
          { label: t.cancel, onClick: () => c.cancel('standard') },
        ],
      }
    case 'failed':
      return {
        title: band.message || t.failedFallback,
        note: true,
        actions: band.retryable ? [{ label: t.retry, onClick: () => c.prepare('standard'), primary: true }] : [],
      }
    case 'no_space':
      return {
        title: band.message || t.noSpaceFallback,
        note: true,
        actions: [{ label: t.freeSpace, onClick: () => c.freeSpace(), primary: true }],
      }
    case 'outdated':
      return { title: t.outdated, progress: null }
    case 'absent':
      return {
        title: t.absent,
        note: true,
        dotted: true,
        actions: [{ label: t.generate, onClick: () => c.prepare('standard'), primary: true }],
      }
  }
}
