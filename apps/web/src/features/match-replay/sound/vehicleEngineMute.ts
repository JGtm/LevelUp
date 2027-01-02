/**
 * vehicleEngineMute.ts — LES MOTEURS DES JOUEURS MASQUÉS. Un moteur est à ses OCCUPANTS du moment :
 * il se tait quand tous sont masqués, sonne tant que l'un est affiché (la règle du véhicule à la
 * carte, `ownershipShown`). Une coupure devient un ARRÊT du plan : la page et l'export la jouent
 * avec leurs fondus d'arrêt ordinaires, sans démarrage ni extinction de moteur inventés.
 */
import { frameToMs } from '../../../lib/replay/replayLogic'
import type { ReplayDocumentReady, ReplayVehicleTrackReady } from '../../../lib/replay/replayNormalize'
import { ownershipShown, type HiddenPlayers, type OwnershipShown } from '../model/playerPanelLogic'

import { soundOwnersOf, type SoundOwnerResolver } from './soundOwners'
import { planVehicleEngines, type EngineEpisode, type EnginePlan, type EngineSpan } from './vehicleEngineSound'

/** Des périodes triées, les chevauchements et les contacts fondus. */
function union(spans: readonly EngineSpan[]): EngineSpan[] {
  const out: EngineSpan[] = []
  for (const s of [...spans].sort((a, b) => a.t0Ms - b.t0Ms)) {
    const last = out[out.length - 1]
    if (last && s.t0Ms <= last.t1Ms) last.t1Ms = Math.max(last.t1Ms, s.t1Ms)
    else out.push({ ...s })
  }
  return out
}

/**
 * Les périodes où tous les occupants sont masqués. Entre deux occupations (le moteur tient le
 * trou), il reste à ceux qui viennent d'en descendre.
 */
function mutedSpans(
  track: ReplayVehicleTrackReady,
  frameMs: number,
  owners: SoundOwnerResolver,
  shown: OwnershipShown,
): EngineSpan[] {
  const bounds = [...new Set(track.rides.flatMap((r) => [r.t0, r.t1]))].sort((a, b) => a - b)
  const out: EngineSpan[] = []
  for (let i = 1; i < bounds.length; i++) {
    const mid = (bounds[i - 1] + bounds[i]) / 2
    let aboard = track.rides.filter((r) => r.t0 < mid && r.t1 > mid)
    if (aboard.length === 0) {
      const left = Math.max(...track.rides.filter((r) => r.t1 <= mid).map((r) => r.t1))
      aboard = track.rides.filter((r) => r.t1 === left)
    }
    const parties = aboard.flatMap((r) => owners.slot(r.slot, Math.floor(mid), r.xuid))
    if (!shown(parties)) out.push({ t0Ms: bounds[i - 1] * frameMs, t1Ms: bounds[i] * frameMs })
  }
  return union(out)
}

function muteEpisode(ep: EngineEpisode, muted: readonly EngineSpan[]): EngineEpisode {
  const inside = muted
    .map((s) => ({ t0Ms: Math.max(s.t0Ms, ep.t0Ms), t1Ms: Math.min(s.t1Ms, ep.t1Ms) }))
    .filter((s) => s.t1Ms > s.t0Ms)
  if (inside.length === 0) return ep
  return {
    ...ep,
    arrets: union([...ep.arrets, ...inside]),
    ...(inside.some((s) => s.t0Ms <= ep.t0Ms) ? { sansEnter: true } : {}),
    ...(inside.some((s) => s.t1Ms >= ep.t1Ms) ? { sansExit: true } : {}),
  }
}

/** Le plan moteur tel qu'il s'entend ; `plans` lui-même quand personne n'est masqué. */
export function audibleEnginePlans(
  doc: ReplayDocumentReady,
  plans: readonly EnginePlan[],
  hidden: HiddenPlayers | null,
): readonly EnginePlan[] {
  const shown = ownershipShown(hidden)
  if (!shown) return plans
  const owners = soundOwnersOf(doc)
  const frameMs = frameToMs(1, doc)
  return doc.vehicles.flatMap((v) => {
    const muted = mutedSpans(v, frameMs, owners, shown)
    return planVehicleEngines([v], frameMs).map((p) => ({ ...p, episodes: p.episodes.map((e) => muteEpisode(e, muted)) }))
  })
}
