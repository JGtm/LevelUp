// Harnais measure-clip, partie pure : etat de la page de rendu, adresse, fenetre, memoire WebView2, lecture par
// tranches, ffprobe, verdict. Aucune entree-sortie : testee par measure-clip.test.mjs sans lancer l'application.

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

