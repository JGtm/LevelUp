/// <reference types="node" />
/**
 * soundOwners.guard.test.ts — TOUT PRODUCTEUR DE SONS DÉCLARE À QUI EST SON SON, ou qu'il n'est à
 * personne. Un producteur neuf s'ajoute à la table ci-dessous ; sans quoi ses sons ignoreraient
 * « Seul » et « Masquer » sans que rien ne le dise. Le compilateur tient l'autre moitié :
 * `soundEvent` exige un propriétaire.
 */
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { describe, expect, it } from 'vitest'

type Proprietaire = 'joueur' | 'personne'

const PRODUCTEURS: Readonly<Record<string, Proprietaire>> = {
  soundEvent: 'joueur', // les sons bâtis dans `buildSoundTimeline` : tirs, éliminations, véhicules, équipements, grappin
  abilityImpulseSoundEvents: 'joueur',
  bombArmingSoundEvents: 'personne',
  carriedEndSoundEvents: 'joueur',
  carriedUseSoundEvents: 'joueur',
  equipmentChangeSoundEvents: 'joueur',
  fireBurstSoundEvents: 'joueur',
  grenadeSoundEvents: 'joueur',
  knockbackSoundEvents: 'joueur',
  objectiveSoundEvents: 'joueur',
  padSpawnSoundEvents: 'personne',
  riftPoseSoundEvents: 'joueur',
  roundOverSoundEvents: 'personne',
  skullSoundEvents: 'joueur',
  translocationSoundEvents: 'joueur',
  weaponChangeSoundEvents: 'joueur',
  zoneSoundEvents: 'personne',
}

const FICHIERS: Readonly<Record<string, string>> = {
  abilityImpulseSoundEvents: 'abilityImpulseSound.ts',
  bombArmingSoundEvents: '../model/bombCountdown.ts',
  carriedEndSoundEvents: 'carriedUseSound.ts',
  carriedUseSoundEvents: 'carriedUseSound.ts',
  equipmentChangeSoundEvents: 'equipmentChangeSound.ts',
  fireBurstSoundEvents: 'fireBurstSound.ts',
  grenadeSoundEvents: 'grenadeSound.ts',
  knockbackSoundEvents: 'knockbackSound.ts',
  objectiveSoundEvents: 'objectiveSound.ts',
  padSpawnSoundEvents: 'padSpawnSound.ts',
  riftPoseSoundEvents: 'riftPoseSound.ts',
  roundOverSoundEvents: 'roundOverSound.ts',
  skullSoundEvents: 'skullSound.ts',
  translocationSoundEvents: 'translocationSound.ts',
  weaponChangeSoundEvents: 'weaponChangeSound.ts',
  zoneSoundEvents: 'zoneSound.ts',
}

const lire = (f: string) => readFileSync(join(__dirname, f), 'utf8')
const sansCommentaires = (s: string) => s.replace(/\/\*[\s\S]*?\*\//g, '').replace(/\/\/.*$/gm, '')

describe('garde-rail — propriétaire des sons', () => {
  it('buildSoundTimeline n’appelle que des producteurs déclarés', () => {
    const src = sansCommentaires(lire('replaySound.ts'))
    const corps = src.slice(src.indexOf('export function buildSoundTimeline'))
    const appeles = new Set(corps.match(/\b\w*(?:SoundEvents|soundEvent)\b(?=\()/g))
    expect([...appeles].sort()).toEqual(Object.keys(PRODUCTEURS).sort())
  })

  it.each(Object.entries(FICHIERS))('%s déclare ce que sa table annonce', (nom, fichier) => {
    const src = sansCommentaires(lire(fichier))
    if (PRODUCTEURS[nom] === 'personne') {
      expect(src).toContain('NO_OWNER')
      expect(src).not.toContain('soundOwnersOf')
    } else {
      expect(src).toContain('soundOwnersOf')
    }
  })

  it('aucun événement sonore n’entre dans la piste sans passer par soundEvent ou un propriétaire écrit', () => {
    for (const fichier of new Set([...Object.values(FICHIERS), 'replaySound.ts'])) {
      const litteraux = sansCommentaires(lire(fichier)).match(/push\(\{\s*ms\b[^}]*\}/g) ?? []
      for (const l of litteraux) expect(`${fichier}: ${l}`).toContain('owners')
    }
  })
})
