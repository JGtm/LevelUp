/**
 * Tests — setupFlowStore : l'avancement local de l'assistant se range et se vide en bloc.
 */
import { beforeEach, describe, expect, it } from 'vitest'
import { useSetupFlowStore } from './setupFlowStore'

describe('setupFlowStore', () => {
  beforeEach(() => {
    useSetupFlowStore.getState().reset()
  })

  it('conserve les saisies du profil d’une mise à jour partielle à l’autre', () => {
    const { setProfileDraft } = useSetupFlowStore.getState()
    setProfileDraft({ gamertag: 'GT' })
    setProfileDraft({ maxMatches: { halo_infinite: 300 } })
    expect(useSetupFlowStore.getState().profileDraft).toEqual({
      gamertag: 'GT',
      checked: {},
      maxMatches: { halo_infinite: 300 },
    })
  })

  it('range une profondeur par titre sans toucher aux autres', () => {
    const { setHistoryDraft } = useSetupFlowStore.getState()
    setHistoryDraft('halo_infinite', { kind: 'last', since: '', matches: '50' })
    setHistoryDraft('halo_5', { kind: 'all', since: '', matches: '' })
    expect(useSetupFlowStore.getState().historyDrafts.halo_infinite?.matches).toBe('50')
    expect(useSetupFlowStore.getState().historyDrafts.halo_5?.kind).toBe('all')
  })

  it('reset vide les saisies, l’écran de profondeur et le drapeau « Personnalisation »', () => {
    const s = useSetupFlowStore.getState()
    s.setProfileDraft({ gamertag: 'GT' })
    s.setHistoryDepthOpen(true)
    s.setHistoryDraft('halo_infinite', { kind: 'since', since: '2024-01-01', matches: '' })
    s.setPersonalisationPending(true)
    s.reset()
    const after = useSetupFlowStore.getState()
    expect(after.profileDraft).toEqual({ gamertag: '', checked: {}, maxMatches: {} })
    expect(after.historyDepthOpen).toBe(false)
    expect(after.historyDrafts).toEqual({})
    expect(after.personalisationPending).toBe(false)
  })
})
