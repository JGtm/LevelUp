/**
 * ReplayRosterColumn — LES ÉQUIPES EN FICHES, dans la colonne du cadre Standard : les camps l'un sous l'autre, chacun avec son
 * en-tête (pastille à la couleur du camp et son nom), puis une fiche par place. Un seul en-tête de colonne (F / M / A) sous le
 * premier camp, posé au-dessus des compteurs.
 *
 * LES PLACES ET LES CAMPS SONT CEUX DU FILM, comme dans la rangée : une fiche est une PLACE, pas un joueur (`buildSeats`,
 * `groupSeatsByTeam`, `seatTileAt`) — son occupant à l'instant lu, ou la fiche d'attente d'une place libre ou d'un occupant
 * pas encore apparu. Jamais plus de fiches que de places, jamais un joueur parti. En Grande équipe, une place qui ne rend
 * rien à l'image lue garde sa cellule (vide, de la taille d'une fiche) : les paires suivantes ne se décalent pas, chaque joueur
 * garde sa position d'une image à l'autre. Un camp sans désignateur (mode sans camps) n'a ni en-tête ni pastille.
 *
 * UNE SEULE FICHE, DEUX FORMES (`ReplayPlayerCard`) : la LIGNE (nom, cellules d'équipement, F / M / A, barres sur toute la largeur),
 * qui prend la largeur de la colonne ; et, pour une GRANDE ÉQUIPE (`grandeEquipe` : plus de `PLACES_PAR_CAMP_MAX_RANGEE` places dans
 * un camp), la MINI avec ses compteurs F / M / A (`compteurs`), rangée par paires côte à côte sous l'en-tête de camp, sans en-tête de colonne, sans défilement ni
 * compression. Les autres effectifs gardent leurs lignes : la part des équipes est alors une zone à défilement vertical dont les
 * fiches gardent leur hauteur, et l'en-tête de chaque camp reste collé en haut pendant que ses fiches passent. LE DÉFILEMENT GARDE
 * L'OURLET : les anneaux d'une fiche (jusqu'à 5 px hors du bord) ne sont jamais rognés par la zone qui défile, qui leur réserve une
 * marge intérieure et la reprend en marge extérieure (`OURLET_FICHE_PX`) — la fiche garde sa largeur et sa place.
 *
 * LES ACTIONS ARRIVENT PAR PROP (`tileActions`) : Suivre et l'œil de chaque fiche de joueur présent, dans leur colonne réservée.
 * « Tout afficher », visible seulement quand au moins un joueur est masqué, est posé HORS DU FLUX, sur la droite de l'en-tête du
 * premier camp (ou à gauche, sur la cellule vide de l'en-tête de colonne, quand il n'y a pas d'en-tête de camp) : son apparition
 * ou sa disparition ne déplace aucune fiche, le pointeur ne se retrouve jamais sur le bouton d'une autre.
 *
 * LE JOUEUR SUIVI ARRIVE PAR PROP (`tracked`, `playerPanel.tracked`) : la colonne ne le recalcule pas. Les âges de lecture, la
 * scène des effets et le score personnel de chaque joueur sont construits une fois pour toute la colonne.
 */
import { useMemo } from 'react'

import type { Allegiance, FilmAllegiance } from '@/lib/replay/filmAllegiance'

import { ReplayPlayerCard, ReplaySeatWaiting } from './ReplayPlayerCard'
import { ReplayShowAllButton } from './ReplayShowAllButton'
import { useCardScene, type CardScene } from '../hooks/useCardScene'
import { campInk } from '../model/campInk'
import { COTES_COLONNE_FICHES as C, GABARIT_FICHE, OURLET_FICHE_PX, type FicheForme } from '../model/cardGabarit'
import { readInstantScoreSeries, type InstantScoreSeries } from '../model/playerInstantScore'
import { showAllVisible, tileActionsFor, type PlayerTileActions } from '../model/playerTileActions'
import { grandeEquipe } from '../model/rowLayout'
import { buildSeats, groupSeatsByTeam, seatTileAt, sheetRowsOfGroup, type ReplaySeatGroup } from '../model/seatLogic'
import { REPLAY_TEXT, type ReplayLocale } from '../i18n/i18n'
import { campLabel } from '../../../lib/replay/replayCamps'
import type { ReplayDocumentReady } from '../../../lib/replay/replayNormalize'
import type { ReplayPlayer } from '../../../lib/replay/rosterLogic'

export interface ReplayRosterColumnProps {
  doc: ReplayDocumentReady
  /** La jointure film <-> base du match (`model.players`) : la page la construit une fois. */
  players: readonly ReplayPlayer[]
  frame: number
  locale: ReplayLocale
  /** L'allégeance lue dans le film, vue du joueur regardé : elle donne sa couleur à la pastille de chaque camp et de chaque fiche. */
  allegiance: FilmAllegiance
  /** Le joueur au point de vue (le joueur regardé par la page, `playerPanel.tracked`) : la pastille de camp de sa fiche est évidée. */
  tracked: ReplayPlayer | null
  /** Un clic sur la fiche d'un joueur présent (`playerPanel.onCard`), avec sa clé de roster. Absent = fiches inertes. */
  onCard?: (xuid: string) => void
  /** La clé de roster du joueur dont la fiche détaillée est ouverte (`aria-pressed`). */
  selectedXuid?: string | null
  /** Suivre, l'œil et « Tout afficher » (`playerPanel.tileActions`). Absent = ni boutons de fiche ni « Tout afficher ». */
  tileActions?: PlayerTileActions
}

/** L'en-tête d'un camp : sa pastille carrée et son nom ; collé en haut de la zone qui défile. */
function TeamHead({ label, ally }: { label: string; ally: Allegiance }) {
  return (
    <h3
      className="sticky top-0 z-10 flex items-center bg-card font-semibold text-foreground"
      style={{ height: C.enteteCampPx, gap: C.ecartEnteteCampPx, fontSize: C.enteteCampTextePx }}
    >
      <span
        aria-hidden
        className="inline-block shrink-0 rounded-sm"
        style={{ width: C.pastilleEnteteCampPx, height: C.pastilleEnteteCampPx, background: campInk(ally) }}
      />
      <span className="min-w-0 truncate">{label}</span>
    </h3>
  )
}

/**
 * La place de « Tout afficher » : un bloc collant de hauteur NULLE, posé avant l'en-tête du premier camp, dont le bouton
 * est en position absolue — il ne prend aucune place dans le flux. À droite de l'en-tête de camp (20 px, bouton de 18) ;
 * sans en-tête de camp, à gauche, sur la cellule vide de l'en-tête de colonne.
 */
function ShowAllSlot({ locale, onShowAll, onHead }: { locale: ReplayLocale; onShowAll: () => void; onHead: boolean }) {
  return (
    <div data-replay-show-all-slot="" className="sticky top-0 z-20 h-0">
      <ReplayShowAllButton
        locale={locale}
        onShowAll={onShowAll}
        className={`absolute top-px ${onHead ? 'right-0' : 'left-0'}`}
      />
    </div>
  )
}

/**
 * L'en-tête de la colonne F / M / A, une seule fois : son titre entier en infobulle. Il reprend le retrait de la ligne
 * (bordure, marges, colonne des actions) pour tomber au-dessus des compteurs.
 */
function ColumnHead({ locale }: { locale: ReplayLocale }) {
  const r = REPLAY_TEXT[locale].roster
  const g = GABARIT_FICHE.ligne
  return (
    <div
      aria-hidden
      className="flex items-center justify-end text-muted-foreground"
      style={{
        height: C.enteteColonnesPx,
        fontSize: C.enteteColonnesTextePx,
        paddingRight: g.padRight + g.actionsColW + 1,
      }}
    >
      <span title={r.colKdaTitle} className="whitespace-nowrap">{r.colKda}</span>
    </div>
  )
}

/** La cellule d'une place sans rendu à cette image : vide, de la hauteur d'une mini. */
function EmptyCell() {
  return <div aria-hidden data-replay-seat-empty="" style={{ height: GABARIT_FICHE.mini.heightPx }} />
}

/** Ce que le rendu des places d'un camp partage : le document, l'image, la langue, la scène, le joueur suivi, le clic. */
interface SeatCtx extends Pick<ReplayRosterColumnProps, 'doc' | 'frame' | 'locale' | 'tracked' | 'onCard' | 'selectedXuid' | 'tileActions'> {
  scene: CardScene
  scores: InstantScoreSeries
  /** La forme de la fiche : la ligne, ou la mini en Grande équipe. */
  forme: FicheForme
  ally: Allegiance
}

/**
 * Les places d'un camp : UNE FICHE PAR PLACE, À CHAQUE IMAGE — son occupant à l'instant lu, « pas encore apparu » s'il n'a pas de
 * corps, ou la place VIDE. Une place qui ne rend RIEN à cette image (`seatTileAt` nul) ne produit aucune fiche, sauf en Grande
 * équipe : sa cellule est alors gardée, vide (`EmptyCell`), pour que la paire reste une paire.
 */
function seatsOf(group: ReplaySeatGroup, ctx: SeatCtx) {
  const { doc, frame, locale, scene, scores, tracked, onCard, selectedXuid = null, tileActions, forme, ally } = ctx
  return group.seats.map((seat) => {
    const lu = seatTileAt(seat, frame)
    if (lu === null) return forme === 'mini' ? <EmptyCell key={seat.key} /> : null
    if (lu.kind !== 'present' || lu.player === null) {
      return <ReplaySeatWaiting key={seat.key} forme={forme} occupant={lu.player} locale={locale} />
    }
    const player = lu.player
    return (
      <ReplayPlayerCard
        key={seat.key}
        forme={forme}
        player={player}
        doc={doc}
        frame={frame}
        locale={locale}
        scene={scene}
        scores={scores}
        ally={ally}
        tracked={tracked !== null && tracked.xuid === player.xuid}
        selected={selectedXuid === player.xuid}
        onCard={onCard}
        actions={tileActionsFor(tileActions, player.xuid)}
        compteurs
      />
    )
  })
}

export function ReplayRosterColumn({
  doc, players, frame, locale, allegiance, tracked, onCard, selectedXuid = null, tileActions,
}: ReplayRosterColumnProps) {
  const t = REPLAY_TEXT[locale]
  // UNE FICHE EST UNE PLACE, PAS UN JOUEUR : la place et la présence viennent du document.
  const seats = useMemo(() => buildSeats(players, doc), [players, doc])
  // LES COLONNES SONT LES CAMPS DU FILM : un camp par désignateur, jamais un camp « sans équipe ».
  const groups = useMemo(() => groupSeatsByTeam(seats), [seats])
  const labels = useMemo(() => groups.map((g) => campLabel(g, sheetRowsOfGroup(g), t)), [groups, t])
  const scene = useCardScene(doc, players)
  const scores = useMemo(() => readInstantScoreSeries(doc, players), [doc, players])

  if (groups.length === 0) {
    // LE DIAGNOSTIC DU PONT S'AFFICHE AVEC LE CONSTAT : « aucune vie rattachée » sans ses dénominateurs
    // se lirait comme un bug muet.
    const bridge = doc.coverage?.bridge
    return (
      <div className="rounded-lg border border-border bg-card p-3">
        <p className="text-xs text-muted-foreground">{t.rosterEmpty}</p>
        {bridge && (
          <p className="mt-1 text-3xs text-muted-foreground">
            {t.bridgeDiag(bridge.livesNamed, bridge.livesTotal, bridge.slotCollisions)}
          </p>
        )}
      </div>
    )
  }

  // LE SEUIL SE LIT SUR LE NOMBRE DE PLACES PAR CAMP, jamais sur un nom de mode (`grandeEquipe`).
  const compact = grandeEquipe(groups.map((g) => g.seats.length))
  const forme: FicheForme = compact ? 'mini' : 'ligne'
  return (
    <div
      data-replay-roster-column=""
      className={`flex flex-col${compact ? ' shrink-0' : ' min-h-0 overflow-y-auto overflow-x-hidden'}`}
      style={{
        gap: C.ecartCampsPx,
        ...(compact ? {} : { margin: -OURLET_FICHE_PX, padding: OURLET_FICHE_PX }),
      }}
    >
      {groups.map((group, gi) => {
        const ally = allegiance.ofTeam(group.team)
        const places = seatsOf(group, { doc, frame, locale, scene, scores, tracked, onCard, selectedXuid, tileActions, forme, ally })
        return (
          <section key={`camp:${group.team}`} aria-label={labels[gi]} className="flex shrink-0 flex-col">
            {gi === 0 && showAllVisible(tileActions) && (
              <ShowAllSlot locale={locale} onShowAll={tileActions.onShowAll} onHead={group.team >= 0} />
            )}
            {group.team >= 0 && <TeamHead label={labels[gi]} ally={ally} />}
            {compact ? (
              <div
                className="grid"
                style={{ gridTemplateColumns: 'repeat(2, minmax(0, 1fr))', columnGap: C.ecartPairesPx, rowGap: C.ecartPairesPx }}
              >
                {places}
              </div>
            ) : (
              <>
                {gi === 0 && <ColumnHead locale={locale} />}
                <div className="flex flex-col" style={{ gap: C.ecartLignesPx }}>{places}</div>
              </>
            )}
          </section>
        )
      })}
    </div>
  )
}
