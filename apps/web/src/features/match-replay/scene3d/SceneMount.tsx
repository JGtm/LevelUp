/**
 * SceneMount - L'UNIQUE POINT D'ENTREE DE LA SCENE 3D dans la page de rejeu (L4.1, D-29).
 *
 * Le paquet web de la scene (`@jgtm/infinite-theater-3d-scene`, module bati du fork) et sa feuille de style
 * (par `scene3dLayer.css`, qui la range dans la couche `scene3d`) ne se chargent qu'ici, par import dynamique : le chargement de la 2D n'embarque rien de la scene
 * (`vite build` la range dans un morceau a part). Aucun autre fichier n'importe le paquet
 * (`sceneImportBoundary.guard.test.ts`).
 *
 * Une seule scene par page : `mountScene` leve une erreur si une autre est montee. Le composant monte au
 * premier rendu, applique chaque nouvel `host` par `update`, et demonte a la sortie. Il remet sa poignee a
 * `onHandle` (`null` au demontage) : l'export la lit pour rendre la scene image par image.
 *
 * DEMONTER LA SCENE NE LIBERE PAS SA SESSION : le paquet garde d'une ouverture a l'autre la carte, ses
 * bibliotheques, le moteur de rendu et son contexte WebGL, pour qu'une bascule 2D / 3D dans le meme rejeu soit
 * immediate. Le gardien (`sceneSessionKeeper`) decide quand tout liberer : une seule carte gardee (celle du match et
 * sa qualite : un autre match de la meme carte la retrouve), remplacee a l'ouverture d'une autre, liberee quand la page du rejeu est quittee sans retour (`leaveScene3dSession`, appele par
 * `useReleaseScene3dOnLeave`). `releaseScene3dSession` libere le tout sans attendre.
 */
import { useEffect, useRef } from 'react'

import type { SceneHandle, SceneHost } from '@jgtm/infinite-theater-3d-scene'

import { createSceneSessionKeeper, sceneSessionKey } from './sceneSessionKeeper'

type SceneModule = typeof import('@jgtm/infinite-theater-3d-scene')

/**
 * L'hôte que la page donne à la scène : celui du paquet, plus la clé de la carte du match (`mapKey`), qui n'est lue que
 * par le gardien de session (`sceneSessionKey`). Le paquet garde sa carte sous sa propre clé et ignore ce champ.
 */
export type PageSceneHost = SceneHost & { mapKey?: string }

/** Charge la scene et sa feuille de style (un seul chargement, partage entre les montages). */
let sceneModule: Promise<SceneModule> | null = null
/** Le paquet une fois charge : sans lui, aucune scene n'a ete montee et il n'y a rien a liberer. */
let loadedScene: SceneModule | null = null

function loadScene(): Promise<SceneModule> {
  // Build hébergé : le paquet n'est pas dans le build (vite.scene3d.ts) ; ce chargement ne peut pas aboutir.
  if (!__SCENE3D_BUNDLED__) return Promise.reject(new Error('scene3d: scène absente de ce build'))
  sceneModule ??= Promise.all([
    import('@jgtm/infinite-theater-3d-scene'),
    // La feuille du paquet, rangée dans sa couche (`scene3dLayer.css`) : chargée telle quelle, elle l'emportait sur les
    // utilitaires de toute la page.
    import('./scene3dLayer.css'),
  ]).then(([scene]) => {
    loadedScene = scene
    return scene
  })
  // Un chargement en echec ne reste pas en memoire : le montage suivant le retente.
  sceneModule.catch(() => {
    sceneModule = null
  })
  return sceneModule
}

/**
 * releaseScene3dSession libere tout ce que la scene garde entre deux ouvertures (cache des cartes et des
 * bibliotheques, moteur de rendu, contexte WebGL, workers de decodage). Une scene encore montee est liberee a son
 * demontage. La prochaine ouverture recharge tout (une dizaine de secondes pour une carte lourde).
 */
export function releaseScene3dSession(): void {
  loadedScene?.releaseSceneSession()
}

const sessionKeeper = createSceneSessionKeeper({ release: releaseScene3dSession })

/** La page du rejeu est quittee : la carte gardee est liberee apres `SCENE_RETAIN_MS` sans reouverture. */
export function leaveScene3dSession(): void {
  sessionKeeper.leave()
}

export interface SceneMountProps {
  host: PageSceneHost
  /** Appele quand le paquet ne se charge pas ou que le montage echoue : jamais d'erreur avalee. */
  onError: (error: unknown) => void
  /** Recoit la poignee de la scene montee (son source d'export), puis `null` quand elle est demontee. */
  onHandle?: (handle: SceneHandle | null) => void
  className?: string
}

export function SceneMount({ host, onError, onHandle, className }: SceneMountProps) {
  const elRef = useRef<HTMLDivElement>(null)
  const handleRef = useRef<SceneHandle | null>(null)
  const hostRef = useRef(host)
  const onErrorRef = useRef(onError)
  const onHandleRef = useRef(onHandle)

  // Les refs suivent les propriétés en effet, avant l'effet de montage (les effets courent dans l'ordre).
  useEffect(() => {
    hostRef.current = host
    onErrorRef.current = onError
    onHandleRef.current = onHandle
  })

  useEffect(() => {
    let cancelled = false
    let handle: SceneHandle | null = null
    loadScene()
      .then(({ mountScene }) => {
        const el = elRef.current
        if (cancelled || !el) return
        sessionKeeper.open(sceneSessionKey(hostRef.current))
        handle = mountScene(el, hostRef.current)
        handleRef.current = handle
        onHandleRef.current?.(handle)
      })
      .catch((error: unknown) => {
        if (!cancelled) onErrorRef.current(error)
      })
    return () => {
      cancelled = true
      handle?.unmount()
      handleRef.current = null
      onHandleRef.current?.(null)
    }
  }, [])

  useEffect(() => {
    handleRef.current?.update(host)
    // Avant le montage, la clé gardée reste celle de la carte précédente : `open` (au montage) la compare à la nouvelle
    // pour libérer l'ancienne ; la suivre ici l'effacerait avant la comparaison.
    if (handleRef.current) sessionKeeper.follow(sceneSessionKey(host))
  }, [host])

  return <div ref={elRef} className={className} data-testid="scene3d-mount" />
}
