/**
 * Tests classifyDataIssues — trois sorties seulement : base occupée, panne, et les coéquipiers
 * sans note (sans profil, ou première synchronisation en cours). Aucun texte par code.
 */
import { describe, expect, it } from 'vitest'
import { classifyDataIssues } from './squadDataIssues'

describe('classifyDataIssues', () => {
  it('aucune dégradation : rien', () => {
    const vide = { busy: false, failure: false, untracked: [], syncing: [] }
    expect(classifyDataIssues(undefined)).toEqual(vide)
    expect(classifyDataIssues(null)).toEqual(vide)
    expect(classifyDataIssues([])).toEqual(vide)
  })

  it('db_busy : base occupée, pas une panne', () => {
    expect(classifyDataIssues([{ code: 'db_busy' }])).toMatchObject({ busy: true, failure: false })
  })

  it('tout autre code, connu ou non : panne', () => {
    for (const code of ['teammate_matches', 'heatmap_teammate', 'main_team_participants', 'map_stats', 'nouvelle_cause']) {
      expect(classifyDataIssues([{ code, detail: 'A' }])).toMatchObject({ busy: false, failure: true })
    }
  })

  it('coéquipier sans profil : nommé à part, jamais une panne', () => {
    const out = classifyDataIssues([{ code: 'teammate_not_tracked', detail: 'Alpha' }])
    expect(out).toEqual({ busy: false, failure: false, untracked: ['Alpha'], syncing: [] })
  })

  it('coéquipier en première synchronisation : nommé à part, jamais une panne', () => {
    const out = classifyDataIssues([{ code: 'teammate_not_synced', detail: 'Bravo' }])
    expect(out).toEqual({ busy: false, failure: false, untracked: [], syncing: ['Bravo'] })
  })

  it('noms dans l\'ordre du serveur, sans doublon (une ligne par bloc émetteur)', () => {
    const out = classifyDataIssues([
      { code: 'teammate_not_tracked', detail: 'Alpha' },
      { code: 'teammate_not_tracked', detail: 'Bravo' },
      { code: 'teammate_not_tracked', detail: 'Alpha' },
    ])
    expect(out.untracked).toEqual(['Alpha', 'Bravo'])
  })

  it('un code de coéquipier sans nom est ignoré', () => {
    expect(classifyDataIssues([{ code: 'teammate_not_tracked' }]).untracked).toEqual([])
  })

  it('mélange : chaque sortie est renseignée', () => {
    const out = classifyDataIssues([
      { code: 'db_busy' },
      { code: 'map_stats' },
      { code: 'teammate_not_tracked', detail: 'Alpha' },
      { code: 'teammate_not_synced', detail: 'Bravo' },
    ])
    expect(out).toEqual({ busy: true, failure: true, untracked: ['Alpha'], syncing: ['Bravo'] })
  })
})
