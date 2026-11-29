import { describe, expect, it } from 'vitest'

import { buildChatterLines, chatterFamilyOf } from './chatterLines'
import { parseChatterTable } from './chatterTable'

const TABLE = parseChatterTable({
  version: 1,
  sons: {
    '0000000a': { texte: { fr: 'Ennemi aperçu !', en: 'Enemy there.' }, audio: ['fr'] },
    '0000000b': { texte: { fr: 'Boucliers à zéro !', en: 'Shields down.' }, audio: ['fr', 'en'] },
    '0000000c': { texte: { en: 'Only English.' }, audio: [] },
  },
})

describe('chatterFamilyOf', () => {
  it('range un nom court dans sa famille, premier critère qui correspond', () => {
    expect(chatterFamilyOf('seeingenemynearby')).toBe('enemy')
    expect(chatterFamilyOf('seeingenemyactiveovershield')).toBe('enemy')
    expect(chatterFamilyOf('enemyshieldspopped')).toBe('shields')
    expect(chatterFamilyOf('shieldsdepleted')).toBe('shields')
    expect(chatterFamilyOf('lamentsquaddeathheadshot')).toBe('squadDown')
    expect(chatterFamilyOf('praisesquadkill')).toBe('praise')
    expect(chatterFamilyOf('calloutovershield')).toBe('other')
    expect(chatterFamilyOf('landhard')).toBe('other')
  })
})

describe('buildChatterLines', () => {
  const src = [
    { t: 10, player: '1', sound: '0000000a', name: 'seeingenemynearby' },
    { t: 20, player: '2', sound: '0000000b', name: 'shieldsdepleted' },
    { t: 30, player: '1', sound: '0000000a', name: 'seeingenemybelow' },
    { t: 40, sound: '0000000a', name: 'seeingenemynearby' }, // sans joueur : un bot, ou une unité sans piste
    { t: 50, player: '1', sound: '0000000a' }, // sans nom : le décodeur ne connaît pas ce build
    { t: 60, player: '1', sound: '00000099', name: 'landhard' }, // un cri : absent de la table
    { t: 70, player: '3', sound: '0000000c', name: 'praisesquadkill' },
  ]

  it('ne garde que les répliques nommées, parlées et portées par un joueur', () => {
    const lines = buildChatterLines(src, TABLE, 'fr')
    expect(lines.map((l) => [l.frame, l.xuid, l.family])).toEqual([
      [10, '1', 'enemy'],
      [20, '2', 'shields'],
      [30, '1', 'enemy'],
      [70, '3', 'praise'],
    ])
  })

  it('clé le texte par le son', () => {
    const lines = buildChatterLines(src, TABLE, 'fr')
    expect(lines[0]).toMatchObject({ text: 'Ennemi aperçu !', sound: '0000000a' })
    expect(lines[1]).toMatchObject({ text: 'Boucliers à zéro !' })
  })

  it("lit le texte et la voix dans la langue de l'interface, l'anglais ailleurs", () => {
    const fr = buildChatterLines(src, TABLE, 'fr')
    expect(fr[1].voice).toBe('repliques/fr/0000000b')
    const en = buildChatterLines(src, TABLE, 'en')
    expect(en[1]).toMatchObject({ text: 'Shields down.', voice: 'repliques/en/0000000b' })
  })

  it("n'annonce pas de voix que la langue du texte n'a pas", () => {
    const en = buildChatterLines(src, TABLE, 'en')
    expect(en[0]).toMatchObject({ text: 'Enemy there.', voice: null }) // la voix versée est française, le texte est anglais
    const fr = buildChatterLines(src, TABLE, 'fr')
    const english = fr.find((l) => l.sound === '0000000c')
    expect(english).toMatchObject({ text: 'Only English.', voice: null })
  })
})
