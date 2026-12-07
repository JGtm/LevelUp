/**
 * useReleaseScene3dOnLeave — QUITTER LA PAGE DU REJEU ARME LA LIBÉRATION DE LA SESSION 3D : la page qui l'appelle
 * (`ReplayPage`) signale sa sortie à son démontage (`leaveScene3dSession`) ; la carte gardée est libérée si personne ne
 * rouvre le rejeu dans le délai du gardien (`sceneSessionKeeper`). La bascule 2D / 3D et le passage d'un match à l'autre
 * dans le rejeu ne démontent pas la page : la carte reste prête pour eux.
 */
import { useEffect } from 'react'

import { leaveScene3dSession } from './SceneMount'

export function useReleaseScene3dOnLeave(): void {
  useEffect(() => leaveScene3dSession, [])
}
