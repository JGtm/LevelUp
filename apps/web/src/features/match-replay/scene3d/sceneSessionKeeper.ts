/**
 * sceneSessionKeeper — GARDER LA CARTE 3D ENTRE DEUX OUVERTURES DU REJEU, sans retenir la mémoire.
 *
 * Le paquet de la scène garde d'une ouverture à l'autre ce qu'il a chargé (carte, bibliothèques, moteur de rendu) ;
 * il ne sait que tout libérer (`releaseSceneSession`). Ce gardien décide QUAND, avec trois règles :
 *  - UNE SEULE CARTE : la scène qui s'ouvre sur une autre clé (match et qualité) que celle gardée libère d'abord la
 *    précédente. La mémoire ne porte jamais deux cartes d'ouvertures différentes ;
 *  - LA MÊME CLÉ SE RETROUVE : rouvrir le même match à la même qualité avant la fin du délai ne recharge rien ;
 *  - LA SORTIE DÉFINITIVE LIBÈRE : quitter la page du rejeu arme un délai (`SCENE_RETAIN_MS`) ; s'il s'écoule sans
 *    réouverture, tout est libéré.
 *
 * La clé du cache du paquet est le match et la qualité : une carte rouverte par un AUTRE match se recharge. Garder
 * la carte d'un match pour un autre match de la même carte demande un changement du paquet de la scène.
 *
 * Rien ici ne lit le DOM ni React : le libérateur et l'horloge sont passés, pour les tests.
 */

/** Combien de temps la carte reste en mémoire après la sortie de la page du rejeu (10 minutes). */
export const SCENE_RETAIN_MS = 10 * 60 * 1000

/** La clé du cache : le match et la qualité de la scène montée. */
export function sceneSessionKey(matchId: string, quality: string): string {
  return `${matchId}|${quality}`
}

export interface SceneSessionKeeperDeps {
  /** Libère tout ce que la scène garde (`releaseSceneSession` du paquet). */
  release: () => void
  setTimer?: (fn: () => void, ms: number) => unknown
  clearTimer?: (handle: unknown) => void
}

export interface SceneSessionKeeper {
  /** Une scène se monte sur `key` : l'éventuelle autre carte gardée est libérée d'abord ; l'attente de libération s'annule. */
  open: (key: string) => void
  /** La scène montée change de clé (qualité) sans se démonter : la clé gardée la suit, rien n'est libéré. */
  follow: (key: string) => void
  /** La page du rejeu est quittée : la carte gardée est libérée après `SCENE_RETAIN_MS` sans réouverture. */
  leave: () => void
  /** La clé gardée, `null` sans carte. */
  held: () => string | null
}

export function createSceneSessionKeeper(deps: SceneSessionKeeperDeps): SceneSessionKeeper {
  const setTimer = deps.setTimer ?? ((fn, ms) => setTimeout(fn, ms))
  const clearTimer = deps.clearTimer ?? ((h) => clearTimeout(h as ReturnType<typeof setTimeout>))
  let held: string | null = null
  let timer: unknown = null

  const cancel = () => {
    if (timer === null) return
    clearTimer(timer)
    timer = null
  }

  return {
    open(key) {
      cancel()
      if (held !== null && held !== key) deps.release()
      held = key
    },
    follow(key) {
      if (held !== null) held = key
    },
    leave() {
      cancel()
      if (held === null) return
      timer = setTimer(() => {
        timer = null
        held = null
        deps.release()
      }, SCENE_RETAIN_MS)
    },
    held: () => held,
  }
}
