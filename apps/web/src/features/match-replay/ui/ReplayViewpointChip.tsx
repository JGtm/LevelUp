/**
 * ReplayViewpointChip — LA MENTION « LU DU CÔTÉ DE <JOUEUR> » posée sur la carte : elle dit par les yeux de qui se lisent les
 * couleurs allié / adverse, la frise et les statistiques, puisque le menu de caméra ne propose plus que « Suivre » et que le
 * côté de lecture se prend depuis la fiche d'un joueur (« Lire de son côté »).
 *
 * Une pastille discrète en haut à gauche du terrain, sans capter le pointeur (le zoom et le déplacement passent à travers).
 * Sans point de vue résolu ou sans joueur qui le porte, rien n'est écrit. Le rendu ne lit rien : le nom est donné.
 *
 * Aucun littéral de couleur : surface, bordure et encre sont des jetons sémantiques.
 */
import { REPLAY_TEXT, type ReplayLocale } from '../i18n/i18n'
import { COTES_MENTION_COTE } from '../model/cotesMentionCote'
import { SideIcon } from './fiche/ficheIcons'

export function ReplayViewpointChip({ name, locale }: { name: string | null; locale: ReplayLocale }) {
  if (name === null) return null
  const C = COTES_MENTION_COTE
  return (
    <div
      data-replay-viewpoint-chip=""
      className="pointer-events-none absolute z-[5] inline-flex items-center rounded-full border border-border bg-card/90 text-foreground"
      style={{
        left: C.margePx,
        top: C.margePx,
        gap: C.ecartPx,
        padding: `${C.margeVerticalePx}px ${C.margeLateralePx}px`,
        fontSize: C.taillePx,
      }}
    >
      <SideIcon px={C.iconePx} />
      {REPLAY_TEXT[locale].playerPanel.viewpoint.readFromFmt(name)}
    </div>
  )
}
