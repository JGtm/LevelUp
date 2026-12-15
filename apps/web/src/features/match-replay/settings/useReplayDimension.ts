/**
 * useReplayDimension — L'EMPLACEMENT DU COMMUTATEUR 2D / 3D du rejeu : si la vue 3D est offerte, et laquelle des
 * deux vues est choisie.
 *
 * L'EMPLACEMENT N'EXISTE À L'ÉCRAN QUE SI LE SERVEUR OFFRE LA 3D : la capacité du bootstrap `can_view_replay_3d`
 * (réglage « Rejeu 3D » actif et titre avec `film.replay_3d`, décidé par le serveur, ADR 0044) est la SEULE lecture, et le segment
 * (`ReplayDimensionSwitch`) ne se rend pas sans elle : ni bouton inactif, ni espace.
 *
 * LE CHOIX EST MÉMORISÉ (`replayPreferences`) et PARTAGÉ PAR SA CLÉ : le canevas, qui monte la vue 3D, et le menu
 * « Vue », qui porte le segment, lisent chacun leur instance de ce hook et bougent ensemble. Un lien `?view=3d` ne vaut
 * que pour l'ouverture (`dimensionOpening`) : il passe avant le choix mémorisé sans l'écrire. Sans offre, la vue est
 * toujours la 2D, quel que soit le choix retenu ou demandé.
 *
 * Ce hook ne porte AUCUNE logique de vue 3D : il tient le choix que le segment montre et que le canevas lira.
 */
import { useCallback, useEffect, useState } from 'react'

import { useDeploymentCapability } from '@/stores/useDeploymentCapability'

import { primeDimensionOpening, setDimensionOpening, useDimensionOpening } from './dimensionOpening'
import {
  dimensionOfStored,
  persistDimension,
  readDimension,
  REPLAY_DIMENSION_KEY,
  subscribePreference,
  type ReplayDimension,
} from './replayPreferences'

export type { ReplayDimension }

/** Ce que le segment reçoit : si l'emplacement existe, la vue choisie, et le geste qui la change. */
export interface ReplayDimensionState {
  available: boolean
  value: ReplayDimension
  onChange: (value: ReplayDimension) => void
}

export function useReplayDimension(): ReplayDimensionState {
  const available = useDeploymentCapability('can_view_replay_3d')
  const [stored, setStored] = useState<ReplayDimension>(readDimension)
  const opening = useDimensionOpening()
  useEffect(() => subscribePreference(REPLAY_DIMENSION_KEY, (raw) => setStored(dimensionOfStored(raw))), [])
  const onChange = useCallback((value: ReplayDimension) => {
    // Le choix du joueur remplace la demande du lien, et se mémorise.
    setDimensionOpening(null)
    setStored(value)
    persistDimension(value)
  }, [])
  return { available, value: available ? (opening ?? stored) : '2d', onChange }
}

/**
 * useOpenInDimension — LE LIEN QUI OUVRE EN 3D : la page demande la dimension de l'adresse (`?view=3d`) pour CETTE
 * ouverture, sans toucher au choix mémorisé ; la demande se lève à la sortie de la page. Une vue 3D non offerte ne
 * l'applique jamais (le lien ouvre alors la 2D).
 */
export function useOpenInDimension(requested: ReplayDimension | undefined): void {
  // DÈS LE PREMIER RENDU : un rejeu déjà en cache monte sa toile dans ce rendu, et sa lecture automatique doit déjà
  // savoir que la 3D est demandée (`autoplayHeldBy3d`), avant l'effet ci-dessous.
  useState(() => {
    if (requested) primeDimensionOpening(requested)
    return null
  })
  useEffect(() => {
    if (!requested) return
    setDimensionOpening(requested)
    return () => setDimensionOpening(null)
  }, [requested])
}
