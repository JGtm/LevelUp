/**
 * sceneSessionKeeper — GARDER LA SESSION DE LA SCÈNE 3D ENTRE DEUX OUVERTURES DU REJEU, sans retenir la mémoire.
 *
 * Le paquet de la scène garde d'une ouverture à l'autre ce qu'il a chargé : la carte, les bibliothèques communes
 * (armes, Spartans), le moteur de rendu et ses programmes compilés. À l'ouverture d'un match, il retire lui-même de
 * son cache les cartes des autres matchs (`evictOtherMaps` du paquet). La carte est rangée sous l'adresse de son
 * fichier, que le serveur rend (`mesh/file`) : un autre match sur la même carte et à la même qualité la retrouve déjà
 * chargée. Changer de carte ne libère donc rien ici : seule l'ancienne carte part, et la suivante profite du reste.
 *
 * Ce gardien ne décide que de la SORTIE DÉFINITIVE : quitter la page du rejeu arme un délai (`SCENE_RETAIN_MS`) ; s'il
 * s'écoule sans réouverture, tout est libéré (`releaseSceneSession`). Une ouverture annule le délai.
 *
 * Rien ici ne lit le DOM ni React : le libérateur et l'horloge sont passés, pour les tests.
 */

/** Combien de temps la session reste en mémoire après la sortie de la page du rejeu (10 minutes). */
export const SCENE_RETAIN_MS = 10 * 60 * 1000

/**
 * Plafond du cache de session du paquet pour cette page (2 Gio, contre 512 Mio par défaut dans le paquet). Le paquet
 * ne garde qu'une carte à la fois (il retire les autres à l'ouverture d'un match). Le plafond doit contenir cette
 * carte, le calque du match ouvert, celui du match suivant le temps de l'éviction, et les bibliothèques communes :
 * une grande carte en qualité standard est estimée à environ 1,5 Gio et l'ensemble à environ 1,9 Gio. Sous ce total,
 * la carte est lâchée à la fermeture et rechargée à l'ouverture suivante. Au-dessus, la mémoire retenue pèse sur le
 * poste pendant tout le délai de `SCENE_RETAIN_MS`. Après un changement de qualité dans la scène ouverte, deux
 * qualités de la même carte peuvent cohabiter ; le plafond évince alors la plus ancienne.
 */
export const SCENE_CACHE_CAP_BYTES = 2 * 1024 ** 3

export interface SceneSessionKeeperDeps {
  /** Libère tout ce que la scène garde (`releaseSceneSession` du paquet). */
  release: () => void
  setTimer?: (fn: () => void, ms: number) => unknown
  clearTimer?: (handle: unknown) => void
}

export interface SceneSessionKeeper {
  /** Une scène se monte : l'attente de libération s'annule. */
  open: () => void
  /** La page du rejeu est quittée : la session est libérée après `SCENE_RETAIN_MS` sans réouverture. */
  leave: () => void
  /** Vrai tant qu'une session ouverte n'a pas été libérée. */
  holding: () => boolean
}

export function createSceneSessionKeeper(deps: SceneSessionKeeperDeps): SceneSessionKeeper {
  const setTimer = deps.setTimer ?? ((fn, ms) => setTimeout(fn, ms))
  const clearTimer = deps.clearTimer ?? ((h) => clearTimeout(h as ReturnType<typeof setTimeout>))
  let holding = false
  let timer: unknown = null

  const cancel = () => {
    if (timer === null) return
    clearTimer(timer)
    timer = null
  }

  return {
    open() {
      cancel()
      holding = true
    },
    leave() {
      cancel()
      if (!holding) return
      timer = setTimer(() => {
        timer = null
        holding = false
        deps.release()
      }, SCENE_RETAIN_MS)
    },
    holding: () => holding,
  }
}
