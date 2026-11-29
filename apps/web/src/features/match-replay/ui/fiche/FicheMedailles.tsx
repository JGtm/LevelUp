/**
 * FicheMedailles — « MÉDAILLES » gagnées jusqu'à l'instant lu, comme sur les tuiles de match : l'icône de
 * 32 px (`MedalIcon`, image ou découpe de sprites) avec le halo de sa rareté, puis « ×n ». Une rangée qui passe à la ligne.
 *
 * LE NOM N'EST PAS ÉCRIT SOUS L'ICÔNE : il est en infobulle, avec la description de la médaille, au survol comme au focus
 * clavier (chaque médaille est atteignable par Tab). Le nom reste le nom accessible de la médaille. Une médaille sans visuel au
 * référentiel n'a pas d'image inventée : elle garde son nom écrit à la place de l'icône, sinon rien ne la distinguerait. La section est toujours là : sans médaille, elle
 * s'écrit avec son texte dans un cadre pointillé. Le rendu ne lit rien.
 */
import { MedalIcon } from '@/components/ui/MedalIcon'
import { dropShadowForDifficulty } from '@/lib/medalDifficulty'

import { REPLAY_TEXT, type ReplayLocale } from '../../i18n/i18n'
import { COTES_FICHE_INSTANT } from '../../model/cotesFicheInstant'
import type { MedalGroup } from '../../model/playerInstantMedals'
import { FicheEmpty, FicheSection } from './ficheParts'

const C = COTES_FICHE_INSTANT.medailles

/** L'infobulle d'une médaille : son nom, puis sa description quand le référentiel en donne une. */
function medalTitle(medal: MedalGroup): string {
  return medal.description ? `${medal.label}. ${medal.description}` : medal.label
}

function Medal({ medal }: { medal: MedalGroup }) {
  const glow = dropShadowForDifficulty(medal.difficulty ?? undefined)
  return (
    <div
      data-fiche-medaille={medal.name}
      title={medalTitle(medal)}
      tabIndex={0}
      role="img"
      aria-label={`${medal.label} ×${medal.count}`}
      className="flex cursor-default flex-col items-center rounded-md focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
      style={{ width: C.largeurPx, gap: C.ecartVerticalPx }}
    >
      {!medal.imageUrl && !medal.sprite && (
        <span className="max-w-full truncate text-center leading-tight text-muted-foreground" style={{ fontSize: C.nomSansVisuelPx }}>
          {medal.label}
        </span>
      )}
      <MedalIcon
        imageUrl={medal.imageUrl}
        spriteSheet={medal.sprite?.sheet}
        spriteLeft={medal.sprite?.left}
        spriteTop={medal.sprite?.top}
        spriteWidth={medal.sprite?.width}
        spriteHeight={medal.sprite?.height}
        label={medal.label}
        size={C.iconePx}
        className="object-contain"
        style={glow ? { filter: glow } : undefined}
      />
      <span className="font-semibold leading-none text-foreground/85" style={{ fontSize: C.taillePx }}>
        ×{medal.count}
      </span>
    </div>
  )
}

export function FicheMedailles({ medals, locale }: { medals: readonly MedalGroup[]; locale: ReplayLocale }) {
  const t = REPLAY_TEXT[locale].playerInstant
  if (medals.length === 0) {
    return (
      <FicheSection title={t.medals}>
        <FicheEmpty text={t.empty.medals} />
      </FicheSection>
    )
  }
  return (
    <FicheSection title={t.medals}>
      <div className="flex flex-wrap" style={{ gap: `${C.ecartPx}px ${C.ecartColonnePx}px`, paddingTop: C.margeHautePx }}>
        {medals.map((m) => (
          <Medal key={m.name} medal={m} />
        ))}
      </div>
    </FicheSection>
  )
}
