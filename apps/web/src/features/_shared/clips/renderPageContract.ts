/**
 * renderPageContract — CE QUE LA PAGE DE RENDU D'UN CLIP PUBLIE DANS SON DOCUMENT, vu des deux côtés : la page l'écrit
 * (`features/match-replay/export/clipRenderContract`), le moteur de rendu de la coquille le lit pour suivre l'avancement et
 * prendre le MP4. Un seul vocabulaire, écrit une fois ici.
 *
 * L'ATTRIBUT `data-clip-render` de la racine du document prend `loading`, `rendering:<n>/<total>`, `done` ou `error:<raison>`.
 * `window.__clipRenderResult` porte le résultat (`ok`, et la raison d'une panne) et `window.__clipRenderBlob` le fichier.
 */

/** L'attribut de la racine du document qui dit où en est le rendu. */
export const CLIP_RENDER_ATTRIBUTE = 'data-clip-render'

/** L'état du rendu, tel que le document le publie. */
export type ClipStatus =
  | { kind: 'loading' }
  | { kind: 'rendering'; done: number; total: number }
  | { kind: 'done' }
  | { kind: 'error'; reason: string }

export function clipStatusText(status: ClipStatus): string {
  switch (status.kind) {
    case 'rendering':
      return `rendering:${status.done}/${status.total}`
    case 'error':
      return `error:${status.reason}`
    default:
      return status.kind
  }
}

const RENDERING = /^rendering:(\d+)\/(\d+)$/

/** Lit l'attribut publié ; `null` quand il est absent ou inconnu (la page n'a encore rien dit). */
export function parseClipStatus(text: string | null | undefined): ClipStatus | null {
  if (!text) return null
  if (text === 'loading') return { kind: 'loading' }
  if (text === 'done') return { kind: 'done' }
  if (text.startsWith('error:')) return { kind: 'error', reason: text.slice('error:'.length) || 'unknown' }
  const m = RENDERING.exec(text)
  return m ? { kind: 'rendering', done: Number(m[1]), total: Number(m[2]) } : null
}

/** Ce que le moteur lit du résultat publié. */
export interface ClipPageOutcome {
  ok: boolean
  error?: { code: string; message: string }
}

/** La fenêtre d'une page de rendu : ses deux globales. */
export type ClipPageWindow = Window & { __clipRenderResult?: ClipPageOutcome; __clipRenderBlob?: Blob }
