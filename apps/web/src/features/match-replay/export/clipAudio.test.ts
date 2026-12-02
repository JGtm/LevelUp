/**
 * clipAudio.test.ts — le son d'un clip : mixé sur la fenêtre du clip, puis coupé sur une frontière de trame AAC sous sa
 * durée, pour que le fichier ait la durée de ses images et non celle de la queue du dernier son ni de la trame de bouclage.
 */
import { describe, expect, it, vi } from 'vitest'

import { AAC_FRAME_SAMPLES, mixClipAudio, trimAudioBuffer, type ClipAudioBuffer, type ClipSoundTrack } from './clipAudio'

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

/** La durée annoncée d'une piste AAC de `samples` échantillons : l'encodeur complète la dernière trame de silence. */
function aacTrackSeconds(samples: number, sampleRate: number): number {
  return (Math.ceil(samples / AAC_FRAME_SAMPLES) * AAC_FRAME_SAMPLES) / sampleRate
}

describe('trimAudioBuffer', () => {
  it('rend le tampon tel quel quand il tient déjà dans la limite', () => {
    const buf = fakeBuffer(1000)
    expect(trimAudioBuffer(buf, 1000, fakeFactory())).toBe(buf)
    expect(trimAudioBuffer(buf, 5000, fakeFactory())).toBe(buf)
  })

  it('coupe la queue sur une frontière de trame AAC, sous la durée du clip', () => {
    const buf = fakeBuffer(5000)
    const out = trimAudioBuffer(buf, 3000, fakeFactory())
    expect(out.length).toBe(2 * AAC_FRAME_SAMPLES)
    expect(out.length % AAC_FRAME_SAMPLES).toBe(0)
    expect(out.duration).toBeLessThanOrEqual(3)
    expect(out.numberOfChannels).toBe(2)
  })

  it('un clip de 15 s à 48 kHz : 703 trames pleines, la piste annoncée ne dépasse pas les bornes', () => {
    const rate = 48_000
    const clip = 15
    const mixed = fakeBuffer(clip * rate + 11 * rate, rate)
    const out = trimAudioBuffer(mixed, clip * 1000, fakeFactory())
    expect(out.length).toBe(703 * AAC_FRAME_SAMPLES)
    expect(aacTrackSeconds(out.length, rate)).toBeLessThanOrEqual(clip)
    // Sans l'alignement : la durée brute coupe à 720 000 échantillons, soit 704 trames, 15,019 s.
    expect(aacTrackSeconds(clip * rate, rate)).toBeCloseTo(15.0187, 4)
  })

  it('la piste annoncée ne dépasse jamais les bornes et reste à une trame AAC près au plus', () => {
    const rate = 48_000
    for (const ms of [1_000, 2_500, 7_333, 12_345, 15_000, 30_000, 59_999]) {
      const bound = (ms / 1000) * rate
      const out = trimAudioBuffer(fakeBuffer(bound + 20_000, rate), ms, fakeFactory())
      const track = aacTrackSeconds(out.length, rate)
      expect(track).toBeLessThanOrEqual(ms / 1000)
      expect(ms / 1000 - track).toBeLessThan(AAC_FRAME_SAMPLES / rate)
    }
  })

  it('un tampon plus court que la limite alignée est rendu tel quel', () => {
    const rate = 48_000
    const court = fakeBuffer(100_000, rate)
    expect(trimAudioBuffer(court, 15_000, fakeFactory())).toBe(court)
  })

  it("une limite de moins d'une trame n'est pas alignée (jamais un tampon vide)", () => {
    const out = trimAudioBuffer(fakeBuffer(5000, 48_000), 10, fakeFactory())
    expect(out.length).toBe(480)
  })

  it('garde les échantillons du début, canal par canal', () => {
    const buf = fakeBuffer(5000)
    const out = trimAudioBuffer(buf, 3000, fakeFactory())
    expect(out.getChannelData(0)[0]).toBe(1)
    expect(out.getChannelData(1)[out.length - 1]).toBe(2)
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

  it('mixe sur la fenêtre du clip, sans la conclusion du match, et coupe à la durée du clip, sur une trame AAC', async () => {
    const full = fakeBuffer(20 * 48_000, 48_000)
    const mix = vi.fn().mockResolvedValue({ full, families: [] })
    const out = await mixClipAudio(track, { startMs: 5000, durationMs: 15_000 }, 0.7, mix, fakeFactory())
    expect(mix).toHaveBeenCalledTimes(1)
    const [timeline, bounds, options] = mix.mock.calls[0]
    expect(timeline).toBe(track.timeline)
    expect(bounds).toEqual({ startMs: 5000, endMs: 20_000 })
    expect(options.endMatchStems).toEqual([])
    expect(options.volume).toBe(0.7)
    expect(options.variationPercent).toBe(10)
    expect(out?.length).toBe(703 * AAC_FRAME_SAMPLES)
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
