/**
 * Tests — Replay3dToolbar : le gabarit du bouton de la vue de dessus.
 *
 * Ce qu'ils protègent : la vue de dessus est un pictogramme seul, dans le MÊME segment et au même gabarit que les
 * boutons de caméra (même classe de taille, pas de pastille à part) ; son nom complet, dans chaque langue, est son
 * infobulle et son nom accessible ; son comportement (bascule) ne change pas.
 */
import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { KNOWN_LOCALES } from '@/lib/i18n/generated/locales'

import { REPLAY_TEXT } from '../i18n/i18n'
import { Replay3dToolbar } from './Replay3dToolbar'

afterEach(cleanup)

const TAILLE = ['h-full', 'px-2', 'text-xs', 'rounded'] as const

function monter(locale: (typeof KNOWN_LOCALES)[number], toggleTop = vi.fn(), top = false) {
  const camera = { mode: 'tp', active: top ? null : 'tp', setMode: vi.fn(), top, toggleTop } as never
  const quality = { chosen: 'standard', standardReady: true, choose: vi.fn() } as never
  const commands = { cancel: vi.fn(), prepare: vi.fn(), freeSpace: vi.fn() } as never
  return render(<Replay3dToolbar camera={camera} high={null} quality={quality} commands={commands} locale={locale} />)
}

describe('Replay3dToolbar : la haute définition retenue par le téléchargement du jeu', () => {
  it('son bouton porte le texte du serveur, pas un rang dans la file', () => {
    const camera = { mode: 'tp', active: 'tp', setMode: vi.fn(), top: false, toggleTop: vi.fn() } as never
    const quality = { chosen: 'standard', standardReady: true, choose: vi.fn() } as never
    const commands = { cancel: vi.fn(), prepare: vi.fn(), freeSpace: vi.fn() } as never
    const high = { kind: 'queued', position: 1, download: 'Téléchargement en cours.' } as const
    render(<Replay3dToolbar camera={camera} high={high} quality={quality} commands={commands} locale="fr" />)
    expect(screen.getByRole('radio', { name: 'Téléchargement en cours.' })).toBeInTheDocument()
  })
})

describe('Replay3dToolbar : la vue de dessus', () => {
  it.each(KNOWN_LOCALES)('est un pictogramme seul, nommé « Vue de dessus » en infobulle et en nom accessible (%s)', (locale) => {
    monter(locale)
    const name = REPLAY_TEXT[locale].scene3d.topView
    const bouton = screen.getByRole('button', { name })
    expect(bouton.textContent).toBe('')
    expect(bouton.getAttribute('title')).toBe(name)
    expect(bouton.querySelector('svg')).not.toBeNull()
  })

  it('a la même classe de taille que les boutons de caméra, et le même segment', () => {
    monter('fr')
    const t = REPLAY_TEXT.fr.scene3d
    const dessus = screen.getByRole('button', { name: t.topView })
    const camera = screen.getByRole('radio', { name: t.cameraFirst })
    for (const c of TAILLE) {
      expect(camera.classList.contains(c), c).toBe(true)
      expect(dessus.classList.contains(c), c).toBe(true)
    }
    // Pas de pastille à part : ni hauteur propre ni cadre propre, le segment parent porte les deux.
    expect(dessus.classList.contains('h-8')).toBe(false)
    expect(dessus.classList.contains('border')).toBe(false)
    expect(dessus.closest('div.h-8')).toBe(camera.closest('div.h-8'))
  })

  it('pendant la vue de dessus, aucune caméra n’est active : « Dessus » l’est', () => {
    monter('fr', vi.fn(), true)
    const t = REPLAY_TEXT.fr.scene3d
    for (const name of [t.cameraFirst, t.cameraThird, t.cameraFree]) {
      expect(screen.getByRole('radio', { name }).getAttribute('aria-checked'), name).toBe('false')
    }
    expect(screen.getByRole('button', { name: t.topView }).getAttribute('aria-pressed')).toBe('true')
  })

  it('hors vue de dessus, la caméra retenue est active et « Dessus » ne l’est pas', () => {
    monter('fr')
    const t = REPLAY_TEXT.fr.scene3d
    expect(screen.getByRole('radio', { name: t.cameraThird }).getAttribute('aria-checked')).toBe('true')
    expect(screen.getByRole('radio', { name: t.cameraFirst }).getAttribute('aria-checked')).toBe('false')
    expect(screen.getByRole('button', { name: t.topView }).getAttribute('aria-pressed')).toBe('false')
  })

  it('garde son comportement : un clic bascule la vue de dessus', () => {
    const toggleTop = vi.fn()
    monter('fr', toggleTop)
    fireEvent.click(screen.getByRole('button', { name: REPLAY_TEXT.fr.scene3d.topView }))
    expect(toggleTop).toHaveBeenCalledTimes(1)
  })
})
