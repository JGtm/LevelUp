/**
 * FicheLancers — « GRENADES LANCÉES » (une ligne par type) et « RAMASSAGES » (armes, grenades, équipement) du joueur
 * jusqu'à l'instant lu. Le film ne montre pas tous les ramassages : leur compte est un minimum, la section le dit par la
 * capsule « estimation » à côté de son titre. Les grenades ramassées ne se relient à aucun nom : une seule ligne,
 * sans type.
 *
 * Un zéro n'a pas de ligne : il n'y a rien à lister. La ligne « Équipement » des ramassages fait exception : elle est
 * écrite, à zéro, dès que le film établit l'équipement du joueur. Une section sans ligne s'écrit avec son texte dans un
 * cadre pointillé. Le rendu ne lit rien.
 */
import { REPLAY_TEXT, type ReplayLocale } from '../../i18n/i18n'
import { formatCount } from '../../model/ficheFormat'
import type { PickupsView } from '../../model/playerInstantView'
import { EstimateCapsule, FicheEmpty, FicheRow, FicheRows, FicheSection } from './ficheParts'

export function FicheGrenades({ throws, locale }: { throws: readonly { name: string; count: number }[]; locale: ReplayLocale }) {
  const t = REPLAY_TEXT[locale].playerInstant
  return (
    <FicheSection title={t.grenadesThrown}>
      {throws.length === 0 ? (
        <FicheEmpty text={t.empty.grenades} />
      ) : (
        <FicheRows>
          {throws.map((g) => (
            <FicheRow key={g.name} label={g.name}>
              {formatCount(g.count, locale)}
            </FicheRow>
          ))}
        </FicheRows>
      )}
    </FicheSection>
  )
}

export function FicheRamassages({ pickups, locale }: { pickups: PickupsView | null; locale: ReplayLocale }) {
  const t = REPLAY_TEXT[locale].playerInstant
  return (
    <FicheSection title={t.pickups} aside={<EstimateCapsule text={t.estimate} hint={t.pickupsHint} />}>
      {pickups === null ? (
        <FicheEmpty text={t.empty.pickups} />
      ) : (
        <FicheRows>
          {pickups.weapons !== null && <FicheRow label={t.pickupWeapons}>{formatCount(pickups.weapons, locale)}</FicheRow>}
          {pickups.grenades !== null && <FicheRow label={t.pickupGrenades}>{formatCount(pickups.grenades, locale)}</FicheRow>}
          {pickups.equipment !== null && <FicheRow label={t.equipment}>{formatCount(pickups.equipment, locale)}</FicheRow>}
        </FicheRows>
      )}
    </FicheSection>
  )
}
