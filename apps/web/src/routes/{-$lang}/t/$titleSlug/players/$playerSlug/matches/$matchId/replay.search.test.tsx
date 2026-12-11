/**
 * replay.search.test.tsx — LE PARAMÈTRE D'INSTANT `?t=` DU REJEU SURVIT À UN LIEN ÉCRIT À LA MAIN.
 *
 * Le routeur lit chaque valeur de recherche en JSON : `?t=612000` arrive comme le NOMBRE 612000,
 * alors que les liens de l'app (`MatchReplayLink`) arrivent cités (`?t=%224200%22`, la chaîne
 * "4200"). Les deux formes doivent ouvrir le rejeu au même instant ; seule une valeur
 * inexploitable retombe sur « pas d'instant » (rejeu ouvert au début, jamais une page en erreur).
 *
 * Le test passe par le VRAI chemin : l'analyseur de recherche par défaut du routeur, puis le
 * `validateSearch` de la route elle-même — pas une copie du schéma.
 */
import { describe, expect, it } from 'vitest'
import { defaultParseSearch, defaultStringifySearch } from '@tanstack/react-router'

import { Route } from './replay'

/** Ce que la page lit via `Route.useSearch()` pour une chaîne de recherche d'URL donnée. */
function rechercheValidee(chaine: string) {
  const schema = Route.options.validateSearch as { parse: (v: unknown) => unknown }
  return schema.parse(defaultParseSearch(chaine))
}

describe('rejeu — paramètre d’instant `t`', () => {
  it('un `t` numérique écrit à la main est conservé et converti en chaîne', () => {
    expect(defaultParseSearch('?t=612000&clock=match')).toEqual({ t: 612000, clock: 'match' })
    expect(rechercheValidee('?t=612000&clock=match')).toEqual({ t: '612000', clock: 'match' })
  })

  it('le lien produit par l’app (chaîne citée) donne la même valeur', () => {
    const chaine = defaultStringifySearch({ t: '612000', clock: 'match' })
    expect(rechercheValidee(chaine)).toEqual({ t: '612000', clock: 'match' })
  })

  it('une valeur inexploitable retombe sur « pas d’instant », sans erreur', () => {
    expect(rechercheValidee('?t=true&clock=video')).toEqual({ t: undefined, clock: undefined })
    expect(rechercheValidee('')).toEqual({})
  })
})

describe('rejeu — paramètre de vue `view`', () => {
  it('`view=2d` et `view=3d` sont conservés, avec ou sans instant', () => {
    expect(rechercheValidee('?view=2d')).toEqual({ view: '2d' })
    expect(rechercheValidee('?view=3d')).toEqual({ view: '3d' })
    expect(rechercheValidee('?t=4200&clock=film&view=3d')).toEqual({ t: '4200', clock: 'film', view: '3d' })
  })

  it('le lien produit par l’app (chaîne citée) donne la même valeur', () => {
    expect(rechercheValidee(defaultStringifySearch({ view: '3d' }))).toEqual({ view: '3d' })
  })

  it('toute autre valeur retombe sur « pas de vue imposée », sans erreur', () => {
    expect(rechercheValidee('?view=4d')).toEqual({})
    expect(rechercheValidee('?view=true')).toEqual({})
  })
})

describe('rejeu — lien d’un temps fort (`clock=moment`, `follow`)', () => {
  it('`clock=moment` et `follow` sont conservés ensemble', () => {
    expect(rechercheValidee('?t=3300&clock=moment&follow=%222533274800000001%22')).toEqual({
      t: '3300',
      clock: 'moment',
      follow: '2533274800000001',
    })
  })

  it('le lien produit par l’app (chaîne citée) garde le xuid entier', () => {
    const chaine = defaultStringifySearch({ t: '3300', clock: 'moment', follow: '2533274800000001' })
    expect(rechercheValidee(chaine)).toEqual({ t: '3300', clock: 'moment', follow: '2533274800000001' })
  })

  it('un xuid écrit en nombre (précision perdue) ne désigne personne', () => {
    expect(rechercheValidee('?follow=2533274800000001')).toEqual({})
  })

  it('un `follow` vide retombe sur « personne », sans erreur', () => {
    expect(rechercheValidee('?follow=%22%22')).toEqual({})
  })
})

describe('rejeu — rendu d’un clip `clip=render`', () => {
  it('conserve la demande, nombres écrits à la main compris, en chaînes', () => {
    expect(rechercheValidee('?clip=render&clipStart=120000&clipEnd=135000&clipFps=30&clipRes=720&clipRules=exact')).toEqual({
      clip: 'render',
      clipStart: '120000',
      clipEnd: '135000',
      clipFps: '30',
      clipRes: '720',
      clipRules: 'exact',
    })
  })

  it('le joueur cité garde ses chiffres, la liste d’actes reste une chaîne', () => {
    const chaine = defaultStringifySearch({ clip: 'render', clipPov: '1000000000000001', clipActs: '2000,4500' })
    expect(rechercheValidee(chaine)).toEqual({ clip: 'render', clipPov: '1000000000000001', clipActs: '2000,4500' })
  })

  it('toute autre valeur de `clip` retombe sur « pas de rendu », sans erreur', () => {
    expect(rechercheValidee('?clip=export')).toEqual({})
  })
})
