/**
 * Tests — useTierLabel : le libellé d'un palier de défi vient des libellés du titre quand ils sont chargés,
 * sinon du repli dans la langue de l'interface (jamais du français sous une interface anglaise).
 */
import { renderHook } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { useAppShellStore } from '@/stores/appShellStore'

const mapping: { current: Record<string, string> } = { current: {} }
vi.mock('@/lib/i18n/fieldMappings', () => ({ useAssetLabel: (_kind: string, id: string) => mapping.current[id] ?? id }))

import { useTierLabel } from './prestigeTierLabel'

describe('useTierLabel', () => {
  afterEach(() => {
    mapping.current = {}
  })

  it('prend le libellé du titre quand il est chargé', () => {
    mapping.current = { heroic: 'Héroïque (titre)' }
    useAppShellStore.setState({ locale: 'fr' })
    expect(renderHook(() => useTierLabel('heroic')).result.current).toBe('Héroïque (titre)')
  })

  it('sans libellé chargé, le repli suit la langue de l’interface', () => {
    useAppShellStore.setState({ locale: 'en' })
    expect(renderHook(() => useTierLabel('legendary')).result.current).toBe('Legendary')
    useAppShellStore.setState({ locale: 'fr' })
    expect(renderHook(() => useTierLabel('legendary')).result.current).toBe('Légendaire')
  })

  it('sans palier, rend une chaîne vide', () => {
    expect(renderHook(() => useTierLabel(null)).result.current).toBe('')
    expect(renderHook(() => useTierLabel(undefined)).result.current).toBe('')
  })
})
