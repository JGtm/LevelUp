/** MatchViewPage — détail d'un match (4 onglets : Général, Chronologie, Armes et terrain, Joueurs). */
import { useRef, type ReactNode } from 'react'
import { useParams, useSearch, useNavigate, useRouter } from '@tanstack/react-router'
import { Card, CardContent } from '@/components/ui/card'
import { Button } from '@/components/ui/button'
import { DetailSection } from '@/components/ui/detail-section'
import { StickyTabBar } from '@/components/foundations/StickyTabBar'
import { useFriendGamertags } from '@/features/friends/queries'
import { FeatureGate } from '@/lib/capabilities/FeatureGate'
import { useMatchView, useMatchObjectiveEvents, useMatchPositions } from './queries'
import {
  MatchBreadcrumb,
  MatchNavigationBar,
  MatchNavInline,
  MatchHeaderCard,
  MatchFoldedBar,
} from './MatchHeader'
import { FOLDED_BAR_HEIGHT_PX, useHeaderFolded } from './useHeaderFolded'
import { useMatchNavigation } from './useMatchNavigation'
import { MatchNotices } from './MatchNotices'
import { MatchSummaryCardsSection } from './MatchStatCards'
import { MatchKdaExpectedChart, MatchSpreeChart, MatchSummaryRadarChart } from './MatchSummaryCharts'
import { MatchMediaTab } from './MatchMediaTab'
import { MatchHighlightsSection } from './MatchHighlightsSection'
import {
  MatchMedalsSection,
  MatchCitationsSection,
  MatchNativeCommendationsSection,
} from './MatchSummaryMedalsAndCitations'
import { MatchViewTabChronology } from './MatchViewTabChronology'
import { MatchViewTabArsenal } from './MatchViewTabArsenal'
import { MatchViewTabPlayers } from './MatchViewTabPlayers'
import { matchStartText } from '@/lib/formatters/matchStart'
import { matchViewManifest } from '@/lib/i18n/generated/match_view'
import { buildMatchHeadingStr } from './format'
import { MATCH_VIEW_TEXT, type MatchViewLocale } from './i18n'
import type { MatchViewTab } from './tabs'
import type { MatchViewRadarSeries, MatchViewResponse } from '@/lib/api/types'
import { PageUnavailable } from '@/components/ui/page-unavailable'
import { DataUpdating } from '@/components/ui/data-updating'
import { apiErrorCode } from '@/lib/api/client'
import { useDbBusyView } from '@/lib/api/useDbBusy'
import { useAppShellStore } from '@/stores/appShellStore'

// Libellés résolus au rendu via MATCH_VIEW_TEXT (GH2-B2 : bilingue). Les ids
// canoniques et la rétro-compat des deep-links vivent dans `./tabs`.
const TABS: {
  id: MatchViewTab
  labelKey: 'tabGeneral' | 'tabChronology' | 'tabArsenal' | 'tabPlayers'
}[] = [
  { id: 'summary', labelKey: 'tabGeneral' },
  { id: 'chronology', labelKey: 'tabChronology' },
  { id: 'arsenal', labelKey: 'tabArsenal' },
  { id: 'players', labelKey: 'tabPlayers' },
]

export function MatchViewPage() {
  const { playerSlug, matchId } = useParams({ strict: false }) as {
    playerSlug: string
    matchId: string
  }
  const { tab } = useSearch({
    from: '/{-$lang}/t/$titleSlug/players/$playerSlug/matches/$matchId',
  })
  const activeTab: MatchViewTab = tab ?? 'summary'
  const navigate = useNavigate({ from: '/{-$lang}/t/$titleSlug/players/$playerSlug/matches/$matchId' })
  const router = useRouter()
  const setActiveTab = (next: MatchViewTab) => {
    navigate({ search: (prev) => ({ ...prev, tab: next }), replace: true }).catch(() => {})
  }
  const matchViewQuery = useMatchView(playerSlug, matchId)
  const { data, isPending, isError, error, refetch } = matchViewQuery
  const busyView = useDbBusyView(matchViewQuery)
  // Deux calques décodés du film, best-effort : un titre sans film répond 503 et
  // `data` reste undefined — la page s'affiche entière, sans placeholder mort.
  // Chacun n'est tiré QUE sur l'onglet qui le consomme : les événements d'objectif
  // sur Chronologie (frags cumulés, dominance), les positions sur « Armes et terrain »
  // (occupation du terrain, 2026-09-19 ; onglet renommé le 2026-09-22).
  const isChronology = activeTab === 'chronology'
  const isArsenal = activeTab === 'arsenal'
  const { data: objectiveEvents } = useMatchObjectiveEvents(playerSlug, matchId, isChronology)
  const { data: matchPositions } = useMatchPositions(playerSlug, matchId, isArsenal)
  const friendGamertags = useFriendGamertags(playerSlug)
  const locale = useAppShellStore((s) => s.locale)
  const t = MATCH_VIEW_TEXT[locale]

  // Page sans contenu (base occupée, erreur) : la barre de navigation reste, pour continuer à naviguer entre les matchs.
  const withNavigation = (body: ReactNode) => (
    <div className="flex flex-col">
      <MatchBreadcrumb
        playerSlug={playerSlug}
        matchLabel={t.mapUnknown}
        locale={locale}
        action={<MatchNavigationBar playerSlug={playerSlug} matchId={matchId} locale={locale} />}
      />
      <div className="p-6">{body}</div>
    </div>
  )

  if (busyView === 'blocking') {
    // Base occupée (503 db_busy) sans donnée : la vue se relance seule toutes les 5 s (matchViewPollInterval)
    // et le message tient entre deux essais, avant la branche de chargement. Avec des données déjà
    // chargées (`banner`), la page reste et le message passe en bandeau, plus bas.
    return withNavigation(<DataUpdating testId="match-data-updating" />)
  }

  if (isPending) return null

  const goHome = () => {
    navigate({ to: '/{-$lang}/t/$titleSlug/players/$playerSlug/home', params: { playerSlug } }).catch(() => {})
  }
  const goMatches = () => {
    navigate({ to: '/{-$lang}/t/$titleSlug/players/$playerSlug/explorer', params: { playerSlug } }).catch(() => {})
  }
  const goBack = () => {
    if (router.history.length > 1) router.history.back()
    else goMatches()
  }

  if ((isError && busyView !== 'banner') || !data) {
    // ADR 0029 Couche B : match existant mais joueur non-participant (404
    // match_not_participant) ou accès refusé (403 player_forbidden) → page
    // "Indisponible" claire avec navigation, plutôt qu'une page mal renseignée.
    const code = apiErrorCode(error)
    if (code === 'match_not_participant') {
      return (
        <PageUnavailable
          title={t.notParticipantTitle}
          description={t.notParticipantDescription}
          actions={[
            { label: t.navHome, onClick: goHome, variant: 'default' },
            { label: t.navBack, onClick: goBack },
            { label: t.navMatches, onClick: goMatches },
          ]}
        />
      )
    }
    if (code === 'player_forbidden') {
      return (
        <PageUnavailable
          title={t.accessDeniedTitle}
          description={t.accessDeniedDescription}
          actions={[{ label: t.navHome, onClick: goHome, variant: 'default' }]}
        />
      )
    }
    if (code === 'match_not_found') {
      // Match absent du substrat local (jamais synchronisé, ou pas encore) : le
      // backend ne fait plus AUCUN fetch live vers l'API du titre depuis cette
      // page (fallback LIVE retiré le 2026-07-25, cf. BACKLOG "Retirer le
      // fallback LIVE du Match view"). État dédié plutôt qu'un écran d'erreur
      // générique — même famille que match_not_participant ci-dessus.
      return (
        <PageUnavailable
          title={t.notSyncedTitle}
          description={t.notSyncedDescription}
          actions={[
            { label: t.navHome, onClick: goHome, variant: 'default' },
            { label: t.navBack, onClick: goBack },
            { label: t.navMatches, onClick: goMatches },
          ]}
        />
      )
    }
    // 404 strict ou erreur réseau.
    return withNavigation(
      <Card>
        <CardContent className="py-8 text-center">
          <p className="font-medium text-destructive">{t.pageErrorTitle}</p>
          {error && (error as { message?: string }).message && (
            <p className="mt-1 text-xs text-muted-foreground font-mono">
              {(error as { message: string }).message}
            </p>
          )}
          <div className="mt-4">
            <Button variant="outline" size="sm" onClick={() => refetch()}>
              {t.pageRetry}
            </Button>
          </div>
        </CardContent>
      </Card>,
    )
  }

  return (
    <>
      {busyView === 'banner' && (
        <div className="px-6 pt-4">
          <DataUpdating testId="match-data-updating" error={error} />
        </div>
      )}
      <MatchViewContent
        data={data}
        playerSlug={playerSlug}
        matchId={matchId}
        activeTab={activeTab}
        onTabChange={setActiveTab}
        locale={locale}
        objectiveEvents={objectiveEvents}
        matchPositions={matchPositions}
        friendGamertags={friendGamertags}
      />
    </>
  )
}

interface MatchViewContentProps {
  data: MatchViewResponse
  playerSlug: string
  matchId: string
  activeTab: MatchViewTab
  onTabChange: (tab: MatchViewTab) => void
  locale: MatchViewLocale
  objectiveEvents: ReturnType<typeof useMatchObjectiveEvents>['data']
  matchPositions: ReturnType<typeof useMatchPositions>['data']
  friendGamertags: ReturnType<typeof useFriendGamertags>
}

/**
 * La fiche d'un match lu : la navigation entre matchs (un seul écouteur de clavier, partagé par le fil d'Ariane et
 * la barre repliée), la carte d'en-tête, la barre repliée qui la remplace au défilement et les onglets, collés
 * sous la barre une fois la carte sortie de l'écran. Monté seulement quand le match existe : les pages
 * « indisponible » n'ont ni navigation ni raccourcis.
 */
function MatchViewContent({
  data,
  playerSlug,
  matchId,
  activeTab,
  onTabChange,
  locale,
  objectiveEvents,
  matchPositions,
  friendGamertags,
}: MatchViewContentProps) {
  const t = MATCH_VIEW_TEXT[locale]
  const nav = useMatchNavigation(playerSlug, matchId, locale)
  const cardRef = useRef<HTMLDivElement>(null)
  const folded = useHeaderFolded(cardRef)
  const tabs = TABS.map((tab) => ({ id: tab.id, label: t[tab.labelKey] }))
  const { header, rank, summary_tab, combat_tab, team_tab, media_tab, citations_tab } = data
  const matchLabel = buildMatchHeadingStr(header.map_ui, header.mode_ui, locale)
  // Le breadcrumb ajoute la date pour distinguer plusieurs matchs sur la même map/mode
  const startText = matchStartText(header, locale)
  const breadcrumbLabel = startText ? `${matchLabel} · ${startText}` : matchLabel
  // Sécurité : le backend Go peut renvoyer `null` pour les slices non
  // initialisés (`var x []T` non assigné → JSON null). On normalise une fois.
  const scoreboard = team_tab.scoreboard ?? []
  const roster = team_tab.roster ?? []
  const highlightEvents = combat_tab.highlight_events ?? []
  const killerVictim = combat_tab.killer_victim ?? []
  // assist_pairs n'est PAS normalisé en objet vide : son absence est un ÉTAT
  // (aucune ligne de film pour ce match) que le graphe distingue de « mesuré, zéro
  // assistance ». Le combler ici effacerait la distinction avant l'écran.
  const assistPairs = combat_tab.assist_pairs
  const impactBadges = combat_tab.impact_badges ?? []
  const tugOfWar = combat_tab.tug_of_war ?? []

  const meRow = scoreboard.find((r) => r.is_me)
  const meXUID = meRow?.xuid ?? null
  // `radar` est typé `unknown[]` dans le contrat (le générateur OpenAPI a perdu
  // le type d'élément du slice Go `[]MatchViewRadarSeries`). On rétablit le type
  // réel renvoyé par l'API au point de consommation, sans changer la donnée.
  const radarSeries = (data.radar ?? undefined) as MatchViewRadarSeries[] | undefined

  return (
    <div className="flex flex-col">
      <MatchFoldedBar
        header={header}
        rank={rank}
        matchId={matchId}
        playerSlug={playerSlug}
        matchTitle={matchLabel}
        locale={locale}
        nav={nav}
        visible={folded}
      />

      <MatchBreadcrumb
        playerSlug={playerSlug}
        matchLabel={breadcrumbLabel}
        locale={locale}
        action={<MatchNavInline nav={nav} locale={locale} />}
      />

      {/* Carte d'en-tête : image de la carte sous voile, titre, boutons, résultat, performance, rang */}
      <MatchHeaderCard
        header={header}
        rank={rank}
        matchId={matchId}
        playerSlug={playerSlug}
        matchTitle={matchLabel}
        locale={locale}
        cardRef={cardRef}
      />

      {/* La SEULE zone de messages de la page : lecture en échec, données absentes, analyse du
          film, confidentialité (ordre et libellés : matchNotices.logic.ts). */}
      <MatchNotices data={data} t={t} locale={locale} />

      {/* Onglets : collés en haut de la zone de défilement, sous la barre repliée une fois la carte sortie. */}
      <StickyTabBar
        tabs={tabs}
        active={activeTab}
        onChange={onTabChange}
        ariaLabel={matchViewManifest['match_view.header.title'][locale]}
        top={folded ? FOLDED_BAR_HEIGHT_PX : 0}
      />

      <div className="p-6 space-y-6">
        {activeTab === 'summary' && (
          /* Onglet Général — LE BILAN DU MATCH. Trois sections titrées depuis le
             2026-09-22 (gabarit unique `DetailSection`), plus la bande de KPI qui, elle,
             reste SANS titre : comme sur l'accueil, elle se lit d'elle-même et un titre
             au-dessus n'y ajouterait rien. La répartition des frags et la distance des
             frags ont quitté cet onglet pour « Armes et terrain » : elles disent avec quoi
             on a tué, pas comment le match s'est soldé. */
          <div className="space-y-6">
            <MatchSummaryCardsSection
              kpis={summary_tab.kpis}
              expectedStats={summary_tab.expected_stats}
              offensiveConversion={meRow?.offensive_conversion ?? null}
              defensiveResistance={meRow?.defensive_resistance ?? null}
              damagePerKill={meRow?.damage_per_kill ?? null}
              damagePerDeath={meRow?.damage_per_death ?? null}
            />
            <DetailSection title={t.sectionCombat}>
              <div className="grid grid-cols-1 gap-4 @grille-sm/page:[grid-template-columns:repeat(auto-fit,minmax(280px,1fr))]">
                <MatchKdaExpectedChart
                  kpis={summary_tab.kpis}
                  expectedStats={summary_tab.expected_stats}
                  t={t}
                />
                <MatchSpreeChart
                  kpis={summary_tab.kpis}
                  expectedStats={summary_tab.expected_stats}
                  t={t}
                />
                <MatchSummaryRadarChart
                  radar={radarSeries}
                  meXUID={meXUID}
                  t={t}
                />
              </div>
            </DetailSection>
            {/* Récompenses : Médailles À GAUCHE des Citations — grille fluide
                (auto-fit) : chaque carte garde une largeur pleine ou partagée sans
                cellule orpheline. Halo 5 : commendations NATIVES (citations_tab.
                native_commendations) affichées À LA PLACE des citations dérivées
                d'Infinite (summary_tab.citations vide pour h5). Un seul bloc
                « commendations » par titre. */}
            <DetailSection title={t.sectionRewards}>
              <div className="grid grid-cols-1 gap-4 @grille-sm/page:[grid-template-columns:repeat(auto-fit,minmax(320px,1fr))]">
                <MatchMedalsSection medals={summary_tab.medals ?? []} t={t} />
                {(citations_tab?.native_commendations?.length ?? 0) > 0 ? (
                  <MatchNativeCommendationsSection
                    commendations={citations_tab.native_commendations ?? []}
                    t={t}
                  />
                ) : (
                  <MatchCitationsSection citations={summary_tab.citations ?? []} t={t} />
                )}
              </div>
            </DetailSection>
            {/* Bloc Médias : le dernier BLOC DE CONTENU de l'onglet, seul sur sa rangée, PLEINE largeur
                (règle produit : aucun bloc seul à largeur partielle) ; la section repliée « Temps forts »,
                réduite à son bandeau, le suit. C'est un BLOC à titre
                (SectionCard, comme Médailles et Citations) : le titre « Médias » est DANS
                la carte, qui contient toutes les vignettes ou l'état vide (2026-10-21 ; en
                v7.3.2 titre et contenu vivaient dans une même carte). Une seule porte : la
                capability `media` (le TITRE mesure des captures et des clips). */}
            <FeatureGate capability="media">
              <MatchMediaTab
                items={media_tab.media_items ?? []}
                playerSlug={playerSlug}
                matchId={matchId}
                t={t}
              />
            </FeatureGate>
            {/* Temps forts : JUSTE SOUS le bloc Médias, repliés par défaut ; le titre porte le nombre de moments. La
                section ne dépend pas de la capacité `media` : elle lit la sienne (`highlights`) et ne s'affiche pas du
                tout quand le titre n'en a pas. */}
            <MatchHighlightsSection
              playerSlug={playerSlug}
              matchId={matchId}
              replayAvailable={header.replay_available === true}
              replay3d={header.has_replay_3d === true}
              locale={locale}
            />
          </div>
        )}

        {activeTab === 'chronology' && (
          <MatchViewTabChronology
            playerSlug={playerSlug}
            matchId={matchId}
            replayAvailable={header.replay_available === true}
            impactBadges={impactBadges}
            highlightEvents={highlightEvents}
            scoreboard={scoreboard}
            meXUID={meXUID}
            objectiveEvents={objectiveEvents}
            tugOfWar={tugOfWar}
            cadence={combat_tab.cadence}
            scoreTimelineKind={header.score_timeline_kind}
            t0Ms={header.t0_ms}
            leadShare={header.lead_share}
            leadChanges={header.lead_changes}
            t={t}
          />
        )}

        {activeTab === 'arsenal' && (
          <MatchViewTabArsenal
            playerSlug={playerSlug}
            matchId={matchId}
            replayAvailable={header.replay_available === true}
            scoreboard={scoreboard}
            roster={roster}
            fragDistribution={combat_tab.frag_distribution}
            weaponTools={combat_tab.weapon_tools}
            precision={combat_tab.precision}
            mapUI={header.map_ui}
            modeUI={header.mode_ui}
            killDistance={combat_tab.kill_distance_by_weapon}
            emprise={data.emprise}
            livesNearTeammate={data.lives_near_teammate}
            analysisCauses={header}
            meXUID={meXUID}
            friendGamertags={friendGamertags}
            matchPositions={matchPositions}
            locale={locale}
            t={t}
          />
        )}

        {activeTab === 'players' && (
          <MatchViewTabPlayers
            playerSlug={playerSlug}
            matchId={matchId}
            header={header}
            rank={rank}
            scoreboard={scoreboard}
            roleTimeline={team_tab.role_timeline}
            roster={roster}
            killerVictim={killerVictim}
            assistPairs={assistPairs}
            highlightEvents={highlightEvents}
            citations={summary_tab.citations ?? []}
            encounters={team_tab.encounters ?? []}
            meXUID={meXUID}
            friendGamertags={friendGamertags}
            locale={locale}
            t={t}
          />
        )}
      </div>
    </div>
  )
}
