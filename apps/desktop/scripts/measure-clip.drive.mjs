// Harnais measure-clip, pilotage : branchement CDP sur la fenetre de l'application, rendu du clip, lecture du MP4 par
// tranches, sonde ffprobe, orchestration (`run`). Non teste : il demande l'application lancee.

import { execFile } from 'node:child_process'
import { mkdir, stat, writeFile } from 'node:fs/promises'
import { join } from 'node:path'
import { promisify } from 'node:util'
import { CLIP_ATTRIBUTE, POLL_MS, buildClipUrl, chunkRanges, isClipTerminal, judgeClip, memorySample, parseClipState, parseFfprobe, parseProcessRows, progressLabel, summarizeMemory, windowBoundsFor } from './measure-clip.pure.mjs'
import { formatReport, megabytes, seconds } from './measure-clip.report.mjs'
import { appAlive, createRecorder, openCdp, waitForPage } from './smoke-3d.mjs'

const execFileAsync = promisify(execFile)
const sleep = (ms) => new Promise((resolve) => setTimeout(resolve, ms))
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

