# Localisation des défauts — étape 0 du plan des correctifs des vérifications (2026-12-03)

Annexe de `.ai/PLAN_CORRECTIFS_VERIFS_2026-12-03.md`. Lecture seule : aucun code modifié. Les causes sont relues
sur la branche `fix/verifs-2026-12-03` (base 28398bcdd5). Les chemins web sont relatifs à `apps/web/src/`, les
chemins Go à `apps/go-api/`.

Vocabulaire : « vérifié » = relu dans le fichier, ou mesuré sur le serveur de dev (port 8000) et les fronts des
pistes (ports 5182 et 5183), en lecture seule ; « déduit » = raisonné, avec ce qui permettrait de le vérifier.

Scripts de reproduction : ceux du contrôle du 02/12 sont dans le scratchpad de la session, sous
`tools/<piste>/` (r1, r2, r3, p1, p2). Quatre scripts de mesure ont été ajoutés pour cette étape sous
`tools/loc/` : `bar.mjs` (barre du Cinéma), `btn.mjs` (bouton et panneau des réglages), `per.mjs` (périodes),
`fold.mjs` (barre repliée du match). Tous se lancent avec `BASE=http://localhost:<port de la piste>`.

## À lire d'abord : items qui posent un problème

Toutes les causes sont trouvées. Cinq items demandent une décision du pilote avant le code.

1. **C.1 (D-11) — la période choisie à la main est cassée aussi.** Vérifié : une période saisie dans les deux
   champs de date part en « AAAA-MM-JJ » et reçoit la même erreur 400 que les préréglages. Il n'existe donc
   aucun format « qui passe » côté web sur lequel s'aligner. Le seul format accepté par le serveur est la date
   complète (« 2026-09-03T00:00:00Z »). Le correctif proposé convertit à l'envoi, pour les préréglages, la saisie
   à la main et les saisons ; il reste sans changement serveur, mais son périmètre est plus large que « les
   préréglages ».
2. **A.1 (D-1) — le film ne donne pas l'arme d'une élimination de bot.** L'élimination du document de rejeu ne
   porte que l'instant, le tueur, la victime, le tir à la tête et le frag parfait. La ligne « bot > victime »
   peut s'écrire, sans icône d'arme. Déduire l'arme de celle que le bot tient à cet instant serait une
   supposition (grenade, mêlée) : non proposé.
3. **B.2 (D-7) — il manque 198 px, aucun réglage de marge ne suffit.** Mesuré : les commandes demandent 776 px
   sur une rangée ; la barre fait 578 px à 1 104 px de fenêtre. Tenir en deux rangées impose de changer la
   répartition (la frise ne serait plus seule sur sa rangée). Variante proposée plus bas ; c'est un choix
   d'interface.
4. **D.2 (D-16) — les cartes Némésis ne sont pas posées sur une image.** Leur fond est celui d'une carte
   ordinaire, qui suit le thème ; seul leur texte est resté blanc. Deux lectures de D-16 : texte aux couleurs du
   thème (le plus petit, proposé), ou fond sombre fixe sous un texte clair (la lettre de D-16).
5. **B.4 (D-9) — la cause est plus large que le bouton.** La carte elle-même est dessinée 24 px trop large pour
   sa zone : elle dépasse de 11 à 14 px à droite (sous la colonne en Standard, rognée par le cadre au Cinéma, où
   le bouton est lui aussi coupé de 5 px). Corriger la largeur règle le bouton et recentre la carte ; ne déplacer
   que le bouton laisse le débord.

Autres points à connaître : E.2, le doublon n'est pas un accident des données de dev, il vient d'un joueur suivi
sur deux titres (structurel) ; D.4, la zone du nom fait déjà toute la largeur de la carte (98 px), l'élargir
suppose de la laisser déborder un peu sur l'écart entre cartes ; C.3, la cause est déduite (cohérente avec les
mesures), à confirmer par la capture après correctif.

---

## Piste A — Fil du rejeu

### A.1 — Éliminations d'un bot sans tueur dans le fil (D-1)

**Cause** (vérifié). `features/match-replay/model/replayModel.ts:169` : les éliminations du fil viennent de la
base (`collectKillEvents(context?.highlight_events, …)`), qui ne porte aucune élimination dont un bot est
l'auteur. La fin de vie de la victime n'est alors revendiquée par aucune ligne et
`features/match-replay/model/killFeedLogic.ts:299-305` en fait une ligne « mort » sans tueur. Le film, lui, les
porte : `doc.eliminations`, où `lib/replay/placedRows.ts:32-40` ramène la place du bot à sa clé `bot:<nom>`.
Seuls les antagonistes les lisent (`model/replayAntagonists.ts:108-116`, `botKillsOf`). Recoupé sur le document
du match Assassin en équipe sur Detachment : 2 éliminations sans xuid, place 8 = le bot du roster.

**Correctif proposé.** Dans `killFeedLogic.ts`, une fonction pure qui fabrique des `ReplayKill` depuis les
éliminations du document dont le tueur est un bot (clé `bot:<nom>`, instant `frameToMs(e.t, doc)`, victime et
son nom lus du roster, champs d'arme vides), ajoutée aux éliminations alignées AVANT l'appariement aux fins de
vie, pour que la ligne « mort » disparaisse d'elle-même. `buildFeedEntries` reçoit pour cela les joueurs du
roster. Le nom du tueur : `killerName` (`model/feedGridShape.ts:43`) ne connaît que la feuille de match ; lui
donner le nom du roster pour une clé de bot. Puisque le fil porte alors ces éliminations,
`createReplayAntagonists` (`replayAntagonists.ts:124-130`) ne doit plus les ajouter une seconde fois :
supprimer `botKillsOf`, son paramètre et son appel dans `hooks/useReplayAntagonists.ts:30` (pas de code mort),
et corriger les commentaires qui disent que le fil n'a aucune élimination de bot (`replayAntagonists.ts:23-27`,
`eliminationMarks.ts:134-136`).

**Test à écrire d'abord.** `model/killFeedLogic.test.ts` : un document avec une élimination de bot et la fin de
vie de sa victime donne une ligne de frag (tueur = clé du bot, victime nommée) et aucune ligne « mort ». Les
témoins `test/temoinsAntagonistes/` doivent garder les mêmes comptes d'antagonistes (preuve qu'on ne compte pas
deux fois).

**Reproduction.** `tools/r1/bot1.mjs` (lignes « mort » de Detachment, 38900a5e) et `tools/r1/ant3.mjs` (fiches
des bots, à garder identiques) ; même contrôle sur Illusion Super Fiesta (1485691f) et Behemoth (c54d4910).

**Risques.** Les effets de mort, la piste sonore et la frise lisent les éliminations du fil : ils recevront
celles des bots (voulu, mais à regarder en lecture). Le clic sur une ligne (`focusTargetOf`) doit résoudre une
clé de bot. Pas d'arme (voir en tête).

### A.2 — Dernière élimination absente quand elle tombe après la fin du chrono (D-3)

**Cause** (vérifié sur les données de Behemoth Super Fiesta, 89377a9f). `feedAt`, à la fin de
`model/killFeedLogic.ts`, n'affiche que les lignes dont l'instant est inférieur ou égal à l'instant lu
(`hooks/useFeedView.ts:111`) ; or la lecture s'arrête à la fin de la fenêtre du match
(`model/replayWindow.ts:116-118`, fin = coup d'envoi + durée de jeu servie). Ici la durée servie est 540 s et
la dernière élimination est datée à 540,007 s : 7 ms après la fin, elle n'entre jamais. La base et le document
la portent bien (96 éliminations des deux côtés).

**Correctif proposé.** Dans `model/replayModel.ts:183-186`, après `buildFeedEntries` : ramener au dernier
instant de la fenêtre (`frameToMs(window.endFrame, doc)`) toute ligne de frag datée après lui (fonction pure
dans `killFeedLogic.ts`, qui pose l'instant de la ligne et celui de son élimination). Aucun changement de
`feedAt` ni des composants : la colonne, le fil posé sur le plan, les effets et la frise lisent le même fil.

**Test à écrire d'abord.** `model/killFeedLogic.test.ts` : une élimination 7 ms après la fin de fenêtre ressort
à l'instant de fin et `feedAt(…, fin)` la rend ; une élimination avant la fin ne bouge pas ; sans fenêtre, rien
ne change.

**Reproduction.** `tools/r1/hs3.mjs` (3 lignes au lieu de 4 pour la paire concernée) et `tools/r1/hs5.mjs` /
`dth1.mjs` (tuile contre fil sur les 10 matchs).

**Risques.** Une durée de jeu servie trop courte empilerait plusieurs éliminations au dernier instant : c'est
ce que D-3 demande, mais à surveiller sur les 10 matchs.

---

## Piste B — Mise en page du rejeu

### B.1 — Menus et export rognés au Cinéma (D-6)

**Cause** (vérifié). `features/match-replay/ui/ReplayCanvasBlock.tsx:39` : l'emplacement de la barre posée sur
le plan porte `overflow-hidden` (pour ses coins bas arrondis). Les menus Caméra (`ui/ReplayCameraMenu.tsx:122`),
Vitesse (`ui/ReplaySpeedMenu.tsx:64`) et la fenêtre d'export (`export/ReplayExportDialog.tsx:91`) s'ouvrent en
position absolue au-dessus de la barre, dans cet emplacement : ils sont coupés.

**Correctif proposé.** Une ligne : remplacer `overflow-hidden rounded-b-[7px]` par un rognage qui laisse le haut
libre (`[clip-path:inset(-100vh_0_0_0_round_0_0_7px_7px)]`), ce qui garde les coins bas et la retenue de la
forme fine. Variante : retirer `overflow-hidden` et porter l'arrondi sur la racine de
`ui/ReplayTransportCompact.tsx:106`.

**Test à écrire d'abord.** `ui/ReplayCanvasBlock.test.tsx` : l'emplacement `overlay` ne porte plus
`overflow-hidden`. La preuve réelle est la reproduction (jsdom ne rogne pas).

**Reproduction.** `tools/r2/w1.mjs` (menu Caméra : le point au centre du menu doit être le menu), `h2.mjs`
(vitesse), `h3.mjs` / `h4.mjs` (export).

**Risques.** Pendant le passage de la forme pleine à la forme fine (150 ms), vérifier en lecture que rien ne
dépasse au-dessus de la barre.

### B.2 — Barre du Cinéma sur trois rangées (D-7)

**Cause** (vérifié, mesuré avec `tools/loc/bar.mjs`). La règle ne connaît qu'une ou deux lignes
(`model/transportBarLogic.ts:47-52`) ; sur deux lignes la rangée des commandes est en `flex flex-wrap`
(`ui/ReplayTransportCompact.tsx:93`) et la frise prend seule la première
(`ui/ReplayCompactBarControls.tsx:42-45`). Les 15 groupes de commandes demandent 776 px sur une rangée ; la
barre fait 776 px à 1 302 px de fenêtre, 674 px à 1 200 px et 578 px à 1 104 px : en dessous de 1 302 px les
commandes se replient sur une troisième rangée.

**Correctif proposé** (choix d'interface, voir en tête). Sur deux lignes, répartir au lieu de laisser replier :
rangée 1 = caméra, son, lecture, recommencer, −10, +10, temps, lecture automatique, vitesse (485 px) ; rangée 2
= frise (largeur restante) puis zoom, capture, cadres (309 px hors frise, donc 269 px de frise à 1 104 px, pour
un minimum de 260). Moyen : dans `ReplayCompactBarControls.tsx`, la propriété `order` et un élément de rupture
rendu seulement sur deux lignes (l'arbre ne change pas, la lecture continue), `flex-wrap` gardé. Cotes dans
`model/cotesBarreCompacte.ts`. Variante écartée : réduire écarts et séparateurs (gain maximal d'environ 150 px,
insuffisant).

**Test à écrire d'abord.** `ui/ReplayTransportCompact.bar.test.tsx` : sur deux lignes, l'ordre visuel
(valeurs de `order`) et la présence de la rupture ; sur une ligne, rien ne change.

**Reproduction.** `tools/loc/bar.mjs` et `tools/r2/b3.mjs` / `b4.mjs` : deux ordonnées de boutons au plus, de
1 104 à 1 373 px.

**Risques.** Marge de 9 px seulement à 1 104 px ; un match à plus de joueurs ou une autre langue (libellés plus
longs) peut changer la largeur de la colonne, donc de la barre : mesurer aussi en anglais et sur un Grand combat
en équipe. La hauteur de la barre sur deux lignes reste voisine de 76 px.

### B.3 — Panneau des réglages (D-8)

**Cause** (vérifié, mesuré avec `tools/loc/btn.mjs`). `features/match-replay/settings/panelPlacement.ts:40-49`
borne le panneau à la fenêtre, jamais au bloc de la page ni à la barre de lecture :
- Standard : la colonne fait 360 px, le panneau 416 px ; `left = column.left` (ligne 42) est ramené par la borne
  de fenêtre (ligne 46) à 1 016 px à 1 440 px, exactement sur le bouton, et le panneau dépasse le bloc de 27 px ;
- Cinéma : `left = largeur de fenêtre − 416 − 8` (ligne 42) sort de 8 px du bloc, et `maxHeight` (ligne 48)
  descend jusqu'au bas de la fenêtre, donc par-dessus la barre posée sur le plan.

**Correctif proposé.** `panelPlacement` reçoit trois rectangles de plus, lus par
`settings/useReplayPanelPlacement.ts` : la grille (`[data-replay-grid]`), le bouton entier et l'emplacement de
la barre (`[data-replay-bar-slot]`). Règle : bord droit du panneau au plus au bord droit de la grille ; si le
panneau recouvrirait le bouton en largeur, son haut passe sous le bouton ; hauteur maximale = haut de la barre −
haut du panneau − marge (le corps défile déjà à l'intérieur). Le hook rejoue le placement quand la barre change
de taille (forme fine ou pleine).

**Test à écrire d'abord.** `settings/panelPlacement.test.ts` avec les rectangles mesurés : Standard 1 440 x 900
(grille 34-1406, colonne à 1 045, bouton 1016-1048 x 165-197, barre à 657) et Cinéma 1 366 x 768 (grille
16-1350, bas du bouton à 204, barre à 692) : panneau dans la grille, ni sur le bouton, ni sur la barre.

**Reproduction.** `tools/r2/v3.mjs` (Standard) et `v5.mjs` (Cinéma), à 1 366, 1 440 et 1 920 px.

**Risques.** En Standard à 1 366 x 768 il reste environ 316 px de haut (minimum actuel 240) : le panneau défile.
Il recouvrira une bande de la carte à droite (la colonne est plus étroite que lui).

### B.4 — Bouton des réglages sur la colonne (D-9)

**Cause** (vérifié, mesuré avec `tools/loc/btn.mjs`). La largeur donnée à la toile est celle de toute la
colonne mesurée (`hooks/useReplayViewport.ts:178`, reprise telle quelle par `hooks/useReplayView.ts:209`), alors
que la toile vit dans une zone à marges de 12 px (`ui/ReplayCanvasBlock.tsx:55`, `p-3`). La toile est donc 24 px
trop large et dépasse à droite (à 1 440 px : toile jusqu'à 1 056, zone jusqu'à 1 045). Le bouton est ancré à
8 px du bord droit de la toile (`settings/ReplayViewMenu.tsx:27`) : il finit à 1 048, 3 px dans la colonne.

**Correctif proposé** (voir en tête). Retrancher les deux marges à la largeur de la toile, par une constante
partagée entre `ReplayCanvasBlock.tsx` (la marge) et `useReplayView.ts` (largeur utile = largeur mesurée − 2 x
marge, utilisée aussi pour la hauteur utile et l'orientation). Repli si l'effet sur la carte gêne : sortir
`<ReplayViewMenu>` de la toile (`ui/ReplayCanvas.tsx:652`) pour l'ancrer à la zone à marges.

**Test à écrire d'abord.** Test de `useReplayView` (ou de la fonction pure extraite) : largeur mesurée 1 009 →
largeur de toile 985. Les témoins de la toile (`layers/__fixtures__/rejeu-*.json`) doivent rester identiques
(en jsdom la largeur mesurée est 0).

**Reproduction.** `tools/r2/k1.mjs` (débord du bouton sur la colonne : 0 px attendu) et `tools/loc/btn.mjs`
(toile dans sa zone, dans les deux cadres).

**Risques.** La carte rétrécit de 24 px et se recentre : à voir en lecture ; les ancrages lus sur la toile
(fiche en fenêtre, légendes) bougent avec elle.

### B.5 — Étiquettes des flèches de bord et légende de probabilité (D-10)

**Cause, étiquettes** (vérifié). `features/match-replay/layers/writingBoard.ts:271-278` (`edgeLabelBoxes`) pose
chaque étiquette dans une boîte centrée sur son ancre, « fixe, jamais déplacée » : l'ancre est à 14 px en dedans
d'une flèche elle-même à 16 px du bord (`layers/offscreenChevron.ts:73-83`, `model/edgeClamp.ts:42`), donc une
étiquette de plus de 60 px sort du canevas au bord gauche ou droit, et rien n'écarte deux étiquettes voisines.
L'icône et le compte de l'antagoniste sont bien transmis (`layers/replayMarkers.ts:342-348`) mais se dessinent
en tête de l'étiquette (`layers/replayLabels.ts:99-104`), dans la partie coupée : même cause.

**Cause, légende** (vérifié). `layers/respawnForecastLegend.ts:157-161` : la légende se peint toujours en bas à
gauche de la toile, le coin du fil posé sur le plan (`ui/ReplayFeedOverlay.tsx:72-78`) et, au Cinéma, de la
barre. La légende de la carte de chaleur gère déjà ce cas (`ui/ReplayCanvas.tsx:656`, coin « haut »).

**Correctif proposé.** Étiquettes : une fonction pure (nouveau fichier voisin, pour rester sous 500 lignes dans
`writingBoard.ts`, 426 aujourd'hui) qui ramène chaque boîte dans le canevas puis écarte les boîtes qui se
touchent le long du bord ; `edgeLabelBoxes` l'appelle avec la largeur et la hauteur de l'image. Légende : un
coin (`haut` ou `bas`) passé au dessin par `layers/useReplayRespawnForecast.ts:167`, avec la même règle que la
carte de chaleur (fil posé ou barre sur le plan → haut).

**Test à écrire d'abord.** Test de la fonction pure : deux étiquettes larges au bord gauche à 10 px d'écart
vertical ressortent entières dans le canevas et sans recouvrement. `layers/respawnForecastLayers.test.ts` : coin
« haut » → la légende est en haut.

**Reproduction.** `tools/r2/e4.mjs` / `e4b.mjs` (Origine CTF 3fa60771, zoom x3 décalé, dernière image) et
`tools/r2/res1.mjs` (capture du Cinéma à 1:38, légende sur le fil).

**Risques.** En haut à gauche, la légende de probabilité peut rencontrer celle de la carte de chaleur quand les
deux sont affichées : à regarder. Les étiquettes déplacées s'éloignent un peu de leur flèche en foule.

---

## Piste C — Périodes, graphiques, en-têtes

### C.1 — Périodes refusées par le serveur (D-11)

**Cause** (vérifié : `tools/loc/per.mjs` et deux appels directs au serveur). Le magasin des filtres garde la
période en « AAAA-MM-JJ » : préréglages (`components/shell/_filter_pills/_hooks.ts:41-54`), saisie à la main
(`components/shell/_filter_pills/PeriodePill.tsx:82-102`, champs de type date) et saisons
(`components/shell/PeriodSessionRail.tsx:610-613`). Ce contexte part tel quel
(`features/filters/queries.ts:63-74`, et les pages qui lisent `s.filterContext`, par exemple
`features/session-detail/SessionDetailPage.tsx:58`). Le serveur décode la période en `*time.Time`
(`internal/domain/filters.go:52-55`, décodage dans `internal/api/handlers/filters.go`, `decodeFiltersBody`) :
une date seule est refusée en 400 `invalid_body`, une date complète passe. La saisie à la main échoue de la même
façon (400 sur `/filters/resolve` et `/pages/sessions/detail`).

**Correctif proposé** (périmètre élargi, voir en tête). Garder « AAAA-MM-JJ » dans le magasin (les champs de
date, le lien `?f=`, la détection du préréglage actif et les saisons en dépendent) et convertir À L'ENVOI par un
seul helper : début → `T00:00:00Z`, fin → `T23:59:59Z`. Cette conversion existe déjà deux fois
(`lib/match-nav/fromFilterContext.ts:57-62, 89` et `features/explorer/explorerScope.ts:198-199`) : la troisième
copie impose de centraliser (règle 6), avec un garde qui interdit d'envoyer `s.filterContext` sans le helper.
Points d'envoi à passer en revue : les 10 fichiers qui lisent `s.filterContext`, d'abord
`features/filters/queries.ts`.

**Test à écrire d'abord.** Test du helper (date seule → date complète, `null` conservé, date déjà complète
inchangée) ; test de `useFiltersResolve` : le corps envoyé porte la date complète quand le magasin porte la date
seule.

**Reproduction.** `tools/loc/per.mjs` (saisie à la main puis « 90 jours » : plus aucun 400) et
`tools/p1/per1.mjs` sur Sessions et Escouade.

**Risques.** La journée est bornée en heure universelle, comme les deux copies existantes : un match joué entre
minuit et le décalage horaire local peut tomber du mauvais côté. Les clés de cache ne changent pas (elles
viennent du magasin).

### C.2 — Matrice des Tendances à tirets (D-12)

**Cause** (vérifié). `components/charts/heatmap2DOption.ts:443` : l'étiquette d'une case fait
`tipNumberAuto(Number(detail?.count ?? 0))`, alors que la matrice remplit `count` avec un texte déjà formaté
(`features/tendances/tendancesMatrix.logic.ts:48, 101, 126`, par exemple « 1,46/min ») : `Number(...)` rend
`NaN`, que `components/charts/tipNumber.ts:33` écrit « — ».

**Correctif proposé.** Dans le formateur de `heatmap2DOption.ts` : un `count` de type chaîne s'écrit tel quel,
un nombre garde le chemin actuel. Rien à changer dans la matrice.

**Test à écrire d'abord.** Test de `heatmap2DOption` : une case mesurée dont `detail.count` vaut « 1,46/min »
s'étiquette « 1,46/min » ; un `count` numérique reste formaté ; une case vide garde son tiret.

**Reproduction.** `tools/p1/tend5.mjs` et la capture de `tend2.mjs` / `tend3.mjs`.

**Risques.** Un texte avec unité est plus large qu'un nombre : contrôler à 1 366 px que les étiquettes ne se
chevauchent pas (la règle qui masque l'étiquette d'une case trop étroite existe déjà).

### C.3 — Axe du temps de « Points marqués dans le temps » (D-13)

**Cause** (déduit, recoupé par les mesures du 02/12). `features/match-view/MatchScoreEventsChart.tsx:176-183` :
l'axe est de 0 à la fin du match comme les autres, et la grille a les mêmes marges (ligne 166, comme
`_divergentStepOption.ts:196` et `MatchScoreCurveChart.tsx:168`), mais la série est en barres sur un axe de
valeurs (lignes 193-205). ECharts 6.1 élargit alors l'étendue de l'axe pour contenir les barres (option
`containShape`, active par défaut sur un axe sans bandes : `echarts/lib/coord/scaleRawExtentInfo.js:478-492`).
Les positions relevées sont celles d'un axe réduit à 77 % et recentré (447/759/1018 contre 395/800/1137), ce
que produit cet élargissement. Pour le vérifier : poser `containShape: false` et rejouer la capture.

**Correctif proposé.** `containShape: false` sur l'axe du temps de `MatchScoreEventsChart.tsx`. L'axe du temps
(valeurs, 0 à la fin, format de l'horloge) est écrit trois fois (`_divergentStepOption.ts:154-161`,
`MatchScoreCurveChart.tsx` vers la ligne 178, `MatchScoreEventsChart.tsx:176-183`) : l'extraire en un helper
partagé de la feature, pour que les graphiques ne puissent plus diverger.

**Test à écrire d'abord.** `MatchScoreEventsChart.test.tsx` : l'option porte `xAxis.containShape === false`,
`min: 0`, `max` = fin du match ; un test qui compare l'axe du temps des trois options.

**Reproduction.** La capture de la chronologie du CTF Houseki (c349da69) et de Bases (572e236b) à 1 440 px ;
mesurer l'abscisse des graduations des trois graphiques (écart ≤ 4 px).

**Risques.** Sans l'élargissement, une barre posée à 0:00 ou à la fin est coupée de moitié (largeur 6 px).

### C.4 — Rangée de progression masquée par l'image (D-14)

**Cause** (vérifié). `features/home/HomeSpartanIdentityBanner.tsx:117` : l'image de fond
(`components/ui/ImageDeFondCadree.tsx:107`, `absolute inset-0`) est posée sur la surface entière de la carte,
qui contient aussi la rangée de progression (ligne 236). Cette rangée n'est pas positionnée : l'image, elle
positionnée, se peint par-dessus son fond et son texte. Le bandeau de la Recherche de joueur n'a pas le défaut
parce que sa rangée porte `relative` (`features/explorer/ExplorerTargetIdentityBanner.tsx:259`).

**Correctif proposé.** Ajouter `relative` à la rangée de la ligne 236 (même classe que la Recherche).

**Test à écrire d'abord.** `features/home/HomeSpartanIdentityBanner.test.tsx` : la rangée de progression porte
`relative` et `bg-card` quand une image de bandeau est fournie.

**Reproduction.** `tools/p2/img6.mjs` (capture du bandeau à 1 366 et 1 920 px : rangée lisible sur fond uni).

**Risques.** Aucun connu.

### C.5 — Barre repliée du match (D-15)

**Cause** (vérifié, mesuré avec `tools/loc/fold.mjs`). `features/match-view/MatchHeader.foldedBar.tsx:175-196` :
le groupe central n'a qu'un élément qui peut rétrécir, le titre ; le résultat, la performance, la mainmise
(ligne 178) et le rang (ligne 192) sont en `shrink-0`, et le groupe ne rogne pas. Il lui faut 702 px même avec
un titre réduit à rien ; il en a 611 à 1 000 px et 511 à 900 px : le rang passe sous les boutons d'action
(ligne 197).

**Correctif proposé.** (1) Ne plus jamais recouvrir : groupe central `flex-1 overflow-hidden`, boutons
`shrink-0`. (2) Gagner la place à 1 000 px, par les seuils de conteneur existants (`@grille-*/page`) : sous le
seuil, masquer les deux séparateurs et le bloc du titre (50 px), et la jauge du rang compact
(`MatchHeader.perfRank.tsx:66`, 48 px plus son écart) ; au besoin `gap-3`. (3) Sous 1 000 px, masquer le rang
plutôt que le laisser coupé.

**Test à écrire d'abord.** `MatchHeader.test.tsx` : le groupe central porte `overflow-hidden` et les boutons
`shrink-0` ; les éléments masqués sous le seuil portent leur classe de conteneur.

**Reproduction.** `tools/loc/fold.mjs` (aucune boîte du groupe central au-delà du premier bouton, de 900 à
1 100 px) et `tools/p2/mask3.mjs` (capture à 1 000 px).

**Risques.** Les seuils de conteneur se comptent sur la largeur de la page, pas de la fenêtre : mesurer avec la
barre latérale ouverte et fermée.

---

## Piste D — Tableaux, thème, langues

### D.1 — Valeurs absentes en tête au tri croissant (D-4)

**Cause** (vérifié). Le tri commun range déjà les valeurs absentes en dernier dans les deux sens
(`lib/table/useColumnSort.ts:91-97`). Le Classement lui cache l'absence : ses accesseurs remplacent une valeur
absente par 0 (`features/leaderboard/LeaderboardBlock.tsx:92-102`, `?? 0`), alors que la cellule affiche « — »
(lignes 381-382 et 433-482).

**Correctif proposé.** Rendre `null` dans les accesseurs quand la cellule affiche « — », en partageant la même
fonction de valeur entre la cellule et le tri (dans `LeaderboardBlock.logic.ts`). Passer en revue les trois
autres accesseurs à `?? 0` du tri commun (`admin/convergence/PostSyncMatrix.tsx:42`,
`admin/sync/ApiHaloSection.tsx:23`, `admin/titles/AdminTitlesPage.tsx:37`) : ce sont des décomptes, à laisser
si la cellule affiche bien 0.

**Test à écrire d'abord.** `LeaderboardBlock.sortOrder.test.tsx` : avec des lignes sans frags, le tri croissant
et le tri décroissant les placent toutes en fin de tableau.

**Reproduction.** `tools/p2/sort8.mjs` (Classement, tri croissant sur Frags : la première ligne porte un
nombre).

**Risques.** Le témoin d'ordre existant du Classement change : c'est l'effet voulu, à dire dans le commit.

### D.2 — Thème clair : bandeaux de pass et cartes Némésis (D-16)

**Cause, pass** (vérifié). `features/palmares/PassContentSummary.tsx:111-112, 125, 157-162` écrit en couleurs du
thème (`text-foreground`, `text-muted-foreground`, `bg-border/60`), mais il est posé sur une image sous voile
sombre dans `features/home/HomeBattlePassPanel.tsx:176-188` et dans la carte de
`features/palmares/SeasonPassPage.tsx:310-334` (qui porte aussi un titre et des libellés en couleurs du thème,
lignes 317 et suivantes).

**Cause, Némésis** (vérifié). `features/match-view/MatchNemesisCards.tsx:96, 100` : texte `text-on-scrim`
(toujours blanc) sur un fond `bg-card` (ligne 72) qui suit le thème.

**Correctif proposé.** Pass : une option « sur image » de `PassContentSummary` (texte `text-on-scrim`,
secondaire `text-on-scrim/75`, filets `bg-on-scrim/20`, comme `match-view/MatchHeader.onImage.ts`), utilisée par
les deux bandeaux ; même traitement pour le titre et les libellés de la carte du Pass saisonnier. Némésis (voir
en tête) : `text-foreground` et `text-muted-foreground`.

**Test à écrire d'abord.** Test de `PassContentSummary` : en mode « sur image », aucune classe de couleur de
thème. `MatchNemesisCards` : le nom ne porte plus `text-on-scrim` sur un fond `bg-card`.

**Reproduction.** `tools/p2/clair2.mjs` et `clair4.mjs` (couleurs calculées en thème clair) sur l'Accueil, le
Pass saisonnier et l'onglet Joueurs du match Detachment.

**Risques.** `PassContentSummary` sert aussi hors image (mode non compact) : ne changer que le mode demandé.

### D.3 — « créés » et « complétés » en anglais (D-17)

**Cause** (vérifié). `features/prestige/components/StatsGlobales.tsx:74` (« complétés / créés ») et `:167`
(« / N créés ») sont écrits en dur ; le composant lit déjà le manifeste commun (ligne 35).

**Correctif proposé.** Deux clés dans `lib/i18n/manifests/common.toml`, à côté de
`common.prestige.completion_rate` (ligne 1868), en français et en anglais, avec variables ; régénérer par
`node apps/web/scripts/build_i18n_manifests.mjs` ; les lire par `formatMessage`.

**Test à écrire d'abord.** Test de `StatsGlobales` en anglais : ni « créés » ni « complétés » dans le rendu.

**Reproduction.** `tools/p2/fr1.mjs` (balayage des pages anglaises : 0 mot français sur Achievements, hors le
titre du défi, qui est une donnée).

**Risques.** Aucun connu. Découverte hors périmètre : `features/home/HomePage.tsx:170` écrit aussi
« complétés » en dur.

### D.4 — Noms de citations coupés (D-5)

**Cause** (vérifié). `features/citations/CitationCard.tsx:48` : le nom est limité à deux lignes
(`line-clamp-2`) en 12 px, dans une carte de largeur fixe de 98 px (ligne 24 ; 84 px pour la source native).
Trois noms français demandent trois lignes à cette largeur.

**Correctif proposé.** La zone du nom fait déjà la largeur de la carte ; les cartes sont espacées de 20 px
(`features/citations/CitationsView.tsx:68`, `gap-x-5`). Laisser le nom déborder de 8 px de chaque côté (114 px
utiles), puis, pour les noms longs seulement, passer à 11 px (`text-3xs`) par une petite fonction pure de seuil
de longueur, hors du composant. Jamais de troisième ligne : `line-clamp-2` reste en filet.

**Test à écrire d'abord.** `features/citations/CitationCard.test.tsx` : un nom long reçoit la petite taille, un
nom court garde 12 px ; test de la fonction de seuil avec les trois noms relevés.

**Reproduction.** `tools/p2/cit2.mjs` et `cit3.mjs` (hauteur du texte ≤ hauteur de la zone pour les 95 noms), en
français et en anglais, à 1 100 et 1 440 px.

**Risques.** Le seuil se règle sur mesure : le nom le plus long (36 caractères) est à la limite, à vérifier dans
les deux largeurs.

### D.5 — Infobulle du Relief (D-18)

**Cause** (vérifié). `components/map-relief/text.ts:43` (« en gris teinté ») et `:61` (« in tinted grey »),
texte partagé par la Tactique et « Occupation du terrain ». Le rejeu a son propre texte, déjà corrigé
(`features/match-replay/i18n/relief.i18n.ts:37`).

**Correctif proposé.** Retirer la mention dans les deux langues (« Le terrain vu de dessus : plus clair plus
haut, ombré depuis… »). Corriger les deux commentaires qui la répètent (`match-replay/i18n/relief.i18n.ts:19`,
`lib/replay/mapBackgroundVariant.ts:7`).

**Test à écrire d'abord.** `components/map-relief/ReliefPills.test.tsx` : l'infobulle ne contient ni « gris »
ni « grey ».

**Reproduction.** Survol du fond Relief dans la Tactique et dans « Occupation du terrain » (scripts de
`tools/r3/`, par exemple `a4.mjs`), en français et en anglais.

**Risques.** Aucun.

### D.6 — Clé de ligne du tableau du suivi en direct (D-20, côté web)

**Cause** (vérifié). `features/admin/sync/WatcherSection.tsx:122` : `key={p.xuid || p.gamertag}`. Le serveur
rend aujourd'hui une entrée par joueur ET par titre suivi (voir E.2) : deux lignes ont la même clé, et le tri
duplique des lignes.

**Correctif proposé.** Une clé unique même si la réponse porte des doublons : identifiant du joueur suivi de son
rang parmi les lignes de même identifiant, calculé par une petite fonction pure hors du composant.

**Test à écrire d'abord.** `features/admin/sync/WatcherSection.sortOrder.test.tsx` : 4 joueurs en double (8
entrées) → 8 lignes avant et après un tri sur « Joueur ».

**Reproduction.** `tools/p2/sort8.mjs` / `n_sort8.mjs` (réponse simulée à 8 entrées : le nombre de lignes ne
change pas au tri).

**Risques.** Aucun connu.

---

## Piste E — Serveur

### E.1 — Fichier brut gardé quand un rejeu est refait (D-19)

**Cause** (vérifié). L'endroit unique où un rejeu refait s'écrit est `writeArtifactBytes`
(`internal/replaybuild/artifact_store.go`, appel de la porte à la ligne 243), où finissent les quatre écrivains
(dépôt d'un ouvrier, fil de l'eau après synchronisation, rattrapage en ligne de commande, action de
l'administration). Elle appelle la porte `internal/replayartifact/gate.go:185-197` (`Write`). Ni l'une ni
l'autre ne touche au `{short8}.json` voisin : pour la porte, ce fichier n'existe pas (en-tête de `gate.go`,
lignes 14-16).

**Correctif proposé.** Reprendre le précédent du fichier tactique
(`internal/sync/replayartifacts/raster.go:318-333`, `retirerSidecarAncien`, et
`internal/domain/title/registry_tactical.go:72-78`) : une constante d'extension ancienne de l'artefact et une
fonction « voisin ancien d'un chemin d'artefact » dans `internal/domain/title/film_id.go` ; dans
`writeArtifactBytes`, après l'écriture réussie, si le voisin existe : relire le nouvel artefact par la porte,
puis supprimer le voisin ; journal en INFO s'il est retiré, en WARN si la relecture ou la suppression échoue (le
brut reste). Rien sur le chemin du refus de rétrogradation (début de la fonction) : rien n'y est écrit, donc
rien n'y est retiré.

**Garde-rails** (vérifié, aucun n'interdit le retrait).
- `internal/archlint/no_replay_json_literal_test.go` : interdit le littéral `".json"` dans une fonction qui
  touche aux chemins de rejeu ; d'où la constante dans `film_id.go`, seul fichier autorisé à le déclarer
  (`ReplaySidecarLegacyExt` y est déjà, lignes 94-97, pour le fichier tactique).
- `internal/archlint/no_artefact_bytes_outside_gate_test.go` : `os.Remove` n'est pas dans sa liste, et
  `internal/replaybuild/` est une racine propriétaire des fichiers d'artefact.
- `title.IsReplayArtifactFile` (`film_id.go:107-113`) continue d'ignorer le brut : le listage ne change pas.

**Test à écrire d'abord.** `internal/replaybuild/artifact_stockage_test.go` (dossier temporaire) : brut présent
et rejeu refait → brut retiré, `.json.gz`, `.meta`, `.derived.json` et le brut d'un AUTRE match intacts ;
écriture en échec → brut gardé ; écriture refusée pour rétrogradation → brut gardé. Gate :
`go test -tags=integration ./internal/replaybuild/ ./internal/replayartifact/ ./internal/domain/title/ ./internal/archlint/`.

**Reproduction.** Le test ci-dessus ; sur l'application installée, le décompte du 02/12 (381 rejeux refaits qui
gardent leur brut) ne baisse que pour les rejeux refaits après le correctif.

**Risques.** Suppression de fichier : ne viser que le voisin exact du chemin écrit. Les 381 bruts déjà doublés
et les 1 074 rejeux jamais refaits ne sont pas traités (hors D-19). Découverte : la purge d'un match
(`internal/replaybuild/artifact_purge.go:31`) ne retire pas non plus le brut.

### E.2 — Joueur listé deux fois dans l'état du suivi en direct (D-20, côté serveur)

**Cause** (vérifié dans le code ; le doublon n'est plus observable en direct, le suivi étant arrêté sur le
serveur de dev). `internal/watcher/provider.go:105-148` rend une entrée par élément de `daemon.players`, table
indexée par joueur ET par titre (`internal/watcher/daemon.go:89, 139`) : un joueur suivi sur deux titres sort
deux fois, avec le même xuid. `internal/api/handlers/watcher_handler.go:168-170` recopie la liste telle quelle.

**Correctif proposé.** Une fonction du paquet `watcher` qui fusionne les entrées par xuid (garde l'entrée la
plus active : synchronisation, puis surveillance, puis repos ; à égalité le dernier événement le plus récent)
et trie par nom (l'ordre d'une table Go est aléatoire), appelée par le gestionnaire de `/watcher/status`. Ne
pas fusionner dans `GetStatus` lui-même : le service de présence (`internal/api/server_presence.go:56-57`) lit
la liste par titre.

**Test à écrire d'abord.** Test de la fonction de fusion dans `internal/watcher/` : deux entrées de même xuid
(deux titres, états différents) → une seule, la plus active ; ordre stable.

**Reproduction.** Le test ; en direct, `GET /api/v1/watcher/status` avec le suivi en marche et un joueur suivi
sur deux titres : un xuid n'apparaît qu'une fois.

**Risques.** L'administration ne voit plus qu'un état par joueur ; l'état par titre reste dans la présence.
