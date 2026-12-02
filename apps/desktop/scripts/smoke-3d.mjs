// Sonde de l'essai smoke-3d : ouvre un rejeu en 3D dans la fenetre de l'application de bureau, par le
// port de debogage de WebView2 (protocole CDP), et rend un verdict sur le chargement de la scene.
//
// Lancee par smoke-3d.ps1, qui demarre l'application et la ferme. Usage direct (application deja lancee
// avec WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS=--remote-debugging-port=<port>) :
//
//   node apps/desktop/scripts/smoke-3d.mjs --port 9333 --player <joueur> --match <match> [--title halo_infinite]
//        [--lang fr] [--timeout 180] [--page-timeout 240] [--strict-network] [--app-pid <pid>]
//
// Etat lu : l'attribut `data-it3d-scene-load` de la racine du document, que la scene pose :
// `loading:<phase>`, `ready`, `error`, `error:stalled:<phase>`. Code de sortie 0 (reussi) ou 1.
//
// La logique pure (classement des messages CDP, temps par phase, verdict, rapport) est exportee et testee par
// smoke-3d.test.mjs sans lancer l'application.

import { createHash } from 'node:crypto'
import { mkdir, writeFile } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { parseArgs } from 'node:util'
import { pathToFileURL } from 'node:url'

export const SCENE_ATTRIBUTE = 'data-it3d-scene-load'
/** Pas de lecture de l'etat de la scene, en millisecondes. */
export const POLL_MS = 500
/** Attente apres l'etat final, pour recueillir les exceptions tardives, en millisecondes. */
export const SETTLE_MS = 2000

// --- Pur : etat de la scene -------------------------------------------------------------------------------

/** `ready` ou tout etat `error*` : la scene n'evoluera plus. */
export function isTerminalState(state) {
  return state === 'ready' || state === 'error' || state.startsWith('error:')
}

/** Valeur de l'attribut absente (la scene n'a pas encore monte). */
export const NO_STATE = '-'

/**
 * Releves {t, state} dans l'ordre -> une ligne par etat (hors absence), dans l'ordre de premiere apparition :
 * `firstMs` = premier instant vu, `totalMs` = temps cumule passe dans cet etat (jusqu'au releve suivant d'un
 * autre etat, ou jusqu'a `endMs` pour le dernier).
 */
export function phaseTimeline(samples, endMs) {
  const rows = new Map()
  for (let i = 0; i < samples.length; i++) {
    const { t, state } = samples[i]
    if (state === NO_STATE) continue
    const next = i + 1 < samples.length ? samples[i + 1].t : endMs
    const row = rows.get(state) ?? { state, firstMs: t, totalMs: 0 }
    row.totalMs += Math.max(0, next - t)
    rows.set(state, row)
  }
  return [...rows.values()]
}

// --- Pur : classement des messages CDP --------------------------------------------------------------------

function argText(arg) {
  if (arg.value !== undefined) return String(arg.value)
  return arg.description ?? arg.type ?? ''
}

function exceptionText(details) {
  const text = details.exception?.description ?? details.text ?? 'exception sans texte'
  const frames = details.stackTrace?.callFrames ?? []
  if (details.exception?.description || frames.length === 0) return text
  const pile = frames.map((f) => `    at ${f.functionName || '<anonyme>'} (${f.url}:${f.lineNumber + 1}:${f.columnNumber + 1})`)
  return [text, ...pile].join('\n')
}

/**
 * Ligne de la scene `weapon map (<arme>): N materials painted, M fallbacks` -> {label, painted, fallbacks} ; null sinon.
 * Un repli (M > 0) = une matiere d'arme sans peinture propre : l'arme s'affiche grise.
 */
export function parseWeaponMapLine(text) {
  const m = /weapon map \((.*)\):\s*(\d+) materials? painted,\s*(\d+) fallbacks?/.exec(String(text ?? ''))
  return m ? { label: m[1], painted: Number(m[2]), fallbacks: Number(m[3]) } : null
}

/**
 * Un message CDP {method, params} -> un evenement classe, ou null s'il n'en est pas un.
 *  - `weapon-map`   : console.info de la scene, carte de peinture d'une arme (avertissement si des replis)
 *  - `exception`    : Runtime.exceptionThrown                       (bloquant)
 *  - `console-error`: console.error, ou entree de journal d'erreur  (bloquant)
 *  - `http`         : reponse HTTP >= 400                           (avertissement)
 *  - `network`      : requete echouee, hors annulation             (avertissement)
 * Une entree de journal `network` n'est pas comptee : la meme panne arrive par Network.*, classee en
 * avertissement (sans cela, tout 404 d'une police deviendrait une erreur de console).
 * `urlOf(requestId)` rend l'adresse d'une requete deja vue (ou une chaine vide).
 */
export function classifyMessage(message, urlOf = () => '') {
  const p = message.params ?? {}
  switch (message.method) {
    case 'Runtime.exceptionThrown':
      return { kind: 'exception', text: exceptionText(p.exceptionDetails ?? {}) }
    case 'Runtime.consoleAPICalled': {
      const text = (p.args ?? []).map(argText).join(' ')
      if (p.type === 'error') return { kind: 'console-error', text }
      if (p.type !== 'info' && p.type !== 'log') return null
      const map = parseWeaponMapLine(text)
      return map ? { kind: 'weapon-map', text, ...map } : null
    }
    case 'Log.entryAdded': {
      const entry = p.entry ?? {}
      if (entry.level !== 'error' || entry.source === 'network') return null
      return { kind: 'console-error', text: `${entry.text ?? ''} ${entry.url ?? ''}`.trim() }
    }
    case 'Network.responseReceived': {
      const status = p.response?.status ?? 0
      if (status < 400) return null
      return { kind: 'http', text: `HTTP ${status} ${p.response.url ?? ''}`.trim() }
    }
    case 'Network.loadingFailed':
      if (p.canceled) return null
      return { kind: 'network', text: `${p.errorText ?? 'echec'} ${urlOf(p.requestId)}`.trim() }
    default:
      return null
  }
}

/** Accumule les evenements classes ; garde l'adresse des requetes pour nommer celles qui echouent. */
export function createRecorder() {
  const urls = new Map()
  const events = { exception: [], 'console-error': [], http: [], network: [], 'weapon-map': [] }
  return {
    events,
    /** Oublie ce qui a ete vu (appele juste avant la navigation de l'essai). */
    reset() {
      urls.clear()
      for (const list of Object.values(events)) list.length = 0
    },
    feed(message, tMs) {
      if (message.method === 'Network.requestWillBeSent') {
        urls.set(message.params.requestId, message.params.request?.url ?? '')
        return null
      }
      const event = classifyMessage(message, (id) => urls.get(id) ?? '')
      if (event) events[event.kind].push({ ...event, tMs })
      return event
    },
  }
}

// --- Pur : choix de la page, adresse, verdict -------------------------------------------------------------

/**
 * Dans la liste `/json` du port de debogage, la page de l'application : de type `page`, servie par 127.0.0.1,
 * hors `/desktop/enter` (l'entree qui pose le cookie, avant sa redirection). Rend {page, origin} ou null.
 */
export function pickPage(list) {
  for (const page of list) {
    if (page.type !== 'page') continue
    let url
    try {
      url = new URL(page.url)
    } catch {
      continue
    }
    if (url.protocol !== 'http:' || url.hostname !== '127.0.0.1') continue
    if (url.pathname.startsWith('/desktop/enter')) continue
    return { page, origin: url.origin }
  }
  return null
}

// --- Pur : lecture du rejeu -------------------------------------------------------------------------------

/**
 * Noms accessibles du bouton de lecture du lecteur (`ReplayPlayButton` : le nom dit ce que le clic va faire, donc
 * `Lecture` / `Play` a l'arret et `Pause` en lecture), une entree par langue de config/locales.toml. Le bouton se
 * trouve par son nom, quelle que soit la langue de l'adresse.
 */
export const PLAY_LABELS = ['Lecture', 'Play']
export const PAUSE_LABELS = ['Pause']
/** Texte de l'horloge du lecteur : `3:51 / 7:45` (l'instant tronque a la seconde, puis la duree). */
export const CLOCK_PATTERN = '^\\s*(\\d+(?::\\d{2})?:\\d{2})\\s*/\\s*(\\d+(?::\\d{2})?:\\d{2})\\s*$'
/** Avance minimale de l'horloge sur toute la lecture, en millisecondes. */
export const MIN_ADVANCE_MS = 1000
/** Horloge immobile sur ce dernier laps de la lecture = figee (la plus lente des vitesses change la seconde en 2 s). */
export const FROZEN_TAIL_MS = 6000

const clockMs = (text) => text.split(':').reduce((acc, part) => acc * 60 + Number(part), 0) * 1000

/** `0:03 / 7:44` -> {nowMs, totalMs} ; null si le texte n'est pas l'horloge du lecteur. */
export function parseClock(text) {
  const m = new RegExp(CLOCK_PATTERN).exec(String(text ?? ''))
  return m ? { nowMs: clockMs(m[1]), totalMs: clockMs(m[2]) } : null
}

/**
 * Releves {t, nowMs} de l'horloge pendant la lecture (t en ms depuis le debut de la lecture) -> decision.
 * ECHEC si l'horloge n'a pas avance d'au moins MIN_ADVANCE_MS, ou si elle est immobile depuis FROZEN_TAIL_MS
 * a la fin de la lecture (sauf si elle a atteint la fin du film). Pas de releve = horloge introuvable.
 */
export function judgePlayback(samples, { totalMs = 0 } = {}) {
  const valid = samples.filter((s) => Number.isFinite(s.nowMs))
  if (valid.length === 0) return { ok: false, reason: 'horloge du lecteur introuvable dans la page', startMs: 0, endMs: 0, advancedMs: 0 }
  const startMs = valid[0].nowMs
  const last = valid[valid.length - 1]
  const endMs = last.nowMs
  const advancedMs = endMs - startMs
  const info = { startMs, endMs, advancedMs }
  const ended = totalMs > 0 && endMs >= totalMs - 1000
  if (advancedMs < MIN_ADVANCE_MS && !ended) {
    return { ok: false, reason: `l'horloge du rejeu n'avance pas (${advancedMs} ms de lecture en ${Math.round((last.t - valid[0].t) / 1000)} s)`, ...info }
  }
  if (!ended) {
    let since = last.t
    for (let i = valid.length - 1; i >= 0 && valid[i].nowMs === endMs; i--) since = valid[i].t
    if (last.t - since >= FROZEN_TAIL_MS) {
      return { ok: false, reason: `l'horloge du rejeu est figee depuis ${Math.round((last.t - since) / 1000)} s a ${endMs} ms`, ...info }
    }
  }
  return { ok: true, reason: '', ...info }
}

/** Empreintes des captures de la zone de la scene : image figee si au moins deux captures, toutes identiques a l'octet pres. */
export function sceneFrozen(hashes) {
  return hashes.length >= 2 && hashes.every((h) => h === hashes[0])
}

/**
 * La zone de la scene (rectangle du viewport {x, y, width, height}) est-elle entierement dans la fenetre `vp`
 * ({width, height}) ? Une scene plus haute ou plus large que la fenetre ne peut pas l'etre : elle est alors
 * bien placee quand son coin haut gauche est au coin de la fenetre.
 */
export function sceneInView(rect, vp, tol = 1) {
  if (!rect) return false
  const fits = rect.width <= vp.width + tol && rect.height <= vp.height + tol
  if (!fits) return Math.abs(rect.x) <= tol && Math.abs(rect.y) <= tol
  return rect.x >= -tol && rect.y >= -tol && rect.x + rect.width <= vp.width + tol && rect.y + rect.height <= vp.height + tol
}

/** Alignement du defilement qui ramene la scene : centree si elle tient dans la fenetre, calee en haut sinon. */
export function scrollBlockFor(rect, vp) {
  return rect.height <= vp.height ? 'center' : 'start'
}

/**
 * Le clip de Page.captureScreenshot (coordonnees du document) pour la zone de la scene, rogne a la fenetre : une zone qui
 * deborde de la fenetre ne se capture pas hors ecran. Rend null si rien n'est visible.
 */
export function sceneClip(rect, vp, scroll) {
  const x = Math.max(rect.x, 0)
  const y = Math.max(rect.y, 0)
  const width = Math.min(rect.x + rect.width, vp.width) - x
  const height = Math.min(rect.y + rect.height, vp.height) - y
  if (width <= 0 || height <= 0) return null
  return { x: x + scroll.x, y: y + scroll.y, width, height, scale: 1 }
}

/** Instants des captures, en secondes depuis le depart de la lecture : 0, puis tous les `everySec` jusqu'a `playSec`. */
export function shotSchedule(playSec, everySec) {
  const times = []
  for (let s = 0; s <= playSec; s += everySec) times.push(s)
  return times
}

/** `t00.png`, `t03.png`... : le nom porte l'instant de la capture, en secondes de lecture. */
export function shotName(sec) {
  return `t${String(Math.round(sec)).padStart(2, '0')}.png`
}

// --- Pur : controle des donnees de la scene ---------------------------------------------------------------

/** Route du roster que la scene lit (servie sous la meme origine, la session de la page y suffit). */
export const spartansPath = (match) => `/api/v1/scene3d/api/matches/${encodeURIComponent(match)}/spartans`

/** Un identifiant de joueur ne sort jamais en entier : les 4 derniers chiffres seulement. */
export function maskXuid(id) {
  const digits = String(id ?? '').replace(/\D/g, '')
  return digits ? `...${digits.slice(-4)}` : '(sans identifiant)'
}

/** Tout nombre de 8 chiffres ou plus d'un texte libre (raison, statut) est reduit a ses 4 derniers chiffres. */
export function scrubIds(text) {
  return String(text ?? '').replace(/\d{8,}/g, (digits) => `...${digits.slice(-4)}`)
}

/** Raisons de `status: "default"` qui ne sont pas un defaut des donnees : un bot, ou un joueur dont l'apparence est cachee ou absente. */
const IGNORED_REASON = 'bot'
const WARNING_REASONS = new Set(['private', 'no_armor'])

/**
 * Classe un joueur du roster (`{xuid, status: "armor"|"default", reason?}`, xuid vide pour un bot) :
 *  - `ok`      : status `armor`
 *  - `ignored` : reason `bot` ; reason `unknown_player` avec un xuid vide ou non numerique (un bot vu comme `bid(...)`)
 *  - `warning` : reason `private` ou `no_armor` (le joueur masque son apparence ou n'en a pas : legitime)
 *  - `failure` : tout le reste (`api_error`, `no_token`, `capability_missing`, `unknown_player` d'un vrai xuid, raison inconnue)
 */
export function classifySpartan(p) {
  if (p.status === 'armor') return 'ok'
  if (p.reason === IGNORED_REASON) return 'ignored'
  if (p.reason === 'unknown_player' && !/^\d+$/.test(String(p.xuid ?? '').trim())) return 'ignored'
  if (WARNING_REASONS.has(p.reason)) return 'warning'
  return 'failure'
}

const spartanLine = (p) => {
  const why = [`status ${JSON.stringify(scrubIds(p.status ?? null))}`]
  if (typeof p.reason === 'string' && p.reason) why.push(`reason ${JSON.stringify(scrubIds(p.reason).slice(0, 60))}`)
  return `joueur ${maskXuid(p.xuid)} : ${why.join(', ')}`
}

/**
 * Reponse du roster {status, text} (statut HTTP et corps) -> controle. ECHEC si le roster est absent ou vide
 * (`players: []` : armures et armes grises), ou si un joueur est en echec (voir classifySpartan).
 * Rend {ok, failures (resumes, pour le verdict), details (une ligne par echec, identifiants tronques),
 * warnings (une ligne par avertissement), players, bots (ignores), armor}.
 */
export function checkSpartans({ status, text }) {
  const none = { players: 0, bots: 0, armor: 0, warnings: [] }
  const fail = (headline) => ({ ok: false, failures: [headline], details: [headline], ...none })
  if (status !== 200) return fail(`roster de la scene : HTTP ${status}`)
  let body
  try {
    body = JSON.parse(text)
  } catch {
    return fail('roster de la scene : reponse qui n\'est pas du JSON')
  }
  const players = Array.isArray(body?.players) ? body.players : null
  if (!players) return fail('roster de la scene : pas de liste `players` dans la reponse')
  if (players.length === 0) return fail('roster de la scene vide (`players: []`) : armures et armes grises, le roster manque au match enregistre')
  const byClass = { ok: [], ignored: [], warning: [], failure: [] }
  for (const p of players) byClass[classifySpartan(p)].push(p)
  const info = { players: players.length, bots: byClass.ignored.length, armor: byClass.ok.length, warnings: byClass.warning.map(spartanLine) }
  if (byClass.failure.length === 0) return { ok: true, failures: [], details: [], ...info }
  const counted = players.length - byClass.ignored.length
  return {
    ok: false,
    failures: [`${byClass.failure.length} joueur(s) sur ${counted} sans armure pour une raison anormale`],
    details: byClass.failure.map(spartanLine),
    ...info,
  }
}

// --- Pur : boite de la scene ------------------------------------------------------------------------------

/** La boite que la scene remplit (`SceneMount`) : sa taille est ce que `fitStageBox` decide, au 16:9. */
export const STAGE_SELECTOR = '[data-testid="scene3d-mount"]'
/** Pas et duree du releve de la boite apres `ready`, en millisecondes. */
export const STAGE_POLL_MS = 200
export const STAGE_WATCH_MS = 3000
/** Proportions attendues (largeur sur hauteur) et ecart relatif tolere. */
export const STAGE_ASPECT = 16 / 9
export const STAGE_ASPECT_TOL = 0.02
/** Ecart de taille, en px, en dessous duquel la boite est dite inchangee. */
export const STAGE_SIZE_TOL = 1
/** Nombre de changements de taille toleres apres `ready` (un ajustement final, pas un rebond). */
export const STAGE_MAX_CHANGES = 1

const sizeDiffers = (a, b) => Math.abs(a.width - b.width) > STAGE_SIZE_TOL || Math.abs(a.height - b.height) > STAGE_SIZE_TOL

/** Nombre de changements de taille dans la suite de boites, chacun mesure depuis la derniere taille retenue. */
export function countSizeChanges(boxes) {
  let changes = 0
  let anchor = boxes[0]
  for (const box of boxes.slice(1)) {
    if (!sizeDiffers(anchor, box)) continue
    changes++
    anchor = box
  }
  return changes
}

/** La boite remplit-elle toute la largeur offerte (a `STAGE_SIZE_TOL` px pres) ? Faux si la largeur offerte est inconnue. */
const widthBound = (box) => Number.isFinite(box.offeredWidth) && box.width >= box.offeredWidth - STAGE_SIZE_TOL

/**
 * Releves {t, box} de la boite de la scene (box : {width, height, offeredWidth?} en px, ou null si elle est absente de la
 * page) -> {ok, failures, warnings, summary}. `summary` : {samples, width, height, ratio, changes} de la derniere boite.
 * ECHEC si la boite est absente d'un releve, si sa taille change plus de STAGE_MAX_CHANGES fois (le rebond), ou si ses
 * proportions s'ecartent du 16:9 de plus de STAGE_ASPECT_TOL. Exception : une boite plus BASSE que le 16:9 alors qu'elle
 * remplit la largeur offerte n'est qu'un avertissement (`fitStageBox` : la largeur offerte est une borne dure).
 */
export function judgeStageBox(samples) {
  const summary = { samples: samples.length, width: null, height: null, ratio: null, changes: 0 }
  const failures = []
  const warnings = []
  const boxes = samples.map((s) => s.box)
  const absent = boxes.filter((b) => !b).length
  if (samples.length === 0) failures.push('boite de la scene : aucun releve')
  else if (absent > 0) failures.push(`boite de la scene introuvable dans la page (${absent} releve(s) sur ${samples.length} sans boite)`)
  if (failures.length > 0) return { ok: false, failures, warnings, summary }
  const last = boxes[boxes.length - 1]
  summary.changes = countSizeChanges(boxes)
  Object.assign(summary, { width: last.width, height: last.height, ratio: last.height > 0 ? last.width / last.height : 0 })
  if (summary.changes > STAGE_MAX_CHANGES) failures.push(`la boite de la scene change de taille ${summary.changes} fois apres ready (rebond ; ${STAGE_MAX_CHANGES} au plus)`)
  const deviation = summary.ratio / STAGE_ASPECT - 1
  if (!(Math.abs(deviation) <= STAGE_ASPECT_TOL)) {
    const text = `proportions de la boite ${last.width} x ${last.height} : ${summary.ratio.toFixed(3)} au lieu de 16:9 (${STAGE_ASPECT.toFixed(3)}), ecart ${(deviation * 100).toFixed(1)} %`
    if (deviation > 0 && widthBound(last)) warnings.push(`${text} ; boite plus basse, bornee par la largeur offerte`)
    else failures.push(text)
  }
  return { ok: failures.length === 0, failures, warnings, summary }
}

/** Cartes de peinture d'armes avec au moins un repli : [{label, fallbacks, ...}]. */
export const weaponFallbacks = (events) => (events['weapon-map'] ?? []).filter((e) => e.fallbacks > 0)

/** Adresse du rejeu en 3D. */
export function buildReplayUrl(origin, { lang, title, player, match }) {
  const seg = (s) => encodeURIComponent(s)
  return `${origin}/${seg(lang)}/t/${seg(title)}/players/${seg(player)}/matches/${seg(match)}/replay?view=3d`
}

/**
 * Verdict. ECHEC si l'etat final n'est pas `ready`, ou si une exception ou un console.error est survenu ;
 * les avertissements reseau ne comptent qu'avec `strictNetwork`.
 * `lostReason` : la connexion ou l'application a disparu avant la fin.
 * `playbackFailures` : ce que la lecture a constate (bouton introuvable, horloge qui n'avance pas, image figee).
 * `dataFailures` : ce que le controle des donnees de la scene a constate (roster vide, joueur sans armure).
 * `stageFailures` : ce que le controle de la boite de la scene a constate (rebond, proportions, boite absente).
 */
export function computeVerdict({ finalState, timedOut = false, lostReason = '', events, strictNetwork = false, playbackFailures = [], dataFailures = [], stageFailures = [] }) {
  const reasons = []
  if (lostReason) reasons.push(lostReason)
  if (finalState !== 'ready') {
    if (timedOut) reasons.push(`delai depasse, dernier etat de la scene : ${finalState}`)
    else if (!lostReason) reasons.push(`etat final de la scene : ${finalState} (attendu : ready)`)
  }
  reasons.push(...dataFailures, ...stageFailures, ...playbackFailures)
  if (events.exception.length > 0) reasons.push(`${events.exception.length} exception(s)`)
  if (events['console-error'].length > 0) reasons.push(`${events['console-error'].length} console.error`)
  if (strictNetwork) {
    const n = events.http.length + events.network.length
    if (n > 0) reasons.push(`${n} avertissement(s) reseau (-StrictNetwork)`)
  }
  return { ok: reasons.length === 0, reasons }
}

// --- Pur : rapport ----------------------------------------------------------------------------------------

const seconds = (ms) => (ms / 1000).toFixed(1)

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

// --- Branchement CDP (non teste : demande l'application) ---------------------------------------------------

const sleep = (ms) => new Promise((resolve) => setTimeout(resolve, ms))

export function appAlive(pid) {
  if (!pid) return true
  try {
    process.kill(pid, 0)
    return true
  } catch (err) {
    return err.code === 'EPERM'
  }
}

export async function waitForPage(port, timeoutMs, pid) {
  const deadline = Date.now() + timeoutMs
  let lastError = 'aucune reponse'
  while (Date.now() < deadline) {
    if (!appAlive(pid)) throw new Error('l\'application s\'est arretee avant d\'avoir ouvert sa fenetre')
    try {
      const list = await (await fetch(`http://127.0.0.1:${port}/json`)).json()
      const found = pickPage(list)
      if (found) return found
      lastError = 'aucune page servie par 127.0.0.1'
    } catch (err) {
      lastError = String(err.cause?.code ?? err.cause?.errors?.[0]?.code ?? err.message)
    }
    await sleep(POLL_MS)
  }
  throw new Error(`delai depasse (${Math.round(timeoutMs / 1000)} s) : page de l'application introuvable sur le port ${port} (${lastError})`)
}

export function openCdp(url, onMessage) {
  const ws = new WebSocket(url)
  const pending = new Map()
  let nextId = 0
  let closedReason = ''
  const failPending = (reason) => {
    closedReason = reason
    for (const { reject } of pending.values()) reject(new Error(reason))
    pending.clear()
  }
  ws.onmessage = (ev) => {
    const m = JSON.parse(ev.data)
    if (m.id && pending.has(m.id)) {
      const { resolve, reject } = pending.get(m.id)
      pending.delete(m.id)
      if (m.error) reject(new Error(`${m.error.message ?? 'erreur CDP'}`))
      else resolve(m.result ?? {})
      return
    }
    onMessage(m)
  }
  const opened = new Promise((resolve, reject) => {
    ws.onopen = resolve
    ws.onerror = () => {
      failPending('connexion au port de debogage impossible ou perdue')
      reject(new Error(closedReason))
    }
  })
  ws.onclose = () => failPending('connexion au port de debogage perdue (application fermee ?)')
  return {
    opened,
    ws,
    get closedReason() {
      return closedReason
    },
    send(method, params = {}) {
      if (closedReason) return Promise.reject(new Error(closedReason))
      return new Promise((resolve, reject) => {
        const id = ++nextId
        pending.set(id, { resolve, reject })
        ws.send(JSON.stringify({ id, method, params }))
      })
    },
  }
}

const READ_STATE = `document.location.pathname + '|' + (document.documentElement.getAttribute('${SCENE_ATTRIBUTE}') || '${NO_STATE}')`

/**
 * Lu dans la page : le bouton de lecture (par son nom accessible), l'horloge du lecteur (le texte `m:ss / m:ss`) et
 * la zone de la scene (le plus grand <canvas> visible : la mini-carte 2D est plus petite). Les coordonnees du bouton
 * sont celles du viewport (Input.dispatchMouseEvent), celles de la scene y ajoutent le defilement (Page.captureScreenshot).
 */
const SCENE_CANVAS = `[...document.querySelectorAll('canvas')]
  .map((c) => ({ c, r: c.getBoundingClientRect() }))
  .filter(({ r }) => r.width > 0 && r.height > 0)
  .sort((a, b) => b.r.width * b.r.height - a.r.width * a.r.height)[0]?.c`

const PROBE_PAGE = `(() => {
  const labels = ${JSON.stringify({ play: PLAY_LABELS, pause: PAUSE_LABELS })}
  const rect = (el) => { const r = el.getBoundingClientRect(); return { x: r.x, y: r.y, width: r.width, height: r.height } }
  const shown = (el) => { const r = el.getBoundingClientRect(); return r.width > 0 && r.height > 0 }
  const buttons = [...document.querySelectorAll('button[aria-label]')].filter(shown)
  const named = (names) => buttons.find((b) => names.includes(b.getAttribute('aria-label')))
  const play = named(labels.play)
  const pause = named(labels.pause)
  const pattern = new RegExp(${JSON.stringify(CLOCK_PATTERN)})
  const clock = [...document.querySelectorAll('span')].map((e) => e.textContent).find((t) => pattern.test(t || ''))
  const canvas = ${SCENE_CANVAS}
  return {
    viewport: { width: document.documentElement.clientWidth, height: document.documentElement.clientHeight },
    play: play ? { disabled: play.disabled, rect: rect(play) } : null,
    playing: Boolean(pause),
    clock: clock ?? '',
    scene: canvas ? { ...rect(canvas), scrollX: window.scrollX, scrollY: window.scrollY } : null,
  }
})()`

const SCROLL_TO_PLAY = `[...document.querySelectorAll('button[aria-label]')]
  .find((b) => ${JSON.stringify(PLAY_LABELS)}.includes(b.getAttribute('aria-label')))?.scrollIntoView({ block: 'center' })`

const probePage = async (cdp) => (await cdp.send('Runtime.evaluate', { expression: PROBE_PAGE, returnByValue: true })).result?.value

/** Clic de souris comme le ferait l'utilisateur : le pointeur arrive sur le bouton, appuie, relache. */
async function clickAt(cdp, x, y) {
  await cdp.send('Input.dispatchMouseEvent', { type: 'mouseMoved', x, y })
  await cdp.send('Input.dispatchMouseEvent', { type: 'mousePressed', x, y, button: 'left', buttons: 1, clickCount: 1 })
  await cdp.send('Input.dispatchMouseEvent', { type: 'mouseReleased', x, y, button: 'left', buttons: 0, clickCount: 1 })
}

/** Lance la lecture si elle ne court pas deja (lecture automatique) : clic sur le bouton de lecture. Rend une note. */
async function startPlayback(cdp) {
  const deadline = Date.now() + 10000
  for (;;) {
    const probe = await probePage(cdp)
    if (probe?.playing && !probe.play) return 'lecture deja en cours (lecture automatique), pas de clic'
    if (probe?.play && !probe.play.disabled) {
      await cdp.send('Runtime.evaluate', { expression: SCROLL_TO_PLAY })
      const { x, y, width, height } = (await probePage(cdp)).play.rect
      await clickAt(cdp, x + width / 2, y + height / 2)
      const confirmBy = Date.now() + 5000
      while (Date.now() < confirmBy) {
        await sleep(250)
        if ((await probePage(cdp))?.playing) return 'clic sur le bouton de lecture'
      }
      throw new Error("le clic sur le bouton de lecture n'a pas lance la lecture (le bouton ne passe pas a Pause)")
    }
    if (Date.now() >= deadline) {
      throw new Error('bouton de lecture introuvable ou inactif dans la page (noms essayes : ' + PLAY_LABELS.join(', ') + ')')
    }
    await sleep(250)
  }
}

/**
 * Ramene la scene (le plus grand canvas) dans la fenetre, puis verifie qu'elle y est entierement ; sinon defile de
 * nouveau (quelques essais : le defilement peut etre anime ou gagne par une mise en page qui bouge).
 * Rend la derniere sonde et `inView`.
 */
async function bringSceneIntoView(cdp) {
  let probe = await probePage(cdp)
  for (let attempt = 0; attempt < 4; attempt++) {
    if (!probe?.scene) return { probe, inView: false }
    if (sceneInView(probe.scene, probe.viewport)) return { probe, inView: true }
    const block = scrollBlockFor(probe.scene, probe.viewport)
    await cdp.send('Runtime.evaluate', {
      expression: `(${SCENE_CANVAS})?.scrollIntoView({ block: '${block}', inline: 'nearest', behavior: 'instant' })`,
    })
    await sleep(200)
    probe = await probePage(cdp)
  }
  return { probe, inView: Boolean(probe?.scene) && sceneInView(probe.scene, probe.viewport) }
}

/**
 * Controle des donnees de la scene, fait DANS la page (la session y est) : le roster que la scene lit.
 * Une panne du controle (fetch refuse, exception) est un echec, pas un silence.
 */
async function checkSceneData(cdp, match) {
  const expression = `(async () => {
    const r = await fetch(${JSON.stringify(spartansPath(match))}, { credentials: 'same-origin' })
    return { status: r.status, text: await r.text() }
  })()`
  try {
    const r = await cdp.send('Runtime.evaluate', { expression, awaitPromise: true, returnByValue: true })
    if (r.exceptionDetails) throw new Error(scrubIds(r.exceptionDetails.exception?.description ?? r.exceptionDetails.text))
    return checkSpartans(r.result.value)
  } catch (err) {
    if (cdp.closedReason) throw err
    const headline = `controle du roster impossible : ${err.message}`
    return { ok: false, failures: [headline], details: [headline], players: 0, bots: 0, armor: 0, warnings: [] }
  }
}

/**
 * Taille de la boite de la scene (en px CSS) et largeur que son parent lui offre ; null si la boite est absente.
 * La boite est le parent du point de montage (`SceneMount`), son parent est le conteneur qui offre la largeur.
 */
const PROBE_STAGE = `(() => {
  const mount = document.querySelector(${JSON.stringify(STAGE_SELECTOR)})
  const box = mount?.parentElement
  if (!box) return null
  const r = box.getBoundingClientRect()
  return { width: r.width, height: r.height, offeredWidth: box.parentElement?.clientWidth ?? NaN }
})()`

/** Un releve {t, box} de la boite de la scene ; t en ms depuis la navigation. */
async function sampleStage(cdp, t) {
  const r = await cdp.send('Runtime.evaluate', { expression: PROBE_STAGE, returnByValue: true })
  return { t, box: r.result?.value ?? null }
}

/** Releve la boite de la scene toutes les STAGE_POLL_MS pendant STAGE_WATCH_MS, avant le clic de lecture. */
async function watchStageBox(cdp, samples, now) {
  const end = Date.now() + STAGE_WATCH_MS
  while (Date.now() < end) {
    await sleep(STAGE_POLL_MS)
    samples.push(await sampleStage(cdp, now()))
  }
}

const capture = async (cdp, params = {}) => (await cdp.send('Page.captureScreenshot', { format: 'png', ...params })).data

/**
 * Regarde la lecture playSec secondes : captures de la fenetre (tNN.png dans outDir), releves de l'horloge du lecteur
 * et empreintes de la zone de la scene. Rend ce qu'il faut au rapport et les echecs constates.
 */
async function watchPlayback(cdp, { playSec, shotEverySec, outDir, stageSamples, now }) {
  await mkdir(outDir, { recursive: true })
  const note = await startPlayback(cdp)
  console.log(`[smoke-3d] lecture : ${note} (${playSec} s)`)
  const schedule = shotSchedule(playSec, shotEverySec)
  const samples = []
  const hashes = []
  let nextShot = 0
  let shots = 0
  let totalMs = 0
  let noScene = false
  let outOfView = 0
  const start = Date.now()
  for (;;) {
    const elapsed = (Date.now() - start) / 1000
    if (nextShot < schedule.length && elapsed >= schedule[nextShot]) {
      // Le clic sur Lecture, ou une mise en page qui bouge, fait defiler la page : la scene revient d'abord a l'ecran.
      const { probe: view, inView } = await bringSceneIntoView(cdp)
      await writeFile(join(outDir, shotName(schedule[nextShot])), Buffer.from(await capture(cdp), 'base64'))
      shots++
      stageSamples.push(await sampleStage(cdp, now()))
      const clip = view?.scene ? sceneClip(view.scene, view.viewport, { x: view.scene.scrollX, y: view.scene.scrollY }) : null
      if (clip) {
        hashes.push(createHash('sha1').update(await capture(cdp, { clip })).digest('hex'))
        if (!inView) outOfView++
      } else noScene = true
      nextShot++
    }
    const clock = parseClock((await probePage(cdp))?.clock)
    if (clock) totalMs = clock.totalMs
    samples.push({ t: Date.now() - start, nowMs: clock ? clock.nowMs : NaN })
    if (elapsed >= playSec && nextShot >= schedule.length) break
    await sleep(250)
  }
  const judge = judgePlayback(samples, { totalMs })
  const failures = []
  if (!judge.ok) failures.push(judge.reason)
  const frozen = sceneFrozen(hashes)
  if (frozen) failures.push(`image de la scene figee : ${hashes.length} captures identiques a l'octet pres`)
  const sceneNote = noScene
    ? 'zone de la scene introuvable (comparaison des images sautee)'
    : `${hashes.length} zone(s) de scene comparee(s), ${frozen ? 'FIGEES' : 'image mobile'}${outOfView > 0 ? `, ${outOfView} capture(s) avec la scene PAS entierement dans la fenetre` : ''}`
  return { judge, failures, shots, sceneNote, playSec }
}

export async function run(options) {
  const { port, timeoutSec, pageTimeoutSec, strictNetwork, appPid, playSec, shotEverySec, outDir } = options
  const recorder = createRecorder()
  const t0 = { value: Date.now() }
  const now = () => Date.now() - t0.value

  console.log(`[smoke-3d] attente de la fenetre de l'application (port de debogage ${port})`)
  const { page, origin } = await waitForPage(port, pageTimeoutSec * 1000, appPid)
  console.log(`[smoke-3d] application trouvee : ${origin}`)

  const cdp = openCdp(page.webSocketDebuggerUrl, (m) => recorder.feed(m, now()))
  await cdp.opened
  for (const domain of ['Runtime', 'Log', 'Network', 'Page']) await cdp.send(`${domain}.enable`)

  const target = buildReplayUrl(origin, options)
  const targetPath = new URL(target).pathname
  console.log(`[smoke-3d] navigation vers ${targetPath}?view=3d (delai ${timeoutSec} s)`)
  recorder.reset()
  t0.value = Date.now()
  const samples = []
  let finalState = NO_STATE
  let location = ''
  let timedOut = false
  let lostReason = ''
  let playback = null
  const playbackFailures = []
  const dataFailures = []
  const stageSamples = []
  let data = null
  try {
    const nav = await cdp.send('Page.navigate', { url: target })
    if (nav.errorText) throw new Error(`navigation refusee : ${nav.errorText}`)
    const deadline = Date.now() + timeoutSec * 1000
    let last = ''
    for (;;) {
      if (Date.now() >= deadline) {
        timedOut = true
        break
      }
      await sleep(POLL_MS)
      if (!appAlive(appPid)) throw new Error('l\'application s\'est arretee pendant l\'essai')
      const r = await cdp.send('Runtime.evaluate', { expression: READ_STATE, returnByValue: true })
      const [path, state] = String(r.result?.value ?? `|${NO_STATE}`).split('|')
      location = path
      // Tant que le document est encore l'ancien (avant la navigation), son etat ne compte pas.
      if (path !== targetPath) continue
      samples.push({ t: now(), state })
      finalState = state
      if (state !== last) {
        console.log(`[smoke-3d] ${seconds(now()).padStart(6)} s  ${state}`)
        last = state
      }
      if (isTerminalState(state)) {
        // La boite se releve des l'etat ready : un rebond pendant l'attente qui suit compterait sinon pour rien.
        if (state === 'ready') stageSamples.push(await sampleStage(cdp, now()))
        await sleep(SETTLE_MS)
        break
      }
    }
    // La scene est prete : on controle ses donnees, puis on la regarde tourner, avant tout verdict.
    if (finalState === 'ready') {
      data = await checkSceneData(cdp, options.match)
      dataFailures.push(...data.failures)
      console.log(`[smoke-3d] donnees de la scene : ${data.ok ? 'roster complet' : 'ECHEC'}`)
    }
    if (finalState === 'ready') await watchStageBox(cdp, stageSamples, now)
    if (finalState === 'ready' && playSec > 0) {
      try {
        playback = await watchPlayback(cdp, { playSec, shotEverySec, outDir, stageSamples, now })
        playbackFailures.push(...playback.failures)
      } catch (err) {
        if (cdp.closedReason) throw err
        playbackFailures.push(err.message)
      }
    }
  } catch (err) {
    lostReason = err.message
  }
  const endMs = now()
  try {
    cdp.ws.close()
  } catch {
    // connexion deja fermee
  }

  const stage = stageSamples.length > 0 ? judgeStageBox(stageSamples) : null
  const verdict = computeVerdict({ finalState, timedOut, lostReason, events: recorder.events, strictNetwork, playbackFailures, dataFailures, stageFailures: stage?.failures ?? [] })
  console.log('')
  console.log(formatReport({ timeline: phaseTimeline(samples, endMs), events: recorder.events, verdict, finalState, location, playback, data, stage }))
  if (playback) console.log('Captures : ' + outDir)
  return verdict.ok ? 0 : 1
}

export function parseOptions(argv) {
  const { values } = parseArgs({
    args: argv,
    options: {
      port: { type: 'string', default: '9333' },
      player: { type: 'string' },
      match: { type: 'string' },
      title: { type: 'string', default: 'halo_infinite' },
      lang: { type: 'string', default: 'fr' },
      timeout: { type: 'string', default: '180' },
      'page-timeout': { type: 'string', default: '240' },
      'strict-network': { type: 'boolean', default: false },
      'app-pid': { type: 'string', default: '' },
      'play-sec': { type: 'string', default: '15' },
      'shot-every-sec': { type: 'string', default: '3' },
      'out-dir': { type: 'string', default: '' },
    },
  })
  if (!values.player || !values.match) throw new Error('--player et --match sont obligatoires')
  const num = (name, v) => {
    const n = Number(v)
    if (!Number.isFinite(n) || n <= 0) throw new Error(`--${name} doit etre un nombre positif : ${v}`)
    return n
  }
  const stamp = new Date().toISOString().replace(/[-:]/g, '').replace('T', '-').slice(0, 15)
  const playSec = Number(values['play-sec'])
  if (!Number.isFinite(playSec) || playSec < 0) throw new Error('--play-sec doit etre un nombre positif ou nul : ' + values['play-sec'])
  return {
    playSec,
    shotEverySec: num('shot-every-sec', values['shot-every-sec']),
    outDir: values['out-dir'] || join(tmpdir(), 'levelup-smoke-3d', stamp),
    port: num('port', values.port),
    player: values.player,
    match: values.match,
    title: values.title,
    lang: values.lang,
    timeoutSec: num('timeout', values.timeout),
    pageTimeoutSec: num('page-timeout', values['page-timeout']),
    strictNetwork: values['strict-network'],
    appPid: values['app-pid'] ? num('app-pid', values['app-pid']) : 0,
  }
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  let code = 1
  try {
    code = await run(parseOptions(process.argv.slice(2)))
  } catch (err) {
    console.log(`[smoke-3d] ECHEC : ${err.message}`)
  }
  process.exitCode = code
  // Filet : si une poignee retient le processus, on sort quand meme apres le rapport.
  setTimeout(() => process.exit(code), 3000).unref()
}
