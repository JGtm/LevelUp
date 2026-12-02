/**
 * clipAudio.ts — LE SON D'UN CLIP : la piste du rejeu mixée hors ligne sur la fenêtre du clip, puis coupée à sa
 * durée exacte.
 *
 * LE MIXAGE EST HORS LIGNE (`OfflineAudioContext`, `replayAudioMix.ts`) : il ne joue rien, aucun haut-parleur n'est
 * ouvert, et il se calcule en même temps que les images ne se rendent pas (D-14 : un rendu en arrière-plan ne fait
 * entendre aucun son). C'est le MÊME mixage que l'export 2D (mêmes sons retenus, même tirage, même plafond de
 * voix), sur la fenêtre du clip.
 *
 * LA COUPE À LA DURÉE DU CLIP EST VOULUE : `mixReplayAudio` rend la durée plus la QUEUE du dernier son (une fanfare
 * de onze secondes), que l'export 2D couvre par un maintien de la dernière image. Un clip n'a pas de maintien : un
 * fichier dont la piste dépasse l'image aurait une durée qui n'est pas celle de ses bornes. Les conclusions du
 * match (voix de l'annonceur, fanfare) ne sont pas posées : un clip de moment ne se termine pas sur la fin de partie.
 */
import { mixReplayAudio, soundUrlOf } from '../sound/replayAudioMix'
import type { ReplaySoundEvent } from '../sound/replaySoundVariants'
import type { EnginePlan } from '../sound/vehicleEngineSound'

/** La piste sonore du rejeu telle que la page la prête (`useReplaySound.exportTrack`). */
export interface ClipSoundTrack {
  timeline: readonly ReplaySoundEvent[]
  endMatchStems: readonly string[]
  variationPercent: number
  distancePercent: number
  families: { voice: readonly string[]; music: readonly string[] }
  engines: readonly EnginePlan[]
}

/** Ce que la coupe lit d'un tampon : la forme d'un `AudioBuffer`, sans le navigateur. */
export interface ClipAudioBuffer {
  length: number
  sampleRate: number
  numberOfChannels: number
  duration: number
  getChannelData(channel: number): Float32Array
}

type CreateBuffer = (o: { length: number; sampleRate: number; numberOfChannels: number }) => ClipAudioBuffer & {
  copyToChannel(data: Float32Array, channel: number): void
}

const browserBuffer: CreateBuffer = (o) => new AudioBuffer(o)

/** Une piste vide : ni événement, ni moteur. */
function isEmpty(track: ClipSoundTrack): boolean {
  return track.timeline.length === 0 && track.engines.length === 0
}

/**
 * trimAudioBuffer rend `buffer` coupé à `durationMs`. Un tampon qui tient déjà dans la durée est rendu tel quel : on
 * ne rallonge pas une piste plus courte que l'image.
 */
export function trimAudioBuffer<B extends ClipAudioBuffer>(
  buffer: B,
  durationMs: number,
  create: CreateBuffer = browserBuffer,
): ClipAudioBuffer {
  const length = Math.max(1, Math.round((durationMs / 1000) * buffer.sampleRate))
  if (buffer.length <= length) return buffer
  const out = create({ length, sampleRate: buffer.sampleRate, numberOfChannels: buffer.numberOfChannels })
  for (let c = 0; c < buffer.numberOfChannels; c++) out.copyToChannel(buffer.getChannelData(c).subarray(0, length), c)
  return out
}

/**
 * mixClipAudio rend le son du clip, ou `null` quand il n'y a rien à mixer (pas de piste, plage sans son, navigateur
 * sans mixage hors ligne) : le clip sort alors muet, ce qui reste un résultat.
 */
export async function mixClipAudio(
  track: ClipSoundTrack | undefined,
  window: { startMs: number; durationMs: number },
  volume: number,
  mix: typeof mixReplayAudio = mixReplayAudio,
  create: CreateBuffer = browserBuffer,
): Promise<AudioBuffer | null> {
  if (!track || isEmpty(track)) return null
  const mixed = await mix(
    track.timeline,
    { startMs: window.startMs, endMs: window.startMs + window.durationMs },
    {
      variationPercent: track.variationPercent,
      distancePercent: track.distancePercent,
      endMatchStems: [],
      families: track.families,
      engines: track.engines,
      volume,
      urlOf: soundUrlOf,
    },
  )
  if (!mixed) return null
  return trimAudioBuffer(mixed.full, window.durationMs, create) as AudioBuffer
}
