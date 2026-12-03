/**
 * FicheSelecteur — LE SÉLECTEUR DE JOUEURS DE LA FICHE, porté par la rangée d'identité dans les deux cadres : passer à la
 * fiche d'un autre joueur sans revenir à la colonne ni refermer la fenêtre. Trois pièces, que la rangée dispose :
 *
 *  - LE DÉCLENCHEUR : le nom du joueur (pastille de camp, nom, camp, chevron), un bouton qui ouvre la liste ;
 *  - LES FLÈCHES : joueur précédent et suivant, dans l'ordre de la liste, en bouclant (`model/pickerOrder`) ;
 *  - LA LISTE : les deux équipes côte à côte, le camp du point de vue en premier, chaque joueur avec ses frags / morts /
 *    assistances à l'image lue. Un joueur mort à l'image lue est estompé et le dit (`data-dead`) : il reste choisissable.
 *    Le joueur de la fiche est marqué (`aria-selected`) et le choisir de nouveau ne fait rien.
 *
 * AU CLAVIER : Entrée, Espace ou flèche bas ouvrent la liste, le focus va au joueur de la fiche ; les flèches (et Début, Fin)
 * parcourent la liste, Entrée ou Espace choisissent, Échap la referme et rend le focus au nom. La liste est une couche
 * d'Échap (`data-replay-escape-layer`) : la fiche qui la porte ne se ferme qu'à la frappe suivante. Les touches qu'elle
 * utilise ne remontent pas au clavier du lecteur (Échap et Tab passent).
 *
 * Choisir un joueur ne bouge pas le temps : la fiche change, jamais l'instant lu. Après le choix, le focus est rendu au
 * bouton utilisé : la fenêtre du Cinéma se remonte pour s'ancrer sur la fiche du nouveau joueur, et son focus avec elle.
 *
 * Aucun littéral de couleur : l'encre des camps et les neutres sont des jetons sémantiques. Les boutons suivent la règle des
 * boutons du rejeu (`PRESS_GUARDS`).
 */
import { useEffect, useMemo, useRef, type KeyboardEvent, type ReactNode, type RefObject } from 'react'

import { isEscapeKey, useDismissable } from '@/lib/hooks/useDismissable'
import type { FilmAllegiance } from '@/lib/replay/filmAllegiance'
import { isAliveAt } from '@/lib/replay/replayLogic'
import type { ReplayDocumentReady } from '@/lib/replay/replayNormalize'
import { playerCountersAt, scoreTimelineOf, type ReplayScoreTimelineReady } from '@/lib/replay/scoreTimeline'
import type { ReplayPlayer } from '@/lib/replay/rosterLogic'

import { useDroppableLabel } from '../../hooks/useDroppableLabel'
import { REPLAY_TEXT, type ReplayLocale } from '../../i18n/i18n'
import { campInk } from '../../model/campInk'
import { COTES_FICHE_INSTANT } from '../../model/cotesFicheInstant'
import type { PickerGroup } from '../../model/pickerOrder'
import { cardName, countersShown } from '../../model/playerCardReadings'
import { FOCUS_ATTR, type FocusTarget } from '../../model/pickerFocus'
import { PRESS_GUARDS } from '../replayPressGuards'
import { ChevronDownIcon, NextIcon, PreviousIcon } from './ficheIcons'
import { FicheTriplet } from './FicheTriplet'

const I = COTES_FICHE_INSTANT.identite
const S = COTES_FICHE_INSTANT.selecteur

/** Le facteur de rétrécissement du camp, très au-dessus de celui du nom (1) : le nom garde sa place tant que le camp n'est pas retiré. */
const CAMP_SHRINK = 20

/** Ce que le sélecteur lit de la page : le lobby, l'image lue, l'allégeance du point de vue, le joueur de la fiche et le geste « ouvrir sa fiche ». */
export interface FichePicker {
  players: readonly ReplayPlayer[]
  doc: ReplayDocumentReady
  frame: number
  allegiance: FilmAllegiance
  /** La clé de roster du joueur de la fiche ouverte. */
  selectedXuid: string
  /** Passer à la fiche de ce joueur (clé de roster) : `playerPanel.onCard`. */
  onCard: (xuid: string) => void
}

/** Le déclencheur : pastille de camp, nom, camp, chevron. */
export function SelecteurDeclencheur({ name, camp, ink, open, onToggle, locale, innerRef }: {
  name: string
  camp: string | null
  ink: string
  open: boolean
  onToggle: () => void
  locale: ReplayLocale
  innerRef: RefObject<HTMLButtonElement | null>
}) {
  const t = REPLAY_TEXT[locale]
  const D = I.declencheur
  const [nameRef, campRef, campDropped] = useDroppableLabel<HTMLElement, HTMLElement>(`${name}|${camp}`)
  return (
    <button
      ref={innerRef}
      type="button"
      {...{ [FOCUS_ATTR]: 'name' }}
      aria-haspopup="listbox"
      aria-expanded={open}
      aria-label={t.roster.changePlayer}
      title={t.roster.changePlayer}
      className={`inline-flex min-w-0 shrink cursor-pointer items-center hover:bg-accent hover:text-accent-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring ${open ? 'bg-accent text-accent-foreground' : ''}`}
      style={{ height: D.hauteurPx, paddingInline: D.margeIntPx, borderRadius: D.rayonPx, gap: D.ecartPx }}
      {...PRESS_GUARDS}
      onClick={onToggle}
    >
      <span aria-hidden className="inline-block shrink-0" style={{ width: I.pastillePx, height: I.pastillePx, borderRadius: I.pastilleRayonPx, background: ink }} />
      <b ref={nameRef} className="min-w-0 truncate font-bold" style={{ fontSize: I.nomPx }}>
        {name}
      </b>
      {camp && !campDropped && (
        // Le camp cède sa place avant le nom, et se retire (`useDroppableLabel`) plutôt que de se montrer coupé.
        <small
          ref={campRef}
          className="min-w-0 overflow-hidden whitespace-nowrap text-muted-foreground"
          style={{ fontSize: I.campPx, flexShrink: CAMP_SHRINK }}
        >
          {camp}
        </small>
      )}
      <span className="shrink-0 text-muted-foreground">
        <ChevronDownIcon px={D.chevronPx} />
      </span>
    </button>
  )
}

/** Un bouton carré de la rangée (flèche) : même cote que la croix de la fenêtre. */
function SquareButton({ target, label, onClick, children }: {
  target: FocusTarget
  label: string
  onClick: () => void
  children: ReactNode
}) {
  const B = I.bouton
  return (
    <button
      type="button"
      {...{ [FOCUS_ATTR]: target }}
      aria-label={label}
      title={label}
      className="inline-grid shrink-0 cursor-pointer place-items-center text-muted-foreground hover:bg-muted hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
      style={{ width: B.cotePx, height: B.cotePx, borderRadius: B.rayonPx }}
      {...PRESS_GUARDS}
      onClick={onClick}
    >
      {children}
    </button>
  )
}

/** Les deux flèches : joueur précédent, joueur suivant. */
export function SelecteurFleches({ locale, onStep }: { locale: ReplayLocale; onStep: (step: -1 | 1) => void }) {
  const text = REPLAY_TEXT[locale].playerPanel.picker
  return (
    <span className="flex shrink-0">
      <SquareButton target="previous" label={text.previous} onClick={() => onStep(-1)}>
        <PreviousIcon px={I.bouton.iconePx} />
      </SquareButton>
      <SquareButton target="next" label={text.next} onClick={() => onStep(1)}>
        <NextIcon px={I.bouton.iconePx} />
      </SquareButton>
    </span>
  )
}

/** Une touche du panneau reste au panneau, sauf Échap (qui le ferme) et Tab (qui en sort). */
function keepKeysInPanel(e: KeyboardEvent<HTMLElement>) {
  if (!isEscapeKey(e) && e.key !== 'Tab') e.stopPropagation()
}

/** Les options de la liste, dans l'ordre du DOM (celui des flèches). */
function optionsOf(list: HTMLElement): HTMLElement[] {
  return Array.from(list.querySelectorAll<HTMLElement>('[role="option"]'))
}

/** Les touches de navigation : flèches, Début et Fin déplacent le focus dans la liste. */
function navigate(e: KeyboardEvent<HTMLElement>) {
  keepKeysInPanel(e)
  const options = optionsOf(e.currentTarget)
  const at = options.indexOf(document.activeElement as HTMLElement)
  let next: number | null = null
  if (e.key === 'ArrowDown' || e.key === 'ArrowRight') next = Math.min(options.length - 1, at + 1)
  else if (e.key === 'ArrowUp' || e.key === 'ArrowLeft') next = Math.max(0, at - 1)
  else if (e.key === 'Home') next = 0
  else if (e.key === 'End') next = options.length - 1
  if (next === null || options.length === 0) return
  e.preventDefault()
  options[next]?.focus()
}

function Option({ player, picker, timeline, selected, locale, onChoose }: {
  player: ReplayPlayer
  picker: FichePicker
  /** Le calque de score du film, lu une fois par la liste : les compteurs de chaque joueur à l'image lue. */
  timeline: ReplayScoreTimelineReady | undefined
  selected: boolean
  locale: ReplayLocale
  onChoose: (player: ReplayPlayer) => void
}) {
  const t = REPLAY_TEXT[locale]
  const E = S.entree
  const dead = !player.lives.some((life) => isAliveAt(life, picker.frame))
  const counters = countersShown(playerCountersAt(timeline, player.xuid, picker.frame), player.board)
  const name = cardName(player, t)
  return (
    <button
      type="button"
      role="option"
      aria-selected={selected}
      tabIndex={selected ? 0 : -1}
      data-dead={dead ? 'true' : undefined}
      title={name}
      className={`flex w-full cursor-pointer items-center text-left hover:bg-muted focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring ${selected ? 'bg-accent text-accent-foreground' : ''}`}
      style={{
        height: E.hauteurPx,
        gap: E.ecartPx,
        paddingInline: E.margeIntPx,
        borderRadius: E.rayonPx,
        opacity: dead ? E.mortOpacite : undefined,
      }}
      {...PRESS_GUARDS}
      onClick={() => onChoose(player)}
    >
      <span
        aria-hidden
        className="shrink-0 rounded-full"
        style={{ width: E.pastillePx, height: E.pastillePx, background: campInk(picker.allegiance.ofPlayer(player)) }}
      />
      <span className="min-w-0 flex-1 truncate font-medium" style={{ fontSize: E.nomPx }}>
        {name}
      </span>
      {counters && <FicheTriplet values={counters} fontPx={E.triplePx} separatorMarginPx={1} />}
    </button>
  )
}

function Camp({ group, picker, timeline, locale, onChoose }: {
  group: PickerGroup
  picker: FichePicker
  timeline: ReplayScoreTimelineReady | undefined
  locale: ReplayLocale
  onChoose: (player: ReplayPlayer) => void
}) {
  const H = S.titre
  return (
    <div role="group" aria-label={group.label ?? undefined} data-fiche-selecteur-camp="" className="min-w-0">
      {group.label && (
        <h4
          className="m-0 flex items-center font-semibold text-muted-foreground"
          style={{ gap: H.ecartPx, padding: `${H.margeHautePx}px ${H.margeIntPx}px ${H.margeBassePx}px`, fontSize: H.taillePx }}
        >
          <span
            aria-hidden
            className="inline-block"
            style={{ width: H.pastillePx, height: H.pastillePx, borderRadius: I.pastilleRayonPx, background: campInk(picker.allegiance.ofTeam(group.team)) }}
          />
          {group.label}
        </h4>
      )}
      {group.players.map((player) => (
        <Option key={player.xuid} player={player} picker={picker} timeline={timeline} selected={player.xuid === picker.selectedXuid} locale={locale} onChoose={onChoose} />
      ))}
    </div>
  )
}

/**
 * La liste des joueurs, ouverte sous la rangée (`position: absolute` dans la rangée, de bord à bord). Montée seulement ouverte :
 * son écoute d'Échap et son clic dehors ne vivent que pendant. `onClose` reçoit la raison : Échap rend le focus au nom.
 */
export function SelecteurListe({ groups, picker, locale, triggerRef, onClose }: {
  groups: readonly PickerGroup[]
  picker: FichePicker
  locale: ReplayLocale
  /** Le déclencheur : un clic dessus n'est pas un clic dehors (c'est lui qui bascule la liste). */
  triggerRef: RefObject<HTMLElement | null>
  onClose: (reason: 'escape' | 'outside' | 'choice') => void
}) {
  const t = REPLAY_TEXT[locale].playerPanel.picker
  const timeline = useMemo(() => scoreTimelineOf(picker.doc), [picker.doc])
  const ref = useDismissable<HTMLDivElement>(true, (reason) => onClose(reason), { outside: 'pointerdown', ignore: triggerRef })
  // Le focus entre dans la liste, sur le joueur de la fiche.
  const opened = useRef(false)
  useEffect(() => {
    if (opened.current) return
    opened.current = true
    const selected = ref.current?.querySelector<HTMLElement>('[role="option"][aria-selected="true"]')
    ;(selected ?? ref.current?.querySelector<HTMLElement>('[role="option"]'))?.focus({ preventScroll: true })
  }, [ref])
  const choose = (player: ReplayPlayer) => {
    if (player.xuid !== picker.selectedXuid) picker.onCard(player.xuid)
    onClose('choice')
  }
  return (
    <div
      ref={ref}
      role="listbox"
      aria-label={t.list}
      // UNE COUCHE QU'ÉCHAP FERME AVANT LA FICHE ET LE MODE PLEIN ÉCRAN (cf. useReplayFullscreen).
      data-replay-escape-layer=""
      data-fiche-selecteur-liste=""
      onKeyDown={navigate}
      className="absolute inset-x-0 z-20 grid overflow-y-auto border border-border bg-popover text-popover-foreground shadow-xl"
      style={{
        top: `calc(100% + ${S.ecartSousRangeePx}px)`,
        gridTemplateColumns: 'repeat(2, minmax(0, 1fr))',
        columnGap: S.ecartColonnesPx,
        padding: S.margeIntPx,
        borderRadius: S.rayonPx,
        maxHeight: S.hauteurMaxPx,
      }}
    >
      {groups.map((group) => (
        <Camp key={group.team ?? 'sans-camp'} group={group} picker={picker} timeline={timeline} locale={locale} onChoose={choose} />
      ))}
    </div>
  )
}
