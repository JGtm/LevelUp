/**
 * ReplayFragMarks.test.tsx — LES PICTOGRAMMES DE TIR À LA TÊTE ET DE FRAG PARFAIT d'une ligne d'élimination : une
 * icône par marque vraie, nommée dans les deux langues, JUSTE APRÈS l'icône de l'arme et à son encre ; aucune icône sans
 * marque ; la dernière colonne reste celle des médailles.
 */
import { render } from '@testing-library/react'
import { describe, expect, it } from 'vitest'

import { shownFragMarks } from '../model/eliminationMarks'
import type { MedalEvent, ReplayKill } from '../model/killFeedLogic'
import { FeedMedals } from './ReplayFeedMedals'
import { FragMarkIcons, HEADSHOT_ICON_STEM, PERFECT_ICON_STEM } from './ReplayFragMarks'
import { KillWeapon } from './ReplayKillLineParts'

const medal = (name: string): MedalEvent => ({ tMs: 0, xuid: 'a', gamertag: 'Alpha', name, label: name, description: '', imageUrl: '' })

const marksOf = (container: HTMLElement) => [...container.querySelectorAll('[data-frag-mark]')].map((e) => e.getAttribute('data-frag-mark'))

const KILL = { weaponImageUrl: '/br75.png', weaponTinted: true, weaponLabel: 'BR75' } as ReplayKill

describe('shownFragMarks — quelles marques une ligne dessine', () => {
  it('le tir à la tête puis le frag parfait', () => {
    expect(shownFragMarks({ headshot: true, perfect: true }, [])).toEqual(['headshot', 'perfect'])
  })

  it('sans marque vraie, rien : un inconnu ne se lit jamais comme un faux', () => {
    expect(shownFragMarks(undefined, [])).toEqual([])
    expect(shownFragMarks({}, [])).toEqual([])
  })

  it('la médaille « Parfait » de la ligne dit déjà le frag parfait : pas de seconde marque', () => {
    expect(shownFragMarks({ headshot: true, perfect: true }, [medal('Perfect')])).toEqual(['headshot'])
  })
})

describe('FragMarkIcons', () => {
  it('une icône par marque, dans l’ordre reçu, à l’encre donnée', () => {
    const { container } = render(<FragMarkIcons marks={['headshot', 'perfect']} color="var(--c)" locale="fr" />)
    expect(marksOf(container)).toEqual([HEADSHOT_ICON_STEM, PERFECT_ICON_STEM])
    for (const icon of container.querySelectorAll<HTMLElement>('[data-frag-mark] [role="img"]')) {
      expect(icon.style.color).toBe('var(--c)')
    }
  })

  it('les infobulles sont dites dans la langue de la page', () => {
    const titles = (c: HTMLElement) => [...c.querySelectorAll('[data-frag-mark]')].map((e) => e.getAttribute('title'))
    const fr = render(<FragMarkIcons marks={['headshot', 'perfect']} color="red" locale="fr" />)
    expect(titles(fr.container)).toEqual(['Tir à la tête', 'Frag parfait'])
    fr.unmount()
    const en = render(<FragMarkIcons marks={['headshot', 'perfect']} color="red" locale="en" />)
    expect(titles(en.container)).toEqual(['Headshot', 'Perfect kill'])
  })

  it('sans marque, aucune icône : ni zéro ni texte de remplacement', () => {
    const { container } = render(<FragMarkIcons marks={[]} color="red" locale="fr" />)
    expect(container.textContent).toBe('')
    expect(marksOf(container)).toEqual([])
  })
})

describe('KillWeapon — les marques suivent l’icône de l’arme', () => {
  it('l’icône de l’arme d’abord, puis les marques, dans la même colonne et à la même encre', () => {
    const { container } = render(<KillWeapon kill={KILL} color="var(--team)" locale="fr" marks={['headshot']} />)
    const colonne = container.querySelector('[data-feed-col="arme"]') as HTMLElement
    const [arme, marque] = [...colonne.children] as HTMLElement[]
    expect(arme.querySelector('[role="img"]')?.getAttribute('aria-label')).toBe('BR75')
    expect(marque.getAttribute('data-frag-mark')).toBe(HEADSHOT_ICON_STEM)
    expect((arme.querySelector('[role="img"]') as HTMLElement).style.color).toBe('var(--team)')
    expect((marque.querySelector('[role="img"]') as HTMLElement).style.color).toBe('var(--team)')
  })

  it('sans marque : l’icône de l’arme seule', () => {
    const { container } = render(<KillWeapon kill={KILL} color="red" locale="fr" />)
    expect(marksOf(container)).toEqual([])
    expect(container.querySelector('[data-feed-col="arme"]')?.children).toHaveLength(1)
  })
})

describe('FeedMedals — la dernière colonne ne porte plus les marques', () => {
  it('médailles seules', () => {
    const { container } = render(<FeedMedals medals={[medal('Double Kill')]} locale="fr" />)
    expect(marksOf(container)).toEqual([])
  })
})
