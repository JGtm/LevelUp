/**
 * exportActivity — « UN EXPORT TRAVAILLE DANS CETTE FENÊTRE » : la page de rejeu le déclare pendant qu'un export vidéo
 * prépare ou encode, le moteur de rendu des clips le lit avant de prendre une tâche. Aucun clip ne se rend en parallèle
 * d'un export : les deux se disputeraient la carte graphique et l'encodeur.
 *
 * Un compteur, pas un booléen : deux déclarations simultanées se libèrent chacune à leur tour.
 */
let active = 0

/** Déclare un export en cours (`on`) et rend le geste qui le libère ; sans effet quand `on` est faux. */
export function reportExportActivity(on: boolean): () => void {
  if (!on) return () => {}
  active += 1
  let released = false
  return () => {
    if (released) return
    released = true
    active -= 1
  }
}

export function isExportActive(): boolean {
  return active > 0
}
