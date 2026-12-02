/**
 * ReplayCardBars — LES DEUX BARRES D'UNE FICHE : le bouclier au-dessus de la santé, sur toute la largeur de la fiche.
 *
 * Bouclier et santé sont lus dans le MÊME enregistrement que la position. LA BARRE EST TOUJOURS PLEINE AU DÉPART
 * D'UNE VIE : on apparaît vie et bouclier pleins (règle du jeu), et le flux différentiel ne retransmet que ce qui
 * change — l'absence de mesure depuis le spawn veut dire « plein », pas « inconnu ». UNE PISTE VIDE reste une MESURE :
 * bouclier brisé, vie entamée. Une lecture nulle (le document ne porte pas ce champ : titre sans décodage film) ne rend
 * AUCUNE barre — on n'invente pas une jauge pour une donnée qui n'existe nulle part dans le document.
 *
 * DEUX BARRES, DEUX HAUTEURS : le bouclier plus épais que la santé, la hiérarchie du jeu (le bouclier encaisse
 * d'abord) dite par l'épaisseur. Une lecture ANCIENNE pâlit (`freshness`) : ce qui vieillit se voit. Les teintes
 * d'état et les animations (trace des dégâts récents, flash du bris, pulsation de la recharge et du champ de
 * réparation, vacillement de l'écran) sont dans la feuille de la fiche, portées par les classes de la boîte.
 *
 * Le surbouclier est une couche `legendary` sur la barre de bouclier, sur toute sa largeur le temps de l'épisode : le
 * document ne donne pas ce qu'il reste du surbouclier, la largeur n'en dit rien de plus.
 */
import type { CSSProperties } from 'react'

import { freshness, READING_FADE } from '../../../lib/replay/replayLogic'
import { REPLAY_TEXT, type ReplayLocale } from '../i18n/i18n'
import type { PlayerState } from '../../../lib/replay/playerState'

type Reading = { value: number; age: number } | null

/**
 * Une barre seule : la même que celles de `ReplayCardBars`, exportée pour la fiche détaillée, qui range chaque barre dans sa rangée
 * (libellé, barre, valeur) au lieu de les empiler. Ses classes (`rc-bar`, `rc-bsh`, `rc-bhp`) portent trace des dégâts, couche
 * du surbouclier, flash du bris et pulsation de la recharge ; la hauteur vient de `--rc-shh` et `--rc-hph`.
 */
export function Bar({ kind, reading, fade, name, overshield }: {
  kind: 'bsh' | 'bhp'
  reading: Reading
  fade: number
  name: string
  overshield?: boolean
}) {
  if (!reading) return null
  const style = {
    '--v': Math.max(0, Math.min(1, reading.value)),
    opacity: freshness(reading.age, fade, READING_FADE),
  } as CSSProperties
  return (
    <span className={`rc-bar rc-${kind}`} style={style} title={name} aria-label={name}>
      <i className="gh" />
      <i className="fl" />
      {overshield && <i className="ov" />}
    </span>
  )
}

export function ReplayCardBars({ state, fade, locale, overshield }: {
  state: Pick<PlayerState, 'shield' | 'health'>
  /** Âge, en images, auquel une lecture de vitalité est entièrement estompée. */
  fade: number
  locale: ReplayLocale
  /** Vrai = un épisode de surbouclier est actif : la couche dorée recouvre la barre de bouclier. */
  overshield: boolean
}) {
  if (!state.shield && !state.health) return null
  const t = REPLAY_TEXT[locale]
  return (
    <span className="rc-bars">
      <Bar kind="bsh" reading={state.shield} fade={fade} name={t.shieldLabel} overshield={overshield} />
      <Bar kind="bhp" reading={state.health} fade={fade} name={t.healthLabel} />
    </span>
  )
}
