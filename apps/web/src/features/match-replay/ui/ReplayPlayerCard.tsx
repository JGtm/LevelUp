/**
 * ReplayPlayerCard — LA FICHE D'UN JOUEUR, une seule, dans les deux cadres : une ligne dans la colonne du Standard, une
 * tuile dans la rangée du Cinéma, une mini pour les grandes équipes (`forme`, cotes de `GABARIT_FICHE`).
 *
 * LA FORME « OURLET À BARRES » : une ligne pour le nom, les cellules d'équipement (arme, seconde arme, grenade,
 * équipement, objectif) et les compteurs F / M / A ; dessous, le bouclier au-dessus de la santé sur toute la largeur.
 * Sur la tuile les cellules passent sous le nom ; sur la mini il ne reste que le nom, les barres et, dans la colonne
 * seulement (`compteurs`), les compteurs F / M / A à droite du nom : la rangée du Cinéma n'a pas leur place. Le fond est un
 * aplat. AUCUN EFFET NE RECOUVRE UN TEXTE NI UNE ICÔNE : ils vivent sur le bord, dans l'ourlet ou sous le contenu
 * (`ReplayCardFx`, `styles/replay-card.css`), et la fiche garde sa marge intérieure.
 *
 * AUCUNE PILULE NI ÉTIQUETTE D'ÉTAT OU D'ÉQUIPEMENT : un état se lit à l'effet et à l'icône, son nom n'est qu'en
 * infobulle (`fx.title`). Le paquetage détaillé (munitions, stock par type de grenade, charges) est dans la fiche
 * détaillée du joueur, jamais déplié ici.
 *
 * LA FICHE NE CHANGE JAMAIS DE TAILLE NI DE PLACE selon l'état (mort, ouverte, suivie, masquée, en attente) : sa hauteur
 * est celle de sa forme, la colonne des actions (Suivre, Masquer) est réservée, et le texte de la mort ou de l'attente
 * prend la place des barres. Un joueur mort écrit « Réapparition dans N s » (« Réapp. N s » sur la tuile et la mini).
 *
 * LA FICHE NE LIT RIEN ET NE CALCULE RIEN : `playerCardReadings` relit l'état, les armes, les zones, l'objectif et les
 * effets ; `ReplayCardKit` les cellules ; `countersShown` les compteurs. Les âges de lecture et la scène des effets
 * viennent de `useCardScene`, construits une fois par la colonne ou la rangée. TROIS RÈGLES QUI NE SE NÉGOCIENT PAS :
 *   1. Une valeur non lue s'affiche comme une lacune, jamais comme un zéro ni une moyenne.
 *   2. Une lecture ancienne PÂLIT et dit son âge — l'inventaire ne se lit qu'aux images-clés, une toutes les ~20 s.
 *   3. Aucun littéral de couleur : les rôles passent par des jetons sémantiques ; le camp suit le point de vue et la
 *      palette d'accessibilité (`campInk`).
 *
 * UNE PLACE EN ATTENTE (`ReplaySeatWaiting`) est la même boîte, tiretée : place LIBRE (aucun nom : un joueur parti n'est
 * jamais affiché) ou occupant PAS ENCORE APPARU (son nom, et rien d'autre). Un clic rend la page (`onCard`) au contrat
 * des fiches-boutons (`data-replay-player-card`, gardes d'appui).
 */
import type { Allegiance } from '@/lib/replay/filmAllegiance'

import { CardFxBackdrop, CardFxRings, RepairCrosses } from './ReplayCardFx'
import { ReplayCardBars } from './ReplayCardBars'
import { ReplayCardKit } from './ReplayCardKit'
import { ReplayCountersBadge } from './ReplayCountersBadge'
import { ReplayTileActionButtons } from './ReplayTileActionButtons'
import { ficheStyle } from './ficheVars'
import { pressProps } from './replayCardPress'
import type { CardScene } from '../hooks/useCardScene'
import { campInk } from '../model/campInk'
import type { FicheForme } from '../model/cardGabarit'
import { playerCardReadings, seatWaitingReading } from '../model/playerCardReadings'
import { playerScoreAt, type InstantScoreSeries } from '../model/playerInstantScore'
import type { TileActions } from '../model/playerTileActions'
import { respawnShort, respawnText } from '../model/rosterRowReadings'
import { REPLAY_TEXT, type ReplayLocale } from '../i18n/i18n'
import type { ReplayDocumentReady } from '../../../lib/replay/replayNormalize'
import type { ReplayPlayer } from '../../../lib/replay/rosterLogic'

export interface ReplayPlayerCardProps {
  /** La forme de la fiche : la ligne du Standard, la tuile du Cinéma, la mini des grandes équipes. */
  forme: FicheForme
  player: ReplayPlayer
  doc: ReplayDocumentReady
  frame: number
  locale: ReplayLocale
  /** Âges de lecture, scène des effets et calque de score, construits une fois par la colonne ou la rangée (`useCardScene`). */
  scene: CardScene
  /** Le score personnel de chaque joueur du lobby, rangé une fois par document (`readInstantScoreSeries`). */
  scores: InstantScoreSeries
  /** L'allégeance du camp du joueur, vue du joueur regardé : la couleur de la pastille devant le nom. */
  ally: Allegiance
  /**
   * Vrai = le joueur regardé par la page (le point de vue) : sa pastille de camp devient un anneau. Il se distingue du
   * joueur que la caméra suit (`actions.followed`), qui porte la bordure de suivi ; un joueur peut être les deux.
   */
  tracked?: boolean
  /** Vrai = la fiche détaillée de ce joueur est ouverte (`aria-pressed`, bordure et voile). */
  selected?: boolean
  /** Un clic sur la fiche, avec la clé de roster du joueur. Absent = fiche inerte. */
  onCard?: (xuid: string) => void
  /** Suivre et l'œil de CE joueur : absent = la fiche n'a pas ces boutons. */
  actions?: TileActions
  /** Vrai = la mini porte les compteurs F / M / A à droite du nom. La ligne et la tuile les portent toujours. */
  compteurs?: boolean
}

/** Les classes de la boîte : sa forme, son état de vie, ses effets, et ce que la page en fait. */
function boxClasses(parts: {
  forme: FicheForme
  alive: boolean
  departed: boolean
  stateClasses: string
  press: boolean
  selected: boolean
  /** La caméra suit ce joueur. */
  followed: boolean
  /** Le point de vue du match est ce joueur. */
  viewpoint: boolean
  hidden: boolean
  actions: boolean
  breaking: boolean
  respawning: boolean
  /** La mini porte ses compteurs : sa grille gagne la colonne F / M / A. */
  miniCompteurs: boolean
}): string {
  return [
    'rc',
    `rc--${parts.forme}`,
    parts.miniCompteurs ? 'rc--kda' : '',
    // Un joueur PARTI n'est pas mort : sa fiche prend l'habit d'une place sans joueur.
    parts.departed ? 'rc--seat rc--departed' : parts.alive ? '' : 'rc--dead',
    parts.stateClasses,
    parts.press ? 'rc--press' : '',
    parts.press && parts.selected ? 'rc--sel' : '',
    parts.followed ? 'rc--fol' : '',
    parts.viewpoint ? 'rc--pov' : '',
    parts.hidden ? 'rc--hid' : '',
    parts.actions ? 'group' : '',
    parts.breaking ? 'rc--brk' : '',
    parts.respawning ? 'rc--resp' : '',
  ]
    .filter(Boolean)
    .join(' ')
}

export function ReplayPlayerCard({
  forme, player, doc, frame, locale, scene, scores, ally, tracked = false, selected = false, onCard, actions, compteurs = false,
}: ReplayPlayerCardProps) {
  const t = REPLAY_TEXT[locale]
  const avecCompteurs = forme !== 'mini' || compteurs
  const read = playerCardReadings({
    player, doc, frame, presence: scene.presence, flashFrames: scene.flashFrames,
    vitalityWindows: scene.vitalityWindows, scoreTimeline: scene.scoreTimeline, fxScene: scene.fxScene, text: t,
  })
  const { live, state, fx, zones, name } = read
  const press = onCard
    ? { label: t.playerPanel.cardOpenFmt(name), selected, onActivate: () => onCard(player.xuid) }
    : undefined
  const respawning = fx.ringClass === 'rc-fx-resp'
  const className = boxClasses({
    forme,
    alive: state.alive,
    departed: state.departed,
    stateClasses: fx.stateClasses,
    press: press !== undefined,
    selected,
    followed: actions?.followed === true,
    viewpoint: tracked,
    hidden: actions?.hidden === true,
    actions: actions !== undefined,
    breaking: fx.breakDelay !== null,
    respawning,
    miniCompteurs: forme === 'mini' && compteurs,
  })
  const style = {
    ...ficheStyle(forme, campInk(ally)),
    '--rc-brk-delay': fx.breakDelay ?? undefined,
    '--rc-resp-delay': respawning ? (fx.flashDelay ?? undefined) : undefined,
  }
  // Le nom d'un état n'est jamais écrit sur la fiche : la phrase de chaque état actif, puis le point de vue et le masquage, sont en infobulle.
  const title = [
    fx.title,
    actions?.followed ? t.roster.cameraFollowed : null,
    tracked ? t.roster.viewpointOf : null,
    actions?.hidden ? t.playerPanel.tile.hiddenMention : null,
  ]
    .filter(Boolean)
    .join(' · ')
  const long = forme === 'ligne'
  const shortText = !long && !state.departed
  return (
    <div
      data-replay-card={forme}
      className={className}
      style={style}
      title={title || undefined}
      {...(press ? pressProps(press) : {})}
    >
      <CardFxBackdrop fx={fx} />
      <div className="rc-in">
        <div className="rc-nm">
          <span aria-hidden className="rc-dot" />
          <b title={name}>{name}</b>
          {player.bot === true && <span className="rc-bot" title={t.roster.botHint}>{t.roster.bot}</span>}
        </div>
        {forme !== 'mini' && (
          <ReplayCardKit
            base={{ doc, frame, locale, readingFull: scene.readingFull }}
            slot={state.alive ? state.life?.slot : undefined}
            equipped={read.equipped}
            filmIndex={read.filmIndex}
            equipment={read.equipment}
            objective={read.objective}
          />
        )}
        {avecCompteurs && (
          <ReplayCountersBadge board={player.board} live={live} score={playerScoreAt(scores, player, frame)} locale={locale} />
        )}
        {state.alive ? (
          <ReplayCardBars state={state} fade={scene.vitalityFade} locale={locale} overshield={fx.states.overshield} />
        ) : (
          <span className="rc-rsp">
            <span title={shortText ? respawnText(state, doc, frame, t) : state.departed ? t.presenceLeft : t.eliminatedLabel}>
              {shortText ? respawnShort(state, doc, frame, t) : respawnText(state, doc, frame, t)}
            </span>
          </span>
        )}
      </div>
      <span className="rc-act">
        {fx.states.repair && <RepairCrosses />}
        {actions && <ReplayTileActionButtons name={name} actions={actions} locale={locale} className="contents" />}
      </span>
      <CardFxRings fx={fx} zones={zones} />
    </div>
  )
}

/**
 * ReplaySeatWaiting — LA FICHE D'UNE PLACE SANS FICHE, de même boîte et de même hauteur qu'une fiche (rien ne bouge) :
 *
 *	`occupant` nul — LA PLACE LIBRE : personne ne la tient à l'instant lu, son occupant est parti et son remplaçant n'est pas
 *	  encore arrivé, ou elle attend son premier occupant. Elle reste à l'écran parce que le nombre de places est FINI
 *	  (règle des places) : la retirer ferait croire à une équipe plus petite, et la grille sauterait d'un cran puis
 *	  reviendrait. Elle ne montre AUCUN nom — un joueur parti n'est jamais affiché : sa ligne du nom ne porte qu'un espace
 *	  insécable, qui la tient à la hauteur d'une fiche sans rien écrire ;
 *	un `occupant` — IL TIENT LA PLACE, SANS CORPS ENCORE : au coup d'envoi, ou à son arrivée, avant sa première
 *	  apparition. Son nom, écrit comme sur sa fiche (`cardName`), et son état à la place des barres : ni vitalité, ni
 *	  armes, ni compteurs, ni actions — lui prêter un état serait inventer.
 */
export function ReplaySeatWaiting({ forme, occupant, locale }: {
  forme: FicheForme
  occupant: ReplayPlayer | null
  locale: ReplayLocale
}) {
  const { name, label, hint } = seatWaitingReading(occupant, REPLAY_TEXT[locale])
  return (
    <div
      data-replay-card={forme}
      data-replay-seat=""
      className={`rc rc--${forme} rc--seat${name === null ? ' rc--vacant' : ''}`}
      style={ficheStyle(forme, 'var(--border)')}
      title={hint}
    >
      <div className="rc-in">
        <div className="rc-nm">
          <b aria-hidden={name === null || undefined} title={name ?? undefined}>{name ?? ' '}</b>
        </div>
        <span className="rc-rsp"><span>{label}</span></span>
      </div>
    </div>
  )
}
