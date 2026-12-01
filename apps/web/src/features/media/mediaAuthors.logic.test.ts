import { describe, expect, it } from 'vitest'
import { NO_AUTHORS_SENTINEL, resolveAuthorSlugs } from './mediaAuthors.logic'

describe('resolveAuthorSlugs', () => {
  const available = ['alice', 'bob', 'carol']

  it('jamais choisi : « mes médias », le joueur de la page', () => {
    expect(resolveAuthorSlugs(null, 'alice', available)).toEqual(['alice'])
    expect(resolveAuthorSlugs(null, 'alice', null)).toEqual(['alice'])
  })

  it('[] : tous les auteurs, retenu tel quel', () => {
    expect(resolveAuthorSlugs([], 'alice', available)).toEqual([])
  })

  it('une liste retenue est gardée quand la liste des auteurs est inconnue', () => {
    expect(resolveAuthorSlugs(['bob'], 'alice', null)).toEqual(['bob'])
  })

  it('une liste retenue est restreinte aux auteurs disponibles', () => {
    expect(resolveAuthorSlugs(['bob', 'zed'], 'alice', available)).toEqual(['bob'])
  })

  it('aucun auteur retenu disponible : retour à « mes médias », pas à « tous »', () => {
    expect(resolveAuthorSlugs(['zed'], 'alice', available)).toEqual(['alice'])
  })

  it('« aucun auteur » passe tel quel', () => {
    expect(resolveAuthorSlugs([NO_AUTHORS_SENTINEL], 'alice', available)).toEqual([NO_AUTHORS_SENTINEL])
  })
})
