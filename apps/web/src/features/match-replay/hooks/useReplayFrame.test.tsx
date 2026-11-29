/**
 * Tests — useReplayFrame (le cadre de la page du rejeu) et le chemin des touches F et Échap.
 *
 * Les transitions elles-mêmes sont celles du modèle pur (`replayFrame.test.ts`) ; ici on prouve ce
 * que le hook y ajoute : l'état de départ à chaque montage, l'annonce d'un redimensionnement à
 * chaque bascule, et — avec les raccourcis et le plein écran câblés comme la page les câble — la
 * table « cadre x touche -> effet », couche ouverte comprise, et l'export en cours.
 */
import { act, renderHook } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { exportFormatOf, exportLayoutFor } from '../export/exportFormats'
import { requestExportLayout } from '../export/exportLayoutStore'
import type { ReplayFrame } from '../model/replayFrame'
import { useReplayFrame } from './useReplayFrame'
import { REPLAY_ESCAPE_LAYER_ATTR, useReplayFullscreen } from './useReplayFullscreen'
import { useReplayShortcuts } from './useReplayShortcuts'

/** Le cadre, le plein écran et le clavier, câblés comme la page et le canvas les câblent. */
function useBanc() {
  const frame = useReplayFrame('match-test')
  const fullscreen = useReplayFullscreen(frame)
  useReplayShortcuts({
    togglePlay: () => {},
    seekBy: () => {},
    stepFrames: () => {},
    restart: () => {},
    toggleSound: () => {},
    toggleCinema: frame.toggleCinema,
    skipSeconds: 10,
    enabled: true,
  })
  return { frame, fullscreen }
}

function press(key: string): void {
  act(() => {
    window.dispatchEvent(new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true }))
  })
}

/** Les cadres de départ de la table, avec les frappes qui y mènent depuis un montage neuf. */
const DEPARTS: ReadonlyArray<{ nom: string; frappes: string[]; frame: ReplayFrame }> = [
  { nom: 'standard', frappes: [], frame: 'standard' },
  { nom: 'cinema', frappes: ['f'], frame: 'cinema' },
]

/** Cadre de départ x touche -> cadre attendu (Échap sans couche ouverte). */
const TABLE: ReadonlyArray<{ depart: string; touche: string; attendu: ReplayFrame }> = [
  { depart: 'standard', touche: 'f', attendu: 'cinema' },
  { depart: 'standard', touche: 'Escape', attendu: 'standard' },
  { depart: 'cinema', touche: 'f', attendu: 'standard' },
  { depart: 'cinema', touche: 'Escape', attendu: 'standard' },
]

function monter(nom: string) {
  const banc = renderHook(useBanc)
  const depart = DEPARTS.find((d) => d.nom === nom)
  if (!depart) throw new Error(`départ inconnu : ${nom}`)
  for (const k of depart.frappes) press(k)
  expect(banc.result.current.frame.frame).toBe(depart.frame)
  return banc
}

function exporter(): void {
  act(() => requestExportLayout(exportLayoutFor(exportFormatOf('720p'))))
}

afterEach(() => {
  act(() => requestExportLayout(null))
  document.body.innerHTML = ''
})

describe('useReplayFrame — l’état', () => {
  it('naît « standard » à chaque montage, sans mémoire d’un montage à l’autre', () => {
    const premier = renderHook(useReplayFrame)
    expect(premier.result.current.frame).toBe('standard')
    act(() => premier.result.current.toggleCinema())
    expect(premier.result.current.frame).toBe('cinema')
    premier.unmount()
    const second = renderHook(useReplayFrame)
    expect(second.result.current.frame).toBe('standard')
  })

  it('`peek` voit l’état à cet instant, avant le rendu : deux gestes rapprochés se suivent', () => {
    const { result } = renderHook(useReplayFrame)
    act(() => {
      result.current.toggleCinema()
      expect(result.current.peek()).toEqual({ frame: 'cinema' })
      result.current.exit()
      expect(result.current.peek()).toEqual({ frame: 'standard' })
    })
    expect(result.current.frame).toBe('standard')
  })
})

describe('useReplayFrame — un cadre sans toile est toujours le Standard', () => {
  /** Le cadre vu à CHAQUE rendu : aucune image ne doit montrer le cadre d'une autre portée. */
  function banc(initial: string | null) {
    const rendus: ReplayFrame[] = []
    const vue = renderHook(
      ({ scope }: { scope: string | null }) => {
        const control = useReplayFrame(scope)
        rendus.push(control.frame)
        return control
      },
      { initialProps: { scope: initial } },
    )
    return { ...vue, rendus }
  }

  it('changement de match : le cadre revient au Standard AU RENDU, sans image intermédiaire dans l’ancien cadre', () => {
    const { result, rerender, rendus } = banc('match-a')
    act(() => result.current.toggleCinema())
    expect(result.current.frame).toBe('cinema')
    rendus.length = 0
    rerender({ scope: 'match-b' })
    expect(result.current.frame).toBe('standard')
    expect(rendus).not.toContain('cinema')
    // L'état d'avant est oublié, et les gestes repartent du Standard.
    expect(result.current.peek()).toEqual({ frame: 'standard' })
    act(() => result.current.toggleCinema())
    expect(result.current.frame).toBe('cinema')
  })

  it('pas de rejeu à montrer (portée nulle) : Standard, et le retour du même match repart du Standard', () => {
    const { result, rerender } = banc('match-a')
    act(() => result.current.toggleCinema())
    rerender({ scope: null })
    expect(result.current.frame).toBe('standard')
    rerender({ scope: 'match-a' })
    expect(result.current.frame).toBe('standard')
    expect(result.current.peek().frame).toBe('standard')
  })

  it('une portée inchangée garde le cadre', () => {
    const { result, rerender } = banc('match-a')
    act(() => result.current.toggleCinema())
    rerender({ scope: 'match-a' })
    expect(result.current.frame).toBe('cinema')
  })
})

describe('useReplayFrame — chaque bascule annonce un redimensionnement', () => {
  it('une seule annonce par changement de cadre, aucune au premier rendu ni sans effet', () => {
    const resize = vi.fn()
    window.addEventListener('resize', resize)
    const { result } = renderHook(useReplayFrame)
    expect(resize).not.toHaveBeenCalled()
    act(() => result.current.exit())
    expect(resize).not.toHaveBeenCalled()
    act(() => result.current.toggleCinema())
    expect(resize).toHaveBeenCalledTimes(1)
    act(() => result.current.exit())
    expect(resize).toHaveBeenCalledTimes(2)
    act(() => result.current.toggleCinema())
    expect(resize).toHaveBeenCalledTimes(3)
    window.removeEventListener('resize', resize)
  })

  it('une bascule ignorée pendant un export n’annonce rien', () => {
    const resize = vi.fn()
    window.addEventListener('resize', resize)
    const { result } = renderHook(useReplayFrame)
    exporter()
    act(() => result.current.toggleCinema())
    expect(resize).not.toHaveBeenCalled()
    window.removeEventListener('resize', resize)
  })
})

describe('les touches F et Échap, cadre par cadre', () => {
  it.each(TABLE)('$depart + « $touche » -> $attendu', ({ depart, touche, attendu }) => {
    const { result } = monter(depart)
    press(touche)
    expect(result.current.frame.frame).toBe(attendu)
  })

  it('F garde la main de sa frappe (défaut du navigateur retenu), majuscule comprise', () => {
    renderHook(useBanc)
    for (const key of ['f', 'F']) {
      const event = new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true })
      act(() => {
        window.dispatchEvent(event)
      })
      expect(event.defaultPrevented).toBe(true)
    }
  })

  it('T ne commande plus aucun cadre', () => {
    const { result } = monter('standard')
    press('t')
    press('T')
    expect(result.current.frame.frame).toBe('standard')
  })
})

describe('Échap : une couche ouverte garde la priorité', () => {
  function ouvrirUneCouche(): HTMLElement {
    const couche = document.createElement('div')
    couche.setAttribute(REPLAY_ESCAPE_LAYER_ATTR, '')
    document.body.appendChild(couche)
    return couche
  }

  it('en Cinéma : la couche ouverte empêche la sortie, qui suit dès qu’elle est fermée', () => {
    const { result } = monter('cinema')
    const couche = ouvrirUneCouche()
    press('Escape')
    expect(result.current.frame.frame).toBe('cinema')
    couche.remove()
    press('Escape')
    expect(result.current.frame.frame).toBe('standard')
  })

  it('dans le Standard : Échap ne fait rien, couche ouverte ou non', () => {
    const { result } = monter('standard')
    const couche = ouvrirUneCouche()
    press('Escape')
    couche.remove()
    press('Escape')
    expect(result.current.frame.frame).toBe('standard')
  })

  it('F ne tient pas compte des couches : il bascule le cadre', () => {
    const { result } = monter('standard')
    ouvrirUneCouche()
    press('f')
    expect(result.current.frame.frame).toBe('cinema')
  })
})

describe('pendant un export vidéo : aucune bascule de cadre', () => {
  it.each(DEPARTS.map((d) => d.nom))('%s : F, le geste du système et les boutons sont sans effet', (nom) => {
    const { result } = monter(nom)
    const avant = result.current.frame.peek()
    const resize = vi.fn()
    window.addEventListener('resize', resize)
    exporter()
    expect(result.current.frame.disabled).toBe(true)
    press('f')
    press('F')
    act(() => result.current.frame.toggleCinema())
    act(() => result.current.fullscreen.toggle())
    expect(result.current.frame.peek()).toEqual(avant)
    expect(resize).not.toHaveBeenCalled()
    window.removeEventListener('resize', resize)
  })

  it('la sortie du Cinéma par Échap reste admise, comme le modèle la décrit', () => {
    const { result } = monter('cinema')
    exporter()
    press('Escape')
    expect(result.current.frame.frame).toBe('standard')
  })
})
