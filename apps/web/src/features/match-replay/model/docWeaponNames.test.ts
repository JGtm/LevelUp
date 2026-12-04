import { describe, expect, it } from 'vitest'

import type { KillEvent } from '@/features/match-view/_momentum'

import { testReplayDoc } from '../test/testDoc'
import { docWeaponNamesByKey, localizeKillWeapons } from './docWeaponNames'

const doc = testReplayDoc({
  weaponLabels: {
    '0x0D20C469': { en: 'Skewer', fr: 'Empaleur', key: 'hinf_skewer' },
    '0x0D20C46942C9679F': { en: 'Skewer', fr: 'Empaleur', key: 'hinf_skewer' },
    '0xAAAA': { en: 'Needler', fr: 'Needler' },
  },
} as never)

const kill = (weaponKey: string, weaponLabel: string): KillEvent =>
  ({ tMs: 1, xuid: 'a', teamID: 0, weaponKey, weaponLabel, weaponImageUrl: '', weaponTinted: false }) as unknown as KillEvent

describe('docWeaponNamesByKey', () => {
  it('nomme chaque clé du registre dans la langue du lecteur, par les familles du document', () => {
    expect(docWeaponNamesByKey(doc, 'fr').get('hinf_skewer')).toBe('Empaleur')
    expect(docWeaponNamesByKey(doc, 'en').get('hinf_skewer')).toBe('Skewer')
  })

  it('ignore une famille sans clé de registre', () => {
    expect(docWeaponNamesByKey(doc, 'fr').size).toBe(1)
  })
})

describe('localizeKillWeapons', () => {
  it('remplace le nom propre du serveur par celui de la langue du lecteur', () => {
    const [k] = localizeKillWeapons([kill('hinf_skewer', 'Skewer')], docWeaponNamesByKey(doc, 'fr'))
    expect(k.weaponLabel).toBe('Empaleur')
  })

  it('laisse un frag dont la clé est inconnue du document, ou vide, tel quel', () => {
    const kills = [kill('hinf_autre', 'Autre'), kill('', '')]
    const out = localizeKillWeapons(kills, docWeaponNamesByKey(doc, 'fr'))
    expect(out.map((k) => k.weaponLabel)).toEqual(['Autre', ''])
    expect(out[0]).toBe(kills[0])
  })
})
