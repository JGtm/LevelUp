/**
 * settingsSearch.test.ts — LA RECHERCHE D'UN RÉGLAGE PAR SON NOM : ce qui répond (libellé, mère, sous-titre, rubrique), le
 * chemin donné à chaque réponse, les accents et la casse, et le surlignage. Logique pure.
 */
import { describe, expect, it } from 'vitest'

import { highlightQuery, normalizeQuery, searchSettings } from './settingsSearch'

const ids = (query: string, locale: 'fr' | 'en' = 'fr') => searchSettings(query, locale).map((h) => h.def.id)

describe('searchSettings', () => {
  it('une requête vide ne répond rien', () => {
    expect(ids('')).toEqual([])
    expect(ids('   ')).toEqual([])
  })

  it('trouve par le libellé, à travers toutes les rubriques, dans l’ordre de la table', () => {
    expect(ids('arme')).toEqual(['weaponPads', 'groundWeapons', 'groundSpecial', 'groundStarting', 'catWeapon'])
    expect(searchSettings('arme', 'fr').map((h) => h.rubric)).toEqual(['objets', 'objets', 'objets', 'objets', 'son'])
  })

  it('une fille répond par sa mère : « chaleur » trouve la carte de chaleur, sa mesure et sa durée', () => {
    expect(ids('chaleur')).toEqual(['heatmap', 'heatMode', 'heatSpan'])
  })

  it('une réponse porte son chemin : la rubrique, puis le sous-titre quand le réglage en a un', () => {
    const [aim] = searchSettings('visée', 'fr')
    expect(aim.path).toBe('Joueurs')
    const vies = searchSettings('apparitions', 'fr').find((h) => h.def.id === 'spawns')
    expect(vies?.path).toBe('Joueurs · Vies')
    const mele = searchSettings('mêlée', 'fr')[0]
    expect(mele.path).toBe('Son · Catégories')
  })

  it('le sous-titre et la rubrique répondent : « vies » donne les sept réglages des vies, « répliques » les quatre', () => {
    expect(ids('vies')).toEqual(['spawns', 'deaths', 'killers', 'livesWho', 'livesWhen', 'forecast', 'forecastDraw'])
    expect(ids('répliques')).toEqual(['chatterBubbles', 'chatterIcon', 'chatterFeed', 'chatterVoice'])
  })

  it('ignore les accents et la casse', () => {
    expect(ids('MELEE')).toEqual(['catMelee'])
    expect(ids('Étage')).toEqual(ids('etage'))
    expect(ids('etage')).toContain('floor')
  })

  it('cherche dans la langue de la page', () => {
    expect(ids('aim', 'en')).toEqual(['aim'])
    expect(ids('aim', 'fr')).toEqual([])
    expect(ids('voice', 'en')).toContain('chatterVoice')
  })

  it('aucun réglage ne porte un nom inventé', () => {
    expect(ids('zzzz')).toEqual([])
  })

  it('les réglages retirés ne répondent plus : ni « non identifiés », ni « fréquence », ni « volume »', () => {
    expect(ids('identifi')).toEqual([])
    expect(ids('fréquence')).toEqual([])
    expect(ids('volume')).toEqual([])
  })
})

describe('highlightQuery', () => {
  it('coupe le libellé autour de ce que la requête y trouve, sans accent ni casse', () => {
    expect(highlightQuery('Carte de chaleur', 'CHAL')).toEqual({ before: 'Carte de ', match: 'chal', after: 'eur' })
    expect(highlightQuery('Mêlée', 'melee')).toEqual({ before: '', match: 'Mêlée', after: '' })
  })

  it('rend null quand la requête n’est pas dans le libellé (le réglage répond par sa mère) ou qu’elle est vide', () => {
    expect(highlightQuery('Mesure', 'chaleur')).toBeNull()
    expect(highlightQuery('Mesure', '')).toBeNull()
  })

  it('normalizeQuery retire accents, casse et espaces de bord', () => {
    expect(normalizeQuery('  ÉTAGE ')).toBe('etage')
  })
})
