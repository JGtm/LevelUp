/**
 * useFoldPresence — LA PRÉSENCE D'UNE ZONE QUI SE REPLIE EN DOUCEUR (les pistes de la frise du Standard).
 *
 * Replier ne retire pas la zone tout de suite : elle reste montée le temps de la transition (`FOLD_MS`), puis
 * disparaît ; déplier la monte repliée et l'ouvre à l'image suivante, sans quoi aucune transition ne partirait.
 * `rowsOpen` dit si la zone doit être ouverte à cet instant ; `mounted` si son contenu existe encore. Mouvement
 * réduit demandé (`animated` faux), les deux suivent `open` sans délai : rien ne s'anime.
 *
 * LE PLAN SE RÉAJUSTE SUR L'ÉTAT FINAL. La zone porte `FOLD_ATTR` et son état cible dans `FOLD_OPEN_ATTR` : la mesure
 * de la place du terrain (`useReplayViewport`) compte la zone à sa taille cible, pas à sa taille du moment, et se
 * relance dès que l'état cible change. La carte reçoit donc sa nouvelle hauteur UNE fois, au début du repli, et
 * l'écran l'y amène par une transition de la boîte (jamais par un nouveau calcul de la scène à chaque image).
 */
import { useEffect, useState } from 'react'

/** La durée de la transition de repli, en millisecondes. */
export const FOLD_MS = 180

/** Marque la zone repliable : la mesure y lit sa hauteur du moment (la zone) et sa hauteur cible (son premier enfant). */
export const FOLD_ATTR = 'data-replay-fold'
/** L'état cible de la zone : `'true'` ouverte, `'false'` repliée. */
export const FOLD_OPEN_ATTR = 'data-fold-open'

export interface FoldPresence {
  /** Le contenu de la zone existe : ouverte, ou en train de se replier. */
  mounted: boolean
  /** La zone doit être ouverte à cet instant (déjà armée à l'image suivante d'un dépliage). */
  rowsOpen: boolean
}

export function useFoldPresence(open: boolean, animated: boolean): FoldPresence {
  const [armed, setArmed] = useState(open)
  const [closing, setClosing] = useState(false)
  const [previous, setPrevious] = useState(open)
  // Le changement d'état est lu PENDANT le rendu : le contenu est monté dans la même image que l'état cible.
  if (previous !== open) {
    setPrevious(open)
    setClosing(!open && animated)
    setArmed(open && !animated)
  }

  useEffect(() => {
    if (!animated) return undefined
    if (open) {
      let second = 0
      const first = window.requestAnimationFrame(() => {
        second = window.requestAnimationFrame(() => setArmed(true))
      })
      return () => {
        window.cancelAnimationFrame(first)
        window.cancelAnimationFrame(second)
      }
    }
    const timer = window.setTimeout(() => setClosing(false), FOLD_MS)
    return () => window.clearTimeout(timer)
  }, [open, animated])

  return { mounted: open || closing, rowsOpen: animated ? open && armed : open }
}
