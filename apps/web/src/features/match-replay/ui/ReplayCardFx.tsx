/**
 * ReplayCardFx — LES COUCHES D'EFFETS d'une fiche de joueur, indépendantes de sa forme : le fond qui s'éclaire
 * (`CardFxBackdrop`, sous le contenu), les anneaux de l'ourlet (`CardFxRings`, hors du bord) et les trois croix du champ de
 * réparation (`RepairCrosses`, dans la colonne des actions).
 *
 * AUCUNE ne recouvre un texte ni une icône : le fond est derrière le contenu, les anneaux sont HORS de la fiche (5 px au plus),
 * les croix montent dans la colonne des actions, qui n'a pas de texte. Elles s'étalent sur leur parent (la boîte de la
 * fiche, `relative`), prennent son rayon et ne reçoivent que des délais : la forme de la fiche n'entre pas ici. Ce
 * qu'elles montrent vient de `playerCardFx.ts` (`CardFx`) et de `playerCardReadings.ts` (zones) ; le dessin est dans
 * `styles/replay-card.css`. `pointer-events: none` : l'infobulle et le clic restent ceux de la fiche. `aria-hidden` : tout
 * ce qu'elles montrent est déjà dit en texte par l'infobulle de la fiche.
 *
 * LES DÉLAIS SONT NÉGATIFS : chaque animation reprend à son avancement réel après un saut de lecture, jamais sur un
 * rythme inventé. Celui du capteur cale la pulsation sur l'horloge des pings du capteur le plus fraîchement pingé
 * (`sensorSincePingMs`) : le contour bat AVEC l'onde de la carte, à la cadence officielle. Ceux des éclairs de l'écran
 * suivent l'horloge de la POSE (`shroudSinceMs`) et les décalages de la bulle de la carte (`SHROUD_BOLT_OFFSETS_S`) : la
 * fiche et la carte s'allument ensemble.
 */
import { SHROUD_BOLT_OFFSETS_S } from '../layers/placementShroud'
import type { ZonePresence } from '../model/equipmentZones'
import type { CardFx } from '../model/playerCardFx'

/** Le fond de la fiche : l'éclat du coup fatal ou de la réapparition, qui s'éteint. Absent hors éclat. */
export function CardFxBackdrop({ fx }: { fx: CardFx }) {
  if (fx.flashClass === '') return null
  return <div aria-hidden className={`rc-bg ${fx.flashClass}`} style={{ animationDelay: fx.flashDelay ?? undefined }} />
}

/**
 * Les anneaux de l'ourlet : celui de l'éclat de mort ou de réapparition et celui du coup reçu (un anneau fixe
 * le temps de l'éclat sous mouvement réduit), le contour du camouflage, le contour du capteur adverse, les trois éclairs de
 * l'écran occultant et la lumière de translocation.
 */
export function CardFxRings({ fx, zones }: { fx: CardFx; zones: ZonePresence }) {
  const { states } = fx
  return (
    <>
      {fx.ringClass !== '' && (
        <span aria-hidden className={`rc-fx ${fx.ringClass}`} style={{ animationDelay: fx.flashDelay ?? undefined }} />
      )}
      {fx.hitDelay !== null && <span aria-hidden className="rc-fx rc-fx-hit" style={{ animationDelay: fx.hitDelay }} />}
      {states.camo && <span aria-hidden className="rc-ring rc-camo-ring" />}
      {states.sensor && (
        <span
          aria-hidden
          className="rc-ring replay-zone-sensor"
          style={{ animationDelay: `${(-(zones.sensorSincePingMs ?? 0) / 1000).toFixed(3)}s` }}
        />
      )}
      {states.shroud &&
        SHROUD_BOLT_OFFSETS_S.map((offsetS) => (
          <span
            key={offsetS}
            aria-hidden
            className="rc-ring replay-zone-bolt"
            style={{ animationDelay: `${(-((zones.shroudSinceMs ?? 0) / 1000 + offsetS)).toFixed(3)}s` }}
          />
        ))}
      {fx.translocationDelay !== null && (
        <span aria-hidden className="rc-ring replay-flash-translocation" style={{ animationDelay: fx.translocationDelay }} />
      )}
    </>
  )
}

/** Les trois croix du champ de réparation, désynchronisées (délais de la feuille), qui montent dans la colonne des actions. */
export function RepairCrosses() {
  return (
    <span aria-hidden className="rc-crx">
      <i>+</i>
      <i>+</i>
      <i>+</i>
    </span>
  )
}
