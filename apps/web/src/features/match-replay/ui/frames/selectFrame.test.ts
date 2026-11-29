/**
 * Tests — selectFrame et leaveCinema (les gestes des boutons de cadre).
 *
 * `leaveCinema` est le chemin UNIQUE de la sortie du Cinéma par un geste de l'utilisateur : « Quitter »
 * de l'en-tête et l'icône du Cinéma courant. Il rend le Standard et, comme Échap, referme le plein écran du
 * système quand il est atteint.
 */
import { describe, expect, it, vi } from 'vitest'

import { makeFrameControl } from '../../test/frameControlStub'
import { leaveCinema, selectFrame } from './selectFrame'

describe('leaveCinema', () => {
  it('sort du cadre, et referme le plein écran du système quand il est atteint', () => {
    const control = makeFrameControl('cinema')
    const fullscreen = { active: true, toggle: vi.fn() }
    leaveCinema(control, fullscreen)
    expect(control.exit).toHaveBeenCalledTimes(1)
    expect(fullscreen.toggle).toHaveBeenCalledTimes(1)
  })

  it('sans plein écran du système atteint, il ne le touche pas', () => {
    const control = makeFrameControl('cinema')
    const fullscreen = { active: false, toggle: vi.fn() }
    leaveCinema(control, fullscreen)
    expect(control.exit).toHaveBeenCalledTimes(1)
    expect(fullscreen.toggle).not.toHaveBeenCalled()
  })
})

describe('selectFrame', () => {
  it('sans effet sur le cadre courant', () => {
    const control = makeFrameControl('cinema')
    selectFrame(control, 'cinema')
    expect(control.toggleCinema).not.toHaveBeenCalled()
  })

  it('mène à l’autre cadre par la bascule', () => {
    const control = makeFrameControl('standard')
    selectFrame(control, 'cinema')
    expect(control.toggleCinema).toHaveBeenCalledTimes(1)
  })

  it('ne fait rien pendant un export', () => {
    const control = makeFrameControl('standard', { disabled: true })
    selectFrame(control, 'cinema')
    expect(control.toggleCinema).not.toHaveBeenCalled()
  })
})
