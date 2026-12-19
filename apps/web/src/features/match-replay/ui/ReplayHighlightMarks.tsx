/**
 * ReplayHighlightMarks — LES REPÈRES DES TEMPS FORTS SUR LA FRISE : un bouton par moment, posé à l'instant de son
 * début, que les deux barres de lecture partagent (la frise à pistes du Standard et la frise compacte du Cinéma).
 *
 * UN SEUL COMPOSANT POUR DEUX GÉOMÉTRIES, comme les marques de la frise : seule change la taille du pictogramme et de
 * la zone cliquable (`variant`). La position est celle des marques (`trackLeft`) : le repère tombe sous le centre du
 * curseur à l'instant qu'il désigne.
 *
 * LE CONTENEUR NE CAPTE PAS LE POINTEUR, SEULS LES BOUTONS LE FONT : la frise reste saisissable au pixel près entre
 * deux repères, comme sous les vignettes de médias. La zone cliquable d'un repère est plus large que son
 * pictogramme : un repère de six pixels ne se vise pas.
 *
 * LA COULEUR EST UN JETON (`info`), cerclée du fond de la barre pour rester lisible sur le rail rempli comme sur le
 * rail vide. Le nom accessible et l'infobulle disent la nature, le chrono et le joueur (`placeHighlightMarks`).
 */
import { tokenCssVar } from '@/lib/accessibility/semantic-tokens'

import { COTES_BARRE_COMPACTE as C } from '../model/cotesBarreCompacte'
import type { PlacedHighlight } from '../model/highlightMarks'
import { trackLeft } from '../model/replayTimelineTracksLogic'

export type HighlightMarksVariant = 'track' | 'compact'

/** La zone cliquable et le pictogramme, par variante (la frise à pistes en classes, la compacte en cotes). */
const GEOMETRY: Record<HighlightMarksVariant, { zone: string; glyph: string }> = {
  track: { zone: 'h-4 w-3.5 items-center', glyph: 'h-3 w-2' },
  compact: { zone: 'items-start', glyph: '' },
}

function zoneStyle(variant: HighlightMarksVariant, ratio: number) {
  const left = trackLeft(ratio)
  return variant === 'compact'
    ? { left, width: C.tempsFortZoneLargeurPx, height: C.tempsFortZoneHauteurPx }
    : { left }
}

function glyphStyle(variant: HighlightMarksVariant) {
  const base = { background: tokenCssVar('info') }
  return variant === 'compact' ? { ...base, width: C.tempsFortLargeurPx, height: C.tempsFortHauteurPx } : base
}

export function ReplayHighlightMarks({
  highlights, onSelect, variant,
}: {
  highlights: readonly PlacedHighlight[]
  onSelect: (id: string) => void
  variant: HighlightMarksVariant
}) {
  const geometry = GEOMETRY[variant]
  return (
    <>
      {highlights.map((h) => (
        <button
          key={h.id}
          type="button"
          data-replay-highlight=""
          onClick={() => onSelect(h.id)}
          aria-label={h.label}
          title={h.label}
          className={`group pointer-events-auto absolute top-0 flex -translate-x-1/2 cursor-pointer justify-center rounded-sm focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring ${geometry.zone}`}
          style={zoneStyle(variant, h.ratio)}
        >
          <i
            aria-hidden="true"
            className={`block rounded-[3px] ring-1 ring-background transition-transform group-hover:scale-125 ${geometry.glyph}`}
            style={glyphStyle(variant)}
          />
        </button>
      ))}
    </>
  )
}

/**
 * La bande des repères de la frise compacte : posée sur le haut de la frise comme celle des médias, qui ne capte pas le
 * pointeur ; rien quand il n'y a aucun repère ou aucun geste à appeler.
 */
export function ReplayHighlightBand({
  highlights, onSelect,
}: {
  highlights: readonly PlacedHighlight[] | undefined
  onSelect: ((id: string) => void) | undefined
}) {
  if (!highlights || highlights.length === 0 || !onSelect) return null
  return (
    <div className="pointer-events-none absolute inset-x-0 top-0 z-20" style={{ height: C.reperesBandePx }}>
      <ReplayHighlightMarks highlights={highlights} onSelect={onSelect} variant="compact" />
    </div>
  )
}
