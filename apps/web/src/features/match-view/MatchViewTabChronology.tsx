/**
 * MatchViewTabChronology — contenu de l'onglet « Chronologie » de la page match.
 *
 * Extrait de MatchViewPage.tsx au passage à 3 onglets (Général / Chronologie /
 * Joueurs, 2026-08-24) : les blocs sont DÉPLACÉS tels quels depuis la sous-section
 * « Déroulé du match » de l'ancien onglet Détails, dont le sous-titre est conservé.
 *
 * TROIS BLOCS L'ONT QUITTÉ LE 2026-09-19 pour le nouvel onglet « Contrôle » : le bilan d'équipement, le contrôle des armes et
 * l'occupation du terrain. Aucun des trois n'est une lecture chronologique — ils disent QUI A
 * TENU QUOI, pas QUAND. Cet onglet ne garde que ce qui se lit sur un axe de temps.
 */
import { EngagementMatchSection } from '@/features/engagement/EngagementMatchSection'
import { FeatureGate } from '@/lib/capabilities/FeatureGate'
import type {
  MatchHighlightEvent,
  MatchImpactBadge,
  MatchObjectiveEvent,
  MatchScoreboardRow,
  MatchTugOfWarBin,
  MatchViewCadence,
} from '@/lib/api/types'
import { DetailSection } from '@/components/ui/detail-section'
import { MatchCadenceChart } from './MatchCadenceChart'
import { MatchImpactBadgesBar } from './MatchImpactBadgesBar'
import { MatchKDCumulChart } from './MatchKDCumulChart'
import { MatchNumbersAdvantageChart } from './MatchNumbersAdvantageChart'
import { MatchScoreCurveChart } from './MatchScoreCurveChart'
import { MatchScoreDeltaChart } from './MatchScoreDeltaChart'
import { MatchScoreEventsChart } from './MatchScoreEventsChart'
import { MatchTugOfWarChart } from './MatchTugOfWarChart'
import { useMatchEndMs } from './useMatchEndMs'
import type { MatchViewText } from './i18n'
import { SCORE_TIMELINE_EVENTS } from '@/lib/halo/scoreTimelineKind'

interface Props {
  playerSlug: string
  matchId: string
  replayAvailable: boolean
  impactBadges: MatchImpactBadge[]
  highlightEvents: MatchHighlightEvent[]
  scoreboard: MatchScoreboardRow[]
  meXUID: string | null
  objectiveEvents: MatchObjectiveEvent[] | undefined
  tugOfWar: MatchTugOfWarBin[]
  cadence: MatchViewCadence | null | undefined
  /**
   * `header.score_timeline_kind` — la lecture du bloc « Score dans le temps » décidée par
   * la DONNÉE du titre : rien (le mode marque au frag), des barres aux instants de marque,
   * ou la courbe. Absent = la courbe, le repli sûr.
   */
  scoreTimelineKind?: string
  /**
   * `header.t0_ms` — le countdown d'avant-match, en ms. IL FAIT L'AXE COMMUN DE CET ONGLET :
   * « Frags cumulés » date ses points en `event_time_ms`, dont le zéro est le coup d'envoi
   * PARCE QUE le serveur a retranché ce countdown ; le bloc « Score dans le temps », lui,
   * vient du film, qui compte depuis son premier paquet de position. Sans cette valeur, les
   * deux blocs empilés l'un sous l'autre nommeraient « 0m00s » deux instants distants de
   * −24 à +4,5 s (registre 2026-09-05, P0-7). La conversion vit dans `lib/replay/matchClock`.
   */
  t0Ms?: number
  /** `header.lead_share` / `header.lead_changes` — la Mainmise, rappelée sous « Écart de score ». */
  leadShare?: number
  leadChanges?: number
  t: MatchViewText
}

export function MatchViewTabChronology({
  playerSlug,
  matchId,
  replayAvailable,
  impactBadges,
  highlightEvents,
  scoreboard,
  meXUID,
  objectiveEvents,
  tugOfWar,
  cadence,
  scoreTimelineKind,
  t0Ms,
  leadShare,
  leadChanges,
  t,
}: Props) {
  // Fin du match lue sur le film : le bord commun des cinq graphiques empilés (`matchTimeAxis`).
  const endMs = useMatchEndMs(playerSlug, matchId, replayAvailable, t0Ms)
  return (
    /* §1 — Déroulé du match (lecture chronologique) */
    <DetailSection title={t.sectionFlow}>
      {/* Faits marquants en rangée, puis « Frags cumulés » sur TOUTE la largeur : son tracé commence au même pixel que
          les graphiques pleine largeur du dessous (`matchTimeGrid`), une colonne à côté de lui le décalait. */}
      <MatchImpactBadgesBar
        badges={impactBadges}
        scoreboard={scoreboard}
        t={t}
        playerSlug={playerSlug}
        matchId={matchId}
        replayAvailable={replayAvailable}
      />
      <MatchKDCumulChart
        events={highlightEvents}
        badges={impactBadges}
        scoreboard={scoreboard}
        meXUID={meXUID}
        objectiveEvents={objectiveEvents}
        endMs={endMs}
        t={t}
      />

      {/* Le SCORE DANS LE TEMPS (film) ouvre le déroulé : c'est le fil du match.
          Sans artefact il ne rend rien, et la mise en page ne bouge pas.

          DEUX LECTURES, ET C'EST LA DONNÉE QUI TRANCHE (`header.score_timeline_kind`,
          regulation.toml [score_timeline]) : les modes qui marquent en trois à cinq fois
          (drapeau, colline, bombe) prennent les BARRES d'instants — une courbe y serait un
          escalier vide ; les autres gardent la courbe. En Slayer, la courbe s'efface d'
          elle-même : « Frags cumulés » vient de le dire, juste au-dessus.

          LES DEUX LECTURES REÇOIVENT `t0Ms`, ET C'EST CE QUI LES MET SUR L'AXE DU BLOC
          CI-DESSUS : le film compte depuis son premier paquet de position, les frags depuis
          le coup d'envoi (cf. la prop). */}
      {scoreTimelineKind === SCORE_TIMELINE_EVENTS ? (
        <MatchScoreEventsChart
          playerSlug={playerSlug}
          matchId={matchId}
          replayAvailable={replayAvailable}
          scoreboard={scoreboard}
          meXUID={meXUID}
          t0Ms={t0Ms}
          t={t}
        />
      ) : (
        <MatchScoreCurveChart
          playerSlug={playerSlug}
          matchId={matchId}
          replayAvailable={replayAvailable}
          scoreboard={scoreboard}
          meXUID={meXUID}
          t0Ms={t0Ms}
          scoreTimelineKind={scoreTimelineKind}
          t={t}
        />
      )}

      {/* L'ÉCART DE SCORE puis la SUPÉRIORITÉ NUMÉRIQUE : deux angles de lecture du même film,
          pleine largeur, sous le score et sur le même axe des temps (`t0Ms`). L'écart ne
          consulte PAS `scoreTimelineKind` : il vit du score du rejeu dans tous les modes, Assassin
          compris (plan 8.1.2, D-9) — c'est la courbe, et elle seule, que `hidden` efface.
          Sans film, les deux restent à l'écran avec le bloc vide canonique. */}
      <MatchScoreDeltaChart
        playerSlug={playerSlug}
        matchId={matchId}
        replayAvailable={replayAvailable}
        scoreboard={scoreboard}
        meXUID={meXUID}
        t0Ms={t0Ms}
        leadShare={leadShare}
        leadChanges={leadChanges}
        t={t}
      />
      <MatchNumbersAdvantageChart
        playerSlug={playerSlug}
        matchId={matchId}
        replayAvailable={replayAvailable}
        scoreboard={scoreboard}
        meXUID={meXUID}
        t0Ms={t0Ms}
        t={t}
      />

      {/* Dominance | Cadence des frags */}
      <div className="grid grid-cols-1 gap-4 @grille-lg/page:grid-cols-2">
        <MatchTugOfWarChart
          bins={tugOfWar}
          events={highlightEvents}
          scoreboard={scoreboard}
          meXUID={meXUID}
          objectiveEvents={objectiveEvents}
          t={t}
        />
        <MatchCadenceChart
          cadence={cadence}
          scoreboard={scoreboard}
          meXUID={meXUID}
          t={t}
        />
      </div>

      {/* Engagement — remonté ici (avant Frags différentiel cumulé).
          Gaté sur `engagement` : évite le fetch + la carte placeholder
          pour un titre sans score d'engagement intra-match. */}
      <FeatureGate capability="engagement">
        <EngagementMatchSection
          playerSlug={playerSlug}
          matchId={matchId}
          granularity="intra"
          timeAxisEndMs={endMs}
          emptyBehavior="placeholder"
        />
      </FeatureGate>
    </DetailSection>
  )
}
