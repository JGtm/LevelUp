// Sonde smoke-3d, pilotage : branchement CDP sur la fenetre de l'application (WebView2), lecture et orchestration de
// l'essai (`run`). Non teste : il demande l'application lancee.

import { createHash } from 'node:crypto'
import { mkdir, writeFile } from 'node:fs/promises'
import { join } from 'node:path'
import { CLOCK_PATTERN, NO_STATE, PAUSE_LABELS, PLAY_LABELS, POLL_MS, SCENE_ATTRIBUTE, SETTLE_MS, STAGE_POLL_MS, STAGE_SELECTOR, STAGE_WATCH_MS, buildReplayUrl, checkSpartans, computeVerdict, createRecorder, isTerminalState, judgePlayback, judgeStageBox, parseClock, phaseTimeline, pickPage, sceneClip, sceneFrozen, sceneInView, scrollBlockFor, scrubIds, shotName, shotSchedule, spartansPath } from './smoke-3d.pure.mjs'
import { formatReport, seconds } from './smoke-3d.report.mjs'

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

