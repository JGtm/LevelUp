/**
 * MedalBadges — les badges de médaille EN IMAGES (POC) : le badge du jeu se reconnaît d'un
 * coup d'œil, le libellé et la description vivent dans l'infobulle où ils ne coûtent rien.
 * PAS d'inversion ni de teinte : une médaille est une pièce EN COULEUR.
 *
 * Une médaille sans image propre mais à découpe de planche (`sprite`) se dessine par `MedalIcon`, comme sur la
 * fiche. REPLI : une médaille sans visuel garde son TEXTE — jamais le badge d'une autre.
 *
 * Extrait de `ReplayKillFeed.tsx` le 2026-08-16, quand le fil a franchi le seuil de taille
 * du dépôt en recevant les marques d'identité : ce bloc n'a aucun lien avec la ligne qui le
 * porte (il ignore tueur, victime, couleurs d'équipe), c'est donc lui qui sort.
 */
import { MedalIcon } from '@/components/ui/MedalIcon'

import type { MedalEvent } from '../model/killFeedLogic'

/** Côté d'un badge de médaille, en px, par défaut (la ligne de médaille seule du fil). */
const MEDAL_PX = 16

/** `size` : le côté du badge, en px ; la frise le veut plus grand pour qu'on reconnaisse la médaille. */
export function MedalBadges({ medals, size = MEDAL_PX }: { medals: readonly MedalEvent[]; size?: number }) {
  return (
    <>
      {medals.map((m, i) => {
        const label = m.label || m.name
        const tooltip = m.description ? `${label} — ${m.description}` : label
        return m.imageUrl ? (
          <img
            key={`${m.name}-${m.tMs}-${i}`}
            src={m.imageUrl}
            alt={label}
            title={tooltip}
            width={size}
            height={size}
            className="inline-block object-contain"
            loading="lazy"
          />
        ) : m.sprite ? (
          <span key={`${m.name}-${m.tMs}-${i}`} title={tooltip} className="inline-flex">
            <MedalIcon
              spriteSheet={m.sprite.sheet}
              spriteLeft={m.sprite.left}
              spriteTop={m.sprite.top}
              spriteWidth={m.sprite.width}
              spriteHeight={m.sprite.height}
              label={label}
              size={size}
            />
          </span>
        ) : (
          <span
            key={`${m.name}-${m.tMs}-${i}`}
            title={tooltip}
            className="rounded-sm border border-border px-1 text-3xs text-muted-foreground"
          >
            {label}
          </span>
        )
      })}
    </>
  )
}
