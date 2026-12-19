# Grilles des pages : liste d'avancement du lot D (2026-12-02)

Chaque occurrence d'un préfixe de fenêtre sur une grille (ou sur ce qui façonne la même grille), avant et
après. Les seuils sont ceux de `apps/web/src/styles/globals.css` (`@theme`, une seule source) :

| Nom | Largeur du conteneur | Remplace |
|---|---|---|
| `@grille-sm/page:` | 600 px | `sm:` |
| `@grille-md/page:` | 720 px | `md:` |
| `@grille-lg/page:` | 960 px | `lg:` |
| `@grille-xl/page:` | 1 080 px | `xl:` |

`page` est la boîte de contenu de la coquille. `xl` est sous les ~1 095 px que mesure la boîte au bureau
dans une fenêtre de 1 366 px : à 1 366, 1 920 et 2 560 px (bureau et site), chaque grille a au moins
les colonnes qu'elle avait. Sous `xl`, la progression par paliers est celle d'avant. Aucun seuil
« large » (colonnes en plus au-delà de ~1 500 px) n'a été posé : toutes les grilles de page à nombre de
blocs fixe sont déjà à leur maximum (4 cartes sur 4 colonnes, 6 sur 6, 8 sur 8), et celles dont le nombre
de blocs varie (médias, jalons, listes) ne peuvent pas garantir que les colonnes en plus le divisent.

Garde-rail : `apps/web/src/features/grillesSurConteneur.guard.test.ts` (compteur gelé des préfixes de
fenêtre devant `grid-cols-`, qui ne peut que baisser : 12 dans `features/`, 13 avec `components/`).

## Converties (préfixe de fenêtre vers conteneur `page`)

Format : fichier:ligne | nature | avant -> après.

- components/charts/FragSunburst.tsx:92 | même grille | lg:col-span-2 -> @grille-lg/page:col-span-2
- components/charts/FragWeaponBreakdown.tsx:127 | même grille | lg:col-span-1 -> @grille-lg/page:col-span-1
- components/ui/pair-row.ts:12 | grille de page | lg:grid-cols-2 lg:[&>*:only-child]:col-span-2 -> @grille-lg/page:grid-cols-2 @grille-lg/page:[&>*:only-child]:col-span-2
- features/admin/appearance/AppearanceDiagSection.tsx:110 | grille de page | sm:grid-cols-2 -> @grille-sm/page:grid-cols-2
- features/admin/convergence/AdminConvergencePage.tsx:53 | grille de page | lg:grid-cols-4 -> @grille-lg/page:grid-cols-4
- features/admin/convergence/AdminConvergencePage.tsx:140 | grille de page | lg:grid-cols-4 -> @grille-lg/page:grid-cols-4
- features/admin/data-quality/AdminDataQualityPage.tsx:67 | grille de page | lg:grid-cols-5 -> @grille-lg/page:grid-cols-5
- features/admin/overview/AdminOverviewPage.tsx:94 | grille de page | lg:grid-cols-4 -> @grille-lg/page:grid-cols-4
- features/admin/overview/CronsPanel.tsx:42 | grille de page | lg:grid-cols-2 -> @grille-lg/page:grid-cols-2
- features/admin/overview/DataHealthPanel.tsx:29 | grille de page | sm:grid-cols-3 lg:grid-cols-6 -> @grille-sm/page:grid-cols-3 @grille-lg/page:grid-cols-6
- features/admin/overview/ReplaySchemaPanel.tsx:74 | grille de page | sm:grid-cols-4 -> @grille-sm/page:grid-cols-4
- features/admin/overview/WeaponCoveragePanel.tsx:74 | grille de page | sm:grid-cols-4 -> @grille-sm/page:grid-cols-4
- features/admin/sections/DBContentionSection.tsx:56 | grille de page | sm:grid-cols-4 -> @grille-sm/page:grid-cols-4
- features/admin/sections/LusrGapsSection.tsx:85 | grille de page | sm:grid-cols-4 -> @grille-sm/page:grid-cols-4
- features/admin/sync/AdminSyncPage.tsx:150 | grille de page | lg:grid-cols-6 -> @grille-lg/page:grid-cols-6
- features/admin/sync/SyncCycleHistory.tsx:135 | grille de page | sm:grid-cols-3 -> @grille-sm/page:grid-cols-3
- features/admin/system/PersistPhasesSection.tsx:34 | grille de page | lg:grid-cols-4 -> @grille-lg/page:grid-cols-4
- features/admin/titles/TitleDetailCards.tsx:88 | grille de page | md:grid-cols-2 -> @grille-md/page:grid-cols-2
- features/admin/titles/TitleDetailCards.tsx:171 | grille de page | md:grid-cols-2 -> @grille-md/page:grid-cols-2
- features/ascension/AscensionObjectivesTab.tsx:188 | grille de page | sm:grid-cols-2 lg:grid-cols-3 -> @grille-sm/page:grid-cols-2 @grille-lg/page:grid-cols-3
- features/ascension/AscensionObjectivesTab.tsx:199 | grille de page | sm:grid-cols-2 lg:grid-cols-3 -> @grille-sm/page:grid-cols-2 @grille-lg/page:grid-cols-3
- features/ascension/AscensionRealisationsTab.tsx:124 | grille de page | sm:grid-cols-2 lg:grid-cols-3 -> @grille-sm/page:grid-cols-2 @grille-lg/page:grid-cols-3
- features/ascension/MilestonesGrid.tsx:90 | grille de page | sm:grid-cols-3 lg:grid-cols-4 xl:grid-cols-5 -> @grille-sm/page:grid-cols-3 @grille-lg/page:grid-cols-4 @grille-xl/page:grid-cols-5
- features/ascension/PatternContextGrid.tsx:50 | grille de page | sm:grid-cols-2 lg:grid-cols-3 -> @grille-sm/page:grid-cols-2 @grille-lg/page:grid-cols-3
- features/ascension/RecordsTimeline.tsx:109 | grille de page | sm:grid-cols-2 lg:grid-cols-3 -> @grille-sm/page:grid-cols-2 @grille-lg/page:grid-cols-3
- features/ascension/StreakDashboard.tsx:58 | grille de page | sm:grid-cols-2 lg:grid-cols-3 -> @grille-sm/page:grid-cols-2 @grille-lg/page:grid-cols-3
- features/ascension/profile/IdentitySection.tsx:104 | grille de page | sm:grid-cols-2 -> @grille-sm/page:grid-cols-2
- features/ascension/profile/StyleDisciplineSection.tsx:20 | grille de page | sm:grid-cols-2 -> @grille-sm/page:grid-cols-2
- features/career/CareerChartsSection.tsx:54 | grille de page | xl:grid-cols-[1fr_288px] -> @grille-xl/page:grid-cols-[1fr_288px]
- features/career/CareerChartsSection.tsx:56 | grille de page | md:grid-cols-2 -> @grille-md/page:grid-cols-2
- features/career/CareerChartsSection.tsx:70 | même grille | xl:absolute xl:inset-0 -> @grille-xl/page:absolute @grille-xl/page:inset-0
- features/career/CareerChartsSection.tsx:84 | grille de page | xl:grid-cols-[0.9fr_2fr] -> @grille-xl/page:grid-cols-[0.9fr_2fr]
- features/compare/ComparePage.tsx:446 | grille de page | sm:grid-cols-2 lg:grid-cols-3 -> @grille-sm/page:grid-cols-2 @grille-lg/page:grid-cols-3
- features/compare/CompareWeaponsRange.tsx:188 | grille de page | lg:grid-cols-2 -> @grille-lg/page:grid-cols-2
- features/compare/CompareWeaponsSection.tsx:212 | grille de page | xl:grid-cols-2 -> @grille-xl/page:grid-cols-2
- features/explorer/ExplorerBriefingModules.tsx:153 | grille de page | sm:[grid-template-columns:repeat(auto-fit,minmax(240px,1fr))] -> @grille-sm/page:[grid-template-columns:repeat(auto-fit,minmax(240px,1fr))]
- features/explorer/ExplorerCombatProfile.tsx:226 | grille de page | sm:grid-cols-2 -> @grille-sm/page:grid-cols-2
- features/explorer/ExplorerCombatProfile.tsx:280 | grille de page | sm:col-span-2 sm:grid-cols-2 -> @grille-sm/page:col-span-2 @grille-sm/page:grid-cols-2
- features/explorer/ExplorerEncounterBriefing.tsx:98 | grille de page | sm:grid-cols-3 lg:grid-cols-6 -> @grille-sm/page:grid-cols-3 @grille-lg/page:grid-cols-6
- features/explorer/ExplorerTargetCareerStats.tsx:57 | grille de page | sm:grid-cols-3 lg:grid-cols-6 -> @grille-sm/page:grid-cols-3 @grille-lg/page:grid-cols-6
- features/explorer/ExplorerTargetIdentityBanner.tsx:143 | grille de page | lg:grid-cols-[minmax(0,1fr)_minmax(16rem,18rem)] lg:items-stretch -> @grille-lg/page:grid-cols-[minmax(0,1fr)_minmax(16rem,18rem)] @grille-lg/page:items-stretch
- features/explorer/ExplorerTargetIdentityBanner.tsx:298 | grille de page | sm:grid-cols-2 lg:grid-cols-1 lg:grid-rows-2 -> @grille-sm/page:grid-cols-2 @grille-lg/page:grid-cols-1 @grille-lg/page:grid-rows-2
- features/explorer/ExplorerTargetProfileCard.tsx:124 | grille de page | lg:grid-cols-3 -> @grille-lg/page:grid-cols-3
- features/explorer/ExplorerTargetProfileCard.tsx:133 | même grille | lg:col-span-2 lg:col-span-3 -> @grille-lg/page:col-span-2 @grille-lg/page:col-span-3
- features/explorer/ExplorerTargetProfileCard.tsx:181 | grille de page | lg:grid-cols-3 -> @grille-lg/page:grid-cols-3
- features/explorer/ExplorerTargetProfileCard.tsx:182 | même grille | lg:col-span-2 -> @grille-lg/page:col-span-2
- features/explorer/ExplorerTargetProfileCard.tsx:185 | même grille | lg:col-span-1 -> @grille-lg/page:col-span-1
- features/explorer/ExplorerTargetProfileCard.tsx:201 | grille de page | lg:grid-cols-3 -> @grille-lg/page:grid-cols-3
- features/explorer/ExplorerTargetSampleStats.tsx:329 | grille de page | sm:grid-cols-3 lg:grid-cols-[0.7fr_1fr_1fr_1fr_1fr_1.3fr] -> @grille-sm/page:grid-cols-3 @grille-lg/page:grid-cols-[0.7fr_1fr_1fr_1fr_1fr_1.3fr]
- features/explorer/ExplorerTargetVersusDonuts.tsx:64 | grille de page | lg:grid-cols-3 -> @grille-lg/page:grid-cols-3
- features/explorer/ExplorerTargetVersusDonuts.tsx:67 | grille de page | sm:grid-cols-2 lg:col-span-3 -> @grille-sm/page:grid-cols-2 @grille-lg/page:col-span-3
- features/explorer/ExplorerTargetVersusDonuts.tsx:83 | même grille | lg:col-span-2 -> @grille-lg/page:col-span-2
- features/help/GlossaryTab.tsx:216 | grille de page | sm:grid-cols-2 -> @grille-sm/page:grid-cols-2
- features/home/HomeCitationsNearCompletion.tsx:125 | grille de page | sm:grid-cols-2 md:grid-cols-3 lg:grid-cols-5 -> @grille-sm/page:grid-cols-2 @grille-md/page:grid-cols-3 @grille-lg/page:grid-cols-5
- features/home/HomeHighlightTile.tsx:25 | même grille | lg:grow-[1] -> @grille-lg/page:grow-[1]
- features/home/HomeHighlightTile.tsx:26 | même grille | lg:grow-[2] -> @grille-lg/page:grow-[2]
- features/home/HomeHighlightTile.tsx:27 | même grille | lg:grow-[3] -> @grille-lg/page:grow-[3]
- features/home/HomeHighlightTile.tsx:28 | même grille | lg:grow-[4] -> @grille-lg/page:grow-[4]
- features/home/HomeHighlightTile.tsx:29 | même grille | lg:grow-[5] -> @grille-lg/page:grow-[5]
- features/home/HomeHighlightTile.tsx:34 | même grille | lg:grow -> @grille-lg/page:grow
- features/home/HomeHighlightTile.tsx:35 | même grille | lg:basis-0 lg:min-w-0 -> @grille-lg/page:basis-0 @grille-lg/page:min-w-0
- features/home/HomePage.tsx:239 | grille de page | xl:grid-cols-[minmax(0,1.35fr)_minmax(320px,0.65fr)] -> @grille-xl/page:grid-cols-[minmax(0,1.35fr)_minmax(320px,0.65fr)]
- features/home/HomePage.tsx:322 | grille de page | xl:grid-cols-[minmax(320px,0.65fr)_minmax(0,1.35fr)] -> @grille-xl/page:grid-cols-[minmax(320px,0.65fr)_minmax(0,1.35fr)]
- features/home/HomePage.tsx:384 | grille de page | xl:grid-cols-[2fr_1fr] -> @grille-xl/page:grid-cols-[2fr_1fr]
- features/home/HomePage.tsx:398 | grille de page | sm:grid-cols-3 lg:flex lg:flex-wrap -> @grille-sm/page:grid-cols-3 @grille-lg/page:flex @grille-lg/page:flex-wrap
- features/home/HomeSpartanIdentityBanner.tsx:93 | grille de page | lg:grid-cols-[minmax(0,1fr)_minmax(18rem,19.5rem)] lg:items-stretch -> @grille-lg/page:grid-cols-[minmax(0,1fr)_minmax(18rem,19.5rem)] @grille-lg/page:items-stretch
- features/home/HomeSpartanIdentityBanner.tsx:279 | grille de page | sm:grid-cols-2 lg:grid-cols-1 lg:auto-rows-fr -> @grille-sm/page:grid-cols-2 @grille-lg/page:grid-cols-1 @grille-lg/page:auto-rows-fr
- features/lab/ChartsShowcasePage.tsx:311 | grille de page | lg:grid-cols-2 -> @grille-lg/page:grid-cols-2
- features/match-replay/ui/ReplayFeedOrPanel.tsx:50 | même grille | xl:min-h-[12rem]${open -> @grille-xl/page:min-h-[12rem]${open
- features/match-replay/ui/frames/ReplayCinemaFrame.tsx:44 | même grille | xl:absolute xl:inset-0 xl:h-auto -> @grille-xl/page:absolute @grille-xl/page:inset-0 @grille-xl/page:h-auto
- features/match-replay/ui/frames/ReplayCinemaFrame.tsx:46 | même grille | xl:max-h-[30rem] -> @grille-xl/page:max-h-[30rem]
- features/match-replay/ui/frames/ReplayFrameLayout.tsx:80 | même grille | xl:items-stretch -> @grille-xl/page:items-stretch
- features/match-replay/ui/frames/ReplayFrameLayout.tsx:87 | grille de page | xl:grid-cols-[minmax(0,1fr)_var(--replay-colonne-standard)] -> @grille-xl/page:grid-cols-[minmax(0,1fr)_var(--replay-colonne-standard)]
- features/match-replay/ui/frames/ReplayFrameLayout.tsx:90 | grille de page | xl:grid-cols-[minmax(0,1fr)_minmax(0,30rem)] -> @grille-xl/page:grid-cols-[minmax(0,1fr)_minmax(0,30rem)]
- features/match-replay/ui/frames/ReplayFrameLayout.tsx:94 | grille de page | xl:grid-cols-[minmax(0,1fr)] -> @grille-xl/page:grid-cols-[minmax(0,1fr)]
- features/match-replay/ui/frames/ReplayStandardFrame.tsx:66 | même grille | xl:absolute xl:inset-0 xl:h-auto xl:border-t-0 xl:border-l -> @grille-xl/page:absolute @grille-xl/page:inset-0 @grille-xl/page:h-auto @grille-xl/page:border-t-0 @grille-xl/page:border-l
- features/match-view/MatchFragCard.tsx:41 | grille de page | lg:grid-cols-2 -> @grille-lg/page:grid-cols-2
- features/match-view/MatchViewPage.tsx:319 | grille de page | sm:[grid-template-columns:repeat(auto-fit,minmax(280px,1fr))] -> @grille-sm/page:[grid-template-columns:repeat(auto-fit,minmax(280px,1fr))]
- features/match-view/MatchViewPage.tsx:344 | grille de page | sm:[grid-template-columns:repeat(auto-fit,minmax(320px,1fr))] -> @grille-sm/page:[grid-template-columns:repeat(auto-fit,minmax(320px,1fr))]
- features/match-view/MatchViewTabChronology.tsx:87 | grille de page | lg:grid-cols-[180px_1fr] -> @grille-lg/page:grid-cols-[180px_1fr]
- features/match-view/MatchViewTabChronology.tsx:168 | grille de page | lg:grid-cols-2 -> @grille-lg/page:grid-cols-2
- features/match-view/MatchViewTabPlayers.tsx:160 | grille de page | lg:grid-cols-2 -> @grille-lg/page:grid-cols-2
- features/media/MediaPage.tsx:443 | grille de page | sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 xl:grid-cols-6 -> @grille-sm/page:grid-cols-3 @grille-md/page:grid-cols-4 @grille-lg/page:grid-cols-5 @grille-xl/page:grid-cols-6
- features/palmares/PalmaresRelationsPage.tsx:639 | grille de page | lg:grid-cols-3 -> @grille-lg/page:grid-cols-3
- features/palmares/RelationsRivalryCards.tsx:134 | grille de page | md:grid-cols-2 xl:grid-cols-3 -> @grille-md/page:grid-cols-2 @grille-xl/page:grid-cols-3
- features/palmares/SeasonPassPage.tsx:637 | grille de page | xl:grid-cols-2 -> @grille-xl/page:grid-cols-2
- features/prestige/components/StatsGlobales.tsx:54 | grille de page | sm:grid-cols-4 -> @grille-sm/page:grid-cols-4
- features/session-detail/SessionDetailPage.tsx:268 | même grille | xl:grid xl:transition-[grid-template-columns] xl:duration-300 xl:ease-out -> @grille-xl/page:grid @grille-xl/page:transition-[grid-template-columns] @grille-xl/page:duration-300 @grille-xl/page:ease-out
- features/session-detail/SessionDetailPage.tsx:270 | grille de page | xl:grid-cols-[minmax(0,1fr)_minmax(0,1fr)] -> @grille-xl/page:grid-cols-[minmax(0,1fr)_minmax(0,1fr)]
- features/session-detail/SessionDetailPage.tsx:271 | grille de page | xl:grid-cols-[minmax(0,1fr)_minmax(0,0fr)] -> @grille-xl/page:grid-cols-[minmax(0,1fr)_minmax(0,0fr)]
- features/session-detail/SessionDetailPage.tsx:276 | même grille | xl:grid -> @grille-xl/page:grid
- features/session-detail/SessionDetailPage.tsx:289 | même grille | xl:row-span-full xl:grid xl:grid-rows-subgrid xl:gap-6 xl:space-y-0 xl:border-r -> @grille-xl/page:row-span-full @grille-xl/page:grid @grille-xl/page:grid-rows-subgrid @grille-xl/page:gap-6 @grille-xl/page:space-y-0 @grille-xl/page:border-r
- features/session-detail/SessionDetailPage.tsx:297 | même grille | xl:h-14 -> @grille-xl/page:h-14
- features/session-detail/SessionDetailPage.tsx:300 | même grille | xl:h-14 xl:overflow-x-clip -> @grille-xl/page:h-14 @grille-xl/page:overflow-x-clip (sm:flex-row de l entete conserve : disposition interne de l entete)
- features/session-detail/SessionDetailPage.tsx:314 | même grille | xl:flex-nowrap -> @grille-xl/page:flex-nowrap
- features/session-detail/SessionDetailPage.tsx:406 | même grille | xl:row-span-full xl:grid xl:grid-rows-subgrid xl:block -> @grille-xl/page:row-span-full @grille-xl/page:grid @grille-xl/page:grid-rows-subgrid @grille-xl/page:block
- features/session-detail/SessionDetailPage.tsx:411 | même grille | xl:border-l xl:border-t-0 -> @grille-xl/page:border-l @grille-xl/page:border-t-0
- features/session-detail/SessionDetailPage.tsx:413 | même grille | xl:row-span-full xl:grid xl:grid-rows-subgrid xl:gap-6 xl:space-y-0 -> @grille-xl/page:row-span-full @grille-xl/page:grid @grille-xl/page:grid-rows-subgrid @grille-xl/page:gap-6 @grille-xl/page:space-y-0
- features/session-detail/SessionParamPills.tsx:74 | même grille | xl:flex-nowrap -> @grille-xl/page:flex-nowrap
- features/squad/SquadAppuiPorteeSection.tsx:50 | grille de page | lg:grid-cols-2 -> @grille-lg/page:grid-cols-2
- features/squad/SquadContributionsPage.tsx:95 | grille de page | lg:grid-cols-2 -> @grille-lg/page:grid-cols-2
- features/squad/SquadDynamiquePage.tsx:174 | grille de page | md:grid-cols-2 md:[&>*:only-child]:col-span-2 -> @grille-md/page:grid-cols-2 @grille-md/page:[&>*:only-child]:col-span-2
- features/squad/SquadDynamiquePage.tsx:220 | grille de page | md:grid-cols-2 md:[&>*:only-child]:col-span-2 -> @grille-md/page:grid-cols-2 @grille-md/page:[&>*:only-child]:col-span-2
- features/squad/SquadEfficiencyChart.tsx:102 | grille de page | md:grid-cols-2 -> @grille-md/page:grid-cols-2
- features/squad/SquadEmprisePage.tsx:105 | grille de page | lg:grid-cols-2 -> @grille-lg/page:grid-cols-2
- features/squad/SquadFragSection.tsx:88 | grille de page | lg:grid-cols-2 -> @grille-lg/page:grid-cols-2
- features/squad/SquadPerformanceCharts.tsx:142 | grille de page | md:grid-cols-2 -> @grille-md/page:grid-cols-2
- features/squad/objectif/SquadObjectiveSection.tsx:107 | grille de page | lg:grid-cols-2 -> @grille-lg/page:grid-cols-2
- features/synthesis/SynthesisHighlightsSection.tsx:98 | grille de page | md:grid-cols-2 -> @grille-md/page:grid-cols-2
- features/synthesis/SynthesisPage.tsx:203 | grille de page | sm:grid-cols-4 xl:grid-cols-8 -> @grille-sm/page:grid-cols-4 @grille-xl/page:grid-cols-8
- features/tactical/TacticalAnalysisView.tsx:198 | même grille | lg:self-stretch lg:[contain:size] -> @grille-lg/page:self-stretch @grille-lg/page:[contain:size]
- features/tactical/TacticalFullFrame.tsx:30 | grille de page | lg:grid-cols-[minmax(0,1fr)_var(--tac-zone-l)] -> @grille-lg/page:grid-cols-[minmax(0,1fr)_var(--tac-zone-l)]
- features/tactical/TacticalReapparitionsView.tsx:94 | même grille | lg:self-stretch lg:[contain:size] -> @grille-lg/page:self-stretch @grille-lg/page:[contain:size]
- features/tendances/TendancesBody.tsx:61 | grille de page | lg:grid-cols-2 -> @grille-lg/page:grid-cols-2
- features/tendances/TendancesEvolution.tsx:135 | grille de page | lg:grid-cols-2 -> @grille-lg/page:grid-cols-2
- features/timeseries/TimeseriesPage.distributions.tsx:46 | grille de page | sm:grid-cols-2 lg:grid-cols-3 -> @grille-sm/page:grid-cols-2 @grille-lg/page:grid-cols-3
- features/timeseries/TimeseriesPage.distributions.tsx:138 | grille de page | sm:grid-cols-2 -> @grille-sm/page:grid-cols-2
- features/timeseries/TimeseriesPage.progression.tsx:127 | grille de page | lg:grid-cols-2 -> @grille-lg/page:grid-cols-2
- features/timeseries/TimeseriesPage.progression.tsx:175 | grille de page | lg:grid-cols-2 -> @grille-lg/page:grid-cols-2
- features/timeseries/TimeseriesPage.progression.tsx:201 | grille de page | lg:grid-cols-2 -> @grille-lg/page:grid-cols-2
- features/timeseries/TimeseriesPage.progression.tsx:224 | grille de page | lg:grid-cols-2 -> @grille-lg/page:grid-cols-2
- features/timeseries/TimeseriesPage.progression.tsx:287 | grille de page | lg:grid-cols-2 -> @grille-lg/page:grid-cols-2
- features/timeseries/TimeseriesPage.summary.tsx:192 | grille de page | lg:grid-cols-2 -> @grille-lg/page:grid-cols-2
- features/timeseries/TimeseriesPage.summary.tsx:222 | grille de page | lg:grid-cols-2 -> @grille-lg/page:grid-cols-2
- features/timeseries/TimeseriesPage.summary.tsx:264 | grille de page | lg:grid-cols-3 -> @grille-lg/page:grid-cols-3
- features/timeseries/TimeseriesPage.summary.tsx:272 | même grille | lg:col-span-2 -> @grille-lg/page:col-span-2
- features/timeseries/TimeseriesPage.summary.tsx:279 | même grille | lg:col-span-1 -> @grille-lg/page:col-span-1
- features/timeseries/TimeseriesPage.summary.tsx:290 | grille de page | lg:grid-cols-2 -> @grille-lg/page:grid-cols-2
- features/timeseries/TimeseriesPage.summary.tsx:302 | grille de page | lg:grid-cols-2 -> @grille-lg/page:grid-cols-2
- features/timeseries/TimeseriesPage.summary.tsx:335 | grille de page | lg:grid-cols-2 -> @grille-lg/page:grid-cols-2
- features/timeseries/TimeseriesPage.usages.tsx:120 | grille de page | lg:grid-cols-2 -> @grille-lg/page:grid-cols-2
- features/timeseries/WeaponRangeSection.tsx:89 | grille de page | md:grid-cols-4 -> @grille-md/page:grid-cols-4
- features/timeseries/WeaponRangeSection.tsx:320 | grille de page | lg:grid-cols-2 -> @grille-lg/page:grid-cols-2

### Converties sans préfixe `@grille-` dans la diff

- features/session-detail/_chartSections.tsx (cinq rangées de deux graphes, constante `PAIR_GRID_CLASS`) | grille de page, aussi dans chaque moitié de la comparaison | `xl:grid-cols-2` (une seule colonne en `compact`) -> `[grid-template-columns:repeat(auto-fit,minmax(min(100%,22rem),1fr))]` : la rangée décide sur sa propre largeur (deux colonnes dès 45,5 rem, soit 728 px), dans la colonne pleine page comme dans chaque moitié, sans conteneur posé sur une piste de la grille partagée (`grid-rows-subgrid`).

## Gardées sur un préfixe de fenêtre (grilles internes, D-16)

| Occurrence | Motif |
|---|---|
| components/shell/AboutDialog.tsx:181 `sm:grid-cols-3` | colonnes du dialogue « À propos » |
| features/career/CareerRankingBlock.tsx:134 `sm:grid-cols-2` | CSR et LUSR côte à côte dans une carte, elle-même dans une colonne étroite de la page |
| features/explorer/ExplorerTargetMedals.tsx:45 `sm:grid-cols-3` | vignettes de médailles dans une carte, posée dans une colonne d'une rangée de trois |
| features/explorer/ExplorerTargetSampleStats.tsx:124 `sm:grid-cols-[2fr_1fr]` | anneau et top des armes dans une carte |
| features/home/HomePage.tsx:346 `sm:grid-cols-2` | carrousels de sessions dans la carte des sessions récentes, colonne de droite d'une rangée |
| features/home/HomePrestigeSection.tsx:203 `lg:grid-cols-[...]` | objectifs et arc dans la section Prestige, elle-même une colonne de la rangée Prestige / Ascension |
| features/settings/AccessibilityTab.tsx:71 `sm:grid-cols-2 lg:grid-cols-4` | palettes dans une carte de réglages |
| features/settings/BackfillCard.tsx:127 `sm:grid-cols-3` | cases à cocher dans une carte de réglages |
| features/setup/PersonalisationDisplay.tsx:63 `sm:grid-cols-2` | palettes dans une étape de configuration |
| features/spartan-customizer/SpartanCustomizerModal.tsx:210 `sm:grid-cols-3` | sélecteurs de couleur dans un dialogue |
| features/_shared/objectiveTotals/ObjectiveTotalsTiles.tsx:36 `sm:grid-cols-3 md:grid-cols-4` | tuiles dans une carte, posées dans une moitié (Escouade) ou une colonne (Séries temporelles) |

Autres préfixes de fenêtre conservés, hors compteur (ils ne portent pas `grid-cols-`) : `sm:flex-row` des barres
d'outils (Glossaire, cartes de synchronisation, bandeaux de joueur), `lg:flex-row` et `lg:min-h` de l'intérieur
du bandeau de l'Accueil, `sm:flex-row` de l'en-tête de la page Sessions (disposition interne de l'en-tête).

## Sessions (D.3)

- Grille racine, colonnes, en-têtes collants et rangée des pastilles : `xl:` vers `@grille-xl/page:` (même
  seuil pour tout ce qui bascule en côte à côte, les deux en-têtes restent alignés). Les marges négatives
  `-mx-6 -mt-6` des en-têtes collants ne changent pas, ni le remplissage `p-6` des colonnes.
- Mode compact : la bande d'indicateurs garde le libellé « Rendement / Résistance » (clé `stat_off_def_short`
  supprimée des manifestes, module généré rafraîchi), les deux anneaux (issues, frags) gardent leurs
  étiquettes externes (propriété `compact` retirée de `DonutChart`, qui n'avait plus d'autre appelant) et les
  cartes de « Frags et usages » écrivent les mêmes valeurs que la pleine page (cas traité plus bas).
- `compact` reste pour le graphique de la mainmise (largeur des barres et taille de l'axe), la hauteur de la
  carte de portée et les largeurs des jauges de coordination : disposition, pas contenu.

## Cas arrêtés (changeraient ce que voit l'utilisateur au-delà de la disposition)

- TRAITÉ (décision du pilote) : cartes de « Frags et usages » en vue compacte. Elles écrivaient des parts à la
  place des comptes, avec d'autres aides et légendes. Elles affichent désormais les mêmes valeurs (comptes),
  aides et légendes qu'en pleine page, dans chaque moitié de la comparaison ; les parts de la vue compacte
  n'existaient qu'à la place des comptes (la pleine page écrit déjà « compte · part »), rien n'est donc ajouté.
  Retirés avec leurs tests : les variantes `compact` de `ResourceControlCard`, `ResourceFilCard` (et l'axe
  match compact de `empriseCharts`), `ResourceMatchGridCard` / `ResourceGridTable`, `PisteCampsForm`
  (`pctOnly`), `ProductionCard`, `ObjectiveBalanceCard` (`buildBalanceByRole`), `ObjectiveSoloSheetCard`
  (`campRoleTotals`), `ObjectiveKillsCard`, `MinePickupsCard` (`mineByResource`), `LivesNearTeammateCard`,
  `EquipmentOutcomesCard`, « Outils de destruction » (six premiers outils et parts : option `top` de
  `buildSquadToolRows`, options `shareTotals` et `minLabelShare` du graphe) ; les textes compacts de
  `sessionEmpriseText.ts` (`SESSION_CARD_TEXT` devient une seule vue par langue). Conséquence : « Non
  attribué » seul fait désormais une carte d'outils, comme la pleine page la dessine. La table de la grille
  « match par match » garde sa largeur minimale et défile sur le côté dans une moitié étroite.
- Tableau des matchs : la pagination par dix lignes en comparaison (`variant === 'compact'`) est conservée
  (les colonnes, elles, sont celles de la pleine page depuis le lot C).
- Conflit D-3 / D-16 : `CompareWeaponsRange` (deux graphes) dans chaque moitié de la comparaison à deux
  joueurs (`CompareWeaponsSection`). Sur le conteneur local d'une moitié, la grille perdrait la colonne qu'elle
  a aujourd'hui à 1 366 px (deux pistes de ~270 px) : elle reste sur le conteneur de page, donc avec le même
  nombre de colonnes qu'avant.

## Découvertes (hors périmètre, non corrigées)

- TRAITÉ (décision du pilote) : features/match-view/MatchHeader.foldedBar.tsx masquait le groupe résultat,
  performance et mainmise sous `lg` (`hidden ... lg:flex`) et le séparateur du titre. Les classes `hidden` sont
  retirées (groupe en `flex shrink-0`, titre tronquable) ; un test vérifie qu'aucun ancêtre de ces
  informations ni aucun séparateur ne porte `hidden`.
- features/match-view/MatchViewPage.tsx:319 et :344 et features/explorer/ExplorerBriefingModules.tsx:153
  (grilles `auto-fit`, `sm:` seulement) : converties sur `@grille-sm/page:` avec le reste ; elles ne comptent pas
  dans le garde-rail (pas de `grid-cols-`).
- features/career/CareerRankingBlock.tsx:134 : deux colonnes CSR / LUSR dans une carte de ~330 px quand
  « Classements » est la colonne étroite de la rangée LUSR ; état d'avant, non modifié.

## D.5 (masquages selon la largeur retirés)

- features/match-view/MatchHeader.foldedBar.tsx:192 : `hidden xl:flex` devient `flex` (le rang de la barre repliée) ;
  le groupe résultat, performance et mainmise (`hidden ... lg:flex`) et le séparateur du titre n'ont plus de
  classe `hidden` non plus.
- features/synthesis/SynthesisHighlightsSection.tsx:53 : `hidden sm:inline` retiré (« Perf » toujours affiché).
- features/leaderboard/LeaderboardBlock.tsx:49-50 : constantes `COL_HIDE_SM` et `COL_HIDE_LG` retirées avec leurs
  dix emplois (en-têtes et cellules) ; le tableau garde son `overflow-x-auto`.
- Tests ajoutés : colonnes du classement sans classe `hidden`, « Perf » sans classe `hidden`, rang de la barre
  repliée sans ancêtre `hidden`.

## Tests mis à jour (jamais supprimés)

Classes `lg:` / `xl:` / `md:` attendues remplacées par la variante de conteneur : MatchFragCard, MatchViewTabArsenal,
MatchViewTabPlayers, SquadObjectiveSection, SquadEmprisePage (deux fichiers), SquadDynamiquePage, WeaponRangeSection,
ReplayPage.colonne, ReplayPage.frames, ReplayPage.row.fil, rosterHeight.guard, TacticalPage, pairRow.guard ;
`sessionShrink.guard.test.ts` réécrit pour la règle « aucune grille sur la fenêtre » (la rangée de deux graphes
décide sur sa propre largeur).
