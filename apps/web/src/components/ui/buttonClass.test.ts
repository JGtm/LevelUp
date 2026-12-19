/**
 * Tests — buttonClassName (les classes d'un bouton ordinaire, reprises par un lien).
 *
 * Ce qu'ils protègent : une variante et une taille donnent les classes de `Button` (contour pour « outline », hauteur
 * de la petite taille), et la classe ajoutée en dernier reste en queue.
 */
import { describe, expect, it } from 'vitest'

import { buttonClassName } from './buttonClass'

describe('buttonClassName', () => {
  it('outline + sm : le contour et la petite taille de l’application', () => {
    const c = buttonClassName('outline', 'sm')
    expect(c).toContain('border border-border bg-transparent')
    expect(c).toContain('h-8 px-3 text-sm')
    expect(c).toContain('rounded-md')
  })

  it('par défaut : le bouton plein de taille moyenne', () => {
    const c = buttonClassName()
    expect(c).toContain('bg-primary text-primary-foreground')
    expect(c).toContain('h-9 px-4')
  })

  it('une classe ajoutée finit en queue', () => {
    expect(buttonClassName('ghost', 'icon', 'shrink-0').trim().endsWith('shrink-0')).toBe(true)
  })
})
