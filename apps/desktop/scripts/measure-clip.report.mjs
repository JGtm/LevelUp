// Harnais measure-clip, rapport : met en forme les mesures, le fichier et le verdict en texte. Pur.

import { cadenceVerdict } from './measure-clip.pure.mjs'

// --- Pur : rapport -------------------------------------------------------------------------------------------------

export const seconds = (ms) => (ms / 1000).toFixed(1)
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

