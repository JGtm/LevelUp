// smoke-3d.test.mjs - tests de la logique pure de la sonde smoke-3d (aucune application lancee). Lancer :
//   node --test apps/desktop/scripts/smoke-3d.test.mjs
//
// Tous les noms, adresses et identifiants ci-dessous sont INVENTES.

import assert from 'node:assert/strict'
import test from 'node:test'
import {
  buildReplayUrl,
  classifyMessage,
  computeVerdict,
  createRecorder,
  formatReport,
  groupEvents,
  isTerminalState,
  judgeStageBox,
  countSizeChanges,
  parseOptions,
  phaseTimeline,
  pickPage,
  judgePlayback,
  parseClock,
  checkSpartans,
  classifySpartan,
  maskXuid,
  parseWeaponMapLine,
  scrubIds,
  sceneClip,
  spartansPath,
  weaponFallbacks,
  sceneFrozen,
  sceneInView,
  scrollBlockFor,
  shotName,
  shotSchedule,
} from './smoke-3d.mjs'

const empty = () => ({ exception: [], 'console-error': [], http: [], network: [], 'weapon-map': [] })
const withEvents = (patch) => ({ ...empty(), ...patch })
const evt = (text, tMs = 0) => ({ text, tMs })

test('etats terminaux : ready et error*, pas loading ni absence', () => {
  assert.equal(isTerminalState('ready'), true)
  assert.equal(isTerminalState('error'), true)
  assert.equal(isTerminalState('error:stalled:meshes'), true)
  assert.equal(isTerminalState('loading:meshes'), false)
  assert.equal(isTerminalState('-'), false)
  assert.equal(isTerminalState('errorish'), false)
})

test('temps par phase : premiere apparition et temps cumule, absence ignoree', () => {
  const samples = [
    { t: 0, state: '-' },
    { t: 500, state: 'loading:map' },
    { t: 1000, state: 'loading:map' },
    { t: 1500, state: 'loading:meshes' },
    { t: 4500, state: 'loading:map' },
    { t: 5000, state: 'ready' },
  ]
  const rows = phaseTimeline(samples, 7000)
  assert.deepEqual(rows, [
    { state: 'loading:map', firstMs: 500, totalMs: 500 + 500 + 500 },
    { state: 'loading:meshes', firstMs: 1500, totalMs: 3000 },
    { state: 'ready', firstMs: 5000, totalMs: 2000 },
  ])
  assert.deepEqual(phaseTimeline([], 100), [])
  assert.deepEqual(phaseTimeline([{ t: 0, state: '-' }], 100), [])
})

test('classement : exception avec sa pile', () => {
  const e = classifyMessage({
    method: 'Runtime.exceptionThrown',
    params: { exceptionDetails: { text: 'Uncaught', exception: { description: 'TypeError: x\n    at f (a.js:1:2)' } } },
  })
  assert.equal(e.kind, 'exception')
  assert.match(e.text, /TypeError: x\n {4}at f/)
})

test('classement : exception sans description, pile des cadres', () => {
  const e = classifyMessage({
    method: 'Runtime.exceptionThrown',
    params: {
      exceptionDetails: { text: 'Uncaught', stackTrace: { callFrames: [{ functionName: '', url: 'a.js', lineNumber: 0, columnNumber: 4 }] } },
    },
  })
  assert.equal(e.kind, 'exception')
  assert.match(e.text, /^Uncaught\n {4}at <anonyme> \(a\.js:1:5\)$/)
})

test('classement : console.error oui, console.log et warn non', () => {
  const call = (type) =>
    classifyMessage({ method: 'Runtime.consoleAPICalled', params: { type, args: [{ value: 'a' }, { description: 'Error: b' }, { type: 'object' }] } })
  assert.deepEqual(call('error'), { kind: 'console-error', text: 'a Error: b object' })
  assert.equal(call('log'), null)
  assert.equal(call('warning'), null)
})

test('classement : journal Log.entryAdded, erreur hors reseau seulement', () => {
  const entry = (level, source) => classifyMessage({ method: 'Log.entryAdded', params: { entry: { level, source, text: 'boom', url: 'http://x/y.js' } } })
  assert.deepEqual(entry('error', 'javascript'), { kind: 'console-error', text: 'boom http://x/y.js' })
  assert.equal(entry('error', 'network'), null)
  assert.equal(entry('warning', 'javascript'), null)
})

test('classement : HTTP >= 400 en avertissement, 200 et 304 ignores', () => {
  const resp = (status) => classifyMessage({ method: 'Network.responseReceived', params: { response: { status, url: 'http://127.0.0.1:1/f.woff2' } } })
  assert.deepEqual(resp(404), { kind: 'http', text: 'HTTP 404 http://127.0.0.1:1/f.woff2' })
  assert.equal(resp(500).kind, 'http')
  assert.equal(resp(200), null)
  assert.equal(resp(304), null)
})

test('classement : echec reseau nomme par l\'adresse, annulation ignoree', () => {
  const fail = (canceled) =>
    classifyMessage({ method: 'Network.loadingFailed', params: { requestId: 'r1', errorText: 'net::ERR_FAILED', canceled } }, () => 'http://127.0.0.1:1/a.bin')
  assert.deepEqual(fail(false), { kind: 'network', text: 'net::ERR_FAILED http://127.0.0.1:1/a.bin' })
  assert.equal(fail(true), null)
  assert.equal(classifyMessage({ method: 'Page.loadEventFired', params: {} }), null)
})

test('enregistreur : adresses retenues, reset efface tout', () => {
  const rec = createRecorder()
  rec.feed({ method: 'Network.requestWillBeSent', params: { requestId: 'r9', request: { url: 'http://127.0.0.1:1/z.bin' } } }, 10)
  rec.feed({ method: 'Network.loadingFailed', params: { requestId: 'r9', errorText: 'net::ERR_ABORTED', canceled: false } }, 20)
  rec.feed({ method: 'Runtime.consoleAPICalled', params: { type: 'error', args: [{ value: 'e' }] } }, 30)
  assert.equal(rec.events.network[0].text, 'net::ERR_ABORTED http://127.0.0.1:1/z.bin')
  assert.equal(rec.events.network[0].tMs, 20)
  assert.equal(rec.events['console-error'].length, 1)
  rec.reset()
  assert.deepEqual(rec.events, empty())
})

test('choix de la page : type page, 127.0.0.1, hors /desktop/enter', () => {
  const list = [
    { type: 'service_worker', url: 'http://127.0.0.1:5000/sw.js' },
    { type: 'page', url: 'tauri://localhost/' },
    { type: 'page', url: 'http://127.0.0.1:5000/desktop/enter?secret=abc' },
    { type: 'page', url: 'http://localhost:5000/' },
    { type: 'page', url: 'pas une adresse' },
    { type: 'page', url: 'http://127.0.0.1:5123/fr/', id: 'bonne' },
  ]
  const found = pickPage(list)
  assert.equal(found.page.id, 'bonne')
  assert.equal(found.origin, 'http://127.0.0.1:5123')
  assert.equal(pickPage(list.slice(0, 5)), null)
  assert.equal(pickPage([]), null)
})

test('adresse du rejeu : segments encodes, vue 3D', () => {
  assert.equal(
    buildReplayUrl('http://127.0.0.1:5123', { lang: 'fr', title: 'halo_infinite', player: 'joueur a/b', match: 'match-1' }),
    'http://127.0.0.1:5123/fr/t/halo_infinite/players/joueur%20a%2Fb/matches/match-1/replay?view=3d',
  )
})

test('verdict : ready sans rien = reussi, avertissements reseau tolerees', () => {
  const events = withEvents({ http: [evt('HTTP 404 police')], network: [evt('net::ERR_FAILED x')] })
  assert.deepEqual(computeVerdict({ finalState: 'ready', events }), { ok: true, reasons: [] })
})

test('verdict : -StrictNetwork rend les avertissements bloquants', () => {
  const events = withEvents({ http: [evt('HTTP 404 police')], network: [evt('net::ERR_FAILED x')] })
  const v = computeVerdict({ finalState: 'ready', events, strictNetwork: true })
  assert.equal(v.ok, false)
  assert.match(v.reasons[0], /2 avertissement\(s\) reseau/)
})

test('verdict : exception ou console.error font echouer meme avec ready', () => {
  const a = computeVerdict({ finalState: 'ready', events: withEvents({ exception: [evt('x')] }) })
  assert.equal(a.ok, false)
  assert.match(a.reasons.join(), /1 exception/)
  const b = computeVerdict({ finalState: 'ready', events: withEvents({ 'console-error': [evt('x'), evt('y')] }) })
  assert.equal(b.ok, false)
  assert.match(b.reasons.join(), /2 console\.error/)
})

test('verdict : etat final autre que ready, delai, connexion perdue', () => {
  const err = computeVerdict({ finalState: 'error:stalled:meshes', events: empty() })
  assert.equal(err.ok, false)
  assert.match(err.reasons[0], /error:stalled:meshes/)
  const late = computeVerdict({ finalState: 'loading:meshes', timedOut: true, events: empty() })
  assert.match(late.reasons[0], /delai depasse.*loading:meshes/)
  const lost = computeVerdict({ finalState: 'loading:map', lostReason: 'connexion perdue', events: empty() })
  assert.deepEqual(lost.reasons, ['connexion perdue'])
  const none = computeVerdict({ finalState: '-', events: empty() })
  assert.equal(none.ok, false)
})

test('regroupement des messages identiques', () => {
  const groups = groupEvents([evt('a', 1), evt('b', 2), evt('a', 3)])
  assert.deepEqual(groups, [
    { text: 'a', count: 2, tMs: 1 },
    { text: 'b', count: 1, tMs: 2 },
  ])
})

test('rapport : phases, pile, avertissements et verdict', () => {
  const events = withEvents({ exception: [evt('TypeError: x\n    at f (a.js:1:2)', 1500)], http: [evt('HTTP 404 police', 800), evt('HTTP 404 police', 900)] })
  const verdict = computeVerdict({ finalState: 'error', events })
  const text = formatReport({
    timeline: phaseTimeline([{ t: 500, state: 'loading:map' }, { t: 1500, state: 'error' }], 2500),
    events,
    verdict,
    finalState: 'error',
    location: '/fr/t/x/replay',
  })
  assert.match(text, /loading:map\s+vue a\s+0\.5 s,\s+1\.0 s dans l'etat/)
  assert.match(text, /Etat final : error \(page \/fr\/t\/x\/replay\)/)
  assert.match(text, /Exceptions \(1\) :\n {2}\[\s+1\.5 s\] TypeError: x\n {6}at f \(a\.js:1:2\)/)
  assert.match(text, /AVERTISSEMENTS reseau \(2\) :\n {2}\[\s+0\.8 s\] \(x2\) HTTP 404 police/)
  assert.match(text, /VERDICT : ECHEC - etat final de la scene : error/)
  const ok = formatReport({ timeline: [], events: empty(), verdict: { ok: true, reasons: [] }, finalState: 'ready' })
  assert.match(ok, /aucune : la scene/)
  assert.match(ok, /VERDICT : REUSSI$/)
})

test('options : defauts, obligatoires, nombres', () => {
  const o = parseOptions(['--player', 'p', '--match', 'm'])
  assert.equal(o.port, 9333)
  assert.equal(o.title, 'halo_infinite')
  assert.equal(o.lang, 'fr')
  assert.equal(o.timeoutSec, 180)
  assert.equal(o.strictNetwork, false)
  assert.equal(o.appPid, 0)
  assert.equal(parseOptions(['--player', 'p', '--match', 'm', '--strict-network', '--app-pid', '42']).appPid, 42)
  assert.throws(() => parseOptions(['--match', 'm']), /obligatoires/)
  assert.throws(() => parseOptions(['--player', 'p', '--match', 'm', '--timeout', 'abc']), /nombre positif/)
})

test('horloge du lecteur : m:ss / m:ss, h:mm:ss, autre texte refuse', () => {
  assert.deepEqual(parseClock('3:51 / 7:45'), { nowMs: 231000, totalMs: 465000 })
  assert.deepEqual(parseClock('  0:00 / 7:44 '), { nowMs: 0, totalMs: 464000 })
  assert.deepEqual(parseClock('0:03 / 1:02:03'), { nowMs: 3000, totalMs: 3723000 })
  assert.equal(parseClock('0:03'), null)
  assert.equal(parseClock('Score 12 / 50'), null)
  assert.equal(parseClock(''), null)
  assert.equal(parseClock(undefined), null)
})

const clockSamples = (pairs) => pairs.map(([t, nowMs]) => ({ t, nowMs }))

test('lecture : l\'horloge avance = ok', () => {
  const j = judgePlayback(clockSamples([[0, 10000], [4000, 12000], [8000, 16000], [12000, 20000], [15000, 23000]]), { totalMs: 464000 })
  assert.equal(j.ok, true)
  assert.equal(j.advancedMs, 13000)
  assert.equal(j.startMs, 10000)
  assert.equal(j.endMs, 23000)
})

test('lecture : horloge immobile sur toute la lecture = echec', () => {
  const j = judgePlayback(clockSamples([[0, 5000], [5000, 5000], [10000, 5000], [15000, 5000]]), { totalMs: 464000 })
  assert.equal(j.ok, false)
  assert.match(j.reason, /n'avance pas/)
})

test('lecture : avance puis figee sur la fin = echec ; courte immobilite toleree', () => {
  const frozen = judgePlayback(clockSamples([[0, 0], [3000, 3000], [6000, 4000], [9000, 4000], [12000, 4000], [15000, 4000]]), { totalMs: 464000 })
  assert.equal(frozen.ok, false)
  assert.match(frozen.reason, /figee depuis 9 s/)
  // Vitesse lente : la seconde affichee change toutes les 2 s, jamais 6 s d'immobilite.
  const slow = judgePlayback(clockSamples([[0, 0], [2000, 1000], [4000, 1000], [6000, 2000], [8000, 2000], [10000, 3000]]), { totalMs: 464000 })
  assert.equal(slow.ok, true)
  // Intro : horloge a 0 au debut puis elle part.
  const intro = judgePlayback(clockSamples([[0, 0], [3000, 0], [6000, 0], [9000, 2000], [12000, 5000], [15000, 8000]]), { totalMs: 464000 })
  assert.equal(intro.ok, true)
})

test('lecture : fin du film atteinte = ok meme immobile ; horloge absente = echec', () => {
  const end = judgePlayback(clockSamples([[0, 460000], [3000, 463500], [9000, 464000], [15000, 464000]]), { totalMs: 464000 })
  assert.equal(end.ok, true)
  const none = judgePlayback(clockSamples([[0, NaN], [3000, NaN]]), { totalMs: 0 })
  assert.equal(none.ok, false)
  assert.match(none.reason, /introuvable/)
  assert.equal(judgePlayback([], {}).ok, false)
})

test('image de la scene : figee seulement si toutes les captures sont identiques', () => {
  assert.equal(sceneFrozen([]), false)
  assert.equal(sceneFrozen(['a']), false)
  assert.equal(sceneFrozen(['a', 'a', 'a']), true)
  assert.equal(sceneFrozen(['a', 'a', 'b']), false)
  assert.equal(sceneFrozen(['a', 'b', 'b']), false)
})

test('captures : instants et noms', () => {
  assert.deepEqual(shotSchedule(15, 3), [0, 3, 6, 9, 12, 15])
  assert.deepEqual(shotSchedule(10, 4), [0, 4, 8])
  assert.deepEqual(shotSchedule(0, 3), [0])
  assert.equal(shotName(0), 't00.png')
  assert.equal(shotName(3), 't03.png')
  assert.equal(shotName(120), 't120.png')
})

test('verdict : un constat de lecture fait echouer meme avec ready', () => {
  const v = computeVerdict({ finalState: 'ready', events: empty(), playbackFailures: ["l'horloge du rejeu n'avance pas"] })
  assert.equal(v.ok, false)
  assert.deepEqual(v.reasons, ["l'horloge du rejeu n'avance pas"])
})

test('rapport : section Lecture', () => {
  const judge = { ok: true, reason: '', startMs: 10000, endMs: 24000, advancedMs: 14000 }
  const text = formatReport({
    timeline: [], events: empty(), verdict: { ok: true, reasons: [] }, finalState: 'ready',
    playback: { judge, shots: 6, sceneNote: '6 zone(s) de scene comparee(s), image mobile', playSec: 15 },
  })
  assert.match(text, /Lecture \(15 s a la vitesse courante\) :\n {2}horloge du lecteur : de 10\.0 s a 24\.0 s \(\+14\.0 s\) : avance\n {2}6 capture\(s\)/)
})

test('options : parametres de la lecture', () => {
  const o = parseOptions(['--player', 'p', '--match', 'm'])
  assert.equal(o.playSec, 15)
  assert.equal(o.shotEverySec, 3)
  assert.match(o.outDir.split(/[\\/]/).slice(-2).join('/'), /^levelup-smoke-3d\/\d{8}-\d{6}$/)
  const c = parseOptions(['--player', 'p', '--match', 'm', '--play-sec', '0', '--shot-every-sec', '5', '--out-dir', 'x'])
  assert.deepEqual([c.playSec, c.shotEverySec, c.outDir], [0, 5, 'x'])
  assert.throws(() => parseOptions(['--player', 'p', '--match', 'm', '--play-sec=-1']), /nul/)
  assert.throws(() => parseOptions(['--player', 'p', '--match', 'm', '--shot-every-sec', '0']), /positif/)
})

const VP = { width: 1280, height: 720 }

test('scene a l\'ecran : entierement dans la fenetre, ou calee en coin si trop grande', () => {
  assert.equal(sceneInView({ x: 0, y: 0, width: 1280, height: 600 }, VP), true)
  assert.equal(sceneInView({ x: 10, y: 80, width: 900, height: 600 }, VP), true)
  // Coupee en haut (defilee) ou en bas (bande visible seulement).
  assert.equal(sceneInView({ x: 0, y: -240, width: 1280, height: 600 }, VP), false)
  assert.equal(sceneInView({ x: 0, y: 500, width: 1280, height: 600 }, VP), false)
  // Plus haute que la fenetre : bien placee quand le coin haut gauche est au coin.
  assert.equal(sceneInView({ x: 0, y: 0, width: 1280, height: 900 }, VP), true)
  assert.equal(sceneInView({ x: 0, y: 120, width: 1280, height: 900 }, VP), false)
  assert.equal(sceneInView(null, VP), false)
})

test('defilement : centree si elle tient, calee en haut sinon', () => {
  assert.equal(scrollBlockFor({ height: 600 }, VP), 'center')
  assert.equal(scrollBlockFor({ height: 720 }, VP), 'center')
  assert.equal(scrollBlockFor({ height: 900 }, VP), 'start')
})

test('clip de la scene : rogne a la fenetre, decalage du defilement ajoute', () => {
  assert.deepEqual(sceneClip({ x: 0, y: 80, width: 900, height: 600 }, VP, { x: 0, y: 0 }), { x: 0, y: 80, width: 900, height: 600, scale: 1 })
  assert.deepEqual(sceneClip({ x: 0, y: 80, width: 900, height: 600 }, VP, { x: 0, y: 300 }), { x: 0, y: 380, width: 900, height: 600, scale: 1 })
  assert.deepEqual(sceneClip({ x: 0, y: -100, width: 1280, height: 500 }, VP, { x: 0, y: 0 }), { x: 0, y: 0, width: 1280, height: 400, scale: 1 })
  assert.deepEqual(sceneClip({ x: 0, y: 600, width: 1280, height: 500 }, VP, { x: 0, y: 0 }), { x: 0, y: 600, width: 1280, height: 120, scale: 1 })
  assert.equal(sceneClip({ x: 0, y: 800, width: 1280, height: 500 }, VP, { x: 0, y: 0 }), null)
})

// Identifiants INVENTES (aucun vrai xuid).
const X1 = '1111222233334444'
const X2 = '5555666677778888'
const answer = (players, status = 200) => ({ status, text: JSON.stringify({ players }) })

test('roster : route de la scene, identifiant tronque', () => {
  assert.equal(spartansPath('m-1'), '/api/v1/scene3d/api/matches/m-1/spartans')
  assert.equal(maskXuid(X1), '...4444')
  assert.equal(maskXuid(`xuid(${X2})`), '...8888')
  assert.equal(maskXuid(undefined), '(sans identifiant)')
  assert.equal(scrubIds(`erreur pour ${X1} et 12345`), 'erreur pour ...4444 et 12345')
})

test('roster : armure partout, bots ignores = ok', () => {
  const r = checkSpartans(answer([
    { xuid: X1, status: 'armor' },
    { xuid: X2, status: 'armor' },
    { xuid: '', status: 'default', reason: 'bot' },
  ]))
  assert.equal(r.ok, true)
  assert.deepEqual([r.players, r.bots, r.armor, r.warnings.length], [3, 1, 2, 0])
  assert.deepEqual(r.failures, [])
})

test('roster : players vide = echec explicite', () => {
  const r = checkSpartans(answer([]))
  assert.equal(r.ok, false)
  assert.match(r.failures[0], /vide.*players: \[\]/)
})

test('roster : classement d\'un joueur selon le statut et la raison', () => {
  const c = (p) => classifySpartan(p)
  assert.equal(c({ xuid: X1, status: 'armor' }), 'ok')
  assert.equal(c({ xuid: '', status: 'default', reason: 'bot' }), 'ignored')
  assert.equal(c({ xuid: X1, status: 'default', reason: 'private' }), 'warning')
  assert.equal(c({ xuid: X1, status: 'default', reason: 'no_armor' }), 'warning')
  for (const reason of ['api_error', 'no_token', 'capability_missing']) assert.equal(c({ xuid: X1, status: 'default', reason }), 'failure')
  // Un statut default sans raison connue n'est pas un cas legitime.
  assert.equal(c({ xuid: X1, status: 'default' }), 'failure')
  assert.equal(c({ xuid: X1, status: 'default', reason: 'autre' }), 'failure')
})

test('roster : unknown_player ignore sans xuid numerique, echec avec un vrai xuid', () => {
  const c = (xuid) => classifySpartan({ xuid, status: 'default', reason: 'unknown_player' })
  assert.equal(c(''), 'ignored')
  assert.equal(c(undefined), 'ignored')
  assert.equal(c('bid(bot-12)'), 'ignored')
  assert.equal(c(X1), 'failure')
  assert.equal(c(` ${X1} `), 'failure')
})

test('roster : private et no_armor avertissent sans faire echouer', () => {
  const r = checkSpartans(answer([
    { xuid: X1, status: 'armor' },
    { xuid: X2, status: 'default', reason: 'private' },
    { xuid: '3333', status: 'default', reason: 'no_armor' },
  ]))
  assert.equal(r.ok, true)
  assert.equal(r.warnings.length, 2)
  assert.equal(r.warnings[0], 'joueur ...8888 : status "default", reason "private"')
  assert.equal(r.warnings[1], 'joueur ...3333 : status "default", reason "no_armor"')
})

test('roster : joueur en echec = echec, identifiant tronque et raison', () => {
  const r = checkSpartans(answer([
    { xuid: X1, status: 'armor' },
    { xuid: X2, status: 'default', reason: 'api_error' },
    { xuid: '', status: 'default', reason: 'bot' },
  ]))
  assert.equal(r.ok, false)
  assert.match(r.failures[0], /1 joueur\(s\) sur 2 sans armure/)
  assert.deepEqual(r.details, ['joueur ...8888 : status "default", reason "api_error"'])
  assert.equal(JSON.stringify(r).includes(X2), false)
  assert.equal(JSON.stringify(r).includes(X1), false)
})

test('roster : un joueur sans identifiant mais sans raison de bot echoue, nomme sans identifiant', () => {
  const r = checkSpartans(answer([{ xuid: '', status: 'default', reason: 'no_token' }]))
  assert.equal(r.ok, false)
  assert.deepEqual(r.details, ['joueur (sans identifiant) : status "default", reason "no_token"'])
})

test('roster : les champs devines (isBot, kind) ne font plus un bot', () => {
  assert.equal(classifySpartan({ xuid: X1, status: 'default', isBot: true, kind: 'bot' }), 'failure')
})

test('roster : statut HTTP, JSON invalide, liste absente', () => {
  assert.match(checkSpartans({ status: 404, text: '' }).failures[0], /HTTP 404/)
  assert.match(checkSpartans({ status: 200, text: '<html>' }).failures[0], /pas du JSON/)
  assert.match(checkSpartans({ status: 200, text: '{}' }).failures[0], /pas de liste/)
})

test('cartes d\'armes : ligne de la console, replis', () => {
  assert.deepEqual(parseWeaponMapLine('3D replay: weapon map (2fb21c87): 12 materials painted, 0 fallbacks'), { label: '2fb21c87', painted: 12, fallbacks: 0 })
  assert.deepEqual(parseWeaponMapLine('3D replay: weapon map (Sidekick (alt)): 3 materials painted, 2 fallbacks'), { label: 'Sidekick (alt)', painted: 3, fallbacks: 2 })
  assert.equal(parseWeaponMapLine('autre message'), null)
  assert.equal(parseWeaponMapLine(undefined), null)
})

test('cartes d\'armes : console.info et console.log classes, les repli listes en avertissement', () => {
  const rec = createRecorder()
  const say = (type, text) => rec.feed({ method: 'Runtime.consoleAPICalled', params: { type, args: [{ value: text }] } }, 100)
  say('info', '3D replay: weapon map (a1b2c3d4): 5 materials painted, 0 fallbacks')
  say('log', '3D replay: weapon map (b2c3d4e5): 4 materials painted, 2 fallbacks')
  say('warning', '3D replay: weapon map (c3d4e5f6): 1 materials painted, 9 fallbacks')
  say('info', 'rien a voir')
  assert.equal(rec.events['weapon-map'].length, 2)
  assert.deepEqual(weaponFallbacks(rec.events).map((e) => [e.label, e.fallbacks]), [['b2c3d4e5', 2]])
  assert.equal(rec.events['console-error'].length, 0)
  assert.deepEqual(weaponFallbacks({}), [])
})

test('verdict : un constat sur les donnees fait echouer, des replis d\'armes seulement avertissent', () => {
  const events = { ...empty(), 'weapon-map': [{ label: 'B', painted: 4, fallbacks: 2, tMs: 1, text: 't' }] }
  assert.equal(computeVerdict({ finalState: 'ready', events }).ok, true)
  const v = computeVerdict({ finalState: 'ready', events, dataFailures: ['roster de la scene vide'] })
  assert.equal(v.ok, false)
  assert.deepEqual(v.reasons, ['roster de la scene vide'])
})

test('rapport : section Donnees de la scene, sans identifiant complet', () => {
  const data = checkSpartans(answer([{ xuid: X1, status: 'armor' }, { xuid: X2, status: 'default', reason: 'api_error' }, { xuid: '4242', status: 'default', reason: 'private' }]))
  const events = { ...empty(), 'weapon-map': [{ label: 'B', painted: 4, fallbacks: 2, tMs: 1, text: 't' }, { label: 'A', painted: 5, fallbacks: 0, tMs: 1, text: 't' }] }
  const text = formatReport({ timeline: [], events, verdict: computeVerdict({ finalState: 'ready', events, dataFailures: data.failures }), finalState: 'ready', data })
  assert.match(text, /Donnees de la scene :\n {2}roster : 3 joueur\(s\), 1 avec armure, 0 ignore\(s\) \(bots\), 1 avertissement\(s\)\n {2}ECHEC joueur \.\.\.8888 : status "default", reason "api_error"\n {2}AVERTISSEMENT joueur \.\.\.4242 : status "default", reason "private"/)
  assert.match(text, /cartes d'armes lues dans la console : 2, dont 1 avec des replis\n {2}AVERTISSEMENT arme B : 4 matiere\(s\) peinte\(s\), 2 repli\(s\)/)
  assert.equal(text.includes(X2), false)
  assert.equal(formatReport({ timeline: [], events: empty(), verdict: { ok: true, reasons: [] }, finalState: 'ready' }).includes('Donnees de la scene'), false)
})

// Releves de la boite de la scene : `box(w, h)` suivi du temps, une boite par releve.
const stageAt = (list) => list.map((box, i) => ({ t: i * 200, box }))
const box169 = { width: 1280, height: 720, offeredWidth: 1280 }

test('boite de la scene : stable au 16:9 = ok, zero changement', () => {
  const r = judgeStageBox(stageAt(Array.from({ length: 16 }, () => box169)))
  assert.equal(r.ok, true)
  assert.deepEqual(r.failures, [])
  assert.deepEqual(r.warnings, [])
  assert.equal(r.summary.changes, 0)
  assert.equal(r.summary.width, 1280)
  assert.equal(r.summary.height, 720)
  assert.equal(r.summary.samples, 16)
  assert.ok(Math.abs(r.summary.ratio - 16 / 9) < 1e-9)
})

test('boite de la scene : un seul changement tolere, ecart de 1 px ignore', () => {
  const small = { width: 1000, height: 562, offeredWidth: 1280 }
  const jitter = { ...small, width: 1001 }
  assert.equal(countSizeChanges([small, jitter, small]), 0)
  const r = judgeStageBox(stageAt([small, small, box169, box169, box169]))
  assert.equal(r.summary.changes, 1)
  assert.equal(r.ok, true)
})

test('boite de la scene : le rebond (plusieurs changements apres ready) echoue', () => {
  const big = { width: 1280, height: 720, offeredWidth: 1280 }
  const small = { width: 1120, height: 630, offeredWidth: 1280 }
  const r = judgeStageBox(stageAt([big, small, big, small, big]))
  assert.equal(r.ok, false)
  assert.equal(r.summary.changes, 4)
  assert.match(r.failures[0], /change de taille 4 fois apres ready/)
})

test('boite de la scene : une derive lente compte des qu elle depasse la tolerance depuis la derniere taille retenue', () => {
  const step = (w) => ({ width: w, height: Math.round((w * 9) / 16), offeredWidth: 1400 })
  assert.equal(countSizeChanges([step(1000), step(1001), step(1002), step(1003), step(1004)]), 2)
})

test('boite de la scene : proportions fausses (trop haute) = echec, avec l ecart', () => {
  const r = judgeStageBox(stageAt([{ width: 1000, height: 800, offeredWidth: 1280 }, { width: 1000, height: 800, offeredWidth: 1280 }]))
  assert.equal(r.ok, false)
  assert.match(r.failures[0], /proportions de la boite 1000 x 800 : 1.250 au lieu de 16:9/)
  assert.deepEqual(r.warnings, [])
})

test('boite de la scene : proportions a 2 % pres = ok', () => {
  assert.equal(judgeStageBox(stageAt([{ width: 1280, height: 710 }])).ok, true)
  assert.equal(judgeStageBox(stageAt([{ width: 1280, height: 700 }])).ok, false)
})

test('boite de la scene : plus basse que le 16:9 et bornee par la largeur offerte = avertissement seulement', () => {
  const wide = { width: 1280, height: 500, offeredWidth: 1280 }
  const r = judgeStageBox(stageAt([wide, wide, wide]))
  assert.equal(r.ok, true)
  assert.deepEqual(r.failures, [])
  assert.equal(r.warnings.length, 1)
  assert.match(r.warnings[0], /boite plus basse, bornee par la largeur offerte/)
})

test('boite de la scene : plus basse mais sans etre bornee par la largeur, ou largeur offerte inconnue = echec', () => {
  assert.equal(judgeStageBox(stageAt([{ width: 1000, height: 500, offeredWidth: 1280 }])).ok, false)
  assert.equal(judgeStageBox(stageAt([{ width: 1280, height: 500 }])).ok, false)
})

test('boite de la scene : boite absente d un releve, ou aucun releve = echec', () => {
  const missing = judgeStageBox(stageAt([box169, null, box169]))
  assert.equal(missing.ok, false)
  assert.match(missing.failures[0], /introuvable dans la page \(1 releve\(s\) sur 3 sans boite\)/)
  assert.equal(missing.summary.width, null)
  assert.equal(judgeStageBox(stageAt([null])).ok, false)
  const none = judgeStageBox([])
  assert.equal(none.ok, false)
  assert.match(none.failures[0], /aucun releve/)
})

test('boite de la scene : hauteur nulle = echec de proportions', () => {
  assert.equal(judgeStageBox(stageAt([{ width: 1280, height: 0 }])).ok, false)
})

test('verdict : un constat sur la boite de la scene fait echouer meme avec ready', () => {
  assert.equal(computeVerdict({ finalState: 'ready', events: empty(), stageFailures: [] }).ok, true)
  const v = computeVerdict({ finalState: 'ready', events: empty(), stageFailures: ['rebond'] })
  assert.equal(v.ok, false)
  assert.deepEqual(v.reasons, ['rebond'])
})

test('rapport : section Boite de la scene, taille, rapport, changements, echec et avertissement', () => {
  const run = (list) => {
    const stage = judgeStageBox(stageAt(list))
    const verdict = computeVerdict({ finalState: 'ready', events: empty(), stageFailures: stage.failures })
    return formatReport({ timeline: [], events: empty(), verdict, finalState: 'ready', stage })
  }
  const ok = run([box169, box169, box169])
  assert.match(ok, /Boite de la scene :\n {2}taille finale : 1280 x 720 px, rapport largeur\/hauteur 1\.778 \(16:9 = 1\.778\)\n {2}changements de taille apres ready : 0 sur 3 releve\(s\)/)
  assert.match(ok, /VERDICT : REUSSI/)
  const bounce = run([box169, { ...box169, width: 1000, height: 562 }, box169])
  assert.match(bounce, /changements de taille apres ready : 2 sur 3 releve\(s\)\n {2}ECHEC la boite de la scene change de taille 2 fois/)
  assert.match(bounce, /VERDICT : ECHEC - la boite de la scene change/)
  const low = run([{ width: 1280, height: 500, offeredWidth: 1280 }])
  assert.match(low, / {2}AVERTISSEMENT proportions de la boite 1280 x 500/)
  assert.match(low, /VERDICT : REUSSI/)
  assert.match(run([null]), /Boite de la scene :\n {2}ECHEC boite de la scene introuvable/)
  assert.equal(formatReport({ timeline: [], events: empty(), verdict: { ok: true, reasons: [] }, finalState: 'ready' }).includes('Boite de la scene'), false)
})
