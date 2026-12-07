// Sonde smoke-3d, partie pure : etat de la scene, classement des messages CDP, lecture du rejeu, controle des donnees,
// boite de la scene, verdict. Aucune entree-sortie : testee par smoke-3d.test.mjs sans lancer l'application.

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

