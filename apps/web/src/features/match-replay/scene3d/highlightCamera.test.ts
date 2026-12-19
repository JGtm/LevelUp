/**
 * highlightCamera — la caméra de la scène 3D après un saut sur un temps fort.
 */
import { describe, expect, it } from 'vitest'

import { cameraAfterHighlight } from './highlightCamera'

describe('cameraAfterHighlight', () => {
  it('caméra en vue de dessus : première personne, et la vue de dessus se quitte', () => {
    expect(cameraAfterHighlight({ mode: 'tp', top: true })).toEqual({ mode: 'fp', top: false })
    expect(cameraAfterHighlight({ mode: 'fp', top: true })).toEqual({ mode: 'fp', top: false })
  })

  it('caméra libre : première personne', () => {
    expect(cameraAfterHighlight({ mode: 'free', top: false })).toEqual({ mode: 'fp', top: false })
  })

  it('première ou troisième personne : la caméra ne bouge pas', () => {
    expect(cameraAfterHighlight({ mode: 'fp', top: false })).toEqual({ mode: 'fp', top: false })
    expect(cameraAfterHighlight({ mode: 'tp', top: false })).toEqual({ mode: 'tp', top: false })
  })
})
