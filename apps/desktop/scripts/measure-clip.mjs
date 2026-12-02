// Harnais de mesure C.1 : rend un clip depuis la scene 3D dans la fenetre de l'application de bureau installee,
// par le port de debogage de WebView2 (protocole CDP), et mesure le rendu.
//
// Lance par measure-clip.ps1, qui demarre l'application et la ferme (arret de la coquille, `clean=true`, aucun WAL).
// Usage direct (application deja lancee avec WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS=--remote-debugging-port=<port>) :
//
//   node apps/desktop/scripts/measure-clip.mjs --port 9333 --player <joueur> --match <match>
//        --start-sec 120 --duration-sec 15 [--fps 60] [--res 1080] [--pov <xuid>] [--rules exact|moment]
//        [--window normal|minimized|offscreen] [--ffprobe <chemin>] [--out-dir <dossier>]
//
// La page de rendu est la page de rejeu du match avec `?clip=render&...` (features/match-replay/export/clipRenderContract.ts).
// Etat lu : l'attribut `data-clip-render` de la racine du document : `loading`, `rendering:<n>/<total>`, `done` ou
// `error:<raison>`. Resultat : `window.__clipRenderResult` (mesures, adresse du fichier) et `window.__clipRenderBlob`
// (le MP4, lu par tranches).
//
// Ce que le harnais releve : temps de rendu et rapport au temps reel, taille du fichier, memoire du processus WebView2
// pendant le rendu (releves), presence de WebCodecs H.264 et AAC, puis, avec le ffprobe livre avec l'application, la
// duree reelle du fichier (egale aux bornes a une image pres), la cadence et les pistes video et audio.
//
// La logique pure est exportee et testee par measure-clip.test.mjs sans lancer l'application.

import { execFile } from 'node:child_process'
import { mkdir, stat, writeFile } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { parseArgs, promisify } from 'node:util'
import { pathToFileURL } from 'node:url'

import { appAlive, createRecorder, openCdp, waitForPage } from './smoke-3d.mjs'

const execFileAsync = promisify(execFile)
const sleep = (ms) => new Promise((resolve) => setTimeout(resolve, ms))

export const CLIP_ATTRIBUTE = 'data-clip-render'
/** Pas de lecture de l'etat de la page de rendu, en millisecondes. */
export const POLL_MS = 500
/** Intervalle des releves de memoire, en millisecondes. */
export const MEMORY_SAMPLE_MS = 2000
/** Taille d'une tranche du fichier lue dans la page (octets, avant le base64). */
export const CHUNK_BYTES = 3 * 1024 * 1024
/** Le rendu d'une page de rendu est attendu au plus ce temps apres la navigation, en secondes. */
export const DEFAULT_TIMEOUT_SEC = 1200
/** Ecart toleré entre la duree du fichier et les bornes : une image. */
export const DURATION_TOLERANCE_FRAMES = 1
/** Ecart toleré entre la piste audio et la piste video, en secondes (une trame AAC et son amorce). */
export const AUDIO_SKEW_SEC = 0.2
/** Regle C.0 : 60 i/s si 15 s se rendent en moins d'une minute. */
export const C0_CLIP_MS = 15000
export const C0_BUDGET_MS = 60000

// --- Pur : etat de la page de rendu -------------------------------------------------------------------------

/** `loading` | `rendering:<n>/<total>` | `done` | `error:<raison>` -> {kind, done, total, reason} ; `none` si absent. */
export function parseClipState(text) {
  const raw = String(text ?? '')
  if (raw === '' || raw === '-') return { kind: 'none' }
  if (raw === 'loading') return { kind: 'loading' }
  if (raw === 'done') return { kind: 'done' }
  const rendering = /^rendering:(\d+)\/(\d+)$/.exec(raw)
  if (rendering) return { kind: 'rendering', done: Number(rendering[1]), total: Number(rendering[2]) }
  if (raw.startsWith('error:')) return { kind: 'error', reason: raw.slice('error:'.length) }
  return { kind: 'unknown', raw }
}

/** `done` ou `error:*` : le rendu n'evoluera plus. */
export function isClipTerminal(state) {
  return state.kind === 'done' || state.kind === 'error'
}

/** Ce que le journal affiche d'un etat : le rendu par dixiemes, pour ne pas inonder la sortie. */
export function progressLabel(state, text) {
  if (state.kind !== 'rendering' || !(state.total > 0)) return text
  return `rendering ${Math.floor((state.done / state.total) * 10) * 10} %`
}

// --- Pur : adresse -------------------------------------------------------------------------------------------

/** Adresse de la page de rendu : la page de rejeu du match avec `clip=render` et ses reglages. */
export function buildClipUrl(origin, o) {
  const seg = (s) => encodeURIComponent(s)
  const query = [
    'clip=render',
    `clipStart=${Math.round(o.startMs)}`,
    `clipEnd=${Math.round(o.endMs)}`,
    `clipFps=${o.fps}`,
    `clipRes=${o.res}`,
    `clipRules=${o.rules}`,
  ]
  // Le joueur est cite (JSON) : le routeur lit chaque valeur en JSON, un xuid de seize chiffres resterait un nombre.
  if (o.pov) query.push(`clipPov=${encodeURIComponent(JSON.stringify(o.pov))}`)
  if (o.actsMs && o.actsMs.length > 0) query.push(`clipActs=${o.actsMs.join(',')}`)
  return `${origin}/${seg(o.lang)}/t/${seg(o.title)}/players/${seg(o.player)}/matches/${seg(o.match)}/replay?${query.join('&')}`
}

// --- Pur : fenetre de l'application ---------------------------------------------------------------------------

/** Reglage de fenetre pour la comparaison cachee / hors ecran de C.1 ; `null` : ne rien changer. */
export function windowBoundsFor(mode) {
  switch (mode) {
    case 'minimized':
      return { windowState: 'minimized' }
    case 'offscreen':
      return { windowState: 'normal', left: -4000, top: 0, width: 1280, height: 720 }
    default:
      return null
  }
}

// --- Pur : memoire du processus WebView2 -----------------------------------------------------------------------

/** Sortie JSON de Get-CimInstance (un objet ou une liste) -> liste de lignes normalisees. */
export function parseProcessRows(text) {
  let parsed
  try {
    parsed = JSON.parse(String(text ?? '').trim() || '[]')
  } catch {
    return []
  }
  const list = Array.isArray(parsed) ? parsed : [parsed]
  return list
    .filter((r) => r && Number.isFinite(Number(r.ProcessId)))
    .map((r) => ({
      pid: Number(r.ProcessId),
      parent: Number(r.ParentProcessId ?? 0),
      cmd: String(r.CommandLine ?? ''),
      workingSet: Number(r.WorkingSetSize ?? 0),
      privateBytes: Number(r.PrivatePageCount ?? 0),
    }))
}

/** Le processus navigateur de CETTE application : celui dont la ligne de commande porte le port de debogage. */
export function pickBrowserRoot(rows, port) {
  const flag = `--remote-debugging-port=${port}`
  return rows.find((r) => r.cmd.includes(flag)) ?? null
}

/** Le processus racine et tous ses descendants (rendu, GPU, utilitaires). */
export function descendantsOf(rows, rootPid) {
  const out = new Map()
  const root = rows.find((r) => r.pid === rootPid)
  if (!root) return []
  out.set(root.pid, root)
  let grew = true
  while (grew) {
    grew = false
    for (const r of rows) {
      if (!out.has(r.pid) && out.has(r.parent)) {
        out.set(r.pid, r)
        grew = true
      }
    }
  }
  return [...out.values()]
}

/** Un releve de memoire : somme des processus du navigateur de l'application. `null` si le navigateur n'est pas trouve. */
export function memorySample(rows, port, t, heap = null) {
  const root = pickBrowserRoot(rows, port)
  if (!root) return null
  const procs = descendantsOf(rows, root.pid)
  return {
    t,
    processes: procs.length,
    workingSet: procs.reduce((s, p) => s + p.workingSet, 0),
    privateBytes: procs.reduce((s, p) => s + p.privateBytes, 0),
    biggest: procs.reduce((m, p) => Math.max(m, p.workingSet), 0),
    jsHeap: heap,
  }
}

/** Pic et valeur de depart des releves ; `null` sans releve. */
export function summarizeMemory(samples) {
  if (samples.length === 0) return null
  const max = (key) => samples.reduce((m, s) => Math.max(m, s[key] ?? 0), 0)
  return {
    count: samples.length,
    startWorkingSet: samples[0].workingSet,
    peakWorkingSet: max('workingSet'),
    peakPrivate: max('privateBytes'),
    peakProcess: max('biggest'),
    peakJsHeap: max('jsHeap'),
    peakProcesses: max('processes'),
  }
}

// --- Pur : lecture du fichier par tranches -----------------------------------------------------------------------

/** [debut, fin) de chaque tranche d'un fichier de `total` octets. */
export function chunkRanges(total, chunk = CHUNK_BYTES) {
  const out = []
  for (let a = 0; a < total; a += chunk) out.push([a, Math.min(a + chunk, total)])
  return out
}

// --- Pur : ffprobe -----------------------------------------------------------------------------------------------

/** `60/1` -> 60 ; `0/0`, vide, absent -> null. */
export function parseFraction(text) {
  const m = /^(-?\d+(?:\.\d+)?)\/(\d+(?:\.\d+)?)$/.exec(String(text ?? ''))
  if (!m) return null
  const den = Number(m[2])
  return den === 0 ? null : Number(m[1]) / den
}

const numberOrNull = (v) => {
  const n = Number(v)
  return v === undefined || v === null || v === '' || !Number.isFinite(n) ? null : n
}

/** Sortie JSON de `ffprobe -show_streams -show_format` -> resume {durationSec, sizeBytes, video[], audio[]}. */
export function parseFfprobe(text) {
  let json
  try {
    json = JSON.parse(String(text ?? ''))
  } catch {
    return null
  }
  const streams = Array.isArray(json.streams) ? json.streams : []
  const video = streams
    .filter((s) => s.codec_type === 'video')
    .map((s) => ({
      codec: s.codec_name ?? '',
      width: numberOrNull(s.width),
      height: numberOrNull(s.height),
      fps: parseFraction(s.avg_frame_rate) ?? parseFraction(s.r_frame_rate),
      frames: numberOrNull(s.nb_frames),
      durationSec: numberOrNull(s.duration),
    }))
  const audio = streams
    .filter((s) => s.codec_type === 'audio')
    .map((s) => ({
      codec: s.codec_name ?? '',
      channels: numberOrNull(s.channels),
      sampleRate: numberOrNull(s.sample_rate),
      durationSec: numberOrNull(s.duration),
    }))
  return {
    durationSec: numberOrNull(json.format?.duration),
    sizeBytes: numberOrNull(json.format?.size),
    bitRate: numberOrNull(json.format?.bit_rate),
    video,
    audio,
  }
}

// --- Pur : verdict -------------------------------------------------------------------------------------------------

/**
 * Cadence recommandee par la regle C.0 : 60 i/s si 15 s de clip se rendent en moins d'une minute. Projette la duree
 * mesuree sur 15 s (le rendu est lineaire en nombre d'images). `null` sans mesure.
 */
export function cadenceVerdict(metrics) {
  if (!metrics || !(metrics.clipMs > 0) || !(metrics.renderMs > 0)) return null
  const projectedMs = (metrics.renderMs * C0_CLIP_MS) / metrics.clipMs
  return { fps: metrics.fps, projectedMs, holds: projectedMs < C0_BUDGET_MS }
}

/**
 * Juge le rendu. `probe` : le resume ffprobe (ou `null`), `probeMissing` : pas de ffprobe (avertissement).
 * Echecs : rendu en echec, H.264 ou AAC refuses, duree du fichier hors bornes (plus d'une image), cadence ou codec
 * differents, images en nombre different, piste audio absente quand le son etait mixe.
 * Avertissements : ffprobe absent, clip muet faute de son a mixer.
 */
export function judgeClip({ outcome, probe, probeMissing = false }) {
  const failures = []
  const warnings = []
  if (!outcome) return { ok: false, failures: ['aucun resultat publie par la page de rendu'], warnings }
  if (!outcome.ok) {
    failures.push(`rendu en echec : ${outcome.error?.code ?? '?'} - ${outcome.error?.message ?? ''}`.trim())
  }
  const env = outcome.env
  if (env) {
    if (!env.canExportVideo) failures.push('WebCodecs : VideoEncoder / VideoFrame absents de la fenetre du bureau')
    else if (!env.h264) failures.push('WebCodecs : configuration H.264 refusee')
    if (!env.canExportAudio) failures.push('WebCodecs : AudioEncoder / AudioData absents de la fenetre du bureau')
    else if (!env.aac) failures.push('WebCodecs : piste AAC refusee')
  }
  const m = outcome.metrics
  if (outcome.ok && m) {
    if (m.audio === 'empty') warnings.push('clip muet : rien a mixer sur cette fenetre')
    if (m.audio === 'refused') failures.push('le navigateur a refuse la piste AAC : clip muet')
    if (m.audio === 'none') warnings.push('son non demande')
  }
  if (outcome.ok && m) judgeProbe({ outcome, m, probe, probeMissing, failures, warnings })
  return { ok: failures.length === 0, failures, warnings }
}

function judgeProbe({ outcome, m, probe, probeMissing, failures, warnings }) {
  if (!probe) {
    warnings.push(probeMissing ? 'ffprobe introuvable : duree, cadence et pistes du fichier non verifiees' : 'ffprobe n\'a pas pu lire le fichier : duree, cadence et pistes non verifiees')
    return
  }
  const boundsSec = outcome.window ? (outcome.window.endMs - outcome.window.startMs) / 1000 : m.clipMs / 1000
  const frameSec = 1 / m.fps
  if (probe.durationSec === null) failures.push('ffprobe : duree du fichier illisible')
  else if (Math.abs(probe.durationSec - boundsSec) > DURATION_TOLERANCE_FRAMES * frameSec + 1e-3) {
    failures.push(`duree du fichier ${probe.durationSec.toFixed(3)} s differente des bornes ${boundsSec.toFixed(3)} s de plus d'une image (${(frameSec * 1000).toFixed(1)} ms)`)
  }
  const v = probe.video[0]
  if (!v) failures.push('ffprobe : aucune piste video')
  else {
    if (v.codec !== 'h264') failures.push(`piste video en ${v.codec || '?'} (attendu : h264)`)
    if (v.fps !== null && Math.abs(v.fps - m.fps) > 0.5) failures.push(`cadence du fichier ${v.fps.toFixed(2)} i/s (demandee : ${m.fps})`)
    if (v.frames !== null && Math.abs(v.frames - m.frames) > 1) failures.push(`${v.frames} images dans le fichier (attendu : ${m.frames})`)
    if (v.width !== null && (v.width !== m.width || v.height !== m.height)) failures.push(`image ${v.width}x${v.height} (demandee : ${m.width}x${m.height})`)
  }
  if (m.audio === 'mixed') {
    const a = probe.audio[0]
    if (!a) failures.push('piste audio absente du fichier alors que le son etait mixe')
    else {
      if (a.codec !== 'aac') failures.push(`piste audio en ${a.codec || '?'} (attendu : aac)`)
      const vd = v?.durationSec ?? probe.durationSec
      if (a.durationSec !== null && vd !== null && Math.abs(a.durationSec - vd) > AUDIO_SKEW_SEC) {
        failures.push(`piste audio de ${a.durationSec.toFixed(3)} s pour une video de ${vd.toFixed(3)} s : son decale`)
      }
    }
  } else if (probe.audio.length > 0 && m.audio !== 'mixed') {
    warnings.push('piste audio presente alors que le son n\'etait pas annonce mixe')
  }
}

// --- Pur : rapport -------------------------------------------------------------------------------------------------

const seconds = (ms) => (ms / 1000).toFixed(1)
export const megabytes = (bytes) => (bytes / (1024 * 1024)).toFixed(1)
const gigabytes = (bytes) => (bytes / (1024 * 1024 * 1024)).toFixed(2)
const yesNo = (v) => (v ? 'oui' : 'NON')

function envLines(env) {
  if (!env) return ['  (non releve : la page de rendu n\'a rien publie)']
  return [
    `  VideoEncoder / VideoFrame : ${yesNo(env.canExportVideo)} (canExportVideo)`,
    `  AudioEncoder / AudioData  : ${yesNo(env.canExportAudio)} (canExportAudio)`,
    `  H.264 accepte pour ce clip : ${yesNo(env.h264)}`,
    `  AAC accepte (48 kHz, stereo) : ${yesNo(env.aac)}`,
    `  moteur : ${env.userAgent}`,
  ]
}

function renderLines(m) {
  if (!m) return ['  (pas de mesure)']
  const mbit = m.clipMs > 0 ? ((m.bytes * 8) / (m.clipMs / 1000) / 1_000_000).toFixed(1) : '?'
  const lines = [
    `  ${m.frames} images ${m.width}x${m.height} a ${m.fps} i/s, clip de ${seconds(m.clipMs)} s`,
    `  rendu en ${seconds(m.renderMs)} s (${m.framesPerSecond.toFixed(1)} images/s de calcul), ${m.realtimeRatio.toFixed(2)} x le temps reel`,
    `  preparation (son, encodeur) ${seconds(m.prepareMs)} s ; total ${seconds(m.totalMs)} s`,
    `  fichier ${megabytes(m.bytes)} Mio (${mbit} Mbit/s) ; images reprises ${m.redraws} ; attentes de chargement abandonnees ${m.loadTimeouts}`,
    `  son : ${{ mixed: 'mixe et ecrit', empty: 'rien a mixer', refused: 'refuse par le navigateur', none: 'non demande' }[m.audio] ?? m.audio}`,
  ]
  const c = cadenceVerdict(m)
  if (c) {
    lines.push(`  regle C.0 : 15 s se rendraient en ${seconds(c.projectedMs)} s a ${c.fps} i/s : ${c.holds ? 'la cadence tient (moins d\'une minute)' : 'la cadence ne tient pas (une minute ou plus) : 30 i/s'}`)
  }
  return lines
}

function probeLines(probe, probeMissing) {
  if (!probe) return [`  ${probeMissing ? 'ffprobe introuvable : non verifie' : 'ffprobe n\'a pas lu le fichier : non verifie'}`]
  const v = probe.video[0]
  const a = probe.audio[0]
  return [
    `  duree ${probe.durationSec === null ? '?' : probe.durationSec.toFixed(3)} s`,
    v ? `  video ${v.codec} ${v.width}x${v.height} ${v.fps === null ? '?' : v.fps.toFixed(2)} i/s, ${v.frames ?? '?'} images` : '  video : aucune piste',
    a ? `  audio ${a.codec} ${a.channels ?? '?'} canaux ${a.sampleRate ?? '?'} Hz, ${a.durationSec === null ? '?' : a.durationSec.toFixed(3)} s` : '  audio : aucune piste',
  ]
}

function memoryLines(mem) {
  if (!mem) return ['  aucun releve (processus WebView2 introuvable)']
  return [
    `  ${mem.count} releves, jusqu'a ${mem.peakProcesses} processus WebView2`,
    `  jeu de travail : depart ${gigabytes(mem.startWorkingSet)} Gio, pic ${gigabytes(mem.peakWorkingSet)} Gio (plus gros processus ${gigabytes(mem.peakProcess)} Gio)`,
    `  memoire privee : pic ${gigabytes(mem.peakPrivate)} Gio`,
    mem.peakJsHeap > 0 ? `  tas JavaScript de la page : pic ${megabytes(mem.peakJsHeap)} Mio` : '  tas JavaScript : non releve',
    '  (la memoire de la carte graphique n\'est pas comptee ici)',
  ]
}

/** Le rapport texte. */
export function formatReport({ options, outcome, probe, probeMissing, memory, verdict, notes = [], outFile = '' }) {
  const win = outcome?.window
  const lines = [
    '=== Mesure du rendu d\'un clip ===',
    `Clip : ${win ? `${seconds(win.startMs)} s a ${seconds(win.endMs)} s du film (${seconds(win.durationMs)} s)` : '?'}, ${options.fps} i/s, ${options.res}p, regles ${options.rules}, fenetre ${options.window}`,
    ...(win?.cutByDeath || win?.windowed || win?.extended ? [`Regles du moment : ${[win.windowed && 'garde 20 s', win.cutByDeath && 'arret apres la mort', win.extended && 'allonge a 8 s'].filter(Boolean).join(', ')}`] : []),
    'Navigateur (WebCodecs) :',
    ...envLines(outcome?.env),
    'Rendu :',
    ...renderLines(outcome?.metrics),
    'Fichier (ffprobe) :',
    ...probeLines(probe, probeMissing),
    'Memoire :',
    ...memoryLines(memory),
  ]
  if (outFile) lines.push(`MP4 : ${outFile}`)
  for (const n of notes) lines.push(`Note : ${n}`)
  lines.push('Verdict :')
  if (verdict.ok) lines.push('  REUSSI : rendu termine, fichier conforme')
  for (const f of verdict.failures) lines.push(`  ECHEC : ${f}`)
  for (const w of verdict.warnings) lines.push(`  avertissement : ${w}`)
  return lines.join('\n')
}

// --- Options -------------------------------------------------------------------------------------------------------

export function parseOptions(argv) {
  const { values } = parseArgs({
    args: argv,
    options: {
      port: { type: 'string', default: '9333' },
      player: { type: 'string' },
      match: { type: 'string' },
      title: { type: 'string', default: 'halo_infinite' },
      lang: { type: 'string', default: 'fr' },
      'start-sec': { type: 'string', default: '60' },
      'duration-sec': { type: 'string', default: '15' },
      fps: { type: 'string', default: '60' },
      res: { type: 'string', default: '1080' },
      pov: { type: 'string', default: '' },
      rules: { type: 'string', default: 'exact' },
      acts: { type: 'string', default: '' },
      window: { type: 'string', default: 'normal' },
      timeout: { type: 'string', default: String(DEFAULT_TIMEOUT_SEC) },
      'page-timeout': { type: 'string', default: '240' },
      'app-pid': { type: 'string', default: '' },
      'sample-ms': { type: 'string', default: String(MEMORY_SAMPLE_MS) },
      ffprobe: { type: 'string', default: '' },
      'out-dir': { type: 'string', default: '' },
    },
  })
  if (!values.player || !values.match) throw new Error('--player et --match sont obligatoires')
  const num = (name, v, min = 0) => {
    const n = Number(v)
    if (!Number.isFinite(n) || n < min) throw new Error(`--${name} doit etre un nombre >= ${min} : ${v}`)
    return n
  }
  const fps = num('fps', values.fps)
  if (fps !== 30 && fps !== 60) throw new Error(`--fps vaut 30 ou 60 : ${values.fps}`)
  if (values.res !== '720' && values.res !== '1080') throw new Error(`--res vaut 720 ou 1080 : ${values.res}`)
  if (values.rules !== 'exact' && values.rules !== 'moment') throw new Error(`--rules vaut exact ou moment : ${values.rules}`)
  if (!['normal', 'minimized', 'offscreen'].includes(values.window)) throw new Error(`--window vaut normal, minimized ou offscreen : ${values.window}`)
  const startMs = num('start-sec', values['start-sec']) * 1000
  const durationMs = num('duration-sec', values['duration-sec'], 0.001) * 1000
  const stamp = new Date().toISOString().replace(/[-:]/g, '').replace('T', '-').slice(0, 15)
  return {
    port: num('port', values.port, 1),
    player: values.player,
    match: values.match,
    title: values.title,
    lang: values.lang,
    startMs,
    endMs: startMs + durationMs,
    fps,
    res: values.res,
    pov: values.pov,
    rules: values.rules,
    actsMs: values.acts ? values.acts.split(',').map((s) => Number(s) * 1000).filter(Number.isFinite) : [],
    window: values.window,
    timeoutSec: num('timeout', values.timeout, 1),
    pageTimeoutSec: num('page-timeout', values['page-timeout'], 1),
    appPid: values['app-pid'] ? num('app-pid', values['app-pid'], 1) : 0,
    sampleMs: num('sample-ms', values['sample-ms'], 250),
    ffprobe: values.ffprobe,
    outDir: values['out-dir'] || join(tmpdir(), 'levelup-measure-clip', stamp),
  }
}

// --- Branchement (non teste : demande l'application) -----------------------------------------------------------------

const READ_STATE = `document.location.pathname + '|' + (document.documentElement.getAttribute('${CLIP_ATTRIBUTE}') || '-')`
const READ_OUTCOME = 'JSON.parse(JSON.stringify(window.__clipRenderResult ?? null))'

async function evaluate(cdp, expression, awaitPromise = false) {
  const r = await cdp.send('Runtime.evaluate', { expression, returnByValue: true, awaitPromise })
  if (r.exceptionDetails) throw new Error(r.exceptionDetails.exception?.description ?? r.exceptionDetails.text ?? 'exception dans la page')
  return r.result?.value
}

/** Lit le MP4 publie par la page, par tranches (base64), et l'ecrit. Rend la taille ecrite. */
async function downloadClip(cdp, file, expectedBytes) {
  const total = await evaluate(cdp, 'window.__clipRenderBlob ? window.__clipRenderBlob.size : -1')
  if (!(total > 0)) throw new Error('la page n\'a publie aucun fichier (window.__clipRenderBlob)')
  if (expectedBytes && total !== expectedBytes) throw new Error(`taille du fichier publie ${total} octets, resultat annonce ${expectedBytes}`)
  const parts = []
  for (const [a, b] of chunkRanges(total)) {
    const base64 = await evaluate(
      cdp,
      `(async () => { const buf = new Uint8Array(await window.__clipRenderBlob.slice(${a}, ${b}).arrayBuffer()); let s = ''; for (let i = 0; i < buf.length; i += 32768) s += String.fromCharCode.apply(null, buf.subarray(i, i + 32768)); return btoa(s) })()`,
      true,
    )
    parts.push(Buffer.from(base64, 'base64'))
  }
  const data = Buffer.concat(parts)
  if (data.length !== total) throw new Error(`fichier lu incomplet : ${data.length} / ${total} octets`)
  await writeFile(file, data)
  return data.length
}

/** Un releve de memoire des processus WebView2 de l'application (PowerShell, Get-CimInstance). */
async function readProcessRows() {
  const command = 'Get-CimInstance Win32_Process -Filter "Name=\'msedgewebview2.exe\'" | Select-Object ProcessId,ParentProcessId,CommandLine,WorkingSetSize,PrivatePageCount | ConvertTo-Json -Compress'
  const { stdout } = await execFileAsync('powershell', ['-NoProfile', '-NonInteractive', '-Command', command], { maxBuffer: 16 * 1024 * 1024, timeout: 20000 })
  return parseProcessRows(stdout)
}

/** Releve la memoire tant que `signal.stopped` n'est pas pose. */
async function sampleMemory(cdp, port, samples, intervalMs, state, now, warn) {
  let warned = false
  while (!state.stopped) {
    try {
      const heap = await cdp.send('Runtime.getHeapUsage').then((r) => r.usedSize ?? null, () => null)
      const sample = memorySample(await readProcessRows(), port, now(), heap)
      if (sample) samples.push(sample)
      else if (!warned) {
        warn('processus WebView2 de l\'application introuvable : memoire non releve')
        warned = true
      }
    } catch (err) {
      if (!warned) warn(`releve de memoire impossible : ${err.message}`)
      warned = true
    }
    await sleep(intervalMs)
  }
}

/** ffprobe sur le fichier ; `null` si absent ou illisible. */
async function probeFile(ffprobe, file) {
  if (!ffprobe) return { probe: null, missing: true }
  try {
    await stat(ffprobe)
  } catch {
    return { probe: null, missing: true }
  }
  try {
    const { stdout } = await execFileAsync(ffprobe, ['-v', 'error', '-print_format', 'json', '-show_streams', '-show_format', file], { maxBuffer: 16 * 1024 * 1024, timeout: 60000 })
    return { probe: parseFfprobe(stdout), missing: false }
  } catch (err) {
    console.log(`[measure-clip] ffprobe en echec : ${err.message}`)
    return { probe: null, missing: false }
  }
}

async function applyWindow(cdp, mode, notes) {
  const bounds = windowBoundsFor(mode)
  if (!bounds) return
  try {
    const { windowId } = await cdp.send('Browser.getWindowForTarget')
    await cdp.send('Browser.setWindowBounds', { windowId, bounds })
    notes.push(`fenetre ${mode} appliquee (Browser.setWindowBounds)`)
  } catch (err) {
    notes.push(`fenetre ${mode} NON appliquee (${err.message}) : la mesure est celle de la fenetre normale`)
  }
}

export async function run(options) {
  const recorder = createRecorder()
  const t0 = { value: Date.now() }
  const now = () => Date.now() - t0.value
  const notes = []
  console.log(`[measure-clip] attente de la fenetre de l'application (port de debogage ${options.port})`)
  const { page, origin } = await waitForPage(options.port, options.pageTimeoutSec * 1000, options.appPid)
  console.log(`[measure-clip] application trouvee : ${origin}`)
  const cdp = openCdp(page.webSocketDebuggerUrl, (m) => recorder.feed(m, now()))
  await cdp.opened
  for (const domain of ['Runtime', 'Log', 'Network', 'Page']) await cdp.send(`${domain}.enable`)
  await applyWindow(cdp, options.window, notes)

  const target = buildClipUrl(origin, options)
  const targetPath = new URL(target).pathname
  console.log(`[measure-clip] navigation vers ${targetPath} (clip de ${seconds(options.endMs - options.startMs)} s a ${options.fps} i/s, delai ${options.timeoutSec} s)`)
  recorder.reset()
  t0.value = Date.now()
  const memSamples = []
  const memState = { stopped: false }
  let sampler = null
  let state = { kind: 'none' }
  let lost = ''
  let timedOut = false
  let outcome = null
  let outFile = ''
  let probeResult = { probe: null, missing: true }
  try {
    const nav = await cdp.send('Page.navigate', { url: target })
    if (nav.errorText) throw new Error(`navigation refusee : ${nav.errorText}`)
    sampler = sampleMemory(cdp, options.port, memSamples, options.sampleMs, memState, now, (m) => notes.push(m))
    const deadline = Date.now() + options.timeoutSec * 1000
    let last = ''
    for (;;) {
      if (Date.now() >= deadline) {
        timedOut = true
        break
      }
      await sleep(POLL_MS)
      if (!appAlive(options.appPid)) throw new Error('l\'application s\'est arretee pendant la mesure')
      const raw = String((await evaluate(cdp, READ_STATE)) ?? `|-`)
      const [path, text] = raw.split('|')
      if (path !== targetPath) continue
      state = parseClipState(text)
      const shown = progressLabel(state, text)
      if (shown !== last) {
        console.log(`[measure-clip] ${seconds(now()).padStart(7)} s  ${shown}`)
        last = shown
      }
      if (isClipTerminal(state)) break
    }
    memState.stopped = true
    outcome = await evaluate(cdp, READ_OUTCOME)
    if (state.kind === 'done' && outcome?.ok) {
      await mkdir(options.outDir, { recursive: true })
      outFile = join(options.outDir, `clip-${options.match.slice(0, 8)}-${Math.round(options.startMs / 1000)}s-${options.fps}fps.mp4`)
      const bytes = await downloadClip(cdp, outFile, outcome.bytes)
      console.log(`[measure-clip] MP4 ecrit : ${outFile} (${megabytes(bytes)} Mio)`)
      probeResult = await probeFile(options.ffprobe, outFile)
    }
  } catch (err) {
    lost = err.message
  }
  memState.stopped = true
  if (sampler) await sampler.catch(() => {})
  try {
    cdp.ws.close()
  } catch {
    // connexion deja fermee
  }

  const verdict = judgeClip({ outcome, probe: probeResult.probe, probeMissing: probeResult.missing })
  if (lost) verdict.failures.unshift(lost)
  if (timedOut) verdict.failures.unshift(`delai depasse (${options.timeoutSec} s), dernier etat : ${state.kind === 'rendering' ? `rendering:${state.done}/${state.total}` : state.kind}`)
  if (state.kind === 'error' && !outcome?.error) verdict.failures.push(`etat final : error:${state.reason}`)
  if (recorder.events.exception.length > 0) verdict.failures.push(`${recorder.events.exception.length} exception(s) : ${recorder.events.exception[0].text.split('\n')[0]}`)
  const consoleErrors = recorder.events['console-error'].filter((e) => !(outcome && !outcome.ok && e.text.includes('[clip-render]')))
  if (consoleErrors.length > 0) verdict.failures.push(`${consoleErrors.length} console.error : ${consoleErrors[0].text.split('\n')[0]}`)
  verdict.ok = verdict.failures.length === 0
  const report = formatReport({ options, outcome, probe: probeResult.probe, probeMissing: probeResult.missing, memory: summarizeMemory(memSamples), verdict, notes, outFile })
  console.log('')
  console.log(report)
  const reportFile = join(options.outDir, 'rapport.txt')
  try {
    await mkdir(options.outDir, { recursive: true })
    await writeFile(reportFile, `${report}\n`)
    console.log(`Rapport : ${reportFile}`)
  } catch (err) {
    console.log(`[measure-clip] rapport non ecrit : ${err.message}`)
  }
  return verdict.ok ? 0 : 1
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  let code = 1
  try {
    code = await run(parseOptions(process.argv.slice(2)))
  } catch (err) {
    console.log(`[measure-clip] ECHEC : ${err.message}`)
  }
  process.exitCode = code
  // Filet : si une poignee retient le processus, on sort quand meme apres le rapport.
  setTimeout(() => process.exit(code), 3000).unref()
}
