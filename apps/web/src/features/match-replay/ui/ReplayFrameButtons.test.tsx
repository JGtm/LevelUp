/**
 * Tests — ReplayFrameButtons (les icônes de cadre et le plein écran du système, à droite de la barre).
 *
 * Ce qu'ils protègent : l'icône du cadre courant est marquée ; un clic envoie le geste du modèle (jamais
 * une règle de cadre écrite dans le composant) ; les deux icônes sont inertes pendant un export, sauf la
 * sortie du Cinéma ; les infobulles et noms accessibles rappellent la touche F, dans les deux
 * langues ; le plein écran du système reste pilotable, et inerte pendant un export.
 */
import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'

import type { ReplayFrameControl } from '../hooks/useReplayFrame'
import type { ReplayFullscreen } from '../hooks/useReplayFullscreen'
import type { ReplayLocale } from '../i18n/i18n'
import type { ReplayFrame } from '../model/replayFrame'
import { makeFrameControl } from '../test/frameControlStub'
import { ReplayFrameButtons } from './ReplayFrameButtons'

const FRAMES: readonly ReplayFrame[] = ['standard', 'cinema']

function renderButtons(
  frameControl: ReplayFrameControl,
  over: { fullscreen?: ReplayFullscreen; locale?: ReplayLocale } = {},
) {
  const fullscreen = over.fullscreen ?? { active: false, disabled: false, toggle: vi.fn() }
  return render(<ReplayFrameButtons frameControl={frameControl} fullscreen={fullscreen} locale={over.locale ?? 'fr'} />)
}

describe('ReplayFrameButtons — le cadre courant', () => {
  it.each(FRAMES)('%s : seule son icône est marquée', (frame) => {
    renderButtons(makeFrameControl(frame))
    const pressed = screen
      .getAllByRole('button', { pressed: true })
      .map((b) => b.getAttribute('aria-label'))
    const names = { standard: 'Standard', cinema: 'Cinéma (F)' }
    expect(pressed).toEqual([names[frame]])
  })

  it('les deux icônes sont dans un groupe nommé « Cadre du lecteur »', () => {
    renderButtons(makeFrameControl())
    const groupe = screen.getByRole('group', { name: 'Cadre du lecteur' })
    expect(groupe.querySelectorAll('button')).toHaveLength(2)
    expect(groupe.querySelectorAll('button svg')).toHaveLength(2)
  })
})

describe('ReplayFrameButtons — la touche est rappelée', () => {
  it('en français : « Cinéma (F) », « Standard » sans touche, en nom et en infobulle', () => {
    renderButtons(makeFrameControl())
    for (const nom of ['Standard', 'Cinéma (F)']) {
      expect(screen.getByRole('button', { name: nom })).toHaveAttribute('title', nom)
    }
  })

  it('en anglais : « Cinema (F) »', () => {
    renderButtons(makeFrameControl(), { locale: 'en' })
    expect(screen.getByRole('group', { name: 'Player layout' })).toBeInTheDocument()
    for (const nom of ['Standard', 'Cinema (F)']) {
      expect(screen.getByRole('button', { name: nom })).toHaveAttribute('title', nom)
    }
  })
})

describe('ReplayFrameButtons — les gestes', () => {
  it('depuis le Standard : l’icône Cinéma envoie la bascule', () => {
    const control = makeFrameControl('standard')
    renderButtons(control)
    fireEvent.click(screen.getByRole('button', { name: 'Cinéma (F)' }))
    expect(control.toggleCinema).toHaveBeenCalledTimes(1)
    expect(control.exit).not.toHaveBeenCalled()
  })

  it('depuis le Standard : l’icône courante ne fait rien', () => {
    const control = makeFrameControl('standard')
    renderButtons(control)
    fireEvent.click(screen.getByRole('button', { name: 'Standard' }))
    expect(control.toggleCinema).not.toHaveBeenCalled()
    expect(control.exit).not.toHaveBeenCalled()
  })

  it('depuis le Cinéma : l’icône courante en SORT (exit), l’icône Standard passe par la bascule', () => {
    const control = makeFrameControl('cinema')
    renderButtons(control)
    fireEvent.click(screen.getByRole('button', { name: 'Cinéma (F)' }))
    expect(control.exit).toHaveBeenCalledTimes(1)
    expect(control.toggleCinema).not.toHaveBeenCalled()
    fireEvent.click(screen.getByRole('button', { name: 'Standard' }))
    expect(control.toggleCinema).toHaveBeenCalledTimes(1)
  })
})

describe('ReplayFrameButtons — la sortie du Cinéma est celle de « Quitter »', () => {
  it('l’icône courante rend le Standard ET referme le plein écran du système quand il est atteint', () => {
    const control = makeFrameControl('cinema')
    const fullscreen: ReplayFullscreen = { active: true, disabled: false, toggle: vi.fn() }
    renderButtons(control, { fullscreen })
    fireEvent.click(screen.getByRole('button', { name: 'Cinéma (F)' }))
    expect(control.exit).toHaveBeenCalledTimes(1)
    expect(fullscreen.toggle).toHaveBeenCalledTimes(1)
  })

  it('sans plein écran du système atteint, seule la sortie du cadre a lieu', () => {
    const control = makeFrameControl('cinema')
    const fullscreen: ReplayFullscreen = { active: false, disabled: false, toggle: vi.fn() }
    renderButtons(control, { fullscreen })
    fireEvent.click(screen.getByRole('button', { name: 'Cinéma (F)' }))
    expect(control.exit).toHaveBeenCalledTimes(1)
    expect(fullscreen.toggle).not.toHaveBeenCalled()
  })
})

describe('ReplayFrameButtons — pendant un export', () => {
  it('les deux icônes sont inertes et leurs clics ne font rien', () => {
    const control = makeFrameControl('standard', { disabled: true })
    renderButtons(control)
    for (const nom of ['Standard', 'Cinéma (F)']) {
      const bouton = screen.getByRole('button', { name: nom })
      expect(bouton).toBeDisabled()
      fireEvent.click(bouton)
    }
    expect(control.toggleCinema).not.toHaveBeenCalled()
    expect(control.exit).not.toHaveBeenCalled()
  })

  it('en Cinéma, SEULE la sortie reste active', () => {
    const control = makeFrameControl('cinema', { disabled: true })
    renderButtons(control)
    expect(screen.getByRole('button', { name: 'Cinéma (F)' })).toBeEnabled()
    expect(screen.getByRole('button', { name: 'Standard' })).toBeDisabled()
    fireEvent.click(screen.getByRole('button', { name: 'Cinéma (F)' }))
    expect(control.exit).toHaveBeenCalledTimes(1)
    fireEvent.click(screen.getByRole('button', { name: 'Standard' }))
    expect(control.toggleCinema).not.toHaveBeenCalled()
  })
})

describe('ReplayFrameButtons — plein écran du système', () => {
  it('fermé : « Plein écran », et le clic bascule le mode', () => {
    const toggle = vi.fn()
    renderButtons(makeFrameControl(), { fullscreen: { active: false, disabled: false, toggle } })
    const btn = screen.getByRole('button', { name: 'Plein écran' })
    expect(btn).toHaveAttribute('title', 'Plein écran')
    fireEvent.click(btn)
    expect(toggle).toHaveBeenCalledTimes(1)
  })

  it('ouvert : le nom dit la sortie', () => {
    renderButtons(makeFrameControl(), { fullscreen: { active: true, disabled: false, toggle: vi.fn() } })
    expect(screen.getByRole('button', { name: 'Quitter le plein écran' })).toHaveAttribute('title', 'Quitter le plein écran')
  })

  it('pendant un export : désactivé, le clic ne fait rien', () => {
    const toggle = vi.fn()
    renderButtons(makeFrameControl(), { fullscreen: { active: false, disabled: true, toggle } })
    const btn = screen.getByRole('button', { name: 'Plein écran' })
    expect(btn).toBeDisabled()
    fireEvent.click(btn)
    expect(toggle).not.toHaveBeenCalled()
  })

  it('reste pilotable quel que soit le cadre', () => {
    const toggle = vi.fn()
    renderButtons(makeFrameControl('cinema'), { fullscreen: { active: false, disabled: false, toggle } })
    fireEvent.click(screen.getByRole('button', { name: 'Plein écran' }))
    expect(toggle).toHaveBeenCalledTimes(1)
  })

  it('en anglais : « Full screen » et « Exit full screen »', () => {
    const ferme = renderButtons(makeFrameControl(), { locale: 'en' })
    expect(screen.getByRole('button', { name: 'Full screen' })).toBeTruthy()
    ferme.unmount()
    renderButtons(makeFrameControl(), { locale: 'en', fullscreen: { active: true, disabled: false, toggle: vi.fn() } })
    expect(screen.getByRole('button', { name: 'Exit full screen' })).toBeTruthy()
  })
})
