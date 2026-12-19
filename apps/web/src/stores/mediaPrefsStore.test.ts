import { afterEach, describe, expect, it } from 'vitest'

import { MEDIA_PREFS_DEFAULTS, migrateMediaPrefs, useMediaPrefsStore } from './mediaPrefsStore'

const CLE = 'levelup-media-prefs'

afterEach(() => {
  useMediaPrefsStore.setState({ ...MEDIA_PREFS_DEFAULTS })
})

describe('mediaPrefsStore', () => {
  it('défauts : auteurs jamais choisis (null), aucun filtre, tri par date décroissante', () => {
    const s = useMediaPrefsStore.getState()
    expect(s.authorSlugs).toBeNull()
    expect(s.kindFilter).toBe('')
    expect(s.sortKey).toBe('date_desc')
    expect(s.groupBy).toBe('')
    expect(s.likedOnly).toBe(false)
  })

  it('les setters mettent à jour chaque choix', () => {
    const s = useMediaPrefsStore.getState()
    s.setAuthorSlugs([])
    s.setKindFilter('clip')
    s.setSortKey('map_asc')
    s.setGroupBy('session')
    s.setLikedOnly(true)
    expect(useMediaPrefsStore.getState()).toMatchObject({
      authorSlugs: [],
      kindFilter: 'clip',
      sortKey: 'map_asc',
      groupBy: 'session',
      likedOnly: true,
    })
  })

  it('persiste dans localStorage sous la clé versionnée, sans les fonctions', () => {
    useMediaPrefsStore.getState().setAuthorSlugs(['a', 'b'])
    const brut = JSON.parse(localStorage.getItem(CLE) as string)
    expect(brut.version).toBe(1)
    expect(brut.state.authorSlugs).toEqual(['a', 'b'])
    expect(brut.state.setSortKey).toBeUndefined()
  })

  it('réhydrate le choix « tous » ([]) sans le confondre avec « jamais choisi »', async () => {
    localStorage.setItem(
      CLE,
      JSON.stringify({ state: { ...MEDIA_PREFS_DEFAULTS, authorSlugs: [], likedOnly: true }, version: 1 }),
    )
    await useMediaPrefsStore.persist.rehydrate()
    const s = useMediaPrefsStore.getState()
    expect(s.authorSlugs).toEqual([])
    expect(s.likedOnly).toBe(true)
  })
})

describe('migrateMediaPrefs', () => {
  it('état vide, indéfini ou corrompu : défauts sûrs', () => {
    expect(migrateMediaPrefs(undefined)).toEqual(MEDIA_PREFS_DEFAULTS)
    expect(migrateMediaPrefs('x')).toEqual(MEDIA_PREFS_DEFAULTS)
    expect(
      migrateMediaPrefs({ authorSlugs: 'a', kindFilter: 3, sortKey: '', groupBy: null, likedOnly: 'oui' }),
    ).toEqual(MEDIA_PREFS_DEFAULTS)
  })

  it('garde les valeurs valides', () => {
    const v = { authorSlugs: ['a'], kindFilter: 'clip', sortKey: 'mode_asc', groupBy: 'map', likedOnly: true }
    expect(migrateMediaPrefs(v)).toEqual(v)
  })
})
