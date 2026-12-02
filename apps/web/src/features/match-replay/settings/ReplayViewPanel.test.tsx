/**
 * ReplayViewPanel.test.tsx — LE PANNEAU DES RÉGLAGES en onglets verticaux, sur les vrais réglages : sa structure
 * (rôles, onglets, clavier, fermeture), la rubrique Joueurs, les réglages GRISÉS à leur place avec leur raison (rien n'est
 * masqué), la recherche, les interrupteurs maîtres et leur « N sur M », les épingles, la remise à zéro. Les autres
 * rubriques sont dans `ReplayViewPanel.rubriques.test.tsx`, les vues (préréglages, menu des vues, sauvegarde) dans
 * `ReplayViewPanel.views.test.tsx`.
 */
import { act, fireEvent, screen, within } from '@testing-library/react'
import { beforeEach, describe, expect, it } from 'vitest'

import { FULL_FILM, SLAYER_FILM } from '../test/settingsContextFixtures'
import { renderOpenPanel } from './replayViewPanelHarness'

const tab = (name: string | RegExp) => screen.getByRole('tab', { name })
const sw = (name: string | RegExp) => screen.getByRole('switch', { name })
const radio = (name: string) => screen.getByRole('radio', { name })
/** La ligne d'un réglage : celle qui porte la phrase de son infobulle et, grisée, `aria-disabled`. */
const rowOf = (el: HTMLElement) => el.closest('[data-setting]') as HTMLElement

beforeEach(() => window.localStorage.clear())

describe('la structure du panneau', () => {
  it('s’ouvre en dialogue avec cinq rubriques en onglets verticaux, la première retenue', () => {
    renderOpenPanel()
    expect(screen.getByRole('dialog', { name: 'Réglages du rejeu' })).toBeInTheDocument()
    const tablist = screen.getByRole('tablist')
    expect(tablist).toHaveAttribute('aria-orientation', 'vertical')
    expect(within(tablist).getAllByRole('tab').map((t) => t.textContent)).toEqual([
      'Joueurs5 sur 8', 'Carte2 sur 3', 'Objets7 sur 9', 'Répliques', 'Son',
    ])
    expect(tab(/Joueurs/)).toHaveAttribute('aria-selected', 'true')
    expect(screen.getAllByRole('tabpanel')).toHaveLength(1)
  })

  it('les cinq rubriques sont toujours là, même sans son ni répliques : rien n’est masqué', () => {
    renderOpenPanel({ film: SLAYER_FILM })
    expect(screen.getAllByRole('tab').map((t) => t.textContent?.replace(/\d+ sur \d+/, ''))).toEqual(['Joueurs', 'Carte', 'Objets', 'Répliques', 'Son'])
  })

  it('une rubrique à la fois : choisir Carte montre ses lignes et cache celles de Joueurs', () => {
    renderOpenPanel()
    expect(screen.getByRole('switch', { name: 'Visée' })).toBeInTheDocument()
    fireEvent.click(tab(/Carte/))
    expect(tab(/Carte/)).toHaveAttribute('aria-selected', 'true')
    expect(screen.queryByRole('switch', { name: 'Visée' })).toBeNull()
    expect(sw('Zones nommées')).toBeInTheDocument()
  })

  it('les flèches changent de rubrique et lui rendent le focus, Début et Fin vont aux bouts, le tour se referme', () => {
    renderOpenPanel()
    tab(/Joueurs/).focus()
    fireEvent.keyDown(tab(/Joueurs/), { key: 'ArrowDown' })
    expect(tab(/Carte/)).toHaveAttribute('aria-selected', 'true')
    expect(tab(/Carte/)).toHaveFocus()
    fireEvent.keyDown(tab(/Carte/), { key: 'End' })
    expect(tab(/Son/)).toHaveAttribute('aria-selected', 'true')
    fireEvent.keyDown(tab(/Son/), { key: 'ArrowDown' })
    expect(tab(/Joueurs/)).toHaveAttribute('aria-selected', 'true')
    fireEvent.keyDown(tab(/Joueurs/), { key: 'ArrowUp' })
    expect(tab(/Son/)).toHaveAttribute('aria-selected', 'true')
    fireEvent.keyDown(tab(/Son/), { key: 'Home' })
    expect(tab(/Joueurs/)).toHaveAttribute('aria-selected', 'true')
  })

  it('seul l’onglet retenu se tabule, les autres s’atteignent aux flèches', () => {
    renderOpenPanel()
    expect(tab(/Joueurs/)).toHaveAttribute('tabindex', '0')
    expect(tab(/Carte/)).toHaveAttribute('tabindex', '-1')
  })

  it('retient la dernière rubrique ouverte pour la prochaine ouverture', () => {
    const view = renderOpenPanel()
    fireEvent.click(tab(/Objets/))
    view.unmount()
    renderOpenPanel()
    expect(tab(/Objets/)).toHaveAttribute('aria-selected', 'true')
  })

  it('la croix et Échap ferment ; un clic dehors ne ferme PAS le panneau, un clic dedans non plus', () => {
    renderOpenPanel()
    fireEvent.click(sw('Visée'))
    expect(screen.getByRole('dialog', { name: 'Réglages du rejeu' })).toBeInTheDocument()
    fireEvent.pointerDown(document.body)
    fireEvent.mouseDown(document.body)
    expect(screen.getByRole('dialog')).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'Fermer les réglages' }))
    expect(screen.queryByRole('dialog')).toBeNull()
    fireEvent.click(screen.getByRole('button', { name: /^Réglages/ }))
    fireEvent.keyDown(window, { key: 'Escape' })
    expect(screen.queryByRole('dialog')).toBeNull()
  })

  it('le focus entre au panneau à l’ouverture, et revient au bouton à la fermeture', () => {
    renderOpenPanel()
    expect(screen.getByRole('dialog', { name: 'Réglages du rejeu' })).toHaveFocus()
    fireEvent.keyDown(window, { key: 'Escape' })
    expect(screen.getByRole('button', { name: /^Réglages/ })).toHaveFocus()
  })

  it('déclare la couche d’Échap pour que le Cinéma ne parte pas avant le panneau', () => {
    renderOpenPanel()
    expect(screen.getByRole('dialog', { name: 'Réglages du rejeu' })).toHaveAttribute('data-replay-escape-layer')
  })

  it('le pied est une rangée à part : il ne se trouve jamais dans le corps qui défile, donc jamais sur le contenu', () => {
    renderOpenPanel()
    const pied = screen.getByRole('button', { name: 'Réinitialiser' })
    expect(pied.closest('.overflow-y-auto')).toBeNull()
    expect(screen.getByRole('tabpanel').closest('.overflow-y-auto')).not.toBeNull()
    expect(screen.getByRole('dialog').className).not.toContain('overflow-y-auto')
  })

  it('le pied ne porte que « Réinitialiser » : ni « Enregistrer comme ma vue », ni section « Mes vues » parmi les réglages', () => {
    renderOpenPanel()
    expect(screen.getByRole('button', { name: 'Réinitialiser' })).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /Enregistrer comme ma vue/ })).toBeNull()
    expect(screen.queryByText(/modifié/)).toBeNull()
    expect(screen.queryByRole('slider', { name: /Volume/ })).toBeNull()
  })
})

describe('un réglage grisé reste à sa place et dit pourquoi', () => {
  it('la ligne est atteignable au clavier, annoncée désactivée, et porte la phrase de sa raison', () => {
    renderOpenPanel({ film: SLAYER_FILM })
    const ligne = rowOf(sw('Morts'))
    expect(ligne).toHaveAttribute('aria-disabled', 'true')
    expect(ligne).toHaveAttribute('tabindex', '0')
    expect(ligne).toHaveAttribute('title', 'Ce match ne porte pas les vies des joueurs.')
    expect(sw('Morts')).toBeDisabled()
  })

  it('une ligne disponible porte son infobulle d’une phrase, et n’est pas désactivée', () => {
    renderOpenPanel()
    const ligne = rowOf(sw('Visée'))
    expect(ligne).toHaveAttribute('title', 'Le cône de regard de chaque joueur.')
    expect(ligne).not.toHaveAttribute('aria-disabled')
    expect(ligne).not.toHaveAttribute('tabindex')
  })

  it('un clic sur une ligne grisée n’écrit rien', () => {
    renderOpenPanel({ film: SLAYER_FILM })
    fireEvent.click(screen.getByText('Morts'))
    fireEvent.click(sw('Morts'))
    expect(window.localStorage.getItem('replay-show-deaths')).toBeNull()
  })
})

describe('la rubrique Joueurs', () => {
  it('range les lignes dans l’ordre : regard, traînée, couleur, effets, puis le sous-titre Vies', () => {
    renderOpenPanel()
    const panel = screen.getByRole('tabpanel')
    const names = within(panel).getAllByRole('switch').map((s) => s.getAttribute('aria-label'))
    expect(names).toEqual([
      'Tout activer ou désactiver : Joueurs', 'Visée', 'Traînée', 'Effets de tirs', 'Effets de mort',
      'Apparitions', 'Morts', 'Tueurs', 'Probabilité de réapparition',
    ])
    expect(within(panel).getByText('Vies')).toBeInTheDocument()
    expect(within(panel).getByRole('radiogroup', { name: 'Couleur des points' })).toBeInTheDocument()
  })

  it('« qui » et « quand » restent là, grisés tant qu’aucune trace n’est allumée, « point de vue » sous leur nom neuf', () => {
    renderOpenPanel()
    const qui = screen.getByRole('radiogroup', { name: 'Qui' })
    expect(rowOf(qui)).toHaveAttribute('aria-disabled', 'true')
    expect(rowOf(qui)).toHaveAttribute('title', 'Allumez les apparitions, les morts ou les tueurs d’abord.')
    for (const r of within(qui).getAllByRole('radio')) expect(r).toBeDisabled()
    fireEvent.click(sw('Morts'))
    expect(rowOf(qui)).not.toHaveAttribute('aria-disabled')
    expect(within(qui).getAllByRole('radio').map((r) => r.textContent)).toEqual(['Tous', 'Mon équipe', 'Point de vue'])
    expect(screen.getByRole('radiogroup', { name: 'Quand' })).toBeInTheDocument()
  })

  it('« point de vue » n’est proposé que s’il y a un joueur suivi dans ce match', () => {
    renderOpenPanel({ film: { ...FULL_FILM, lives: { ...FULL_FILM.lives, followedKnown: false } } })
    fireEvent.click(sw('Morts'))
    expect(within(screen.getByRole('radiogroup', { name: 'Qui' })).getAllByRole('radio').map((r) => r.textContent)).toEqual(['Tous', 'Mon équipe'])
  })

  it('le dessin de la probabilité suit son interrupteur : grisé, expliqué, quand il est éteint', () => {
    renderOpenPanel()
    const dessin = screen.getByRole('radiogroup', { name: 'Dessin' })
    expect(within(dessin).getAllByRole('radio').map((r) => r.textContent)).toEqual(['Teintes et points', 'Teintes', 'Points'])
    expect(radio('Teintes et points')).toHaveAttribute('aria-checked', 'true')
    fireEvent.click(radio('Points'))
    expect(radio('Points')).toHaveAttribute('aria-checked', 'true')
    fireEvent.click(sw('Probabilité de réapparition'))
    expect(rowOf(dessin)).toHaveAttribute('aria-disabled', 'true')
    expect(rowOf(dessin)).toHaveAttribute('title', 'Allumez « Probabilité de réapparition » d’abord.')
    expect(radio('Points')).toBeDisabled()
  })

  it('un interrupteur écrit son réglage, qui garde sa clé d’avant', () => {
    renderOpenPanel()
    expect(sw('Visée')).toHaveAttribute('aria-checked', 'true')
    fireEvent.click(sw('Visée'))
    expect(sw('Visée')).toHaveAttribute('aria-checked', 'false')
    expect(window.localStorage.getItem('replay-show-aim')).toBe('false')
    fireEvent.click(sw('Morts'))
    expect(window.localStorage.getItem('replay-show-deaths')).toBe('true')
  })

  it('cliquer le libellé bascule aussi', () => {
    renderOpenPanel()
    fireEvent.click(screen.getByText('Traînée'))
    expect(sw('Traînée')).toHaveAttribute('aria-checked', 'false')
  })

  it('sur un Assassin : les vies et la probabilité restent là, grisées avec leur raison ; le compte ne les compte pas', () => {
    renderOpenPanel({ film: SLAYER_FILM })
    const names = within(screen.getByRole('tabpanel')).getAllByRole('switch').map((s) => s.getAttribute('aria-label'))
    expect(names).toContain('Probabilité de réapparition')
    expect(names).toContain('Tueurs')
    expect(sw('Probabilité de réapparition')).toBeDisabled()
    expect(screen.getByText('Vies')).toBeInTheDocument()
    expect(within(screen.getByRole('tabpanel')).getByText('4 sur 4')).toBeInTheDocument()
  })

  it('la probabilité refusée dit son motif en infobulle de sa ligne grisée, jamais dans un bloc à la place', () => {
    renderOpenPanel({ film: { ...FULL_FILM, respawnForecast: false, respawnForecastRefusal: 'Cette carte n’a pas de zones nommées.' } })
    expect(sw('Probabilité de réapparition')).toBeDisabled()
    expect(rowOf(sw('Probabilité de réapparition'))).toHaveAttribute('title', 'Cette carte n’a pas de zones nommées.')
    expect(screen.queryByText('Cette carte n’a pas de zones nommées.')).toBeNull()
  })
})

describe('l’interrupteur maître d’une rubrique', () => {
  const master = () => sw('Tout activer ou désactiver : Joueurs')

  it('dit tout, une partie ou rien, et le compte « N sur M » suit', () => {
    renderOpenPanel()
    expect(master()).toHaveAttribute('aria-checked', 'mixed')
    expect(within(screen.getByRole('tabpanel')).getByText('5 sur 8')).toBeInTheDocument()
    fireEvent.click(master())
    expect(master()).toHaveAttribute('aria-checked', 'true')
    expect(within(screen.getByRole('tabpanel')).getByText('8 sur 8')).toBeInTheDocument()
    fireEvent.click(master())
    expect(master()).toHaveAttribute('aria-checked', 'false')
    expect(within(screen.getByRole('tabpanel')).getByText('0 sur 8')).toBeInTheDocument()
    expect(sw('Visée')).toHaveAttribute('aria-checked', 'false')
  })

  it('n’écrit que ce que le match propose : sur un Assassin, il ne touche pas aux objets', () => {
    window.localStorage.setItem('replay-show-vehicles', 'false')
    renderOpenPanel({ film: SLAYER_FILM })
    fireEvent.click(master())
    expect(window.localStorage.getItem('replay-show-vehicles')).toBe('false')
    // Tout était allumé : le maître éteint les quatre interrupteurs que ce match propose, et rien d'autre.
    expect(sw('Visée')).toHaveAttribute('aria-checked', 'false')
    expect(window.localStorage.getItem('replay-show-zones')).toBeNull()
    expect(window.localStorage.getItem('replay-show-weapon-pads')).toBeNull()
  })
})

describe('la recherche', () => {
  const search = (value: string) => fireEvent.change(screen.getByRole('searchbox', { name: 'Chercher un réglage' }), { target: { value } })

  it('filtre les réglages par leur nom à travers toutes les rubriques, chacun sous son chemin', () => {
    renderOpenPanel()
    search('chaleur')
    expect(screen.queryByRole('tablist')).toBeNull()
    expect(screen.getByText('3 réglages')).toBeInTheDocument()
    expect(sw('Carte de chaleur')).toBeInTheDocument()
    expect(screen.getByRole('radiogroup', { name: 'Mesure' })).toBeInTheDocument()
    expect(screen.getByRole('radiogroup', { name: 'Durée' })).toBeInTheDocument()
    // La recherche surligne ce qu'elle trouve dans le libellé.
    expect(screen.getByText('chaleur', { selector: 'mark' })).toBeInTheDocument()
    expect(screen.getByText('Carte', { selector: 'div' })).toBeInTheDocument()
  })

  it('donne le chemin « rubrique · sous-titre » : « vies » trouve les sept réglages des vies sous Joueurs · Vies', () => {
    renderOpenPanel()
    search('vies')
    expect(screen.getByText('Joueurs · Vies')).toBeInTheDocument()
    expect(screen.getByText('7 réglages')).toBeInTheDocument()
  })

  it('ignore les accents et la casse, et trouve un réglage d’une autre rubrique', () => {
    renderOpenPanel()
    search('MELEE')
    expect(screen.getByText('Son · Catégories')).toBeInTheDocument()
    expect(screen.getByRole('switch', { name: 'Mêlée' })).toBeInTheDocument()
  })

  it('une réponse est la ligne du réglage : même commande, même disponibilité grisée avec sa raison', () => {
    renderOpenPanel({ film: SLAYER_FILM })
    search('Zones')
    expect(sw('Zones nommées')).toBeDisabled()
    expect(rowOf(sw('Zones nommées'))).toHaveAttribute('title', 'Cette carte n’a pas de zones nommées.')
    search('Visée')
    fireEvent.click(sw('Visée'))
    expect(window.localStorage.getItem('replay-show-aim')).toBe('false')
  })

  it('sans réponse, une phrase le dit ; vider le champ rend les rubriques', () => {
    renderOpenPanel()
    search('zzzz')
    expect(screen.getByText('Aucun réglage ne porte ce nom.')).toBeInTheDocument()
    search('')
    expect(screen.getByRole('tablist')).toBeInTheDocument()
  })
})

describe('l’accès rapide : épingler depuis une ligne', () => {
  it('les épingles d’usine sont posées ; la punaise d’une ligne l’épingle ou la retire', () => {
    renderOpenPanel()
    expect(screen.getByRole('button', { name: 'Retirer « Visée » de l’accès rapide' })).toHaveAttribute('aria-pressed', 'true')
    fireEvent.click(screen.getByRole('button', { name: 'Retirer « Visée » de l’accès rapide' }))
    expect(screen.getByRole('button', { name: 'Épingler « Visée » à l’accès rapide' })).toHaveAttribute('aria-pressed', 'false')
    expect(JSON.parse(window.localStorage.getItem('replay-pins') ?? '[]')).toEqual(['trail', 'heatmap', 'planFeed', 'chatterBubbles'])
  })

  it('une cinquième épingle passe, une sixième est refusée avec la raison', () => {
    renderOpenPanel()
    // Les cinq épingles d’usine sont déjà posées : on en retire une pour que la cinquième repasse.
    fireEvent.click(screen.getByRole('button', { name: 'Retirer « Visée » de l’accès rapide' }))
    fireEvent.click(screen.getByRole('button', { name: 'Épingler « Effets de tirs » à l’accès rapide' }))
    expect(JSON.parse(window.localStorage.getItem('replay-pins') ?? '[]')).toHaveLength(5)
    fireEvent.click(screen.getByRole('button', { name: 'Épingler « Effets de mort » à l’accès rapide' }))
    expect(screen.getByRole('status')).toHaveTextContent('5 réglages au plus dans l’accès rapide')
    expect(JSON.parse(window.localStorage.getItem('replay-pins') ?? '[]')).toHaveLength(5)
  })

  it('les filles ne s’épinglent pas : pas de punaise sur « Armes spéciales seulement »', () => {
    renderOpenPanel()
    fireEvent.click(tab(/Objets/))
    expect(screen.queryByRole('button', { name: /Armes spéciales seulement.*accès rapide/ })).toBeNull()
    expect(screen.getByRole('button', { name: 'Épingler « Armes au sol » à l’accès rapide' })).toBeInTheDocument()
  })
})

describe('réinitialiser', () => {
  it('demande confirmation, remet les réglages d’usine, garde Mes vues et les épingles', () => {
    renderOpenPanel()
    fireEvent.click(sw('Visée'))
    fireEvent.click(screen.getByRole('button', { name: 'Retirer « Visée » de l’accès rapide' }))
    fireEvent.click(screen.getByRole('button', { name: 'Épingler « Effets de tirs » à l’accès rapide' }))
    fireEvent.click(screen.getByRole('button', { name: 'Réinitialiser' }))
    expect(screen.getByText('Remettre les réglages d’usine ?')).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'Confirmer' }))
    expect(sw('Visée')).toHaveAttribute('aria-checked', 'true')
    expect(screen.getByRole('status')).toHaveTextContent('Vos vues et vos épingles sont conservées')
    expect(JSON.parse(window.localStorage.getItem('replay-pins') ?? '[]')).toContain('shotFx')
  })

  it('Annuler et Échap défont la confirmation sans rien changer ; Échap ne ferme pas le panneau cette fois', () => {
    renderOpenPanel()
    fireEvent.click(sw('Visée'))
    fireEvent.click(screen.getByRole('button', { name: 'Réinitialiser' }))
    fireEvent.click(screen.getByRole('button', { name: 'Annuler' }))
    expect(screen.queryByText('Remettre les réglages d’usine ?')).toBeNull()
    expect(sw('Visée')).toHaveAttribute('aria-checked', 'false')
    fireEvent.click(screen.getByRole('button', { name: 'Réinitialiser' }))
    act(() => {
      fireEvent.keyDown(screen.getByRole('button', { name: 'Confirmer' }), { key: 'Escape' })
    })
    expect(screen.queryByText('Remettre les réglages d’usine ?')).toBeNull()
    expect(screen.getByRole('dialog', { name: 'Réglages du rejeu' })).toBeInTheDocument()
  })
})

describe('en anglais', () => {
  it('les rubriques, les lignes, les raisons et le pied portent leur libellé anglais', () => {
    renderOpenPanel({ locale: 'en', film: SLAYER_FILM })
    expect(screen.getByRole('dialog', { name: 'Replay settings' })).toBeInTheDocument()
    expect(screen.getAllByRole('tab').map((t) => t.textContent?.replace(/\d+ of \d+/, ''))).toEqual(['Players', 'Map', 'Objects', 'Voice lines', 'Sound'])
    expect(sw('Aim')).toBeInTheDocument()
    expect(sw('Turn all on or off: Players')).toBeInTheDocument()
    expect(rowOf(sw('Deaths'))).toHaveAttribute('title', 'This match does not carry the players’ lives.')
    expect(rowOf(sw('Aim'))).toHaveAttribute('title', 'Each player’s line of sight.')
    expect(screen.getByRole('searchbox', { name: 'Search a setting' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Reset' })).toBeInTheDocument()
  })
})
