/**
 * ReplayVitality — L'ENCADRÉ « ÉLIMINÉ » du bloc « À l'instant » de la fiche détaillée d'un joueur : ce que le bloc dit
 * d'un joueur mort. Les barres de la fiche de la colonne et de la rangée sont dans `ReplayCardBars` ; sur cette fiche,
 * le texte de la mort prend la place des barres, sans encadré.
 */
import type { CSSProperties, ReactElement } from 'react'

import { tokenCssVar } from '@/lib/accessibility/semantic-tokens'

import { REPLAY_TEXT, type ReplayLocale } from '../i18n/i18n'
import { formatSeconds, frameToMs } from '../../../lib/replay/replayLogic'
import type { ReplayDocumentReady } from '../../../lib/replay/replayNormalize'
import type { PlayerState } from '../../../lib/replay/playerState'

/**
 * EliminatedBox — ce que la fiche d'un joueur mort a de plus utile à dire, dans l'ENCADRÉ
 * qui remplace les rangées vitalité + inventaire (option 2a du handoff 2026-08-27, ex-
 * `RespawnRow`) : « ÉLIMINÉ » à gauche à l'encre d'alerte, le décompte à droite en gros
 * chiffres tabulaires. Fond `destructive` très dilué, hachures diagonales de la même encre.
 *
 * LE RETOUR EST LU, PAS DÉDUIT D'UNE CONSTANTE : c'est l'image de départ de la vie suivante du
 * même joueur. Mesure publiée sur le film de référence : 90 épisodes de mort, 82 avec un retour
 * lisible, médiane 8,0 s, 66 sur 82 exactement à 7,9-8,0 s. Les 8 sans retour affichent une
 * LACUNE — « Hors film / ne revient plus » (goneLabel/goneValue) — jamais un délai deviné,
 * ce serait remplacer une mesure absente par une moyenne.
 *
 * L'ENCADRÉ REMPLIT LA ZONE FIXE DU BLOC (`h-full`, `COTES_BLOC_INSTANT.corpsEliminePx`) : la hauteur
 * du bloc reste identique en vie et en mort. C'est le bloc qui possède cette hauteur, pas l'encadré.
 */
export function EliminatedBox({
  state,
  doc,
  frame,
  locale,
}: {
  state: PlayerState
  doc: ReplayDocumentReady
  frame: number
  locale: ReplayLocale
}): ReactElement {
  const t = REPLAY_TEXT[locale]
  const { rouge, fond } = eliminatedChrome(state.departed)
  return (
    <div
      className="flex h-full items-center justify-between overflow-hidden rounded-sm px-2"
      style={fond}
    >
      <span
        className="shrink-0 text-[9.5px] font-bold uppercase tracking-[.18em]"
        style={{ color: rouge }}
      >
        {boxLabel(state, t)}
      </span>
      {state.departed ? null : state.respawnFrame < 0 ? (
        // SANS VIE SUIVANTE, LE JOUEUR NE REVIENT PLUS DANS LE FILM — et c'est TOUT ce que la
        // donnée dit (mort de fin de partie, départ en cours de match, vie jamais nommée). Le
        // « Réapparition ? » d'avant affirmait une attente qui n'existait pas : un partant
        // restait « en attente de respawn » jusqu'au bout (retour user 2026-09-02).
        <span className="min-w-0 truncate font-mono text-[13px] font-bold text-foreground">
          {t.goneValue}
        </span>
      ) : (
        <span
          className="shrink-0 font-mono text-[15px] font-bold tabular-nums text-foreground"
          title={t.respawnIn}
        >
          {formatSeconds(frameToMs(state.respawnFrame - frame, doc))}
        </span>
      )}
    </div>
  )
}

/**
 * L'encre et le fond de l'encadré : `destructive` très dilué, hachures de la même encre. Un joueur PARTI
 * n'est pas mort : l'encadré prend l'encre neutre du texte secondaire, pas l'alerte.
 */
function eliminatedChrome(departed: boolean): { rouge: string; fond: CSSProperties } {
  const rouge = departed ? 'var(--muted-foreground)' : tokenCssVar('destructive')
  return {
    rouge,
    fond: {
      backgroundColor: `color-mix(in srgb, ${rouge} 7%, transparent)`,
      backgroundImage:
        `repeating-linear-gradient(135deg, color-mix(in srgb, ${rouge} 10%, transparent) 0 4px, ` +
        'transparent 4px 9px)',
    },
  }
}

/** Le mot de l'encadré : le départ, la lacune « hors film » (aucune vie ne suit) ou l'élimination. */
function boxLabel(state: PlayerState, t: (typeof REPLAY_TEXT)[ReplayLocale]): string {
  if (state.departed) return t.presenceLeft
  return state.respawnFrame < 0 ? t.goneLabel : t.eliminatedLabel
}
