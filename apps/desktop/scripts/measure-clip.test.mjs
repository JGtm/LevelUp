// measure-clip.test.mjs - tests de la logique pure du harnais de mesure measure-clip (aucune application lancee).
// Lancer :
//   node --test apps/desktop/scripts/measure-clip.test.mjs
//
// Tous les noms, adresses et identifiants ci-dessous sont INVENTES.

import assert from 'node:assert/strict'
import test from 'node:test'
import {
  AUDIO_SKEW_SEC,
  CHUNK_BYTES,
  buildClipUrl,
  cadenceVerdict,
  chunkRanges,
  descendantsOf,
  formatReport,
  isClipTerminal,
  judgeClip,
  memorySample,
  parseClipState,
  parseFfprobe,
  parseFraction,
  parseOptions,
  parseProcessRows,
  pickBrowserRoot,
  progressLabel,
  summarizeMemory,
  windowBoundsFor,
} from './measure-clip.mjs'

// --- Etat de la page de rendu ---------------------------------------------------------------------------------

test('parseClipState lit les quatre etats du document', () => {
  assert.deepEqual(parseClipState('loading'), { kind: 'loading' })
  assert.deepEqual(parseClipState('rendering:12/900'), { kind: 'rendering', done: 12, total: 900 })
  assert.deepEqual(parseClipState('done'), { kind: 'done' })
  assert.deepEqual(parseClipState('error:scene-timeout'), { kind: 'error', reason: 'scene-timeout' })
})

test('parseClipState : absent ou inconnu', () => {
  assert.deepEqual(parseClipState('-'), { kind: 'none' })
  assert.deepEqual(parseClipState(''), { kind: 'none' })
  assert.deepEqual(parseClipState(undefined), { kind: 'none' })
  assert.deepEqual(parseClipState('rendering:x'), { kind: 'unknown', raw: 'rendering:x' })
})

test('isClipTerminal : done et error seulement', () => {
  assert.equal(isClipTerminal({ kind: 'done' }), true)
  assert.equal(isClipTerminal({ kind: 'error', reason: 'x' }), true)
  assert.equal(isClipTerminal({ kind: 'loading' }), false)
  assert.equal(isClipTerminal({ kind: 'rendering', done: 1, total: 2 }), false)
  assert.equal(isClipTerminal({ kind: 'none' }), false)
})

test('progressLabel : le rendu par dixiemes', () => {
  assert.equal(progressLabel({ kind: 'rendering', done: 0, total: 900 }, 'x'), 'rendering 0 %')
  assert.equal(progressLabel({ kind: 'rendering', done: 449, total: 900 }, 'x'), 'rendering 40 %')
  assert.equal(progressLabel({ kind: 'rendering', done: 450, total: 900 }, 'x'), 'rendering 50 %')
  assert.equal(progressLabel({ kind: 'loading' }, 'loading'), 'loading')
})

// --- Adresse ---------------------------------------------------------------------------------------------------

const BASE = { lang: 'fr', title: 'halo_infinite', player: 'joueur-a', match: 'match-0001', startMs: 120000, endMs: 135000, fps: 60, res: '1080', rules: 'exact' }

test('buildClipUrl : la page de rejeu du match avec les reglages du clip', () => {
  const url = buildClipUrl('http://127.0.0.1:8000', BASE)
  assert.equal(
    url,
    'http://127.0.0.1:8000/fr/t/halo_infinite/players/joueur-a/matches/match-0001/replay?clip=render&clipStart=120000&clipEnd=135000&clipFps=60&clipRes=1080&clipRules=exact',
  )
})

test('buildClipUrl : le joueur est cite en JSON, les actes sont listes', () => {
  const url = buildClipUrl('http://127.0.0.1:8000', { ...BASE, pov: '1000000000000001', actsMs: [125000, 130500] })
  assert.match(url, /&clipPov=%221000000000000001%22/)
  assert.match(url, /&clipActs=125000,130500$/)
})

test('buildClipUrl : les segments sont encodes', () => {
  const url = buildClipUrl('http://127.0.0.1:8000', { ...BASE, player: 'a b', match: 'm/1' })
  assert.match(url, /players\/a%20b\/matches\/m%2F1\/replay\?/)
})

// --- Fenetre ---------------------------------------------------------------------------------------------------

test('windowBoundsFor : minimisee, hors ecran, normale', () => {
  assert.deepEqual(windowBoundsFor('minimized'), { windowState: 'minimized' })
  assert.equal(windowBoundsFor('offscreen').left, -4000)
  assert.equal(windowBoundsFor('offscreen').windowState, 'normal')
  assert.equal(windowBoundsFor('normal'), null)
})

// --- Memoire ---------------------------------------------------------------------------------------------------

const ROWS_JSON = JSON.stringify([
  { ProcessId: 100, ParentProcessId: 1, CommandLine: '"msedgewebview2.exe" --remote-debugging-port=9333 --type=browser', WorkingSetSize: 200_000_000, PrivatePageCount: 150_000_000 },
  { ProcessId: 101, ParentProcessId: 100, CommandLine: '"msedgewebview2.exe" --type=gpu-process', WorkingSetSize: 600_000_000, PrivatePageCount: 500_000_000 },
  { ProcessId: 102, ParentProcessId: 100, CommandLine: '"msedgewebview2.exe" --type=renderer', WorkingSetSize: 900_000_000, PrivatePageCount: 800_000_000 },
  { ProcessId: 103, ParentProcessId: 102, CommandLine: null, WorkingSetSize: 50_000_000, PrivatePageCount: 40_000_000 },
  { ProcessId: 200, ParentProcessId: 1, CommandLine: '"msedgewebview2.exe" --remote-debugging-port=9444 --type=browser', WorkingSetSize: 700_000_000, PrivatePageCount: 600_000_000 },
])

test('parseProcessRows : liste, objet unique, vide, texte invalide', () => {
  assert.equal(parseProcessRows(ROWS_JSON).length, 5)
  assert.equal(parseProcessRows(JSON.stringify({ ProcessId: 5, ParentProcessId: 1, WorkingSetSize: 10 })).length, 1)
  assert.deepEqual(parseProcessRows(''), [])
  assert.deepEqual(parseProcessRows('pas du json'), [])
  assert.equal(parseProcessRows(ROWS_JSON)[3].cmd, '')
})

test('pickBrowserRoot : le navigateur de CE port, pas celui d\'une autre application', () => {
  const rows = parseProcessRows(ROWS_JSON)
  assert.equal(pickBrowserRoot(rows, 9333).pid, 100)
  assert.equal(pickBrowserRoot(rows, 9444).pid, 200)
  assert.equal(pickBrowserRoot(rows, 1234), null)
})

test('descendantsOf : la racine et toute sa descendance', () => {
  const rows = parseProcessRows(ROWS_JSON)
  assert.deepEqual(descendantsOf(rows, 100).map((r) => r.pid).sort(), [100, 101, 102, 103])
  assert.deepEqual(descendantsOf(rows, 999), [])
})

test('memorySample : somme des processus de l\'application', () => {
  const s = memorySample(parseProcessRows(ROWS_JSON), 9333, 4000, 123_000_000)
  assert.equal(s.processes, 4)
  assert.equal(s.workingSet, 1_750_000_000)
  assert.equal(s.privateBytes, 1_490_000_000)
  assert.equal(s.biggest, 900_000_000)
  assert.equal(s.jsHeap, 123_000_000)
  assert.equal(memorySample(parseProcessRows(ROWS_JSON), 1234, 0), null)
})

test('summarizeMemory : pic et depart', () => {
  const samples = [
    { t: 0, workingSet: 100, privateBytes: 80, biggest: 60, jsHeap: 10, processes: 3 },
    { t: 1, workingSet: 400, privateBytes: 300, biggest: 250, jsHeap: 40, processes: 5 },
    { t: 2, workingSet: 300, privateBytes: 350, biggest: 200, jsHeap: null, processes: 4 },
  ]
  assert.deepEqual(summarizeMemory(samples), {
    count: 3,
    startWorkingSet: 100,
    peakWorkingSet: 400,
    peakPrivate: 350,
    peakProcess: 250,
    peakJsHeap: 40,
    peakProcesses: 5,
  })
  assert.equal(summarizeMemory([]), null)
})

// --- Tranches --------------------------------------------------------------------------------------------------

test('chunkRanges : couvre le fichier sans trou ni recouvrement', () => {
  assert.deepEqual(chunkRanges(10, 4), [[0, 4], [4, 8], [8, 10]])
  assert.deepEqual(chunkRanges(8, 4), [[0, 4], [4, 8]])
  assert.deepEqual(chunkRanges(0, 4), [])
  const big = chunkRanges(25 * 1024 * 1024)
  assert.equal(big[0][1] - big[0][0], CHUNK_BYTES)
  assert.equal(big.at(-1)[1], 25 * 1024 * 1024)
})

// --- ffprobe ---------------------------------------------------------------------------------------------------

const FFPROBE = JSON.stringify({
  streams: [
    { codec_type: 'video', codec_name: 'h264', width: 1920, height: 1080, avg_frame_rate: '60/1', r_frame_rate: '60/1', nb_frames: '900', duration: '15.000000' },
    { codec_type: 'audio', codec_name: 'aac', channels: 2, sample_rate: '48000', duration: '15.021333' },
  ],
  format: { duration: '15.021000', size: '24000000', bit_rate: '12800000' },
})

test('parseFraction', () => {
  assert.equal(parseFraction('60/1'), 60)
  assert.equal(parseFraction('30000/1001').toFixed(3), '29.970')
  assert.equal(parseFraction('0/0'), null)
  assert.equal(parseFraction(''), null)
  assert.equal(parseFraction(undefined), null)
})

test('parseFfprobe : duree, pistes video et audio', () => {
  const p = parseFfprobe(FFPROBE)
  assert.equal(p.durationSec, 15.021)
  assert.equal(p.sizeBytes, 24000000)
  assert.deepEqual(p.video, [{ codec: 'h264', width: 1920, height: 1080, fps: 60, frames: 900, durationSec: 15 }])
  assert.deepEqual(p.audio, [{ codec: 'aac', channels: 2, sampleRate: 48000, durationSec: 15.021333 }])
})

test('parseFfprobe : texte invalide ou sans pistes', () => {
  assert.equal(parseFfprobe('pas du json'), null)
  const p = parseFfprobe('{}')
  assert.deepEqual([p.video, p.audio, p.durationSec], [[], [], null])
})

// --- Verdict ---------------------------------------------------------------------------------------------------

const ENV_OK = { canExportVideo: true, canExportAudio: true, h264: true, aac: true, userAgent: 'x' }
const METRICS = { frames: 900, fps: 60, width: 1920, height: 1080, clipMs: 15000, prepareMs: 800, renderMs: 41000, totalMs: 41800, framesPerSecond: 21.9, realtimeRatio: 2.73, bytes: 24000000, redraws: 3, loadTimeouts: 0, audio: 'mixed' }
const OUTCOME = { ok: true, env: ENV_OK, window: { startMs: 120000, endMs: 135000, durationMs: 15000 }, metrics: METRICS }
const PROBE = parseFfprobe(FFPROBE)

test('judgeClip : un clip conforme reussit sans avertissement', () => {
  const v = judgeClip({ outcome: OUTCOME, probe: { ...PROBE, durationSec: 15.0 } })
  assert.deepEqual(v, { ok: true, failures: [], warnings: [] })
})

test('judgeClip : la duree doit egaler les bornes a une image pres', () => {
  const unPeuPlus = judgeClip({ outcome: OUTCOME, probe: { ...PROBE, durationSec: 15 + 1 / 60 - 0.001 } })
  assert.equal(unPeuPlus.ok, true)
  const deuxImages = judgeClip({ outcome: OUTCOME, probe: { ...PROBE, durationSec: 15 + 2 / 60 } })
  assert.equal(deuxImages.ok, false)
  assert.match(deuxImages.failures[0], /plus d'une image/)
})

test('judgeClip : WebCodecs manquant ou H.264 / AAC refuses', () => {
  const noVideo = judgeClip({ outcome: { ...OUTCOME, env: { ...ENV_OK, canExportVideo: false } }, probe: PROBE })
  assert.ok(noVideo.failures.some((f) => f.includes('VideoEncoder')))
  const noH264 = judgeClip({ outcome: { ...OUTCOME, env: { ...ENV_OK, h264: false } }, probe: PROBE })
  assert.ok(noH264.failures.some((f) => f.includes('H.264')))
  const noAac = judgeClip({ outcome: { ...OUTCOME, env: { ...ENV_OK, aac: false } }, probe: PROBE })
  assert.ok(noAac.failures.some((f) => f.includes('AAC')))
})

test('judgeClip : un rendu en echec est un echec, avec son code', () => {
  const v = judgeClip({ outcome: { ok: false, env: ENV_OK, error: { code: 'scene-timeout', message: 'delai' } }, probe: null })
  assert.equal(v.ok, false)
  assert.match(v.failures[0], /scene-timeout/)
})

test('judgeClip : aucun resultat publie', () => {
  assert.equal(judgeClip({ outcome: null, probe: null }).ok, false)
})

test('judgeClip : sans ffprobe, un avertissement et pas d\'echec', () => {
  const v = judgeClip({ outcome: OUTCOME, probe: null, probeMissing: true })
  assert.equal(v.ok, true)
  assert.match(v.warnings[0], /ffprobe introuvable/)
})

test('judgeClip : cadence, codec, nombre d\'images et taille du fichier', () => {
  const v = judgeClip({
    outcome: OUTCOME,
    probe: { ...PROBE, durationSec: 15, video: [{ codec: 'vp9', width: 1280, height: 720, fps: 30, frames: 450, durationSec: 15 }] },
  })
  assert.equal(v.ok, false)
  assert.equal(v.failures.length, 4)
})

test('judgeClip : le son mixe doit etre dans le fichier, en AAC, calé sur la video', () => {
  const sansAudio = judgeClip({ outcome: OUTCOME, probe: { ...PROBE, durationSec: 15, audio: [] } })
  assert.ok(sansAudio.failures.some((f) => f.includes('piste audio absente')))
  const decale = judgeClip({ outcome: OUTCOME, probe: { ...PROBE, durationSec: 15, audio: [{ codec: 'aac', channels: 2, sampleRate: 48000, durationSec: 15 + AUDIO_SKEW_SEC + 0.1 }] } })
  assert.ok(decale.failures.some((f) => f.includes('son decale')))
  const mauvaisCodec = judgeClip({ outcome: OUTCOME, probe: { ...PROBE, durationSec: 15, audio: [{ codec: 'opus', channels: 2, sampleRate: 48000, durationSec: 15 }] } })
  assert.ok(mauvaisCodec.failures.some((f) => f.includes('opus')))
})

test('judgeClip : un clip muet faute de son est un avertissement, un son refuse est un echec', () => {
  const vide = judgeClip({ outcome: { ...OUTCOME, metrics: { ...METRICS, audio: 'empty' } }, probe: { ...PROBE, durationSec: 15, audio: [] } })
  assert.equal(vide.ok, true)
  assert.ok(vide.warnings.some((w) => w.includes('muet')))
  const refuse = judgeClip({ outcome: { ...OUTCOME, metrics: { ...METRICS, audio: 'refused' } }, probe: { ...PROBE, durationSec: 15, audio: [] } })
  assert.equal(refuse.ok, false)
})

// --- Cadence (regle C.0) -----------------------------------------------------------------------------------------

test('cadenceVerdict : 15 s en moins d\'une minute -> 60 i/s tient', () => {
  assert.deepEqual(cadenceVerdict({ fps: 60, clipMs: 15000, renderMs: 41000 }), { fps: 60, projectedMs: 41000, holds: true })
  assert.equal(cadenceVerdict({ fps: 60, clipMs: 15000, renderMs: 60000 }).holds, false)
})

test('cadenceVerdict : projette un clip d\'une autre duree sur 15 s', () => {
  const c = cadenceVerdict({ fps: 60, clipMs: 8000, renderMs: 20000 })
  assert.equal(c.projectedMs, 37500)
  assert.equal(c.holds, true)
})

test('cadenceVerdict : sans mesure', () => {
  assert.equal(cadenceVerdict(null), null)
  assert.equal(cadenceVerdict({ fps: 60, clipMs: 0, renderMs: 10 }), null)
})

// --- Rapport ---------------------------------------------------------------------------------------------------

test('formatReport : temps, rapport au temps reel, taille, memoire, WebCodecs, duree', () => {
  const options = { ...BASE, window: 'normal' }
  const memory = { count: 20, startWorkingSet: 1.0e9, peakWorkingSet: 3.2e9, peakPrivate: 2.9e9, peakProcess: 1.5e9, peakJsHeap: 3.0e8, peakProcesses: 6 }
  const verdict = judgeClip({ outcome: OUTCOME, probe: { ...PROBE, durationSec: 15 } })
  const text = formatReport({ options, outcome: OUTCOME, probe: { ...PROBE, durationSec: 15 }, memory, verdict, outFile: 'C:\\sortie\\clip.mp4' })
  assert.match(text, /900 images 1920x1080 a 60 i\/s, clip de 15\.0 s/)
  assert.match(text, /rendu en 41\.0 s \(21\.9 images\/s de calcul\), 2\.73 x le temps reel/)
  assert.match(text, /fichier 22\.9 Mio \(12\.8 Mbit\/s\)/)
  assert.match(text, /canExportVideo/)
  assert.match(text, /H\.264 accepte pour ce clip : oui/)
  assert.match(text, /AAC accepte \(48 kHz, stereo\) : oui/)
  assert.match(text, /pic 2\.98 Gio/)
  assert.match(text, /duree 15\.000 s/)
  assert.match(text, /regle C\.0 : 15 s se rendraient en 41\.0 s a 60 i\/s : la cadence tient/)
  assert.match(text, /REUSSI/)
  assert.match(text, /MP4 : C:\\sortie\\clip\.mp4/)
})

test('formatReport : les echecs et les avertissements sont listes', () => {
  const options = { ...BASE, window: 'minimized' }
  const verdict = { ok: false, failures: ['duree hors bornes'], warnings: ['ffprobe introuvable'] }
  const text = formatReport({ options, outcome: { ok: false, env: { ...ENV_OK, h264: false } }, probe: null, probeMissing: true, memory: null, verdict })
  assert.match(text, /ECHEC : duree hors bornes/)
  assert.match(text, /avertissement : ffprobe introuvable/)
  assert.match(text, /H\.264 accepte pour ce clip : NON/)
  assert.match(text, /aucun releve/)
})

// --- Options ---------------------------------------------------------------------------------------------------

test('parseOptions : defauts, duree et debut en secondes', () => {
  const o = parseOptions(['--player', 'joueur-a', '--match', 'match-0001', '--start-sec', '120', '--duration-sec', '15'])
  assert.equal(o.startMs, 120000)
  assert.equal(o.endMs, 135000)
  assert.equal(o.fps, 60)
  assert.equal(o.res, '1080')
  assert.equal(o.rules, 'exact')
  assert.equal(o.window, 'normal')
  assert.equal(o.port, 9333)
  assert.equal(o.title, 'halo_infinite')
})

test('parseOptions : refus', () => {
  assert.throws(() => parseOptions(['--player', 'a']), /--player et --match/)
  assert.throws(() => parseOptions(['--player', 'a', '--match', 'b', '--fps', '24']), /--fps/)
  assert.throws(() => parseOptions(['--player', 'a', '--match', 'b', '--res', '4k']), /--res/)
  assert.throws(() => parseOptions(['--player', 'a', '--match', 'b', '--rules', 'x']), /--rules/)
  assert.throws(() => parseOptions(['--player', 'a', '--match', 'b', '--window', 'x']), /--window/)
  assert.throws(() => parseOptions(['--player', 'a', '--match', 'b', '--duration-sec', '0']), /--duration-sec/)
})

test('parseOptions : les actes en secondes deviennent des millisecondes', () => {
  const o = parseOptions(['--player', 'a', '--match', 'b', '--acts', '125,130.5', '--pov', '1000000000000001'])
  assert.deepEqual(o.actsMs, [125000, 130500])
  assert.equal(o.pov, '1000000000000001')
})
