/**
 * ClipRenderHost — LA PAGE DE RENDU D'UN CLIP : monte la toile du rejeu HORS DU CADRE de la page (une boîte de 1280 x 720
 * hors de l'écran, sans barre ni colonne), lance `runClipRender` et publie l'avancement dans le document
 * (`clipRenderContract`).
 *
 * C'EST LA PAGE DE REJEU, SANS SA MISE EN PAGE : la toile montée est celle de `ReplayStage`, donc la scène 3D reçoit
 * la même action, les mêmes encres et le même son qu'à l'écran. Ce composant n'ajoute que la boîte et le déroulé. Il
 * n'affiche aucun texte : la page ne se lit pas, elle se mesure.
 *
 * LA PAGE DE REJEU QUI MANQUE OU QUI NE SE CHARGE PAS ARRÊTE LE RENDU (`replay-missing`, `replay-load`) ; une adresse
 * dont la demande est illisible le dit (`bad-window`, `bad-fps`, `bad-size`).
 */
import { useEffect, type ReactNode } from 'react'

import { currentClipRenderSource, setClipRenderMode } from './clipRenderBridge'
import {
  publishClipOutcome,
  publishClipStatus,
  readClipOutcome,
  type ClipRequest,
} from './clipRenderContract'
import { runClipRender } from './clipRenderRun'

/** Pourquoi la page de rejeu ne peut pas servir : aucun rejeu pour ce match, ou une lecture en échec. */
export type ClipRenderBlock = 'empty' | 'error'

/** La boîte hors cadre : de la taille d'un écran ordinaire, jamais visible, sans toucher la mise en page. */
const OFF_FRAME_STYLE = {
  position: 'fixed',
  left: '-10000px',
  top: 0,
  width: 1280,
  height: 720,
  display: 'flex',
  flexDirection: 'column',
  pointerEvents: 'none',
} as const

export interface ClipRenderHostProps {
  /** La demande lue de l'adresse, ou la raison de son refus. */
  parsed: { ok: true; request: ClipRequest } | { ok: false; reason: string }
  /** Le rejeu manque ou ne se charge pas : le rendu s'arrête. */
  blocked: ClipRenderBlock | null
  /** La toile du rejeu (`ReplayStage`), une fois le rejeu chargé. */
  stage: ReactNode
}

/** Publie une panne : le résultat d'abord, puis l'état. */
function fail(code: string, message: string): void {
  publishClipOutcome({ ok: false, error: { code, message } })
  publishClipStatus({ kind: 'error', reason: code })
}

export function ClipRenderHost({ parsed, blocked, stage }: ClipRenderHostProps) {
  const request = parsed.ok ? parsed.request : null

  useEffect(() => {
    if (!request) {
      publishClipStatus({ kind: 'loading' })
      if (!parsed.ok) fail(parsed.reason, `demande de clip invalide : ${parsed.reason}`)
      return
    }
    if (blocked) {
      fail(blocked === 'empty' ? 'replay-missing' : 'replay-load', blocked === 'empty' ? 'aucun rejeu pour ce match' : 'le rejeu ne se charge pas')
      return
    }
    const controller = new AbortController()
    void runClipRender(
      { request, getSource: currentClipRenderSource, signal: controller.signal },
      { status: publishClipStatus, outcome: publishClipOutcome },
    )
    return () => controller.abort()
  }, [request, blocked, parsed])

  // Tant que la page de rendu est montée, la scène garde son radar et son fil, et LevelUp n'ajoute aucun calque.
  useEffect(() => {
    setClipRenderMode(true)
    return () => setClipRenderMode(false)
  }, [])

  // L'objet du fichier ne vit que le temps de la page.
  useEffect(
    () => () => {
      const url = readClipOutcome()?.url
      if (url) URL.revokeObjectURL(url)
    },
    [],
  )

  return (
    <div data-testid="clip-render-stage" aria-hidden="true" style={OFF_FRAME_STYLE}>
      {stage}
    </div>
  )
}
