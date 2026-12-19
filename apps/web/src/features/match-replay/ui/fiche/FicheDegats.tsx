/**
 * FicheDegats — LA PAIRE « DÉGÂTS INFLIGÉS / SUBIS » et sa barre d'équilibre, écrites une fois pour « Tirs et dégâts » et
 * « Totaux du match » : infligés en vert, subis en rouge, séparés d'une barre oblique discrète, puis une barre de deux parts
 * proportionnelles sur toute la largeur. Bleus des deux côtés quand les deux se valent. C'est une des paires opposées de la
 * fiche, les seules valeurs colorées avec les frags / morts / assistances. Le rendu ne lit rien.
 */
import { REPLAY_TEXT, type ReplayLocale } from '../../i18n/i18n'
import { formatCount } from '../../model/ficheFormat'
import { pairTones } from '../../model/ficheTone'
import { FicheBalance, FicheRow, Toned } from './ficheParts'

export function FicheDegats({ dealt, taken, locale }: { dealt: number; taken: number; locale: ReplayLocale }) {
  const t = REPLAY_TEXT[locale].playerInstant
  const [dealtTone, takenTone] = pairTones(dealt, taken)
  const written = { dealt: formatCount(dealt, locale), taken: formatCount(taken, locale) }
  return (
    <>
      <FicheRow label={t.damageDealtTaken}>
        <Toned tone={dealtTone}>{written.dealt}</Toned>
        <span className="px-[3px] text-muted-foreground opacity-70">/</span>
        <Toned tone={takenTone}>{written.taken}</Toned>
      </FicheRow>
      <FicheBalance favorable={dealt} unfavorable={taken} label={t.damageBalanceFmt(written.dealt, written.taken)} />
    </>
  )
}
