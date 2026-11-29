/**
 * ReplayPlayerPanelBody — LE CONTENU COMMUN DE LA FICHE D'UN JOUEUR, indépendant de ce qui la porte : la colonne du
 * Standard et la fenêtre du Cinéma le montent à l'identique. Il ne fait qu'ORDONNER des sections ;
 * chacune est un composant de rendu (`ui/fiche/`) qui reçoit ce qu'il écrit, et tout ce qui se lit vient d'UN hook
 * (`usePlayerInstant`), lu une fois par document et par joueur puis interrogé à chaque image.
 *
 * DE HAUT EN BAS :
 *  - l'IDENTITÉ, collée en haut : pastille de camp, nom (qui ouvre la liste des joueurs), camp, frags / morts / assistances,
 *    flèches joueur précédent / suivant, puis `headEnd` ; c'est le SÉLECTEUR DE JOUEURS des deux cadres ;
 *  - les deux actions (`FicheActions`) : « Seul », une bascule qui masque tous les autres joueurs, et « Lire de son côté »,
 *    qui prend le point de vue ; Suivre et Masquer sont sur les tuiles et les lignes ; la règle est dans `playerPanelLogic` ;
 *  - une région qui DÉFILE (par défaut : `scroll: 'internal'`) : « À l'instant » (`ReplayPlayerNow`), « Depuis le début
 *    du match », « Éliminations par arme », « Antagonistes » (némésis et souffre-douleur du joueur à l'instant),
 *    « Tirs et dégâts », « Grenades lancées », « Ramassages », « Équipement », « Médailles », puis, séparés d'un filet,
 *    « Totaux du match » et « Gestes ».
 *
 * TOUTES LES SECTIONS SONT TOUJOURS ÉCRITES : une section sans donnée garde son titre et montre un texte court dans un
 * cadre pointillé. Ce qui reste absent est une LIGNE dont le film ne porte pas la mesure : jamais un zéro inventé. Un
 * joueur sans ligne de feuille n'a pas de totaux ; un joueur dont les tirs ne sont pas lus en entier n'a ni chiffre de
 * tirs, ni score, ni rang.
 *
 * CE QUE LE CORPS NE PORTE PAS : tout ce qui change d'une surface à l'autre — le retour au fil, la fermeture,
 * l'écoute d'Échap, le nom accessible de la surface, sa hauteur. Le conteneur donne une colonne
 * flex de hauteur bornée (`min-h-0`) et, s'il veut un bouton à droite de l'identité, le passe par `headEnd`. Le corps
 * rend un fragment : ses trois blocs sont les enfants directs du conteneur. Quand le conteneur fait défiler TOUTE la
 * fiche (`scroll: 'outer'`), la région basse ne défile plus d'elle-même et c'est le conteneur qui défile.
 *
 * Le corps reçoit tout par props. Ses boutons suivent la règle des boutons du rejeu : la souris ne prend pas le
 * focus, Espace reste « Lecture » (`PRESS_GUARDS`). Aucun littéral de couleur : l'encre du camp et les neutres sont
 * des jetons sémantiques.
 */
import { useMemo, useState, type ReactNode, type UIEvent } from 'react'

import type { FilmAllegiance } from '@/lib/replay/filmAllegiance'
import { formatClock } from '@/lib/replay/replayLogic'
import type { ReplayDocumentReady } from '@/lib/replay/replayNormalize'
import type { ReplayPlayer } from '@/lib/replay/rosterLogic'

import { useReadingAges } from '../hooks/useCardScene'
import { usePlayerInstant } from '../hooks/usePlayerInstant'
import { REPLAY_TEXT, type ReplayLocale } from '../i18n/i18n'
import { campInk } from '../model/campInk'
import { hasScrolled } from '../model/ficheScroll'
import { COTES_FICHE_INSTANT } from '../model/cotesFicheInstant'
import type { ReplayFeedEntry } from '../model/killFeedLogic'
import type { WeaponIconsByKey } from '../model/killSourceIcons'
import { playerCampLabel } from '../model/playerCampLabel'
import { cardName } from '../model/playerCardReadings'
import { playerMatchTotals } from '../model/playerMatchTotals'
import type { ReplayAntagonists } from '../model/replayAntagonists'
import { displayClockMs, type ReplayWindowBounds } from '../model/replayWindow'
import { FicheActions } from './fiche/FicheActions'
import type { FicheViewpoint } from './fiche/ficheViewpoint'
import { FicheAntagonistes } from './fiche/FicheAntagonistes'
import { FicheDepuisDebut } from './fiche/FicheDepuisDebut'
import { FicheEliminations } from './fiche/FicheEliminations'
import { FicheEquipement } from './fiche/FicheEquipement'
import { FicheGestes, FicheTotaux } from './fiche/FicheGroupes'
import { FicheGrenades, FicheRamassages } from './fiche/FicheLancers'
import { FicheMedailles } from './fiche/FicheMedailles'
import { FicheIdentite } from './fiche/FicheIdentite'
import type { FichePicker } from './fiche/FicheSelecteur'
import { FicheTirs } from './fiche/FicheTirs'
import { ReplayPlayerNow } from './ReplayPlayerNow'


export interface ReplayPlayerPanelBodyProps {
  player: ReplayPlayer
  /** Vrai quand ce joueur est « seul » (tous les autres joueurs sont masqués) : l'état est tenu par la page (`reducePlayerPanel`). */
  solo: boolean
  /** « Seul » sur ce joueur, ou tout réafficher s'il l'est déjà. */
  onSolo: () => void
  doc: ReplayDocumentReady
  /** L'image publiée : tout ce que la fiche écrit est lu à cet instant. */
  frame: number
  /** L'instant courant sur l'axe BRUT du film, et la fenêtre qui le recale pour l'affichage. */
  nowMs: number
  playWindow: ReplayWindowBounds | null
  allegiance: FilmAllegiance
  locale: ReplayLocale
  /** Le lobby du match (`ReplayModel.players`) : le rang, les lancers et l'équipement se lisent parmi eux. */
  players: readonly ReplayPlayer[]
  /** Le fil du rejeu (`ReplayModel.feed`) : éliminations, tirs à la tête et médailles datées. */
  feed: readonly ReplayFeedEntry[]
  /** Les pictogrammes d'arme du titre, par clé : ils nomment les armes que le fil ne nomme pas. */
  weaponIcons: WeaponIconsByKey
  /** La fabrique des antagonistes du match (`ReplayFrameView.antagonists`) : la fiche lit l'index de son joueur. */
  antagonists: ReplayAntagonists
  /** Passer à la fiche d'un autre joueur (clé de roster) : le sélecteur de la rangée d'identité. */
  onCard: (xuid: string) => void
  /** « Lire de son côté » : ce que la page sait du point de vue pour ce joueur ; absent = pas de bouton. */
  takeViewpoint?: FicheViewpoint
  /** Ce que le conteneur pose à droite de l'identité (retour, fermeture) ; rien par défaut. */
  headEnd?: ReactNode
  /**
   * Qui fait défiler la partie basse : le corps lui-même (`'internal'`, défaut : l'identité et les actions restent en
   * place) ou son conteneur (`'outer'` : la région garde sa hauteur naturelle).
   */
  scroll?: 'internal' | 'outer'
  /** Avec `scroll: 'outer'` : le conteneur dit que le corps a défilé (le filet sous la rangée d'identité). Sans objet sinon. */
  scrolled?: boolean
}

/** La région basse du corps, selon qui la fait défiler. */
const LOWER_CLASS: Record<NonNullable<ReplayPlayerPanelBodyProps['scroll']>, string> = {
  internal: 'flex min-h-0 flex-1 flex-col overflow-y-auto pr-1',
  outer: 'flex flex-col',
}

export function ReplayPlayerPanelBody({
  player, solo, onSolo, doc, frame, nowMs, playWindow, allegiance, locale,
  players, feed, weaponIcons, antagonists, onCard, takeViewpoint, headEnd, scroll = 'internal', scrolled: scrolledOuter = false,
}: ReplayPlayerPanelBodyProps) {
  const t = REPLAY_TEXT[locale]
  const name = cardName(player, t)
  const ages = useReadingAges(doc)
  const clock = formatClock(displayClockMs(nowMs, playWindow))
  const view = usePlayerInstant(
    { doc, player, players, feed, matchStartFrame: playWindow?.startFrame ?? null, weaponIcons, locale },
    frame,
  )
  const camp = useMemo(() => playerCampLabel(player, players, t), [player, players, t])
  const totals = useMemo(() => playerMatchTotals(player.board), [player.board])
  const [scrolledInner, setScrolledInner] = useState(false)
  const picker: FichePicker = { players, doc, frame, allegiance, selectedXuid: player.xuid, onCard }

  return (
    <>
      <FicheIdentite
        name={name}
        camp={camp}
        ink={campInk(allegiance.ofXuid(player.xuid))}
        counters={view.identity}
        surface={scroll}
        locale={locale}
        picker={picker}
        scrolled={scroll === 'outer' ? scrolledOuter : scrolledInner}
        headEnd={headEnd}
      />
      <FicheActions name={name} solo={solo} onSolo={onSolo} locale={locale} takeViewpoint={takeViewpoint} />
      <div
        className={LOWER_CLASS[scroll]}
        style={{ gap: COTES_FICHE_INSTANT.ecartSectionsPx[scroll] }}
        onScroll={scroll === 'internal' ? (e: UIEvent<HTMLElement>) => setScrolledInner(hasScrolled(e.currentTarget)) : undefined}
      >
        <ReplayPlayerNow player={player} players={players} doc={doc} frame={frame} clock={clock} ages={ages} locale={locale} />
        <FicheDepuisDebut since={view.since} locale={locale} />
        <FicheEliminations kills={view.kills} locale={locale} />
        <FicheAntagonistes player={player} antagonists={antagonists} players={players} allegiance={allegiance} nowMs={nowMs} locale={locale} />
        <FicheTirs shots={view.shots} locale={locale} />
        <FicheGrenades throws={view.grenadesThrown} locale={locale} />
        <FicheRamassages pickups={view.pickups} locale={locale} />
        <FicheEquipement families={view.equipment} locale={locale} />
        <FicheMedailles medals={view.medals} locale={locale} />
        <FicheTotaux totals={totals} locale={locale} />
        <FicheGestes gestures={view.gestures} clock={clock} locale={locale} />
      </div>
    </>
  )
}
