/**
 * ReplayCompactBarControls — LES COMMANDES DE LA BARRE DE LECTURE D'UNE LIGNE, dans l'ordre de la barre (cf.
 * l'en-tête de `ReplayTransportCompact`) : caméra et son ; lecture, recommencer, sauts, temps, lecture
 * automatique ; la frise ; vitesse, zoom ; capture, export, cadres. Des éléments frères de la
 * rangée que `ReplayTransportCompact` tient : la rangée les mesure (`useTransportBarLines`), la frise est le seul
 * qui porte `data-replay-bar-timeline`.
 *
 * SUR DEUX LIGNES (`order`, l'arbre ne change pas) : la première rangée porte la caméra, le son, la lecture, le temps, la
 * lecture automatique et la vitesse ; la seconde, après la rupture, la frise (qui prend la largeur restante), le zoom,
 * la capture, l'export et les cadres. Les nœuds sont les mêmes dans les deux cas : jamais remontés.
 */
import type { CSSProperties, ReactNode } from 'react'

import { isCaptureBusy } from '../export/captureBusy'
import { BREAK_SLOT_ATTR, TIMELINE_SLOT_ATTR } from '../hooks/useTransportBarLines'
import { REPLAY_TEXT } from '../i18n/i18n'
import { SKIP_SECONDS } from '../layers/replayCanvasConfig'
import { COTES_BARRE_COMPACTE as C } from '../model/cotesBarreCompacte'
import type { BarLines } from '../model/transportBarLogic'
import { ReplaySoundControls } from '../sound/ReplaySoundControls'
import { ReplayAutoPlayToggle } from './ReplayAutoPlayToggle'
import { ReplayCaptureButtons } from './ReplayCaptureButtons'
import { ReplayFrameButtons } from './ReplayFrameButtons'
import { ReplayPlayButton } from './ReplayPlayButton'
import { ReplayRoundButton } from './ReplayRoundButton'
import { ReplaySpeedMenu } from './ReplaySpeedMenu'
import { ReplayTimelineCompact } from './ReplayTimelineCompact'
import { RestartIcon } from './ReplayTransportIcons'
import type { ReplayTransportCommands } from './replayTransportCommands'

/** Le séparateur vertical entre deux groupes de commandes. */
function GroupSeparator() {
  return (
    <span
      className="shrink-0 bg-border"
      style={{ width: 1, height: C.separateurHauteurPx, margin: `0 ${C.separateurMargePx}px` }}
      aria-hidden="true"
    />
  )
}

/** Les rangs sur deux lignes : première rangée (0), rupture (1), seconde rangée (2). */
const ROW_ONE = 0
const ROW_BREAK = 1
const ROW_TWO = 2

/** La place de la frise : le reste de la ligne sur une ligne ; sur deux lignes, le début de la seconde rangée, qui prend sa largeur restante. */
function timelineSlotStyle(lines: BarLines): CSSProperties | undefined {
  if (lines === 1) return undefined
  return {
    order: ROW_TWO,
    minWidth: C.friseLargeurMinPx + 2 * C.friseMargePx,
    height: C.deuxLignesFriseHauteurPx,
    alignItems: 'center',
  }
}

/** La vitesse : dernier élément de la première rangée, alors que son nœud suit la frise (sur une ligne, elle la suit aussi). */
function speedSlotStyle(lines: BarLines): CSSProperties | undefined {
  return lines === 1 ? undefined : { order: ROW_ONE }
}

/** La rupture de rangée : invisible sur une ligne ; sur deux, un élément sans hauteur qui prend toute la largeur et referme la première rangée. */
function breakStyle(lines: BarLines): CSSProperties {
  if (lines === 1) return { display: 'none' }
  return { order: ROW_BREAK, flexBasis: '100%', height: 0, margin: 0 }
}

export function ReplayCompactBarControls({
  playing, onTogglePlay, onRestart, onSeekBy, clockRef, timeline, autoPlay, onToggleAutoPlay,
  speed, onSetSpeed, sound, capture, locale, fullscreen, frameControl, zoom, zoomControlShown, camera, lines,
}: ReplayTransportCommands & { camera?: ReactNode; lines: BarLines }) {
  const busy = isCaptureBusy(capture)
  const t = REPLAY_TEXT[locale]
  return (
    <>
      {camera}
      <ReplaySoundControls sound={sound} locale={locale} compact />
      <GroupSeparator />

      <ReplayPlayButton
        playing={playing}
        onTogglePlay={onTogglePlay}
        disabled={busy}
        locale={locale}
        sizeClass="shrink-0"
        style={{ width: C.lecturePx, height: C.lecturePx }}
      />
      <ReplayRoundButton onClick={onRestart} label={`${t.restart} (R)`} compact disabled={busy}>
        <RestartIcon />
      </ReplayRoundButton>
      <ReplayRoundButton onClick={() => onSeekBy(-SKIP_SECONDS)} label={`${t.skipBackFmt(SKIP_SECONDS)} (←)`} compact disabled={busy}>
        <span className="text-[12.5px] font-medium tabular-nums">−{SKIP_SECONDS}</span>
      </ReplayRoundButton>
      <ReplayRoundButton onClick={() => onSeekBy(SKIP_SECONDS)} label={`${t.skipForwardFmt(SKIP_SECONDS)} (→)`} compact disabled={busy}>
        <span className="text-[12.5px] font-medium tabular-nums">+{SKIP_SECONDS}</span>
      </ReplayRoundButton>
      {/* L'instant et la durée, écrits par la boucle de dessin (textContent) : « 3:51 / 7:45 ». */}
      <span
        ref={clockRef}
        className="whitespace-nowrap text-center text-[12.5px] tabular-nums text-muted-foreground"
        style={{ minWidth: C.tempsLargeurMinPx, margin: `0 ${C.tempsMargePx}px` }}
      />
      <ReplayAutoPlayToggle autoPlay={autoPlay} onToggle={onToggleAutoPlay} locale={locale} compact />

      {/* LA FRISE AUSSI est neutralisée : son curseur écrit `frameRef` (cf. la barre complète). */}
      <div
        {...{ [TIMELINE_SLOT_ATTR]: '' }}
        className={`flex min-w-0 flex-1 ${busy ? 'pointer-events-none opacity-40' : ''}`}
        style={timelineSlotStyle(lines)}
        aria-hidden={busy}
      >
        <ReplayTimelineCompact timeline={timeline} />
      </div>

      <span {...{ [BREAK_SLOT_ATTR]: '' }} style={breakStyle(lines)} aria-hidden="true" />

      <div data-replay-bar-speed="" style={speedSlotStyle(lines)}>
        <ReplaySpeedMenu speed={speed} onSetSpeed={onSetSpeed} locale={locale} compact />
      </div>
      <GroupSeparator />
      {zoomControlShown && (
        <>
          <div role="group" aria-label={t.zoomGroup} className="flex shrink-0 items-center" style={{ columnGap: C.ecartPx }}>
            <ReplayRoundButton onClick={zoom.zoomOut} label={t.zoomOut} compact disabled={!zoom.canZoomOut}>
              <span className="text-[15px] leading-none">−</span>
            </ReplayRoundButton>
            <ReplayRoundButton onClick={zoom.zoomIn} label={t.zoomIn} compact disabled={!zoom.canZoomIn}>
              <span className="text-[15px] leading-none">+</span>
            </ReplayRoundButton>
          </div>
          <GroupSeparator />
        </>
      )}
      <ReplayCaptureButtons capture={capture} locale={locale} compact />
      <ReplayFrameButtons frameControl={frameControl} fullscreen={fullscreen} locale={locale} compact />
    </>
  )
}
