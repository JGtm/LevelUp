/**
 * FicheActions — LES DEUX ACTIONS DE LA FICHE d'un joueur, deux petits boutons côte à côte.
 *
 *  - « SEUL » : un bouton à bascule (`aria-pressed`) qui masque tous les autres joueurs ; actif, il se lit « Tout
 *    réafficher » et réaffiche tout. « Actif » se lit sur l'ensemble des joueurs masqués (`isSolo`) : réafficher un joueur à la
 *    main sort de « Seul ». Suivre et Masquer ne sont pas ici : ils sont sur les tuiles et les lignes.
 *  - « POINT DE VUE » (quand la page le donne) : lit le match depuis ce joueur, son camp devenant l'allié (couleurs, frise,
 *    statistiques), sans bouger la caméra. C'est la SEULE commande de la barre de caméra qui n'y est plus : la caméra ne
 *    propose que « Suivre ». Jamais cachée : sur le joueur dont le point de vue est déjà pris, et sur un joueur sans ligne de
 *    tableau de score, elle est GRISÉE (`aria-disabled`, elle reste au focus) et l'infobulle dit pourquoi (cf. `ficheViewpoint`).
 *
 * Chaque action a UNE infobulle d'une phrase. Les boutons sont accessibles au clavier : le focus se voit par un anneau. La
 * souris ne prend pas le focus et Espace reste « Lecture » (`PRESS_GUARDS`), comme pour tout bouton du rejeu.
 */
import type { CSSProperties, ReactNode } from 'react'

import { REPLAY_TEXT, type ReplayLocale } from '../../i18n/i18n'
import { COTES_FICHE_INSTANT } from '../../model/cotesFicheInstant'
import { PRESS_GUARDS } from '../replayPressGuards'
import { SideIcon, SoloIcon } from './ficheIcons'
import type { FicheViewpoint } from './ficheViewpoint'

const C = COTES_FICHE_INSTANT.actions

/** Le contour : un petit bouton à bord fin, texte discret ; actif, le fond d'accent et le contour d'anneau. */
const BUTTON_CLASS =
  'inline-flex shrink-0 cursor-pointer items-center whitespace-nowrap border font-medium transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring'
const IDLE_CLASS = 'border-border text-muted-foreground hover:bg-accent hover:text-accent-foreground'
const ACTIVE_CLASS = 'border-ring bg-accent text-accent-foreground'
const UNAVAILABLE_CLASS = 'cursor-not-allowed border-border text-muted-foreground'

const BUTTON_STYLE: CSSProperties = {
  height: C.hauteurPx,
  borderRadius: C.rayonPx,
  paddingLeft: C.margeGauchePx,
  paddingRight: C.margeDroitePx,
  gap: C.ecartIconePx,
  fontSize: C.taillePx,
}

interface FicheActionsProps {
  /** Le nom accessible du groupe : le nom du joueur. */
  name: string
  /** Vrai quand ce joueur est « seul » : tous les autres joueurs sont masqués. */
  solo: boolean
  /** « Seul » sur ce joueur, ou tout réafficher s'il l'est déjà. */
  onSolo: () => void
  locale: ReplayLocale
  /** Le point de vue de la page, pour ce joueur ; absent = pas de bouton. */
  takeViewpoint?: FicheViewpoint
}

function ActionLabel({ icon, children }: { icon: ReactNode; children: ReactNode }) {
  return (
    <>
      {icon}
      <span>{children}</span>
    </>
  )
}

export function FicheActions({ name, solo, onSolo, locale, takeViewpoint }: FicheActionsProps) {
  const t = REPLAY_TEXT[locale]
  const text = t.playerPanel.solo
  const side = t.playerPanel.viewpoint
  const unavailable = takeViewpoint ? takeViewpoint.current || takeViewpoint.inert : false
  const sideHint = takeViewpoint?.current ? side.hintCurrent : takeViewpoint?.inert ? t.viewpointNoData : side.hint
  return (
    <div role="group" aria-label={name} data-replay-fiche-actions="" className="flex flex-wrap items-center" style={{ gap: C.ecartPx }}>
      <button
        type="button"
        className={`${BUTTON_CLASS} ${solo ? ACTIVE_CLASS : IDLE_CLASS}`}
        style={BUTTON_STYLE}
        aria-pressed={solo}
        title={solo ? text.hintActive : text.hint}
        {...PRESS_GUARDS}
        onClick={onSolo}
      >
        <ActionLabel icon={<SoloIcon px={C.iconePx} />}>{solo ? text.labelActive : text.label}</ActionLabel>
      </button>
      {takeViewpoint && (
        <button
          type="button"
          className={`${BUTTON_CLASS} ${unavailable ? UNAVAILABLE_CLASS : IDLE_CLASS}`}
          style={{ ...BUTTON_STYLE, opacity: unavailable ? C.indisponibleOpacite : undefined }}
          aria-disabled={unavailable}
          title={sideHint}
          {...PRESS_GUARDS}
          onClick={() => {
            if (!unavailable) takeViewpoint.onTake()
          }}
        >
          <ActionLabel icon={<SideIcon px={C.iconePx} />}>{side.label}</ActionLabel>
        </button>
      )}
    </div>
  )
}
