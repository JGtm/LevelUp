/**
 * iframeSurface — LA SURFACE DE RENDU EN IFRAME HORS ÉCRAN : la page de rendu s'ouvre dans un iframe de la même origine,
 * posé hors de la fenêtre (jamais `display: none` : la scène 3D et ses images demandent une page qui se dessine), à la
 * taille d'un écran ordinaire. La page publie son avancement dans SON document (`renderPageContract`) : la surface le lit
 * à travers `contentDocument`, ce que seule la même origine permet.
 *
 * LE MP4 NAÎT DANS LA FENÊTRE DE L'IFRAME (`__clipRenderBlob`) : la surface le rend à la lecture `done`, et le moteur l'envoie
 * avant de fermer — un iframe retiré emporte sa fenêtre, pas le fichier qu'une référence tient encore.
 */
import {
  CLIP_RENDER_ATTRIBUTE,
  parseClipStatus,
  type ClipPageOutcome,
  type ClipPageWindow,
} from '../renderPageContract'
import type { ClipTask } from '../types'
import type { SurfaceSnapshot } from './clipRenderMachine'
import { clipRenderUrl, type ClipRenderSurface } from './clipRenderSurface'

/** La boîte hors cadre : de la taille d'un écran ordinaire, jamais visible, sans toucher la mise en page. */
const FRAME_STYLE: Partial<CSSStyleDeclaration> = {
  position: 'fixed',
  left: '-10000px',
  top: '0',
  width: '1280px',
  height: '720px',
  border: '0',
  pointerEvents: 'none',
}

/** Le document et la fenêtre de la page de l'iframe ; `null` quand ils ne se lisent pas (une page d'une autre origine). */
function framePage(frame: HTMLIFrameElement): { doc: Document | null; win: ClipPageWindow | null } | null {
  try {
    return { doc: frame.contentDocument, win: frame.contentWindow as ClipPageWindow | null }
  } catch (err) {
    console.error('[clip-render] page de rendu inaccessible', err)
    return null
  }
}

/** Ce que l'iframe montre : l'attribut de son document, puis son résultat quand il a fini. */
function readFrame(frame: HTMLIFrameElement): SurfaceSnapshot {
  const page = framePage(frame)
  if (!page) return { kind: 'error', reason: 'surface-inaccessible' }
  const { doc, win } = page
  const status = parseClipStatus(doc?.documentElement?.getAttribute(CLIP_RENDER_ATTRIBUTE))
  if (!status || status.kind === 'loading') return { kind: 'loading' }
  if (status.kind === 'rendering') return status
  const outcome: ClipPageOutcome | undefined = win?.__clipRenderResult
  if (status.kind === 'error') return { kind: 'error', reason: outcome?.error?.code ?? status.reason }
  if (outcome && !outcome.ok) return { kind: 'error', reason: outcome.error?.code ?? 'render-failed' }
  return { kind: 'done', blob: win?.__clipRenderBlob ?? null }
}

export function createIframeSurface(doc: Document = document): ClipRenderSurface {
  let frame: HTMLIFrameElement | null = null

  const close = () => {
    frame?.remove()
    frame = null
  }

  return {
    open: (task: ClipTask) => {
      close()
      const el = doc.createElement('iframe')
      Object.assign(el.style, FRAME_STYLE)
      el.setAttribute('aria-hidden', 'true')
      el.setAttribute('tabindex', '-1')
      el.setAttribute('title', 'clip-render')
      el.setAttribute('data-testid', 'clip-render-surface')
      el.src = clipRenderUrl(task)
      doc.body.appendChild(el)
      frame = el
    },
    snapshot: () => (frame ? readFrame(frame) : { kind: 'loading' }),
    close,
  }
}
