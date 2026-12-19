// Sonde smoke-3d, rapport : met en forme le verdict, les phases et les constats en texte. Pur.

import { STAGE_ASPECT, scrubIds, weaponFallbacks } from './smoke-3d.pure.mjs'

// --- Pur : rapport ----------------------------------------------------------------------------------------

export const seconds = (ms) => (ms / 1000).toFixed(1)

/** Regroupe les textes identiques : [{text, count, tMs}] dans l'ordre de premiere apparition. */
export function groupEvents(list) {
  const groups = new Map()
  for (const e of list) {
    const g = groups.get(e.text)
    if (g) g.count++
    else groups.set(e.text, { text: e.text, count: 1, tMs: e.tMs })
  }
  return [...groups.values()]
}

function listSection(lines, heading, list, indent = '  ') {
  if (list.length === 0) return
  lines.push(heading)
  for (const g of groupEvents(list)) {
    const [first, ...rest] = g.text.split('\n')
    lines.push(`${indent}[${seconds(g.tMs).padStart(6)} s]${g.count > 1 ? ` (x${g.count})` : ''} ${first}`)
    for (const line of rest) lines.push(`${indent}    ${line.trim()}`)
  }
}

function playbackLines({ judge, shots, sceneNote, playSec }) {
  const lines = [`Lecture (${playSec} s a la vitesse courante) :`]
  if (judge) {
    lines.push(`  horloge du lecteur : de ${seconds(judge.startMs)} s a ${seconds(judge.endMs)} s (+${seconds(judge.advancedMs)} s) : ${judge.ok ? 'avance' : 'ECHEC, ' + judge.reason}`)
  }
  lines.push(`  ${shots} capture(s) de la fenetre${sceneNote ? `, ${sceneNote}` : ''}`)
  return lines
}

/** Section "Donnees de la scene" : roster (identifiants tronques) et cartes de peinture d'armes avec replis. */
function dataLines(data, events) {
  const maps = events['weapon-map'] ?? []
  if (!data && maps.length === 0) return []
  const lines = ['Donnees de la scene :']
  if (data) {
    lines.push(`  roster : ${data.players} joueur(s), ${data.armor} avec armure, ${data.bots} ignore(s) (bots), ${data.warnings.length} avertissement(s)`)
    for (const d of data.details) lines.push(`  ECHEC ${d}`)
    for (const w of data.warnings) lines.push(`  AVERTISSEMENT ${w}`)
  }
  const fallbacks = weaponFallbacks(events)
  lines.push(`  cartes d'armes lues dans la console : ${maps.length}, dont ${fallbacks.length} avec des replis`)
  for (const e of fallbacks) lines.push(`  AVERTISSEMENT arme ${scrubIds(e.label)} : ${e.painted} matiere(s) peinte(s), ${e.fallbacks} repli(s)`)
  return lines
}

/** Section "Boite de la scene" : taille finale, rapport largeur/hauteur, changements de taille apres ready. */
function stageLines(stage) {
  const { summary } = stage
  const lines = ['Boite de la scene :']
  if (summary.width !== null) {
    lines.push(`  taille finale : ${summary.width} x ${summary.height} px, rapport largeur/hauteur ${summary.ratio.toFixed(3)} (16:9 = ${STAGE_ASPECT.toFixed(3)})`)
    lines.push(`  changements de taille apres ready : ${summary.changes} sur ${summary.samples} releve(s)`)
  }
  for (const f of stage.failures) lines.push(`  ECHEC ${f}`)
  for (const w of stage.warnings) lines.push(`  AVERTISSEMENT ${w}`)
  return lines
}

/** Le rapport lisible : phases, exceptions et erreurs avec leur pile, avertissements, verdict. */
export function formatReport({ timeline, events, verdict, finalState, location = '', playback = null, data = null, stage = null }) {
  const lines = []
  lines.push('Phases de chargement (temps depuis la navigation) :')
  if (timeline.length === 0) lines.push('  aucune : la scene n\'a jamais pose son etat')
  for (const row of timeline) {
    lines.push(`  ${row.state.padEnd(36)} vue a ${seconds(row.firstMs).padStart(6)} s, ${seconds(row.totalMs).padStart(6)} s dans l'etat`)
  }
  lines.push(`Etat final : ${finalState}${location ? ` (page ${location})` : ''}`)
  lines.push(...dataLines(data, events))
  if (stage) lines.push(...stageLines(stage))
  if (playback) lines.push(...playbackLines(playback))
  listSection(lines, `Exceptions (${events.exception.length}) :`, events.exception)
  listSection(lines, `console.error (${events['console-error'].length}) :`, events['console-error'])
  const warnings = [...events.http, ...events.network].sort((a, b) => a.tMs - b.tMs)
  listSection(lines, `AVERTISSEMENTS reseau (${warnings.length}) :`, warnings)
  lines.push(verdict.ok ? 'VERDICT : REUSSI' : `VERDICT : ECHEC - ${verdict.reasons.join(' ; ')}`)
  return lines.join('\n')
}

