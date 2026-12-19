/**
 * useSceneLayers — LES CALQUES QUE LA SCÈNE DE LA TOILE LIT, stables tant que leur peintre ne change pas.
 *
 * POURQUOI. Onze hooks de calque (socles, armes au sol, véhicules, gestes de capacité, fins de vol, drapeaux, objets
 * d'objectif, couronne, crâne, bombe, déflagration) rendent `{ id, paint, ... }` en objet neuf à chaque rendu, alors que
 * le moteur n'en lit que `id` et `paint` (`bindPainters`), et pour les véhicules aussi le prédicat « embarqué » et la taille d'un pion. La scène en dépendait par leur objet entier : elle était
 * donc reconstruite, et la toile repeinte, à chaque rendu de la toile, y compris à l'arrêt. Ici chacun de ces calques
 * est réduit à `{ id, paint }` et gardé tant que ces deux valeurs ne changent pas ; ce que le hook rend d'autre
 * (survol, disponibilité) reste lu par la toile sur l'objet du hook, jamais sur la scène.
 *
 * Les quatre autres calques (mise en valeur, vies, probabilité de réapparition, répliques) mémoïsent déjà leur retour.
 */
import { useMemo } from 'react'

import type { SceneLayers } from './replayRenderer.types'
import type { useReplayAbilityFx } from './useReplayAbilityFx'
import type { useReplayBombBlast } from './useReplayBombBlast'
import type { useReplayBombCarrier } from './useReplayBombCarrier'
import type { useReplayFlagCarries } from './useReplayFlagCarries'
import type { useReplayGrenadeRest } from './useReplayGrenadeRest'
import type { useReplayGroundWeapons } from './useReplayGroundWeapons'
import type { useReplayObjectiveObjects } from './useReplayObjectiveObjects'
import type { useReplaySkullCarrier } from './useReplaySkullCarrier'
import type { useReplayVehicles } from './useReplayVehicles'
import type { useReplayVipCrown } from './useReplayVipCrown'
import type { useReplayWeaponPads } from './useReplayWeaponPads'

/** Ce que la toile reçoit des hooks : les onze objets entiers, plus les quatre calques déjà stables. */
export interface HookLayers {
  weaponPads: ReturnType<typeof useReplayWeaponPads>
  groundWeapons: ReturnType<typeof useReplayGroundWeapons>
  vehicles: ReturnType<typeof useReplayVehicles>
  abilityFx: ReturnType<typeof useReplayAbilityFx>
  grenadeRest: ReturnType<typeof useReplayGrenadeRest>
  flags: ReturnType<typeof useReplayFlagCarries>
  objectiveObjects: ReturnType<typeof useReplayObjectiveObjects>
  vipCrown: ReturnType<typeof useReplayVipCrown>
  skullCarrier: ReturnType<typeof useReplaySkullCarrier>
  bombCarrier: ReturnType<typeof useReplayBombCarrier>
  bombBlast: ReturnType<typeof useReplayBombBlast>
  killFocus: SceneLayers['killFocus']
  lives: SceneLayers['lives']
  respawnForecast: SceneLayers['respawnForecast']
  chatter: SceneLayers['chatter']
}

/** `{ id, paint }` d'un calque, le même objet tant que l'un et l'autre ne changent pas. */
function useNamedPainter<L extends { id: string; paint: unknown }>(layer: L): Pick<L, 'id' | 'paint'> {
  const { id, paint } = layer
  return useMemo(() => ({ id, paint }), [id, paint])
}

export function useSceneLayers(layers: HookLayers): SceneLayers {
  const weaponPads = useNamedPainter(layers.weaponPads)
  const groundWeapons = useNamedPainter(layers.groundWeapons)
  const { id: vehiclesId, paint: vehiclesPaint, isEmbarkedAt, sizeOf } = layers.vehicles
  const vehicles = useMemo(
    () => ({ id: vehiclesId, paint: vehiclesPaint, isEmbarkedAt, sizeOf }),
    [vehiclesId, vehiclesPaint, isEmbarkedAt, sizeOf],
  )
  const abilityFx = useNamedPainter(layers.abilityFx)
  const grenadeRest = useNamedPainter(layers.grenadeRest)
  const flags = useNamedPainter(layers.flags)
  const objectiveObjects = useNamedPainter(layers.objectiveObjects)
  const vipCrown = useNamedPainter(layers.vipCrown)
  const skullCarrier = useNamedPainter(layers.skullCarrier)
  const bombCarrier = useNamedPainter(layers.bombCarrier)
  const bombBlast = useNamedPainter(layers.bombBlast)
  const { killFocus, lives, respawnForecast, chatter } = layers
  return useMemo(
    () => ({
      weaponPads, groundWeapons, vehicles, abilityFx, grenadeRest, flags, objectiveObjects, vipCrown, skullCarrier,
      bombCarrier, bombBlast, killFocus, lives, respawnForecast, chatter,
    }),
    [
      weaponPads, groundWeapons, vehicles, abilityFx, grenadeRest, flags, objectiveObjects, vipCrown, skullCarrier,
      bombCarrier, bombBlast, killFocus, lives, respawnForecast, chatter,
    ],
  )
}
