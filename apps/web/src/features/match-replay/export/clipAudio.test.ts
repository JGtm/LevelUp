/**
 * clipAudio.test.ts — le son d'un clip : mixé sur la fenêtre du clip, puis coupé à sa durée exacte, pour que le
 * fichier ait la durée de ses images et non celle de la queue du dernier son.
 */
import { describe, expect, it, vi } from 'vitest'

import { mixClipAudio, trimAudioBuffer, type ClipAudioBuffer, type ClipSoundTrack } from './clipAudio'

/** Un tampon inventé : deux canaux de `length` échantillons, valeur = index du canal + 1. */
function fakeBuffer(length: number, sampleRate = 1000): ClipAudioBuffer {
  const channels = [new Float32Array(length).fill(1), new Float32Array(length).fill(2)]
  return {
    length,
    sampleRate,
    numberOfChannels: 2,
    duration: length / sampleRate,
    getChannelData: (c: number) => channels[c],
  }
}

/** La fabrique de tampons : un objet de même forme, qui retient ce qu'on y copie. */
function fakeFactory() {
  return (o: { length: number; sampleRate: number; numberOfChannels: number }): ClipAudioBuffer & {
    copyToChannel: (data: Float32Array, c: number) => void
  } => {
    const channels = Array.from({ length: o.numberOfChannels }, () => new Float32Array(o.length))
    return {
      length: o.length,
      sampleRate: o.sampleRate,
      numberOfChannels: o.numberOfChannels,
      duration: o.length / o.sampleRate,
      getChannelData: (c: number) => channels[c],
      copyToChannel: (data: Float32Array, c: number) => channels[c].set(data),
    }
  }
}

describe('trimAudioBuffer', () => {
  it('rend le tampon tel quel quand il tient déjà dans la durée', () => {
    const buf = fakeBuffer(1000)
    expect(trimAudioBuffer(buf, 1000, fakeFactory())).toBe(buf)
    expect(trimAudioBuffer(buf, 5000, fakeFactory())).toBe(buf)
  })

  it('coupe la queue : la durée du tampon est celle du clip', () => {
    const buf = fakeBuffer(3000)
    const out = trimAudioBuffer(buf, 2000, fakeFactory())
    expect(out.length).toBe(2000)
    expect(out.duration).toBe(2)
    expect(out.numberOfChannels).toBe(2)
  })

  it('garde les échantillons du début, canal par canal', () => {
    const buf = fakeBuffer(3000)
    const out = trimAudioBuffer(buf, 2000, fakeFactory())
    expect(out.getChannelData(0)[0]).toBe(1)
    expect(out.getChannelData(1)[1999]).toBe(2)
  })
})

describe('mixClipAudio', () => {
  const track: ClipSoundTrack = {
    timeline: [{ atMs: 1200, stem: 'sfx_a' }] as unknown as ClipSoundTrack['timeline'],
    endMatchStems: ['voix_fin'],
    variationPercent: 10,
    distancePercent: 0,
    families: { voice: [], music: [] },
    engines: [],
  }

  it('ne rend rien sans piste ni événement', async () => {
    const mix = vi.fn()
    expect(await mixClipAudio(undefined, { startMs: 0, durationMs: 8000 }, 1, mix)).toBeNull()
    const vide = { ...track, timeline: [] }
    expect(await mixClipAudio(vide, { startMs: 0, durationMs: 8000 }, 1, mix)).toBeNull()
    expect(mix).not.toHaveBeenCalled()
  })

  it('mixe sur la fenêtre du clip, sans la conclusion du match, et coupe à la durée', async () => {
    const full = fakeBuffer(12_000)
    const mix = vi.fn().mockResolvedValue({ full, families: [] })
    const out = await mixClipAudio(track, { startMs: 5000, durationMs: 8000 }, 0.7, mix, fakeFactory())
    expect(mix).toHaveBeenCalledTimes(1)
    const [timeline, bounds, options] = mix.mock.calls[0]
    expect(timeline).toBe(track.timeline)
    expect(bounds).toEqual({ startMs: 5000, endMs: 13_000 })
    expect(options.endMatchStems).toEqual([])
    expect(options.volume).toBe(0.7)
    expect(options.variationPercent).toBe(10)
    expect(out?.length).toBe(8000)
  })

  it('rend null quand le mixage n’a rien à poser', async () => {
    const mix = vi.fn().mockResolvedValue(null)
    expect(await mixClipAudio(track, { startMs: 0, durationMs: 8000 }, 1, mix)).toBeNull()
  })

  it('un moteur de véhicule sans événement se mixe quand même', async () => {
    const mix = vi.fn().mockResolvedValue({ full: fakeBuffer(100), families: [] })
    const moteur = { ...track, timeline: [], engines: [{}] as unknown as ClipSoundTrack['engines'] }
    await mixClipAudio(moteur, { startMs: 0, durationMs: 8000 }, 1, mix)
    expect(mix).toHaveBeenCalledTimes(1)
  })
})
