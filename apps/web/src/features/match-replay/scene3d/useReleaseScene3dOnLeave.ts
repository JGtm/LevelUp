/**
 * useReleaseScene3dOnLeave — QUITTER LA PAGE DU REJEU LIBÈRE LA SESSION 3D : la page qui l'appelle (`ReplayPage`)
 * libère à son démontage tout ce que la scène garde entre deux ouvertures (`releaseScene3dSession`). La bascule 2D / 3D
 * et le passage d'un match à l'autre dans le rejeu ne démontent pas la page : la carte reste prête pour eux. Une
 * réouverture après la sortie recharge tout.
 */
import { useEffect } from 'react'

import { releaseScene3dSession } from './SceneMount'

export function useReleaseScene3dOnLeave(): void {
  useEffect(() => releaseScene3dSession, [])
}
