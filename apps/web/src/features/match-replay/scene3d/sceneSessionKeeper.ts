/**
 * sceneSessionKeeper — GARDER LA CARTE 3D ENTRE DEUX OUVERTURES DU REJEU, sans retenir la mémoire.
 *
 * Le paquet de la scène garde d'une ouverture à l'autre ce qu'il a chargé (carte, bibliothèques, moteur de rendu) ;
 * il ne sait que tout libérer (`releaseSceneSession`). Ce gardien décide QUAND, avec trois règles :
 *  - UNE SEULE CARTE : la scène qui s'ouvre sur une autre clé (carte et qualité) que celle gardée libère d'abord la
 *    précédente. La mémoire ne porte jamais deux cartes d'ouvertures différentes ;
 *  - LA MÊME CLÉ SE RETROUVE : rouvrir la même carte à la même qualité avant la fin du délai, par le même match ou par
 *    un autre match de cette carte, ne recharge ni la carte ni les bibliothèques ;
 *  - LA SORTIE DÉFINITIVE LIBÈRE : quitter la page du rejeu arme un délai (`SCENE_RETAIN_MS`) ; s'il s'écoule sans
 *    réouverture, tout est libéré.
 *
 * La clé du gardien est celle du cache du paquet : la carte (`PageSceneHost.mapKey`, donnée par le serveur ; le paquet ne la lit plus) et la qualité.
 * Sans clé de carte (le serveur ne la connaît pas encore), la clé retombe sur le match : une carte rouverte par un
 * autre match se recharge alors, comme le fait le paquet.
 *
 * Rien ici ne lit le DOM ni React : le libérateur et l'horloge sont passés, pour les tests.
 */

/** Combien de temps la carte reste en mémoire après la sortie de la page du rejeu (10 minutes). */
export const SCENE_RETAIN_MS = 10 * 60 * 1000

/** Ce que la clé lit de l'hôte de la scène : la carte (sinon le match) et la qualité. */
export interface SceneSessionKeyInput {
  matchId: string
  mapKey?: string
  quality: string
}

/** La clé du cache : la carte et la qualité de la scène montée, le match à défaut de clé de carte. */
export function sceneSessionKey({ matchId, mapKey, quality }: SceneSessionKeyInput): string {
  return `${mapKey ? `carte:${mapKey}` : `match:${matchId}`}|${quality}`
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
