/**
 * Garde-rail structurel (V72-29) — le titre scope TOUTE clé de requête title-dependante.
 *
 * Contexte : une fuite cross-titre (données Halo 5 servies sur Halo Infinite) venait de
 * clés par-joueur SANS `titleSlug` — seule la purge `queryClient.clear()` au switch les
 * séparait, donc toute course (refetch background, réponse en vol) re-exposait des données
 * d'un autre titre. Le correctif : `titleSlug` en 2e segment de chaque clé title-dependante
 * (cf. lib/query/keys.ts en-tête).
 *
 * Ce test verrouille l'invariant en DEUX volets :
 *   1. INVOCATION : chaque fabrique title-scopée, appelée avec un slug sentinelle, DOIT
 *      produire une clé qui contient ce slug. Une fabrique qui « oublie » le slug échoue.
 *   2. COMPLÉTUDE : toute fabrique / constante de `queryKeys` (y compris les namespaces
 *      imbriqués) est classée EXACTEMENT une fois — title-scopée OU agnostique documentée.
 *      Une NOUVELLE fabrique non classée fait échouer le test : impossible d'ajouter une
 *      clé par-joueur sans décider (et documenter) si elle porte le titre.
 *
 * Ajouter une clé => l'ajouter ici (invocation title-scopée) OU dans l'allowlist agnostique
 * avec une justification (cross-titre par nature, préfixe large, global/admin).
 */
import { describe, it, expect } from 'vitest'
import { queryKeys } from './keys'

const P = '__PLAYER__'
const T = '__TITLE_SENTINEL__'
const U = '__USER__'

/**
 * Fabriques dont la clé DOIT contenir un slug de titre. Chaque entrée invoque la vraie
 * fabrique avec le slug sentinelle `T` à sa position réelle (2e segment pour les clés
 * par-joueur ; 1er argument pour les clés asset title-scopées). Le test échoue si `T`
 * n'apparaît pas dans la clé résultante.
 */
const titleScopedInvocations: Record<string, () => readonly unknown[]> = {
  // Filtres (déjà title-scopés avant V72-29 — verrouillés ici).
  filtersResolve: () => queryKeys.filtersResolve(P, T, 'h', 'squad', 'fr'),
  filtersPreview: () => queryKeys.filtersPreview(P, T, 'h', 'fr'),
  // `player` retiré le 2026-07-25 : fabrique sans AUCUN call-site (enrichie du
  // titre « par cohérence » en V72-29, jamais consommée) — code mort supprimé,
  // règle CLAUDE.md n°7. Le volet COMPLÉTUDE ci-dessous (symétrie `stale`) fait
  // échouer ce test si un nom classé disparaît de queryKeys sans être retiré ici.
  // Carrière.
  career: () => queryKeys.career(P, T, 'fr'),
  careerEncounters: () => queryKeys.careerEncounters(P, T),
  careerHighlightMatches: () => queryKeys.careerHighlightMatches(P, T),
  careerTopEncounters: () => queryKeys.careerTopEncounters(P, T),
  careerRivals: () => queryKeys.careerRivals(P, T),
  careerCSRs: () => queryKeys.careerCSRs(P, T, 'fr'),
  achievements: () => queryKeys.achievements(P, T, 'fr'),
  // Matchs / explorer.
  matchHistory: () => queryKeys.matchHistory(P, T, 'h', 1),
  explorer: () => queryKeys.explorer(P, T, 'h'),
  explorerPlayer: () => queryKeys.explorerPlayer(P, T, 'gt', 'x', 1, 'fr'),
  matchView: () => queryKeys.matchView(P, T, 'm', 'fr'),
  matchViewAllLocales: () => queryKeys.matchViewAllLocales(P, T, 'm'),
  matchReplayGeneration: () => queryKeys.matchReplayGeneration(P, T, 'm'),
  matchNeighbors: () => queryKeys.matchNeighbors(P, T, 'm'),
  // Calques décodés du film : un match_id ne vaut que dans son titre, et les trois
  // artefacts (timeline objectif, positions, rejeu 2D) sont produits par titre.
  matchObjectiveEvents: () => queryKeys.matchObjectiveEvents(P, T, 'm'),
  matchPositions: () => queryKeys.matchPositions(P, T, 'm'),
  matchHighlights: () => queryKeys.matchHighlights(P, T, 'm', 'fr'),
  matchReplay: () => queryKeys.matchReplay(P, T, 'm'),
  matchReplay3dState: () => queryKeys.matchReplay3dState(P, T, 'm', 'fr'),
  matchReplay3dDocument: () => queryKeys.matchReplay3dDocument(P, T, 'm'),
  matchReplayContext: () => queryKeys.matchReplayContext(P, T, 'm', 'fr'),
  playerSyncStatus: () => queryKeys.playerSyncStatus(P, T),
  matchReplayBackground: () => queryKeys.matchReplayBackground(P, T, 'm'),
  matchReplayBackgroundImage: () => queryKeys.matchReplayBackgroundImage(P, T, 'm'),
  matchReplayBackgrounds: () => queryKeys.matchReplayBackgrounds(P, T),
  matchReplayBackgroundImages: () => queryKeys.matchReplayBackgroundImages(P, T),
  matchReplayReliefData: () => queryKeys.matchReplayReliefData(P, T, 'm'),
  matchReplayReliefImage: () => queryKeys.matchReplayReliefImage(P, T, 'm'),
  matchReplayCallouts: () => queryKeys.matchReplayCallouts(P, T, 'm'),
  matchReplaySpawnForecast: () => queryKeys.matchReplaySpawnForecast(P, T, 'm', 'fr'),
  // Engagement.
  engagementMatch: () => queryKeys.engagementMatch(P, T, 'm'),
  engagementProfile: () => queryKeys.engagementProfile(P, T),
  engagementTimeseries: () => queryKeys.engagementTimeseries(P, T, 'h', 50),
  engagementSquadSession: () => queryKeys.engagementSquadSession(P, T, [], []),
  // Accueil / palmarès / social.
  home: () => queryKeys.home(P, T, 'fr'),
  homeMatchesPage: () => queryKeys.homeMatchesPage(P, T, 'fr', 'c'),
  homeFavorites: () => queryKeys.homeFavorites(P, T, 'fr'),
  seasonPass: () => queryKeys.seasonPass(P, T, 'fr'),
  palmaresRelations: () => queryKeys.palmaresRelations(P, T),
  palmaresRelationsPage: () => queryKeys.palmaresRelationsPage(P, T, 'fr', 'h'),
  palmaresRelationsMoments: () => queryKeys.palmaresRelationsMoments(P, T, 'fr', 'h'),
  // Onglet Tactique : une carte n'existe que dans son titre, et la grille compte les
  // matchs du titre courant.
  tacticalMaps: () => queryKeys.tacticalMaps(P, T, 'h', 'fr'),
  tacticalMatchIDs: () => queryKeys.tacticalMatchIDs(P, T, 'h'),
  // Le fond d'une carte est title-scopé par le 1er argument (comme `assetMaps` ou
  // `presence`) : c'est une donnée de référence du titre, la même pour tous les joueurs.
  tacticalMapBackground: () => queryKeys.tacticalMapBackground(T, 'map-1'),
  tacticalMapBackgroundFrame: () => queryKeys.tacticalMapBackgroundFrame(T, 'map-1'),
  tacticalMapBackgrounds: () => queryKeys.tacticalMapBackgrounds(T),
  tacticalMapBackgroundElements: () => queryKeys.tacticalMapBackgroundElements(T),
  tacticalMapBackgroundFrames: () => queryKeys.tacticalMapBackgroundFrames(T),
  tacticalMapReliefData: () => queryKeys.tacticalMapReliefData(T, 'map-1'),
  tacticalMapReliefImage: () => queryKeys.tacticalMapReliefImage(T, 'map-1'),
  tacticalMapBackgroundElement: () => queryKeys.tacticalMapBackgroundElement(T, 'map-1'),
  // Le raster de placement (vue d'analyse, phase 5) compte les matchs du titre courant,
  // même raison que `tacticalMaps`.
  tacticalRaster: () => queryKeys.tacticalRaster(P, T, 'map-1', 'h', 'fr'),
  // Le détail d'une cellule (lien « voir dans le rejeu », lot M1) : même raison que
  // `tacticalRaster`.
  tacticalCellule: () => queryKeys.tacticalCellule(P, T, 'map-1', 'h', 'fr'),
  // La lecture des réapparitions adverses compte les matchs du titre courant : même raison.
  tacticalReapparitionsAdverses: () => queryKeys.tacticalReapparitionsAdverses(P, T, 'map-1', 'h', 'fr'),
  tacticalSequence: () => queryKeys.tacticalSequence(P, T, 'map-1', 'h'),
  // Escouade / synthèse / sessions / compare.
  teammates: () => queryKeys.teammates(P, T, 'h', []),
  compositionSessions: () => queryKeys.compositionSessions(P, T, [], true),
  teammatesTop: () => queryKeys.teammatesTop(P, T, 'fr'),
  synthesis: () => queryKeys.synthesis(P, T, 'h', 'fr'),
  sessionDetail: () => queryKeys.sessionDetail(P, T, 'h', 's', 'c', false, 'fr'),
  comparePlayer: () => queryKeys.comparePlayer(P, T, 'gt', 'fr'),
  // Médias (feuilles ; mediaBase est un préfixe large -> agnostique).
  media: () => queryKeys.media(P, T, 'h', 'fr'),
  mediaRail: () => queryKeys.mediaRail(P, T, 5, 'fr'),
  // Temps forts d'un périmètre (onglet de Médias).
  highlightsScope: () => queryKeys.highlightsScope(P, T, 'r', 'fr'),
  mediaAuthors: () => queryKeys.mediaAuthors(P, T),
  mediaAudioConfig: () => queryKeys.mediaAudioConfig(P, T),
  mediaMissing: () => queryKeys.mediaMissing(P, T),
  mediaMergeCandidates: () => queryKeys.mediaMergeCandidates(P, T, null),
  mediaMatchCandidates: () => queryKeys.mediaMatchCandidates(P, T, null, 5, 'fr'),
  // Citations / médailles / commendations / timeseries.
  citations: () => queryKeys.citations(P, T, 'fr'),
  medals: () => queryKeys.medals(P, T, 'fr'),
  commendationTotals: () => queryKeys.commendationTotals(P, T, 'fr'),
  timeseries: () => queryKeys.timeseries(P, T, 'h', 'fr'),
  timeseriesPrecision: () => queryKeys.timeseriesPrecision(P, T, 'h', 'br75', 'fr'),
  trends: () => queryKeys.trends(P, T, 'solo', 'ranked_slayer', 'fr', '', false, ''),
  // Classement.
  leaderboard: () => queryKeys.leaderboard(P, T),
  leaderboardCatalog: () => queryKeys.leaderboardCatalog(P, T, 'fr'),
  // Notifications (feuilles ; notificationsAll est un préfixe large -> agnostique).
  notifications: () => queryKeys.notifications(P, T, 'fr', {}),
  notificationsUnreadCount: () => queryKeys.notificationsUnreadCount(P, T),
  notificationsPreferences: () => queryKeys.notificationsPreferences(P, T),
  // Capabilities data-level du titre (title-scopé par le 1er argument).
  titleDataCapabilities: () => queryKeys.titleDataCapabilities(T),
  // Asset drawer (title-scopé par le 1er argument).
  assetMaps: () => queryKeys.assetMaps(T, 'q', 'fr'),
  assetWeapons: () => queryKeys.assetWeapons(T, 'q', 'fr'),
  assetMedals: () => queryKeys.assetMedals(T, 'q', 'fr'),
  killSourceIcons: () => queryKeys.killSourceIcons(T, 'fr'),
  // Progression (Ascension).
  progressionStreaks: () => queryKeys.progressionStreaks(P, T),
  progressionRecords: () => queryKeys.progressionRecords(P, T),
  progressionMilestones: () => queryKeys.progressionMilestones(P, T, 'fr'),
  progressionProfile: () => queryKeys.progressionProfile(P, T, 'fr'),
  progressionPatterns: () => queryKeys.progressionPatterns(P, T, 'fr'),
  progressionActivity: () => queryKeys.progressionActivity(P, T),
  // Coach.
  coachProposals: () => queryKeys.coachProposals(P, T, 'fr'),
  // Présence en jeu du shell : pas par joueur, mais bien par titre (la réponse
  // ne liste que les joueurs du titre courant).
  presence: () => queryKeys.presence(T),
  // Namespaces imbriqués title-scopés.
  'prestige.me': () => queryKeys.prestige.me(U, T),
  'prestige.templates': () => queryKeys.prestige.templates(U, T, 'fr'),
  'prestige.pilotMode': () => queryKeys.prestige.pilotMode(U, T),
  'arc.list': () => queryKeys.arc.list(U, T, 'fr'),
  'arc.listAll': () => queryKeys.arc.listAll(U, T),
  'arc.presets': () => queryKeys.arc.presets(U, T, 'fr'),
  'challenge.list': () => queryKeys.challenge.list(U, T, 'fr'),
  'challenge.listAll': () => queryKeys.challenge.listAll(U, T),
  'challenge.history': () => queryKeys.challenge.history(U, T, 'fr'),
  'playerProfile.profile': () => queryKeys.playerProfile.profile(P, T, 'fr', 30),
  'playerProfile.activeCampaign': () => queryKeys.playerProfile.activeCampaign(P, T),
  'playerProfile.campaign': () => queryKeys.playerProfile.campaign(P, T, 'id'),
  'playerProfile.campaignHistory': () => queryKeys.playerProfile.campaignHistory(P, T),
}

/**
 * Clés INTENTIONNELLEMENT sans titre — chaque nom porte sa justification :
 *   - GLOBAL / AUTH / ADMIN : pas de dimension titre côté produit (setup, session, santé,
 *     console admin — le slug admin est un filtre utilisateur explicite, pas la cible de
 *     la fuite par switch de titre).
 *   - CROSS-TITRE PAR NATURE : la donnée enjambe volontairement les titres (recherche
 *     gamertag Xbox, énumération des titres d'un joueur, squads/relations d'identité).
 *   - PRÉFIXE LARGE : clé `['x', playerSlug]` (ou statique) utilisée pour invalider TOUT
 *     le sous-arbre d'un joueur ; reste un préfixe VALIDE des clés enrichies du titre,
 *     donc sa sémantique « tout le joueur » est préservée (cf. keys.ts en-tête).
 */
const agnosticKeys = new Set<string>([
  // Global / setup / auth.
  'bootstrap',
  'players',
  'sessionContext',
  'health',
  'deviceFlow',
  'job',
  'settings',
  'settingsBackupStatus', // sauvegarde de l'instance : un scheduler pour tous les titres
  'filmArchive', // archive des films : une par instance, tous titres confondus
  'replay3d', // réglage Rejeu 3D : un seul pour l'instance, indépendant du titre
  'replay3dDesktop', // préparation 3D du poste : file et disque de l'instance, tous titres confondus
  'replay3dDesktopAll', // préfixe d'invalidation du précédent : tous titres confondus de même
  'clipQueue', // file des clips : un rendu à la fois pour le poste, tous titres confondus
  'clipQueueAll', // préfixe d'invalidation du précédent : tous titres confondus de même
  'desktopStatus', // intégration au poste : état du poste, indépendant du titre
  'dataStatus', // sauvegarde et mémoire du processus : état du poste, indépendant du titre
  'syncCycle', // cycle de synchronisation : un seul pour tous les joueurs et titres suivis
  'historySyncStatus', // état de l'historique de TOUS les titres suivis d'un joueur : cross-titre par nature
  'historySyncStatusOfPlayer', // préfixe d'invalidation du précédent : cross-titre de même
  'replayRegen', // régénération des rejeux : état du poste, tous titres confondus
  'desktopResources', // paquet de ressources de l'application : état du poste, tous titres confondus
  'siteImport', // import depuis le site : une instance, tous titres confondus
  'groups',
  // Amis d'un profil : un ami est une PERSONNE, transverse aux titres — la même
  // liste vaut pour Halo Infinite et Halo 5 (décision PMT-4 : le cercle de
  // confiance ne varie pas par jeu). Clé scopée par JOUEUR, pas par titre.
  'playerFriends',
  'changelog',
  'releaseNotes',
  'feedbackSimilarIssues',
  // Cross-titre par nature.
  'playerTitles', // statut sync de TOUS les titres d'un joueur
  'gamertagSearch', // recherche Xbox globale
  // Préfixes larges (invalidation « tout le joueur »).
  'matchHistoryAll',
  'careerAll',
  'homeAll',
  'mediaBase',
  'feedVersion',
  'notificationsAll',
  'coachAll',
  'teammatesAll',
  'filtersResolveAll',
  'adminDataQualityIssuesAll',
  // Admin console (non soumise à la fuite par switch de titre joueur).
  'adminInvariants',
  'adminDbContention',
  'adminTokenHealth',
  // Annuaire des joueurs (ADR 0035) : CROSS-TITRE PAR NATURE — une identité
  // porte ses profils de TOUS les titres, et c'est précisément la question
  // posée (« ce xuid est-il suivi, et où ? »). La scoper par titre masquerait
  // le profil d'un autre jeu, donc l'anomalie qu'on cherche.
  'adminIdentities',
  'adminMonitoringOverview',
  'adminMonitoringScheduler',
  'adminMonitoringJobs',
  'adminMonitoringConvergence',
  'adminMonitoringPerf',
  'adminMonitoringDetections',
  'adminMonitoringFreshness',
  'adminMonitoringResources',
  'adminMonitoringCrons',
  // File de construction des rejeux (piste F, 2026-08-14) : la console admin la lit
  // ENTIERE, tous titres confondus — un job y porte son propre titre en donnée, ce
  // n'est pas une vue de joueur qui pourrait fuir d'un titre à l'autre. Même famille
  // que les autres clés adminMonitoring* ci-dessus.
  'adminMonitoringBuildQueue',
  'adminActionJournal',
  'adminReplaySchema',
  'adminWeaponCoverage',
  'adminLusrGaps',
  'adminDataQuality',
  'adminDataQualityIssues',
  'adminLogModules',
  'adminLogTail',
  'adminTitles',
  'adminTitleDetail',
  'adminTitleDiagnostic',
  'adminUsers',
  'adminInvites', // invitations d'instance : un compte, pas un titre

  'adminAppearanceDiagMutation',
  // Namespaces imbriqués agnostiques.
  'prestige.meAll', // préfixe large (userId)
  'arc.one', // identifiant global d'arc
  'challenge.one', // identifiant global de défi
  'squad.mine', // squads d'un utilisateur (identité, cross-titre)
  'squad.challenges', // clé par squadId (identité)
  'squad.challengesAll', // préfixe large (squadId)
  'squad.orientation', // clé par squadId (identité)
  'playerProfile.campaignAll', // préfixe large (playerSlug)
  'playerProfile.profileAll', // préfixe large (playerSlug)
  'watcher.status',
  'watcher.authPoll',
])

/** Aplati les noms feuilles de `queryKeys` (namespaces imbriqués -> `parent.child`). */
function leafNames(obj: Record<string, unknown>, prefix = ''): string[] {
  const out: string[] = []
  for (const [name, value] of Object.entries(obj)) {
    const full = prefix ? `${prefix}.${name}` : name
    if (typeof value === 'function' || Array.isArray(value)) {
      out.push(full)
    } else if (value && typeof value === 'object') {
      out.push(...leafNames(value as Record<string, unknown>, full))
    }
  }
  return out
}

describe('garde-rail titleSlug dans les query keys (anti-fuite cross-titre V72-29)', () => {
  it('chaque fabrique title-scopée produit une clé CONTENANT le slug de titre', () => {
    const offenders = Object.entries(titleScopedInvocations)
      .filter(([, invoke]) => !invoke().includes(T))
      .map(([name]) => name)
    expect(
      offenders,
      `Clés title-scopées qui n'incluent PAS le slug de titre (fuite cross-titre possible) : ${offenders.join(', ')}`,
    ).toEqual([])
  })

  it('toute fabrique/constante de queryKeys est classée exactement une fois', () => {
    const all = leafNames(queryKeys as unknown as Record<string, unknown>)
    const titleScoped = new Set(Object.keys(titleScopedInvocations))

    const unclassified = all.filter((n) => !titleScoped.has(n) && !agnosticKeys.has(n))
    expect(
      unclassified,
      `Clé(s) non classée(s) — décide et documente : title-scopée (ajouter une invocation) ` +
        `ou agnostique (ajouter à agnosticKeys avec justification) : ${unclassified.join(', ')}`,
    ).toEqual([])

    const both = all.filter((n) => titleScoped.has(n) && agnosticKeys.has(n))
    expect(both, `Clé(s) classée(s) DEUX fois : ${both.join(', ')}`).toEqual([])

    // Symétrie : pas de nom classé qui n'existe plus dans queryKeys (évite un allowlist mort).
    const allSet = new Set(all)
    const stale = [...titleScoped, ...agnosticKeys].filter((n) => !allSet.has(n))
    expect(stale, `Nom(s) classé(s) absent(s) de queryKeys (nettoyer) : ${stale.join(', ')}`).toEqual([])
  })
})
