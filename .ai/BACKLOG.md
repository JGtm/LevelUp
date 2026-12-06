— Tâches et TODO centralisés

---

## 🔄 En cours

- **Backlog du 6 décembre (plan `.ai/PLAN_BACKLOG_2026-12-06.md`)** : en cours d'exécution sur la branche `feat/backlog-2026-12-06`. L'étape 0 est instruite sur pièces (`.ai/annexes_backlog_1206/`) ; les entrées déjà corrigées sont retirées et tracées dans « Récemment complété ». Restent l'exécution des vagues du plan et les mesures au navigateur (item 0.9).
- **Backlog du 24 novembre (plan `.ai/PLAN_BACKLOG_2026-11-24.md`)** : plan exécuté et relu (revue finale : aucun P0, deux P1 corrigés), fusionné dans `release/v8.3.0`, CI verte. Restent : les contrôles à l'écran du user (artefact des vérifications, chantier « Backlog du 24 novembre (8.3.0) »), `make gate-push` avec la comparaison complète des tests, puis `main`. Reports : `.ai/REGISTRE_REPORTS.md` ; gestes de production : `.ai/gestes_prod_8_3_0.md` (sections A et B).
- **Backlog du 29 novembre (plan `.ai/PLAN_BACKLOG_2026-11-29.md`)** : exécuté le 2026-11-29 et le 2026-11-30 sur la branche d'intégration `feat/backlog-2026-11-29`, décodeur v1.7.1 publié et monté, parc des rejeux régénéré (1 457 sur 1 457, sans échec), revue finale faite. Les entrées traitées sont dans « Récemment complété » ; quatorze entrées neuves et les reports sont notés ci-dessous et dans `.ai/REGISTRE_REPORTS.md`. Restent : la fusion de la branche d'intégration dans `release/v8.3.0`, la recomparaison des tirs du film sur le parc régénéré (item F7.1, entrée « Tirs, touches et dégâts »), les gestes du user sur le poste puis en production (`.ai/gestes_prod_8_3_0.md`, section C), le constat sur la connexion Microsoft du bureau, les contrôles à l'écran, `make gate-push`, puis `main`.
- **Plans de la racine de `.ai/` dont le statut dit encore « en cours » ou dont des cases restent vides** (relevé du
  2026-11-14, cases non vérifiées une à une) : `PLAN_REJEU_30IPS_COMPRESSION_2026-11-10.md` (compression par la PR #199,
  cuisson à 30 images par seconde par la PR #207 ; cases B4 à E2 à statuer par la session du chantier, C1 à C4 sont des
  gestes du user), `PLAN_REJEU_MAQUETTES_2026-11-10.md` (livré par la PR #200 ; case 7.2 ouverte) et
  `PLAN_MARCHE_COMPLETE_ET_CANAUX_2026-11-10.md` (lecture des paquets par la PR #198, décodeur v1.3.6 consommé par la PR #207 ;
  cases A2 à Z ouvertes, dont la recuisson unique du parc, geste du user). Le chantier application de bureau est clos (plan `.ai/V8/PLAN_DESKTOP_2026-11-01.md`,
  versions 8.1.0 et 8.1.1 publiées).

---

## 📋 Backlog

Rangé par nature le 2026-11-25 (63 entrées) ; le 2026-11-29, cinq entrées retirées par le user (deux de confidentialité, bouclier brisé et rejeux du site hébergé en section 1 ; écarts de maquette du rejeu en section 2, repris par une autre session) : 58 entrées. Le 2026-11-30, clôture du plan du 29 novembre : 46 entrées (20 de la section 1, 26 de la section 3) et les trois blocs de découvertes des 22 et 23 novembre sortent du backlog (traitées, écartées ou reportées au registre), 14 entrées neuves y entrent. Total au 2026-11-30 : 34 entrées (14 en section 1, 2 en section 2, 8 en section 3, 10 en section 4, dont une ajoutée le même jour), sans compter le bloc de découvertes de l'en-tête du match ni la section « précision ». Dans une section, l'ordre est celui d'arrivée, pas une priorité. Le 2026-11-30, lot « lectures pendant le rattrapage » : 5 entrées neuves en section 4 (39 entrées). Le 2026-12-01, revue du suivi de présence : 1 entrée neuve en section 4 (40 entrées). Le 2026-12-06, retours à l'écran du bureau : 6 entrées neuves en section 1. Le 2026-12-06, étape 0 du plan du 6 décembre : deux entrées retirées (une en section 1, une en section 3) et deux constats retirés de la liste P2.

---

## 1. À faire dans LevelUp (39)

Sujets que LevelUp peut traiter seul : restes des retours à l'écran, découvertes du plan du 29 novembre, dette, idées. Aucun ne bloque la 8.3.0.

---

### [temps forts] Bombe et crâne : pas de temps fort propre à ces objectifs

Noté le 2026-12-06 (plan du 6 décembre, T.7 ; décision du user du 2026-12-06 : au backlog). L'explosion d'une bombe n'a pas d'auteur établi dans les données du rejeu, et ni le portage ni le ramassage du crâne ne sont des actes du détecteur. En faire des temps forts demande un nouveau type d'acte (énumération d'API, libellés par langue, valeurs de paramètres). Volume mesuré : 9 rejeux sur 1 457 portent une bombe.

---

### [temps forts] Relier les moments écartés au fichier de calibrage du détecteur

Noté le 2026-12-06 (plan du 6 décembre, T.2 ; décision du user du 2026-12-06 : au backlog). Supprimer un clip range un rejet du moment, par match réel. Le fichier de vérité terrain du détecteur ne contient que des matchs anonymisés : rien ne relie encore les rejets au calibrage. Il faut une table d'identifiants locale, hors dépôt. Les rejets sont conservés, rien ne se perd d'ici là.

---

### [temps forts] Un moment écarté peut réapparaître si le détecteur change son acte d'ancrage

Noté le 2026-12-06 (relecture de T.2, déduit, non mesuré). L'identité d'un moment tient à la seconde de son acte de plus grande valeur. Une révision du détecteur qui change cet acte change l'identité : le rejet ne s'applique plus et le moment revient dans la liste.

---


### [bureau/coquille] Menu de l'icône : état de la synchro, travail en cours, pastille d'alerte

Noté le 2026-12-06 (échange avec le user, accord le même jour). Aujourd'hui, le menu de l'icône de la zone de notification n'a
que trois entrées (Ouvrir, Synchroniser maintenant, Quitter ; `apps/desktop/src-tauri/src/tray_tauri.rs`) et sa bulle d'aide
dit seulement « LevelUp ». Une fois que la croix ferme la page (entrée « Fenêtre fermée dans la zone de notification »), ce menu
devient le seul moyen de voir l'état de l'application. À ajouter : (1) une ligne d'état grisée en tête, non cliquable
(« Dernière synchro il y a 12 min », « Synchro en cours… », « Reconnexion Xbox nécessaire »), reprise dans la bulle d'aide ;
(2) le travail encore en cours, seulement quand il y en a (« Rendu d'un clip : 45 % », « Rejeux 3D : 2 en file ») ;
(3) une pastille d'alerte sur l'icône, seulement quand une action est attendue (jeton mort, synchro en échec répété), jamais
une pastille verte permanente ; même signal sur l'icône de la barre des tâches quand la fenêtre est ouverte (déduit : Tauri 2
permet de changer l'icône de la zone de notification et de poser une icône superposée sur Windows, à vérifier). Le menu reste
court (environ cinq entrées), sans réglages ni raccourcis vers des pages. Contrainte : l'état est connu du serveur, pas de la
coquille ; il lui faut un événement d'état, comme pour les notifications Windows (`native_notice.rs`). Écarté par le user le
2026-12-06 : aucune entrée pour suspendre la synchro.

---

### [bureau/coquille] Barre de défilement décollée du bord haut de la fenêtre

Noté le 2026-12-06 (retour à l'écran du user). Dans l'application de bureau, la barre de défilement verticale du contenu
commence environ 12 px sous le bord haut de la fenêtre. Cause (vérifiée par lecture de `components/shell/AppShell.tsx`,
disposition `compact`) : la colonne du contenu est un `flex flex-col gap-3` ; le conteneur des bandeaux de session
(`<div className="shrink-0"><SessionBanners /></div>`) y reste monté même vide, et l'écart `gap-3` le sépare de `main`, qui
porte le défilement. La barre de chargement du haut n'y est pour rien : elle est en position absolue
(`COMPACT_PROGRESS_PLACEMENT`) et ne prend aucune place. Correctif proposé : ne garder l'écart que quand un bandeau est
affiché (ou porter la marge par les bandeaux eux-mêmes), puis vérifier à l'écran que le haut des pages ne colle pas au bord.

---

### [rejeu/2D] Bulles des répliques et noms des joueurs deux fois trop grands sur un écran à 200 %

Noté le 2026-12-06 (retour à l'écran du user : bulles beaucoup trop grosses, police des noms aussi). Les bulles n'existent
que sur la carte 2D : la scène 3D n'en dessine pas (vérifié dans le module de la scène). Cause probable : la toile compte la
densité de l'écran deux fois. `layers/canvasStage.ts` pose le repère à la densité (`setTransform(dpr)` : une unité = un pixel
CSS), puis chaque calque reçoit encore `k = dpr` et multiplie ses tailles par `k` (bulles : police `12 * k` dans
`writingBoard.ts` ; noms : `NAME_FONT_PX * k`, soit `9 * k`, dans `replayLabels.ts` ; pions et traits de même). Sur le poste
(mise à l'échelle Windows à 200 %, `AppliedDPI = 192`, vérifié), le texte des bulles sort donc à 24 px CSS et les noms à
18 px, au lieu de 12 et 9. Le zoom de la carte ne change pas ces tailles (`k` ne dépend que de la densité, vérifié) ; le zoom
de la fenêtre (Ctrl +) les grossit encore (déduit : il relève `devicePixelRatio`). Le défaut touche tous les marquages de la
2D, pas seulement les écrits. Dans la mini-carte de la vue 3D, la densité réduite (`pixelScale`, correctif de densité de la
mini-carte) multiplie au contraire les tailles par la réduction une seconde fois : les marquages y sont très petits (déduit,
non regardé à l'écran). À faire : exprimer les tailles en pixels CSS (le facteur `k` reste pour la résolution, plus pour les
tailles), puis revoir les cotes à l'écran à 100 % et à 200 % ; les exports (densité du format, `canvasPixelRatio`) gardent
leur rendu actuel, témoins avant/après à l'appui.

---

### [rejeu-3d/mini-carte] Taille de la mini-carte et écart au bord à revoir

Noté le 2026-12-06 (retour à l'écran du user, sans cote cible). État actuel (vérifié, `model/stageOverlayLayout.ts`,
`COTES_MINIMAP`) : carré au coin bas gauche de la boîte de la scène ; côté = 34 % de la hauteur de la boîte (160 px sur la
boîte du Standard, 471 px de haut), plancher 120 px ; marge de 12 px aux bords gauche et bas (plus la hauteur de la barre de
lecture en Cinéma) ; la mini-carte cède de la taille pour laisser la place au fil des éliminations plein. Toutes les cotes
sont dans `COTES_MINIMAP` ; `planFeedOffsetPx` et ses tests en dépendent. Décision du user (message du 2026-12-06) : choisir le
côté et la marge sur une maquette interactive qui montre les trois cadres (Standard, Cinéma, plein écran). À regarder en même temps : la taille des marquages dessinés dans la mini-carte
(entrée « Bulles des répliques et noms des joueurs deux fois trop grands » ci-dessus).

---

### [rejeu-3d] Pouvoir masquer le bandeau « Préparation des données du match… »

Noté le 2026-12-06 (retour à l'écran du user). Pendant la génération du rejeu 3D, `scene3d/Replay3dBand.tsx` couvre toute la
boîte de la scène (`absolute inset-0`, voile `bg-scrim/50` et léger flou) avec le titre, la barre et le bouton « Annuler ». Il
n'a pas de croix, par choix (prototype L0.3 : le segment 2D / 3D rend la vue 2D). « Préparation des données du match… » est
l'état de génération qui n'a pas encore de pourcentage (`band.preparing`, `replay3dBandContent.ts`). Demande : un geste pour
masquer le bandeau sans quitter la vue 3D ni annuler la génération, par exemple le réduire en une pastille d'avancement dans
un coin, qui le rouvre au clic, la 2D restant lisible dessous sans voile. Maquette interactive d'abord.

---

### [bureau/coquille] Fenêtre fermée dans la zone de notification : la page continue de tourner

Noté le 2026-12-06 (retour à l'écran du user : les rejeux semblent continuer à jouer après la fermeture de la fenêtre).
Vérifié par lecture : avec le réglage « fermer dans la zone de notification » (`close_to_tray`), la croix appelle
`window.hide()` (`apps/desktop/src-tauri/src/shell_tauri.rs`, `hide_main`) ; la vue web reste chargée, page ouverte. Côté
web, rien ne met le rejeu en pause quand la fenêtre est cachée (aucun écouteur `visibilitychange` sous
`features/match-replay`), et la présence se relit en arrière-plan (`usePresence`, `refetchIntervalInBackground: true`).
Déduit, à mesurer : WebView2 ne signale pas forcément la page comme cachée après `hide()` (relever `document.visibilityState`
et la cadence des images après fermeture) ; la boucle d'images, le son et la scène 3D (WebGL) continueraient alors. Demande
du user : un vrai état « fermé » où ne tourne que ce qui sert la synchronisation (serveur Go : synchronisation et
rafraîchissement des jetons). Pistes : (1) à la fermeture, quitter la page (page vide, ou fenêtre détruite puis recréée à
l'ouverture depuis l'icône) ; (2) au minimum, mettre le rejeu en pause et couper le son quand la fenêtre est cachée.
Contrainte : le moteur de rendu des clips (`ClipRenderEngine`) vit dans la page ; un rendu en cours s'arrêterait avec elle.
Les notifications Windows, elles, viennent du serveur par la coquille (`native_notice.rs`) et ne dépendent pas de la page.

Décision du user (message du 2026-12-06, accord sur la proposition, deux exceptions comprises) : la croix détruit la fenêtre (page déchargée, mémoire de WebView2 et
de la 3D rendue) ; le serveur garde la synchronisation, le rafraîchissement des jetons, les notifications Windows et les tâches
déjà demandées par le joueur (file de génération 3D) ; « Ouvrir » depuis l'icône recrée la fenêtre sur la dernière page
visitée. Si un clip est en cours de rendu, la fenêtre se cache, le rendu se termine, puis la page se décharge (notification à
la fin) ; aucune question à la fermeture. « Quitter » dans le menu de l'icône arrête tout, comme aujourd'hui.

---

### [rejeu-3d/perf] Garder la carte entre deux ouvertures du rejeu 3D sans retenir la mémoire

Noté le 2026-12-03, report décidé par l'utilisateur le même jour. Depuis la scène 1b9bd9e6, quitter la page du rejeu
appelle `releaseSceneSession()` (hook `useReleaseScene3dOnLeave`) : la mémoire revient à environ 50 Mo après chaque sortie
(installeur n°21), mais chaque réouverture recharge la carte (moment prêt en 12 s, plus long blocage 7 s, contre 10 s et
5 s quand la carte restait en cache au n°14). Piste : garder la seule carte du dernier match (cache plafonné, ressources
partagées libérées par le registre `sharedResources3d`), puis remesurer la séquence d'ouvertures avec un instantané du tas.
La clé du cache est aujourd'hui par match et par qualité : un autre match sur la même carte la recharge.

---

### [bureau/installeur] Titre de test « Synthetic Title B » livré dans l'installeur

Noté le 2026-12-03. `apps/desktop/scripts/stage-bundle.ps1` copie tout `config/` : la fixture interne
`config/titles/synthetic_title_b/` (`is_internal = true`) part avec l'application et apparaît dans Administration >
Gestion > Titres. Elle est déjà cachée du sélecteur de titres (`Registry.PublicTitles`). Correctif proposé : l'exclure du
paquet dans `stage-bundle.ps1`, sans supprimer le dossier, que de nombreux tests Go chargent.

---

### [media] Régénérer le HLS d'un clip qui en a déjà un, et marge du seuil d'activité des pistes

Noté le 2026-12-01 (plan `.ai/PLAN_RETOURS_ECRAN_2026-12-01.md`, piste B). Aucun outil ne régénère un clip qui a déjà
son arbre HLS. Les deux clips du poste concernés par la nouvelle élection de la piste « jeu » (24/07 et 01/09) ont été
régénérés à la main le 02/12 (arbre reconstruit à part par `media.BuildHLS`, puis substitué ; aucune écriture en base).
Reste à offrir ce geste dans l'outil. Le seuil d'activité absolu de -70 dB (`hls_audio_analyze.go`, partagé avec la
détection du mix complet) n'a qu'un dB de marge sur le clip du 01/09 ; la garde relative de 30 dB le couvre désormais.

---

### [web] Branche sans `hideCardWrapper` de `MatchEncountersTable` sans appelant

Noté le 2026-12-01 (piste A du plan du 01/12). Les deux appelants (`CareerTopEncountersSection`, `MatchViewTabPlayers`)
passent `hideCardWrapper` ; l'autre rendu est du code mort (règle 7) à retirer avec ses tests.

---

### [rejeu/tactique] Restes du plan des retours à l'écran du 29 novembre

Noté le 2026-11-30 (plan `.ai/PLAN_RETOURS_ECRAN_2026-11-29.md`, section « Découvertes du jalon 3 »). Restes
mineurs laissés par les trois rondes de revue, aucun n'est un défaut bloquant : colonne des médailles du fil
trop étroite pour une médaille sans image ou un « +N » à deux chiffres ; clignotement résiduel de 6 à 9 images
des noms en foule très dense ; calcul de la mesure précédente de vitalité des fiches à borner ; quatre fichiers
au-delà de 500 lignes (`ReplayCanvas.tsx`, `vehiclesPaint.ts`, `i18n/i18nContract.ts`,
`ReplayRosterColumn.test.tsx`) ; champ `plan` du sidecar des fonds servi sans lecteur web (à retirer côté
serveur ou à justifier) ; clés de stockage du navigateur restées sans lecteur (`replay-relief-lines.*`,
`replay-show-wall-plan`, `replay-thin-bar-full-frame`) ; `TestProviders` qui recrée le client de requêtes à
chaque rendu ; `ReliefPills` utilisé par une seule page.

---

### [fonds/perf] Lenteur du changement de fond et d'étage : mesurer dans un navigateur avant tout correctif

Noté le 2026-11-30. Diagnostic hors navigateur fait le 29/11 (carte synthétique de 2,8 Mpx) : le calque de la
Tactique repeint pour rien est corrigé (cadre du fond mémoïsé, 2 repeintures -> 0). Restent deux candidats
communs au rejeu, à la Tactique et à « Occupation du terrain », NON corrigés faute de mesure : la clé des tranches
du moteur du relief inclut l'orientation, donc un étage choisi sur une carte tournée recalcule un ombrage inutile
(320 à 370 ms au lieu de 24 ms mesurés) ; le premier chargement paie décodage, création du worker et, si le worker
n'annonce pas son démarrage, un repli sur le fil principal après 5 s. Procédure : version de production
(`vite build` puis serveur), onglet Performance, relever la première tâche longue pour Plan -> Relief,
Relief -> Plan, premier Rendu, premier étage, étage suivant ; chercher `[replay-relief] worker indisponible` en
console.

---

### [bureau/auth] Connexion Microsoft dans le navigateur : « redirect_uri » refusé par Azure

**Constaté le 2026-11-11** (poste de l'utilisateur, v8.1.1). Le serveur construit `http://localhost:<port lié>/auth/xbox/callback` (`handlers/auth_browser_login.go`, port mémorisé dans `desktop/port`, 53891 sur ce poste). Microsoft répond `invalid_request … redirect_uri … not valid` : l'enregistrement Azure du client `e1cb35ab` ne porte pas `http://localhost/auth/xbox/callback` sous la plateforme « Applications mobiles et de bureau » (seule plateforme où le port est libre ; sous « Web » le port doit correspondre exactement). Rien dans le code ni dans les bases copiées ne change cette adresse. **Réglé côté Azure le 2026-11-11 par l'utilisateur** (adresse ajoutée à l'inscription) ; reste à vérifier depuis l'application une fois les services Halo revenus. Le code d'appareil avait échoué le même jour pour une autre raison : `settings.svc.halowaypoint.com/spartan-token` en dépassement de délai (service de jetons Halo injoignable ce jour-là, voir l'entrée du journal). **Mis à jour le 2026-11-30** (plan du 29 novembre, D.2) : la vérification est une ligne de l'artefact des vérifications (ordre 1011) ; l'entrée se ferme sur le constat du user.

---

### [sync/notes] Marques « notes à rejouer » posées pour des joueurs non suivis

**Relevé le 2026-11-30** (revue finale du plan du 29 novembre, relecteur des écritures et de la synchronisation). Quand la publication d'un rejeu ou la reprise des durées change un temps de jeu, la marque « notes à rejouer » se pose pour tous les joueurs humains du match, y compris ceux que l'instance ne suit pas. Aucune synchronisation ne la lève pour eux : ce sont des lignes de `sync_meta` sans lecteur (règle 18). Le défaut est écrit dans l'ADR 0050 (D-9). **Pour reprendre :** ne poser la marque que pour les joueurs suivis, la liste venant de l'appelant. **Effort : S. Priorité : basse.**

---

### [tests/charge] Deux tests instables sous charge

**Relevé le 2026-11-29** (gates de la piste E, plan du 29 novembre). `pkg/duckdbbackup`, `TestExportTargetTablesHeld_TableTimeoutMakesItPartial` : l'échéance est d'une nanoseconde et l'export la bat parfois (10 échecs sur 30 répétitions avant la piste E, 1 sur 30 après). `internal/mapcatalog`, `TestAddOverlayEntryConcurrentNePerdPasDEntree` : « Accès refusé » au renommage sous charge (1 échec dans la suite complète, 0 sur 20 répétitions seul ; cause non établie). **Pour reprendre :** donner au premier une échéance que l'export ne peut pas battre ; pour le second, dire si le renommage se réessaie dans le code ou dans le test. **Effort : S. Priorité : basse.**

---

### [tests/web] Gardes web qui balaient `src/` : plus de 5 s sous charge

**Relevé le 2026-11-29** (gate de la piste C, suite web complète : 8 échecs par délai de 5 s sur 16 000 tests). Six fichiers de gardes qui lisent tout `src/` dépassent le délai de 5 s quand la machine est chargée ; repassés seuls avec un délai long, 14 tests sur 14 sont verts. La piste E en a allégé un (`encountersFormat`). **Pour reprendre :** un seul balayage de `src/` partagé entre les gardes, ou un délai fixé par configuration pour cette famille. **Effort : S à M. Priorité : basse.**

---

### [sync/drapeau] Les portages du sync ne nomment pas par l'entrée de l'entité

**Relevé le 2026-11-29** (sous-piste « drapeau » du décodeur, plan du 29 novembre). Le décodeur v1.7.x nomme le premier occupant d'un siège sans nom par l'entrée de l'entité (13 films, 80 prises). `PortagesAuSync`, le calcul de LevelUp qui rejoue les portages au sync, ne nomme pas ainsi : ses portages peuvent différer du document de rejeu sur ces prises. Non mesuré. **Pour reprendre :** comparer sur le parc les portages du sync et ceux du document ; en cas d'écart, aligner le sync sur la règle du décodeur. **Effort : S à M. Priorité : basse.**

---

### [match/rejeu] La page du match et le rejeu divergent sur les bots antagonistes

**Relevé le 2026-11-29** (piste C du plan du 29 novembre). Le rejeu compte les éliminations de bots et les range parmi les antagonistes ; la page du match n'a pas ces éliminations et n'a donc pas de bots antagonistes. **Pour reprendre :** décider quelle surface a raison (règle du user : les bots comptent partout), puis aligner la page du match. **Effort : à estimer. Priorité : basse.**

---

### [code mort] `Q15MatchEvents` n'a aucun appelant

**Relevé le 2026-11-29** (étape 0 du plan du 29 novembre). La requête `Q15MatchEvents` (`apps/go-api/internal/platform/duckdb/queries_match.go`) n'est appelée par aucun code. **Pour reprendre :** vérifier par recherche (hors tests), puis la supprimer avec ses tests (règle 7). **Effort : trivial. Priorité : basse.**

---

### [docs/outillage] La CLI `duckdb` n'est pas installée sur le poste, alors que la documentation la cite

**Relevé le 2026-11-29** (sous-piste « gestes » du décodeur, plan du 29 novembre). `CLAUDE.md` et les consignes des agents donnent des requêtes `duckdb <base> "SELECT ..."` ; l'exécutable est absent du poste. Un agent a lu une copie de la base par Python, ce que le projet interdit (sans écriture ni fichier versionné ; déduit : faute de la CLI). **Pour reprendre :** installer la CLI sur le poste, ou remplacer la consigne par un outil Go du dépôt. **Effort : S. Priorité : basse.**

---

### [outillage/gate] `replay-equiv` et `replay-corpus-gate` ignorent `film_archive_dir` et compilent le décodeur sans espace de travail

**Relevé le 2026-11-29** (item G.2 du plan du 29 novembre). Les deux outils cherchent les films par la racine du projet seule : le réglage `film_archive_dir` n'est pas lu, donc une archive déplacée n'est pas trouvée (G.2 a dû copier 28 films et deux bases dans son worktree). Ils compilent aussi le décodeur sans l'espace de travail local, ce qui oblige à poser `GOWORK` à la main pour juger un décodeur non publié. **Pour reprendre :** lire le réglage par le résolveur de chemins, et faire passer `GOWORK` aux compilations des outils. **Effort : S à M. Priorité : basse.**

### [migrations] Avertissement « match_registry reconstruite » à chaque ouverture d'une base neuve

**Constaté le 2026-11-30.** Sur le poste, la migration qui retire trois colonnes mortes du registre des matchs a reconstruit la vraie base une fois (2 050 lignes, colonnes retirées). Ensuite, à chaque commande, elle journalise en avertissement une reconstruction à 0 ligne avec les trois mêmes colonnes. Lecture du code (`apps/go-api/internal/migration/steps_shared_registry_integrity_columns.go`, fonction `applyRegistryRetrait`) : l'étape de création pose encore ces colonnes sur une base neuve, que l'étape de retrait reconstruit aussitôt ; il s'agit probablement d'une base neuve ouverte par chaque commande (à identifier). **Sans effet sur les données.** **Pour reprendre :** journaliser seulement quand des lignes sont reconstruites, ou ne plus créer ces colonnes sur une base neuve, pour que la production ne lise pas un avertissement trompeur à chaque démarrage. **Effort : S. Priorité : basse.**

---

### [rejeu 3D] Constats P2 de la revue finale du 2026-11-30

Noté le 2026-11-30 (revue finale de la branche `feat/rejeu-3d`, lecture seule, une ronde). Six constats de gravité P2, à traiter après la 8.3.0 :

- C-1 : le site hébergé livre le code web de la scène 3D et le transcodeur Basis, que plus aucune page ne charge. `apps/web/vite.scene3d.ts:31`
- C-2 : la route des réglages 3D répond aussi hors du bureau et renvoie les chemins de dossiers du serveur. `apps/go-api/internal/api/handlers/settings_replay_3d.go:120`
- C-5 : le plafond des fichiers 3D ne compte pas le dépôt de textures, et l'onglet Jeux n'affiche pas cette place. `apps/go-api/internal/service/replay3d/space.go:144`
- C-8 : la carte « Où est installé Halo Infinite ? » apparaît sur l'accueil de Halo 5, qui n'a pas cette fonction. `apps/web/src/features/settings/GameInstallHomeCard.tsx:16`
- C-10 : l'échec d'export en vue 3D affiche un message en français sans accents, quelle que soit la langue, au lieu du texte traduit prévu. `apps/web/src/features/match-replay/export/useReplayExport.ts:408`
- C-14 : « Libérer l'espace » retire toutes les cartes 3D sans confirmation quand le disque est plein pour une autre raison, et la place n'est pas rendue. `apps/go-api/internal/service/replay3d/space.go:209`

Source : `.ai/annexes_rejeu_3d/revue_finale.md`. **Effort : à estimer. Priorité : basse, après la 8.3.0 sauf mention.**

---

### [web] Largeur des pages : deux restes de la revue finale (2026-12-02)

- Le garde-rail des grilles (`apps/web/src/features/grillesSurConteneur.guard.test.ts:19`) ne reconnaît que `(sm|md|lg|xl|2xl):grid-cols-` : `lg:[grid-template-columns:…]`, `max-lg:grid-cols-…`, `min-[1200px]:grid-cols-…` et `lg:col-span-…` passent sans alerte, alors qu'ils font décider une grille sur la fenêtre. Élargir le motif.
- Aucun test ne tient le gabarit déclaré par les routes (`staticData.gabarit` de `replay.tsx`, `tactique.tsx` et des douze routes en lecture) : le retirer ne fait rougir aucun test.

Source : revue finale du plan `.ai/PLAN_LARGEUR_PAGES_2026-12-02.md`. **Effort : rapide. Priorité : basse.**

---

### [sessions/web+go] En période « 90 jours », la page Sessions ouvre la session du 30/10 19:31 alors que des sessions plus récentes (04/11, 10/11) sont dans la période

Noté le 2026-12-03, vu sur la branche de version. Le serveur renvoie le choix de la session ouverte par défaut. Cause déduite, non vérifiée : tri alphabétique des libellés de session.

**Pour reprendre :** trouver où le serveur choisit la session par défaut, et trier par date.

**Priorité : moyenne.**

---

### [tendances/go] La part attendue d'un joueur compte les participants fantômes dans la taille d'équipe

Noté le 2026-12-03, par une revue (non mesuré). La part attendue d'un joueur vaut 1/TeamSize (`analysis/trends/indicators_usage.go:85-88`). TeamSize vient de `sessionusage.BuildTeamContext` (`team_context.go:48`), qui compte les présents à la fin sans écarter les participants fantômes (comptés dans le lobby, toutes mesures à zéro). L'axe Objectif les écarte depuis le 2026-12-03.

**Pour reprendre :** mesurer sur un match à fantôme (Bazaar du 28/10), puis écarter les fantômes avec le fragment `sqlfrag.SQLParticipantFantome`.

**Priorité : basse.**

---

### [accueil/web] En thème clair, nom et tag du bandeau de l'Accueil presque illisibles

Noté le 2026-12-03. En thème clair, le nom et le tag du joueur du bandeau de l'Accueil (`HomeSpartanIdentityBanner`) s'écrivent en texte foncé sur l'image sombre. Vérifié le 2026-12-03 : présent avant et après les correctifs du jour.

**Pour reprendre :** texte clair sur l'image dans les deux thèmes, par jeton (skill `color-tokens`).

**Priorité : moyenne.**

---

### [achievements/web] Interface anglaise : « Stats globales », « Tous » et « Pilote » restent en français

Noté le 2026-12-03. Ces trois textes sont en dur dans `features/.../StatsGlobales.tsx` (lignes 49, 122, 124).

**Pour reprendre :** passer ces textes au dictionnaire de la feature, dans chaque langue.

**Priorité : basse.**

---

### [escouade/web] Escouade › Dynamique : axe vertical en anglais dans l'interface française

Noté le 2026-12-03. Dans Escouade › Dynamique, le titre de l'axe vertical d'« Engagement équipe » écrit « events / min (auto-zoom 0,5) » en anglais.

**Priorité : basse.**

---

### [ascension/i18n] Interface anglaise : espace avant les deux-points dans les astuces

Noté le 2026-12-03 (vu le 02/12 et le 03/12). Les astuces de l'Ascension gardent l'espace avant les deux-points en anglais (« Support : If a teammate... »).

**Priorité : basse.**

---

### [match/web] Chronologie : « Frags cumulés » et « Engagement » n'ont pas le même axe du temps

Noté le 2026-12-03. Les graphiques « Frags cumulés » et « Engagement » n'ont pas le même axe du temps que les trois graphiques alignés (Points marqués, Écart de score, Supériorité numérique). L'Engagement s'arrête au dernier échantillon.

**Pour reprendre :** même axe partagé que les trois autres.

**Priorité : basse.**

---

### [rejeu/web] Cadre Standard : légende « Probabilité de réapparition » transparente

Noté le 2026-12-03. En bas à gauche, la légende « Probabilité de réapparition » laisse voir en transparence l'étiquette de zone de la carte placée derrière elle (« COUDE NORD » sur Detachment).

**Priorité : basse.**

---

### [accueil/web] Carrousel des sessions : infobulle (i) imbriquée dans une carte cliquable

Noté le 2026-12-03. Sur l'Accueil, la carte d'une session du carrousel (`HomeSessionCarousel`) est un bouton. L'infobulle (i) qu'elle contient s'affiche au survol, mais `InfoTooltip` la rend comme un `<button>` (pour le clavier). Résultat : HTML invalide et avertissement React « <button> cannot contain a nested <button> » dans la console. Vérifié le 2026-12-02 : le survol affiche l'infobulle, et un clic sur le (i) ouvre la session comme le reste de la carte, donc aucun effet visible.

**Pour reprendre :** sortir l'infobulle de la carte, ou faire de la carte un élément qui n'est pas un bouton.

**Priorité : basse.**

---

### [achievements/données] Titre d'un défi enregistré en français affiché en interface anglaise

Noté le 2026-12-03. Le titre d'un défi, enregistré en français à sa création, s'affiche tel quel en interface anglaise. C'est une donnée enregistrée, hors des libellés traduits.

**Pour reprendre :** à instruire.

**Priorité : basse.**

---

### [rejeu/web] Bannière du score absente sur un Grand combat à drapeau

Noté le 2026-12-03. La bannière du score n'apparaît pas en haut de la carte sur un Grand combat à drapeau (Ravin Parasite). Constat à confirmer par le user avant tout travail.

**Pour reprendre :** confirmer le constat avec le user, puis chercher la cause.

**Priorité : à décider.**

---

### [rejeu/web] Pointe de la goutte d'apparition presque jamais dessinée

Noté le 2026-12-04, décision du user de le mettre au backlog (vu au contrôle sur preuve du 2026-12-03, ligne « Apparitions, morts et tueurs » de l'artefact des vérifications).

Sur la carte du rejeu, la marque d'apparition est une goutte dont la pointe donne la direction du joueur. Le code lit cette direction seulement sur la toute première image de la vie, sans tolérance. Or les données n'en portent une à cette image que pour 17 vies sur 1 267 (1 %) sur 12 matchs, et 3 sur 89 (3 %) sur Bazaar. Sur Bazaar, 20 % des vies ont une direction après 0,1 s, 45 % après 0,5 s, 80 % après 1 s, 95 % après 2 s. Presque toutes les apparitions s'affichent donc en simple anneau.

**Pour reprendre :** lire la direction sur la première image qui en porte une, dans une fenêtre courte après l'apparition (1 s couvre 80 % des vies, 2 s en couvre 95 %) ; choisir la fenêtre avec le user, puis vérifier en lecture sur plusieurs matchs.

**Priorité : basse.**

---

## 2. En attente du user ou d'une ressource (3)

Rien à coder tant que la vérification à l'écran n'est pas faite ou que la ressource n'est pas arrivée.

---

### [temps forts/3D] Clips vidéo des temps forts rendus depuis le rejeu 3D

**Décisions du user le 2026-11-25.** Les temps forts deviennent des clips vidéo rendus depuis la vue 3D, rangés dans une section à part de la page Médias, distincte des captures du joueur. Rendu sur l'application de bureau seulement, en arrière-plan, sans affichage (le serveur hébergé n'a ni carte graphique ni fichiers du jeu). Cadrage : la vue subjective du joueur qui réalise le temps fort, et elle seule. Joueurs traités : ceux qui sont sélectionnés, par défaut le joueur actif, les amis pouvant être ajoutés.

Deux étapes distinctes : le repérage des moments, calcul côté serveur à partir du rejeu (objet de `.ai/PLAN_TEMPS_FORTS_2026-11-15.md`), puis la fabrication de la vidéo, image par image, assemblée par le ffmpeg livré avec le bureau. Dépend de la scène 3D publiée par le contributeur avec un rendu image par image (demandé dans la note du 2026-11-22). Aucune caméra pilotable n'est à lui demander : la vue subjective suffit.

**À instruire à l'ouverture du plan des temps forts :** durée et bornes d'un clip, plafond de clips par match, place sur le disque, moment du rendu (à la fin de la synchronisation ou à la demande), sort des clips sur le site hébergé.

**Effort : L. Priorité : après le rejeu 3D.**

---

### [décodeur/répliques] Répliques des Spartans : affichage (textes, voix, maquette)

**Demande de l'utilisateur (2026-11-16), très basse priorité. Mis à jour le 2026-11-25** (plan du 2026-11-24, piste R, fusion `bfab87cce0`, revue finale `67ee911d1d`). Ce que le décodeur publie (v1.6.1, schéma 127) : `chatter[]` (chaque réplique avec son instant, son joueur et son `name`, nom court prouvé par hachage sur les builds `HI_1_12_0` et `HI_1_13_0`), `announcements[]`, et le paquet public `chattername`. Le film ne dit pas quelle variante audio a joué.

**Décisions de l'utilisateur :** 2026-11-23, textes ET voix, en français et en anglais, versés au dépôt comme les sons d'armes ; 2026-11-24, les trois affichages (bulles sur les joueurs, voix, fil) sont combinables avec des filtres, seules les répliques parlées s'affichent (les cris sans paroles, 36 % des répliques jouées, jamais), et aucun réglage de langue : les répliques suivent la langue de l'interface (français en français, anglais dans toute autre langue, par `config/locales.toml`).

**Fait :** la table des textes (519 répliques parlées, une variante par son, commande `cmd/chatter-build`), l'affichage (bulles, icône de voix, fil, familles, fréquence par phrase, réglages dans le panneau Vue, préréglages, épingle) et les voix françaises (519 fichiers, 7,66 Mo, chargées à la demande, 16 voix en mémoire au plus). Crédit : méthode et table de textes de Den (libfilmshell, MIT).

**Reste :** (1) les voix anglaises : 1 402 fichiers à recevoir du contributeur, liste et règle de nommage prêtes ; une fois déposées, relancer `chatter-build` (procédure dans `docs/COMMANDS.md`) ; (2) le contrôle à l'écran et à l'oreille sur un rejeu en build 1.12 ou 1.13 (artefact des vérifications) ; (3) la mesure réelle de la mémoire des voix préchargées (17 Mo au pire par calcul, non mesuré). Pièces hors dépôt, sur le poste du user, dossier de sorties du chantier du décodeur, sous-dossier `repliques/` : `a_fournir_en.tsv` (liste des voix anglaises) ; le sous-dossier `work/` contient des extraits du jeu qui ne doivent jamais être versés. Noms sur les anciens builds : voir « Nom court des répliques sur les versions du jeu d'avant HI_1_12_0 ». **Effort : moyen. Priorité : très basse.**

---

### [rejeu 3D] Idées parquées le 2026-11-29 : carte connue avant la fin du match, précision par arme depuis les tirs

**Idées de l'utilisateur, parquées le 2026-11-29** (jugées difficiles ; à reprendre quand le rejeu 3D sera intégré). (1) Connaître la carte jouée pendant le match par la présence Xbox ou Discord, pour lancer la préparation du rejeu 3D avant la fin du match. Non vérifié : on ne sait pas si la présence Xbox de Halo Infinite nomme la carte ; pour reprendre, lire une vraie présence pendant un match. Le contributeur de la 3D n'a pas répondu sur ce point. (2) Calculer la précision par arme à partir des projectiles que dessine la scène 3D. Le contributeur dit avoir des pistes non testées. Côté LevelUp, le sujet rejoint l'entrée « [données/précision] Touches et précision lues par l'ancien appariement des tirs ». **Effort : à estimer. Priorité : basse.**

---

## 3. Décodeur de film (9)

Chaque entrée demande une version de la brique `halo-infinite-film-decoder`, puis une montée dans LevelUp (sauf la première, qui est une mesure). Les restes `[!]` du plan du 29 novembre, dont la reprise dépend d'une condition, sont au registre des reports (`.ai/REGISTRE_REPORTS.md`).

---

### [décodeur/drapeau] Deux règles de secours du drapeau déclenchées sur une Grande bataille à drapeau

**Relevé le 2026-11-29** par le contrôle du corpus de la v1.7.0 (gate du corpus, second passage). Sur un match témoin de build `HI_1_13_0`, que la v1.7.0 reconnaît désormais comme film de drapeau (reconnaissance par le script de mode, item F1.1 du plan du 29 novembre), les règles de secours `repli_drapeau_seul_en_jeu` et `repli_position_lacher_prend_la_prise` se déclenchent une fois chacune. Accepté par l'utilisateur le 2026-11-29 pour publier la v1.7.0, avec cette consigne : chercher dans le film pourquoi ces deux règles servent sur ce match, et lire la grammaire à leur place si la cause se trouve. Pièce : compte rendu du gate du corpus de la v1.7.0 (hors dépôt).

**Effort : à estimer. Priorité : à décider.**

---

### [décodeur/gestes] Gestes écrits par le film sans index de joueur

**Relevé le 2026-11-29** par le même contrôle. La v1.7.0 publie les gestes (mêlée, lancer amorcé) à toute cadence (item F3.3). Le film écrit quelques messages de geste sans index de joueur, comptés par `coverage.gestures.withoutPlayer` et attribués à personne : 29 sur 431 et 2 sur 261 sur deux matchs de build `HI_1_10_0`, 3 sur 253 sur un match de build `HI_1_9_0`, 6 sur 292 sur un match de build `HI_1_13_0` ; 1 sur 78 et 1 sur 104 sur deux films déjà publiés à pleine cadence. Accepté par l'utilisateur le 2026-11-29 pour publier la v1.7.0, avec cette consigne : chercher à qui appartient le geste ; si le défaut ne touche que des builds trop anciens, abandonner (décision de l'utilisateur : « si trop ancien on lâchera l'affaire »).

**Effort : à estimer. Priorité : à décider.**

---

### [décodeur/vitesse] La v1.7.x décode plus lentement que la v1.6.1

**Relevé le 2026-11-30** (item F6.3 du plan du 29 novembre, remesure avant le tag). Le décodage d'un film est plus lent en v1.7.x qu'en v1.6.1, d'environ 16 à 36 % : mesure non appariée, faite sur une machine chargée. Sur un film du banc, le ralentissement avait été bissecté sur la bande des slots prolongée par la correction des vies sans tracé ; la recherche des en-têtes par mots de 64 bits en a repris 19 à 23 %, à sortie identique. L'écart restant est accepté par le user (la justesse avant le coût de génération) et écrit dans les notes de version. **Pour reprendre :** une mesure appariée au repos (même film, même machine, v1.6.1 puis v1.7.1) et un profil de ce qui coûte. **Effort : M. Priorité : basse.**

---

### [décodeur/reprise du parc] Les révisions de la grammaire et du profil n'entrent pas dans la clé de saut de `backfill-killsource`

**Relevé le 2026-11-30** (item G.4 du plan du 29 novembre). La commande saute un film d'après la révision du décodeur rangée dans les vues `_latest` ; les révisions de la grammaire et du profil n'y entrent pas. Comparaison sur 30 films copiés : tirs identiques (30 sur 30), vies identiques sur 24 films, six films gagnent une vie et aucun n'en perd, placement identique sur 23 films. Sans `--force`, ces vies corrigées ne seraient pas en base : la reprise de la 8.3.0 passe donc par `--force` (G.7, faite sur le poste). **Pour reprendre :** exposer ces deux révisions par un symbole de la façade `decfilm` (version suivante du décodeur), puis les mettre dans la clé de saut. **Effort : S. Priorité : basse.**

---

### [décodeur/variantes] Option de variante sans nom présente sur 36 films sur 41

**Relevé le 2026-11-29** (item F5.2 du plan du 29 novembre). Les 98 noms d'options de variante repris de libfilmshell (Den, MIT) nomment 365 hachages sur 409 dans les 41 films qui portent des options ; 9 hachages distincts restent sans nom, publiés bruts et comptés. L'un d'eux, `0x8d9d0ac5`, figure dans 36 des 41 films. **Pour reprendre :** chercher la source de son nom (exécutable du jeu, dépôts de Den), sans le deviner. **Effort : S à M. Priorité : basse.**

---

### [décodeur/drapeau] Nommage d'un bot par l'entrée de l'entité : 2 films gardent des prises sans nom

**Relevé le 2026-11-29** (item F1.2 du plan du 29 novembre). La règle qui nomme le premier occupant d'un siège sans nom par l'entrée de l'entité sert 13 films (80 prises). Sur deux films dont l'occupant est un bot que rien ne nomme, 6 et 5 prises restent sans nom. **Pour reprendre :** chercher dans le film ce qui désigne ce bot (lecture de la grammaire, pas d'heuristique). **Effort : à estimer. Priorité : basse.**

---

### [décodeur/tests] Les jeux d'entrées figés ne portent pas les gestes

**Relevé le 2026-11-29** (item F5.3 du plan du 29 novembre). La version 1.7.0 fige cinq canaux de faits pour les 8 builds de test (40 fichiers) ; les gestes n'en font pas partie : le pas des commandes tenues n'est pas figé, donc les gestes ne se publient pas dans les fixtures de contrat. **Pour reprendre :** figer le pas des commandes tenues, puis ajouter les gestes aux jeux (le plafond des fixtures de contrat, relevé à 11,5 Mio, est à revoir). **Effort : M. Priorité : basse.**

---

### [décodeur] Messages d'erreur et de journal du décodeur en anglais

**Décision de l'utilisateur du 2026-11-29.** Les messages d'erreur et de journal du décodeur publié sont en français. Le décodeur est un projet public, lu par d'autres applications : ses messages passent en anglais. La copie du décodeur que tenait le contributeur du rejeu 3D en avait traduit 164 (marques `LOCAL-CHANGE` de traduction dans son dépôt public `llampwall/installation-08`, dossier `third_party/film-decoder` avant sa PR n°2), qui peuvent servir de point de départ, avec crédit. Vérifier avant de changer un message qu'aucun lecteur, dans LevelUp ou dans les tests du décodeur, ne compare son texte. Un changement de texte seul ne change pas le document de rejeu.

**Effort : M. Priorité : moyenne.**

---

### [décodeur] Victime absente sur une partie des éliminations du document de rejeu

Dans environ 1 % des éliminations, présentes dans 9 matchs sur 29 d'un échantillon de 30 matchs récents, le document de rejeu ne nomme pas la victime : la distance et l'arme du temps fort manquent alors. Constat du détecteur large des temps forts le 2026-11-30 (`.ai/annexes_temps_forts/detecteur_large/`). Décision du user le 2026-11-30 : temps forts moins riches acceptés pour l'instant, champ demandé au décodeur, à verser à la v1.7.0 si son plan le permet. Preuve avant correctif : compter sur le parc les éliminations sans victime, par mode et par effectif.

---

## 4. Après la 8.3.0, ou bloqué faute de donnée (16)

Prévu pour une version suivante, ou impossible tant que le jeu ne fournit pas la donnée.

---

### [mvp] MVP et LVP dans le temps : code des cinq pages

Noté le 2026-12-01 (plan `.ai/PLAN_RETOURS_ECRAN_2026-12-01.md`, item M7). Maquette validée par le user le 01/12 :
`.ai/annexes_retours_1201/maquette_mvp_dans_le_temps.html` (version 5). Cible : après la 8.3.0 (user, 01/12).
Définition unique : le calcul pondéré du serveur (`analysis/scoreboard_extremes.go`), déjà seule source du tableau
des scores depuis le 01/12. Trois rôles à chaque instant (MVP, LVP, aucun), couleur binaire, titres « MVP / LVP … »,
rien sous un graphe que sa légende. Page du match : carte de chaleur par joueur, tranches de 30 secondes, classement
cumulé depuis le début. Sessions : un anneau du temps passé dans chaque rôle, aussi dans le tiroir de comparaison
(place réservée). Séries temporelles : barres empilées à 100 % par période. Escouade : part de chaque rôle par membre.
Explorer : colonne « Placement » à largeur fixe et « Contexte » en symbole. Tendances : lignes « Part MVP » et
« Part LVP ». Le temps dans un rôle se lit dans les films : le plan de code dira la source et le repli des matchs
sans film.

---

### [replay/sons] Fins de partie multi-équipes par couleur — écran + annonceur — BLOQUÉS faute de donnée

Noté le 2026-08-27 (chantier rejeu 2D, plan `.ai/archive/V7.5/PLAN_REPLAY_CADRAGE_VICTOIRE.md`,
branche `wt/replay-cadrage-victoire`). L'écran de victoire et les sons de fin (lots B/C)
couvrent les matchs à 2 équipes + le FFA gagné ; les modes MULTI-ÉQUIPES (3+) n'ont ni
écran (décision D-B1) ni son. Or le jeu porte une famille complète d'annonces dédiées,
identifiée par transcription locale des packs annonceur :

- **8 répliques FR** « Partie terminée, l'équipe X est déclarée vainqueur » — bleue
  `1070034924`, rouge `808622693`, cyan `83592248`, mauve `186794961`, verte `265309140`,
  citron `784566745`, jaune `868146650`, orange `399957729` (ids `.wem` du pack
  `French(France)/sb_001_vo_ai_mp_announcer.pck`) ;
- **8 jumelles EN** « Game over — <color> team wins » — red `1005389916`, blue `101785491`,
  green `1010879786`, purple `100056384`, yellow `927455187`, orange `564119611`,
  lime `92374`, cyan `256805823` (pack `English(US)/…`).

**BLOQUÉ FAUTE DE DONNÉE (plan backlog du 2026-09-26, lot A5, statué `[!]` le 2026-09-27).**
Le plan d'exécution est prêt dans `.ai/archive/V7.5/PLAN_BACKLOG_2026-09-26.md`, section A5 : pièces, items
A5.0 à A5.7, et décision D-9. D-9 garde l'écran du joueur regardé, ajoute « Victoire de l'équipe
<Nom> » en défaite, et fait jouer la réplique de la couleur du gagnant pour tous. Deux faits établis
en lisant les données le 2026-09-26 bloquent le lot :
- **aucun match multi-équipes jouable** : il n'y a qu'un seul match à 3 équipes ou plus, de 2
  joueurs ou plus chacune, dans toute la base partagée locale (2025-08-13, aucun joueur suivi).
  Aucun des 111 artefacts de rejeu ne porte d'équipe au-delà de 1 ;
- **la table équipe → couleur annoncée n'existe nulle part** : les couleurs de `teamNames.ts`
  ne correspondent pas aux 8 couleurs de l'annonceur (magenta, doublon orange-rouge).

**Condition de reprise** : l'utilisateur joue une partie à 3 équipes ou plus (matchmaking ou
partie personnalisée), la synchronise, et note la couleur annoncée pour l'équipe gagnante. Le lot
peut alors partir, en commençant par la recherche hors ligne de la table dans les fichiers du jeu
installé (A5.0). Les 16 répliques sont déjà extraites et converties sous
`Desktop/Halo Infinite - Sons armes/_fin_partie/annonceur_{fr,en}_wav/` (non normalisées ; les
copies de `livraison/` y sont restées en 4 canaux). **Effort : M.**
**Constat du user le 2026-10-09 : aucun mode à plus de deux équipes (hors FFA) n'est disponible en
jeu actuellement.** Le lot reste en attente d'un tel mode.

---

### [data/objectifs] Blocs `EliminationStats` / `InfectionStats` — BLOQUÉS faute de donnée

Réduit le 2026-07-25 (v7.2.1, V721-02). Sur les 4 blocs de mode non extraits, **3 sont
livrés** (Stockpile, Extraction, et `VipStats` qui n'était même pas déclaré dans
`StatsBundle`) — 18 colonnes. Les 2 restants ne sont **pas** un manque de travail mais un
manque de donnée, établi sur payloads réels (P0, 10 matchs interrogés) :

- `EliminationStats` : les 2 seuls matchs Attrition en base ne portent **aucun** bloc de
  mode (`Stats` = `CoreStats` seul). Aucun mode Elimination parmi les 65 modes distincts
  présents en base.
- `InfectionStats` : « Survive The Undead 3.0 » est un Firefight UGC (catégorie 41), pas
  un Infection. Aucun mode Infection en base.

**Déblocage** : jouer une partie matchmaking de chacun de ces modes, puis la synchroniser. **Constat du user le 2026-10-09 : ni Élimination ni Infection ne sont disponibles en jeu actuellement.**
Le patron existe alors en triple exemplaire — **effort : S par bloc**. Interdiction
explicite d'inventer le schéma par analogie.

---

### [fonds de carte/plan] Plan par mode : découper le plan d'une carte selon le mode joué

**Relevé le 2026-11-18** (décision D-11 de `.ai/V8.3/PLAN_FONDS_RELIEF_2026-11-18.md`). Principe de Cartographer (Den) : découper le plan d'une carte selon le mode joué (volumes mortels et de sécurité, points d'apparition de la variante, voir `libfilmshell` `NavMesh::rings_within`). **Version visée : 8.3.1**, décision du user du 2026-11-18 (« le temps que je comprenne mieux comment il fait »). **Reprise : après la sortie de la 8.3.0.** Recherche faite le 2026-11-18 : `.ai/V8.3/annexes_plan_par_mode/recherche.md` (étiquettes de mode `<mode>_include` / `<mode>_exclude` des objets des variantes, murs invisibles dans les instances physiques sans rendu du `sbsp`, volumes de mort natifs dans le tag `levl` ; fermetures de Den retrouvées sur Live Fire et Streets ; méthode et lots proposés).

**À surveiller (relevé le 2026-11-22).** La demande n° 1 ouverte le 2026-11-17 sur `OpenSpartan/cartographer` (« Initial Minimap and App Startup Flow Improvements », encore ouverte) propose de retoucher à la main les minicartes des cartes les plus jouées en compétition (Aquarius : triangles à 19 m, zone basse inaccessible en bas au milieu). Certaines de ces zones ne sont fermées que dans certains modes : la recherche du 2026-11-18 le montre sur Aquarius (86 Player Blocker `infection_include`, 2 Projectile Blocker `infection_exclude`). Relire la demande et la réponse de Den avant de lancer le plan par mode. État au 2026-11-22 : aucun code ne découpe le plan selon le mode ; une carte affiche le même plan quel que soit le mode joué.

---

### [fonds de carte/Relief] Passages couverts : montrer le sol qui passe sous l'étage affiché

**Relevé le 2026-11-22** (relecture des dépôts de Den depuis le 2026-11-18). `OpenSpartan/films-ui` (MIT), `src/floor.ts`, commits du 18 et du 19/11 (demande de fusion n° 8) : la vue de dessus trace les murs du sol praticable qui passe sous l'étage affiché (tunnel sous la carte, passage sous un pont ou sous l'étage d'un bâtiment). Trait en tirets de 2 px (6 pleins, 4 vides) dans la couleur des ruptures de hauteur, sur un liseré plein de 4 px d'une teinte sombre du sol bas, à 0,85 de leur force, pour rester lisible sur sol bas comme haut. La donnée (`under`) sort du générateur privé de Den (`film-assets`) : chez nous, à calculer depuis le maillage de navigation à la cuisson du fond Relief (brique `halo-infinite-map-images`). Le fond Relief et la coupe par étage de la 8.3.0 n'affichent pas ces passages. Créditer Den si le style est repris. **Reprise :** après la sortie de la 8.3.0, avec ou après le plan par mode. **Effort : moyen (brique et dessin web).**

---

### [fonds de carte/Forge] Deux des quatre types de himap.TypesVolumesDeMort ne sont pas des volumes de mort

**Relevé le 2026-11-18** (recherche du plan par mode, `.ai/V8.3/annexes_plan_par_mode/recherche.md`). « Light probe marker » (type d'objet 29) et « Nav Cutter » (type 28) sont comptés comme volumes de mort par la brique `halo-infinite-map-images` (`himap.TypesVolumesDeMort`, `BoiteDesVolumesDeMort`). Effet possible sur le cadrage des fonds Forge publiés, à mesurer. **Reprise :** à instruire et décider par le user.

---

### [fonds de carte/Forge] L'échelle des primitives Forge n'est pas lue

**Relevé le 2026-11-18** (recherche du plan par mode, `.ai/V8.3/annexes_plan_par_mode/recherche.md`). Le vecteur d'échelle des objets (`#8/#23` de la variante) n'est pas lu par `mapvar`. 94,7 % des 404 578 primitives du parc ne sont pas à l'échelle 1, alors que `InstanceForge` les pose à l'échelle 1. Effet sur les fonds Forge publiés à mesurer avant tout correctif. **Reprise :** à instruire et décider par le user.

---

### [fonds de carte/plan par mode] Fichiers de variante des 20 cartes natives : copies locales vides, à télécharger avant le plan par mode

**Relevé le 2026-11-18, reformulé le 2026-11-24** (recherche du plan par mode, `.ai/V8.3/annexes_plan_par_mode/recherche.md`). Le fichier de variante d'une carte dit quels objets existent dans quel mode (murs, volumes, points d'apparition) : c'est la matière du plan par mode. Le dossier de travail local `.ai/re_dump/mapvar/` (hors dépôt) en porte 20, ceux des cartes natives, tous vides (0 octet). Rien ne les lit aujourd'hui. À télécharger (`mapnav-fetch -fichier map.mvar -nom-cuisson`) quand le plan par mode démarre. **Décision du user du 2026-11-24 :** on garde l'entrée, on ne s'en occupe pas tant que Den n'a pas répondu à la demande n° 1 ouverte sur `OpenSpartan/cartographer` (voir l'entrée « Plan par mode ») ; d'autres priorités passent avant. **Condition de reprise :** réponse de Den à cette demande, puis lancement du plan par mode.

---

### [fonds de carte/Relief] Escaliers et passages sous le sol : contremarches et murs en tirets

**Relevé le 2026-11-25.** Le fond Relief ne montre ni les contremarches des escaliers, ni les murs des passages qui passent sous l'étage affiché (tunnels, dessous de pont). Le terrain de Den (`OpenSpartan/films-ui`, MIT, `treads` et `under`) les dessine en tirets sur un fond sombre. Le passage sous le sol figure déjà dans l'entrée « Passages couverts » plus haut ; la présente entrée la reprend avec les contremarches, qui demandent le même calcul à la cuisson.

Ces traits doivent être calculés à la cuisson, à partir du maillage de navigation : nouvelle version de la brique `halo-infinite-map-images` (tag posé sur son dépôt dédié), montée du `require` dans LevelUp, puis nouvelle cuisson des reliefs du parc. Crédit à Den à conserver.

**Pour reprendre :** après la sortie de la 8.3.0. **Effort : à estimer. Priorité : à décider par le user.**

---

### [fonds de carte] 44 cartes au calage dérivé, gardées au fond publié

**Relevé le 2026-11-30.** La recuisson des fonds Rendu et Relief avec les briques `halo-infinite-map-images` v1.5.0 et `halo-infinite-files-reader` v1.3.0 a installé 70 cartes sur 114. Les 44 autres (42 cartes Forge, plus les natives `sgh_blueprint` et `sgh_interlock`) sortent avec un calage différent du publié (taille du cadre, origine ; une carte Forge change d'échelle) et gardent leur fond publié.

Vérifié sur Isolation : les anciennes briques donnent le même écart, donc les fonds publiés viennent d'une cuisson plus ancienne, faite avec d'autres entrées (déduit pour les 43 autres). Les recuire décale les repères posés sur ces cartes. À faire carte par carte, avec vérification à l'écran, en relisant d'abord les avis par carte (`data/titles/halo_infinite/reference/map_fond_avis_2026-11-13.json` et `map_fond_avis_lot2_2026-11-14.json`). Décision du user du 2026-11-30 : après la 8.3.0. Liste des cartes et des deux calages : `.ai/annexes_rejeu_3d/fonds_sautes_2026-11-30.txt`.

**Effort : moyen. Priorité : basse.**

---

### [sync/bureau] Verrou d'écriture de la base du joueur tenu d'un seul tenant

Noté le 2026-11-30 (lot « lectures pendant le rattrapage », plan `.ai/PLAN_LECTURES_PENDANT_RATTRAPAGE_2026-11-30.md`).
Le recalcul des notes (environ 2 minutes) puis le post-sync (environ 10 minutes) tiennent le verrou d'écriture de la base du joueur d'un seul tenant : pendant ce temps, la persistance des matchs du cycle échoue (6 lots le 2026-11-30, repris par le journal de reprise), et les défis et le passe de combat de l'accueil ne s'écrivent pas. Lot suivant décidé par le user, sur sa propre branche, qui commence par un diagnostic sur pièces. Lié : le verrou d'écriture `dblease` attend par essais toutes les 5 ms, si bien que l'écrivain qui reprend tout de suite passe devant ceux qui attendent (file de persistance bloquée 60 s, balayage des noms en échec).

---

### [rejeu 2D] Rejeux 2D partagés entre le développement et l'app de bureau, rangés par version

Noté le 2026-11-30 (lot « lectures pendant le rattrapage », plan `.ai/PLAN_LECTURES_PENDANT_RATTRAPAGE_2026-11-30.md`).
Décidé par le user le 2026-11-30 (« Oui »), à faire après le lot du verrou de la base du joueur, avec un plan présenté avant de coder. Constat vérifié : un même match fabriqué par l'app de bureau et par le serveur de développement, à la même version, donne un rejeu identique octet pour octet (seule la fiche `.meta` diffère). Gain : la régénération complète du parc au bureau à chaque release. Contrainte : un dossier commun sans clé de version ferait s'écraser deux versions différentes. Ranger par empreinte des versions de couches (fiche `.meta`), nettoyer les versions que plus personne n'utilise, et relire la règle « une régénération du parc par version ». Les films sont déjà partagés (dossier d'archive commun, réglage `film_archive_dir`, depuis le 2026-11-30).

---

### [sync/bureau] « Halo tourne sur ce PC » déclenche la vérification rapide des nouveaux matchs

Noté le 2026-11-30 (lot « lectures pendant le rattrapage », plan `.ai/PLAN_LECTURES_PENDANT_RATTRAPAGE_2026-11-30.md`).
Chantier à part, décidé par le user le 2026-11-30. Aujourd'hui, la détection du jeu au bureau sert seulement à mettre en pause les tâches lourdes et à synchroniser à la fermeture du jeu. Le suivi de présence d'origine (présence Xbox toutes les 10 s, puis historique des matchs toutes les 30 s tant que le joueur est en jeu) est désactivé par défaut partout. Idée : quand le jeu tourne sur le poste, lancer la même vérification toutes les 30 s, sans passer par la présence Xbox, pour que les matchs arrivent en 30 à 60 s (délai de l'API Halo). Ne couvre que le joueur du poste ; la présence reste utile pour les autres joueurs suivis. Suivi de présence actif par défaut au bureau : décidé par le user le 2026-12-01 (« Oui ») et fait le même jour (branche `fix/suivi-presence-bureau`, amendement de l'ADR 0045) ; le démarrage du suivi sur un poste sans état de tracker est corrigé avec. Le reste de l'entrée (vérification rapide pilotée par le jeu) reste à faire.

---

### [rejeu 3D/sync] Savoir qu'un match commence, et sur quelle carte, pour préparer la carte 3D pendant le match

Noté le 2026-11-30 (lot « lectures pendant le rattrapage », plan `.ai/PLAN_LECTURES_PENDANT_RATTRAPAGE_2026-11-30.md`).
Chantier à part, décidé par le user le 2026-11-30. Aujourd'hui LevelUp ne le sait pas : la présence Xbox telle qu'elle est lue (`internal/presence`) ne retient que en ligne, titre, actif. Pistes à vérifier : (a) le texte de présence du Xbox Live (ce que les amis voient), peut-être porteur du mode et de la carte : enregistrer une réponse brute pendant un match ; (b) sur le poste, les fichiers que le jeu charge au lancement d'une carte (plus fragile). Usage : construire la carte 3D (600 à 900 Mo) pendant la partie pour qu'elle soit prête à la fin. À trancher avec le chantier 3D : pendant une partie, les tâches lourdes sont mises en pause ; la construction d'une carte en fait-elle partie ?

---

### [lecture/serveur] Découvertes du lot « lectures pendant le rattrapage »

Noté le 2026-11-30 (lot « lectures pendant le rattrapage », plan `.ai/PLAN_LECTURES_PENDANT_RATTRAPAGE_2026-11-30.md`).
Découvertes du lot, à traiter une par une :

- budget de lecture de 3 s compté par lecture et non par requête : une page qui enchaîne 5 lectures peut attendre 5 fois 3 s avant d'échouer ;
- premier essai du rattrapage du coup d'envoi refusé au démarrage, parce qu'une référence de lecture tenue hors du fournisseur a fait refuser l'ouverture en écriture (le fournisseur est resté une seconde en erreur) ;
- recalcul complet des notes à chaque cycle qui publie un rejeu, tant que le parc de rejeux se construit par tranches ;
- niveau ERREUR pour une base occupée dans `service/replay_generation_service.go`, alors que le handler écrit un avertissement pour la même cause ;
- côté web, l'accueil, les tuiles, la tactique et les réglages posent leur propre intervalle de rechargement et ne profitent pas du nouvel essai toutes les 5 s sur base occupée ; l'accueil a ses propres codes `home_page_db_busy` et `home_page_db_recovering` ;
- « Chargement… » écrit en dur en français dans `features/squad/SquadLayout.tsx` ;
- vue d'un match : une page déjà chargée est remplacée par l'erreur, ou par « Données en cours de mise à jour », quand un rechargement échoue (comportement antérieur) ;
- un joueur sans révision des notes rangée compte comme périmé : son premier post-sync rejoue tout une fois ;
- le report du recalcul de démarrage ne voit pas un cycle de l'auto-sync qui n'a pas encore ouvert sa liste de joueurs (premier tick au plus tôt 5 s après le démarrage) : deux recalculs restent alors possibles ;
- revue du lot (P2) : `platform/duckdb/sharedprovider/provider_writer.go:39`, l'horloge de la bascule est posée avant le tour des lecteurs ; le compteur `shared_provider_swap_duration_ms_total{ro_to_rw}` et la ligne « swap RO→RW terminé » incluent jusqu'à 650 ms d'attente volontaire (la durée moyenne d'une bascule paraît plus longue sans l'être) ;
- revue du lot (à mesurer) : au premier cycle après une nouvelle révision des formules, les post-syncs de plusieurs joueurs rejouent leurs notes en parallèle (phase 6 du cycle V2) au lieu de l'un après l'autre au démarrage ; mêmes écritures au total, rafales entremêlées sur la base partagée ;
- revue du lot : quand une page a déjà ses données et qu'un rechargement en arrière-plan reçoit `db_busy`, le message « Données en cours de mise à jour » remplace le contenu jusqu'au succès suivant (comportement antérieur pour la vue d'un match) ; à trancher : garder les données affichées avec un bandeau.

---

### [auth/watcher] Consentement du compte tracker du suivi de présence : relu seulement à l'adoption

Noté le 2026-12-01 (revue du lot « suivi de présence actif par défaut au bureau », P2). Le compte qui sert de tracker au suivi de présence n'est choisi sur consentement de mise en commun (ADR 0038) que lorsque le fichier d'état du tracker est vide (`cmd/server/boot_watcher_tracker.go`). (1) Aux démarrages suivants, `cmd/server/boot_watcher.go` (retour anticipé de `loadWatcherTokens`) garde ce compte sans relire son consentement : un retrait de consentement n'est pas suivi. (2) Le rafraîchissement retrouve le refresh token par gamertag (`LoadByGamertag`), pas par xuid : deux fichiers de jetons au même gamertag peuvent faire servir le jeton d'un compte non consentant. Sans effet au bureau (un seul compte, le sien) ; concerne une instance hébergée où l'administrateur active le suivi. Correctif attendu : relire `SharesWithPool` du tracker à chaque démarrage et chercher le refresh token par xuid.

---

## 🎮 Backlog — Coach proactif × Prestige (post-V2)

Référence : ADR 0020 — Coach proactif : pont vers Prestige. ADR 0021 — Synthèse dynamique de Template et Arc ad-hoc.

> **MàJ 2026-07-17** : les 3 extensions autrefois parkées sont LIVRÉES (train backlog) —
> V2.1 télémétrie `source` + endpoint diag, analyseur de tuning de la grammaire
> (recommandations, validation manuelle), et canal externe Discord webhook (opt-in, OFF
> par défaut). Voir « Récemment complété ».

**Arcs multi-titres** : clos le 2026-07-25 (v7.2.1, Option A, retrait `arc_titles`) — plan archivé
[.ai/archive/V7.2/PLAN_CROSS_TITLE_ARCS_2026-07.md](.ai/archive/V7.2/PLAN_CROSS_TITLE_ARCS_2026-07.md).

Enrichissements possibles (non planifiés) : funnel `coach_proposal.status` dans l'analyseur de tuning.
Réglages Discord sans interrupteur web : relais du coach, rejeu prêt, reconnexion requise, disque.

---

## ✅ Récemment complété (référence)

> Entrées antérieures à 2026-07 (ère Python/Streamlit, bascule vers Go) : `.ai/archive/BACKLOG_COMPLETE_avant_2026-07.md`.
> Les chantiers en cours se suivent dans leurs plans (`.ai/PLAN_*.md`) et dans la section « En cours » ci-dessus.

| Date | Item |
|------|------|
| 2026-12-06 | **Vies sans nom des films sans section d'identification : signalées en erreur par le document interne du sync** — traité (plan `.ai/PLAN_BACKLOG_2026-12-06.md`, item 0.1 a) : le décodeur v1.7.1 range le cas « film sans pont d'identité » en avertissement nommé (`replay/unnamed_lives.go`), et LevelUp n'a plus d'erreur pour ce cas (avertissement « passe ignorée » dans `internal/sync/killcollector/positions.go`). Preuve : `.ai/annexes_backlog_1206/etape0_confirmations.md`, section 0.1 a. |
| 2026-12-06 | **Constats P2 de la revue finale du 2026-11-30, C-6 et C-7 (rejeu 3D)** — traités (plan du 6 décembre, item 0.1 c) : C-6 par la commande `levelup replay3d move` (`6b976db72a`) et un message permanent sous le champ du dossier des fichiers 3D (`46dc29cfad`, pas un avertissement au moment du changement) ; C-7 par le refus affiché à la désactivation, la question restant ouverte (`3cab87e3f4`). Preuve : `.ai/annexes_backlog_1206/etape0_confirmations.md`, section 0.1 c. |
| 2026-12-06 | **Tirs, touches et dégâts lus dans le film : lecture suffisante pour 12 % des joueurs seulement** — traité (plan du 29 novembre, item F7.1, relu au plan du 6 décembre, item 0.1 e) : recompte sur le parc v1.7.1 (57,53 % des joueurs à lecture suffisante, 8 094 sur 14 068, contre 57,63 %) et causes des écarts écrites dans `.ai/annexes_backlog_1129/f7_tirs_v171.md`. Les cinq restes sont à la section « précision ». Preuve : cette annexe, sections 1 et 2. |
| 2026-11-30 | **[citations] « Annexion forcée » compte les captures de tous les joueurs du match** — traité (plan `.ai/PLAN_BACKLOG_2026-11-29.md`, A.1) : la citation ne compte plus que les captures et les morts du joueur, avec ses tests. Le recalcul des citations est un geste du user, sur le poste puis en production (`.ai/gestes_prod_8_3_0.md`, section C). |
| 2026-11-30 | **[divers] Signalements des agents du plan du 24 novembre non repris à la clôture** — traité (plan du 29 novembre, D.5, D.4, E.3, D.1, D.3, E.4, C.1, C.4, E.8) : statut `already_filled` au lieu de « no_film » pour le rejeu des événements d'un match déjà rempli ; compteur des coups d'envoi branché à l'insertion réelle au registre ; journal du catalogue de cartes avec contexte ; pool de jetons découpé sous 500 lignes ; étape de démarrage « comptes » retirée ; anciens noms retirés des deux gardes ; un seul hook de largeur ; vie d'une bulle de réplique étirée au-delà de la vitesse 1 (elle durait 0,65 s à l'écran à 4×) ; `chatter-build` se lance déjà par `go run` dans la documentation. Le bouton épinglé grisé sur un rejeu sans réplique est le comportement voulu (testé). La mesure de la mémoire des voix reste aux contrôles à l'écran (registre du 2026-11-25). Les fixtures HTML au pseudo du mainteneur : entrée retirée par le user (D-2). |
| 2026-11-30 | **[commentaires] Commentaires du code périmés (regroupés)** — traité (plan du 29 novembre, E.7) : recherche sur les messages des gardes contre leur code ; cinq erreurs corrigées dans sept gardes (types du décodeur nommés d'après un ancien paquet, chemin et nom de la façade, deux comptes périmés, une clé de chemin prise pour un dossier). Le garde visé à l'origine n'a jamais été identifié avec certitude : la liste relue est celle des sept gardes. |
| 2026-11-30 | **[match/contrat] Restes de la page du match et du contrat relevés par le plan du 24 novembre** — traité (plan du 29 novembre, B.1) : `MatchHistoryService.dataAdapter` supprimé ; `raw_json.medal_name` RESTE écrit (lecteur de production : la clé du rejeu des événements ; l'arrêter doublerait les médailles) ; `LookupMedalMetaByName` et `mapMatchSummaries` ont un appelant et restent ; le pied de grille d'une colonne sans valeur est vide au lieu de « 0 » ; snapshot de surface du contrat à jour. |
| 2026-11-30 | **[match/objectifs] Séries temporelles des éliminations liées à l'objectif** — traité (plan du 29 novembre, B.3, décision du user D-21) : une courbe par période des éliminations liées à l'objectif divisées par le nombre de matchs où elles sont mesurées (calcul serveur ; aides du VIP à part) et six totaux en tuiles de cumul, sur Séries temporelles, Sessions et Escouade (un seul calcul serveur, une seule liste de colonnes). Le début de semaine glissait d'une semaine les années où le 4 janvier est un dimanche (2026) : corrigé dans le helper partagé. À juger à l'écran (artefact des vérifications). |
| 2026-11-30 | **[boot/auth] Pool de jetons : trois restes de la revue du démarrage** — traité (plan du 29 novembre, D.1) : un retrait de consentement fait pendant une reconnexion est pris en compte et prime sur la source lue avant la résolution (ADR 0038) ; le plafond est relu à l'installation d'un compte résolu en fond ; les deux tests instables avaient deux causes (registre de débit conservé d'une répétition à l'autre ; tampon de journal lu pendant que la boucle de fond y écrit), corrigées, `-race -count=20` vert. |
| 2026-11-30 | **[tests/poste] Tests qui échouent ou dépassent leur délai sur le poste du développeur** — traité (plan du 29 novembre, E.5) : le test du rejeu réel lit le fichier compressé ; les deux gardes de confidentialité ne balaient que les fichiers suivis par git (le poste en voyait 47 + 3 que git ne suit pas) ; `encountersFormat` ne balaie `src/` qu'une fois. La lenteur sous charge de l'ensemble des gardes web est une entrée neuve. |
| 2026-11-30 | **[rejeu] Restes de la piste rejeu du plan du 24 novembre** — traité (plan du 29 novembre, C.1) : commentaire des bots antagonistes juste, « 58 clés » du schéma corrigé, deux copies du hook de largeur réunies, ligne retirée de la liste datée du garde. |
| 2026-11-30 | **[contrat] `scoreActions[].target` servi sans lecteur** — écarté (plan du 29 novembre, B.2, décisions D-9 et D-21 du user) : le champ est produit par le décodeur ; la règle 18 exclut les champs du document de rejeu que le décodeur produit. Aucun code. |
| 2026-11-30 | **[hygiène/gardes] Gardes figées sur 2026 et processus lancés hors garde** — traité (plan du 29 novembre, E.1, E.2, E.3) : les gardes de CHECKPOINT et de cadence par minute acceptent toute date AAAA-MM-JJ valide ; la garde « tout enfant naît par childproc » couvre `pkg/` et la sauvegarde restic de `pkg/duckdbbackup` passe par le helper (D-11) ; le journal du catalogue de cartes reçoit le contexte. |
| 2026-11-30 | **[sync/h5] Deux restes de l'abandon du correctif des matchs Halo 5 incomplets** — traité (plan du 29 novembre, D.6) : le `DELETE` de `highlight_events` passe par `persist.EventSurfacesPersister` (surplus seulement) ; le commentaire de `capture.go` était déjà corrigé ; le commentaire voisin « tables sans index » (faux) est corrigé ; une assistance Halo 5 qui arrive entre deux passes n'est plus doublée. |
| 2026-11-30 | **[données/temps de jeu] Temps de jeu écrêté sur les matchs dont la durée au registre est fausse** — traité (plan du 29 novembre, A.2) : commande `levelup backfill-durations` (liste mesurée sans appel à l'API, puis relecture des statistiques auprès de Halo, écriture par `persist.KickoffPersister`, refus d'une durée relue qui reste trop courte). Le critère rejoué retrouve 20 matchs (18 par le dernier temps fort, 2 de plus par la longueur du rejeu), pas 35. La reprise sur le poste, puis en production, est un geste du user (`.ai/gestes_prod_8_3_0.md`, section C). |
| 2026-11-30 | **[match/équipement] Équipements « lâchés en mourant » sous-comptés dans la grille d'usage** — traité (plan du 29 novembre, C.7 ; F4.5 couvert ailleurs) : le lâcher à l'image de la reprise est corrigé dans le décodeur depuis la v1.5.0 ; les poses déployées se lisent comme dans le décodeur (la vie qui couvre l'image, sinon celle qui vient de s'achever, sinon la première du siège), donc l'« utilisé » du mur est le même sur la page du match et dans les Sessions. |
| 2026-11-30 | **[divers] Test instable sous charge des suites de l'audit (2026-11-17)** — non reproduit (plan du 29 novembre, E.6) : 250 passages verts de `TestBackfillRegistryNames_BaseTenueParUnAutreProcessus` (50 répétitions seul, puis 4 × 50 en parallèle avec trois autres suites). Reprise s'il échoue de nouveau : `.ai/REGISTRE_REPORTS.md`. |
| 2026-11-30 | **[base/temps forts] Temps forts « mode » en double, sans code, sur 76 matchs** — traité (plan du 29 novembre, A.3, décision D-8) : les huit lecteurs des temps forts « mode » ne lisent pas le code ; un test fige cette indépendance ; aucune écriture sur la base partagée. |
| 2026-11-30 | **[données/précision] Touches et précision lues par l'ancien appariement des tirs** — traité (plan du 29 novembre, G.3 ; F7.2 sans objet) : la table vide `match_weapon_hit_distance` est retirée par la migration `shared_drop_match_weapon_hit_distance_v1` (supprimée seulement vide, gardée avec un avertissement sinon) ; le code de l'ancien appariement n'existe plus (vérifié à l'étape 0) ; les deux replis ne sont plus au registre du décodeur, leurs constantes exportées sont dépréciées et leur retrait attend une v2 (registre). |
| 2026-11-30 | **[perf/notes] Les lignes d'objectif de l'équipe sont rechargées en entier à chaque passage post-sync** — écarté (plan du 29 novembre, A.8, décision du user D-21) : la lecture coûte environ 20 ms pour le joueur le plus chargé de la base du poste. |
| 2026-11-30 | **[unités] Les « mètres » de l'application sont des unités du jeu d'environ 3 m** — traité (plan du 29 novembre, C.5, G.7) : dix-huit constantes web renommées en unités du jeu (`_WU` ; deux grandeurs en vrais mètres gardent `_M`) ; la part « hors radar » de l'Emprise est recalculée sur le poste avec la régénération du parc (`backfill-killsource --force`, 1 462 films écrits, 0 erreur). Le serveur hébergé, sans films, garde ses anciennes valeurs (gestes). |
| 2026-11-30 | **[sync] Choisir jusqu'où remonter l'historique d'un joueur** — traité (plan du 29 novembre, B.4, décisions D-5 et D-21) : dans Réglages, fiche de synchronisation, par titre : « Tout l'historique », « Depuis le… » ou « Les … derniers matchs » ; même choix à la première synchronisation. Resserrer ne supprime rien, élargir relance le rattrapage de lui-même. Lue par le rattrapage V2, le delta, la première synchronisation, le rattrapage Halo 5 et le re-import de l'administration. Six constats de revue corrigés. |
| 2026-11-30 | **[fonds de carte/Relief] Ombrage du fond Relief : bords épais et baveux** — traité (plan du 29 novembre, C.2) : lissage et ombrage arrêtés aux ruptures de hauteur, bord net d'un pixel au pied (recette de Den, crédit gardé) ; coupe par étage et palettes inchangées ; à juger à l'écran sur plusieurs cartes. |
| 2026-11-30 | **[décodeur/rejeu] Libellés des médailles du rejeu : champ servi sans jumeau dans le document du décodeur** — sans objet (plan du 29 novembre, F5.1) : `MedalLabels` est déclaré dans le document depuis la v1.5.0 et n'est plus sur la liste des champs « servis seuls ». |
| 2026-11-30 | **[décodeur] Comparaison avec les parseurs voisins : ce qui reste après la v1.6.0** — traité (décodeur v1.7.0, F5.2) : les 98 noms d'options de variante du clone de libfilmshell (Den, MIT, crédité), chacun rejoué par son hachage contre le film ; `rules.options[]` publié ; 365 hachages nommés sur 409 (41 films), 9 hachages distincts sans nom (entrée neuve). Crédit à nuzzles fait le 2026-11-24. |
| 2026-11-30 | **[décodeur/drapeau] Grande bataille : 45 films sans calque de portages du drapeau** — traité (décodeur v1.7.0, F1.1, G.2) : le film de drapeau se reconnaît au script de mode déclaré dans son premier chunk (les rafales ne servent plus que de repli). Sur le parc, 236 films déclarent le script (190 reconnus avant), aucun faux positif sur les 1 221 autres ; sur 8 films, de 168 à 216 joueurs justes sur 226, erreur du temps de porteur de 1 333 s à 256 s. LevelUp passe les scripts du film au drapeau. |
| 2026-11-30 | **[décodeur/doc] README du décodeur : commande d'installation à `@v1.6.0`** — traité (décodeur v1.7.0, F6.1) : le README cite la version publiée. |
| 2026-11-30 | **[décodeur] Limites des calques neufs de la v1.6.x** — traité en partie (décodeur v1.7.0, F3.2, F3.3, F1.5) : gestes publiés à toute cadence (118 films et 29 160 gestes de plus), noms de réplique prouvés sur le build 1.11 (de 0 à 34 324 répliques nommées sur 35 325), compteurs de la lettre des zones dans `coverage.zones`. Restes (builds 1.9 et 1.10, accroupis et glissades, saut à 30 Hz, booléens du rechargement) : `.ai/REGISTRE_REPORTS.md`. |
| 2026-11-30 | **[décodeur/score] Points de bombe en Assaut : explosion reconnue, action sans nom** — écarté sur preuve négative (décodeur v1.7.0, F2.1) : aucun script d'Assaut multijoueur parmi les 548 tags de script de l'installation, donc aucun nom d'explosion ni de bonus ; rien publié ; le verdict « incomplet » reste juste sur les 8 films d'Assaut. Registre des reports. |
| 2026-11-30 | **[décodeur] Actions de score : verdict « lecture complète » faux en BTB et en Assaut** — traité en partie (décodeur v1.7.0, F3.1, F2.2, F2.3) : le genre 117 du build 1.11 est levé (37 trames arrêtées sur 12 films, deux films passent à « lecture complète », somme des actions égale au score de l'API pour 26 sur 26 et 24 sur 24). Arbre des actions d'avant le build 1.11 : abandonné en l'état (cause située dans le tir ; la correction essayée casse 3 listes prouvées sur 3 015). 34 Grandes batailles à drapeau : résultat négatif prouvé (aucun script d'évènements de mode dans l'installation). Le verdict « incomplet » reste juste sur ces films. Registre des reports. |
| 2026-11-30 | **[décodeur/marqueurs] Nommer les états des marqueurs d'objectifs par la liste de cartographer** — traité (décodeur v1.7.0, F1.5) : le contrôle de la lettre des zones est intégré ; `coverage.zones` gagne marqueurs, lettres lues, lettres accordées et marqueurs sans rattachement (72 lettres sur 72 accordées sur 24 films de Bases) ; calque neuf `zoneMarkers[]` (lettre, équipe qui tient, équipe qui capture) ; lecteur des définitions d'emplacements identique au témoin de Den sur 47 films. Restes au registre. |
| 2026-11-30 | **[décodeur] Temps forts de type « mode » du film : ce qu'ils recouvrent** — reporté (décodeur v1.7.0, F2.4) : aucun film d'Extraction parmi les 1 457 rejeux du parc, rien à mesurer. Condition de reprise : un film d'Extraction (registre des reports). |
| 2026-11-30 | **[rejeu/drapeau] Porteurs du drapeau faux en grande bataille (au-delà de 8 sièges)** — traité (décodeur v1.7.0, F1.2) : le premier occupant d'un siège sans nom se nomme par l'entrée de l'entité (13 films, 80 prises ; de 147 à 157 joueurs justes sur 172, aucun juste devenu faux) ; un bot arrivé en cours de match range sa vie sous son identifiant. Six socles : défaut non reproduit (registre). Reste : deux films dont l'occupant est un bot sans nom (entrée neuve). |
| 2026-11-30 | **[rejeu] Écarts restants du gate du corpus à la montée du décodeur v1.3.9** — traité (plan du 29 novembre, G.5, décision D-23 du user) : les 19 témoins du manifeste remesurés sur la v1.7.x (19 ok au troisième passage) ; chaque écart instruit dans le film ; 29 décisions « sans effet » retirées du manifeste. Trois écarts acceptés par le user avec leurs filets, deux recherches au backlog (secours du drapeau, gestes sans index de joueur). « Zéro repli actif » n'est pas atteignable sur les films sans section d'identification. |
| 2026-11-30 | **[décodeur/véhicules] Cinq pièces montées publiées sans porteur, sur trois films** — traité (décodeur v1.7.0, F4.3) : la fusion des relais ne gardait pas la clé de la vie fondue ; corrigé. Restent deux pièces nées et détruites entre deux images-clés (compteur nommé). |
| 2026-11-30 | **[rejeu/gate] `replay-equiv` ne compare ni les joueurs du tableau des scores ni leurs stats** — déjà fait (plan du 29 novembre, G.1) : l'étape `scoreTimeline` de l'outil porte les joueurs du tableau des scores et leurs compteurs depuis la montée de la v1.6.1. |
| 2026-11-30 | **[décodeur/drapeau] Le compteur `carrierTeamUnknown` porte un nom trompeur** — traité (décodeur v1.7.0, F1.3) : nom neuf `flagNotNamedByTeam` ; l'ancien nom reste au schéma, déprécié, et s'écrit en double pendant la v1.x (un lecteur qui ignore le nom neuf ne lit pas 0). |
| 2026-11-30 | **[décodeur/projectiles] 33 collages de projectile sur un véhicule restent sans cible** — traité (décodeur v1.7.0, F4.4) : même cause que les pièces montées sans porteur ; sur trois films, collages résolus de 15 à 178, de 121 à 143 et de 20 à 58 ; les restants sont comptés par `coverage.projectiles.attach.vehicleUnpublished`. |
| 2026-11-30 | **[décodeur/répliques] Nom court des répliques sur les versions du jeu d'avant HI_1_12_0** — traité en partie (décodeur v1.7.0, F3.2) : décalage prouvé sur le build 1.11 (même son à L et L − 205, 294 couples sur 294, 57 films) ; garde de build ouverte ; les builds 1.12 et 1.13 sont inchangés. Builds 1.10 et 1.9 : aucune disposition commune prouvée (registre). |
| 2026-11-30 | **[décodeur/pistes] Une vie sans tracé : un joueur à 18 morts pour 17 tracés de vie** — traité (décodeur v1.7.0, F4.1) : un corps créé après la dernière image-clé sortait de la bande des slots ; la bande se prolonge jusqu'à la dernière création lue. Sur le parc, 88 morts sans vie dans 65 films : 18 par ce défaut (corrigé), 70 par un corps dont le film n'écrit aucune position ; ceux-là restent comptés par `coverage.tracks.bodiesWithoutPosition`, sans vie publiée (accord du user, D-22). |
| 2026-11-30 | **[décodeur/journal] « Vies publiées sans identité » : une alerte sur 4 films du banc sur 13** — traité (décodeur v1.7.0, F4.2) : 1 466 vies sans nom au parc, toutes dans 5 films sans section d'identification (état normal du format) ; l'alerte devient un avertissement qui nomme la cause dans ce seul cas. Côté LevelUp : entrée neuve. |
| 2026-11-30 | **[décodeur/tests] Les jeux d'entrées figés ne portent pas les canaux neufs** — traité (décodeur v1.7.0, F5.3) : cinq canaux figés pour les 8 builds de test (40 fichiers), un test par canal rouge si la lecture est coupée ; plafond des fixtures de contrat relevé à 11,5 Mio. Les gestes restent hors des jeux (entrée neuve). |
| 2026-11-30 | **[décodeur/corpus] Le contrôle du corpus compte les socles toutes familles confondues** — traité (plan du 29 novembre, G.1b) : le décodeur publie `coverage.padDating.families` et `coverage.groundWeapons.families` (somme des familles égale au total, vérifiée sur les 19 témoins) ; le gate les affiche en neutre sans les juger (ils ventilent des totaux déjà jugés). `groundWeapons.pads`, qui ne se partitionne pas, reste jugé. |
| 2026-11-30 | **[décodeur/drapeau] `gaugeReads` et les compteurs de rejet de la jauge ne sont pas sur la même base** — traité (décodeur v1.7.0, F1.4) : `gaugeReadsPlaced` s'ajoute à `gaugeWalkReads` ; l'égalité lues = publiées + écartées se lit sur le seul document (vérifiée sur un film à drapeau). |
| 2026-11-30 | **[décodeur/vitesse] La borne de fils est `Fils` plus 3 au plus** — traité (décodeur v1.7.0, F5.4) : `Fils` est partagé entre les voies, au plus `Fils` calculs simultanés ; sortie identique à l'octet à 1, 2, 4 et 8 fils, `-race` propre, temps à 4 fils +0,1 %. Écart de vitesse général de la v1.7.x : entrée neuve. |
| 2026-11-30 | **[décodeur/grammaire] Genres de message 13, 27, 93 et 117 : charges ouvertes build par build** — traité en partie (décodeur v1.7.0, F3.1) : genre 117 levé sur le build 1.11 ; genre 27 sur le build 1.12 laissé (3 trames sur 145 films, sous le seuil de cinq) ; 13 et 93 : rien à lever ; build 1.10 : voir l'arbre des actions (registre). |
| 2026-11-30 | **[décodeur/reprise du parc] `backfill-killsource` saute un film sur la seule révision de sa couche** — traité (plan du 29 novembre, G.4, G.7) : comparaison faite sur 30 films (tirs identiques, six films gagnent une vie, aucun n'en perd, placement identique sur 23) ; la reprise de la 8.3.0 passe par `--force` (1 462 films écrits, 0 erreur, sur le poste). L'entrée des révisions dans la clé de saut est une entrée neuve. |
| 2026-11-30 | **[décodeur/profils] Un film écarté du journal des morts : profil de build `HI_1_5_1` absent** — traité (décodeur v1.7.0, F3.4) : profil ajouté avec preuve sur le film (largeur de personnalisation de 1 868 octets, la seule qui ferme la table ; amorce de grenade de `HI_1_4_1`) ; le rejeu se publie, 25 joueurs sur 25 en équipe juste. |
| 2026-11-30 | **[décodeur/CI] Deux lots de CI de la brique frôlent leur délai** — traité (plan du 29 novembre, E.11 ; F5.5 couvert ailleurs) : les deux lots sont des lots de la CI de LevelUp ; mesure sur la CI de la release : 4 min 02 et 4 min 28 pour un délai de 10 min, rien à recouper. |
| 2026-11-30 | **[backlog] Section « 2026-11-23 — Découvertes du plan du backlog des 17 et 18 novembre »** — traitée (plan du 29 novembre, A.7, C.3, C.6, A.6, A.4, A.5, E.7). Colonnes mortes du registre des matchs : retirées par échange de table, 49 puis 46 colonnes, 2 050 lignes, mêmes clés. Scène du rejeu : dix rendus donnaient dix scènes neuves, zéro après. Corps supprimés sans mort : le fil n'écrit une ligne « mort » que si le film la prouve (compte à rebours, élimination nommée, santé à zéro) ; sur le parc, 405 lignes retirées sur 21 969, aucun frag touché. Durée de l'API : l'API finit environ 29 s après la fin du jeu sur 442 matchs, la durée dit la fin du jeu ; la fenêtre du score d'engagement se borne sur début plus durée (recalcul = geste du user). Notes sans temps de jeu : 44 lignes de bots sur 29 149 sur le poste, aucun joueur humain ; rien ne change, la requête est rejouée en production (gestes). Limite de la révision des notes : sur 20 matchs aux plus grands écarts de coup d'envoi, la note de performance affichée change sur 12 (4,6 points au plus) et le LUSR sur 5 ; la publication d'un rejeu ou la reprise des durées pose une marque « notes à rejouer » (écart de 5 s ou plus), rejouée une fois à la synchronisation suivante (ADR 0050 D-9). Libellé de garde-rail périmé : voir la ligne « Commentaires du code périmés ». |
| 2026-11-30 | **[backlog] Section « 2026-11-22 — Découvertes du décodeur v1.5.0, vague 2 »** — traitée (décodeur v1.7.0, F3.3) : gestes à toute cadence ; accroupis et glissades (6 films seulement annoncent ces états), saut à 30 Hz (91,9 % contre 50,9 %, limite de l'enregistrement) et booléens du rechargement (deux bits constants, deux sans vérité) : défaut non levable sur preuve, au registre. |
| 2026-11-30 | **[backlog] Section « 2026-11-22 — Découvertes du décodeur v1.5.0, recherches »** — traitée (décodeur v1.7.0 et plan du 29 novembre : F1.1, F1.2, F1.5, F1.6, F2.2, F2.3, F3.2, F3.5, E.9). Compteur des émissions jetées gonflé hors Drapeau : déjà corrigé en v1.6.0 (enregistreur à part pour la passe du verdict de mode). Coup d'envoi sur anciens builds : cause établie dans le film (première lecture d'horloge déjà entamée, 12 films) ; le coup d'envoi est le plus tardif des départs déduits de la même marche, de 0,3 à 0,4 s de plus sur ces films ; la borne de 32 lectures est éprouvée sans elle (sans borne, 138 films sur 148 passent après leur départ lu). Valeur de test de la cadence de 100 ms : remesurée sur l'horloge du jeu (34 819 ms contre 35 170 avant). Le reste renvoie aux lignes des entrées correspondantes ci-dessus. |
| 2026-11-25 | **[progression] Jalon « jours avec une précision d'au moins 50 % » atteint trop facilement** — écarté (décision du user du 2026-11-24, plan `.ai/PLAN_BACKLOG_2026-11-24.md`, D-13) : laissé tel quel, corriger retirerait des jalons déjà affichés. |
| 2026-11-25 | **[décodeur] Chantier décodeur à ouvrir (décision D-6 du plan)** — entrée chapeau retirée : chacun de ses points a sa propre entrée (score en Grande bataille et en Assaut, `replay-equiv`, écarts du corpus, marqueurs d'objectifs). |
| 2026-11-25 | **[données] Éliminations en double dans `highlight_events`** — traité (plan `.ai/PLAN_BACKLOG_2026-11-24.md`, A.1 et A.2) : le rejeu des événements, seul écrivain qui pouvait encore doubler, n'insère plus que le surplus ; une étape de migration (`shared_highlight_events_dedupe_v1`) a retiré 38 573 lignes en double sur la base du poste, sans toucher une ligne légitime ; un match n'affiche plus chaque élimination deux fois. Avant de déployer, compter la production en lecture seule (`.ai/gestes_prod_8_3_0.md`, B1). |
| 2026-11-25 | **[décodeur/rejeu] Éliminations dont un bot est l'auteur : à rouvrir côté LevelUp à la montée du décodeur v1.6.0** — traité (plan `.ai/PLAN_BACKLOG_2026-11-24.md`, C.4, `0a18f92fb4`) : les éliminations et les actions de score d'un bot sont désignées par place (le `xuid` devient facultatif), les lignes de bot se rattachent à leur place dans le fil et les bots reviennent dans les antagonistes. |
| 2026-11-25 | **[contrat] `combat_tab.nemesis_duels` servi vide et sans lecteur** — traité (plan `.ai/PLAN_BACKLOG_2026-11-24.md`, B.5, `c583d1eca3`) : `nemesis_duels`, son type et le bloc `team_tab.nemesis` du fichier de référence sont retirés ; contrat OpenAPI et types web régénérés. |
| 2026-11-25 | **[code mort] Fonctions d'analyse sans appelant de production** — traité (plan `.ai/PLAN_BACKLOG_2026-11-24.md`, B.5, `c583d1eca3`) : `ComputeAntagonistCounts`, `ComputeModeCategoryAverages` et la méthode `LoadMatchSummaries` (trois titres, plus la source d'historique Halo 5 qui ne servait qu'à elle) sont supprimées avec leurs tests ; `spawn_detection.go` l'était déjà (`87910a4602`). |
| 2026-11-25 | **[médailles du bouclier] Trois défauts P2 de la revue adversariale, non corrigés (consigne de release : P0 et P1 seulement)** — traité (plan `.ai/PLAN_BACKLOG_2026-11-24.md`, A.5, `775068f07c`) : les frags à temps égal se classent par identifiant (même résultat quel que soit l'ordre d'insertion) ; la révision `lu2` n'est posée que si le fil des morts et les équipes ont été lus ; la vue des médailles (v2) décide « dérivé » sur l'existence d'une passe et non sur une ligne de joueur. Relancer `levelup backfill-usage-summary` est un geste de production (`.ai/gestes_prod_8_3_0.md`, B2). |
| 2026-11-25 | **[boot/auth] Le démarrage attend la résolution du pool de jetons avant d'ouvrir le port** — traité (plan `.ai/PLAN_BACKLOG_2026-11-24.md`, D.2, `bf3718ed37`) : le pool est créé vide, les comptes se résolvent en tâche de fond et le port s'ouvre sans attendre ; sur un banc simulé à douze comptes, 665 ms avant et moins de 1 ms après (temps réel à relever au premier déploiement). |
| 2026-11-25 | **[sync/journal] Alerte « zero-insert prolongé » qui sonne à chaque cycle en prod** — traité (plan `.ai/PLAN_BACKLOG_2026-11-24.md`, D.3, `94723378ab`) : l'alerte sonne au franchissement du seuil puis tous les 48 cycles, non plus à chaque cycle ; l'avertissement de jeton de la mise en file n'est journalisé qu'une fois par épisode. |
| 2026-11-25 | **[sync/h5] Match Halo 5 rangé sans participants ni chronologie, jamais repris** — écarté (plan `.ai/PLAN_BACKLOG_2026-11-24.md`, D.4, décisions D-5 et D-13) : au plus 66 matchs sur 3 032 (2,2 %) sont touchés, surtout des parties à un joueur de 2015 et 2016, sur un jeu qui n'est plus joué, et une commande de reprise manuelle existe (`cmd/h5-events-backfill`). Deux défauts de code relevés au passage sont au backlog. |
| 2026-11-25 | **[archlint] Garde « tout enfant naît par childproc » sans objet sur les briques** — traité (plan `.ai/PLAN_BACKLOG_2026-11-24.md`, E.3, `ff05b2b2b5`) : défaut écarté : le balayage `libs/` de la garde est actif, il désigne les briques du cache de modules ; la garde est gardée et son commentaire corrigé. Le lancement de restic de `pkg/duckdbbackup` hors garde reste au backlog. |
| 2026-11-25 | **[match/objectifs] Éliminations liées à l'objectif sur la fiche de match** — traité (plan `.ai/PLAN_BACKLOG_2026-11-24.md`, B.3, `15f9300c3b`) : six colonnes d'éliminations liées à l'objectif s'ajoutent à la section Objectifs de la fiche de match, par mode (web seul : le serveur les servait déjà). Les séries temporelles sont au backlog. |
| 2026-11-25 | **[outillage] disk-hygiene supprime les worktrees enregistrés sous C:/t et les clones git à commits non poussés** — déjà fait (plan `.ai/PLAN_BACKLOG_2026-11-24.md`, E.1) : corrigé le 2026-11-22 (`84ec5ed295`) : le script n'efface jamais un dossier qui est, ou qui contient jusqu'à trois niveaux plus bas, un dépôt ou un worktree git, et journalise ce qu'il épargne (relu dans le script, non rejoué). |
| 2026-11-25 | **[décodeur/objectifs] Ordre de rotation des collines du Roi de la colline** — traité (plan `.ai/PLAN_BACKLOG_2026-11-24.md`, C.2, `83ace65640`) : le rejeu affiche une pastille « Collines A › B › C » (suite des collines jouées) et la prochaine colline quand un cycle complet s'est déjà répété ; emplacement à juger à l'écran. |
| 2026-11-25 | **[décodeur] Commandes et gestes du joueur : notes de bas de page de la fiche du rejeu** — traité (plan `.ai/PLAN_BACKLOG_2026-11-24.md`, C.3, `3a66f1936e`) : la fiche du joueur du rejeu (section « En passant ») montre un groupe « Gestes » : mêlée, lancers amorcés, accroupis, saut au bouton ; le contrat servi porte `gestures`. |
| 2026-11-25 | **[rejeu/interface] Rationaliser les réglages d'affichage du rejeu (calques et informations sur la carte)** — traité (plan `.ai/PLAN_BACKLOG_2026-11-24.md`, M.1 à M.4) : le panneau de réglages est refait sur la maquette validée par le user le 2026-11-24 (variante A, rubriques en onglets) : cinq rubriques, préréglages souples qu'on ajuste librement, « Mes vues », accès rapide épinglable, « Prendre le point de vue » depuis la fiche. Contrôle à l'écran dû (artefact des vérifications). |
| 2026-11-25 | **[rejeu/dégâts] Auteur d'un dégât lu sur l'index brut du film** — déjà fait (plan `.ai/PLAN_BACKLOG_2026-11-24.md`, 0.2) : l'arme d'une touche se cherche sous le tireur publié depuis le décodeur v1.6.0 ; sur le parc régénéré, 86,6 % des touches ont une arme avant et 89,5 % après, et les touches sans tireur passent de 79 457 à 1 419 (annexe de mesures du décodeur, relue, non remesurée). |
| 2026-11-25 | **[rejeu/killfeed] Zone de callout du tueur dans le killfeed** — déjà fait (plan `.ai/PLAN_BACKLOG_2026-11-24.md`, C.1) : livrée en 8.2.0 ; le fil affiche depuis le lieu de la victime, par décision de la refonte de la page du rejeu. |
| 2026-11-25 | **[rejeu/schéma] Deux films du parc avec des faits d'un ancien schéma** — sans objet (plan `.ai/PLAN_BACKLOG_2026-11-24.md`, 0.2) : les deux matchs cités n'ont plus rien sur le poste (ni rejeu, ni film, ni faits) et les 1 455 rejeux du poste sont tous au schéma 127. |
| 2026-11-25 | **[films/prod] Le calcul des frags archive chaque film téléchargé sans lire le réglage « archiver les films »** — traité (plan `.ai/PLAN_BACKLOG_2026-11-24.md`, D.1, `a1990f6270`) : le calcul des frags n'écrit plus rien dans l'archive des films (le « relais » d'archivage, qui n'évitait aucun second téléchargement, est retiré) ; le site hébergé n'archive plus les films par défaut (capacité `ArchiveFilmsByDefault`) et l'application Windows continue d'archiver. Reste au déploiement : lire deux clés du fichier de réglages du serveur, puis retirer la purge horaire (`.ai/gestes_prod_8_3_0.md`, A1 à A3). |
| 2026-11-25 | **[hygiène/tests] Trois noms de tests portent encore un pseudo de joueur** — traité (plan `.ai/PLAN_BACKLOG_2026-11-24.md`, E.4, `389c8731ca`) : trois noms de tests sont renommés avec leurs 13 lignes de la référence des tests. |
| 2026-11-25 | **[backlog] Puces de la section « 2026-11-23 — Découvertes du plan du backlog des 17 et 18 novembre »** — traité (plan `.ai/PLAN_BACKLOG_2026-11-24.md`, pistes A à E) : écriture concurrente du catalogue de cartes (A.6 : un accès refusé sur le verrou est un verrou tenu ; l'instabilité d'origine n'a pas été reproduite, cause déduite) ; ordre instable des « rencontres » (B.2) ; trois points du coup d'envoi (A.4) ; match « film absent » alors que son film est archivé et coup d'envoi après la fin du match (A.3 : marque retirée des films complets, 34 sur 616 ; fenêtre du match bornée) ; avertissement de mise en file (D.3) ; `medal_name` du contexte du match (B.5, l'écriture dans `raw_json` reste au backlog) ; doc de `replay-corpus-gate` (E.2) ; garde des jetons figé sur 2026 (E.3) ; fichiers au-dessus du seuil et quatre mesures de largeur du rejeu (C.5) ; test au nom de fichier à octet nul : **déclaré introuvable** (E.3, non reproduit sur ce poste ni localisé dans le dépôt). |
| 2026-11-25 | **[backlog] Puces des sections « 2026-11-22 — Découvertes du décodeur v1.5.0 » (vague 2 et recherches)** — traité (plan `.ai/PLAN_BACKLOG_2026-11-24.md`, B.4, E.2, F.1) : tableau « Impact des coéquipiers » par session (B.4 : bloc non publié sans équipe alliée lue, colonne de match à 44 px au moins, à juger à l'écran, sept ré-exports sans lecteur retirés) ; en-tête faux de `cmd/killsource` (E.2) ; voisinage des pièces montées (F.1 : sur le parc au schéma 127, 2 619 pièces montées, 2 614 porteurs lus dans le film, 0 à plus de 15 m, repli par voisinage jamais déclenché). |
| 2026-11-25 | **[backlog] Puce de la section « Confidentialité du dépôt public (2026-11-23) »** — traité (plan `.ai/PLAN_BACKLOG_2026-11-24.md`, E.5, `3fe2325280`) : `seed-demo --emit-manifest` n'écrit plus l'identifiant réel du joueur source : champ retiré de l'émission et des deux manifestes, aucun code ne le lisait. |
| 2026-11-23 | **[outillage] `scripts/disk-hygiene.ps1` : contrôle « fusionné » vers une branche disparue** — traité (plan `.ai/V8.3/PLAN_BACKLOG_2026-11-18.md`, K.3) : base résolue (amont de la branche courante, sinon branche par défaut du dépôt), paramètre `-BaseRef`, « base introuvable » journalisé sans arrêt. |
| 2026-11-23 | **[rejeu/cadres] Rangée de fiches et colonne qui oscillent au seuil de largeur** — traité (plan du 2026-11-18, C.1) : marge de 24 px entre « la rangée tient » et « elle ne tient plus », même marge pour l'emplacement du score. |
| 2026-11-23 | **[rejeu/cadres] Plein écran du navigateur laissé actif après le retour au Standard** — traité (plan du 2026-11-18, B.3) : la sortie d'un Plein cadre né du geste rend le plein écran natif par tous les chemins ; un plein écran refusé ou absent ne bloque plus le geste suivant. |
| 2026-11-23 | **[rejeu/fiche] La fenêtre de fiche relit tout le lobby à chaque changement de joueur** — close sur mesure (plan du 2026-11-18, D.6) : la lecture des séries coûte 2,2 à 4,3 ms en médiane, 13,4 ms au pire, sous le seuil de 50 ms ; rien à corriger. |
| 2026-11-23 | **[rejeu/fiche] Clé de liste par nom d'arme dans « Tirs et dégâts »** — traité (plan du 2026-11-18, D.2) : une ligne par nom d'arme, familles de même nom additionnées, clé de la première famille du groupe. |
| 2026-11-23 | **[rejeu] Soupçons de la relecture finale, non démontrés** — les huit sont statués (plan du 2026-11-18) : orientation Auto dépendante du match précédent et pendant un export, démontrée et corrigée (C.2) ; horloge de la barre en pause, test qui passe (C.3) ; lâcher daté à fin de vie + 2, 0 cas sur 28 540 lâchers, non traité (D.5) ; deux scores à l'instant, un seul score (D.7) ; barre d'une ligne sur écran étroit (M.2) ; rareté d'une médaille à l'ordre des langues fixe (G.3) ; réapparitions comptant une vie d'avant le match (D.1). |
| 2026-11-23 | **[rejeu/fiche] Cinq cotes de l'ancien gabarit de fiche sans lecteur** — traité (plan du 2026-11-18, D.4) : `GABARIT_NORMAL` retiré, une cote nommée pour le corps du bloc « À l'instant », garde-rail contre son retour. |
| 2026-11-23 | **[tactique/orientation] La Tactique et « Occupation du terrain » ne suivent pas l'orientation « Auto » du rejeu** — traité (plan du 2026-11-18, C.4, décision D-3) : les deux vues appliquent l'Auto sur leur propre zone ; un choix retenu pour la carte prime. |
| 2026-11-23 | **[rejeu] Point de vue du rejeu gardé d'un match à l'autre** — traité (plan du 2026-11-18, B.2) : le point de vue est rangé avec son match et repart de zéro. |
| 2026-11-23 | **[rejeu/fiche] « Suivre » un joueur et « Seul » sur un autre à la fois** — traité (plan du 2026-11-18, B.1, décision D-2) : « Seul » éteint le suivi d'un autre joueur, et suivre un autre joueur lève « Seul ». |
| 2026-11-23 | **[rejeu] Nom de grenade de repli écrit en français dans la logique** — traité (plan du 2026-11-18, D.3) : « rang N » passe par les dictionnaires, en français et en anglais. |
| 2026-11-23 | **[rejeu/médailles] Événements de médaille du contexte du match : trois champs sans lecteur** — traité (plan du 2026-11-18, G.1, décision D-7) : `medal_label`, `medal_description`, `medal_image_url` et `medal_name_id` retirés, `MedalImageURL` retiré des trois adaptateurs de titre ; reste `medal_name`, voir la section du 2026-11-23. |
| 2026-11-23 | **[rejeu] Médailles du fil du rejeu pour un titre à planches d'images** — traité (plan du 2026-11-18, A.3) : le fil et les pastilles dessinent une médaille depuis une découpe de planche, comme la fiche. |
| 2026-11-23 | **[rejeu] Clé de requête du contexte du rejeu sans la langue** — traité (plan du 2026-11-18, H.4) : `queryKeys.matchReplayContext` porte la langue. |
| 2026-11-23 | **[web/couches] Garde-rail des couches : périmètre et faux négatifs** — traité (plan du 2026-11-18, H.1 et H.2) : le garde-rail balaie `components/`, `lib/` et les `.ts` de `features/`, reconnaît un nom d'événement non littéral et `case 'Escape'` ; treize composants migrés vers le mécanisme commun, sept exemptions datées. |
| 2026-11-23 | **[sécurité] Jetons : `haloTokensForDrain` prend le premier jeton valide** — traité (plan du 2026-11-18, E.1 et E.2) : le jeton vient de la source de lecture publique de la mise en commun ; sans compte consentant, erreur typée journalisée, sans conseil de recapture ; garde-rail dans `internal/api/wire`. |
| 2026-11-23 | **[rejeu] Régénération du bureau : fichier tactique d'un rejeu au film expiré** — traité (plan du 2026-11-18, F.8, décision D-5) : la file reprojette, sans film, le fichier tactique périmé ; le contrôle de péremption ne lit que l'en-tête (0,25 s au lieu de 27 s pour 1 455 fichiers). |
| 2026-11-23 | **[tests/durée] Paquet DuckDB : migrations neuves indirectes** — traité (plan du 2026-11-18, S.4) : les cinq sites qui partaient d'un fichier joueur absent reçoivent la base migrée copiée ; le garde-rail reconnaît `GetOrOpen` et une fonction de migration prise en valeur. |
| 2026-11-23 | **[web/couleurs] Contrôle des couleurs : entrées mortes de la liste des fichiers autorisés** — traité (plan du 2026-11-18, K.1) : trois entrées retirées (et non deux), test « chaque chemin de la liste existe ». |
| 2026-11-23 | **[données] Escouade : tous les comptes d'un coéquipier inconnus** — traité (plan du 2026-11-18, G.2, décision D-4) : les trois taux par minute sont facultatifs, « inconnu » sans match retenu. |
| 2026-11-23 | **[fonds de carte] Limites du rempart contre les chemins du poste** — traité (plan du 2026-11-18, K.2) : racine d'installation connue retirée en plus du motif, dossiers à point et à espaces reconnus, garde-rail étendu aux partages réseau et aux chemins Unix hors dossier personnel. |
| 2026-11-23 | **[rejeu] Compteur des rejeux illisibles** — traité (plan du 2026-11-18, G.4) : un fichier tactique illisible a son compteur et son message. |
| 2026-11-23 | **[rejeu] Rejeu à la demande : restes de la relecture du 2026-11-17** — traité (plan du 2026-11-18, F.1 à F.7 et F.9) : garde des jetons en liste blanche, demande reprise revalidée, contrôles d'état avant un nouvel essai, film retiré après un échec définitif, capacité limitée au bureau et au développement non exposé, bouton absent quand le jeton demande une reconnexion, jeton refusé retenté avec un jeton frais ; verdict « film absent » de la synchronisation mesuré (0 match sur 251 vus moins de 5 minutes après leur fin) : défaut écarté, fenêtre de 5 minutes posée côté clic seulement. |
| 2026-11-23 | **[web/couches] Accessibilité des menus** — traité (plan du 2026-11-18, H.3) : le sélecteur de média écoute Échap par le mécanisme commun ; les menus d'expérience et de vue annoncent leur état ouvert. |
| 2026-11-23 | **[archi] `bootstrap_service.go` au-delà du seuil de taille** — traité (plan du 2026-11-18, K.5) : trois blocs déplacés sans renommage, fichier sous 500 lignes. |
| 2026-11-23 | **[rejeu/horloge] Coup d'envoi estimé depuis l'API : décalé de l'horloge du film** — traité (plan du 2026-11-18, piste T, ADR 0050) : une définition, une résolution (film, puis estimation de l'API, puis inconnu), une écriture, une commande `levelup backfill-kickoff`. Reste à faire au premier démarrage de la version : le rattrapage du parc, voir `.ai/REGISTRE_REPORTS.md`. |
| 2026-11-23 | **[rejeu] Barre de lecture en surimpression en Cinéma et en Plein cadre** — traité (plan du 2026-11-18, M.1 à M.3, choix B + C du user) : barre sur deux lignes quand la frise n'a plus sa largeur minimale, barre fine et translucide posée sur le plan au Plein cadre. Contrôle à l'écran du user dû avant `main`. |
| 2026-11-17 | **[tests/durée] Paquet `internal/platform/duckdb` au-delà de son budget** — traité : base migrée copiée par test, 1 259 tests réussis, 2 sautés, 191 s ; garde-rail contre la migration neuve dans les tests. |
| 2026-11-17 | **[tests/local] `internal/platform/duckdb` dépasse 300 s sous `-tags=integration` en local** — doublon de l'entrée « Paquet `internal/platform/duckdb` au-delà de son budget » (même paquet, même symptôme). |
| 2026-11-17 | **[tactique/disque] Compresser les fichiers tactiques `rasters/*.json`** — traité : écrits et lus en `.json.gz` ; l'ancien `.json` n'est plus lu et est supprimé à la réécriture et par les purges. |
| 2026-11-17 | **[perf/rejeu] Probabilité de réapparition : tous les calques tactiques de la carte relus à chaque ouverture d'un rejeu** — traité : cache par fichier, relu quand la date ou la taille change (39 fichiers : environ 320 ms sans cache, 3 ms avec). |
| 2026-11-17 | **[rejeu] Générer à la demande un rejeu absent** — traité pour l'application de bureau et le poste de développement ; l'instance hébergée garde son action d'administration. |
| 2026-11-17 | **[web/couches] Fermeture des couches par Échap ou clic dehors : migrer les 17 écrans restants vers le hook partagé** — traité : 12 écrans migrés vers le mécanisme commun, 5 exemptés avec une raison datée dans le garde-rail. |
| 2026-11-17 | **[web/couleurs] Reliquats du garde-rail des couleurs** — traité : 19 marqueurs sans effet retirés, dégradés et ombres en couleur nommée refusés, marqueur sans effet refusé. |
| 2026-11-17 | **[rejeu/gate] Témoin `f75e7053` hors d'atteinte du gate du corpus** — traité : remplacé par `0a247154` dans `config/replay_corpus.toml`. |
| 2026-11-17 | **[docs/adr] ADR 0024 (LUSR v2) en partie périmée** — traité : 500 itérations, limites 4 à 6 marquées livrées, liens rétablis, amendement daté. |
| 2026-11-17 | **[fonds de carte] Carte Forge au maillage de navigation illisible : comprendre pourquoi** — close : aucune carte concernée, les 92 maillages du poste se lisent. Thunderhead et Thunderhead Heavies : close, la carte ne publie aucun maillage (vérifié le 2026-11-17) ; textes corrigés. |
| 2026-11-17 | **[décodeur] Règles de la variante : délai de retour du drapeau absent du parc** — close : le champ naît au schéma 125, le parc mesuré était au 124. |
| 2026-11-17 | **[rejeu/postures] Le document de rejeu porte déjà les sprints et les sauts** — textes corrigés le 2026-11-17 ; l'affichage est un item de la refonte de la page du rejeu (section « Gestes » de la fiche du joueur). |
| 2026-11-17 | **[rejeu/médailles] Médailles absentes du rejeu dans 11,9 % des matchs** — rattachée le 2026-11-17 à la refonte de la page du rejeu : les médailles du fil et de la fiche se liront dans le document de rejeu. |
| 2026-11-16 | **[rejeu] Croix des vraies morts sans cause** (8.2.1) : la croix se pose quand le film prouve la mort (lâcher de commande ou compte à rebours du joueur, de -2 à +6 images) ; mesure sur les 1 455 rejeux : 0 croix à une fin de manche, 0 à la fin du match, accord avec la feuille 99,3 / 100 / 99,5 %. |
| 2026-11-16 | **[campagnes] Défis de l'axe Objectif : départ non mesuré, Halo 5 sauté par capability au recalage, étapes notes et campagnes indépendantes** (commit 2b507b8c77, release 8.2.1). |
| 2026-11-15 | **[logs] Avertissements répétés pendant un long recalcul** (plan `.ai/PLAN_COMPLEMENTS_V8_2_0_2026-11-14.md`, étape 1) : un dépassement de seuil du writer ou d'une lecture se dit une fois par épisode (franchissement, second seuil de 30 s, libération avec durée et lectures retenues), repli du solveur LUSR résumé en une ligne par rejeu avec sa cause, pannes 5xx des services Halo en une ligne par passe, 429 absorbés en INFO. |
| 2026-11-15 | **[web/couleurs] Infobulle `info-tooltip` au focus clavier seulement, garde-rail de couleurs étendu** (même plan, étape 5) : couche globale des infobulles (survol et focus clavier, visibles en partage d'écran), `ring-offset`, `outline`, `decoration`, `accent`, `caret` et portée de `color-allow` ; reliquats au backlog. |
| 2026-11-15 | **[kpi/notes] Vie d'un Spartan à 229 points, note de performance des modes à objectif** (plan `.ai/PLAN_COMPLEMENTS_V8_2_0_2026-11-14.md`, étape 7, branche `feat/c820-note`) : mesure sur 1 614 films (compteur « dégâts subis », 229 dans 99,6 % des vies sans recharge de bouclier, 230 dans 0,4 %), `games.DefaultEffectiveHpToKill` et `effective_hp_to_kill` à 229, aide FR/EN ; note à objectif (paquet `internal/sync/objectiveblend` : moyenne symétrique du combat, de l'objectif et du soutien de l'équipe, rangs à mi-rang contre l'historique du joueur dans la famille de mode), métrique `objective_participation` retirée ; `PerformanceScoreRev` et `LUSRRev` montées ensemble (un seul recalcul, test D-14), ADR 0047 et 0006 amendées, notes de version et changelog FR/EN avec les écarts mesurés (médiane +0,6, 90e centile 11,8, 32 % de paliers changés, après le repli de famille du soutien). |
| 2026-11-15 | **[rejeu] « Seul » et « Masquer » sur tous les calques** (plan `.ai/PLAN_BACKLOG_2026-11-15.md`, lot 4, branche `feat/bl1115-killfx`) : règle du user (tout ce qui appartient au joueur suit la fiche, le décor reste) ; quatorze calques ou éléments branchés sur un prédicat unique (`ownershipShown`), dont les effets de mort par tueur ET victime ; inventaire `.ai/V8.3/annexes_backlog_1115/calques_seul_masquer.md`. |
| 2026-11-15 | **[analysis] Cadences par minute par `analysis.PerMinute`** (plan `.ai/PLAN_BACKLOG_2026-11-15.md`, lot 1, branche `feat/bl1115-minute`) : quatorze sites (et non six) migrés dans `analysis`, `service` et `sync`, valeurs identiques au bit (témoins avant/après en assertions), garde-rail AST `archlint/no_inline_per_minute_test.go` à allowlist vide. |
| 2026-11-14 | **[release] LevelUp 8.2.0** (plan `.ai/PLAN_V8_1_2_2026-11-09.md`, branche `release/v8.2.0`) : plan 8.1.2 exécuté (tous les points du backlog du 2026-11-09 sauf 17, 18, 24 et 25 : barre latérale, volet des référentiels, sélecteur de dossier, zone du tueur au killfeed, FDA nette, alertes localisées, notes des matchs non convergents, icônes du jeu, nettoyage de l'installeur, licences et identités fictives ; PR #181, #183, #184, #185, #186, #187, #189, #190), correctif 8.1.2 de synchronisation intégré (#193) ; plan d'architecture en 8 étapes (suppressions, interrupteurs, écritures, couche HTTP, stockage, multi-titre, front, clôture ; PR #191, poussé sur la release pour le reste) ; briques consommées comme modules publiés (`github.com/JGtm/...` en v1.0.1, `libs/` et `go.work` supprimés, paquet `internal/briques` ; PR #194, #201, #202, puis montées en v1.1.0 par la #205 et au décodeur v1.3.6 par la #207) ; rejeu à 30 images par seconde (#190, #207), rejeux compressés (#199), lecture complète des paquets du film (#198), fil filtrable, fiche en panneau et Mainmise (#200), destructions de véhicule et occupants tués (#203), fonds de carte tenus par le maillage de navigation (#205), alertes de sécurité des dépendances (#206). Relecture finale par trois relecteurs sans le plan : 0 P0, 0 P1, 3 P2 corrigés. Restent les gestes du user : contrôles à l'écran, fusion vers `main`, gestes de production. |
| 2026-11-08 | **[archi] Décodeur de film : brique `libs/film` publiable** (plan `.ai/PLAN_FIN_DECOUPLAGE_BRIQUE_FILM_2026-11-02.md`) : réorganisation protocole/exploitation, identifiants fictifs dans les fixtures, README/NOTICE/exemple, ADR 0043 amendée, revue adversariale close (branche `refactor/brique-film-publication`, PR vers `release/v8.1.0`). Reste : tag `libs/film/v0.1.0` (geste du user), lot 5 (jeton Spartan sur redirection, NOTICE gamefiles) et lot 6 (quatre dépôts dédiés) après le bureau et `main`. |
| 2026-11-08 | **[backlog] Lot du 2026-11-08** (plan `.ai/V8/PLAN_BACKLOG_2026-11-08.md`, branche `chore/backlog-2026-11-08`) : matchs exclus retirés du graphe de carrière et des composantes LUSR, rejeu LUSR complet en échec visible si une écriture est tenue ; moteurs servis par le provider de leur titre, profils `auth_only` écartés du recalcul de sessions, ratchet des slugs étendu à `cmd/` ; page Citations sans barre de filtres, noms sur deux lignes, erreur de règles remontée, citations réconciliées à chaque démarrage ; rafraîchissement OAuth par le dernier client ayant réussi (mémoire du processus) ; `reset-bitmasks` sur les constantes canoniques, relance de connexion gardée après succès, deux instruments sortis du corpus `gamefiles`. Clos sur preuve sans code, détail au §0 du plan : `weapon_resolver`, `match_bomb_stats`, `cmd/levelup` et étapes par titre, maillon de nom Halo 5, fixture `psa_index_repro`, lecture du précédent LUSR, filtre CI, `RunForDB`, passes CSR, première vérification de participation, `/tactical/maps`, banc Cliffhanger ; instruments `research` traités par la brique film. Revue indépendante du plan, relecture dédiée de l'authentification, relecture finale Opus. |
| 2026-11-02 | **[qol] Citations `.ai/` retirées des commentaires de code** (PR #134, entrée de backlog ouverte par la PR #127) : nettoyage fait, ratchet à plafond 0. Même PR : moteur des véhicules au mouvement dans le rejeu, tuile seule des sessions récentes. |
| 2026-11-01 | **[archi] Publication des briques : modules, README, tags** (plan `.ai/V8/PLAN_PUBLICATION_BRIQUES_2026-10-30.md`, PR #118 et #119 dans `release/v8.1.0`) : module `libs/haloapi` multi-jeu (`xblauth`, `infinite`, `halo5`, `xboxlive`, `haloapitest` ; clients Halo 5, UGC cartes, GameCMS et succès Xbox coupés en protocole / exploitation sans changement observable), README EN des trois briques, `example_test.go`, ADR 0043 ; tags `libs/{gamefiles,himap,haloapi}/v0.1.0` posés sur validation du user, `go get` vérifié hors dépôt. Reste : dépôts dédiés (entrée du backlog ci-dessus). |
| 2026-10-29 | **[archi] Découplage des briques D1, D2, D3** (audit `.ai/V8/AUDIT_DECOUPLAGE_BRIQUES_2026-10-27.md`, ADR 0041 et 0042) : `libs/gamefiles` + `libs/himap` reliés par `go.work` (PR #111), décodeur de film en module `libs/film` (PR #113), API Halo séparée en protocole et exploitation (PR #114) ; suites (gates locaux, ratchets, robustesse `haloapi`) en PR #117. |
| 2026-10-28 | **[i18n] N langues (ADR 0040)** : source unique `config/locales.toml`, manifests générés côté web et Go, libellés résolus par le serveur dans la langue de la requête, garde-rails des deux côtés ; fusionné dans `release/v8.1.0` avec la revue UI du 2026-10-28 (rangs déduits du code, défis reconnus dans une autre langue). |
| 2026-10-18 | **[données] Indicateur « données de compétence » des 157 matchs synchronisés du 25 au 30 mai** (plan `.ai/archive/V7.5/PLAN_BACKLOG_2026-10-16.md`, après E10, sur décision du user) : la donnée était en base (MMR d'équipe présent ; joueurs suivis concernés : JGtm 137 matchs, joueur_165 87, joueur_117 75, joueur_291 10, joués de nov. 2021 à mai 2026), seul le bit skill (4) manquait. `levelup reset-bitmasks` serveur arrêté, base sauvegardée avant (`data/backups/avant_reset_bitmasks_2026-10-18/`) : 157 lignes `match_registry` et 1 302 lignes `match_participants`, dry-run rejoué = 0, `levelup healthcheck` tout OK. Les bases locales étant copiées vers le VPS à la release, rien à faire en prod. |
| 2026-10-18 | **[déploiement] Recalcul des dérivés Halo 5, LUSR v2 de tous les joueurs, séquence d'après déploiement** (plan `.ai/archive/V7.5/PLAN_BACKLOG_2026-10-16.md`, E9, branche `feat/backlog-2026-10-16`) : (1) `levelup backfill --title <slug>` est honoré par `--engagement-scores`, `--citations`, `--citations-recompute-all`, `--composite-only`, `--lusr` (v2), `--perf`, `--assists-model` et `--compare-formulas` (un pilote et une table de passes remplacent six paires de boucles recopiées ; `--all` prend les profils du titre, `--csr`/`--shared-csr` refusent un autre titre, migrations de la base DU titre) ; sur Halo 5 les passes de citations répondent « non supporte » par la capability `citations.engine`, sans rien ouvrir ; `POST /backfill/start` prend un champ `title` (404 si le joueur n'est pas suivi sur ce titre), construit le moteur et le provider shared DU titre (`config.SharedProviderForTitle`, aussi utilisé par le replay LUSR de l'admin, qui passait le provider d'Infinite à un joueur Halo 5). (2) `POST /settings/sessions/recalculate` recalculait CHAQUE profil sur les bases du titre par défaut (titre vide) : un profil Halo 5 n'était jamais recalculé ; corrigé par profil, test rouge avant. (3) « Dates de paliers » : source `cmd/backfill_milestone_dates` (hors image de prod, décision au runbook). (4) Runbook : section « Post-deploy recomputes (v7.5) » (R1 à R10 : 157 matchs, dérivés Halo 5, LUSR v2 des deux titres, séquence film, sessions, accords du pool, re-seed de la démo), commandes et routes exactes. Rien n'est exécuté : geste du user. |
| 2026-10-18 | **[rejeu] Lot film : positions du coup fatal, score KOTH Lattice, Harvest, vies sans nom** (plan `.ai/archive/V7.5/PLAN_BACKLOG_2026-10-16.md`, E8, branche `feat/backlog-2026-10-16`) : (1) positions : la passe lit le journal fusionné par xuid (joueurs renommés), tient la dernière position dans la même vie, lit le siège du véhicule et place le tueur déjà mort à sa mort ; le contexte de mort lit la victime par la même lecture que `kill_positions` (source unique, tolérance de 0,5 m retirée) : tueurs sans position 1 476 -> 78 et victimes 1 028 -> 85 sur 233 films (22 535 frags), 2 contextes de mort sur 23 326 non placés contre 148 gagnés. (2) vies sans nom : 449 -> 15 sur les 36 films en cause (index des chunks hors table, chaîne de contradictions, corps de bot arrivé avant sa première déclaration), aucune vie nommée perdue sur les 2 660 films comparés. (3) score KOTH Lattice : une émission hors domaine (canal B non nul d'un slot d'équipe) remplaçait le point réel par 0 et le seuil de garde retenait un intervalle fusionné : `7de0b91d` rend 40 sans contradiction, `26602661` sans descente, 6 films changent de série, les autres KOTH inchangés. (4) Harvest : carte Forge, canevas `fo11_blank` prouvé par le level_id de la variante (426470249, unicité 1/1), catalogues à 85 cartes (bornes) et 131 (objectifs), `e449a696` et `99b8ba5c` cuisent (158 et 144 pistes, 0 vie sans nom). Révisions montées une fois : `objectives-2026-10-17`, `isolement-2026-10-17-positions`, schéma 99, `placement-2026-10-17`, `grammar-2026-10-18`, `killsource-2026-10-18`. Gate : `replay-corpus-gate` 19/19, 0 perte. Reste après la fusion (serveur arrêté, puis prod, le user prévenu) : `backfill-replay --only-existing`, `backfill-killsource`, usage-summary, `backfill-pad-tiers --force` ; contrôle visuel du user en lecture sur `7de0b91d` et `e449a696`. |
| 2026-10-17 | **[ui] Indicateur « Analyse en cours » (tuile + vue match)** (maquette validée le 2026-10-16) : pastille sur l'image de carte de la tuile, emplacements en attente (frags assistés, citations, rejeu), bandeau dans la vue match ; état donné par le serveur, rechargement tant que l'analyse court (`components/ui/analysis-pending-*.tsx`, `match-card-analysis-pending.tsx`). Fusionné dans `feat/v75`, publié avec la v8.0.0. |
| 2026-10-17 | **[perf/tactique] Chargement de la page Tactique : de 96 requêtes à 5 hors images** (plan `.ai/archive/V7.5/PLAN_BACKLOG_2026-10-16.md`, E7, branche `feat/backlog-2026-10-16`) : le chargement coûtait 2 requêtes par carte ouvrable (le calage `GET /tactical/{map}/background`, puis l'image `background.png`) en plus de 4 requêtes fixes, soit 96 pour 46 cartes. `/tactical/maps` porte désormais le calage du fond de chaque carte ouvrable (`calage_fond`, absent pour une carte sans fond figé ; même source que la route par carte ; panne journalisée sans arrêter la grille) ; la vignette lit le cadre du fond dans la carte (plus aucune requête de calage par vignette) et ne demande son image qu'une fois entrée dans le champ de vision, et seulement si la carte a un calage (hook `useVisibleUneFois`, même clé de cache que le plan principal). Repli de D-10 : pas de `<img loading="lazy">`, car un `<img>` n'emporte pas `X-LevelUp-Title` et l'API résoudrait le titre de la session. Restent 5 requêtes de données (4 fixes + le calage de la carte du plan) puis les images des vignettes visibles. Mesure établie par le code et un test à 46 cartes ; la mesure en navigateur (onglet Réseau, temps d'affichage) reste au contrôle visuel. |
| 2026-10-17 | **[dette/citations] Premiers frags du profil, capability des citations, maîtrise Carabine à impulsion** (plan `.ai/archive/V7.5/PLAN_BACKLOG_2026-10-16.md`, E6, branche `feat/backlog-2026-10-16`) : (1) `computeFKFD` lisait des colonnes absentes de `highlight_events` et avalait l'erreur : premiers frags et premières morts à 0 pour tous les titres ; il passe par le chargeur unifié des événements (repli sur le journal des frags pour Halo 5), `analysis.FirstBlood` et le nouveau `analysis.FirstDeath`, sur les matchs du joueur, Campagne exclue, erreur journalisée ; tests Infinite et Halo 5 rouges avant, verts après. (2) `citations.engine` passe à `supported` pour Infinite (TOML, repli de l'adapter, parité verte ; seul lecteur : la matrice des fonctionnalités admin). (3) Diagnostic de la maîtrise Carabine à impulsion absente de la page Citations : aucun défaut de code (ligne présente et active au seed et dans les copies à froid de la metadata, chaîne service/page rejouée sur copie, image suivie par git, les 32 maîtrises `weapon_kills:` du seed se résolvent) ; reste à lire l'état de la metadata de l'instance regardée (requête au journal du plan) et, au besoin, `levelup seed citation-mappings`. Storm : aucune citation ajoutée (l'équivalent Infinite est la Carabine à impulsion). |
| 2026-10-17 | **[dette] Dettes Go du plan du 2026-10-15** (plan `.ai/archive/V7.5/PLAN_BACKLOG_2026-10-16.md`, E5, branche `feat/backlog-2026-10-16`) : code mort supprimé avec ses tests et lignes de baseline (`FindMatchesMissingParticipantBits`, `loadAwardsForScoreboard`, `WithAwardsRepo`, `CachedHighlightEventsRepo`, `BatchBuilder.AddLUSRComponents`, paramètre `titleSlug` de `SquadUsualContexts` remplacé par `prestige.Deps.TitleSlug`, 14 réexportations de constantes) ; erreurs avalées journalisées avant la dégradation (libellés d'armes, image de carte, modes connus, nom de paire, assistances attendues) et `ApplyResolutionViews` remonte l'échec de `v_match_full` ; DDL de `v_match_full` en source unique `migration.VMatchFullViewSQL` + garde-rail archlint ; une requête abandonnée ne bascule plus en lecture live ni ne compte ni n'écrit d'ERROR sur la vue match ; garde de la Campagne étendu au registre lu sur fenêtre de temps (2 dispenses d'outils opérateur) ; `reset-bitmasks` sur `matchflags.BackfillParticipants`, mapper OpenSpartan honnête sur les médailles (`EventsLoaded` supprimé), `--title` sur 3 CLI et passage du slug à `backfill-killsource` ; `match_bomb_stats` exporté dans le snapshot (un cut ancien reste lisible) ; un ami suivi sans player DB est une absence et non plus une panne des extras. Reste : le bit skill de 157 matchs (geste de déploiement, runbook). |
| 2026-10-17 | **[data/LUSR] Le recalcul après exclusion d'un match utilisait encore LUSR v1** (plan `.ai/archive/V7.5/PLAN_BACKLOG_2026-10-16.md`, E4, branche `feat/backlog-2026-10-16`) : la v1 du LUSR est supprimée (batch, étape de post-sync, aperçu `levelup backfill --lusr --dry-run`, interrupteurs `LEVELUP_LUSR_V2_ENABLED` et `LEVELUP_LUSR_CANONICAL`, `RecomputeAfterARTRebuild`, tests v1). L'exclusion d'un match rejoue la chaîne v2 du joueur (sentinelle de reset puis rejeu ; l'écrivain partagé est pris par rafales courtes, jamais en continu) et la v2 saute les matchs `is_excluded`. Les 8 composantes (`lusr_component_history`, lues par Prestige, le profil et l'escouade), écrites jusque-là par la seule v1 donc figées depuis la bascule canonique, sont écrites par la v2 : même calcul, parité vérifiée valeur à valeur (275 valeurs identiques à 1e-12). Constat corrigé : la vue `match_skill_rank_latest` ne laissait pas la v1 masquer la v2 (`start_time` avant `written_at`), mais le graphe d'évolution (`match_skill_rank_latest_by_type`) servait bien les lignes v1. Mesure sur une copie à froid de JGtm (sauvegarde du 16/10) : composantes 7 137 lignes pour 1 028 matchs, dernière ligne du 18/07, 125 matchs notés sans composantes, puis après rejeu 8 011 lignes pour 1 153 matchs et 0 note sans composantes (rejeu complet 47 s'en 24 rafales). Reste : le simulateur de formules `levelup backfill --compare-formulas` (TrueSkill v1, n'écrit rien) est conservé. |
| 2026-10-17 | **[ops/arrêt] Séquence d'arrêt du serveur bornée sous le délai de Docker** (plan `.ai/archive/V7.5/PLAN_BACKLOG_2026-10-16.md`, E3, branche `feat/backlog-2026-10-16`) : `stop_grace_period: 45s` sur `levelup` et `levelup-demo` ; budget global de 40 s depuis la demande d'arrêt (5 s gardés pour la fermeture des bases), chaque phase d'attente prend la plus petite de sa borne et du budget restant, y compris `watcherDaemon.Stop`, `BatchQueue.Close`, `workerWG.Wait` et le gate (jusque-là non bornés ou hors chronomètre) ; `slog.WarnContext` nommant la phase qui dépasse ; `duckdb.CloseAll` toujours atteint. Séquence extraite de `main()` dans `cmd/server/shutdown.go` + `shutdown_budget.go`. Tests : budget sous la grâce lue dans `docker-compose.yml` (rouge prouvé sans la clé), phases bloquées, ordre HTTP, recalculs, écrivains, fermeture. Commentaire périmé (`stop_timeout=20s`) supprimé. |
| 2026-10-17 | **[sécurité/suites] Code Xbox redemandé après une connexion réussie, et vérification de participation en 503** (plan `.ai/archive/V7.5/PLAN_BACKLOG_2026-10-16.md`, E2, branche `feat/backlog-2026-10-16`) : (1) `XboxLoginPage` ne relance plus `start` sur `attempt_not_found` une fois la tentative autorisée (la rotation de session au succès rend l'ancienne tentative introuvable) et le sondage `useDeviceFlowStatus` s'arrête dès `authorized`/`provisioned` (prédicat `isDeviceFlowSucceeded`, `setup/queries.ts`) ; test Vitest rouge avant le correctif (5 sondages au lieu de 1). (2) `RequireMatchParticipation` : cache borné (4 096 entrées, le plus ancien sort) des participations CONFIRMÉES seulement, clé titre + xuid + match, ni `false` ni erreur mémorisés, 503 fermé conservé sur échec non caché (`api/wire/participation_cache.go`, câblé dans `MatchParticipation`) ; tests : 2 appels = 1 requête, clé, borne, bout en bout avec le middleware. La première vérification d'un couple reste soumise au budget de lecture. |
| 2026-10-17 | **[ci/durée] CI raccourcie de 49 à ~16 min, mêmes tests** (plan `.ai/archive/V7.5/PLAN_BACKLOG_2026-10-16.md`, E1, branche `feat/backlog-2026-10-16`) : suite Go de couverture en 6 lots sur 6 machines, chacun en `-p 1` (définition unique `.github/ci/go-shards.txt`, dernier lot = complément calculé, `grammar` coupé en deux par une liste nommée de tests lourds `-run`/`-skip`), job de fusion (contrôle 356 paquets sur 356, gate baseline, profils additionnés, ratchet de couverture : 81,0 % identique) ; second passage `internal/sync` supprimé ; Vitest en 3 lots fusionnés ; `concurrency` (runs périmés annulés sur les branches de travail, groupe propre au run sur `main`/`feat/v75`) ; filtre de chemins sur les branches de travail (base `feat/v75`) ; `-timeout` revenu à 600 s ; `make gate-push` à deux voies (film sans DuckDB en parallèle). Garde-rails archlint : lots et partition, contournement du filtre, concurrency, voie film sans DuckDB. Run de preuve 38979844734 : 15 min 39 s. |
| 2026-10-16 | **[sécurité] Durcissement de la surface exposée + restes de la démo** — audit adversarial (9 axes, 12 P0 / 17 P1 / 36 P2, `.ai/archive/V7.5/AUDIT_SECURITE_SURFACE_EXPOSEE_2026-10-15.md`) puis plan `.ai/archive/V7.5/PLAN_SECURITE_2026-10-15.md` (lots L0-L11, deux rondes de revue adversariale, recette, E2E) ; fusionné dans `feat/v75` (c6a72cf02). nginx de prod durci le 2026-10-15/16. Reste au déploiement de la v7.5 : V-3 (`data/demo_films/`), V-5 (unité de l'ouvrier), V-6 (limites mémoire après mesure). |
| 2026-10-16 | **[lot backlog du 2026-10-15] Campagne dans les lecteurs, vue match « lecture en échec », intégrité du registre** (branche `feat/backlog-2026-10-15`, plan `.ai/archive/V7.5/PLAN_BACKLOG_2026-10-15.md`, E1 à E6) : lecteurs de la Campagne de `sync`/`ops`/`cmd` statués et garde étendu (E2), dettes Go (temps canonique, `GET /squads`) (E3), raisons `<source>_unavailable` distinctes de `<source>_empty` (E4), colonnes d'intégrité de `match_registry` (E5), deux rondes de revue adversariale corrigées (E6.2a, E6.2b). Reste : fusion dans `feat/v75` (geste du user) et les entrées ci-dessus. |
| 2026-09-27 | **[lot backlog du 2026-09-26, fusion 3] Dérogations mortes du lint inter-features, musique d'intro du rejeu, niveau des fanfares de fin** (branche `feat/backlog-2026-09-26`, plan `.ai/archive/V7.5/PLAN_BACKLOG_2026-09-26.md`, lots A3 et A4). **Lint (5)** : 16 dérogations mortes retirées ; le script échoue désormais sur toute dérogation qui ne sert plus ; README des graphes corrigé (12 wrappers, `FirstBloodLanes` dans `components/charts/`) ; lint ajouté au job web de la CI (`1ea900034`). **Musique d'intro (7)** : les 3 dernières secondes de la montée de la piste `402178411`, résolution R = 3,19 s calée sur le coup d'envoi, −18 LUFS, jouée au clic sur « Lecture » ou « Recommencer » depuis le préambule, jamais à la reprise, au saut ni dans l'export. Au premier « Lecture » après un rechargement, l'intro attend son décodage et part avec un décalage borné par la durée du préambule (`6bac387b8`, `eb57ec3c2`). **Niveau des fanfares (suite de l'item 11)** : les trois fanfares de fin mesuraient −25 LUFS au lieu des −18 prévus (réduction stéréo du 28/08 faite après la normalisation). Remises à −18 LUFS par un gain linéaire, avec un garde-rail de niveau sur les échantillons PCM (`e93c19ed9`). Fins multi-équipes (6) : `[!]`, faute de donnée (entrée ci-dessus). Écoutes de l'utilisateur après la fusion. |
| 2026-09-27 | **[lot backlog du 2026-09-26] Musique de fin et son du rejeu, classement mondial, découpeur SQL, index ART de `match_skill_rank`, garde-rail d'exclusion de la campagne, mode démo hermétique** (branche `feat/backlog-2026-09-26`, plan `.ai/archive/V7.5/PLAN_BACKLOG_2026-09-26.md`, un exécutant Opus à la fois, deux relectures adversariales puis une ronde 2 sur les corrections : 8 constats en ronde 1, dont 2 P1, et 0 P1 en ronde 2). **Musique de fin (11)** : la conclusion échappe au plafond de 8 voix dans la page, comme dans l'export (`soundOccupiesVoice`, `a373539d9`). **Son au rechargement (12)** : le lecteur s'ouvre au premier clic ou à la première touche, ou dès l'affichage si le document a déjà reçu un geste (`useAudioUnlock`, `89f311191`) ; la cause était la lecture automatique. **Classement mondial (1)** : `ErrDrainTimeout`, 3 essais espacés de 30 s sans nouveau scrape, premier tir à +2 min (`cd47936fc`). **Découpeur SQL (3)** : cœur unique `migration.ExecScriptContext`, 3 copies supprimées, garde-rail AST (`edd0054d5`). **Index de `match_skill_rank` (2)** : les trois `idx_msr_*` sont retirés par une migration et par un soin convergent rejoué à chaque ouverture (MSR et PSA) ; ratchet étendu à `sync/schema.go` ; sonde, `repair_msr_index` et `indexcheck` supprimés ; critère D-4 amendé (relatif, `EXPLAIN ANALYZE`) ; copies réelles vérifiées (`7e9ef7c15`, `0b6c11f73`). **Exclusion de la campagne (4)** : garde AST multi-racines (83 lecteurs, 21 dispenses datées), 12 lecteurs corrigés ; les chiffres Halo 5 qui comptaient la campagne changent (`a9e2192ac`, `c61c60761`). **Mode démo (8)** : tâches de fond coupées et chemins d'état redirigés par le SEUL serveur démo (`config.LoadServer`), 4 mutations en 403 `demo_mode_forbidden`. La preuve de bout en bout sur le vrai checkout donne 0 écriture (`3de419efe`, corrections B-C1 à B-C10). Écoutes de l'utilisateur (11, 12) faites après la fusion. Découvertes versées en 6 entrées ci-dessus. |
| 2026-09-19 | **[hygiène] Lot compare / armes / frontières** (branche `feat/hygiene-compare-armes`, 4 commits `e4238dea6`→`aa1a8dc2c`, exécuté par Opus sous pilotage) — **A** champ `filters` de `CompareRequest` retiré (Go + `types.ts` ; le fragment OpenAPI manuel ne le déclarait déjà pas, `FilterContextInput` conservé : 7 autres consommateurs). **B** repli « échantillon croisé » SUPPRIMÉ — mais la prémisse du backlog était fausse : la branche n'était pas morte, elle était FAUTIVE. `GetCrossMatchSample` n'excluait pas la campagne alors que `GetLocalStats` le fait ; mesuré sur copie du shared Halo 5 : pour un B présent uniquement en coop campagne, `GetLocalStats` rend 0 ligne et l'échantillon croisé rend 1 match (stats de campagne servies sous un service record matchmade). Exclusion alignée ⇒ branche morte par construction ⇒ retrait complet (service, repo, port + noop, `domain.CrossMatchSample`, `IsLocalSample`/`is_local_sample` régénéré par Huma, 2 tests, 8 lignes de baseline). **C** `buildTopWeapons` des séries temporelles délègue à `topWeaponKillRows` (départage sur le libellé) ; garde-rail étendu au motif `WeaponID <` sans propriétaire ; changement assumé : une arme sans libellé résolu n'est plus publiée (barre anonyme avant). **D** `SynthesisCards` → `components/ui/section-primitives.tsx`, `SynthesisWeaponAccuracyChart` → `components/charts/WeaponAccuracyChart.tsx` ; DEUX dérogations retirées (`timeseries=>synthesis` et `session-detail=>synthesis`) ; le ratchet du script compte les violations non déclarées (7/7, inchangé), pas les dérogations. Gates : Go build/vet/test 22 paquets, openapi-gen -check, types frais, tsc -b (cache purgé), eslint 0 erreur, lint inter-features, vitest 7984 tests — tous verts, rejoués par le pilote. Découvertes → 2 items backlog ci-dessus. |
| 2026-08-03 | **[ops/deps] Bump `echarts` 5.6.0 → 6.1.0** (CVE-2026-45249, XSS) — livré par `545b870de` (lot B4 echarts6, diff visuel joint). L'entrée « REPORTÉ » du backlog était restée après la livraison ; retirée le 2026-09-19. |
| 2026-07-26 | **[ops/prod] Écritures `app_settings.json` dans le conteneur (bind-mount fichier → rename EBUSY)** (v7.3, `branche feat/v7.3-notion-batch, lot backlog du 26/07`) — point d'écriture unique `internal/platform/atomicfile.WriteFile` : atomique (temp + rename) d'abord, repli **in-place** (truncate + un seul Write + fsync) quand le rename répond EBUSY ou que le répertoire parent refuse le temporaire. Toute AUTRE erreur de rename reste remontée (le repli couvre une contrainte d'environnement connue, pas un diagnostic manquant). Audit des écritures runtime de settings : **3 call sites**, tous migrés — `settings.Store.Save` (chemin de TOUS les toggles admin `PATCH /settings`, qui faisait un `os.WriteFile` nu, donc jamais atomique), `settings.Store.SaveTitleOverlay`, `notify.writeLastNotifiedVersion` (le bug d'origine : notif Discord « nouvelle version » rejouée à chaque redémarrage). Limite ASSUMÉE et documentée : le repli n'est pas atomique — risque borné (contenu déjà sérialisé en mémoire, un seul Write, fsync, fichiers reconstructibles). Garde-rail `archlint/no_bare_settings_write_test.go` (interdit `os.WriteFile`/`os.Rename` nus dans les packages writers de settings). Tests : rename EBUSY → repli, rename ENOSPC → erreur non masquée, temporaire impossible → repli, troncature, création. |
| 2026-07-26 | **[ops/notifs] Bruit WARN `app_release: emit` pour les comptes auth_only** (v7.3, `branche feat/v7.3-notion-batch, lot backlog du 26/07`) — filtre pur `appReleaseTargets` dans `internal/api/wire/notifications_boot.go` : les profils `auth_only` de `db_profiles.json` (5 en prod, `db_path` vide — ils n'existent que pour le pool de tokens) sont écartés AVANT toute résolution, avec une trace `DebugContext` groupée au lieu de 5 WARN par redémarrage. Découverte au passage, corrigée dans le même filtre : `LoadPlayers()` sans filtre de titre renvoie une entrée par (titre, joueur) alors que la notification est per-JOUEUR → un joueur déclaré sur 2 titres était traité deux fois ; déduplication par slug + ordre d'émission stable. 5 tests unitaires. |
| 2026-07-26 | **[archi/contrat] Reliquats V72-01 — clos** (v7.3, `branche feat/v7.3-notion-batch, lot backlog du 26/07`) — (a) **`securitySchemes`** : le contrat ne déclarait AUCUN mécanisme d'auth ; `sessionCookie` (apiKey/cookie) est désormais posé côté Go (`internal/api/openapi_security.go`) en lisant le nom du cookie à sa source unique `session.CookieName` — aucune exigence `security` par opération n'est ajoutée (une part de la surface est publique par conception ; l'inventaire route→garde reste le ratchet `bare_routes`, qui est exécutable). (b) **UI `/docs`** : `internal/api/openapi_docs.go`, montée sur le routeur RACINE (le `DocsPath` de Huma aurait enregistré la route une fois par sous-routeur, sous son préfixe) et gatée sur `IsProduction() **OU** DemoMode` — la démo est publique et ne pose pas `LEVELUP_ENV`, la gater sur la seule production l'aurait exposée. Sert le document VIVANT (`/docs/openapi.{json,yaml}`), CSP dédiée. (c) **`ApiError.details`** : `huma.SchemaTransformer` sur `humacore.apiError` restaure `oneOf: [object(additionalProperties true), array]`, perdu par le type Go `any` — corps runtime inchangé. **Statués `[!]`, non traités et pourquoi** : validation automatique des inputs + résolveurs cross-champs = CLOS par décision produit (contrat `RawBody`/400 CONSERVÉ, pas de bascule 422) ; les **7 descriptions de schéma racine** restent au fragment manuel — les rapatrier exigerait un `SchemaTransformer` sur 7 types de `internal/domain`, donc d'y importer `huma` alors que ce package n'a **aucune** dépendance externe aujourd'hui : coût architectural disproportionné pour 7 chaînes déjà présentes au contrat publié. |
| 2026-07-25 | **[data/objectifs] Stockpile + Extraction + VIP extraits** (v7.2.1, V721-02) — 18 colonnes ajoutées à `match_objective_stats` par une migration séparée incluant la recréation de `match_objective_stats_latest` (une vue `SELECT *` fige ses colonnes à la création : sans ça, les 18 colonnes restaient invisibles à TOUS les lecteurs). `VipStats` n'était même pas déclaré dans `StatsBundle`. Payloads réels capturés (P0, 10 matchs), fixtures committées, INSERT pur. Vérifié sur copie des vraies bases : 27 → 45 colonnes, 5757 lignes préservées. Restent `EliminationStats`/`InfectionStats`, bloqués faute de donnée (cf. backlog actif). |
| 2026-07-25 | **[feat/citations] 10 citations d'objectifs livrées** (v7.2.1, V721-03) — 10 retenues sur 19 (9 écartées par décision utilisateur). Paliers **calibrés sur données réelles**, ce qui a invalidé les paliers génériques initiaux : 4 de ces citations seraient restées au premier palier à vie (3, 1, 4 et 3 occurrences au total chez le meilleur joueur). Parité EN garantie par un garde-rail neuf (le nom EN n'en avait aucun, seule la description était couverte) + garde-rail d'existence des visuels sur disque. Seed vérifié : 88 → 98, 0 sans nom ni description EN. Visuels de 2 citations : bouche-trous provisoires, l'utilisateur les produit (blocage explicite avant déploiement). |
| 2026-07-25 | **[data/armes] Colonne résiduelle `weapons.name_fr` purgée** (v7.2.1, V721-05) — migration de reconstruction CTAS-swap idempotente (no-op sur une base déjà propre), clé primaire composite recréée, garde anti-perte sur le nombre de lignes. Vérifié sur copie de la vraie metadata : colonne absente, 84 lignes et PK intactes. |
| 2026-07-25 | **[archi/contrat] `DefaultStatus` + routes absentes du contrat** (v7.2.1, V721-04) — portée réelle **23 routes** et non 11 : 7 mentaient en silence (elles publiaient `200` pour un 201/202 sans que le fragment ne les corrige), 1 découverte en plus. Champ `Status` retiré partout où le statut est fixe (une seule source de vérité) + ratchet anti-retour. Et **35 routes** absentes du contrat (et non 38 : 3 étaient un artefact de comptage, deux implémentations déclarant le même contrat) montées via un harnais unique — un second harnais aurait rouvert le canal de dérive contrat/tests fermé en v7.2. Fragment manuel : 3291 → 3237 lignes. |
| 2026-07-25 | **[archi/data] Unifier la SOURCE des noms d'armes** — traductions centralisées dans un fichier TOML par titre keyé `weapon_key` (`config/titles/{halo_infinite,halo_5}/mappings/weapon_names.toml`), résolution via `weapon_key` dans `weapon_resolver.go` (:76-94), colonne `name_fr` retirée du CREATE du registre (`weapon_registry.go` :177-189), garde-rail `weapon_names_completeness_test.go`. Commits `cebe2fed9` (V72-06) + `95dd7b5e3`. |
| 2026-07-25 | **[feat/frags] Sunburst : niveau 2 pour la classe Grenade** — ventilation par type de grenade (`grenadeRoles`, `fragdist.go` :226-258) avec résidu « Autre grenade » et invariant Σ niveau 2 == kills classe respecté, i18n `frags.toml` :124-146. Commit `0eb523bb2` (V72-15.2). |
| 2026-07-25 | **[data/frags] H5 : Σ des classes du sunburst > total (double-comptage mêlée/assassinat)** — `buildGunFragClasses` retranche désormais `MechanicKills` des kills d'arme (`fragdist.go` :93-107), invariant Σ classes == total rétabli. Commit `0eb523bb2` (V72-15.3). |
| 2026-07-25 | **[archi/match-view] Retirer le fallback LIVE du Match view** — `GetMatchMeta` miss renvoie désormais `domain.ErrNotFound` (404 `match_not_found`) au lieu d'un fetch live API ; chaîne `tryCanonicalMatchView`/`WithDataAdapter`/`WithViewerGamertag`/`LoadMatchDetail` H5 entièrement supprimée (`match_view_service.go` :229-244). Commit `468154424` (V72-15.4). |
| 2026-07-18 | **[bug/h5] Fuite d'affichage campagne (287 matchs) — balayage complet** — cause : le mécanisme centralisé d'exclusion (`analysis.campaignExcludedVariantIDs` + fragments) n'était pas appliqué sur `Q5SharedHistory` (LISTE historique + compteur) ni `Q4/Q4MV` (filtres). Fix appliqué à **la source** : liste/filtres + relations/career hub (Q26/Q28/Q28Scoped/QRelationsCoreForm). Un **garde-rail structurel** (scan AST de tous les lecteurs `match_participants`/`mv_player_matches` + `xuid=?`) a révélé la fuite systémique → balayage complet des lecteurs restants (Q10 rencontres, Q19 communs, Q23/Q23b détail-match, Q29Heatmap/Q30Rival moments, Q29TopTeammates/Q30SquadShared/Q31/Q42 escouade). Exempts justifiés (allowlist) : mono-match (Q17/Q17b/Q26), filtré au call site (Q25Template, QRelationsPlayerWinRate), sur-lecture inoffensive (Q25MatchParticipants), code mort (Q30SquadMatches). Nouveau résolveur `resolveCampaignExclusionByMatchID` (sous-requête sans placeholder, sûr avant Sprintf). Tests : structural coverage + comportemental (alias/by-match-id/token). PAS de purge BDD (règle ART). Même session : code mort `Q30SquadMatches` supprimé (règle 7). |
| 2026-07-18 | **[sécurité/autZ] BOLA prestige objet-level clos** — découverte : `WithPlayerSlug` jamais câblé → les routes `{id}` pures (`GetChallenge`/`Update`/`Abandon`/`SuggestNext`/`GetArc`) + `ListMySquads`-avec-escouades échouaient en `ErrPlayerNotResolved`. Fix : middleware `prestigePlayerSlugCtx` stampe le slug du chemin (ownership-gardé) dans le contexte → répare la résolution ET clôt le BOLA par isolation player DB (défis/arcs perso en `stats.duckdb` du joueur du chemin → `{id}` étranger = 404). Défis d'escouade (shared_social, non isolés) : garde `assertMemberUser` ajoutée à `ListSquadChallenges` (`requestedBy` = slug du chemin). Tests service+handler+middleware. Même session : `JoinSquadChallenge` (rejoindre un défi d'escouade par `{id}`) reçoit la même garde d'appartenance. |
| 2026-07-17 | **[data/h5] Classification hors-arsenal + capture mécanique de kill** — 26 IDs classés (véhicule/tourelle/environnement/non-attribué/autres) au donut, exclus de l'insight coach (`16d2a09eb`) ; colonne `kill_kind` persistée à l'ingestion H5 pour cesser de jeter la mécanique (`c13e7f6bc`). Phase 2 (backfill + découpage « Capacités Spartan »/Corps-à-corps/Non-attribué) → backlog actif. Investigations : « Spartan » = bucket d'attribution sans arme (API officielle `weapon_type=Unknown`), concentré dans les modes mêlée. |
| 2026-07-17 | **[ux/relations] Lot G LIVRÉ** (revirement produit) — CSR/tier de la bête noire affiché en dégradation gracieuse (rien si absent). Justification d'abandon initiale corrigée : la donnée EST collectée (`ExtractAllSharedCSRRows` → `match_csrs_latest`) ; couverture nulle en dev car base sociale (1,8 % classé), non représentative des joueurs compétitifs cibles. Backend best-effort + chip front conditionnel + tests. Commit `8570af76a`. |
| 2026-07-17 | **[vérif finale + dettes] passe QA post-train** — audit logging (5 flux best-effort re-routés hors `general.log` vers modules dédiés + erreur avalée `decodeParams` comblée, `e6671ff89`) ; renforcement tests (branches best-effort/gardes nil, `058ba9486`/`d49a1734f`) ; dettes réglées : erreurs avalées coach/prestige/handlers, doc inversée `notifications/types.go`, schéma OpenAPI orphelin `BattlePassResponse` retiré, `SUBTIER_ROMAN` centralisé + garde-rail (3e copie trouvée → seuil franchi). Commits `d48da5912`/`556991069`/`6bb186e9b`/`3c975bde3`. Gates Go unit+intégration `-p 1` (114 ok/0 FAIL) + web (2258 tests) verts. |
| 2026-07-17 | **[data/h5] Inventaire complet des frags hors-arsenal** — `.ai/archive/V7/H5_WEAPON_LONGTAIL_UNMAPPED.md` : 26 IDs non couverts (16 649 frags = 6,2 %), dont bucket « Spartan » 8 812 frags. Base pour une classification produit (catégories véhicule/tourelle/corps-à-corps/environnement à trancher). Commit `fbbfd809a`. |
| 2026-07-17 | **[train backlog] Purges code mort** — `squad/v2` purgé (knip croisé grep, 4 types vivants conservés) ; route `GET /players/{slug}/battlepass` supprimée après preuve de mort (service `GetBattlePass` conservé, consommé par season-pass). Commits `42b317cd8`, `c9bfa0e7d`. |
| 2026-07-17 | **[train backlog] Registre armes H5** — long-tail `v_weapon_kills` : 5 armes tenues mappées (3 grenades + golf club + oddball, ~18,4 k frags) ; véhicules/tourelles/UGC documentés hors-arsenal (item résiduel ouvert). Commit `9e0a8217d`. |
| 2026-07-17 | **[train backlog] i18n tiers + cache défis** — mapping tiers CSR centralisé dans `lib/skillTiers.ts` (+ garde-rail grep) ; défis locale-aware via locale dans les query keys `home`/`seasonPass`. Commits `45200bc4c`, `7fc82f575`. |
| 2026-07-17 | **[train backlog] Release CI (GHCR)** — livré (`7bb6a4257`) puis **RETIRÉ le 2026-07-18** sur décision user (pas d'intérêt) : retour au build local sur le VPS (comportement d'origine). |
| 2026-07-17 | **[train backlog] Prod** — `/health` expose `media_tooling` (sonde ffmpeg au boot, figée) ; `Cache-Control: public, max-age=31536000, immutable` sur les assets Vite hashés (côté Go). Commits `731c3934f`, `5f486b0b1`. |
| 2026-07-17 | **[chantier Relations UX] Plan 2026-07 CLOS** — lots A (tri colonnes), B (duels cliquables → match view via `matchIndexAtX`), C (toggle « jamais affrontés », défaut masqué, migrate store v2), F (CoreCards supprimées + lien Escouade), D (volet « Quoi de neuf » : `is_revived` SQL+DTO+strip front), E (notification `rival_encounter` post-sync par watermark, garde-fous 3/sync et 7 j), H régularisé `[~]`, G `[!]` (0 % couverture CSR rivaux). Plan archivé : `.ai/archive/V7/PLAN_RELATIONS_UX_2026-07.md`. Commits `91649c01d`→`e38592ca9`. |
| 2026-07-17 | **[sécurité] BOLA acteur prestige clos** — 14 routes non-squad réconcilient l'acteur body/query avec la session (`authorizeActor`, 403 `player_forbidden`), garde-rail AST structurel anti-régression, tests 403+verts par endpoint. Commit `b8e97cb43`. Résiduel objet-level → item backlog. |
| 2026-07-17 | **[coach/prestige] V2.1 + V3 livrés** — colonne `source` (challenge + prestige_telemetry, migration `prestige_add_source_columns_v1`), source renseignée aux 4 origines (coach/user/pilot_mode/preset), endpoint diag `GET /_diag/prestige/telemetry/{slug}` ; analyseur `cmd/prestige-tuning-analyze` (recommandations grammaire, seuils 30 %/50, validation manuelle) ; canal Discord webhook pour notifications coach (opt-in `discord_notify_coach`, OFF par défaut, best-effort). Commits `709bac9ad`, `7fa643699`, `02797d4cb`, `2f30e180d`. |

## 2026-11-29 — Découvertes du chantier de l'en-tête du match (notées, non traitées)

Plan : `.ai/PLAN_ENTETE_MATCH_2026-11-29.md`, section « Découvertes ».

- **Téléchargement d'une image de carte non borné en mémoire** : `DownloadBlob` de la brique `halo-api`
  (`infinite/blob.go:123`) lit tout le corps par `io.ReadAll` ; le plafond de 16 Mo de
  `apps/go-api/internal/assets/fetcher_discovery_map_variants.go` ne se vérifie qu'après. Correctif : une
  limite de lecture passée à la brique (nouvelle version mineure) ou un `io.LimitReader` côté appelant.
- **`AlertDialog` sans portail** (`apps/web/src/components/ui/alert-dialog.tsx`) : rendu sur place en
  `fixed` ; sous un ancêtre `inert`, transformé ou masqué il disparaît (corrigé pour l'en-tête du match par
  un portail local). Ses `id` fixes (`alert-dialog-title`, `alert-dialog-description`) se dupliquent si
  deux dialogues sont ouverts.
- **`apps/go-api/internal/assets/wire.go`** avale une erreur (`_ = err`) à la création de la table d'index.
- **`apps/web/e2e/match-view-combat.spec.ts`** cherche encore un onglet « Combat » (périmé).
- **Clé i18n `match_view.header.outcome_label`** apparemment sans lecteur.
- **Barre de l'Escouade** : `SquadLayout.tsx` et `SquadFilterBar.tsx` portent `data-squad-filter-bar` pour
  que le hook de mesure retrouve la barre ; plus simple si la barre donnait sa mesure elle-même.

## Chantier « précision » (tirs, touches, précision par arme) — section dédiée

Ouverte le 2026-11-22 à la demande du user (« mets ça dans une section dédiée pour pas qu'on confonde avec les autres
travaux de type décodeur »). Le user a annoncé ce chantier le même jour, avec ses propres idées, à recueillir avant
d'ouvrir un plan. Tout ce qui touche à la justesse des tirs, des touches et de la précision par arme se note ICI, pas
dans les découvertes du décodeur. Les écarts que le gate du corpus accepte pour la v1.5.0 du décodeur renvoient à cette
section : à la reprise, relire les décisions datées du 2026-11-22 de `config/replay_corpus.toml`.

- **Tirs du BR75 sur un film de build ancien** : trois joueurs passent hors des 10 % de l'API après la lecture des tirs à tout rang ; des numéros de tir alternent entre deux unités en moins de 500 ms, cause non prouvée. Baisse acceptée par le user le 2026-11-22.
- **Précision des armes à énergie** : le tireur d'un objet projectile est écrit dans l'état par défaut de sa création ; le garder permettrait d'ajouter les projectiles aux événements de tir. Matière du chantier de précision annoncé par le user.
- **Copies des messages de tir de rang 1 et plus** : non mesurées (les rechargements de la même vue sont écrits deux fois dans 26 à 32 % des cas).
- **Parts d'échec en hausse avec les tirs lus à tout rang** : visée absente (0,12 % → 0,23 % des tirs rattachés, un témoin en porte l'essentiel), projectile au tir ambigu (5,1 % → 6,0 %), tirs sans place sur 6 témoins, tirs embarqués sans trajet sur 2 témoins. À instruire avec le chantier « précision ».
- **Baisse acceptée du BR75** (user, 2026-11-22 : « Oui on accepte, j'ai un autre chantier à prévoir avec des idées pour la précision ») : deux joueurs de moins à 10 % de l'API après la règle du numéro de tir en retard.
- **Ancienne précision par film retirée de LevelUp** avec la montée du décodeur v1.5.0 : la table `match_weapon_hit_distance` restait au schéma sans écrivain ni lecteur. **Mis à jour le 2026-11-30** (plan du 29 novembre, G.3) : la migration `shared_drop_match_weapon_hit_distance_v1` la retire quand elle est vide (gardée avec un avertissement sinon) ; ce chantier ne la réemploie pas sans la recréer.
- **Bilan des tirs par joueur après la régénération (2026-11-24)** : il se rapproche de l'API sur 250 films, mais s'en éloigne de plus de 50 tirs sur 151 films, parfois en passant sous l'API (trop haut en 1.10, trop bas en 1.11 et en Super Fiesta : hypothèse, estimation par la couverture des messages, non vérifiée). Pour reprendre : comparer `shotStats.coverage` à la part de messages non lus sur les dix pires films. Pièce : `.ai/V8.3/annexes_decodeur_v160/l7_mesures_apres_regeneration.md`, section 3.1 point 4. Priorité moyenne.
- **Vérité par arme absente** (plan du 6 décembre, item 0.1 e) : confronter, sur un ou deux films Super Fiesta et un film de Grande bataille, les tirs par arme de l'API aux tirs écrits par arme du film (`.ai/annexes_backlog_1129/f7_tirs_v171.md`, section 3).
- **Sens de `shots_fired` dans l'API** (un tir par projectile ou par détente) : à vérifier sur un joueur au Needler seul (même annexe, section 3).
- **Sous-comptage d'un tiers des joueurs « suffisants » en Super Fiesta** : cause déduite, tirs non numérotés (même annexe, section 2.7).
- **Lecture arrêtée des builds 1.8 à 1.10** : 52 films, 7,4 % des joueurs, jamais suffisants ; aucune règle de tir n'y change rien (même annexe, section 2.2).
- **Présentation de la mesure** : part par mode plutôt que globale, et sensibilité des deux seuils (même annexe, section 3).

## Premier lancement (2026-12-01, plan PLAN_PREMIER_LANCEMENT_2026-12-01)

- Page de connexion du site : pas de choix de langue avant tout compte (D-4) ; le lien /en/ reste le seul moyen.
- L'ancien écran « synchronisation initiale » de l'assistant (`features/setup/StepInitialSync.tsx`) n'est plus atteint : à supprimer ou à rebrancher.
- Deux jeux choisis : le cycle lancé à la première création peut ne pas voir le second profil, et la seconde création ne relance rien (`auth_completion.go:176`).
- `activeSyncJobId` du bootstrap n'a aucun écrivain serveur.
- Registres mêlés : textes d'Accessibilité au vouvoiement, partage du jeton et connexion Microsoft au tutoiement (« Rends-toi … et entrez »).
- Écran du profil : « Un profil local sera créé » décrit maintenant l'écran suivant.
- `usePlayerSyncStatus` vit dans `features/home` et sert aussi l'assistant (exception de lint datée) : à déplacer sous `_shared`.
- Test `SettingsPage.test.tsx` « appelle la mutation immédiatement lors du changement de langue » : ne vérifie rien (ternaire toujours vrai).
- `TestProviders` (`test/render-utils.tsx`) recrée un `QueryClient` à chaque rendu.

- [2026-12-02] Rejeu 3D, `replay3dmove/arbre.go:verifier` via `deplacement.go:reprendreRetrait` : si l'application tourne entre un retrait raté et `--resume` et modifie un fichier de la cible (tampon de format, carte retirée), la reprise échoue en `ErrCopieIncomplete` et l'origine n'est jamais retirée (aucune perte, nettoyage à la main). Déduit par la revue des zones non lues ; à rejouer sur un dossier d'essai.
- [2026-12-02] Scripts du bureau `apps/desktop/scripts/smoke-3d.mjs` (926 lignes) et `measure-clip.mjs` (658 lignes) au-delà de 500 lignes (règle 5), sans lint qui les couvre : découper par rôle (pur / CDP / rapport).
- [2026-12-02] Arrêt non propre (`clean=false`, phase « scheduler » hors budget) quand l'application se ferme pendant une synchronisation qui vient de démarrer (vu à l'essai du n°9, déjà présent le 2026-11-03) : la synchronisation H5 ne rend pas la main assez vite à l'annulation.
- [2026-12-02] `disk_watch` signale « espace disque faible » sur un pourcentage d'occupation (83 % et 86 %) alors qu'il reste 150 Go et 125 Go libres sur des disques de 1 To (journal `monitoring.log`) : alerte trompeuse ; le seuil devrait tenir compte de l'espace libre en Go.

## Audit du code livré depuis la 8.2.0 (2026-12-06) — constats retenus

Noté le 2026-12-06. Source : registre `.ai/AUDIT_DEPUIS_8_2_0_2026-12-06.md` (campagne de revue générale en lecture
seule : rien n'a été corrigé). Chaque entrée renvoie au constat du registre, qui porte les lignes, la règle enfreinte
et la commande de reproduction. Les deux premières entrées sont à corriger avant `main` (accord du user du
2026-12-06) ; les autres se traitent avec les lots qui touchent les mêmes fichiers.

- **AVANT `main` — Déplacement du dossier 3D : l'origine n'est pas contrôlée** (P1, constat R3D-1).
  `replay3dmove/deplacement.go:72` ne contrôle que la cible, alors que le contrat écrit à la ligne 41 couvre
  l'origine et la cible. Le réglage du dossier 3D (`api/handlers/settings_replay_3d.go`, `validateReplay3D`)
  n'exige qu'un chemin absolu : un dossier 3D qui contient les données de LevelUp se laisse enregistrer, et un
  déplacement emporte alors les bases avec lui. Aucune perte possible (copie vérifiée avant retrait). Pour
  reprendre : appliquer à l'origine le contrôle d'emboîtement, refuser à l'enregistrement un dossier 3D qui
  contient la racine de données ou le dossier d'état, et ajouter le test d'une origine qui contient autre chose
  que des fichiers 3D.
- **AVANT `main` — Temps forts notés sur un score déclaré non fiable** (P2, constat DON-1).
  `analysis/highlights/signals.go:125`, `:182` et `:206` lisent le calque de score sans la garde
  `ScoreUntrusted`, présente seulement dans `instant.go`. Sur un film dont l'origine n'est pas résolue (5 films
  sur 106 selon une mesure ancienne), « Clutch », « Fin serrée », « Fin de temps » et « Écart très serré » peuvent
  porter un libellé faux et passer premier du match. Effet déduit, non observé. Pour reprendre : rejouer le
  détecteur sur un film sans origine, puis appliquer la garde aux signaux de score et monter la révision du
  détecteur.
- **Escouade, impact par session : un ami dont le jeu a planté compte le match comme joué** (P2, constat DON-2).
  Décision du user du 2026-12-06 : un ami inscrit dans un match sans y avoir joué (jeu planté, toutes ses
  statistiques à zéro) ne compte pas ce match comme joué. Deux règles à tenir ensemble :
  (1) le match RESTE dans la session de l'escouade (ADR 0033 : quitter un match n'est pas quitter la session) ;
  (2) seul le compte « matchs joués » de cet ami, dans le tableau de l'impact par session, ne prend pas ce match.
  NE PAS filtrer la lecture de l'équipe alliée (`platform/duckdb/queries_squad.go:309-323`) : elle décide aussi
  de l'appartenance d'un match à une composition stricte (`service/teammates/teammates_service_intersect.go`,
  `matchHasExactComposition`), et écarter l'ami de l'équipe sortirait le match de la session. Pour reprendre :
  compter sur une base réelle les matchs concernés ; faire porter à chaque ligne de cette lecture un indicateur
  « n'a pas joué » (même prédicat que `sqlfrag.SQLParticipantFantome`, déjà utilisé par la feuille de match) ;
  ne le lire que dans `service/teammates/teammates_squad_impact_sessions.go` (`joueursDansLEquipeAlliee`) ;
  ajouter le test « match gardé dans la session, non compté comme joué par l'ami ». Voisin : l'entrée « La part
  attendue d'un joueur compte les participants fantômes ».
  Intention confirmée par le user le 2026-12-06 : la session n'est pas découpée, ET ce match ne doit ruiner aucune
  statistique du joueur touché. Le compte « matchs joués » de l'impact par session est le seul endroit relevé par
  l'audit ; les autres moyennes par joueur de l'Escouade (FDA, précision, taux de victoire, courbes par session)
  n'ont pas été relues sous cet angle. Première étape du lot : inventorier les calculs de l'Escouade qui divisent
  par un nombre de matchs du coéquipier, et dire pour chacun si le match sans jeu y entre.
  Contrainte du user (2026-12-06) : cas rare mais délicat, à résoudre avec prudence ; le correctif ne change rien
  aux situations normales. Preuve attendue : capturer avant le correctif les réponses de l'Escouade sur des
  sessions sans match sans jeu, et les retrouver identiques après ; seules les sessions qui contiennent un tel
  match peuvent bouger, et chaque écart s'y explique par ce match.
- **Rejeu : le navigateur tranche « mort », « parti » ou « fin de manche »** (P2, constat WRM-1).
  `features/match-replay/model/departureLogic.ts:10-41` et `lifeEndProof.ts:34-42` décident à partir de signaux
  bruts, avec une fenêtre de temps et une marge de 3 s en fin de partie. Aucun affichage faux démontré.
  Recommandation de l'audit, non tranchée par le user : ne rien changer en 8.3.0 et faire publier la cause par le
  décodeur à sa prochaine version. À corriger sans attendre : le commentaire de `lifeEndProof.ts:7-8` dit
  qu'aucune fenêtre de temps n'est utilisée, alors que le code en applique une.
- **La règle « film pas encore publié » vit dans le câblage** (P2, constat COU-1).
  `api/wire/registry_replay_generation_film.go:53`, `:173` et `:195` décident entre « réessayable » et le marqueur
  définitif « film absent » (fenêtre de 5 minutes). Pour reprendre : déplacer la fenêtre et la décision dans
  `replayregen`, qui traite déjà ces erreurs.
- **Rejeu web : bornes et recherches d'index recopiées, sans garde-rail** (P2, constat WRM-3). Trois copies de
  `clamp` et quatre recherches du « premier index après un instant » (liste au registre). Pour reprendre : deux
  helpers partagés sous `lib/`, migration des copies, un garde par motif.
- **Huit barres de progression écrites à la main, dont quatre neuves** (P2, constat WEB-1). Deux copies presque
  identiques n'ont déjà plus la même teinte. Pour reprendre : un composant unique sous `components/ui/` et un
  garde sur `role="progressbar"`.
- **Onglet Tâches : deux libellés traduits que rien n'affiche** (P2, constat WEB-2).
  `lib/i18n/manifests/admin.toml`, clés `admin.tasks.r3d.col_step` et `admin.tasks.r3d.not_retryable`. À trancher
  par le user : retirer les deux clés, ou afficher la colonne « Étape » et le motif « non reprenable » qu'elles
  annonçaient.
- **Clips : une erreur de résolution du joueur est avalée** (P2, constat R3D-3). `api/wire/clips.go`, fonction
  `clipsTempDir` : un dossier temporaire est créé sous l'identifiant brut, puis l'ingestion échoue plus loin sans
  cause au journal. Pour reprendre : journaliser et refuser tout de suite, sans créer le dossier.
- **Des fichiers et fonctions déjà hors seuil continuent de grossir** (P2, constat DET-1).
  `api/server_apiv1.go` (1 732 à 1 823 lignes), `port/services.go` (550 à 611), `ExplorerMatchesTable.tsx`
  (1 165 à 1 213), `handlePatchSettings` (136 à 141 lignes), `runCycle` (103 lignes). Pour reprendre : exécuter
  l'extraction annoncée d'`ExplorerMatchesTable` avant d'y ajouter une colonne ; sortir les étapes ajoutées des
  deux fonctions.
- **ADR 0038 : écrire que le compte de suivi de présence exige l'accord de mise en commun** (constat ACC-1,
  écarté comme défaut, retenu comme question de doctrine ; accord du user du 2026-12-06 pour le noter). L'ADR
  exclut aujourd'hui le suivi de présence de son champ, alors que ce compte sert tous les joueurs suivis et que
  le code exige déjà l'accord à l'adoption. À faire avec le correctif de l'entrée « Consentement du compte
  tracker du suivi de présence » : une phrase d'amendement dans l'ADR.
- **Geste avant `main`, absent de `.ai/gestes_prod_8_3_0.md`** : remplacer la pseudo-version de la scène 3D par
  une étiquette numérotée du fork (ADR 0051 D-1). Le geste est écrit dans le plan du rejeu 3D seulement.
