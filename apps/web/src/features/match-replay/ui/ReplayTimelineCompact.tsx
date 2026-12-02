/**
 * ReplayTimelineCompact — LA FRISE DE LA BARRE D'UNE LIGNE : sur 30 px, quatre couches. Au-dessus, les
 * repères d'éliminations (les frags de TOUS les joueurs, à la couleur du camp du tueur) et les repères de
 * médias ; au milieu, le rail et sa progression ; dessous, la bande de dominance aux frags ; le curseur.
 *
 * ELLE LIT LE MÊME OBJET `timeline` QUE LA FRISE À PISTES (`ReplayTimelineTracks`) : mêmes bornes, même
 * dominance, mêmes médias, et des repères tirés du même parcours du fil — une ligne ajoutée au fil apparaît
 * sur les deux. Aucune lecture du document n'a lieu ici.
 *
 * LE GESTE EST CELUI DE LA FRISE À PISTES : le champ `input[type=range]` est le MÊME mécanisme (`sliderRef`,
 * `onScrub`) que la boucle de dessin pilote sans rendu React ; clic et glisser posent le curseur, et
 * `data-replay-timeline` exempte ce champ de la garde anti-frappe des raccourcis (Espace et les flèches
 * continuent de commander la lecture après un clic sur la frise). Le champ est transparent, posé par-dessus
 * des couches décoratives qui ne captent pas le pointeur ; seuls les repères de médias, qui sont des boutons,
 * le captent.
 *
 * LES TEMPS FORTS sont des repères-boutons (`ReplayHighlightMarks`), sur la bande du haut comme les médias : leur zone
 * cliquable descend jusqu'au rail, le pictogramme reste en haut.
 *
 * LA GÉOMÉTRIE EST CELLE DES MARQUES (`trackLeft`, `trackWidth`, `trackLeftVar`) : un repère tombe sous le
 * centre du curseur à l'instant qu'il désigne. La progression se pose sur la racine par la variable que
 * `useReplayPlayback.writeCursor` écrit (`data-replay-cursor-host`). Les cotes sont `COTES_BARRE_COMPACTE`.
 */
import { useState, type CSSProperties } from 'react'

import { CURSOR_RATIO_VAR } from '../hooks/useReplayPlayback'
import { useSyncCursorOnMount } from '../hooks/useSyncCursorOnMount'
import type { ReplayTimeline } from '../hooks/useReplayTimeline'
import { REPLAY_TEXT } from '../i18n/i18n'
import { campInk, dominanceInk } from '../model/campInk'
import { COTES_BARRE_COMPACTE as C, friseVars } from '../model/cotesBarreCompacte'
import { trackLeft, trackLeftVar, trackWidth } from '../model/replayTimelineTracksLogic'
import { ReplayHighlightBand } from './ReplayHighlightMarks'
import { ReplayMediaLightbox } from './ReplayMediaLightbox'

/**
 * Le champ : transparent, il porte le geste. Son curseur natif est INVISIBLE mais garde sa boîte (`--bc-boite`,
 * `--bc-haut`) : c'est elle qui fixe où le navigateur place la valeur, donc la géométrie des repères. Le rond que
 * l'on voit est dessiné à part (`CURSOR_DOT`), centré par construction sur le rail.
 */
const FIELD_CLASS = `absolute inset-x-0 top-0 z-10 m-0 w-full cursor-pointer appearance-none bg-transparent
  [&::-webkit-slider-runnable-track]:h-[var(--bc-frise)] [&::-webkit-slider-runnable-track]:bg-transparent
  [&::-webkit-slider-thumb]:box-border [&::-webkit-slider-thumb]:h-[var(--bc-boite)] [&::-webkit-slider-thumb]:w-[var(--bc-boite)]
  [&::-webkit-slider-thumb]:mt-[var(--bc-haut)] [&::-webkit-slider-thumb]:appearance-none
  [&::-webkit-slider-thumb]:border-0 [&::-webkit-slider-thumb]:bg-transparent
  [&::-moz-range-track]:h-[var(--bc-frise)] [&::-moz-range-track]:bg-transparent
  [&::-moz-range-thumb]:box-border [&::-moz-range-thumb]:h-[var(--bc-boite)] [&::-moz-range-thumb]:w-[var(--bc-boite)]
  [&::-moz-range-thumb]:border-0 [&::-moz-range-thumb]:bg-transparent`

/**
 * Le rond du curseur : posé au centre horizontal du curseur natif (`trackLeftVar`, la variable que la lecture écrit) et au
 * centre vertical du rail (`railHautPx` plus la moitié de `railEpaisseurPx`), par translation de sa propre moitié : son
 * centre est celui du rail quelle que soit la façon dont le navigateur range le curseur natif dans la piste.
 */
const CURSOR_DOT: CSSProperties = {
  left: trackLeftVar(CURSOR_RATIO_VAR),
  top: C.railHautPx + C.railEpaisseurPx / 2,
  width: C.curseurPx,
  height: C.curseurPx,
  transform: 'translate(-50%, -50%)',
  boxShadow: `0 0 0 ${C.curseurHaloPx}px color-mix(in oklab, var(--foreground) 14%, transparent)`,
}

export function ReplayTimelineCompact({ timeline }: { timeline: ReplayTimeline }) {
  const {
    sliderRef, minFrame, maxFrame, onScrub, syncCursor, fragMarks = [], dominance, allyOf, media, showMediaTrack,
    highlights, onSelectHighlight, playing, onRequestPause, locale,
  } = timeline
  const t = REPLAY_TEXT[locale]
  useSyncCursorOnMount(syncCursor)
  const [openId, setOpenId] = useState<string | null>(null)
  const open = media.find((m) => m.item.id === openId) ?? null

  const openMedia = (id: string) => {
    if (playing) onRequestPause()
    setOpenId(id)
  }

  return (
    <div
      data-replay-cursor-host=""
      className="relative min-w-0 flex-1"
      style={{ height: C.friseHauteurPx, margin: `0 ${C.friseMargePx}px`, minWidth: C.friseLargeurMinPx, ...friseVars() }}
    >
      <div className="pointer-events-none absolute inset-x-0 top-0" style={{ height: C.reperesBandePx }}>
        {fragMarks.map((f) => (
          <i
            key={f.key}
            data-replay-frag-mark=""
            className="absolute top-0 block rounded-[1px]"
            style={{ left: trackLeft(f.ratio), width: C.repereLargeurPx, height: C.repereHauteurPx, marginLeft: -C.repereLargeurPx / 2, background: campInk(allyOf(f.teamId)) }}
          />
        ))}
      </div>

      <div className="pointer-events-none absolute inset-x-0 rounded-full bg-input" style={{ top: C.railHautPx, height: C.railEpaisseurPx }}>
        <i className="absolute inset-y-0 left-0 rounded-full bg-foreground" style={{ width: trackLeftVar(CURSOR_RATIO_VAR) }} />
      </div>

      <i className="pointer-events-none absolute z-[5] block rounded-full bg-foreground" style={CURSOR_DOT} aria-hidden="true" />

      <div
        className="pointer-events-none absolute inset-x-0 overflow-hidden rounded-full bg-muted/40"
        style={{ top: C.dominanceHautPx, height: C.dominanceEpaisseurPx }}
      >
        {dominance.map((s) => (
          <i
            key={s.key}
            className="absolute top-0 block h-full"
            style={{ left: trackLeft(s.from), width: trackWidth(s.from, s.to), background: dominanceInk(s.teamId, allyOf) }}
          />
        ))}
      </div>

      <input
        ref={sliderRef}
        type="range"
        data-replay-timeline=""
        min={minFrame}
        max={maxFrame}
        defaultValue={minFrame}
        onChange={onScrub}
        aria-label={t.time}
        className={FIELD_CLASS}
      />

      {showMediaTrack && media.length > 0 && (
        <div className="pointer-events-none absolute inset-x-0 top-0 z-20" style={{ height: C.reperesBandePx }}>
          {media.map(({ item, from, to }) => (
            <button
              key={item.id}
              type="button"
              onClick={() => openMedia(item.id)}
              aria-label={item.label ?? t.mediaOpen}
              title={item.label ?? t.mediaOpen}
              className="pointer-events-auto absolute top-0 cursor-pointer rounded-sm border border-input bg-secondary transition-colors hover:border-foreground"
              style={
                item.kind === 'clip'
                  ? { height: C.reperesBandePx, left: trackLeft(from), width: trackWidth(from, to), minWidth: C.mediaClipMinPx }
                  : { height: C.reperesBandePx, left: trackLeft(from), width: C.mediaPhotoPx, marginLeft: -C.mediaPhotoPx / 2 }
              }
            />
          ))}
        </div>
      )}

      {/* LES TEMPS FORTS : au-dessus du champ comme les repères de médias, qui sont aussi des boutons. */}
      <ReplayHighlightBand highlights={highlights} onSelect={onSelectHighlight} />

      {open && <ReplayMediaLightbox item={open.item} locale={locale} onClose={() => setOpenId(null)} />}
    </div>
  )
}
