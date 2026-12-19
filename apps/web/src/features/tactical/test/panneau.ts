/**
 * test/panneau — OUVRIR LE PANNEAU DES RÉGLAGES DU PLAN et en lire les lignes, pour les tests des cartes de l'onglet Tactique.
 * Le panneau se rend en portail sur `body` : `screen` le voit. Rien ici n'asserte.
 */
import { fireEvent, screen, within } from '@testing-library/react'

/** Ouvre le panneau par son bouton (icône seule) et rend son contenu. Idempotent : un panneau déjà ouvert est rendu tel quel. */
export function ouvrirLePanneau() {
  if (!screen.queryByRole('dialog', { name: 'Réglages du plan' })) {
    fireEvent.click(screen.getByRole('button', { name: /^Réglages du plan/ }))
  }
  return within(screen.getByRole('dialog', { name: 'Réglages du plan' }))
}

/** Le groupe d'options d'un réglage (segmenté ou étage) du panneau ouvert, par son nom accessible. */
export function groupe(nom: string) {
  return within(ouvrirLePanneau().getByRole('radiogroup', { name: nom }))
}
