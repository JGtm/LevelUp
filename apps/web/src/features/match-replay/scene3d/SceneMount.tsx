/**
 * SceneMount - L'UNIQUE POINT D'ENTREE DE LA SCENE 3D dans la page de rejeu (L4.1, D-29).
 *
 * Le paquet web de la scene (`@jgtm/infinite-theater-3d-scene`, module bati du fork) et sa feuille de style
 * ne se chargent qu'ici, par import dynamique : le chargement de la 2D n'embarque rien de la scene
 * (`vite build` la range dans un morceau a part). Aucun autre fichier n'importe le paquet
 * (`sceneImportBoundary.guard.test.ts`).
 *
 * Une seule scene par page : `mountScene` leve une erreur si une autre est montee. Le composant monte au
 * premier rendu, applique chaque nouvel `host` par `update`, et demonte a la sortie. Il remet sa poignee a
 * `onHandle` (`null` au demontage) : l'export la lit pour rendre la scene image par image.
 */
import { useEffect, useRef } from 'react'

import type { SceneHandle, SceneHost } from '@jgtm/infinite-theater-3d-scene'

/** Charge la scene et sa feuille de style (un seul chargement, partage entre les montages). */
let sceneModule: Promise<typeof import('@jgtm/infinite-theater-3d-scene')> | null = null

function loadScene(): Promise<typeof import('@jgtm/infinite-theater-3d-scene')> {
  sceneModule ??= Promise.all([
    import('@jgtm/infinite-theater-3d-scene'),
    import('@jgtm/infinite-theater-3d-scene/scene3d.css'),
  ]).then(([scene]) => scene)
  // Un chargement en echec ne reste pas en memoire : le montage suivant le retente.
  sceneModule.catch(() => {
    sceneModule = null
  })
  return sceneModule
}

export interface SceneMountProps {
  host: SceneHost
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
  }, [host])

  return <div ref={elRef} className={className} data-testid="scene3d-mount" />
}
