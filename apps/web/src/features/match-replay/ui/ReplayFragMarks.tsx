/**
 * ReplayFragMarks — LES PICTOGRAMMES DE TIR À LA TÊTE ET DE FRAG PARFAIT d'une ligne d'élimination, juste après
 * l'icône de l'arme, dans la même colonne.
 *
 * LA SOURCE est l'élimination du tableau des scores que la ligne désigne (`model/eliminationMarks`) : les marques que
 * le jeu écrit lui-même dans ses compteurs, les mêmes que les totaux de la fiche du joueur. Seule une marque VRAIE a
 * une icône ; une marque fausse ou inconnue n'écrit rien, ni zéro ni « non mesuré ».
 *
 * LES VIGNETTES sont celles du kill feed du jeu (atlas `killfeed`, index 64 « headshot » et 83 « perfect »), en masque
 * teint comme l'icône d'assistance (`AssistMark`) : l'encre est celle de l'icône d'arme qu'elles suivent, passée par
 * l'appelant. Le garde-rail `fragMarksIcon.guard.test.ts` tient les deux fichiers et leur index.
 */
import { WeaponIcon } from '@/components/ui/WeaponIcon'
import { staticAssetURL } from '@/lib/staticAssets'
import { useTitleSlug } from '@/lib/title-routing/useTitleSlug'

import { REPLAY_TEXT, type ReplayLocale } from '../i18n/i18n'
import { COTES_LIGNE_FIL } from '../model/cotesFeedLine'
import type { ShownFragMark } from '../model/eliminationMarks'

/** Stems (sans dossier ni extension) des vignettes du kill feed du jeu : tir à la tête et frag parfait. */
export const HEADSHOT_ICON_STEM = 'killfeed-64'
export const PERFECT_ICON_STEM = 'killfeed-83'

const STEM_OF: Readonly<Record<ShownFragMark, string>> = {
  headshot: HEADSHOT_ICON_STEM,
  perfect: PERFECT_ICON_STEM,
}

const PICTO_PX = COTES_LIGNE_FIL.medailles.pictoPx

/** FragMarkIcons rend une icône par marque à dessiner (`shownFragMarks`), dans l'ordre reçu, à l'encre `color`. */
export function FragMarkIcons({
  marks,
  color,
  locale,
}: {
  marks: readonly ShownFragMark[]
  color: string
  locale: ReplayLocale
}) {
  const titleSlug = useTitleSlug()
  const t = REPLAY_TEXT[locale].feedLines
  return (
    <>
      {marks.map((mark) => {
        const label = mark === 'headshot' ? t.headshotMark : t.perfectMark
        return (
          <span key={mark} data-frag-mark={STEM_OF[mark]} title={label} className="inline-flex shrink-0 items-center">
            <WeaponIcon
              imageUrl={staticAssetURL('weapon', `jeu/${STEM_OF[mark]}`, '.png', titleSlug)}
              tinted
              label={label}
              width={PICTO_PX}
              height={PICTO_PX}
              style={{ color }}
            />
          </span>
        )
      })}
    </>
  )
}
