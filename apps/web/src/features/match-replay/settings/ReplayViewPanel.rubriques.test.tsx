/**
 * ReplayViewPanel.rubriques.test.tsx — LES RUBRIQUES CARTE, OBJETS, RÉPLIQUES ET SON du panneau des réglages, sur les vrais
 * réglages : le contenu de chacune selon ce que le match propose, et les lignes GRISÉES qui restent à leur place avec leur
 * raison (rien n'est masqué), la règle des réglages enfants comprise. La structure, la rubrique Joueurs, la recherche et le
 * pied sont dans `ReplayViewPanel.test.tsx`.
 */
import { fireEvent, screen, within } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import { CHILD_CLASS } from '@/components/settings-panel/settingRowStyle'

import { REPLAY_TEXT } from '../i18n/i18n'
import { makeReplayRelief, THREE_FLOORS } from '../test/reliefFixtures'
import { CHATTER_FILM, FULL_FILM, SLAYER_FILM } from '../test/settingsContextFixtures'
import { makeSound } from '../test/soundFixtures'
import { renderOpenPanel } from './replayViewPanelHarness'
import { RUBRIC_IDS, SETTING_DEFS } from './settingsTable'

const tab = (name: string | RegExp) => screen.getByRole('tab', { name })
const sw = (name: string | RegExp) => screen.getByRole('switch', { name })
const radio = (name: string) => screen.getByRole('radio', { name })
/** La ligne d'un réglage : celle qui porte la phrase de son infobulle et, grisée, `aria-disabled`. */
const rowOf = (el: HTMLElement) => el.closest('[data-setting]') as HTMLElement

beforeEach(() => window.localStorage.clear())

describe('la rubrique Carte', () => {
  const relief = (over = {}) =>
    makeReplayRelief({
      options: ['plan', 'rendu', 'relief'], selected: 'plan', meshPercent: 46,
      floor: { state: { state: 'ready', chips: THREE_FLOORS, min: 0, max: 4.4 }, cut: null, selectAll: vi.fn(), selectRank: vi.fn(), setHeight: vi.fn(), follow: { available: false, on: false, onToggle: vi.fn() } },
      ...over,
    })
  const open = (o = {}) => {
    const view = renderOpenPanel({ relief: relief(), orientation: { retained: null, setTurns: vi.fn(), available: true }, ...o })
    fireEvent.click(tab(/Carte/))
    return view
  }
  const slider = () => screen.getByRole('slider', { name: 'Hauteur de la coupe' })

  it('range les lignes : fond, étage, orientation, zones, fil posé sur le plan, barre de score, chaleur', () => {
    open()
    const names = within(screen.getByRole('tabpanel')).getAllByRole('switch').map((s) => s.getAttribute('aria-label'))
    expect(names).toEqual(['Tout activer ou désactiver : Carte', 'Étage de la fiche ouverte', 'Zones nommées', 'Fil posé sur le plan', 'Barre de score', 'Carte de chaleur'])
    expect(screen.getAllByRole('radiogroup').map((g) => g.getAttribute('aria-label'))).toEqual(['Fond', 'Étage', 'Orientation', 'Mesure', 'Durée'])
  })

  it('propose Plan, Rendu, Relief dans cet ordre, le fond retenu pressé, l’infobulle du Relief dit le maillage', () => {
    open()
    const fond = screen.getByRole('radiogroup', { name: 'Fond' })
    expect(within(fond).getAllByRole('radio').map((r) => r.textContent)).toEqual(['Plan', 'Rendu', 'Relief'])
    expect(radio('Plan')).toHaveAttribute('aria-checked', 'true')
    expect(radio('Relief').title).toContain('46 % tiré du maillage')
  })

  it('un clic sur un fond le retient dans la clé globale partagée avec la Tactique', () => {
    open()
    fireEvent.click(radio('Relief'))
    expect(window.localStorage.getItem('replay-background-style')).toBe('relief')
  })

  it('sans choix de fond : la ligne reste là, grisée, avec sa raison', () => {
    open({ relief: relief({ options: [] }) })
    const fond = screen.getByRole('radiogroup', { name: 'Fond' })
    expect(rowOf(fond)).toHaveAttribute('aria-disabled', 'true')
    expect(rowOf(fond)).toHaveAttribute('title', 'Cette carte n’offre pas de fond à choisir.')
  })

  it('« Traits du relief » et « Plan des murs » ne sont plus des réglages, quel que soit le fond', () => {
    for (const style of ['plan', 'rendu', 'relief'] as const) {
      const { unmount } = open({ relief: relief({ selected: style }) })
      expect(screen.queryByRole('switch', { name: 'Traits du relief' })).toBeNull()
      expect(screen.queryByRole('switch', { name: 'Plan des murs' })).toBeNull()
      unmount()
    }
  })

  it('l’étage : Tout puis un rang par étage, et le curseur « Hauteur » toujours visible, grisé tant qu’aucune coupe n’est active', () => {
    const r = relief()
    open({ relief: r })
    const etage = screen.getByRole('radiogroup', { name: 'Étage' })
    expect(within(etage).getAllByRole('radio').map((x) => x.textContent)).toEqual(['Tout', 'Bas', 'Étage 1', 'Étage 2'])
    expect(radio('Tout')).toHaveAttribute('aria-checked', 'true')
    expect(slider()).toBeDisabled()
    expect(slider().closest('label')).toHaveAttribute('title', 'Choisissez un étage pour régler la hauteur.')
    fireEvent.click(radio('Étage 1'))
    expect(r.floor.selectRank).toHaveBeenCalledWith(2.2)
  })

  it('une coupe active rend le curseur « Hauteur » utilisable, et il dit le rang le plus proche', () => {
    const r = relief({ floor: { ...relief().floor, cut: 2.2 } })
    open({ relief: r })
    expect(slider()).toBeEnabled()
    expect(slider()).toHaveAttribute('step', '0.25')
    expect(screen.getByText('Étage 1', { selector: 'output' })).toBeInTheDocument()
    fireEvent.change(slider(), { target: { value: '3' } })
    expect(r.floor.setHeight).toHaveBeenCalledWith(3)
    expect(radio('Étage 1')).toHaveAttribute('aria-checked', 'true')
  })

  it('quand la coupe suit la fiche ouverte, le curseur est grisé et le dit', () => {
    const r = relief({ floor: { ...relief().floor, cut: 2.2, follow: { available: true, on: true, onToggle: vi.fn() } } })
    open({ relief: r })
    expect(slider()).toBeDisabled()
    expect(slider().closest('label')).toHaveAttribute('title', 'L’étage suit la fiche ouverte : éteignez ce suivi pour régler la hauteur.')
  })

  it('carte sans maillage : toute la ligne d’étage reste là, grisée, avec sa raison, curseur compris', () => {
    open({ relief: relief({ floor: { ...relief().floor, state: { state: 'noMesh' } } }) })
    const etage = screen.getByRole('radiogroup', { name: 'Étage' })
    expect(rowOf(etage)).toHaveAttribute('aria-disabled', 'true')
    expect(rowOf(etage)).toHaveAttribute('title', 'Cette carte n’a pas de maillage de navigation.')
    expect(within(etage).getAllByRole('radio').map((x) => x.textContent)).toEqual(['Tout'])
    expect(slider()).toBeDisabled()
    expect(sw('Étage de la fiche ouverte')).toBeDisabled()
  })

  it('« Étage de la fiche ouverte » : grisé et expliqué sans fiche, actif avec une fiche, la note dit le rang suivi', () => {
    const off = relief()
    const { unmount } = open({ relief: off })
    expect(sw('Étage de la fiche ouverte')).toBeDisabled()
    expect(rowOf(sw('Étage de la fiche ouverte'))).toHaveAttribute('title', 'Ouvrez d’abord la fiche d’un joueur.')
    unmount()
    const on = relief({ floor: { ...relief().floor, cut: 2.2, follow: { available: true, on: true, onToggle: vi.fn() } } })
    open({ relief: on })
    expect(sw('Étage de la fiche ouverte')).toBeEnabled()
    expect(screen.getByText('Étage suivi : Étage 1')).toBeInTheDocument()
    fireEvent.click(sw('Étage de la fiche ouverte'))
    expect(on.floor.follow.onToggle).toHaveBeenCalledTimes(1)
  })

  it('l’orientation : Auto puis les quatre quarts de tour ; Auto efface le choix retenu', () => {
    const setTurns = vi.fn()
    open({ orientation: { retained: 1, setTurns, available: true } })
    const groupe = screen.getByRole('radiogroup', { name: 'Orientation' })
    expect(within(groupe).getAllByRole('radio').map((r) => r.textContent)).toEqual(['Auto', '0°', '90°', '180°', '270°'])
    expect(radio('90°')).toHaveAttribute('aria-checked', 'true')
    fireEvent.click(radio('Auto'))
    expect(setTurns).toHaveBeenLastCalledWith(null)
    fireEvent.click(radio('270°'))
    expect(setTurns).toHaveBeenLastCalledWith(3)
  })

  it('sans carte connue, l’orientation reste là, grisée', () => {
    open({ orientation: { retained: null, setTurns: vi.fn(), available: false } })
    const groupe = screen.getByRole('radiogroup', { name: 'Orientation' })
    expect(rowOf(groupe)).toHaveAttribute('aria-disabled', 'true')
    expect(rowOf(groupe)).toHaveAttribute('title', 'Cette carte ne se tourne pas.')
  })

  it('la carte de chaleur : Mesure et Durée restent sous elle, grisées tant qu’elle est éteinte ; pas d’« éliminations » sans mort localisable', () => {
    open({ heatKillsAvailable: false })
    const duree = screen.getByRole('radiogroup', { name: 'Durée' })
    expect(rowOf(duree)).toHaveAttribute('title', 'Allumez « Carte de chaleur » d’abord.')
    expect(within(duree).getAllByRole('radio')[0]).toBeDisabled()
    fireEvent.click(sw('Carte de chaleur'))
    expect(rowOf(duree)).not.toHaveAttribute('aria-disabled')
    const mesure = screen.getByRole('radiogroup', { name: 'Mesure' })
    expect(rowOf(mesure)).toHaveAttribute('title', 'Aucune mort localisée dans ce match.')
    expect(within(mesure).getAllByRole('radio').map((r) => r.textContent)).toEqual(['Présence'])
  })

  it('la mesure propose Présence et Éliminations quand une mort est localisable, et la choisit', () => {
    open()
    fireEvent.click(sw('Carte de chaleur'))
    expect(within(screen.getByRole('radiogroup', { name: 'Mesure' })).getAllByRole('radio').map((r) => r.textContent)).toEqual(['Présence', 'Éliminations'])
    fireEvent.click(radio('Éliminations'))
    expect(window.localStorage.getItem('replay-heatmap-mode')).toBe('kills')
  })

  it('« Fil posé sur le plan » est dans Carte : proposé là où le cadre le pose, sinon grisé avec « Disponible au Cinéma seulement. »', () => {
    const { unmount } = open({ planFeedAvailable: true })
    expect(sw('Fil posé sur le plan')).toHaveAttribute('aria-checked', 'true')
    unmount()
    open({ planFeedAvailable: false })
    expect(sw('Fil posé sur le plan')).toBeDisabled()
    expect(rowOf(sw('Fil posé sur le plan'))).toHaveAttribute('title', 'Disponible au Cinéma seulement.')
  })
})

describe('la rubrique Objets', () => {
  const open = (o = {}) => {
    const view = renderOpenPanel(o)
    fireEvent.click(tab(/Objets/))
    return view
  }

  it('les filles restent sous leur mère, grisées avec la mère à allumer quand elle est éteinte', () => {
    open()
    for (const fille of ['Armes spéciales seulement', 'Y compris les armes de départ', 'Objets lâchés']) expect(sw(fille)).toBeEnabled()
    expect(screen.queryByRole('switch', { name: 'Objets non identifiés' })).toBeNull()
    fireEvent.click(sw('Armes au sol'))
    fireEvent.click(sw('Équipements posés'))
    for (const fille of ['Armes spéciales seulement', 'Y compris les armes de départ']) {
      expect(sw(fille)).toBeDisabled()
      expect(rowOf(sw(fille))).toHaveAttribute('title', 'Allumez « Armes au sol » d’abord.')
    }
    expect(sw('Objets lâchés')).toBeDisabled()
    expect(rowOf(sw('Objets lâchés'))).toHaveAttribute('title', 'Allumez « Équipements posés » d’abord.')
  })

  it('« Drapeaux » est grisé quand « Objectifs du mode » est éteint, et se rallume avec lui', () => {
    open()
    fireEvent.click(sw('Objectifs du mode'))
    expect(sw('Drapeaux')).toBeDisabled()
    expect(rowOf(sw('Drapeaux'))).toHaveAttribute('title', 'Allumez « Objectifs du mode » d’abord.')
    fireEvent.click(sw('Objectifs du mode'))
    expect(sw('Drapeaux')).toBeEnabled()
    fireEvent.click(sw('Drapeaux'))
    expect(window.localStorage.getItem('replay-show-flag-carries')).toBe('false')
  })

  it('VIP, crâne et bombe absents du match restent sous les objectifs, grisés ; un film qui les porte les propose', () => {
    const { unmount } = open()
    expect(sw('VIP')).toBeDisabled()
    expect(rowOf(sw('VIP'))).toHaveAttribute('title', 'Ce match n’a pas de VIP.')
    expect(rowOf(sw('Porteur du crâne'))).toHaveAttribute('title', 'Ce match n’a pas de porteur de crâne.')
    expect(rowOf(sw('Bombe'))).toHaveAttribute('title', 'Ce match n’a pas de bombe.')
    unmount()
    open({ film: { ...FULL_FILM, vipCrown: true, skullCarrier: true, bombCarrier: true } })
    for (const nom of ['VIP', 'Porteur du crâne', 'Bombe']) expect(sw(nom)).toHaveAttribute('aria-checked', 'true')
  })

  it('un film sans pose dessinable ni socle : ni le calque ni ses filles ne se commandent, tous grisés avec leur raison', () => {
    open({ film: { ...FULL_FILM, placements: { drawable: false, dropped: true }, weaponPads: false } })
    for (const nom of ['Équipements posés', 'Objets lâchés', "Emplacements d'arme"]) expect(sw(nom)).toBeDisabled()
    expect(rowOf(sw('Équipements posés'))).toHaveAttribute('title', 'Ce match n’a pas d’équipement posé.')
    expect(rowOf(sw("Emplacements d'arme"))).toHaveAttribute('title', 'Ce match n’a pas d’emplacement d’arme.')
  })

  it('un Assassin a sa rubrique Objets, toute grisée, et son compte est absent', () => {
    renderOpenPanel({ film: SLAYER_FILM })
    expect(tab(/Objets/).textContent).toBe('Objets')
    fireEvent.click(tab(/Objets/))
    for (const s of within(screen.getByRole('tabpanel')).getAllByRole('switch')) expect(s).toBeDisabled()
    expect(rowOf(sw('Objectifs du mode'))).toHaveAttribute('title', 'Ce mode n’a pas d’objectif.')
  })
})

describe('la rubrique Répliques', () => {
  const open = (o = {}) => {
    const view = renderOpenPanel(o)
    fireEvent.click(tab(/Répliques/))
    return view
  }

  it('quatre interrupteurs : bulles, icône de voix, lignes dans le fil, voix ; ni choix de familles ni fréquence', () => {
    open({ film: CHATTER_FILM, sound: makeSound() })
    const names = within(screen.getByRole('tabpanel')).getAllByRole('switch').map((s) => s.getAttribute('aria-label'))
    expect(names).toEqual([
      'Tout activer ou désactiver : Répliques', 'Répliques en bulles', 'Icône de voix', 'Répliques dans le fil', 'Voix des répliques',
    ])
    expect(screen.queryByText('Quelles répliques')).toBeNull()
    expect(screen.queryByRole('radiogroup', { name: 'Fréquence' })).toBeNull()
    // La voix est une catégorie du son : le son d'essai ne la porte pas, elle se lit éteinte.
    expect(within(screen.getByRole('tabpanel')).getByText('3 sur 4')).toBeInTheDocument()
  })

  it('un film sans réplique : les quatre restent là, grisés avec leur raison', () => {
    open()
    for (const nom of ['Répliques en bulles', 'Icône de voix', 'Répliques dans le fil', 'Voix des répliques']) {
      expect(sw(nom)).toBeDisabled()
      expect(rowOf(sw(nom))).toHaveAttribute('title', 'Ce match n’a pas de répliques.')
    }
  })

  it('sans voix dans la langue, l’icône et la voix sont grisées ; les bulles et le fil restent actifs', () => {
    open({ film: { ...CHATTER_FILM, chatter: { lines: true, voice: false } }, sound: makeSound() })
    expect(sw('Répliques en bulles')).toBeEnabled()
    expect(sw('Répliques dans le fil')).toBeEnabled()
    expect(sw('Icône de voix')).toBeDisabled()
    expect(rowOf(sw('Voix des répliques'))).toHaveAttribute('title', 'Aucune réplique n’a de voix dans cette langue.')
  })

  it('chaque interrupteur écrit sa clé ; « Lignes dans le fil » est la même case que « Répliques » du fil', () => {
    open({ film: CHATTER_FILM, sound: makeSound() })
    fireEvent.click(sw('Répliques en bulles'))
    expect(window.localStorage.getItem('replay-show-chatter-bubbles')).toBe('false')
    fireEvent.click(sw('Répliques dans le fil'))
    expect(window.localStorage.getItem('replay-show-chatter-feed')).toBe('false')
  })
})

describe('la rubrique Son', () => {
  const open = (sound = makeSound()) => {
    const view = renderOpenPanel({ sound })
    fireEvent.click(tab(/Son/))
    return { view, sound }
  }

  it('sans piste sonore : la rubrique reste, ses commandes grisées avec leur raison', () => {
    renderOpenPanel()
    fireEvent.click(tab(/Son/))
    expect(sw('Son')).toBeDisabled()
    expect(rowOf(sw('Son'))).toHaveAttribute('title', 'Ce rejeu n’a pas de son.')
    expect(sw('Armes')).toBeDisabled()
  })

  it('l’interrupteur du son et les quatre catégories, au même état que la barre', () => {
    const { sound } = open()
    expect(sw('Son')).toHaveAttribute('aria-checked', 'false')
    fireEvent.click(sw('Son'))
    expect(sound.toggle).toHaveBeenCalledTimes(1)
    for (const c of ['Armes', 'Grenades', 'Mêlée', 'Équipements']) expect(sw(c)).toHaveAttribute('aria-checked', 'true')
    fireEvent.click(sw('Mêlée'))
    expect(sound.toggleCategory).toHaveBeenCalledWith('melee')
  })

  it('le volume n’est plus un réglage du panneau : il reste à la barre de lecture', () => {
    open()
    expect(screen.queryByRole('slider', { name: /Volume/ })).toBeNull()
  })

  it('le maître du son compte l’interrupteur du son et les quatre catégories', () => {
    open()
    expect(within(screen.getByRole('tabpanel')).getByText('4 sur 5')).toBeInTheDocument()
  })
})

describe('la barre de lecture fine', () => {
  it('n’est plus un réglage : ni ligne « Barre de lecture fine », ni section « Lecture » au pied du panneau', () => {
    renderOpenPanel()
    expect(screen.queryByRole('switch', { name: 'Barre de lecture fine' })).toBeNull()
    expect(screen.queryByText('Lecture')).toBeNull()
  })
})

describe('la règle unique des réglages enfants', () => {
  it('les onze enfants, et eux seuls, portent le même retrait, quelle que soit leur rubrique et leur forme', () => {
    const relief = makeReplayRelief({ options: ['plan', 'rendu', 'relief'] })
    renderOpenPanel({
      film: { ...FULL_FILM, vipCrown: true, skullCarrier: true, bombCarrier: true, chatter: { lines: true, voice: true } },
      relief,
      sound: makeSound(),
    })
    const enfants = new Set(SETTING_DEFS.filter((d) => d.parent !== undefined).map((d) => d.id))
    expect(enfants.size).toBe(11)
    const vus = new Set<string>()
    for (const rubrique of RUBRIC_IDS) {
      fireEvent.click(tab(new RegExp(`^${REPLAY_TEXT.fr.settings.rubrics[rubrique].label}`)))
      for (const def of SETTING_DEFS.filter((d) => d.rubric === rubrique)) {
        const ligne = document.querySelector<HTMLElement>(`[data-setting="${def.id}"]`)
        expect(ligne, def.id).not.toBeNull()
        expect(ligne?.className.split(' ').includes(CHILD_CLASS), `${def.id} (${enfants.has(def.id) ? 'enfant' : 'racine'})`).toBe(enfants.has(def.id))
        if (enfants.has(def.id)) vus.add(def.id)
      }
    }
    expect(vus.size).toBe(11)
  })

  it('un enfant garde la hauteur de ligne et le gabarit des autres : même rail, même segmenté, sur la largeur qui reste', () => {
    renderOpenPanel({ relief: makeReplayRelief({ options: ['plan', 'rendu', 'relief'] }) })
    const sansRetrait = (row: HTMLElement) => row.className.split(/\s+/).filter((c) => c !== '' && c !== CHILD_CLASS).join(' ')
    const row = (id: string) => document.querySelector<HTMLElement>(`[data-setting="${id}"]`) as HTMLElement
    const segmentOf = (id: string) => (row(id).querySelector('[role="radiogroup"]') as HTMLElement).className
    fireEvent.click(tab(/Carte/))
    fireEvent.click(sw('Carte de chaleur'))
    expect(segmentOf('heatMode')).toBe(segmentOf('bg'))
    expect(sansRetrait(row('heatMode'))).toBe(sansRetrait(row('bg')))
    fireEvent.click(tab(/Objets/))
    // Un interrupteur enfant (armes spéciales) et un interrupteur racine (véhicules) : même ligne, au retrait près.
    expect(sansRetrait(row('groundSpecial'))).toBe(sansRetrait(row('vehicles')))
  })
})
