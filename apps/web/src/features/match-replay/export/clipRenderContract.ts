/**
 * clipRenderContract.ts — LE CONTRAT DE LA PAGE DE RENDU D'UN CLIP avec ce qui la pilote : ce qu'elle lit de son
 * adresse, et ce qu'elle publie dans le document pour le harnais de mesure (`apps/desktop/scripts/measure-clip.mjs`)
 * et, plus tard, pour la file des clips du serveur (C.3).
 *
 * L'ADRESSE (paramètres de recherche de la page de rejeu d'un match ; la page n'est atteignable que là où la vue 3D
 * est offerte) :
 *   `clip=render`          demande le rendu d'un clip au lieu de la page de rejeu ;
 *   `clipStart`, `clipEnd` les bornes en millisecondes du FILM (l'axe de `frameToMs`) ;
 *   `clipFps`              30 ou 60 (défaut 60) ; `clipRes` 720 ou 1080 (défaut 1080) ;
 *   `clipPov`              le joueur suivi (xuid) ; absent : celui de la page ;
 *   `clipRules`            `moment` (défaut : les règles de durée de `clipWindow`, les bornes sont celles d'un moment
 *                          fort) ou `exact` (les bornes telles quelles) ;
 *   `clipActs`             les instants des actes du moment, en ms du film séparés par des virgules (`moment` seul) ;
 *   `clipKind`             la nature du moment (`clutch`, `objective`, ...) : elle décide de la marge d'avant (`moment` seul).
 *
 * LE DOCUMENT : l'attribut `data-clip-render` de la racine prend `loading`, `rendering:<n>/<total>`, `done` ou
 * `error:<raison>` ; `window.__clipRenderResult` porte les mesures et l'adresse de l'objet du fichier ;
 * `window.__clipRenderBlob` porte le fichier lui-même (le harnais le lit par tranches).
 */
import { CLIP_RENDER_ATTRIBUTE, clipStatusText, type ClipStatus } from '@/features/_shared/clips/renderPageContract'

import type { ClipWindow } from './clipWindow'
import type { ClipFps, ClipRenderMetrics } from './clip3dRender'

/** Les paramètres de recherche que la page lit (des chaînes : le routeur les range ainsi). */
export interface ClipSearch {
  clip?: string
  clipStart?: string
  clipEnd?: string
  clipFps?: string
  clipPov?: string
  clipRules?: string
  clipRes?: string
  clipActs?: string
  clipKind?: string
}

export type ClipRules = 'moment' | 'exact'

/** La demande lue de l'adresse. */
export interface ClipRequest {
  startMs: number
  endMs: number
  fps: ClipFps
  pov: string | null
  rules: ClipRules
  size: { width: number; height: number }
  /** Les instants des actes du moment (ms du film), pour la fenêtre des 20 meilleures secondes. */
  actsMs: number[]
  /** La nature du moment, pour la marge d'avant ; `null` : aucune marge. */
  kind?: string | null
}

export type ParsedClip = { ok: true; request: ClipRequest } | { ok: false; reason: 'bad-window' | 'bad-fps' | 'bad-size' }

const SIZES: Record<string, { width: number; height: number }> = {
  '1080': { width: 1920, height: 1080 },
  '720': { width: 1280, height: 720 },
}

/** Un nombre de millisecondes positif ou nul, ou `null`. */
function msOf(raw: string | undefined): number | null {
  if (raw === undefined || raw.trim() === '') return null
  const n = Number(raw)
  return Number.isFinite(n) && n >= 0 ? n : null
}

/** Les instants lus, séparés par des virgules ; ce qui n'est pas un nombre est ignoré. */
function actsOf(raw: string | undefined): number[] {
  if (!raw) return []
  return raw
    .split(',')
    .map((part) => msOf(part))
    .filter((n): n is number => n !== null)
}

/**
 * parseClipRequest lit la demande de rendu : `null` quand l'adresse n'en demande pas, sinon la demande ou la raison
 * de son refus.
 */
export function parseClipRequest(search: ClipSearch): ParsedClip | null {
  if (search.clip !== 'render') return null
  const startMs = msOf(search.clipStart)
  const endMs = msOf(search.clipEnd)
  if (startMs === null || endMs === null || endMs <= startMs) return { ok: false, reason: 'bad-window' }
  const fps = search.clipFps === undefined ? 60 : Number(search.clipFps)
  if (fps !== 30 && fps !== 60) return { ok: false, reason: 'bad-fps' }
  const size = SIZES[search.clipRes ?? '1080']
  if (!size) return { ok: false, reason: 'bad-size' }
  return {
    ok: true,
    request: {
      startMs,
      endMs,
      fps,
      pov: search.clipPov ? search.clipPov : null,
      rules: search.clipRules === 'exact' ? 'exact' : 'moment',
      size,
      actsMs: actsOf(search.clipActs),
      kind: search.clipKind ? search.clipKind : null,
    },
  }
}

/** Ce que le navigateur sait faire du côté de l'encodage, relevé avant le rendu. */
export interface ClipEnv {
  /** `VideoEncoder` et `VideoFrame` existent (`canExportVideo`). */
  canExportVideo: boolean
  /** `AudioEncoder` et `AudioData` existent (`canExportAudio`). */
  canExportAudio: boolean
  /** Le navigateur accepte la configuration H.264 de ce clip. */
  h264: boolean
  /** Le navigateur accepte la piste AAC du mixage (48 kHz, stéréo). */
  aac: boolean
  userAgent: string
}

/** Ce que le harnais lit une fois le rendu fini, ou en échec. */
export interface ClipRenderOutcome {
  ok: boolean
  env?: ClipEnv
  /** La fenêtre de film rendue (bornes en ms du film). */
  window?: Pick<ClipWindow, 'startMs' | 'endMs' | 'durationMs'> & Partial<ClipWindow>
  metrics?: ClipRenderMetrics
  /** Le joueur dont la vue a été rendue. */
  pov?: string | null
  /** L'adresse de l'objet du fichier, valable tant que la page reste ouverte. */
  url?: string
  bytes?: number
  error?: { code: string; message: string }
}

type ClipWindowGlobals = Window & { __clipRenderResult?: ClipRenderOutcome; __clipRenderBlob?: Blob }

/** Le vocabulaire du document est écrit une fois, dans `_shared/clips/renderPageContract` (le moteur de la coquille le lit). */
export { CLIP_RENDER_ATTRIBUTE, clipStatusText, type ClipStatus }

/** Pose l'état sur la racine du document. */
export function publishClipStatus(status: ClipStatus, root: HTMLElement = document.documentElement): void {
  root.setAttribute(CLIP_RENDER_ATTRIBUTE, clipStatusText(status))
}

/** Publie le résultat, et le fichier quand il y en a un. */
export function publishClipOutcome(outcome: ClipRenderOutcome, blob?: Blob): void {
  const w = window as ClipWindowGlobals
  w.__clipRenderResult = outcome
  w.__clipRenderBlob = blob
}

/** Le résultat publié, ou `undefined` avant la fin. */
export function readClipOutcome(): ClipRenderOutcome | undefined {
  return (window as ClipWindowGlobals).__clipRenderResult
}
