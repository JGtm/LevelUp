/**
 * Tests — LE CURSEUR D'UNE FRISE REMONTÉE LIT TOUT DE SUITE LA POSITION COURANTE (retour du 2026-12-03).
 *
 * Le curseur (`input[aria-label="Temps de match"]`), le remplissage (`--played`) et le trait de lecture
 * (`--played-r`) sont écrits à la main par `useReplayPlayback.writeCursor`, à chaque image lue ou à chaque saut, sans
 * rendu React. Un changement de cadre (Standard <-> Cinéma) remplace la frise (à pistes <-> compacte) : le champ neuf
 * naît à sa valeur de départ et sa racine sans variable. En pause rien n'écrit plus, donc la poignée et le trait
 * restaient au début de la frise alors que l'horloge et la scène étaient ailleurs, jusqu'à la lecture ou au saut suivant.
 *
 * Ces cas montent la VRAIE lecture avec la frise du Standard puis celle du Cinéma (et inversement), en pause : la frise
 * remontée doit afficher la position courante, sans qu'aucune lecture ni aucun saut ne la réveille.
 */
import { act, render } from '@testing-library/react'
import { createRef, useEffect, type RefObject } from 'react'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import {
  CURSOR_PLAYED_VAR,
  CURSOR_RATIO_VAR,
  useReplayPlayback,
} from '../hooks/useReplayPlayback'
import type { ReplayWindowBounds } from '../model/replayWindow'
import { AUTOPLAY_KEY } from '../settings/useReplaySettings'
import { testReplayDoc } from '../test/testDoc'
import { makeTimeline } from '../test/transportStubs'
import { ReplayTimelineCompact } from './ReplayTimelineCompact'
import { ReplayTimelineTracks } from './ReplayTimelineTracks'

/** Un film de 51 images ; le match court de l'image 10 à la 40 (trente images de course : des ratios ronds). */
const DOC = testReplayDoc({ frameCount: 51 })
const FENETRE: ReplayWindowBounds = { startFrame: 10, leadInFrame: 9, endFrame: 40, startMs: 10_000, endMs: 40_000 }

const draw = vi.fn()
const noop = vi.fn()

interface Handle {
  seekToFrame: (frame: number) => void
}

/** La lecture réelle, en pause, avec la frise du cadre demandé : le même montage que la toile, sans le reste de la page. */
function Harness({ cinema, handleRef, frameRef }: { cinema: boolean; handleRef: { current: Handle | null }; frameRef: RefObject<number> }) {
  const playback = useReplayPlayback({
    doc: DOC, playWindow: FENETRE, baseFps: 10, speed: 1, renderWidth: 480, frameRef, draw,
    soundTick: noop, soundSeek: noop, onEnded: noop, onTransportGesture: noop,
  })
  const { seekToFrame } = playback
  useEffect(() => {
    handleRef.current = { seekToFrame }
  }, [handleRef, seekToFrame])
  const timeline = makeTimeline({
    sliderRef: playback.sliderRef,
    minFrame: playback.startFrame,
    maxFrame: playback.endFrame,
    onScrub: playback.onScrub,
    syncCursor: playback.syncCursor,
  })
  return cinema ? <ReplayTimelineCompact timeline={timeline} /> : <ReplayTimelineTracks {...timeline} clockRef={createRef<HTMLSpanElement>()} />
}

beforeEach(() => {
  localStorage.clear()
  localStorage.setItem(AUTOPLAY_KEY, 'false')
})

function setup(cinema: boolean) {
  const frameRef = createRef<number>() as RefObject<number>
  frameRef.current = 25
  const handleRef: { current: Handle | null } = { current: null }
  const view = render(<Harness cinema={cinema} handleRef={handleRef} frameRef={frameRef} />)
  const show = (next: boolean) => view.rerender(<Harness cinema={next} handleRef={handleRef} frameRef={frameRef} />)
  return { view, handleRef, show }
}

const slider = (root: HTMLElement) => root.querySelector<HTMLInputElement>('input[aria-label="Temps de match"]')
const host = (root: HTMLElement) => root.querySelector<HTMLElement>('[data-replay-cursor-host]')

describe('une frise remontée au changement de cadre, en pause', () => {
  it('Standard -> Cinéma : le curseur de la frise compacte vaut la position courante, pas la valeur de départ', () => {
    const { view, handleRef, show } = setup(false)
    act(() => handleRef.current?.seekToFrame(25))
    expect(slider(view.container)?.value).toBe('25')
    show(true)
    expect(slider(view.container)?.value).toBe('25')
  })

  it('Cinéma -> Standard : le curseur de la frise à pistes vaut la position courante', () => {
    const { view, handleRef, show } = setup(true)
    act(() => handleRef.current?.seekToFrame(31))
    show(false)
    expect(slider(view.container)?.value).toBe('31')
  })

  it('le remplissage et le trait de lecture (ratio) suivent : variables posées sur la racine de la frise neuve', () => {
    const { view, handleRef, show } = setup(false)
    act(() => handleRef.current?.seekToFrame(25))
    show(true)
    const racine = host(view.container)
    expect(racine?.style.getPropertyValue(CURSOR_RATIO_VAR)).toBe('0.5')
    expect(racine?.style.getPropertyValue(CURSOR_PLAYED_VAR)).toBe('50%')
    show(false)
    const racineDeRetour = host(view.container)
    expect(racineDeRetour?.style.getPropertyValue(CURSOR_RATIO_VAR)).toBe('0.5')
    expect(racineDeRetour?.style.getPropertyValue(CURSOR_PLAYED_VAR)).toBe('50%')
    expect(slider(view.container)?.value).toBe('25')
  })

  it('la première pose, à la naissance de la frise, lit aussi la position courante (ouverture sur un instant)', () => {
    const { view } = setup(true)
    expect(slider(view.container)?.value).toBe('25')
    expect(host(view.container)?.style.getPropertyValue(CURSOR_RATIO_VAR)).toBe('0.5')
  })
})
