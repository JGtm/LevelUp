# Journal des modifications

> Version française du [CHANGELOG.md](../CHANGELOG.md) racine.

Toutes les modifications notables de ce projet sont documentées ici.

Le format est basé sur [Keep a Changelog](https://keepachangelog.fr/fr/1.1.0/).

## [Unreleased]

## [8.4.1] - 2027-01-02

### Corrigé
- **Page du match sans dossier de captures** — sur une installation neuve où aucun dossier de captures n'avait encore été parcouru, chaque page de match affichait « Une partie de ce match n'a pas pu être lue ». La démonstration en ligne était touchée aussi.

## [8.4.0] - 2027-01-02

### Modifié
- **Rejeu 3D** — scène reprise de la branche actuelle de Hindsight (llampwall). Sur huit cartes, première ouverture en 21 s en moyenne contre 25 s avec la 8.3.4, à durée égale au retour sur un match déjà vu.
- **Décodeur de film v1.13.1** (schéma des rejeux 177) — décodage 28 % plus rapide, films des anciennes versions du jeu lus, prolongation, montant des dégâts, créateur de chaque projectile. Un rejeu plus ancien reste lisible ; il se met à niveau quand on le génère de nouveau.
- **Effets d'élimination cosmétiques en 3D** — désactivés par défaut.
- **Caches graphiques de l'application Windows** — 512 Mio pour chacun des deux caches, réduits par paliers pour ne jamais être vidés d'un coup.

### Ajouté
- **« Seul » et « Masquer » coupent les sons** — ceux des joueurs masqués, en 2D, en 3D et dans les exports.
- **Halo Infinite en cours de téléchargement** — la 3D le dit et retient les matchs jusqu'à la fin, au lieu d'échouer.

### Corrigé
- **Matchs exclus** — un match retiré des statistiques ne compte plus nulle part : Accueil, Synthèse, Séries temporelles, Escouade, Carrière, médailles, citations, Tactique, Ascension et comparaison l'écartent aussitôt, et il revient partout quand on le réintègre. Sa page reste consultable, et l'exclusion faite par un coéquipier ne change rien à tes pages.
- **Exclure ou réintégrer un match** — l'effet est immédiat, au lieu d'une attente qui pouvait durer deux minutes. Le score de performance et la note de niveau se recalculent en arrière-plan, environ sept fois plus vite, et la page se met à jour quand ils sont prêts.
- **Page d'un match** — « Rencontres » et les moyennes de comparaison comptent tous les matchs, y compris les plus récents, qui pouvaient manquer jusqu'à 60 jours.
- **Objets absents du rejeu 3D** — ouvrir plusieurs matchs en une minute dépassait le plafond de demandes du serveur, et les objets refusés n'étaient pas redemandés.
- **Page figée par un tableau triable** — cocher un temps fort pour en faire un clip figeait la page du match. La correction couvre les douze tableaux qui partagent le même tri : temps forts, classement, rencontres de la Carrière, profil Ascension et administration.
- **Actions du drapeau** — prises, captures, retours et aides presque toutes présentes dans le rejeu (sur 26 matchs, 40 captures manquantes sur 99 avant, 2 maintenant).
- **Visée à la lunette** — elle se termine quand un tir reçu ou un changement d'arme l'interrompt.
- **Râteliers d'armes** — un simple aperçu n'est plus compté comme une arme disponible.
- **Nombres dans la langue de l'interface** — tous les nombres hors graphiques prennent le séparateur décimal de la langue choisie (« 1,50 » en français), sur toutes les pages, dans le rejeu, les infobulles et les notifications.

### Sécurité
- **Coquille Windows** — zbus 5.19.3 et 6.12.0 (RUSTSEC-2026-0752 ; code propre à Linux, jamais compilé dans l'application Windows).

## [8.3.6] - 2026-12-30

### Corrigé
- **Objectifs du coach** — un objectif accepté apparaît dans les objectifs en cours ; ceux acceptés auparavant y reviennent à la synchronisation suivante.
- **Mode pilote** — ne propose plus d'objectif à la cible impossible.
- **Heures des sessions et des matchs** — affichées à l'heure de l'appareil partout, comme dans l'historique.
- **Précision, Tendances et Séries temporelles** — plus de libellé, de nombre ou de nom d'axe coupé ou superposé quand la place manque ; dans Tendances, l'unité est dans le nom de la ligne, et le damier de fond a disparu.
- **Tactique** — les contours des zones nommées s'arrêtent au bord du plan.
- **Page du match** — le rang reste dans la barre repliée sur une fenêtre plus étroite.
- **Graphiques** — les nombres des axes suivent la langue de l'interface, les noms d'axe ne sont plus coupés en haut ni illisibles en thème sombre, et un graphique qui compte ne montre plus de demi-graduation.
- **Comparaison de sessions** — la session comparée ne dépasse plus du bord droit de la fenêtre, et les jauges d'appui restent lisibles.
- **Escouade** — à quatre joueurs, les noms de rôle de la précision et les noms de session s'affichent en entier, la grille joueur par carte reste lisible et le repère de FDA est à sa place ; sans objectif proposé, le message donne la vraie raison.
- **Carrière** — la légende du graphique d'XP montre le gamertag du joueur au lieu de « Vous ».
- **Médias** — les menus de la barre d'outils montrent leur texte en entier.
- **Interface en français** — un seul ton partout : l'application tutoie.
- **Pass de combat sur l'Accueil** — la raison d'une donnée absente est dite dans la langue de l'interface.
- **Meilleure précision sous Halo 5** — un match qui compte plus de touches que de tirs ne donne plus un record au-dessus de 100 %.

### Sécurité
- **Coquille Windows** — zbus 5.19.2 et 6.11.1, zvariant 5.15.2 (RUSTSEC-2026-0724, 0740 et 0741 ; code propre à Linux, jamais compilé dans l'application Windows).

## [8.3.5] - 2026-12-21

### Corrigé
- **Couleurs des joueurs dans « Orientation de l'escouade »** — dans le bloc « Objectifs d'escouade », le point de chaque membre prend la couleur du joueur sur le reste de la page, et la légende nomme chaque joueur. Le point de l'escouade prend la couleur du texte.

## [8.3.4] - 2026-12-21

### Ajouté
- **Les coéquipiers sans profil apparaissent dans toute l'Escouade** — chaque bloc montre leurs matchs avec l'escouade. Seuls la note de performance et le rang restent vides (« — », avec une aide) tant que tous leurs matchs ne sont pas synchronisés. Un administrateur (l'utilisateur de l'application de bureau en est un) synchronise tous leurs matchs en un clic, en choisissant jusqu'où remonte l'historique ; les nouveaux matchs se synchronisent ensuite seuls, et la session reste sur son joueur.

### Modifié
- **« Synchronisé » au lieu de « suivi »** — tous les écrans disent qu'un joueur, un ami, un coéquipier ou un jeu est synchronisé, le mot qui dit ce que fait LevelUp : tenir ses matchs à jour.
- **Messages clairs sur l'Escouade** — la liste des messages « non chargé » disparaît. Quand l'application est occupée, par exemple à recalculer les notes après l'ajout d'un joueur, la page indique que les données se mettent à jour et réessaie toutes les 5 secondes ; une vraie panne affiche une seule phrase qui invite à recharger la page.
- **Aucune note inventée** — un joueur sans note de performance n'en reçoit plus une tirée de son ratio frags/morts ; le score de l'escouade ne compte que les joueurs notés.

### Corrigé
- **Blocs vides pendant le recalcul des notes** — une page attend la fin de l'écriture en cours au lieu d'échouer, 10 secondes au plus en tout.
- **Joueur par défaut de l'application de bureau** — le profil du compte connecté sur le poste, plus le premier par ordre alphabétique.
- **Gamertags contenant « _ » ou « % »** — plus confondus avec un autre joueur.

## [8.3.3] - 2026-12-20

> Version de maintenance : outils de construction et bibliothèques. Aucune fonction ne change.

### Modifié
- **Go 1.27.5** — `go.mod`, l'image de construction et le contrôleur de style (golangci-lint 2.16.0) montent ensemble.
- **Bibliothèques web et Go** — React 19.3.1, TanStack, mediabunny 1.66.8, huma 2.41.0, `golang.org/x/*` ; DuckDB reste en 1.5.6.
- **Tests web** — vitest 5.1.2 et jsdom 30.1.3 : un fichier envoyé par un test porte maintenant son vrai contenu (c'était le texte « undefined »).
- **Code mort du web supprimé** — une quarantaine de déclarations et onze fichiers sans lecteur ; knip 6.57 remplace des versions qui ne signalaient plus rien, et un export inutilisé posé exprès prouve que le contrôle fonctionne.

### Sécurité
- **Coquille Windows** — tauri 2.13.1, qui apporte `glib` 0.22.11 (GHSA-wrw7-89jp-8q8g ; code propre à Linux, jamais compilé dans l'application Windows).

## [8.3.2] - 2026-12-20

> Correctif des rejeux des matchs les plus longs sur le site hébergé, et mises à jour de sécurité des outils de construction du web.

### Corrigé
- **Rejeux 2D des matchs les plus longs** — l'ouvrier distant envoie désormais le rejeu compressé en gzip : au-delà de 16 Mio de JSON, il était refusé (HTTP 413) et le match restait sans rejeu. Le serveur borne les octets reçus (16 Mio) et la taille décompressée (80 Mio), traite un dépôt à la fois, et accepte encore l'envoi non compressé d'un ouvrier plus ancien. Un rejeu refusé pour sa taille met le travail en échec avec son motif (`artifact_too_large`), sans relance automatique.

### Sécurité
- **Outils de construction du web** — vite 8.4.4, cross-spawn 7.1.2, minimatch 11.0.19, semver 6.3.2 et 7.8.6 ; `npm audit` ne signale plus rien pour `apps/web`.

## [8.3.1] - 2026-12-19

> Première version publiée de la série 8.3 : aucune 8.3.0 n'est sortie.

> Le décodeur de film passe à la v1.6.1 (`SchemaVersion` 127, rejeux générés deux à trois fois plus vite, environ 45 % plus lourds), après la v1.5.0 (`SchemaVersion` 126) : rechargements, temps passé à se déplacer, marques tête et parfait, huit éliminations d'objectif de plus, coup d'envoi lu à l'horloge du jeu et scores plus justes sont lus ; le web les type (plus tôt dans la version, v1.4.1, `SchemaVersion` 125 : touches, dégâts en points, jauge de retour du drapeau et sièges de la table du film) ; à l'écran, la page du rejeu est refaite autour de trois cadres (Standard, Cinéma, Plein cadre) avec une fiche de joueur plus riche, Tactique gagne la lecture « Réapparitions adverses » et la vue plan dans les vignettes des cartes, le fond « Plan » devient le défaut, et les zones nommées sont rognées au plan.

### Ajouté
- **Ascension refaite (ADR 0053)** — onglets Profil, Progresser, Parcours et Tactique ; un profil en six dimensions, chaque mesure classée en pourcentage parmi les joueurs humains des mêmes matchs, calculé à la lecture ; leviers tirés des poids de la LUSR ; `progression/profile` et `GET .../profile` sont supprimés.
- **Coach mesurable et objectifs d'escouade (ADR 0053)** — une suggestion n'est émise que si sa cible a été atteinte 3 à 12 fois sur les 20 dernières unités ; un objectif d'escouade est réussi quand tous les inscrits l'ont atteint, crédité une fois par membre ; le bonus de série est un événement `streak` séparé.
- **Notifications** — trois au plus par synchronisation, le reste rangé sous une ligne ; la synchronisation automatique (V2) émet désormais les notifications d'après-match.
- **Bloc Précision et zones du corps** — précision, part des têtes et zones touchées par arme, rangées avec la précision par arme, rattrapées au démarrage par révision (`levelup backfill-weapon-accuracy`) ; les zones demandent un rejeu au schéma 156 ou plus récent.
- **Rejeu 3D (ADR 0051) et temps forts avec clips (ADR 0052)** — dans l'application Windows ; les images « Satellite » des cartes sont publiées avec les fonds.
- **`levelup import-matches`** — importe des matchs dans la base partagée par leur identifiant.
- **Décodeur de film v1.12.2 (`SchemaVersion` 157)** — les rejeux d'un schéma antérieur restent lisibles, sans les calques récents.
- **Construction de l'installeur Windows** — `make desktop-installer-quick` et `make desktop-refresh` pour essayer sans installeur complet ; la coquille se compile une fois pour les deux installeurs.
- **Rejeu : les répliques des Spartans** — une bulle de texte sur le joueur qui parle (2,6 s, en fondu), une icône de voix, les répliques dans le fil (un filtre « Répliques ») et la voix elle-même quand le son du rejeu est activé (un réglage « Voix des répliques », dans la rubrique Son). Seules les répliques parlées s'affichent (pas les cris), rangées en cinq familles (ennemi repéré, boucliers, équipier tombé, félicitations, autres) et filtrables par fréquence (toutes, sans les plus fréquentes, rares seulement) ; texte et voix suivent la langue de l'interface (français en français, anglais ailleurs). Les réglages sont dans les rubriques Joueurs, Fil et Son du panneau Vue, les préréglages les couvrent, et les bulles s'épinglent à l'accès rapide. 519 répliques avec une voix française (7,6 Mo) ; les voix anglaises sont à recevoir, d'ici là les répliques anglaises s'affichent sans voix et sans icône de voix. Commande : `chatter-build` (`docs/FR/COMMANDS.md`). Les rejeux générés avant les builds qui nomment les répliques n'en ont pas.
- **Rejeu : rechargements et déplacement dans la fiche du joueur** — la section « Gestes » gagne deux lignes, « Déplacement, temps cumulé » et « Rechargements », affichées seulement quand le film les a lues ; la mention « estimation » (temps de déplacement) ou « minimum » (nombre de rechargements) apparaît quand le film n'a pas tout montré.
- **Rejeu : tir à la tête et frag parfait dans le fil** — une ligne d'élimination porte une icône de tir à la tête et une icône de frag parfait, tirées des compteurs du jeu (appariées dans l'ordre du temps).
- **Rejeu : huit événements d'objectif de plus dans le fil** — éliminations d'un joueur qui rend le drapeau, en rendant ou en portant le drapeau, d'un défenseur ou d'un attaquant de base, du VIP adverse, aides contre le VIP et éliminations en étant VIP. Les éliminations se replient sur la ligne d'élimination du même tueur et l'infobulle les énumère ; le filtre du fil les couvre.
- **Rejeu : anneaux d'objectif réservés aux actions d'objectif** — un anneau s'ouvre sur la carte seulement pour une capture, une sécurisation, une prise, un retour, un vol ou une détonation ; une élimination liée à l'objectif n'en ouvre plus. Une action neuve du décodeur n'en ouvre pas tant qu'elle n'est pas nommée.
- **Rejeu : tourelles rattachées à leur véhicule, plus de tirs lus** — une tourelle montée est rattachée au véhicule qui la porte, et les tirs lus à tout rang d'une trame en font apparaître davantage.
- **Rejeu : génération à la demande d'un rejeu absent** — sur un match sans rejeu, un bouton « Générer le rejeu » dans la page du rejeu et dans l'en-tête de la page du match, pour l'application de bureau et le poste de développement (capacité `can_generate_replays` du bootstrap, fausse sur l'instance hébergée). `POST /players/{player_slug}/matches/{match_id}/replay/generate` (202) met le match dans la file de régénération (un film à la fois, dix demandes au plus, reprise au redémarrage) ; `GET /players/{player_slug}/matches/{match_id}/replay/generation` rend son état. Le film se télécharge avec le jeton du joueur de la page, jamais celui d'un autre ; un film expiré marque le match « film absent ».
- **Tactique : réapparitions adverses** — une lecture « Réapparitions adverses » sur le plan de la page Tactique : chaque zone nommée est teintée selon la part des réapparitions adverses qui y tombent quand l'équipe tient la zone choisie, avec l'écart en points à la répartition sans condition, et des barres comparent les deux (route `POST /players/{slug}/tactical/{map_id}/reapparitions-adverses`) ; sous 3 matchs ou 20 réapparitions, un bloc pointillé montre les deux jauges. Les vignettes de « Cartes jouées » montrent la vue plan (la vignette du rendu quand une carte n'en a pas), et les zones nommées sont rognées à l'alpha de l'image plan sur le plan de la page Tactique et sur le calque des zones nommées du rejeu, quel que soit le fond affiché (`lib/replay/planMask`). La pilule « Fond » (Plan / Rendu) revient sur le plan de la page Tactique et partage la préférence du rejeu ; le défaut est Plan.
- **Rejeu : calque de probabilité de réapparition** — `GET /matches/{match_id}/replay/reapparitions` dessinée dans la toile du rejeu 2D (celle de tous les cadres de la page) : pendant le compte à rebours d’un joueur mort, les zones nommées se teintent selon leur probabilité, les trois premières portent leur part, un anneau autour de la croix de mort se vide jusqu’à la réapparition, puis le point réel se verrouille par des équerres avec « X apparu en Zone, Ne choix » et tout s’efface après environ 3 s ; une légende se pose sur le plan. Un seul interrupteur dans « Vue » › « Joueurs » (« Probabilité de réapparition », allumé par défaut, chargée seulement allumé), qui suit Seul et Masquer (la probabilité appartient au joueur mort). `unavailable` est un calque absent, jamais une action offerte pour rien. Les zones sont jointes par `volume_index` à `/replay/callouts` ; la teinte est rognée à l'image plan de la carte comme les zones nommées, quel que soit le fond affiché, et laissée entière sur une carte sans vue plan (`clipMask`, branché sur `clipToMapPlan`). La route sert aussi les points candidats une fois (`points[{x, y, zone_index}]`) et, par échantillon, leur probabilité (`samples[].points_p`, la probabilité d’une zone étant la somme de ses points) : disques pesés par-dessus une teinte légère, avec un choix « Dessin » dans « Vies » (Zones et points par défaut, Zones, Points).
- **Rejeu : trois cadres** — la page du rejeu est découpée en Standard, Cinéma (touche `T`) et Plein cadre (touche `F`), choisis par des icônes à droite de la barre de lecture (`ui/ReplayFrameButtons.tsx` ; l'en-tête de la page ne porte plus de sélecteur de cadre). Un seul montage de la toile (`ui/frames/ReplayStage.tsx`) sert les trois : changer de cadre ne recharge ni le plan ni le fil ; le cadre revient au Standard à chaque changement de match et rien n'est mémorisé. Le Cinéma prend la largeur du corps de l'application ; le Plein cadre recouvre la fenêtre du navigateur sans la navigation de l'application et sans plein écran natif, et Échap rend le cadre d'où l'on vient (un menu, la fenêtre de la fiche ou le tiroir se ferme d'abord). Aucune bascule n'est acceptée pendant un export vidéo. Le bouton « Plein écran » du navigateur reste un geste à part, qui se combine avec n'importe quel cadre (depuis le Standard, il entre d'abord en Plein cadre, qui se referme avec lui).
- **Rejeu : cadre Standard** — une page de largeur bornée (1200 px de contenu, centrée) : en-tête avec le retour, le titre du match, le bandeau de score au centre et le lien vers la page du match ; la carte à gauche et une colonne de 360 px à droite qui range les équipes en lignes (nom, bouclier et santé en deux barres, arme, grenades, équipement, F / M / A, un compte à rebours à la place des barres quand le joueur est mort), puis le fil des éliminations. La ligne du joueur regardé se déplie (armes avec leurs munitions, grenades, charges de l'équipement). La barre de lecture et la commande de zoom ne changent pas, hors les icônes de cadre.
- **Rejeu : rangée de fiches au Cinéma et au Plein cadre** — `ui/ReplayTeamsRow.tsx` pose `[fiches d'un camp] [score] [fiches de l'autre camp]` au-dessus du plan, sur la largeur de la fenêtre, le camp du joueur regardé à gauche ; chaque fiche montre bouclier et santé en deux barres, arme, grenades et équipement, et la fiche du joueur regardé est cerclée. La rangée est posée quand le match a deux camps et que le corps est assez large pour la largeur minimale d'une fiche (`model/rowLayout.ts`) ; sinon le cadre se replie sur la colonne du Standard et le score passe dans l'en-tête. Les grandes équipes (plus de 5 places par camp, jusqu'à 12) prennent des fiches compactes, deux par emplacement, avec le nom, le bouclier et la santé seulement (ni F / M / A, ni arme, grenades ou équipement), dans la rangée et par paires dans la colonne.
- **Rejeu : fil des éliminations sur le plan** — `ui/ReplayFeedOverlay.tsx` : au Cinéma et au Plein cadre, quand la rangée de fiches est posée, les cinq dernières éliminations à l'instant lu se posent en bas à gauche du plan, la plus récente en bas, sans en-tête, sans fond ni médailles ; le pointeur les traverse, elles se dessinent sous les surcouches de fin de match, et les deux lignes les plus anciennes s'estompent. Option « Fil des éliminations » du panneau « Vue » (`replay-show-plan-feed`, allumée par défaut, proposée seulement là où le fil peut se poser) ; éteinte, ces cadres n'affichent aucun fil des éliminations, la colonne étant cachée tant que la rangée est posée.
- **Rejeu : barre de lecture d'une ligne** — `ui/ReplayTransportCompact.tsx`, au Cinéma et au Plein cadre : caméra, son, lecture, recommencer, ±10 s, temps, interrupteur de lecture automatique, frise compacte (`ui/ReplayTimelineCompact.tsx` : repères des éliminations de tous les joueurs à la couleur du camp du tueur, repères de médias, bande du camp en tête aux frags), vitesse, « Plan tourné », zoom − / +, capture, export, icônes de cadre ; mêmes raccourcis que la barre complète.
- **Rejeu : menu caméra** — `ui/ReplayCameraMenu.tsx` dans la barre d'une ligne : « Suivre » (un joueur, ou « Aucun ») et « Point de vue » (la liste de la première piste de la frise). Le joueur suivi ne dépend plus de la fiche ouverte : Suivre survit à la fermeture ou au changement de fiche.
- **Rejeu : fiche du joueur à la place de la colonne, ou en fenêtre** — au Standard la fiche remplace toute la colonne (équipes et fil restent montés, masqués), avec un sélecteur de joueurs, un retour « Équipes » et les deux dernières lignes du fil sous « Éliminations » avec un lien « Fil complet » ; au Cinéma et au Plein cadre elle s'ouvre en fenêtre non bloquante sous la fiche cliquée (`ui/ReplayPlayerPopover.tsx`), fermée par sa croix, par Échap ou par un second clic sur la même fiche, pendant que la lecture, le plan, le fil et la barre restent utilisables. Le pion du joueur ouvert est cerclé sur le plan (peint aussi dans les exports vidéo). Échap ferme la fiche avant de quitter un cadre.
- **Rejeu : fiche du joueur lue à l'instant** — calculée depuis le document de rejeu jusqu'à l'instant lu, bots compris, sans nouvelle requête : état à l'instant (bouclier, santé, armes, grenades, équipement) ; « Depuis le début du match » (FDA selon la formule du jeu, série en cours et meilleure série, tirs à la tête, éliminations parfaites, réapparitions, vie en cours et durée moyenne d'une vie, boucliers perdus, score et rang) ; « Éliminations par arme » (une barre empilée, puis un tableau par classe d'arme et par arme avec les colonnes à l'instant, part et match, aux jetons et libellés de classe de l'application) ; « Tirs et dégâts » ; « Grenades lancées » ; « Ramassages » ; « Équipement » (pris, utilisé, perdu par famille, selon les définitions de la grille de la page du match) ; « Médailles » ; « Totaux du match » (chiffres officiels de fin de match) ; « Gestes » (temps de sprint, sauts). Les tirs, la précision, les touches, les dégâts, les ramassages (un minimum : le film ne montre pas tous les ramassages) et les sauts portent la mention « estimation » ; les tirs et les dégâts ne s'affichent que pour un joueur dont le document juge la lecture des tirs suffisante, et le score et le rang que si le score par action est complet, l'horloge du film recalée et, en fin de match, la somme égale au score de la feuille. Une valeur que le rejeu ne permet pas d'établir n'a pas de ligne : ni zéro ni texte de remplacement.
- **Document de rejeu : `medalLabels`** — le document de rejeu servi porte `medalLabels`, indexé par le nom de la médaille dans le film (`medals[].name`) : libellé par langue, description par langue, `img` ou `sprite` (découpe d'une feuille) et `difficulty` (rareté) de chaque médaille du document. Il est résolu à la lecture depuis le référentiel du titre (`service/replay_medal_labels.go`, le patron des libellés de véhicules), jamais écrit dans le rejeu rangé : aucun rejeu n'est régénéré ; une médaille que le référentiel ne connaît pas n'a pas d'entrée et le lecteur garde le nom du film. OpenAPI (`MedalLabel`, `MedalDescription`, `MedalSprite`) et les types web sont régénérés.
- **Vue du match : `weapon_class` sur les événements de frag** — les événements de frag du contexte du match (`MatchHighlightEvent.weapon_class`) portent la classe de la répartition des frags (`shoulder`, `sidearm`, `heavy`, `melee`, `grenade`...), la même que celle de la Synthèse pour la même arme, mêlée et grenades sans arme nommée comprises. Vide quand la classe n'est pas établie : le lecteur range alors le frag « non classé », jamais dans une classe devinée. `openapi.yaml` et les types web sont régénérés.
- **Cartes : fond Relief et traits du relief** — `{key}.relief.webp` et `{key}.relief.json.gz` à côté de chaque fond, `reliefImage` et `reliefData` dans le sidecar, `?variante=relief` et `background.relief.json` sur les routes de fond, `mapfond-build --relief-seul` ; brique `halo-infinite-map-images` v1.4.0, d'après OpenSpartan Cartographer (Den, MIT).
- **Rejeu, Tactique, Occupation du terrain : coupe par étage** — « Tout », une pastille par étage, un curseur de hauteur ; dans le rejeu, « Suivre le joueur ouvert ».
- **Rejeu : cerne deux tons des marqueurs** — jetons `marker-outline-band` et `marker-outline-rim`, contraste d'au moins 3:1 gardé sous les quatre vision (4,4:1 mesuré).
- **Cartes : Live Fire refaite** — maillage lu dans le module partagé `any/globals/common-rtx-new.module`, plan des murs et relief publiés.
- **Rejeu : Suivre et Masquer sur les tuiles des joueurs** — chaque tuile et chaque ligne de la colonne des équipes (tuiles compactes comprises) porte une cible (Suivre) et un œil au survol ou au focus, toujours visibles quand ils sont actifs. Plusieurs joueurs peuvent être masqués à la fois, indépendamment de la fiche ouverte, jusqu'à « Tout afficher » (en tête de la colonne des équipes) ou au changement de match ; la fiche ne garde que « Seul », qui masque tous les autres joueurs.
- **Rejeu : antagonistes à l'instant** — la némésis (l'adversaire qui a le plus éliminé le joueur regardé) et le souffre-douleur (l'adversaire que le joueur regardé a le plus éliminé), lus à l'instant depuis les éliminations du rejeu : les icônes de la page du match se posent devant le nom des deux joueurs sur la carte 2D (12 px, couleur du camp, avec le compte), une pulsation marque un changement de tenant pendant la lecture (1,4 s, aucune sur un saut ni en mouvement réduit), et la flèche hors cadre porte l'icône. Une égalité laisse le titre à son tenant ; un bot compte comme n'importe quel joueur, ses éliminations venant du film puisque le fil de la base n'en porte aucune. La frise du cadre Standard porte une icône par changement de titre au-dessus de la rangée du joueur regardé, avec une infobulle et un clic qui amène le curseur à cet instant, et chaque fiche gagne une section « Antagonistes » pour son propre joueur. Une seule fonction pure (`lib/antagonists`) sert le rejeu et les cartes de la page du match, qui départagent désormais de la même façon et ignorent les éliminations en double.
- **Rejeu : barre de lecture fine au Plein cadre** — au Plein cadre, la barre d'une ligne se pose sur le bas du plan, fine et translucide pendant la lecture, pleine à la pause, au survol, au focus du clavier et juste après un geste ; aucun réglage ne la commande. Le Standard garde sa barre fixe. Les décisions sont pures et testées (`model/transportBarLogic.ts`).
- **Rejeu : barre de lecture sur deux lignes** — quand la barre d'une ligne ne laisse plus à la frise sa largeur minimale, la frise passe seule sur la première ligne et les commandes sur la seconde, avec une marge de bascule contre le battement.
- **Rejeu : pictogrammes de ramassage** — une ligne de ramassage du fil porte l'une de quatre marques, aucune n'étant une silhouette d'arme : une flèche qui monte du sol (arme de râtelier), la même avec une étoile (arme spéciale), une caisse (équipement) et une caisse avec une étoile (équipement qui change la partie : les socles de surbouclier et de camouflage) ; l'entrée « Armes et bonus » du filtre prend la flèche. Le fil et les pastilles de médailles dessinent aussi une médaille depuis une découpe de planche (`components/ui/MedalIcon.tsx`), comme la fiche ; une médaille à image seule est inchangée.
- **Rejeu : le panneau « Vue » refait autour de préréglages souples** — cinq rubriques en onglets (Joueurs, Carte, Objets, Fil, Son) remplacent la liste unique. Un préréglage (Complet, Combat, Déplacements, Objectif) est un point de départ, pas un mode fermé : dès qu'un réglage s'en écarte, le préréglage affiche « modifié », « Revenir à <préréglage> » le rétablit, et « Enregistrer comme ma vue » garde les réglages du moment sous un nom (Mes vues : trois au plus, renommables, supprimables). Le choix « À l'ouverture d'un rejeu » applique la dernière vue utilisée, un préréglage ou l'une de Mes vues ; une vue peut aussi être rattachée à un type de partie lu dans le film (à drapeau, à crâne, à VIP, à bombe, à zones, ou sans objectif) et passe alors avant la vue d'ouverture, pour ce type seulement. Jusqu'à cinq réglages s'épinglent dans une rangée d'accès rapide (les mêmes interrupteurs, avec la raison quand l'un ne s'applique pas au match). Un préréglage ou une vue enregistrée n'écrit jamais un réglage partagé avec une autre page (fond, traits du relief, plan des murs, orientation) : la Tactique et « Occupation du terrain » montrent ce qu'elles montraient avant (garde-rail `sharedSettings.guard.test.tsx`, 29 réglages partagés) ; les traits du relief restent retenus par fond (allumés d'office sur le Relief seulement). « Réinitialiser » demande une confirmation et garde Mes vues, la vue d'ouverture, les épingles et les traits du relief. Les préférences déjà enregistrées sont migrées une fois (marque `replay-prefs-version` 2), sans réécrire aucune valeur existante. Vocabulaire : « Caméra : suivre » et « Point de vue » (la liste de la frise, et le choix « Qui » des calques de vies, qui disait « Joueur suivi »). La fiche d'un joueur gagne « Prendre le point de vue » (absent pour le joueur déjà regardé, grisé avec sa raison pour un joueur sans ligne de tableau de score).
- **Rejeu : la suite des collines jouées, en Roi de la colline** — une pastille en haut à gauche de la carte écrit les collines commencées à l'instant lu (« Collines A › B › C », la courante en gras), et la prochaine seulement quand la suite jouée montre un cycle complet répété ; sans colline commencée, rien n'est affiché.
- **Rejeu : plus de gestes dans la fiche du joueur** — le groupe « Gestes » gagne les coups de mêlée, les lancers amorcés, les accroupissements et les sauts lus sur le bouton de saut (champs publiés par le décodeur v1.6 ; le contrat sert `gestures`). Même mention « minimum » que les autres comptes que le film ne montre pas en entier.
- **Page du match : éliminations liées à l'objectif** — la section Objectifs gagne des colonnes selon le mode : porteurs du drapeau éliminés et rapatrieurs éliminés, éliminations en attaque et en défense sur les zones, porteurs du crâne éliminés, aides sur le VIP (champs déjà servis).
- **Administration : rejeux par version de schéma** — un panneau « Rejeux par version de schéma » dans la vue d'ensemble compte, titre par titre, les rejeux rangés au schéma courant, à un schéma antérieur et illisibles (`GET /admin/monitoring/replay-schema`, par la seule lecture de leurs petits fichiers d'en-tête) ; un titre sans rejeu rangé montre un bloc pointillé.
- **`levelup backfill-kickoff [--dry-run]`** — rattrape le coup d'envoi, sa source et le temps de jeu de chaque joueur sur les matchs déjà rangés (même fonction que le rattrapage du démarrage) ; `--dry-run` liste les écarts sans rien écrire, `--db` désigne une copie de la base. À lancer serveur arrêté.

### Modifié
- **Zones touchées : bras réunis, jambes réunies** — la silhouette, la barre du bloc « Précision », ses légendes et la carte « Zones touchées » de Tendances montrent cinq zones du corps (tête, torse, bassin, bras, jambes) au lieu de sept. Gauche et droite étaient celles de la cible : elles dépendaient de son orientation au moment du tir, pas de la visée. Les hachures du côté droit et la mention « Vue de face » disparaissent. Les réponses de précision gardent leurs sept zones ; `weapon_zones` de Tendances sert six lignes (`head`, `chest`, `pelvis`, `arms`, `legs`, `none`).
- **Précision : armes rangées par rôle** — chaque arme du bloc « Précision » porte la pastille de couleur de sa classe. Synthèse, Sessions et leur comparaison : une ligne par rôle, dépliable sur toutes ses armes (plus de plafond à vingt sur la Synthèse) ; sur la Synthèse, la silhouette « Zones touchées » suit le rôle ou l'arme choisis. Escouade : une fiche par joueur, rôles et armes alignés d'une fiche à l'autre, grisés quand le joueur ne les a pas utilisés ; la liste « Arme » disparaît. Séries temporelles : la carte « Précision » se choisit par rôle ou par arme. Tendances, « Précision par arme » : huit armes puis « Autres armes », dépliable (plus de plafond à douze). Les lignes d'arme servent `weapon_class` et `weapon_role` ; la série de précision accepte `precision_role`.
- **Décodeur de film v1.6.1 (`SchemaVersion` 127, fichier des faits 31)** — les constantes de schéma montent et tous les rejeux se régénèrent une fois. Vitesse : le décodeur lit un film sur plusieurs fils (`replay.Options.Vitesse`) ; les 13 films de référence prennent 71,6 s avec la v1.5.0, 35,8 s sur un fil et 27,8 s sur quatre. LevelUp règle le nombre de fils une fois, dans la configuration, d'après le profil de déploiement (`DeploymentCapabilities.DecoderThreads` : 1 sur un serveur hébergé ou la démo, 4 sur l'application de bureau et en développement) et le passe à chaque génération de rejeu (l'enfant de cuisson après synchronisation, l'action d'administration, `levelup backfill-replay`, `levelup replay-parc-vies` ; `replay-build` et `replay-worker` prennent `-fils`, un par défaut) ; la sortie n'en dépend pas. Côté servi : rien n'est ajouté (les calques neufs, santé et bouclier par vie, munitions, projectiles collés, candidats de socle et apparence restent dans le décodeur jusqu'à ce qu'un lecteur en ait besoin ; les répliques et les gestes sont servis, voir Ajouté) ; les éliminations et actions de score d'un bot sont servies, rattachées à leur joueur par `place` à la seule table du roster, et `xuid` devient facultatif sur les deux types ; les formes d'équipement que le manifeste du titre marque `kind = "deployed"` sont passées au décodeur pour qu'un mur déployé ne devienne pas un socle ; un socle d'équipement (mur, capteur, grappin, répulseur, propulseur...) est nommé dans l'infobulle du rejeu au lieu d'afficher sa clé, et joue le son d'apparition d'équipement avec l'encre de l'équipement au lieu de ceux d'un râtelier d'arme. La courbe du score personnel peut redescendre (pénalité de suicide ou de trahison) et un total peut être négatif : le bulletin de vérité compte un score négatif sans retirer de lectures justes aux autres joueurs. Un rejeu pèse environ 45 % de plus (le plus gros des films de référence : 7,8 à 11,4 Mo compressés) ; le plafond de dépôt de l'ouvrier de construction reste 16 Mio. Crédits : `docs/FR/ACKNOWLEDGMENTS.md`.
- **Décodeur de film v1.5.0 (`SchemaVersion` 126)** — recopiés dans le document servi, le contrat OpenAPI et les types web : `reloads[]` (un rechargement par joueur, un minimum quand une trame du film est arrêtée), `eliminations[]` (une par auteur et par image, avec les marques tête et parfait tirées des compteurs datés du jeu : vrai, faux ou inconnu), la commande de déplacement tenue (`stances[]` de genre `moveCommand`), le verdict de la comparaison du score au tableau du film (`coverage.scoreActions.complete` devient faux quand le tableau montre plus de points que les actions publiées), le véhicule porteur d'une tourelle lu à sa création, et huit compteurs de mode nommés (éliminations de celui qui rend le drapeau, en rendant et en portant, éliminations offensives et défensives de base, éliminations du VIP, aides contre le VIP, éliminations en étant VIP). Le coup d'envoi (`t0FilmMs`) est le départ de l'horloge de la première manche, 0,3 à 0,9 s plus tôt que le premier mouvement détecté ; les tirs sont lus à tout rang d'une trame (environ 30 % de plus) ; l'arbre des actions du build `HI_1_11_0` en Grande bataille est réaligné ; une émission de compteur hors domaine est jetée en entier (un faux portage de drapeau de 94 s disparaît). Les compteurs de couverture que rien ne lit sortent des miroirs servis.
- **Mise à jour vers la 8.3.0 : étapes de schéma, rattrapage du coup d'envoi, puis recalcul des notes** — le coup d'envoi vient de l'horloge du jeu (ADR 0050) : les trois révisions `kickoff-2026-11-24b`, `perf-2026-11-24b` et `lusr-2026-11-24b` montent ensemble (la révision des dérivations aussi). Au premier démarrage de la version, deux étapes de schéma passent (`shared_highlight_events_dedupe_v1`, Halo Infinite seul, qui reconstruit la table des temps forts sans les doubles, et `shared_medals_earned_view_v2`), le coup d'envoi de tous les matchs est rattrapé (il lit les rejeux rangés, comme `levelup backfill-kickoff`), puis les notes de tous les joueurs sont recalculées, joueur par joueur. À la première passe film de chaque titre, la marque « film absent » est retirée des matchs dont le film est complet à l'archive (ligne de journal « marques retirées »). Les rejeux doivent donc être régénérés avec le décodeur v1.6.1 AVANT ce premier démarrage. Après la régénération, serveur arrêté, relancer `levelup backfill-usage-summary` (une fois : révision `lu2`), puis le recalcul des citations, `levelup backfill-lead-share` et `levelup backfill-killsource`, chacun décrit sous Corrigé. `backfill-killsource` exige les films à l'archive : sur le site hébergé, dont l'archive a été vidée, il ne recalcule rien.
- **Distances affichées en vrais mètres** — une unité du jeu vaut 10 pieds, soit 3,048 m, et toute distance lue dans le film était affichée comme si elle était en mètres. Elles passent désormais toutes par un seul helper (`lib/formatters/distance`, jumeau Go `gameunits`, le facteur étant interdit ailleurs par un garde-rail web et un garde-rail `archlint`, avec un test de parité) : portée des armes (Synthèse, Comparer, Explorateur, Séries temporelles), distances d'élimination et records de distance de la page du match, rôles de portée (Escouade, Session), Tactique (fiches de mort, tuiles, grille, médianes ; les coordonnées d'une case de la grille perdent leur unité) et flèche hors cadre du rejeu. Toute distance affichée est donc environ trois fois plus grande qu'avant. Les 22 champs d'API de distance ne sont pas renommés : leur description de contrat dit unités du jeu (1 unité = 3,048 m), et `rayon_m` et `rayons_radar_m` vrais mètres. Tactique : la portée du radar (18 m en arène, 24 m en Grande bataille, vrais mètres) était comparée à des distances en unités du jeu, si bien que le rayon appliqué était d'environ 55 m ; elle est maintenant comparée dans une seule unité (environ 18 m), donc davantage de morts sont comptées « isolées » et les comptes « dans le rayon » changent. Les seuils réglés sur des unités du jeu mais étiquetés en mètres ont leur étiquette corrigée, comportement inchangé.
- **Le démarrage n'attend plus la résolution des comptes** — le serveur résolvait tous les comptes Xbox (jusqu'à 20 s chacun, six à la fois) avant d'ouvrir. Le pool de jetons est maintenant créé vide, les comptes se résolvent en tâche de fond et chacun entre dans le pool dès qu'il est résolu ; le port s'ouvre aussitôt. Une acquisition attend, dans la limite de son délai, le compte visé (ou le premier compte partageable) ; un compte sans accord de mise en commun n'est ni servi aux autres ni ouvert à l'emprunt, et un retrait de consentement fait pendant la résolution est conservé ; chaque échec de résolution est journalisé ; le catalogue, le balayage des noms d'assets et la personnalisation du Spartan attendent la fin de la résolution avant leur première passe ; l'arrêt l'annule. Deux lignes à lire au journal : `pool: créé vide…`, puis le bilan avec `resolve_ms`. Mesuré sur un banc simulé de douze comptes : 665 ms avant, moins de 1 ms après ; le temps réel jusqu'à « serveur prêt » n'est pas mesuré.
- **Archive des films : coupée par défaut sur le site hébergé** — le calcul des frags écrivait à l'archive chaque film téléchargé, sans lire le réglage « archiver les films ». Il le lit maintenant pour chaque film : coupé, le film est décodé depuis la mémoire et n'est pas écrit, sauf quand ce serveur cuit lui-même le rejeu dans le même cycle (il relit le film puis le retire). Le défaut vient d'une capacité du profil de déploiement (`ArchiveFilmsByDefault`) : actif sur le bureau, en développement et en démonstration, coupé sur le site hébergé ; une valeur enregistrée gagne toujours. Exploitant : avant de déployer, lire `archive_films` et `replay_retention_months` dans `app_settings.json` du serveur. Avec `archive_films` absente et une durée de conservation au-dessus de 0, la durée est ramenée à 0 (illimitée) avec un seul avertissement ; avec `archive_films: true`, le site continue d'archiver tant que la clé n'est pas passée à `false` (`PATCH /settings`, refusé tant que la durée de conservation dépasse 0). Quand l'archive ne grossit plus (le compteur `killsource_films_non_archives` monte), la minuterie de purge horaire des films du serveur peut être retirée.
- **Fichiers tactiques compressés** — le fichier tactique d'un rejeu s'écrit et se lit en `rasters/{short8}.json.gz`. Un `{short8}.json` laissé par une version ancienne n'est plus lu ; il est supprimé quand son rejeu est réécrit et par les purges. La lecture des réapparitions des autres matchs de la carte passe par un cache par fichier (relu quand la date ou la taille change). Contrôle : `zgrep -l '"schema_version":8' <data>/cache/replays/<titre>/rasters/*.json.gz`.
- **Fermeture par Échap et par clic dehors** — douze écrans (réglage audio et visualiseur des médias, liste des auteurs, tiroirs d'élément et de retours, personnalisation du Spartan, visionneuse du passe de combat, lancement de campagne, menus d'expérience et de vue, recherche de pseudo, notifications) passent par le même mécanisme : Échap ferme une couche par frappe ; sur les menus à bouton (réglage audio, liste des auteurs, menus d'expérience et de vue, notifications), il rend le focus à ce bouton. Les menus d'expérience et de vue, qui ne fermaient qu'au clic dehors, ferment aussi par Échap. Treize autres composants de la barre de navigation, des boîtes de dialogue et des filtres (boîte d'alerte, infobulle, bouton d'aide, boîte « À propos », sélecteur de joueur, sélections multiples, bulle du rail, menus mobiles, champ de recherche de pseudo, pastille d'analyse en attente) prennent le même mécanisme : Échap ferme aussi les cinq qui ne l'écoutaient pas, et des couches empilées se ferment une par une ; la boîte du sélecteur de médias écoute Échap de la même façon, et les menus d'expérience et de vue annoncent leur état ouvert aux lecteurs d'écran. Le garde-rail des couches balaie désormais `components/`, `lib/` et les fichiers `.ts` de `features/`, avec sept exemptions datées.
- **Contrôle des couleurs en dur** — les dégradés et les ombres en couleur nommée (`from-`, `via-`, `to-`, `shadow-`) sont refusés, ainsi qu'un marqueur `color-allow` posé sur une ligne sans couleur.
- **Crochet `go vet` d'avant commit** — il vérifie les cibles de la CI et bloque sur une faute, au lieu de toujours réussir.
- **Replay : un document plus léger à charger** — la page du rejeu demande le document sous une forme en colonnes (`?encoding=columns` sur `GET /players/{slug}/matches/{id}/replay`, un encodage de transport du même document, générique pour tous les champs) : le plus gros rejeu passe de 8,54 à 2,11 Mo compressés, le médian de 1,09 à 0,30 Mo. Sans le paramètre la réponse est inchangée ; le web défait les colonnes avant le contrôle du contrat.
- **Briques publiées** — `halo-infinite-film-decoder` v1.6.1 (v1.3.9 en 8.2.1) ; les autres briques ne changent pas.
- **Rejeu : éléments des joueurs masqués** — un élément partagé par plusieurs joueurs (effet de mort, arme lâchée, poussée) se dessine dès qu'un de ses joueurs est affiché ; un élément sans joueur reste dessiné.
- **Frise du rejeu** — sur la rangée du joueur regardé, les éliminations sont dans la moitié haute et les morts dans la moitié basse ; la rangée des coéquipiers ne change pas.
- **Décodeur de film v1.4.1 (`SchemaVersion` 125)** — recopiés dans le document servi, le contrat OpenAPI et les types web : `hits[]` (une entrée par touche, marquée estimation), `damage[]` (une entrée par coup avec ses points de bouclier et de corps, `measured`), `shotStats[]` par joueur (tirs, tirs écrits, touches, couverture, `sufficient`, `damageDealt`, `damageTaken`) avec ses seuils dans `coverage.hits`, la jauge de retour du drapeau lue trame par trame, `rules.flagReturnS`. `flagReturnZone.resetSeconds` devient facultatif : publié seulement depuis la variante, absent sinon ; sans lui, le rejeu ne dessine ni la zone de retour ni sa jauge, et le défaut `reset_seconds` du manifeste du titre (30 s), que le décodeur ne lit plus, est retiré avec son champ de chargeur. Le siège de chaque occupant de la table du film se lit aux listes de la session. Touches et dégâts sont des estimations : tirs, touches et dégâts d'un joueur ne s'affichent que sous `shotStats[].sufficient` (mesuré sur 193 films contre les statistiques officielles : 591 joueurs suffisants sur 2 560 ; pour eux, touches à 10 % près pour 81 %, tirs pour 86 %, dégâts infligés / subis pour 76 % / 75 %). La table des effets de dégât, la table des montants et la répartition bouclier / corps viennent de libfilmshell (Den), crédité dans le décodeur. Fixtures de contrat et instantané `film-source` régénérés au 125. Un rejeu généré avant cette version est reconnu « à refaire » ; la régénération reste une décision de l'utilisateur.
- **Rejeux : une seule forme de stockage, `.json.gz`** — le serveur ne lit et n'écrit que `{short8}.json.gz`. Un rejeu `{short8}.json` non compressé laissé par une ancienne version n'est plus lu, listé ni compté : il vaut « sans rejeu », et rien n'est supprimé sur le disque. Il ne se refait seul que si son match fait partie des 64 matchs éligibles les plus récents du registre (le rattrapage après synchronisation, cinq au plus par cycle, tant que le film est disponible) ; la file de régénération ne le refait jamais (elle ne liste que les rejeux `.json.gz`), et sur le site hébergé aucun écran ne propose de générer un rejeu absent (l'application de bureau, elle, offre le bouton « Générer le rejeu ») : un match plus ancien y affiche « Aucun rejeu 2D disponible pour ce match » tant que `levelup backfill-replay` (ligne de commande, non livrée avec l'application Windows) ou l'action d'administration `POST /api/v1/admin/actions/replay-build/run` (API seule, un match) ne l'a pas refait. `--garder-documents` de `levelup replay-parc-vies` dépose désormais `documents/<id>.json.gz` par la porte des rejeux, la forme que `internal/replaydiff` et `cmd/replay-verite` savent ouvrir.
- **`replay-corpus-gate` : cache de la base à reconstruire** — les rejeux de base mis en cache se rangent en `<témoin>-<empreinte>.artefact.json.gz` ; les entrées écrites avant (`.artefact.json`) sont ignorées avec un avertissement et la base est recuite au prochain passage.
- **Fichier tactique au format 8, `spawn_model.json` à la révision 2** — `TacticalRasterSchemaVersion` passe de 7 à 8 et le fichier du modèle de réapparition à la révision 2. Un fichier tactique au format 7 n'est plus lu : son match sort de la Tactique tant que le fichier n'est pas réécrit. `DerivationsRev` passe à `derivations-2026-11-17` : le rattrapage des dérivations qui suit chaque cycle de synchronisation réécrit alors le fichier au format 8 depuis le rejeu déjà rangé, sans lire aucun film, à raison de cinq rejeux par cycle parmi les 64 matchs éligibles les plus récents du registre, jamais en un lot au démarrage (toutes les familles de dérivations sont rejouées avec lui). Les autres matchs sont réécrits par la régénération des rejeux (la régénération au schéma 125, décision de l'utilisateur) quand leur film est encore dans l'archive, ou par `levelup tactical-rasters --backfill`. Quand le film a expiré, la file de régénération du bureau réécrit le fichier tactique périmé depuis le rejeu rangé, sans le film (le contrôle du format ne lit plus que l'en-tête du fichier : 0,25 s au lieu de 27 s pour 1 455 fichiers).
- **Réapparitions : ligne de vue et repli sur l'écart de 4 à 15 s retirés** — le modèle de réapparition ne lit plus la ligne de vue (clé `ennemis_a_vue_40m` de `spawn_model.json`, option `--ligne-de-vue` de `spawn-model fit`), et un match sans lecture du film n'a pas de réapparitions, au lieu d'en avoir une décidée sur l'écart entre une mort et la vie suivante : dégradation nommée et journalisée, avec les états vides de la Tactique et du calque du rejeu.
- **Routes de réapparition : champs de diagnostic retirés** — `GET /matches/{match_id}/replay/reapparitions` ne rend plus `family`, `model`, `model_date`, `matches_on_map`, `candidates`, `discarded_deaths`, `sample_step_ms`, le `z` des morts et réapparitions ni le `outside_zone` de chaque échantillon ; `POST /players/{slug}/tactical/{map_id}/reapparitions-adverses` ne rend plus `map_id`, `matchs_filtres`, `matchs_retenus`, `matchs_sans_equipe`, `zone.volume_index`, `sans_zone` ni de `raison` par répartition (la raison reste sur la réponse). Le journal du serveur garde les comptes.
- **Séries temporelles : Mainmise par match retirée** — `match_rows[].lead_share` et `lead_changes` ne sont plus dans la réponse ; l'agrégat par mois ne change pas.
- **Probabilité de réapparition : le motif du refus s'affiche** — quand la probabilité n'est pas calculable (pas de modèle, carte inconnue, pas assez de matchs, pas de zone, pas de réapparition), le bouton « Vue » du rejeu et l'état vide de la Tactique « Réapparitions adverses » disent pourquoi, en français et en anglais.
- **`mapfond-build` : surface réduite** — options `-rogne-publie` et `-rapport` retirées (le tableau avant / après reste : `--rapport-tsv` avec `--avant-dir`), 14 réglages par carte sans usage retirés de `map_fond_reglages.json`, et un réglage inconnu est refusé au chargement du fichier.
- **Rejeu : ligne du fil des éliminations** — une ligne par élimination aux colonnes fixes, dans l'ordre instant, lieu, tueur, arme, victime, puis les médailles (la colonne du Standard les garde ; le fil posé sur le plan non). Le lieu est désormais celui de la VICTIME, il était celui du tueur : `model/feedZone.ts` et `hooks/useFeedZones.ts` remplacent `killerZone.ts` et `useKillerZones.ts` (règle de nommage et jeu de cas partagé inchangés). L'assistance et le badge du porteur de drapeau passent dans l'infobulle de la ligne.
- **Rejeu : médailles lues dans le document de rejeu** — le fil et la fiche du joueur lisent `medals[]` et `medalLabels` du document (`model/matchMedals.ts`), et non plus les événements du match. Un document sans `medals` n'affiche aucune médaille, sans repli sur l'autre source.
- **Rejeu : l'orientation de la carte est « Auto » par défaut** — sans choix retenu pour la carte, elle se tourne d'un quart de tour toute seule quand elle gagne au moins 25 % de surface dans la boîte que l'écran lui offre (elle ne revient droite que sous 20 %), réévaluée après chaque redimensionnement stabilisé et jamais écrite dans les préférences. Le panneau « Vue » gagne une position « Auto » avant 0° / 90° / 180° / 270° ; le bouton « Plan tourné » de la barre d'une ligne retient 0° pour la carte ; un choix déjà retenu est gardé. La Tactique et « Occupation du terrain » appliquent la même règle sur leur propre zone d'affichage (un choix retenu pour la carte prime toujours). La règle n'a qu'un appelant (`lib/replay/useAutoTurned.ts`, gardé) ; son état est rangé avec sa portée (un match, une carte), jamais repris du match précédent, et gelé pendant un export.
- **Coup d'envoi du match : une définition, une résolution, une écriture (ADR 0050)** — le coup d'envoi est l'instant où l'horloge du jeu démarre. `timeline.ResolveKickoff` est le seul point de décision, dans un ordre fixe : le coup d'envoi publié par le rejeu tel quel, puis l'estimation de l'API (un appel), sinon inconnu ; la source est rangée avec la valeur (`match_registry.real_start_source`), et un coup d'envoi pris au film ne redescend jamais faute de rejeu lisible. Un coup d'envoi du rejeu hors de la fenêtre du match est refusé et compté. `timeline.ForMatch` est le seul lecteur (coup d'envoi inconnu : la chronologie part du début du match, les replis « coup d'envoi = 0 » dispersés disparaissent), deux fragments SQL (coup d'envoi, temps de jeu) remplacent les variantes, et deux garde-rails interdisent de lire ou d'écrire les colonnes ailleurs (`archlint/kickoff_read_guard_test.go`, `archlint/kickoff_write_guard_test.go`). `persist.KickoffPersister` écrit le coup d'envoi, sa source et le temps de jeu de chaque joueur dans une seule transaction, depuis la synchronisation et depuis la publication du rejeu. Au démarrage, quand `kickoff_revision` du `sync_meta` partagé diffère de `timeline.KickoffRev`, le rattrapage passe avant le rejeu des notes ; `KickoffRev` entre dans l'empreinte des révisions des notes, donc les notes sont rejouées au premier démarrage de la version. Mesuré sur une copie de la base : 2 045 matchs, 1 447 par le film, 587 par l'estimation, 11 inconnus ; 13 coups d'envoi changent et 9 873 temps de jeu changent (médiane -8 s) ; un second passage n'écrit rien. Les trois colonnes mortes (`t0_quality`, `film_match_start_ms`, `playable_duration_seconds`) restent dans la table jusqu'à sa prochaine reconstruction, DuckDB refusant `DROP COLUMN` sur une table à clé et index.
- **En-tête du match : `gameplay_duration_seconds`** — remplace `playable_duration_seconds` sur `MatchViewHeader` et `SquadMatchHistoryRow` : la durée du registre moins le coup d'envoi, celle que le découpage de la Dominance emploie aussi. La durée jouable de l'API (fausse en classé Arène) n'est plus ni lue ni écrite. Mesuré sur 33 matchs avant et après : la durée de l'en-tête perd 1 s sur 22 d'entre eux (troncature) ; la Dominance, la fiche, l'accueil et la note sont inchangés. `openapi.yaml` et les types web sont régénérés.
- **Rejeu : corrections décidées à l'écran** — les commandes de la barre d'une ligne sont des carrés de 30 px (rayon 8 px) sans bordure ni fond au repos, la lecture reste un rond plein de 36 px ; capture, export et enregistrement sont des boutons ordinaires, sans cartouche ; la fenêtre de fiche se pose à 8 px sous le haut du bloc du plan, quelle que soit la fiche cliquée ; le Standard est un seul bloc arrondi qui porte la carte et la colonne ; la barre du Cinéma est sous le bloc du plan, sur le fond de la page ; les marges du Plein cadre sont de 16 px sur les côtés et de 6 px en bas (`model/cotesCorps.ts`, une valeur par cadre, que la règle de tenue de la rangée lit aussi) ; les lignes du fil qui concernent le joueur suivi prennent un fond légèrement teinté (jeton, sans liseré ; `model/feedFollowed.ts`) ; Suivre / Seul / Masquer forment un segment de trois colonnes égales. Gardés tels quels, par décision : la fenêtre de fiche ne défile que par le bas, l'infobulle de « Plan tourné » ne porte pas le gain, et le curseur de volume reste visible.
- **Rejeu : tirs à la tête lus sur le compteur du jeu** — la ligne « Tirs à la tête » de la fiche montre le compteur daté du tableau du jeu à l'instant lu (valeur seule, sans « sur N mesurées ») ; la ligne est absente quand le film ne donne pas le compteur du joueur. L'estimation par les coups fatals et sa note sont supprimées.
- **Rejeu : fiche du joueur, une ligne par arme et un seul score** — « Tirs et dégâts » montre une ligne par nom d'arme (deux variantes d'une même arme s'additionnent), et l'infobulle de la tuile et la fiche lisent le score à l'instant par une même fonction gardée (`model/playerInstantScore.ts`, garde-rail `scoreSingleSource.guard.test.ts` ; quand la garde refuse, l'infobulle n'affiche pas de score).
- **Escouade : les taux par minute sont facultatifs** — `kills_per_minute`, `deaths_per_minute` et `assists_per_minute` quittent les champs obligatoires de la réponse de l'escouade : sans match retenu pour un coéquipier, la valeur est inconnue (un trou dans le graphe), pas zéro. Une escouade dont les comptes sont mesurés à zéro garde des taux de 0.
- **Contexte du rejeu : la clé de requête porte la langue** — la réponse porte des libellés traduits (carte, mode, playlist, rang, équipe), donc `queryKeys.matchReplayContext` contient désormais la langue.

### Supprimé
- **Précision par arme calculée sur le film** — le calcul qui reconstruisait la précision et les distances de touche d'une arme à partir du film (`weapon_accuracy_film`, le persisteur des distances de touche et la lecture des touches du collecteur d'éliminations) est retiré avec ses tests : il n'était jamais affiché à l'écran. Les `hits[]` et `shotStats[]` du décodeur restent la source de lecture.
- **Page du match : `team_tab.nemesis`** — n'est plus servi (builder Go, OpenAPI, types web) : les cartes de la page du match calculent la némésis et le souffre-douleur depuis `combat_tab.highlight_events` ; `KdIndicatorCard`, qui n'était monté nulle part, part avec lui.
- **Variable d'environnement `LEVELUP_SYNC_RESOLVE_ASSETS`** — la résolution des noms d'assets pendant la synchronisation est toujours active ; la variable n'est plus lue.
- **Compression des rejeux** — la commande `levelup replay compress` et l'étape de compression en fin de file de régénération des rejeux, avec leurs compteurs (`replay_regen_compressed_total`, `replay_regen_compress_failed_total`, la jauge `replay_regen_raw`, `replay_artifact_duplicate_files_total`, `replay_artifact_link_fallback_total`, `replay_artifact_link_error_total`). `GET /desktop/replay-regen` ne rend plus `raw`, `compressing`, `compressed` ni `compress_failed`, et la carte Rejeux ne propose plus de compresser.
- **Requête d'historique de note** — `StatsRepository.LoadLUSRHistory` et le SQL `Q24LUSRHistory`, sans appelant de production, sont supprimés avec leur interface, leurs faux, leurs tests et leur entrée d'allowlist.
- **Rejeu : l'ancienne colonne de fiches** — `ui/ReplayTeams.tsx`, `ui/ReplayTeamHeader.tsx` et `model/cardDensity.ts` (la fiche de 235 px et son choix de densité) sont supprimés avec leurs tests et les fixations `replayTeams.4v4.html` / `replayTeams.6v6.html` ; les lignes et la rangée de fiches les remplacent.
- **Rejeu : la fiche qui prenait la place du fil** — la fiche et son bouton « Retour au fil » disparaissent (la fiche du Standard remplace la colonne et revient à « Équipes » ; le Cinéma et le Plein cadre ouvrent une fenêtre), ainsi que les anciennes listes de totaux de la fiche (`ui/ReplayPlayerPanelList.tsx`, `model/playerPanelFormat.ts`).
- **Rejeu : les trois boutons de cadre de l'en-tête de la page** — remplacés par les icônes de cadre de la barre de lecture.
- **Rejeu : la touche `F` comme raccourci du plein écran du navigateur** — elle ouvre le Plein cadre ; le bouton « Plein écran » de la barre de lecture est le seul geste de l'application pour le plein écran du navigateur.
- **Commandes `backfill_t0`, `backfill_t0_film`, `backfill_time_played` et `investigate_matches`** — remplacées par `levelup backfill-kickoff` ; `analysis/spawn_detection.go` et les tests et paires de la baseline du code supprimé partent avec elles. Les cotes `GABARIT_NORMAL` de l'ancienne fiche et les branches mortes de `ReplayCountersBadge.tsx` sont retirées aussi (un cliquet interdit leur retour).
- **Contexte du match : champs de médaille sans lecteur** — les événements de médaille de `MatchHighlightEvent` ne portent plus `medal_label`, `medal_description`, `medal_image_url` ni `medal_name_id`, et `MedalImageURL` quitte les trois adaptateurs de titre (le document de rejeu est la seule source des libellés de médaille). `medal_name` était gardé à ce moment-là et part avec l'entrée suivante. `openapi.yaml` et les types web sont régénérés.
- **Champs servis sans lecteur et code sans appelant** — `combat_tab.nemesis_duels` (et `MatchNemesisRow`), `medal_name` des événements du match (et sa lecture SQL), le bloc `team_tab.nemesis` du fichier de référence (golden), `ComputeAntagonistCounts`, `ComputeModeCategoryAverages` (et ses types), `TitleDataAdapter.LoadMatchSummaries` avec ses trois implémentations et la source d'historique Halo 5 qui ne servait qu'elle, avec leurs tests et leur câblage. Le contrat et les types web sont régénérés.

### Corrigé
- **Médailles du bouclier** — trois défauts. Deux éliminations au même instant ne s'inversent plus d'une lecture à l'autre du fil des morts (tri par instant, puis tueur, puis victime). Un match dont le fil des morts ou les équipes n'ont pas été lus ne reçoit plus la révision des Vengeurs et du bouclier : le rattrapage du résumé d'usage le reprend (`levelup backfill-usage-summary` recalcule chaque match une fois : révision `lu2`). La médaille Vengeur héritée de l'ancien calcul ne revient plus sur un match dont la passe de LevelUp a trouvé zéro Vengeur sans écrire de ligne de joueur (nouvelle étape de vue `shared_medals_earned_view_v2`).
- **Coup d'envoi, trois points** — un rattrapage qui a écrit entre la lecture et l'écriture d'une publication de rejeu n'est plus écrasé par un plan périmé (les plans sont résolus de nouveau sous le segment d'écriture) ; un coup d'envoi `film` rangé et gardé parce que le rejeu est illisible est contrôlé contre la fenêtre du match ; les compteurs du coup d'envoi de la synchronisation disent qu'ils comptent une résolution (avant l'insertion), et l'import OpenSpartan compte après son insertion.
- **Temps forts écrits deux fois** — 172 matchs portaient chaque élimination, mort et médaille en double (une ancienne forme d'écriture sans code, puis la forme avec code ; ou un match entier réinséré par un rejeu). Le rejeu des événements ne réinsère plus une ligne déjà présente, et une étape de migration (`shared_highlight_events_dedupe_v1`, Halo Infinite seul, au premier démarrage) reconstruit la table sans les doubles (15 186 éliminations retirées sur la base de référence). La citation « Annexion forcée » ne compte une capture de zone qu'en Bases, une fois par joueur et par instant. Après la migration, recalculer les citations des matchs touchés (`levelup backfill --gamertag <joueur> --citations-recompute-all`).
- **Matchs marqués « film absent » dont le film est archivé** — 34 des 616 matchs portant la marque terminale avaient leur film complet à l'archive. À la première passe film de chaque démarrage, la marque est retirée de tout match dont le film est complet, et la passe ne la pose plus sur un tel match.
- **Un coup d'envoi juste refusé à cause d'une durée de registre fausse** — un match rangé à 21 s (7 minutes jouées) refusait le coup d'envoi publié par son rejeu. La fenêtre est maintenant bornée par le plus long temps de jeu quand la durée du registre est plus courte (ADR 0050). Révisions `kickoff-2026-11-24b`, `perf-2026-11-24b` et `lusr-2026-11-24b` : le rattrapage et le recalcul des notes se rejouent au premier démarrage de la version. La même fenêtre borne la mesure de la Mainmise ; pour recalculer les mesures déjà rangées des matchs touchés : `levelup backfill-lead-share --force --match <identifiants>` (serveur arrêté). La durée du registre elle-même n'est pas corrigée, et le temps de jeu DÉJÀ écrêté par une révision antérieure du coup d'envoi sur ces matchs (35 matchs sur la base de référence, environ 550 joueurs sans départ enregistré) n'est PAS réparé par cette version : la valeur de l'API n'est pas gardée en local, ces matchs demandent une nouvelle lecture de leurs statistiques.
- **Un faux porteur de drapeau en Grande bataille** — un portage de drapeau d'environ 94 s, produit par une émission de compteur hors domaine, n'apparaît plus (décodeur v1.5.0).
- **Scores en Grande bataille sur une ancienne version du jeu** — l'arbre des actions du build `HI_1_11_0` était décalé d'un rang, puis de deux : des actions de véhicule avaient un faux nom et de faux points, deux actions perdues reviennent (décodeur v1.5.0).
- **Score et rang d'un joueur à l'instant** — quand le film montre plus de points qu'on ne sait en expliquer, la fiche n'affiche ni score ni rang à l'instant, au lieu d'un chiffre faux.
- **Coup d'envoi du match** — lu à l'horloge du jeu plutôt qu'au premier mouvement : il tombe 0,3 à 0,9 s plus tôt, et le temps de jeu suit.
- **Escouade : un compte inconnu ne tire plus un taux par minute vers zéro** — un match où les frags, les morts ou les assistances d'un coéquipier sont inconnus sort du taux correspondant (numérateur et dénominateur), comme pour les dégâts.
- **Fond de carte d'Interlock : chemin du poste retiré** — deux dégradations du fichier publié portaient un chemin absolu ; `mapfond-build` ne garde que le nom du module dans une dégradation, et un garde-rail refuse dans les fonds publiés les chemins à lettre de lecteur et les chemins de dossier personnel (il ne voit ni un partage réseau ni les autres chemins Unix).
- **Escouade : frags, morts et assistances par minute sans les matchs sans durée** — un tel match ajoutait ses comptes sans ses minutes, ce qui gonflait le taux. Les trois valeurs suivent la règle des autres valeurs par minute (`analysis.PooledPerMinute` : somme des comptes sur somme des minutes jouées, matchs sans durée exclus).
- **Équipements lâchés en mourant sous-comptés** — dans la grille « Usage d'équipements, par joueur » de la page du match, un lâcher est daté juste après la mort, quand la place n'a souvent plus de propriétaire, et se perdait. `gestureOwner` (`model/equipmentGestures.ts`) l'attribue désormais au joueur qui occupait la place à l'image précédente, à défaut à son dernier propriétaire connu, jamais au joueur qui reprend la place. Les « Lâché » montent et la part « Gardé sans servir » de chaque pile baisse d'autant.
- **Rejeu : un joueur qui quitte n'est plus donné mort** — une dernière vie close par la suppression du corps, sans compte à rebours de réapparition, suivie de la fermeture de la présence du joueur avant la fin du match, est un départ et non une mort : aucune ligne « mort » dans le fil (`model/departureLogic.ts`), et la fiche et la tuile disent « a quitté la partie » de ce moment jusqu'à la fin. Un joueur mort puis parti garde sa ligne « mort » et passe à cet état quand sa présence se ferme. Un document sans présence publiée se lit comme avant. Sur les 1 455 rejeux du poste de développement, 884 départs sont reconnus.
- **Rejeu : réapparitions avant le coup d'envoi** — une vie finie avant le début du match ne compte plus comme une réapparition dans la fiche.
- **Rejeu : le nom de repli d'une grenade est traduit** — le nom « rang N » d'une grenade passe par les dictionnaires, en français et en anglais.
- **Rejeu : Seul et Suivre ne se contredisent plus** — « Seul » sur un joueur arrête le suivi d'un autre, et suivre un autre joueur lève « Seul ». Le point de vue est rangé avec son match et repart de zéro à chaque match, et la sortie d'un Plein cadre né du geste rend aussi le plein écran du navigateur, par tous les chemins (touche `F`, icône « Standard », « Quitter ») ; un plein écran refusé ou absent ne bloque plus le geste suivant.
- **Rejeu : rangée de fiches stable au seuil de largeur** — une marge de 24 px sépare « la rangée tient » de « elle ne tient plus », pour la rangée et pour l'emplacement du score : la rangée ne bascule plus entre deux dispositions près du seuil.
- **Rejeu à la demande : durcissement** — une demande reprise après un redémarrage est revalidée par la sonde du match avant tout téléchargement ; un nouvel essai après un échec passe d'abord les contrôles d'état ; le film téléchargé est retiré du disque après un échec définitif quand l'archive est désactivée ; la capacité est limitée au bureau et au poste de développement non exposé (`config/deployment.go`) ; le bouton n'est pas proposé quand le jeton du joueur demande une reconnexion, et « Réessayer » est retiré pour un jeton indisponible ; un jeton refusé pendant la résolution du film est retenté avec un jeton frais ; un échec de jeton mémorisé est périmé quand le jeton revient ; et un film introuvable dans les 5 minutes qui suivent la fin du match n'est pas « film absent » : la demande échoue en « film pas encore disponible », réessayable. Seul `tokencache.ResolveFreshPlayerTokens` est admis par le garde-rail des jetons de génération.
- **Téléchargements de fond : plus le jeton d'un autre joueur** — le catalogue, la configuration des playlists et le manifeste d'un film prenaient le jeton du premier profil rafraîchissable, sans accord de mise en commun (ADR 0038). Le jeton vient maintenant de la source de lecture publique de la mise en commun ; sans compte consentant, rien n'est téléchargé et l'erreur typée `wire.ErrNoPublicReadToken` est journalisée, sans conseil de recapture. Un garde-rail interdit dans `internal/api/wire` un rafraîchissement de jeton combiné à un parcours des profils.
- **Emprise : la part de vies « hors radar »** — la portée du radar (vrais mètres) était transmise au décodeur comme si elle était en unités du jeu, si bien que la part de vies hors radar (`beyond_ms`, table `match_life_placement`) était sous-estimée ; sur la base de référence, 304 576 vies sur 1 454 matchs portent la valeur basse. La portée est maintenant convertie une fois avant d'être transmise (`radar_m` reste en vrais mètres) et le rapport médiane sur portée compare dans une seule unité. La révision du placement monte (`placement-2026-11-24`) ; la prochaine passe `levelup backfill-killsource` sur les matchs recalcule les vies rangées (elle décode les films : il lui faut les films à l'archive, un match sans film garde son ancienne valeur sous-estimée ; aucune passe ne part seule, donc les anciennes valeurs restent affichées tant qu'elle n'a pas tourné).
- **Page du match : ordre stable des rencontres** — les égalités de matchs en commun de la section « rencontres » de l'onglet d'équipe sont départagées par l'identifiant du joueur, si bien que l'ordre ne change plus d'une lecture à l'autre.
- **Tableau « Impact des coéquipiers » : pas de bloc sans équipe alliée lue** — le bloc par session n'est plus publié quand l'équipe alliée du joueur principal n'a pas été lue (motif journalisé) ; chaque colonne de match garde 44 px au moins et la matrice défile ; sept ré-exports de types sans lecteur sont retirés.
- **Alerte « zero-insert prolongé » et avertissement de mise en commun** — l'alerte ne voyait que les matchs rangés par le cycle : un match rangé par le déclencheur de fin de partie la faisait sonner à tort. Le compteur lit maintenant aussi le dernier match connu du joueur, et l'alerte ne sonne que si aucun match n'est arrivé, par aucune voie, sur la fenêtre, puis une fois au seuil et tous les 48 cycles au lieu de chaque cycle. L'avertissement « aucun compte n'a consenti à la mise en commun » (jeton de lecture publique) part une fois par épisode au lieu de chaque mise en file ; le retour d'un jeton clôt l'épisode.
- **Rareté d'une médaille lue dans un ordre fixe** — `medalLabelOf` parcourt les langues dans l'ordre de `i18n.Locales()`, là où il parcourait une table sans ordre. Un fichier tactique illisible a son propre compteur et son propre message dans `replayartifact/gate.go`.

## [8.2.3] - 2026-11-23

> Correctif de la synchronisation automatique du site hébergé : un Halo qui limite les requêtes n'empêche plus les nouveaux matchs d'arriver.

### Corrigé
- **Nouveaux matchs gardés pendant le rattrapage** — quand Halo répondait « trop de requêtes » (HTTP 429) pendant la lecture de l'historique ancien d'un joueur, toute la synchronisation automatique de ce joueur échouait et ses nouveaux matchs n'arrivaient pas. Les nouveaux matchs sont désormais lus et rangés en premier ; un échec de lecture de l'historique ancien ne fait que reporter ce rattrapage au cycle suivant. Chaque page de la liste des matchs est retentée quelques fois avant d'abandonner, et les rattrapages de plusieurs joueurs se lisent l'un après l'autre au lieu de tous en même temps.

## [8.2.2] - 2026-11-23

> Correctif de la synchronisation automatique : l'historique ancien revient, pas seulement les nouveaux matchs.

### Corrigé
- **Anciens matchs rapatriés par la synchronisation automatique** — en 8.2.1, la synchronisation automatique ne récupérait que les nouveaux matchs, et l'historique ancien d'un joueur restait hors d'atteinte (issue #213). Chaque synchronisation automatique rattrape désormais jusqu'à 200 matchs plus anciens par passe, une passe toutes les 10 minutes tant que l'historique n'est pas complet, pour Halo Infinite et Halo 5 ; ensuite, seuls les nouveaux matchs sont récupérés. Les parties personnalisées ne sont pas synchronisées. Un seul moteur rattrape l'historique (le cycle de l'ordonnanceur) ; chaque passe reprend là où la précédente s'est arrêtée ; 200 matchs au plus par cycle, partagés entre les joueurs qui rattrapent ; la cadence de 10 minutes ne tient que si le cycle progresse et reprend après un redémarrage.
- **Matchs oubliés derrière une partie d'un coéquipier** — la récupération des nouveaux matchs s'arrêtait au premier match déjà connu ; une partie rangée d'abord par un coéquipier cachait les parties jouées juste avant. Elle s'arrête désormais après 25 matchs connus d'affilée.
- **Matchs introuvables et échecs durables** — un match introuvable chez Halo n'est plus redemandé ni compté comme ajouté ; un match qui échoue trois passes de suite est mis de côté puis retenté après 24 heures ; une panne de l'API ne met plus aucun match de côté.
- **Reprise après fermeture** — un cycle lancé juste après un redémarrage ne reste plus bloqué ; l'enregistrement d'un gros lot attend selon sa taille ; une lecture en échec de l'état de l'historique n'est plus prise pour un historique complet.
- **Notifications** — la notification de fin de cycle n'annonce que les nouveaux matchs, pas ceux rattrapés.
- **Halo 5** — la recherche des identités Xbox attend et réessaie quand elle est limitée, au lieu d'écarter des joueurs du match.

### Ajouté
- **« Synchroniser maintenant » et état de l'historique** dans Paramètres › Données & Médias (tous les joueurs) : lance la même synchronisation que l'automatique, avec un délai de 2 minutes entre deux lancements expliqué à l'écran ; par jeu, l'historique complet ou en rattrapage, les matchs enregistrés, le plus ancien, la dernière et la prochaine passe.
- **Application Windows : films au fil du rattrapage** — le traitement des films n'est plus borné à 8 films et 5 rejeux par cycle mais par un budget de temps, et la cadence de 10 minutes tient tant qu'il reste des films à traiter. Le site hébergé garde l'ancien rythme.

### Documentation
- L'aide décrit le rattrapage, le bouton « Synchroniser maintenant » et la fréquence réelle de la synchronisation automatique (6 heures par défaut).
- **Aide sur la synchronisation** — l'aide décrit ce comportement et ne parle plus d'une synchronisation complète dans les Paramètres.

## [8.2.1] - 2026-11-16

> Le décodeur de film passe à la v1.3.9 (`SchemaVersion` 124) : médailles, tableau des scores, présence, horloges et fins de vie sont lus ; le web les type et les normalise ; seule la croix des morts sans cause s'ajoute à l'écran, dans le rejeu.

### Ajouté
- **Réapparitions lues dans le film** — avec le décodeur de film v1.3.9, le sidecar tactique décide d'une réapparition sur ce que le film écrit : la fin de chaque vie (`endReason`, `releaseFrame`) et les comptes à rebours de réapparition (`respawnCountdowns`, rattachés à un xuid par `identity.players[].filmIndex`) ; un corps supprimé encore commandé est un début de manche, ni une réapparition ni une entrée du modèle. Un document sans ces lectures garde le repli nommé sur l'écart de 4 à 15 s. `levelup spawn-model` imprime l'accord des deux définitions (film contre repli) et les comptes à rebours sans joueur. Mesuré sur cinq films cuits à la v1.3.9 (Assassin, Drapeau, Oddball en deux manches, Oddball classé, Grande bataille) : 645 réapparitions lues dans le film, le repli en retrouve 641 et en ajoute 7 fausses, toutes des débuts de manche.

### Modifié
- **Briques publiées** — `halo-infinite-film-decoder` v1.3.9 (v1.3.7 en 8.2.0), `halo-infinite-map-images` v1.3.1 (v1.3.0 en 8.2.0) ; les autres briques ne changent pas.
- **Décodeur de film v1.3.9 (`SchemaVersion` 124)** — recopiés dans le document servi, le contrat OpenAPI et les types web : `medals[]` (157 médailles du jeu nommées, 117), le tableau des scores de tous les sièges avec ses compteurs nommés (`scoreTimeline.players[].stats`, 118, retenus sur les films à plusieurs manches), la présence exacte lue dans les listes de session (`coverage.seats.presencesListees`, 119), `roundClock[]`, `respawnCountdowns[]` et `rules` (120), `scoreActions[]` (121), `coverage.score.roundsUnplayed` (122), la fin de chaque vie (`tracks[].endReason`, `releaseFrame`, `coverage.tracks.lifeEnds`, 123) ; un tableau des scores ne se nomme par ses entrées que quand le film en prouve la disposition (124). Les bots nommés dont le siège tombe parmi ceux des humains sont passés au registre d'identité, qui tranche par les listes de session (compteurs `killsource_bots_non_epingles_passes` et `_refuses`) ; les places des arrivants sont corrigées. Références de `replay-equiv` et gate du corpus refigées, 25 entrées `[[decision]]` (motifs de préfixe `/*` pour les mesures de feuilles).
- **Rejeu : une mort sans cause porte désormais sa croix** — une vie fermée sans frag est une mort prouvée quand le film montre son joueur lâcher la commande du corps (`tracks[].endReason` = `released`, `releaseFrame`) ou le compte à rebours de réapparition démarrer (`respawnCountdowns[]`), à -2 à +6 images de la fin de la piste ; une fin de manche, qui supprime le corps encore commandé sans compte à rebours, n’en reçoit pas. `lifeEndProof` (`model/lifeEndProof.ts`) porte la règle, `ReplayDeath.proven` et `deathFacts` l’appliquent ; un document sans ces champs se comporte comme avant.

### Corrigé
- **Image plan des fonds de carte** — `himap.PlanPNG` (map-images v1.3.1) laisse le vide et les trous du maillage à alpha 0 au lieu d’un papier opaque (240, 241, 236) ; les 111 `*.plan.webp` sont redessinées : tout ancien pixel de papier est transparent, tout autre pixel identique (110 cartes ; Vallaheim en Baston, resté dans un ancien style aplati, est redessinée en plan à hauteurs comme les autres).
- **Campagnes : défis de l’axe Objectif au recalage** — une fenêtre de départ sans match mesuré est un « départ non mesuré » (`snapshot_sample = 0`, un tiret sur le suivi, aucune progression chiffrée) au lieu d’une moyenne à 0 ; un titre sans `match.objective.stats` (Halo 5) est sauté par capability au lieu d’être réécrit à 0/0 ; les étapes notes et campagnes de la révision de notation sont indépendantes, et l’erreur de lecture des échantillons est journalisée.

## [8.2.0] - 2026-11-14

> Le rejeu, les fonds de carte et la Mainmise côté joueur ; côté code, LevelUp consomme les quatre briques publiées depuis leurs dépôts, `libs/` disparaît du dépôt et les couches HTTP, stockage, multi-titre et web sont séparées par des garde-rails à plafond 0.

### Ajouté
- **Groupe « Rythme » de Tendances** — cinq indicateurs par minute (`analysis/trends/indicators_pace.go`) : somme des comptes sur somme des minutes jouées, matchs sans temps joué exclus, dégâts par minute absents quand aucun dégât n’est connu (dégâts subis de Halo 5) ; deux graphiques par minute dans l’Évolution ; vue solo seulement (les membres d’escouade ne portent ni temps joué ni dégâts).
- **Dégâts par minute dans Sessions, Séries temporelles et Escouade** — `SquadPerMinuteEntry.damage_dealt_per_minute` / `damage_taken_per_minute` (facultatifs, absents sans dégât connu ; subis seulement si le titre les fournit), calculés par `analysis.PerMinute` sur les matchs dont les dégâts sont connus ; graphique « Stats par minute » des Sessions avec un axe de droite pour les dégâts (ligne zéro commune avec l’axe de gauche, `perMinuteDomains` pour les sessions comparées), graphique des Séries temporelles avec deux courbes sur l’axe de droite (`TimeseriesPerMinuteTrend`), graphique « Stats par minute » de l’Escouade avec deux catégories de plus sur un axe de droite (une pile par joueur, `squadPerMinuteChart.ts`) ; helpers web `lib/charts/perMinute` et `lib/charts/alignedZeroAxes`.
- **Mainmise (`film.lead_share`)** — dérivé par match persisté : part de la durée jouée passée seul en tête du score et nombre de retournements. Migration `shared_match_lead_share_v1` (table `match_lead_share` en insertion seule, vue `match_lead_share_latest`), `persist.LeadSharePersister`, calcul pur `internal/analysis/leadshare` avec un jeu de cas partagé par les tests Go et web, commande `levelup backfill-lead-share` (`--dry-run` en lecture seule, sans migration). Champs servis sur la vue du match, Sessions, Séries temporelles et Escouade ; absents, jamais à zéro, quand le match n'est pas mesuré (mode à peu de points, score non couvert, coup d'envoi non mesuré).
- **Page de rejeu** — fil filtrable (Tout, Éliminations, Objectifs, Armes et bonus, Véhicules, Médailles, Assistances ; filtre mémorisé dans `replayPreferences`), clic sur une élimination (pause et mise en valeur du tueur et de la victime), armes ramassées au sol dans le fil, bouton « Vue » et quatre préréglages de calques (`viewPresetLogic`), fiche de joueur en panneau avec Suivre, Seul et Masquer, zone du tueur dans le fil (portage de `NommerZone`, sans champ nouveau ni recuisson).
- **Rejeu : Seul et Masquer sur tous les calques** — une seule règle, `ownershipShown` (`model/playerPanelLogic.ts`), appliquée par `model/focusFilter.ts` : un élément appartient à chaque joueur qui y figure. Un frag (effet de mort, chaleur des éliminations), une poussée de répulseur, une marque de révélation de capteur et une destruction de véhicule appartiennent à leur auteur ou à leur victime : Seul les garde dès que le joueur est l'un des deux, Masquer les retire dès qu'il l'est. La croix de mort de la piste est la seule exception : elle suit la victime seule. Sont aussi couverts : poses d'équipement et failles, armes lâchées (lâcheur et ramasseur), véhicules (occupants ; Masquer ne retire un véhicule partagé que si le joueur masqué est seul à bord), drapeau, couronne, crâne et bombe portés (une bombe dessinée libre faute de position du porteur reste celle du porteur), captures, explosions et pulses d'objectif, câble du grappin, et carte de chaleur (refaite sur les vies et les morts gardées). Ce qui n'appartient à personne (véhicule vide, drapeau à sa base ou tombé, zones, socles) reste affiché, tout comme ce dont le propriétaire est inconnu (un projectile sans auteur connu, une marque des Vies sans vie retrouvée, un acteur d'élimination mis en valeur sans vie), sous Seul comme sous Masquer. Lu dans le document existant (aucun champ nouveau, aucune recuisson).
- **Calques « Vies » du rejeu** — `spawns`, `deaths`, `killers` (16 calques), affinages communs qui / quand, préréglages Combat et Déplacements, peintre `layers/livesLayer.ts` (traces creuses sous les pions), lus dans le document existant seulement (aucun champ nouveau, aucune recuisson).
- **Fil du rejeu : un pictogramme par nature de prise** — `PickupEventLine.nature` (`padFamilyOf`, la règle qui teinte les socles de la carte) choisit `PICKUP_NATURE_GLYPH` : arme de râtelier (l'arme), arme spéciale (l'arme et une étoile), équipement (un bouclier) ; le menu de filtre garde une seule entrée.
- **Fil du rejeu : lignes d'objectif repliées et complétées** — `flag_carriers_killed` devient un badge « Porteur » sur le frag du même tueur (`carrierKillFold.ts`, 500 ms, un frag ne sert qu'une fois) et `flag_capture_assists` nomme ses crédités sur la capture de la même équipe (500 ms) ; une action sans correspondance garde sa ligne. Lignes neuves de la famille Objectifs : fin de manche avec le score de manche de chaque équipe (`roundEndFeedLogic.ts`, deux manches ou plus), prise et perte du crâne (`skullFeedLogic.ts`, une perte seulement pour un portage fermé), prise de la colline quand elle change d'équipe (`hillFeedLogic.ts`, intervalles `zoneStates` des collines ; un passage neutre ou la même équipe qui reprend ne fait pas de ligne). Le filtre Objectifs retient le frag badgé.
- **Fiche de joueur : grenade en main inconnue dans l'infobulle** — le texte visible `grenadeSelUnknown` de la boîte des grenades (fiche complète) est retiré ; il ouvre l'infobulle de la boîte, comme sur la tuile compacte ; libellé « Grenade en main : inconnue » ; fixations DOM 4v4 et 6v6 régénérées (seuls ce texte et ce `title` changent).
- **Graphiques de la vue du match** — « Écart de score » (`_scoreDelta.ts`) et « Supériorité numérique » (`lib/replay/aliveBalanceLogic.ts`) dans l'onglet Chronologie, option ECharts commune `_divergentStepOption.ts`.
- **Rejeux compressés** — les artefacts se rangent en `{short8}.json.gz` (gzip niveau 6) derrière une porte unique, `internal/replayartifact` (forme détectée par les octets magiques, parc mixte lu, le compressé gagne) ; `levelup replay compress [--dry-run]` (conversion sur place, atomique, relecture identique avant suppression, jamais automatique) ; sur le bureau, la file de régénération compresse à sa fin les bruts qu'elle n'a pas pu refaire et l'offre de mise à jour propose la compression seule (`raw`). Repli sans lien dur pour exFAT et FAT32. Contenu décompressé inchangé.
- **Seuils du rejeu en millisecondes** — tout seuil exprimé en images devient une durée, convertie avec le pas du document (`frameIntervalMs` côté web, `framesOfMS` côté décodeur, `HistoricalFrameIntervalMS` = 100) ; à 100 ms, aucune valeur ne change.
- **Lecture du film (décodeur)** — positions lues aux largeurs de la région que le flux désigne (table par index de région dans `map_quant_bounds.json`, `profile.MapQuantEntry.Regions`), type d'entité lié à son identifiant complet, capacité du Spartan (étiquette 3). Décodeur v1.3.7 à la fin de la release : `SchemaVersion` 116, `UsageSummaryRev` `us7` inchangée (la lecture aux largeurs de région est posée en v1.3.4, schéma 113).
- **Destructions de véhicule** — le document de rejeu porte `vehicles[].destruction` (destructeur humain par son xuid ou bot par son entrée de roster, joueurs à bord, occupants tués avec le véhicule lus dans le film : dead-state du bipède écrit dans le paquet de la destruction ou après, et lecture de parenté qui le rattache au véhicule ; éjecté puis tué, tué juste avant, et morts de nettoyage de fin de manche non comptés) et le bloc de couverture `coverage.vehicles.destructions` (`killedNoIdentity`, `killedCleanup`) ; la page lit ces champs (`vehicleDestructionsOf`, ligne « détruit » du fil et de son filtre « Véhicules », parenthèse « à bord » au pluriel de la langue). `destruction.causeKey` est posé à la requête par `service/replay_destruction_causes.go` (clé d'arme du registre du titre, vide quand la cause n'a ni clé ni image), jamais écrit dans l'artefact. Sur 266 films à véhicules (1 687 occupants nommés) : 1 554 tués lus, accord de 1 529 avec l'ancienne proximité (1 589).
- **Fonds de carte tenus par le maillage de navigation** (ADR 0048, amendement de l'ADR 0043) — les cartes natives sont cuites avec leur maillage (lu dans le module `any` par `halo-infinite-files-reader` et `halo-infinite-map-images`) : le fond riche reste la base, le maillage sert de référence de sol et de masque de rognage (0,5 m par défaut, réglages par carte dans `map_fond_reglages.json`, leviers `rogneAuNavmesh` et `sansNavmesh`) ; 20 fonds natifs recuits, Live Fire sans maillage (dégradation nommée). Plan des murs (`MapBackground.plan`, arêtes de bord en mètres monde) dans le sidecar pour 111 fonds sur 114, natifs et Forge (`mapfond-build -plan-seul` l'ajoute sans recuire) ; paquet `internal/mapfondsidecar`, seul lecteur et écrivain du sidecar côté LevelUp.
- **Fonds de carte coupés à la silhouette du maillage, plan à hauteurs** (`halo-infinite-files-reader` v1.2.0, `halo-infinite-map-images` v1.3.0) — les composantes du maillage qui forment l'arène sont choisies par carte (une ancre d'objectif à moins de 2 m à la verticale, ou au moins 4 m2 dont 90 % de l'aire sur la matière du rendu ; la plus grande sinon) : sur quinze cartes Forge la plus grande composante était le sol du canevas. Mode silhouette (contour des composantes gardées, trous intérieurs remplis, marge de 0,5 m), prioritaire sur le rognage aux zones nommées, et coupe finale après l'eau (Deadlock : eau hors du plan retirée). Avis du user par carte versionné dans `map_fond_avis_2026-11-13.json` et `map_fond_avis_lot2_2026-11-14.json`, lu par `mapfond-build -avis` ; `-plan-seul -rogne-publie` coupe un fond publié sans recuire. 67 fonds recuits et 41 fonds Forge coupés sans recuisson (variante absente du cache) ; Cliffhanger est coupé aussi, sur décision du user que l'oracle des zones nommées inscrit (`iouMedianAccepteRidgeline` : sa référence comptait les rochers non praticables), Yuletide et Recharge gardent le leur, Vallaheim Firefight est laissée telle quelle, Live Fire et les deux Thunderhead n'ont pas de maillage. Image plan à hauteurs `<cle>.plan.webp` (champ `planImage` du sidecar, même calage que le fond) : faces teintées selon l'altitude sur une rampe à six paliers vérifiée par simulation des daltonismes, ombre portée sur les marches, arêtes recouvertes en pointillé. Route `?variante=plan` sur les deux routes d'image de fond (400 pour une valeur inconnue, 404 sans image plan).
- **Web : « Fond : Rendu / Plan »** — préférence globale `replay-background-style` (`rendu` par défaut, `plan`), réglée dans le panneau « Vue » du rejeu quand le fond a un `planImage` et lue par la Tactique et « Occupation du terrain » (`useMapViewPreferences`, `lib/replay/mapBackgroundVariant.ts`) ; une clé de cache par variante, une image plan qui échoue retombe sur le rendu ; le calque « Plan des murs » n'est pas tracé sur le fond plan, qui porte déjà les murs.
- **Web : plan des murs et orientation** — calque statique « Plan des murs » (interrupteur `replay-show-wall-plan`, défaut actif) et orientation par quarts de tour dans le sens horaire (`replay-orientation.<map_id>`, par carte) dans la projection unique du rejeu ; la Tactique et « Occupation du terrain » lisent les mêmes préférences (`useMapViewPreferences`).
- **Rejeu : tourelle fixe, bots, lieu des morts** — châssis de tourelle fixe reconnu, pistes parasites écartées, bots nommés sur un film sans fil d'éliminations (roster lu dans `BOT_METADATA`), lieu des morts lu par corps (`IsolationDecoderRev` montée).
- **Bureau** — commande IPC `pick_folder` (bouton « Parcourir », une seule permission, limitée à `127.0.0.1`) et capacité `can_pick_folder` vraie pour le seul profil `desktop` ; ADR 0045 amendée. Les anciens fichiers de l'interface sont retirés à la mise à jour (`hooks.nsh`) et à la désinstallation (`uninstall_cleanup_engine.go`).
- **Web** — pied de barre latérale compact et menu « Plus », volet des référentiels glissant avec mode épinglé, infobulles ouvertes au focus seulement quand le focus vient du clavier (`lib/dom/focusVisible.ts`), jeton `--scrim` à la place des noirs et blancs absolus (garde-rail étendu à `bg-black` et `text-white`).
- **Web** — couche globale des infobulles (`components/ui/TitleTooltipLayer.tsx`) : les `title` natifs s’affichent en infobulle de l’application (visible dans une fenêtre partagée), ouverte au survol après 150 ms et au focus clavier (un focus qui ne vient pas du clavier n’ouvre rien), `aria-describedby` pendant l’affichage ; `InfoTooltip` ne s’ouvre au focus que si le focus vient du clavier (survol et clic inchangés) ; lint des couleurs étendu à `ring-offset`, `outline`, `decoration`, `accent`, `caret`, et `color-allow(<genre>)` n’excuse plus que le genre nommé.
- **Icônes du jeu pour les grenades et les capacités** — vignettes extraites des atlas d'interface du jeu, aux mêmes chemins ; le paquet de ressources change (un téléchargement unique pour l'application de bureau) ; le dossier inutilisé `static/abilities-assets` est supprimé.
- **Modèle de prévision des réapparitions (`film.spawn_forecast`)** — sidecar tactique au schéma 7 (`analysis/tactical/reapparitions*.go`) : chaque spawn porte sa hauteur, s'il est une réapparition après une mort, la source de cette décision (lecture du film, ou repli nommé et compté sur l'écart de 4 à 15 s), le lieu de la mort précédente, et la position et l'équipe de chaque autre joueur vivant à cet instant. Logit conditionnel sur six variables (ennemi le plus proche, ennemis à moins de 20 m, équipier le plus proche, distance à la mort, fréquence du point, distance au barycentre ennemi), poids par famille de modes dans `data/titles/halo_infinite/reference/spawn_model.json` ; `levelup spawn-model` les réajuste et les mesure (sections m1 à m4). Mesuré sur le parc local, chaque match étant prévu sans ses propres points de réapparition : la bonne zone nommée est dans les trois premières 67 à 76 % du temps en Assassin, Fiesta, Drapeau, Bases et Roi de la colline, et en Assassin un point de réapparition à moins de 8 m du point réel est dans les trois premiers 62,8 % du temps (36,2 % au hasard, 38,3 % par la fréquence seule) ; Oddball n'est pas couvert (trop peu de matchs). La ligne de vue a été mesurée puis écartée (gain sous 3 points). `tactical-rasters --backfill` réécrit les sidecars v6 sans `--force`. Rien à l'écran pour l'instant.
- **Tactique : « Départ / Toutes les vies »** — nouveau paramètre `vies` (`depart` par défaut, `toutes`) sur les lectures `raster` et `cellule` de la Tactique (champ du corps, valeur inconnue = 400 `tactical_lives_unknown`). Sous `toutes`, les grappes de réapparition regroupent toutes les apparitions du joueur (première vie, réapparitions après une mort, débuts de manche ; une piste qui n'est rien de cela, vie coupée par un trou de réplication, n'est pas une apparition), et sous un filtre de grappe la lecture « routes » et le détail de sa cellule ne comptent que les routes des vies parties de cette grappe (la liste d'une zone cliquée suit aussi le point de réapparition choisi en Départ : le détail de cellule ignorait le filtre de grappe) (jointure `Route.DebutFrame` = `Spawn.Frame`, tenue par un test de `analysis/tactical`) ; les autres lectures gardent leur règle (matchs ayant au moins une vie partie de la grappe). `depart` est le comportement d'avant, octet pour octet. Helper `reapparitionsDuJoueur` à côté de `spawnsDeDepart`, garde-rail `archlint/no_local_spawn_depart_test.go` étendu aux trois drapeaux ; bascule web dans la barre du plan (`TacticalPlanVies.tsx`, `vies.logic.ts`), le filtre de grappe revient à « Toutes » quand la valeur change.

### Modifié
- **Cadences par minute, une seule définition** — les dix-sept calculs par minute écrits en ligne dans `internal/analysis`, `internal/service` et `internal/sync` passent par quatre helpers de `analysis/indicators.go` : `PerMinute` (`x / (s / 60)`, onze sites : statistiques KPI, cadence de l’Explorateur, tuile d’accueil, KPI de synthèse d’escouade, onglets Précision et Intensité, distribution du score par minute, synergie d’escouade, métriques de la note de performance), `PerMinuteOfCount` (`comptage * 60 / s`, un seul arrondi : les deux profils du radar d’Escouade, qui décaleraient sinon des valeurs affichées, 0,23 devenant 0,22 pour 3 frags en 800 s), `SecondsToMinutes` (somme des minutes par match des contributions par minute d’escouade) et `MillisecondsToMinutes` (production de l’emprise d’escouade, courbe d’engagement et intensité du match). Les valeurs servies sont identiques au bit près (tests de caractérisation écrits avant le changement et affirmés après ; 109 800 cas de profils comparés). Seule différence de comportement : un temps joué négatif est désormais exclu des tranches de la distribution du score par minute (il tombait dans une tranche négative auparavant). Garde-rail AST `internal/archlint/no_inline_per_minute_test.go` (paquets `analysis`, `service`, `sync` ; littéraux 60 et 60000 ; allowlist vide) : une nouvelle division par minute en ligne est refusée.
- **Graphes de l’Escouade** — placement en carte de chaleur (`emprise/placementCharts.ts`, série personnalisée), rôles de portée en ruban (`charts/squadRangeRolesRibbon.ts`, jetons `range-role-front/mid/far`), rang en bandeaux à amplitude commune (`charts/squadRankStripsChart.ts`, `hexComplement` n’y sert plus), appui en sankey partagé entre l’Escouade et la vue du match (`features/_shared/assists/`) ; garde-rail de vocabulaire étendu (plus de « larbin » ni de « patron »).
- **Briques publiées** — LevelUp consomme `halo-infinite-files-reader`, `halo-infinite-map-images`, `halo-api` et `halo-infinite-film-decoder` depuis leurs dépôts dédiés (en fin de release : `halo-api` v1.0.1, `halo-infinite-files-reader` v1.2.0, `halo-infinite-map-images` v1.3.0, `halo-infinite-film-decoder` v1.3.7) ; `libs/`, `go.work` et `go.work.sum` sont supprimés, les chemins de module renommés (`github.com/JGtm/...`). `halo-api` porte `retract [v0.1.0, v1.0.0]` (la capture de classement de son `v1.0.0` n'était pas pseudonymisée). Résolveur unique `internal/briques` (`go list -m -f {{.Dir}}`), script `scripts/briques-workspace.sh` pour développer une brique dans un clone (`levelup-briques.work`, jamais un `go.work`), `replay-equiv -update` accepté sur un clone hors du dépôt et refusé sur le cache de modules. Docker, CI, Makefile, lefthook, Dependabot et baselines réécrits ; les tests des briques se jouent par chemin de module depuis `apps/go-api`, leur lint vit dans leur dépôt. Ratchets de taille de fichier et de longueur de fonction ramenés à l'arbre de LevelUp.
- **Interrupteurs d'environnement retirés** — `LEVELUP_USE_SHARED_PROVIDER`, `LEVELUP_POSTSYNC_BURST`, `LEVELUP_SYNC_V2_DRYRUN`, `LEVELUP_PERSIST_NO_FETCH_CACHE`, `LEVELUP_LUSR_V2_MODE_COUPLING`, `LEVELUP_LUSR_V2_SQUAD_OFFSET`, `LEVELUP_WATCHER_BROADCAST`, `PRESTIGE_ENABLED` et `LEVELUP_LOG_JSON` ; l'image pose `LEVELUP_LOG_FORMAT=json`. Six variables sont lues une seule fois par `internal/config` ; `os.Getenv` et `os.LookupEnv` sont interdits hors `internal/config` et `cmd` (garde-rail `archlint`). Deux branches de compatibilité restent, datées du 2026-12-31. La réparation automatique des trous de note est supprimée.
- **FDA nette** — Solo contre Escouade lit la FDA native du match (repli sur le calcul canonique), l'alerte de série de défaites se juge sur une chute en points (`TiltFDADropPoints` 2,5, sévérité haute 4,5), la formule de l'Aide et `Assistances/2` des deux `fields.toml` sont corrigées.
- **LUSR** — repli du solveur sans les comptes de frags et de morts quand il ne converge pas (`LUSRRev` = `lusr-2026-11-09`) : rejeu complet au premier démarrage (ADR 0047), les matchs non convergents reçoivent une note.
- **Note de performance des modes à objectif** (ADR 0047, `PerformanceScoreRev` = `perf-2026-11-15b`) — la métrique `objective_participation` (points d'awards) sort du profil des chaînes `arena_objectif` et `ranked_objectif`, qui gardent le profil de combat (13 métriques, somme 0,92) ; l'objectif et le soutien de l'équipe s'y greffent par le paquet pur `internal/sync/objectiveblend` : `note = (1 − α_obj − α_sout) × C + α_obj × O_obj + α_sout × O_sout`, `O_obj` la moyenne du percentile à mi-rang de l'indice brut (`narrative.RawIndex`, sans écrêtage à 1,25) et de la part du joueur dans l'objectif de son équipe, `O_sout` la même chose sur les points de soutien par minute (`narrative.ObjectiveSupportPoints`, frags à poids 0,5, `analysis.PerMinute`) et la part de soutien de l'équipe, chacun contre l'historique du joueur dans la même famille de mode (repli sur les matchs à objectif de la fenêtre sous 10, où `O_sout` ne garde que le rang de la part du soutien) ; `α_obj` = 0,12 + 0,38 × part, `α_sout` = 0,38 × part du soutien, somme plafonnée à 0,50. Symétrique : aucun plancher, l'objectif peut baisser une note. Les lignes viennent de `duckdb.LoadObjectiveTeamRowsForPlayer` (une requête par joueur, les deux camps, Campagne exclue) ; Halo 5 ou match sans `match_objective_stats` : métrique absente, combat seul. Mesuré sur 684 matchs : médiane +0,6, 90e centile de l'écart absolu 11,8, 32 % des matchs changent de palier.
- **Axe Objectif des radars et des profils de participation** — une seule mesure, `narrative.ObjectiveScoreOf` (`analysis/narrative/objective_match_score.go`), sur le noyau de la note de performance (`ComputeObjectiveTeamShare`, mêmes poids, frags de soutien à 0,5) : `100 × min(1, S × N / 2)`, `S` = la plus haute de la part de l'objectif et de la part du soutien du joueur dans son équipe, `N` = joueurs de l'équipe (une part équitable vaut 50, le double ou plus vaut 100). Vue Match : ce match seul, depuis la feuille de match (les deux camps déjà chargés), sans historique ; axe absent sans donnée d'objectif (Halo 5, Assassin), jamais 0 ; l'infobulle de l'axe dit « dans ce match ». Ascension, Sessions et radar de synergie de l'Escouade : moyenne des notes des matchs mesurés, lignes d'équipe lues en une requête par périmètre (`ObjectiveStatsRepo.LoadObjectiveTeamRows`, `port.ObjectiveTeamRepository`), même seuil `ObjectiveScoreMax`. Un match que le joueur mesuré n'a pas terminé (issue DNF, `ObjectiveTeamRow.Outcome` lu dans `match_participants`) est écarté de la moyenne, comme la note de performance, à l'unique endroit qui décide (`ObjectiveScoresByMatch`) ; ses lignes et celles des coéquipiers non terminés restent dans l'équipe (taille et totaux). Radar de l'Escouade : l'axe n'est gardé que si tous les joueurs sont mesurés (`allPlayersMeasured`), sinon il est retiré de toutes les séries, jamais à 0 : un radar ECharts a un seul jeu d'indicateurs et dessine une valeur manquante au centre ; les radars web tirent leurs indicateurs des axes communs à toutes les séries (`radarAxes.ts`). Défis de campagne : l'axe `objective` échantillonne la même note par match au lieu du 0,0 constant. Retirés (code mort) : l'indice agrégé (`ComputeObjectiveIndex`, `ObjectiveIndexRepository`, `LoadObjectiveIndexInputs*`), le radar Squad V2 (`BuildRadarSeries`, `charts.radar` du contrat, ses chaînes `squad.radar.*`), `BuildMatchRadar` et `MatchNarrativeSection`. Campagnes déjà commencées sur l'axe `objective` : au premier démarrage qui suit la mise à jour, le point de départ de chacune, active ou en pause, (`snapshot_value`, `snapshot_sample`) et son compte de matchs sont recalculés sur la mesure courante et son évaluation est remise à vide (valeurs courantes, test de Mann-Whitney, suggestion de clôture) ; les campagnes terminées ou abandonnées ne bougent pas. La révision `campaign.ObjectiveAxisRev` est rangée par joueur dans `sync_meta` (`campaign_objective_axis_rev`) une fois toutes les campagnes recalées, dans le même passage de démarrage que la révision de notation (`scoringrevision`, ADR 0047).
- **Vie d'un Spartan à 229 points** (ADR 0047, `LUSRRev` = `lusr-2026-11-15`) — `games.DefaultEffectiveHpToKill` 225 → 229, `effective_hp_to_kill` de `config/titles/halo_infinite/constants.toml` et de `/bootstrap` : mesuré sur le compteur « dégâts subis » de 1 614 rejeux (229 dans 99,6 % des vies sans recharge de bouclier ; les fichiers du jeu disent 90 + 140 = 230). La note de performance relative ne bouge pas (les percentiles sont invariants à l'échelle) ; les chiffres de Rendement et de Résistance se décalent d'environ 2 %. Les deux révisions montent ensemble : un seul recalcul au premier démarrage (`ApplyScoringRevision` compare la valeur composée, test `…DeuxMonteesUnSeulRecalcul`).
- **Alertes de comportement localisées** — onze phrases passent au catalogue `internal/i18n/messages/patterns.toml`.
- **Écritures** — awards et marqueur `psa_checked_at` écrits après l'alias, intensités de match non écrites journalisées et comptées, lignes illisibles journalisées, surface de `duckdb.OpenReadWrite` figée par une liste datée de 43 fichiers, listes d'exception datées par git.
- **Architecture, étapes 4 à 8 (plan d'architecture, closes)** — HTTP : les handlers tiennent des interfaces de port et n'importent plus le paquet `service` ni de moteur de synchronisation, `api/wire` ne porte plus ni SQL ni `database/sql`, les fichiers statiques et la page web vivent dans `api/handlers`, le classement d'une panne de lecture passe par `platform/dbfault`, la purge des sessions est une tâche de fond déclarée dans les quatre profils. Stockage : tout SQL et tout `database/sql` quittent `service/`, `analysis/`, `progression/`, `scheduler/`, `prestige/` et `port/` pour des dépôts derrière des ports (`importstore`, `cronstore`, `profilerepo`, `worldrepo`, `sqlfrag`, `playerresolve`) ; l'erreur « introuvable » est une erreur de domaine ; quatre garde-rails à plafond 0. Multi-titre : `service/` n'importe plus aucun paquet de titre (16 imports ramenés à 0), un titre sans rejeu reçoit `ErrCapabilityNotSupported`. Web : frontières de features contrôlées sans exception de fichier, `echarts` importé d'un seul dossier, appels réseau par le client commun (`api.getText`, `api.getStatic`), onze tableaux triés à la main passés sur TanStack Table (`useColumnSort`), statistiques de graphes dans `lib/charts/stats`, lecture unique du bootstrap, la page du Rejeu 2D devient une page de feature, types d'API manuels remplacés par le contrat généré (le contrat de `GET /settings` est complété : 56 champs au lieu de 30). Clôture : témoins identiques avant et après sur 90 routes (dont 12 pour Halo 5). Restes datés, non tenus à zéro : `os.Getenv` hors `internal/config` (13 en liste datée), `fetch` hors client (4), types d'API homonymes d'un schéma du contrat (11).
- **Aperçus de liens** — langue du lien (`?lang=`), puis du robot, puis langue de repli ; le bouton « Copier le lien » porte la langue du partageur.
- **Licences** — origine des données des briques écrite, `coupe.png` retiré, `sbsp.xml` crédité à Infinite Runtime Tag Viewer, capture de classement de `halo-api` pseudonymisée, identités réelles remplacées dans les fixtures de `apps/` (registre `IDENTITES_APPS.tsv`, garde-rail étendu).
- **Cuisson à 30 images par seconde** (`internal/replaybuild/cadence.go`, pas de 33 ms, source unique du pas de cuisson et du critère de fraîcheur) — un rejeu est à jour quand son schéma ET son pas sont les courants : « cadence périmée » côté serveur (en-tête `X-Replay-Cadence-Stale`) et badge de l'admin, un rejeu à 100 ms reste lisible et rien n'est refait seul. Le banc de vérité (`internal/replayverite`) écrit ses tolérances de temps en durées (vie 650 ms, mort 250 ms) et compte un véhicule hors emprise une fois par passage, pour qu'un même verdict tienne aux deux grilles ; `cmd/zone-attribution` prend `-max-gap-ms` à la place de `-max-gap`. Route `GET /assets/{title_id}/kill-sources` pour les pictogrammes, pictogramme et tués sur la ligne « a détruit ». Deux FAUX du gate du corpus, entièrement dus à la grille, sont acceptés par l'utilisateur.
- **Décodeur de film v1.3.6 puis v1.3.7 (`SchemaVersion` 116)** — v1.3.6 (115) : faits du match indépendants du pas de la grille, passes bit à bit derrière la marche des trames, positions de véhicule et visée des occupants corrigées. v1.3.7 (116) : la direction d'un tir vient de la visée du tireur (mesure : 1,3 degré en médiane du cap vers l'ennemi le plus proche) ; `shots[].p` et `coverage.shots.aim` sont recopiés dans le document servi, le contrat OpenAPI et les types web ; la marche des trames est partagée entre la source de dégât et la cuisson (`decodeKillSource` ouvre le contexte de film et le passe à la cuisson, qui ne remarche plus les trames : aucune sortie ne change, la cuisson des gros matchs gagne 15 à 25 %) ; la section `[[decision]]` de `config/replay_corpus.toml` classe « accepte » un FAUX ou un filet accepté par l'utilisateur, lue strictement par le gate du corpus, et une décision sans effet est signalée sur une exécution complète.

### Sécurité
- **Dépendances** — `undici` 8.12.4 (via `jsdom`), `vitest` et `@vitest/mocker` 4.1.12 (`npm update`, plages inchangées) et `minimatch` 11 (trois surcharges ciblées : `eslint`, `@eslint/config-array`, `@typescript-eslint/typescript-estree`) ; `npm audit` à 0 vulnérabilité. Ce sont des dépendances de développement : rien n'en part dans l'application. L'alerte `glib` (Rust, 0.18.5, tirée par `gtk` pour les cibles Linux de Tauri) n'est pas compilée sur Windows (ADR 0045) et ne se corrige que par une montée de Tauri vers gtk-rs 0.20 : à fermer comme non applicable ou à suivre avec la prochaine montée de Tauri.

### Supprimé
- **Probabilité de victoire** — capability, champs de cinq schémas OpenAPI et de `SkillSnapshot`, lecteurs de `platform/duckdb`, colonnes de Synergies et de Progression ; le calcul et la colonne stockée ne changent pas.
- **Commandes sans utilisateur** et le code sans appelant qu'elles tenaient : 96 commandes retirées, 17 rétablies après comparaison du code inatteignable (seules appelantes de 63 fonctions), quatre autres retirées avec leur code (classement mondial, essai de lecture Halo 5) ; `docs/COMMANDS.md` documente les commandes de maintenance gardées.
- Alertes de motifs jamais alimentées du coach (`PatternReport`).

### Corrigé
- **Journal et démarrage** — tenues d’écrivain et lectures longues journalisées une fois par épisode, plus une ligne toujours écrite au-delà de 30 s, et le décompte tu écrit à la fermeture (`sharedprovider/hold_journal.go`), repli du solveur LUSR résumé par rejeu, table héritée `streak` supprimée (`drop_streak_legacy_v1`), précision lue en rapport pour les records (`records_accuracy_to_ratio_v1`), écriture de l’instantané de carrière sur son propre délai borné, pannes 5xx du service Halo pour le classement mondial et l’expansion du catalogue résumées en une ligne par passe, 429 abaissés de WARN à INFO et comptés (toujours une ligne chacun ; WARN seulement pour une pause de plus de 30 s), compaction des passes supersédées au démarrage du bureau (`CompactPassesAtStartup`, copie préalable propre à chaque titre et distincte des copies d’avant migration, budget de 75 s, non fatale).
- **Bandeau de régénération pendant la compression** — la pause ou l'attente de la partie d'une file qui ne fait que compresser disait « Régénération en pause : 0 sur 0 » ; deux phrases dédiées (fr, en) disent seulement que la compression est en pause ou attend la fin de la partie.
- **Connexion par code** — un échange Halo qui échoue parce que les services ne répondent pas (délai, réseau, 5xx, 429, 408) porte le code `halo_unreachable`, distinct de `halo_exchange_error` (compte refusé) ; chacun a son message dans chaque langue (`platform/auth/xbl_exchange_failure.go`).
- **Connexion par le navigateur** — l'échange Halo du callback hébergé (`/login?oauth_error=`) et de la connexion par navigateur du bureau (tentative, sondage, page de retour) choisit son code par le helper unique `haloExchangeFailureCode` (`handlers/auth_halo_exchange_code.go`) : `halo_unreachable` quand les services ne répondent pas (délai, réseau, 5xx, 429, 408), sinon le code de refus existant (`halo_exchange_failed`, inchangé ; le code d'appareil garde `halo_exchange_error`). L'erreur journalisée porte `error_code`. Le web rattache `halo_exchange_failed` et `halo_unreachable` aux messages du code d'appareil (`common.device_code.err_halo`, `err_halo_unreachable`) au lieu du message « réessaie ». Garde-rail `archlint/halo_exchange_failure_code_unique_test.go` : `HaloServicesUnreachable(` n'est appelée que depuis le helper dans `internal/api`. `XboxOAuthHandler.WithCodeExchange` remplace l'échange du code en test.
- **Accueil sans match** — l'état affiché est l'état réel de la synchronisation, lu auprès du serveur (`GET /players/{player_slug}/sync/status` : en vol par toute source, job du joueur, délai restant du sync manuel) au lieu de « Synchronisation en cours » dès que le total de matchs est nul ; l'état de connexion suit `reauth_required` et le droit d'écriture sur le joueur, non l'`auth_state` de la session ; aucune action n'est proposée pendant le délai du sync manuel (`features/home/HomeFirstSync.tsx`, `service/sync_jobs_status.go`). Les jobs de sync portent leur jeu (`Metadata.TitleSlug`, `jobs.Store.LatestSyncJob(joueur, titre)`) ; le bootstrap sert `own_halo_xuid` (le compte que `reauth_required` concerne) pour que l'état de connexion ne s'affiche que sur le profil de ce compte ; une lecture d'état en échec affiche un bloc d'erreur avec une action « Réessayer ».
- **Signalements** — la version de l'application vient de `/bootstrap` (`app_info`, application Windows) au lieu de toujours lire `unknown`.
- **Gate de corpus des rejeux** — `replay-build` se recompile sans cgo, le niveau du journal se lit dans `logging`.
- **Décodeur (v1.3.1)** — création des records des builds HI_1_11_0 à HI_1_13_0 (le jeu saute le masque sous une porte à 0 et n'écrit aucune porte pour dix archétypes à masque de création vide : 35 paquets perdus depuis la v1.0.1 sont relus) et charges de la vue A (genres 12, 14, 106) limitées aux builds où elles sont prouvées. Sur HI_1_9_0 et HI_1_10_0 leur vraie disposition reste non établie.
- **Gate du corpus** — deux requalifications bornées (compteurs déplacés vers la marche des trames, bloc neuf des destructions) ; le faux positif du banc de vérité sur le repli de la bulle d'écran occultant d'un film est accepté comme instruit.
- **Comparaison** — la bannière de confidentialité et l'avertissement « données partielles », que le serveur n'émettait jamais, sont retirés de la page.
- **Décodeur** — validation d'une carte à région invalide, bits d'index d'un module local à plus de deux régions, un index de région sans ligne lit zéro bit comme le jeu.

## [8.1.3] - 2026-11-11

### Corrigé
- **La connexion par le navigateur n'aboutissait jamais sur l'application Windows** — la porte de démarrage (`StrictHost`), qui reste devant le routeur toute la vie du serveur, refusait le retour de Microsoft (`GET http://localhost:<port>/auth/xbox/callback`) en `421 desktop_host_refused` avant le garde du routeur qui l'admet. `StrictHost` est désormais une méthode de `DesktopGate` et applique la même exemption (`isBrowserCallback`) ; test bout en bout en `-mode desktop` (`TestE2ERetourConnexionNavigateur`), rouge sur le binaire installé 8.1.2.
- **Assistant de premier lancement** — l'étape du code d'appareil affiche le même bloc que l'écran de connexion Xbox (libellé, code sélectionnable, bouton « Copier le code ») ; le badge « Enregistré » se tient sur la ligne de l'interrupteur au lieu de flotter sur le texte d'introduction.

## [8.1.2] - 2026-11-11

### Corrigé
- **Une première synchronisation interrompue ne laisse plus de trou définitif** — un delta s'arrête au premier match connu : une première synchronisation coupée en route (arrêt, page perdue, plafond) rendait l'historique plus ancien inaccessible. Le moteur range désormais la fin de l'historique par joueur (`sync_meta.history_complete_at`, écrite quand une passe en mode full reçoit une page vide sans erreur) ; tant qu'elle n'est pas rangée, tout delta se joue en full : les matchs connus sont sautés, les plus anciens rattrapés, `MaxMatches` borne chaque passe.
- **Auto-sync mort jusqu'au redémarrage sans jeton résolu au démarrage** — le pool de jetons était `nil` sans credential (ou quand tous les échanges échouaient, comme pendant une panne des services Halo) : l'ordonnanceur sautait tous les joueurs jusqu'au démarrage suivant. Le pool est créé vide (`PoolOptions.AllowEmpty`) et rempli par le re-scan périodique ; une connexion aboutie (code d'appareil ou navigateur) relit le magasin tout de suite et joue un cycle (`AuthCompletion.WithOnCredentialsWritten`).
- **Joueur sans base sauté à jamais par l'ordonnanceur** — une base joueur absente était un motif de saut (« sync initiale jamais effectuée ») ; l'application de bureau n'appelait jamais la synchronisation initiale, un joueur connecté après le démarrage restait sur « Synchronisation en cours » (issue #192). L'ordonnanceur joue désormais la première synchronisation lui-même ; le moteur crée la base.
- **La performance d'escouade par session lisait la seule note du joueur principal** — `session_timeline[].squad_perf` est la moyenne par session de la performance d'escouade de chaque match (membres notés, même règle qu'`attachSquadPerformance`), omise plutôt que `0` sans aucune note.
- **Socle de bonus compté comme arme de râtelier** — un socle de bonus classé au sol entrait dans la ressource `rack` sous sa clé de famille ; `tallyTiers` saute les familles de bonus (`equipmentusage.IsPowerupFamily`).

### Modifié
- **« Écart d'engagement cumulé » et « Balance des dégâts cumulée » masqués** sur l'Escouade, les Sessions et les Séries temporelles derrière une constante unique (`CUMULATIVE_GAP_CHARTS_SHOWN`), composants et tests conservés, en attendant une refonte.
- **La note des soirées à objectif** ne porte plus la phrase de fréquence ; **la mention Microsoft** du pied de page perd son introduction (clé `common.footer.microsoft_notice_intro` retirée).

### Sécurité
- **Go 1.26.11** — correctif de la bibliothèque standard pour `net/http` (GO-2026-6859, atteint selon `govulncheck`) ; `go.mod`, `go.work`, les briques et l'image de build montent ensemble.

## [8.1.1] - 2026-11-09

### Corrigé
- **Révision de notation enregistrée malgré un match non convergent** (ADR 0047) — un match dont le solveur TrueSkill ne converge pas ne rend plus partiel le recalcul complet d'un joueur : la révision est enregistrée au lieu d'être retentée à chaque démarrage. Le match est compté à part (`skipped_not_converged`) et ne reçoit pas de nouvelle note ; les autres échecs rendent toujours le recalcul partiel.
- **Version affichée par le site** — le déploiement lit désormais la version dans le dépôt au lieu du dernier tag atteignable depuis `main`. Après le déploiement de la 8.1.0, le site et sa notification annonçaient v8.0.7, car le tag de cette version n'était pas dans l'historique de `main`.

### Modifié
- **Fichiers de mise à jour sortis de la page de la version** — l'installeur moteur, le paquet de ressources avec sa signature et `latest.json` passent dans une publication unique `updates`, jamais marquée comme dernière. Les applications à partir de la 8.1.1 lisent `releases/download/updates/latest.json` ; une 8.1.0 installée ne se voit pas proposer cette mise à jour et passe une fois par l'installeur complet. Le `.sig` séparé de l'installeur moteur n'est plus publié, sa signature étant dans `latest.json`.
- **Page de la version en anglais**, avec un lien vers les notes en français.
- **Quatre dépôts dédiés publiés** pour les lecteurs de fichiers, les images de carte, le décodeur de film et l'API Halo (ADR 0043) ; LevelUp compile toujours depuis `libs/`.

### Sécurité
- **En-têtes d'identité retirés sur redirection vers un autre hôte** — le client HTTP gardé les enlève quand une redirection quitte l'hôte d'origine.

## [8.1.0] - 2026-11-09

> L'application Windows. LevelUp se livre désormais aussi comme une application Windows installable, par utilisateur : une coquille Tauri 2 qui lance **le même serveur Go** en processus enfant et affiche **la même interface web** dans WebView2. Côté serveur, elle repose sur une notion nouvelle, le **profil de déploiement** (ADR 0044), et sur un contrat écrit entre la coquille et le serveur (ADR 0045). La version porte aussi l'application à N langues (ADR 0040), les briques Go sous `libs/` (ADR 0041 à 0043), le travail sur l'Explorateur et la Synthèse, et des correctifs du rejeu.

### Added
- **La médiathèque suit le disque** (ADR 0046) — renommer ou déplacer une capture dans l'explorateur conserve sa fiche, ses likes et son rattachement au match ; un fichier disparu est listé dans « Fichiers introuvables », revient seul s'il réapparaît, et peut être fondu dans une autre fiche ou oublié. Une vidéo convertie reste lisible quand son original est supprimé. Si un dossier entier est indisponible ou si la moitié disparaît d'un coup, rien n'est masqué sans confirmation. L'indexation ne relit plus en entier les fichiers inchangés.
- **Corbeille sur l'application de bureau** — supprimer un média depuis l'application envoie son original à la Corbeille de Windows, avec un message explicite ; sur un disque sans Corbeille, la suppression est définitive, et le dit. Nouvelle action « Afficher dans l'explorateur ».
- **Recalcul automatique des notes personnalisées** (ADR 0047) — quand une mise à jour change la formule du LUSR ou de la note de performance, l'historique de chaque joueur est recalculé au démarrage. Le premier démarrage après cette version recalcule chaque joueur une fois.
- **LevelUp pour Windows (application de bureau)** — Windows 10 ou 11, 64 bits, installeur NSIS par utilisateur sans droits d'administrateur : le programme va dans `%LOCALAPPDATA%\Programs\LevelUp`, les données dans `%LOCALAPPDATA%\LevelUp`, qu'une désinstallation ne supprime jamais (une réinstallation les retrouve). La coquille (`apps/desktop`, Tauri 2 ; le Rust n'est admis que sous `apps/desktop/src-tauri`, sans logique métier) lance le binaire du serveur en processus enfant avec `-mode desktop -arret-sur-stdin`, tient la fenêtre, la zone de notification et la mise à jour, et arrête proprement le serveur avant de se fermer. Le runtime WebView2 est installé par l'amorceur Evergreen quand il manque. Un seul numéro de version circule dans le tag git, `Cargo.toml`, `tauri.conf.json` et les `-ldflags` du serveur, et `release.yml` refuse tout écart. Mono-utilisateur, autonome, Windows seulement (macOS et « se connecter à un serveur distant » ne font pas partie de cette version). Notes d'exploitation : `docs/RUNBOOK_DESKTOP.md`.
- **Installeur non signé par un certificat de code, mise à jour signée par sa propre clé** — Windows SmartScreen avertit à chaque installation (la page de téléchargement détaille « Informations complémentaires », puis « Exécuter quand même »). La mise à jour est signée par une paire de clés Tauri indépendante de tout certificat ; `latest.json` est signé et publié sur les releases GitHub ; la mise à jour est proposée, jamais imposée, et l'installeur ne s'exécute qu'après l'arrêt propre du serveur (un installeur ne peut pas remplacer un exécutable en cours). La release échoue avant la compilation quand le secret de signature manque. La sauvegarde et la rotation de la clé sont écrites dans l'ADR 0045 (D-16).
- **Les mises à jour ne téléchargent que le moteur** — l'installation Windows est faite de deux unités : le moteur (application, serveur, front compilé) et un paquet de ressources (images, sons, données de référence, ffmpeg) identifié par l'empreinte de son manifeste. La première installation est complète et fonctionne hors ligne ; une mise à jour courante télécharge environ 30 Mo au lieu de 152, et le paquet n'est retéléchargé que s'il a changé (en arrière-plan, jamais pendant une partie, vérifié par signature et somme SHA-256, et prêt **avant** l'installation du moteur qui l'exige). L'image hébergée embarque le paquet et refuse de démarrer quand son paquet n'est pas celui du moteur. Paramètres > Application > Ressources montre l'état. ADR 0045 D-30, runbook `docs/RUNBOOK_DESKTOP.md`.
- **Notes de mise à jour dans la langue de la boîte** — `latest.json` porte `notes` (français) et `notes_en`, tirées de la première section de `docs/FR/RELEASE_NOTES.md` et de `docs/RELEASE_NOTES.md` ; le workflow échoue avant la compilation quand cette section ne porte pas la version du tag. La coquille choisit la langue d'après `config/locales.toml`. Un chien de garde interrompt une mise à jour qui ne reçoit aucun octet pendant 60 s ou dure plus de 60 min et rend le verrou de vérification.
- **ffmpeg livré** — la version LGPL officielle (environ 80 Mo, `--enable-version3` sans composant GPL, épinglée par URL et SHA-256) est installée à côté du serveur avec le texte LGPL, le lien des sources et `apps/desktop/THIRD_PARTY_NOTICES.md`. Un résolveur unique (`internal/media/binpath.go` : `LEVELUP_FFMPEG_DIR`, puis le dossier de l'exécutable, puis `PATH`) remplace les littéraux dispersés, avec un garde-rail archlint.
- **Encodeur H.264 choisi par capacité** — le ffmpeg livré n'a pas libx264 : le serveur liste les encodeurs une fois (`ffmpeg -encoders`, en cache par chemin de binaire), essaie `libx264`, puis `h264_mf` (Media Foundation), puis `libopenh264`, avec un essai réel sur une image par candidat et un repli journalisé ; le transcodage HLS est refusé avant tout lancement par une erreur typée (`ErrNoH264Encoder`) quand aucun ne marche. La page Médias affiche un bloc explicatif sur une édition Windows N ou KN (sans Media Foundation) avec un lien vers le Media Feature Pack de Microsoft ; le verdict est publié par `/admin/health` et `/bootstrap` (`media_h264_missing`).
- **Profil de déploiement (ADR 0044)** — une seule notion `Deployment` (`hosted`, `desktop`, `demo`, `dev`) résolue **une fois** dans `internal/config` à partir de `LEVELUP_ENV`, `LEVELUP_DEMO_MODE`, `LEVELUP_AUTH_MODE` et du mode de lancement ; `AuthMode` (une valeur dérivée `desktop`, qui n'est pas une valeur admise de `LEVELUP_AUTH_MODE`), l'hôte d'écoute (forcé à la boucle locale en `desktop`) et les capacités fines sont dérivés, jamais posés à la main. `/bootstrap` publie les capacités (`can_use_compact_chrome`, `can_login_via_browser`, `can_compare_accounts`, `can_watch_game_process`, `can_integrate_shell`, `can_schedule_refresh`, `can_backup_to_folder`, `can_import_from_site`, `can_export_for_desktop`, `can_report_diagnostic`, `can_limit_memory`, `can_offer_windows_download`, `can_update_app`, ...) et le web se branche dessus, jamais sur le nom du profil. Les tâches de fond sont déclarées par profil ; un ratchet archlint interdit toute nouvelle lecture de `.DemoMode`, `.AuthMode` ou `LEVELUP_ENV` hors du résolveur. `-mode desktop` avec `LEVELUP_DEMO_MODE=true` est refusé au démarrage.
- **Contrat coquille-serveur (ADR 0045)** — le serveur annonce `listening`, `ready`, `failed{state}`, `stopping` et `stopped` sur stdout (un seul écrivain ; les événements `notification` et `shell_settings` s'y ajoutent) ; il s'arrête sur l'EOF de stdin ou sur `POST /api/v1/internal/shutdown` (boucle locale seule, en-tête secret comparé en temps constant), et un arrêt propre est la ligne de journal `arrêt: terminé clean=true` sans aucun `*.wal` restant. `/desktop/enter?secret=` (usage unique) pose le cookie de la coquille suffixé par le port ; `/health` est la seule route ouverte ; le `Host` est vérifié strictement. Les libellés de la coquille viennent de `GET /api/v1/desktop/strings` (`internal/i18n/messages/desktop.toml`), avec un catalogue de repli généré à la compilation dans toutes les langues de `config/locales.toml` pour les états où le serveur ne répond pas. Chaque côté est testé contre un faux de l'autre (un faux processus enfant en Go sous `apps/desktop/testdata`, un faux lanceur dans les tests de `cmd/server`).
- **Port stable et un seul serveur par racine de données** — le port est mémorisé dans `<DataRoot>/desktop/port` (l'origine du navigateur inclut le port : un port aléatoire viderait `localStorage` et IndexedDB à chaque lancement) ; s'il est pris, un port libre est choisi, écrit, et un avertissement est journalisé. Un verrou noyau `<DataRoot>/levelup.lock` (`internal/platform/instancelock`) fait échouer un second détenteur (`ErrInstanceDejaLancee`, `failed{state:"locked"}`). En `desktop`, le secret de session est généré au premier lancement et écrit en `0600` dans `<DataRoot>/auth/session_secret` ; le secret public par défaut n'est jamais utilisé.
- **Jetons scellés par le coffre Windows (ADR 0023 amendée)** — un port `TokenCipher` dans `platform/auth` à deux implémentations choisies par le profil (capacité `TokenVault`), `plain` (hébergé : fichiers identiques à l'octet près à avant) et `dpapi` (`CryptProtectData`, portée utilisateur courant) : les champs sensibles de `watcher_tokens/{xuid}.json` et du fichier d'état du watcher sont scellés champ par champ, un champ `cipher` dit comment, un fichier `plain` est réécrit scellé à la prochaine écriture, et un fichier scellé copié sur un autre compte ou une autre machine est illisible exprès (refus typé `ErrTokenFileSealed`, journalisé une fois par fichier et par processus, compté). `token-import` et `token-capture` écrivent par le même port. La règle de la source unique et ses sentinelles sont inchangées.
- **Mise en commun accordée à l'utilisateur local (exception à l'ADR 0038)** — en `desktop`, la décision de mise en commun est enregistrée `granted` avec la base `desktop_single_user` pour le seul jeton de la machine (capacité `PoolGrantedToLocalUser`) ; une décision existante n'est jamais écrasée et le bandeau de consentement reste masqué.
- **Connexion par le navigateur par défaut** — flux code d'autorisation avec PKCE S256 et adresse de retour loopback `http://localhost:<port>/auth/xbox/callback` servie par le serveur local ; `GET /api/v1/auth/xbox/login` rend l'`authorize_url` et ouvre une tentative liée à la session de la coquille (`state` de 32 octets, usage unique, 10 minutes, `Host` loopback strict). Elle aboutit au même point d'arrivée que le code d'appareil (`AuthCompletion` : profil suivi, jetons scellés, porte de profil de l'ADR 0035), une page de retour dans chaque langue dit « Connexion réussie, vous pouvez fermer cet onglet », et l'assistant de premier lancement passe seul à la suite. Le code d'appareil reste en secours, et aucune page de connexion ne s'ouvre jamais dans la fenêtre de l'application. L'application Azure publique partagée doit lister `http://localhost/auth/xbox/callback` comme adresse de redirection (un port est admis sur `localhost`). Le `code` et le `state` n'atteignent jamais les journaux.
- **Séquence de réveil et mode `refresh-only`** — sous la capacité `WakeSequence` (desktop seul) : un tic de synchronisation immédiat quand le dernier cycle est plus ancien que l'intervalle, une vérification des jetons au démarrage pour chaque profil suivi (jeton mort : `reauth_required` et bandeau ; pas de réseau : rien de marqué, nouvel essai avec un délai croissant), et la même séquence quand l'horloge murale et l'horloge monotone divergent de plus de 2 minutes (l'horloge monotone de Go ne compte pas la veille de Windows). `-mode refresh-only` est un mode du même binaire : il prend le verrou d'instance, n'ouvre aucune base et n'écoute sur aucun port, fait tourner les jetons et sort avec 0, et ne fait rien quand l'application est ouverte. Le réglage `scheduled_refresh` (désactivé) crée la tâche planifiée par utilisateur `LevelUp\Refresh-<8 hex>` (toutes les 6 heures, sans élévation, définition importée en XML pour que `StartWhenAvailable` reprenne après une veille) ; le suffixe est l'empreinte du dossier de données, si bien qu'un test ou une autre installation ne touche jamais la vôtre ; la tâche est réécrite à chaque démarrage quand le réglage est actif.
- **Mode jeu** — `internal/platform/gameproc` énumère les processus Windows (ToolHelp32, noms seuls, jamais la mémoire du jeu) toutes les 15 s sous la capacité `GameProcessWatch`, avec les noms d'exécutables déclarés par titre (`process_names` dans `title.toml` ; `HaloInfinite.exe` pour le titre intégré). Tant que le jeu tourne, la porte du travail lourd (`HeavyWorkAllowed`, `scheduler.runHeavy`) retient la cuisson des rejeux, les audits de santé des données, les balayages de noms d'actifs, le rafraîchissement du catalogue et le classement mondial, et le décodage des films qui suit une synchronisation attend la fin du match ; quand le jeu se ferme, une synchronisation est demandée (anti-rebond de 60 s) si la synchronisation automatique est active, ce qui est le cas par défaut dans l'application de bureau. Réglage `game_process_watch` (actif). Journal : `game_mode: enter` / `leave`.
- **Notifications, icône de la zone de notification et démarrage avec Windows** — tout est désactivé par défaut, sous `ShellIntegration` : `native_notifications` relaie les notifications de la cloche (synchronisation terminée, erreur de synchronisation, défi, série, record, rang) en notifications Windows quand la fenêtre est masquée ou pas au premier plan, pour le seul compte connecté, avec le texte du catalogue dans la langue du joueur ; `close_to_tray` fait que la croix réduit l'application dans la zone de notification (menu Ouvrir / Synchroniser maintenant / Quitter ; « Synchroniser maintenant » est une commande `sync` écrite sur la stdin du serveur ; l'icône n'existe que tant que le réglage est actif, et si elle ne peut pas être créée la croix quitte au lieu de masquer) ; `start_with_windows` ajoute une entrée `HKCU\...\Run` par utilisateur qui lance l'application réduite (`--minimized`) et respecte une entrée que l'utilisateur a désactivée dans le gestionnaire de tâches de Windows.
- **Sauvegarde Parquet, restauration et import depuis le site** — `backup_dir`, `backup_interval` (heures entières, 1 à 168, 24 par défaut) et `backup_keep` (1 à 60, 7 par défaut) : un jeu `levelup-<AAAAMMJJ-HHMM>/` contient un Parquet zstd par table de chaque base, le schéma, les fichiers de configuration, de comptes et de jetons, et `manifest.json` avec le SHA-256 de chaque fichier (les films archivés sont exclus). Un jeu est construit dans un dossier `.partial-*` renommé à la fin ; les bases sont lues par la porte de lecture tenue avec une attente de bail bornée par table, une base occupée rend le jeu `partial`, la rotation ne supprime que des dossiers `levelup-*` et garde toujours le dernier jeu complet, et aucun jeu ne démarre pendant une partie. Le dossier est validé par le serveur (absolu, existant, accessible en écriture, hors du dossier de données). Restauration : `levelup-server.exe -mode restore --from <jeu> --to <racine des données> [--dry-run] [--force]` (alias `levelup backup restore`), qui vérifie chaque somme et refuse tant qu'un serveur tient le verrou d'instance. Côté hébergé, `POST /export/desktop/token` (jeton à usage unique de 256 bits, 15 minutes, seule son empreinte est gardée) et `GET /export/desktop` (un export par heure et par joueur) livrent un zip des matchs du joueur (registre des matchs, participants, médailles, événements marquants, enrichissements ; jamais un jeton, un compte ni les données d'un autre joueur) ; dans l'application, `POST` / `GET /import/site` le télécharge (https seul, aucune redirection, taille et durée bornées, entrées validées contre la liste fermée et les sommes) et ajoute les matchs qu'elle n'a pas par un persister dédié en INSERT seul (`persist.ImportPersister`). Titre par défaut seulement pour l'instant.
- **Rapport de diagnostic et plafond mémoire** — `POST /api/v1/desktop/diagnostic` écrit `<DataRoot>/diagnostics/levelup-diag-<AAAAMMJJ-HHMM>.zip` (les 5 derniers Mo de chaque journal, `app_info`, réglages expurgés, état de la tâche planifiée, diagnostic de schéma de chaque base) ; les clés interdites sont retirées des documents et une passe `Scrub` nettoie le texte des journaux (en-têtes, JWT, jetons Microsoft, paires `clé=valeur`, paramètres d'adresse, valeurs exactes des secrets du processus), vérifié par un test. Le réglage `memory_limit_mb` (0, ou 1024 à 32768) fixe le `memory_limit` de DuckDB de chaque base ouverte, à chaud et à chaque ouverture de connexion (0 = défaut du serveur, 512 Mo) ; la mémoire résidente du processus est publiée sous `levelup.process.rss_mb` et affichée dans Paramètres.
- **CHECKPOINT périodique en profil desktop** — `desktop_checkpoint_interval` (5 minutes par défaut, de 30 s à 1 h) fait un CHECKPOINT de chaque base tenue en lecture-écriture par le processus, sous le bail d'écriture (une base en lot d'écriture est sautée et comptée), journalisé avec sa durée, échecs comptés (`levelup.checkpoint.periodic`) ; un ratchet archlint fige le site unique du CHECKPOINT.
- **Archive des films : dossier déplaçable, chunks en zstd** — la racine de l'archive (`film_chunks/`, `film_manifests/`) est le réglage `film_archive_dir` (`data/cache` par défaut), avec son occupation affichée, une alerte disque par volume, et le choix de ne pas archiver proposé dans l'assistant de premier lancement (jamais dans l'installeur). Les chunks sont stockés en zstd niveau 3 à la réception quand cela les raccourcit (`filmcache.Write`, le point d'écriture unique ; brut, zlib et zstd se reconnaissent à l'en-tête) ; `levelup film recompress` convertit les chunks existants un film à la fois (relus et comparés avant un remplacement atomique) et `levelup film archive-move` déplace l'archive, tous deux lancés par l'utilisateur, jamais automatiquement. La couche `source` reste la seule à importer la bibliothèque zstd (ratchet `no_raw_film_bytes_outside_source`) et les révisions de couche du décodeur sont inchangées.
- **Langue et fuseau du système au premier lancement** — sous la capacité `AdoptSystemLocale` : `internal/platform/syslocale` lit le registre Windows et les langues d'interface préférées et fait correspondre 139 clés de fuseau Windows à l'IANA ; une valeur déjà écrite dans `app_settings.json` gagne toujours et rien n'est réécrit ; une langue système absente de `config/locales.toml` donne `en` ; un fuseau invalide se replie, journalisé, sur `Europe/Paris`. Le serveur embarque désormais la base des fuseaux (`time/tzdata`) : il ne pouvait charger aucun fuseau sur un PC sans Go installé.
- **Interface de bureau** — une barre latérale (celle de la vue mobile) remplace la barre haute et le pied de page sous `can_use_compact_chrome` : marque, sélecteur de jeu, joueur et cloche, sections, puis Aide, Signaler un problème, Paramètres, thème, À propos et version ; repliable en rail d'icônes de 56 px (bouton et `Ctrl+B`, état mémorisé, repli automatique sous 1 100 px sans écraser un choix manuel, infobulles, menu volant des onglets d'une section, 16 glyphes Lucide copiés sous ISC). La fenêtre « À propos » (modale, focus piégé) montre la version, le bloc de mise à jour avec un « Rechercher une mise à jour » qui fonctionne, les licences, les mentions tierces au tag de la version, la mention Microsoft, le dossier des données avec un bouton « Copier », la confidentialité, les conditions et le rapport de diagnostic. L'accueil garde sa bannière d'identité et ses indicateurs sans l'image de couverture ; les référentiels (cartes, armes, médailles) s'ouvrent dans un volet ancré à droite de la page (`Ctrl+Maj+L`, 280 à 640 px, largeur mémorisée) ; les liens qui ouvrent un nouvel onglet vont au navigateur par défaut et la fenêtre n'en ouvre jamais une seconde ; l'onglet « Classements » est masqué par `can_compare_accounts` (l'application suit un seul compte), avec un état vide honnête à son adresse.
- **Page « Télécharger LevelUp pour Windows » et mention Microsoft** — une route anonyme que seule l'instance hébergée propose (`can_offer_windows_download`), en français et en anglais, avec la configuration requise, l'emplacement des données et le pas-à-pas SmartScreen, et un lien vers la dernière release dans le pied de page ; la mention imposée par les règles d'usage du contenu de jeu de Microsoft (« Halo Infinite © Microsoft Corporation. LevelUp was created under Microsoft's ... ») figure dans le pied de page web et la fenêtre « À propos », son texte restant en anglais dans toutes les langues.
- **Chaîne de compilation et de release Windows** — la voie `go-test-windows-cgo` de `ci.yml` (CGO, compilation du serveur, `cmd/server`, `diskfree`, le fichier `_win.go`, les paquets propres à Windows des briques) sur `release/**` et les pull requests vers `main` ; `release.yml` compile l'installeur (sans signature sur `release/**`), et sur un tag `vX.Y.Z` le signe, vérifie le numéro de version unique, joue `apps/desktop/scripts/e2e-install.ps1` (installation silencieuse, deux lancements, fermeture par `WM_CLOSE`, arrêt propre sans `*.wal`, désinstallation silencieuse, données conservées ; job `desktop-e2e`) et publie la release avec `latest.json`. Le job CI de la grammaire est découpé en trois lots.
- **Briques Go sous `libs/` (ADR 0041 à 0043)** — `libs/gamefiles` (lecteurs de fichiers du jeu), `libs/himap` (images de carte), `libs/film` (décodeur de film, façade `libs/film/decfilm`, empreintes de couche tenues par un cadre historique) et `libs/haloapi` (`xblauth`, `infinite` dont les services UGC cartes et GameCMS, `halo5`, `xboxlive`, et l'enregistreur public `haloapitest`) sont des modules Go séparés reliés à `apps/go-api` par `go.work`, sans `replace` ni `require` ; la table des imports est `archlint/briques_imports_test.go` et `make libs-test` remplace `./...` au-delà des frontières de module. `haloapi` est sans état ni politique (le `Doer`, `Retry`, `Endpoints`, `ClientAzure`, `Descriptor`, les jetons et la langue sont tous passés ; les octets de film restent compressés, `filmfetch` décompresse) ; l'exploitation reste dans `platform/auth`, `games/halo_infinite/haloadapter`, `games/halo_5` et `sync/filmfetch`. Quatre briques sont publiables depuis le dépôt unique (`gamefiles` GPL-3.0 à cause de `ooz` ; `himap`, `film` et `haloapi` AGPL-3.0), avec un README par brique dont l'exemple est compilé par `example_test.go` ; les tags de version `libs/<brique>/vX.Y.Z` sont posés par le mainteneur seul, `v0.x` sans promesse de stabilité.
- **Synthèse : score de performance par carte et par mode** — les graphiques « Par carte » et « Par mode » portent une courbe du score de performance moyen (de 0 à 100, axe de droite) au-dessus des barres de résultats. Chaque point prend la couleur de son palier ; la courbe s'interrompt sur une colonne sans match noté (les matchs non terminés n'ont pas de score).
- **Administration : formulaire des traductions avec une saisie par langue** — le formulaire qui modifie les noms de cartes, de modes et d'armes propose un champ pour chaque langue de l'application, au lieu d'un couple français et anglais figé.
- **Prêt pour d'autres langues** — la liste des langues de l'application est déclarée une seule fois ; tous les textes des pages, du serveur et des exports la lisent, ajouter une langue ne demande plus de passer page par page.

### Changed
- **Trois racines de chemins (ADR 0008 amendée)** — `title.Roots` sépare `ResourcesRoot` (ressources du programme : référentiel du rejeu, `metadata-prebuilt.zip`, fichiers statiques), `DataRoot` (bases, jetons, caches, surcouches générées) et `LogsRoot`, résolues une fois dans `internal/config` (`LEVELUP_RESOURCES_DIR` ou `LEVELUP_REPO_ROOT` ou détection, `LEVELUP_DATA_DIR`, `LEVELUP_LOGS_DIR` ; un `.env.local` n'en pose aucune) ; les enfants de cuisson des rejeux reçoivent les trois racines ; la disposition par défaut est inchangée. Un ratchet archlint interdit de lire `RepoRoot` hors de `internal/config` et de `PathResolver` (liste figée, qui ne fait que diminuer). Le Dockerfile et `docker-compose.yml` abandonnent `LEVELUP_ROOT` et `LEVELUP_DATA`, que rien ne lisait, et posent les trois racines.
- **Un seul serveur par racine de données, sur tous les profils** — tout profil de serveur (hosted, dev, demo, desktop) prend désormais le verrou d'instance `<DataRoot>/levelup.lock` au démarrage, avant le port : un second serveur sur la même racine est refusé (`locked`), et `-mode restore` retrouve le verrou tenu par le serveur qui tourne sur la racine dont il remplacerait les bases.
- **Une migration en échec arrête le démarrage, avec une copie avant** — une erreur de migration, un verrou encore tenu après la reprise bornée (arrêt forcé sous Windows, antivirus, outil de sauvegarde) ou une base écrite par un binaire plus récent (`title_schema_version` lue par une courte connexion en lecture seule, `ErrSchemaNewerThanBinary`) ne laissent plus le serveur boiter : il reste sur la porte de démarrage avec un état **non réessayable** en 503 (`locked`, `migration_failed`, `schema_newer`), journalise l'erreur et sort avec un code non nul. Quand des étapes sont en attente, la base fermée et son WAL sont d'abord copiés dans `MigrationBackupsDir` (`<base>.v<version>.<date>.duckdb[.wal]`, deux conservés, refus si l'espace libre est insuffisant). L'écran de démarrage web distingue ces états et attend plus longtemps tant que le serveur répond `migrating`.
- **Arrêt propre sous Windows** — une demande d'arrêt unique (`requestShutdown`, sous `sync.Once`) sert les signaux, l'EOF de `-arret-sur-stdin` et la route d'arrêt à secret ; le lanceur de développement `cmd/devlaunch` tient la stdin du serveur pour qu'`air` l'arrête de la même façon. `main.go` est découpé en fichiers `boot_*` (configuration et migrations, fournisseurs, auth et persist, tâches de fond, routeur et arrêt) par déplacements purs.
- **Expirations sur l'horloge murale** — l'échéance d'un jeton en cache abandonne sa lecture monotone (`time.Now().Round(0)`) : l'horloge monotone de Go ne compte pas la veille sous Windows, si bien qu'un portable réveillé gardait un jeton qu'il croyait vivant.
- **Une connexion par code d'appareil persiste le jeton de rafraîchissement dans tous les modes d'authentification** — `none` compris, où il se perdait ; le profil suivi, le rejeu à la création du profil et le rejeu en mémoire des jetons si l'annuaire n'a pas encore créé le profil suivent (`AuthCompletion`, ex-`DeviceCodeCompletion`). Une installation mono-utilisateur continue donc de synchroniser après la première heure.
- **Sons du rejeu en Opus** — les 184 fichiers WAV deviennent des Ogg Opus 96 kbit/s (84 Mo ramenés à 4,9 Mo), boucles rendues à l'échantillon près, après une écoute comparée ; les sons d'armes livrés sont aussi en Opus. Risque accepté : Safari sur iOS, sur le site hébergé.
- **En-têtes de page uniformes** — `PageHeader` (un seul `h1` de 20 px, un chapeau de 13 px, une zone de titre de hauteur fixe et une ligne d'onglets réservée même quand une section n'a aucun onglet, collante quand elle en a) sur les sept sections de `L1_SECTIONS` autres que l'accueil, avec un chapeau par section dans chaque langue, des onglets filtrés par capacité, identiques sur le site et dans l'application ; l'accueil garde sa bannière d'identité et l'Escouade rend son en-tête dans sa propre mise en page. Un test garde-rail fige une ligne par section et la formulation du chapeau.
- **Polices auto-hébergées** — Roboto (variable de 100 à 900, sous-ensembles latin et latin-ext, SIL OFL 1.1) remplace les liens Google Fonts ; un garde-rail Vitest interdit `fonts.googleapis` dans `index.html`.
- **Rejeu : l'écran occultant redessiné** — cœur bleu nuit, bord électrique et trois éclairs sur la courbe de `replay-zone-bolt`, partagés avec la fiche du joueur, immobiles sous mouvement réduit ; la bulle opaque et les pions au-dessus sont inchangés.
- **Rejeu : le moteur d'un véhicule ne sonne que s'il bouge** — vitesse supérieure à 1 (mesurée sur 500 rejeux) ; un arrêt de moins de 1,5 s est fusionné, un arrêt plus long éteint la boucle en fondu (0,6 s) puis la rallume en fondu (0,3 s) sans rejouer l'entrée et la sortie ; le clip de ralenti disparaît (Scorpion compris).
- **Accueil : une tuile « Sessions récentes » seule** occupe toute la largeur.
- **Cartes republiées comptées comme une seule** — deux identifiants de même nom et de même clé de module (une carte intégrée) forment un seul groupe sans variante ; les versions d'une carte Forge de même nom se regroupent aussi (Shogun, Houseki), sauf si plusieurs clés de module différentes se partagent le nom.
- **Les commentaires ne citent plus de documents internes** — 1 074 citations de documents `.ai/` disparaissent des commentaires de `apps/` et `libs/` (le contrat reste, l'histoire part, un ADR est cité quand il couvre le sujet) ; le ratchet `doc_chemins_ai_test.go` est remplacé par `commentaires_references_test.go` (plafond 0 dans les commentaires Go et dans tout source web). Les plafonds de taille du décodeur sont abaissés.
- **Variantes de carte comptées avec leur carte de base** — les variantes « - Ranked » et « Heavies » (par exemple « Solitude - Classé », « Du lourd sur Fragmentation ») comptent désormais sous leur carte de base dans toutes les statistiques par carte : grille et lectures de placement de la Tactique, taux de victoire par carte et briefing de l'Explorateur, cartes les plus jouées de la Synthèse, Escouade et Coéquipiers, Séries temporelles et carte fétiche de l'Accueil. Une variante sans carte de base (Treillis, Vacancy) reste seule. Le rejeu et la vue d'un match gardent le nom de la variante réellement jouée.
- **Briefing de l'Explorateur : les cartes ne disparaissent plus selon les filtres** — « Par carte », « Par mode » et « Par sélection » retiennent une carte, un mode ou une sélection dès 5 matchs (au lieu de 10) et en comparent au moins deux ; en dessous, la carte reste à sa place avec un encadré en pointillé qui dit pourquoi. « Par contexte » demande 5 matchs en solo et 5 en escouade, et donne les deux comptes quand un côté n'y est pas. Une carte n'est absente que si le filtre ne laisse qu'une valeur (la carte filtrée, par exemple).
- **Briefing de l'Explorateur sous 10 matchs** — plus rien n'est retiré : écarts à ton niveau habituel, cartes « Par… », Classement, arme favorite et moments forts s'affichent, et un triangle d'avertissement sur la tuile Matchs signale l'échantillon faible. Avant, seules quatre tuiles restaient, avec une ligne « Échantillon faible ».
- **Tuiles du briefing de l'Explorateur en lignes égales** — quand les tuiles ne tiennent pas sur une ligne, elles se répartissent sur deux lignes de même largeur (4+4, 4+3, 3+3, 3+2) au lieu de laisser la dernière seule sur sa ligne. La tuile « Séries marquantes » devient « Séries » ; son infobulle garde le nom complet.
- **Les noms suivent la langue de l'interface partout** — les noms de cartes, de modes, de listes de jeu, d'armes et de médailles, ainsi que les textes rédigés par le serveur, arrivent dans la langue choisie pour l'interface sur toutes les pages.
- **Changer de langue recharge toutes les données dans la nouvelle langue** — aucun nom ne reste dans l'ancienne langue jusqu'au prochain rafraîchissement.
- **Export CSV dans la langue de la page** — le fichier exporté est rédigé dans la langue de la page d'où il part.

### Removed
- **Option « Exclure BTB du classement carrière »** — elle n'avait aucun effet sur le classement ; elle disparaît.
- **Variables d'environnement mortes `LEVELUP_ROOT` et `LEVELUP_DATA`** — dans le Dockerfile et `docker-compose.yml` ; rien ne les lisait.
- **Liens Google Fonts** — dans `index.html`, remplacés par la police auto-hébergée.

### Fixed
- **Rejeu 2D : une vie finit à la mort que le film écrit** — le film peut cesser d'écrire la position d'un joueur quelques secondes avant sa mort : le joueur passait trop tôt à « éliminé » et le fil des éliminations portait une ligne sans icône. Un joueur que les résultats du match donnent présent à la fin reste sur la carte jusqu'au bout, même sans position.
- **Rejeu 2D : l'équipement de réapparition et de début de match s'affiche** — la famille d'un objet porté se lit désormais sur l'objet lui-même, quelle que soit la façon dont le joueur l'a obtenu. Ces objets n'avaient jusqu'ici ni dessin, ni son, ni compte d'usages.
- **Rejeu 2D : un seul détecteur de menaces actif par joueur** — en lancer un second met fin au premier, y compris après une mort, et la durée lue dans le film est plafonnée.
- **Rejeu 2D : les compteurs sur les vignettes** — les usages d'équipement et le stock de grenades se posent sur le coin de leur vignette et ne sont plus rognés à côté des longues icônes d'armes ; la grenade équipée se désigne par sa seule couleur.
- **Rejeu : le drapeau pris par notre équipe sonne une fois, comme dans le jeu** — l'événement déclare sa couche d'alerte répétée trois fois à 850 ms d'intervalle et le son la jouait trois fois (4,59 s) ; il est refait depuis la banque CTF avec une seule lecture de cette couche (2,89 s). Le côté adverse est inchangé.
- **Accueil : « Tout voir » des citations proches de l'achèvement** mène directement à la route finale au lieu de passer par une redirection.
- **Signaler un problème : le formulaire ne prend plus à tort la branche « fenêtre bloquée »** — `window.open(..., 'noopener')` rend toujours `null`, donc le formulaire copiait l'adresse et restait ouvert même quand GitHub s'était ouvert, sur le site aussi ; le formulaire clique désormais un lien `target="_blank"`.
- **Dépendance web** — `seroval` 1.7.3 dans le verrou npm (avis de gravité haute).
- **Filtre de cartes de la Synthèse, de l'Escouade et des Coéquipiers** — choisir une carte ramène aussi les parties jouées sur ses variantes, comme le faisait déjà le filtre de l'Explorateur.
- **Halo 5 : « Par mode » de la Synthèse était vide** — les matchs Halo 5 portent désormais leur mode (Assassin, Capture du drapeau, Bases...) sur toutes les pages, par une règle déclarée une fois par jeu ; le graphique « Par mode » de la Synthèse les liste avec leur courbe de performance.
- **Halo 5 en anglais : cartes et listes de jeu sans nom** — elles n'affichaient rien quand l'interface était en anglais ; leur nom s'affiche désormais.
- **Halo 5 en français : des noms restés en anglais** — certains noms (cartes, modes...) qui s'affichaient en anglais apparaissent maintenant en français.
- **Noms de rangs dans la langue de l'interface** — les paliers s'affichaient tels qu'enregistrés au moment du match : en français sur Halo Infinite même avec l'interface en anglais, en anglais avec des chiffres arabes sur Halo 5 même en français (« Diamond 4 »). Ils suivent désormais la langue de l'interface, en chiffres romains (« Diamant IV », « Diamond IV »), dans l'Explorateur, l'Accueil, la Carrière, le Classement, les sessions et la vue d'un match.
- **Défis créés en anglais** — un défi tiré d'un modèle pendant que l'interface était en anglais restait ensuite en anglais ; il suit maintenant la langue de l'interface, comme un défi créé en français. Un défi renommé garde son texte.
- **Rejeu 2D : capteur de menaces, traqueur de menaces, écran occultant et champ de réparation absents de la carte** — depuis la mi-septembre ces quatre équipements ne se dessinaient plus (leurs sons jouaient toujours). Ils se dessinent de nouveau là où ils retombent, lu dans le film : le capteur marque les adversaires qu'il détecte et disparaît, comme le champ de réparation, quand le film le dit ; le traqueur montre son impulsion à son point d'arrivée. Ils comptent de nouveau dans la présence en zone, l'infobulle au survol et le compte « déployé » des usages du rejeu. Le mur de protection et la faille du translocateur sont inchangés.
- **Rejeu 2D : le mur de protection et l'écran occultant durent autant que le film le dit** — le mur disparaissait après 10 s pile et l'écran après 7,5 s pile. Le film écrit quand le panneau du mur est supprimé (12,4 s en général, 16,7 s dans un match aux durées plus longues) et quand la bulle de l'écran naît puis disparaît (7,5 s, dessinée là où la bulle se forme, y compris pour un écran dont la grenade n'a aucune trajectoire). Sans cette lecture le rejeu garde une durée de repli (12,5 s pour le mur, 7,5 s pour l'écran). Le début du mur et son tracé, la faille et tous les sons sont inchangés.
- **Les matchs exclus quittent le graphe de carrière** — un match exclu n'apparaît plus sur le graphe de classement et ne pèse plus dans les composantes de performance, et le graphe se met à jour dès la fin de l'exclusion. Un recalcul complet qui n'a pas pu écrire un match signale désormais l'échec au lieu d'annoncer un succès.
- **Citations** — un échec de chargement des règles affiche l'état d'erreur de la page au lieu d'une page vide, les noms tiennent sur deux lignes, la barre de filtres sans effet disparaît, et les citations ajoutées par une mise à jour arrivent sur une installation existante au démarrage suivant.
- **Multi-titre et connexion** — les moteurs de synchronisation reçoivent toujours la base partagée de leur titre, le recalcul des sessions ne crée plus de base pour les profils réservés aux jetons, un 404 tardif ne relance plus une connexion Xbox réussie, et le rafraîchissement des jetons commence par le client qui a réussi en dernier, sans l'appel refusé à chaque cycle.

## [8.0.7] - 2026-10-26

### Added
- **Rejeu : seize cartes Forge de plus** — Arrival, Beaver Canyon, Canopy, Cold Storage, Exiled, Formation, Foundry, Gondolas, Guardian, Immolate, Kusini Bay, Narrows, Perdition, Skyblocks, Thunderbowl et Timberland Evolved étaient refusées par le rejeu (« carte hors catalogue »). Leur canevas Forge est prouvé depuis les fichiers du jeu (identifiant de niveau) : leurs matchs ont désormais un rejeu 2D.
- **Rejeu : cinq nouveaux fonds de carte** — Arrival, Beaver Canyon, Exiled, Perdition et Timberland Evolved, validés un par un. Formation, Gondolas, Kusini Bay, Skyblocks et Thunderbowl se rejouent sur fond neutre pour l'instant.
- **Citations : nouveaux visuels** — « Rapatriement agressif », « Défense de zone », « Crâne intouchable », « Chasse au porteur » et « Prise du crâne » reçoivent une illustration blanche à ombre.

### Fixed
- **Miniatures des variantes classées** — « Vacancy - Ranked », « Argyle - Ranked », « Empyrean - Ranked », « Catalyst - Ranked », « Fortress - Ranked » et toute autre carte « - Ranked » sans image propre affichent la miniature de leur carte de base. Arrival, Exiled, Kusini Bay et Vallaheim reçoivent leur miniature officielle.
- **Vue match : plus de faux message « Les médailles et citations ne sont pas disponibles »** — un match sans médaille gagnée est une donnée complète ; le message ne s'affiche plus que si les stats du joueur pour ce match manquent aussi.
- **Citations : Bulldozer est rangée en Multijoueur.**
- **Titre d'onglet de la page Citations en anglais** : « Commendations », comme l'onglet de navigation.

## [8.0.6] - 2026-10-26

### Fixed
- **Le joueur choisi reste sélectionné** — après avoir choisi un joueur dans le sélecteur, changer la langue (ou tout ce qui recharge le contexte de l'application) pouvait revenir au profil par défaut. Les requêtes de la page précédente, encore en cours au moment du choix, réécrivaient l'ancienne session en se terminant ; une requête qui n'a pas modifié la session ne fait plus que rafraîchir son heure de dernière activité.
- **Carrière : le graphe Évolution LUSR / CSR se lit sur une seule échelle à la fois** — bascule LUSR | CSR dans le titre quand les deux existent, une valeur CSR n'est plus lue avec les rangs du LUSR ; les matchs de placement ne sont plus tracés (la courbe CSR ne plonge plus à 0 à chaque saison) ; les libellés de rang sont centrés dans leur bande et se replient sur le palier entier quand un sous-palier est trop fin. Le graphe Classement des Séries temporelles en profite aussi.
- **Accueil : libellés de placement de la carte Meilleur CSR/LUSR traduits** (français et anglais).

## [8.0.5] - 2026-10-25

### Added
- **Rejeu : explosions à l'impact des projectiles explosifs** — le mortier du Wraith, les roquettes (M41 SPNKr, Rockethog), le Crémateur, l'Hydra, le Fuel Rod, la bombe de la Banshee et les missiles du Wasp explosent désormais là où leur projectile détone, comme les grenades. Chaque projectile est relié au tir qui l'a lancé (même image, même point, une seule arme candidate) ; les armes à plasma n'explosent pas. Le mortier du Wraith et la bombe de la Banshee jouent leur son de détonation du jeu, extrait du jeu et choisi à l'oreille.
- **Escouade : colonne « Performance d'équipe »** dans le tableau des matchs — la moyenne des scores de performance (0-100, 50 = niveau habituel) des membres de l'escouade présents sur le match ; elle remplace la colonne de FDA d'escouade.

### Fixed
- **Rejeu : les véhicules ne disparaissent plus en cours de match** — le lecteur de film pouvait sauter tout le bloc des véhicules dans certaines images complètes du film, et le rejeu prenait ce trou pour la disparition du véhicule : un Wraith et son pilote s'effaçaient 22 s avant leur destruction. Le lecteur ne s'ancre plus que sur un enregistrement que le film confirme lui-même ; sur un échantillon de 400 films, les images où tous les véhicules tombent à zéro sont divisées par deux.
- **Fil des éliminations : les écrasements affichent le pictogramme d'écrasement** au lieu d'un simple point.
- **« Chargement LevelUp… » dans la bonne langue** — l'écran d'attente prend la langue de l'URL, puis celle de la dernière session, puis celle du navigateur, avant la réponse du serveur.
- **Escouade : le tableau des matchs prend la taille de police de l'Explorateur.**
- **Visibilité des médias limitée aux groupes du joueur** — galeries (Accueil, page Médias), liste des auteurs, service des fichiers et onglet Médias du match et du rejeu ne montrent que les médias du joueur de la page et des membres de ses groupes, dans la portée du lecteur ; sans groupe, ses seuls médias.

### Ops
- **Schéma de rejeu 104 et révision de la grammaire du film** — chaque rejeu doit être redécodé depuis son film pour bénéficier du correctif des véhicules et des explosions à l'impact ; d'ici là, les anciens rejeux fonctionnent comme avant.

## [8.0.4] - 2026-10-23

### Added
- **Variantes de carte regroupées sous leur carte de base dans les filtres** — une variante Forge (Heavies, -Ranked) garde son propre identifiant de carte, mais les filtres (Explorateur, pipeline de filtres) la présentent désormais sous le nom de sa carte de base ; les agrégats par carte (vignettes Tactique, taux de victoire) restent répartis par identifiant de variante.

### Changed
- **Captures d'écran du README mises à jour pour la v8.0** — le rejeu 2D, la Tactique, l'usage de l'équipement et les autres features de la v8.0 manquaient à la galerie ; 33 nouvelles captures remplacent le lot pré-v8.0, en parité entre les README anglais et français.

### Fixed
- **Sessions : les graphes ne débordent plus de leurs cartes à l'ouverture de la comparaison** — echarts-for-react fige la largeur mesurée juste après le montage et rate la première notification de redimensionnement ; les graphes remontés pendant la transition de la grille gardaient leur largeur pleine page. `LazyECharts` devient le seul point de montage (redimensionnement automatique coupé, remplacé par une veille sur la taille du conteneur).
- **Séries temporelles : la rangée de tuiles d'objectif déplacée dans l'onglet Usages**, à sa place avec le reste du détail d'objectif, et ne montre plus de cadre vide sur un filtre sans action d'objectif.
- **Séries temporelles : plus de bâtons creux pour les soirées à échantillon faible** sur le graphe « Frags appuyés par un coéquipier ».
- **Vue de match : la ligne de distance d'une arme exige au moins deux frags** — un frag seul ne dit rien de la portée, il ne dessine donc plus de ligne (ni ne garde l'arme dans le graphe) à lui seul.
- **Escouade : retrait de la colonne « Soirée » du tableau des matchs** — jamais demandée.

## [8.0.3] - 2026-10-22

### Ops
- **Dépendances** — Go : duckdb-go 2.10506.0 (DuckDB 1.5.6), kin-openapi 0.151.0, chi 5.5.0, httprate 0.16.1, x/crypto 0.58.0, x/image 0.47.0, x/sync 0.24.0, x/sys 0.49.0, modernc sqlite 1.60.1 ; web : Vite 8.3.5, smol-toml 1.9.1, source-map-js 1.2.2. Tests d'intégration DuckDB (persistance, couche DuckDB, migrations) rejoués en local sur le nouveau pilote.
- **La CI suit les branches d'intégration courtes** — `feat/v75` n'existe plus : le filtre de chemins compare à `main`, les branches `release/**` déclenchent la CI et gardent tous leurs runs (aucune annulation), `replay-corpus-gate` prend `origin/main` par défaut.
- **Historique git réécrit** — adresses e-mail professionnelles retirées des métadonnées de commit, captures mémoire du jeu purgées de tous les commits (contenu de `main` inchangé).

## [8.0.2] - 2026-10-22

### Corrigé
- **Rejeu : l'explosion d'une grenade tombe désormais au bon endroit et au bon instant** — le film écrit la détonation, avec sa position ; le rejeu la posait auparavant à la dernière position connue de la grenade, jusqu'à près d'une seconde avant l'explosion réelle pour une grenade à fragmentation. Vérifié sur cinq matchs, cartes et modes différents : la détonation est retrouvée pour chaque lancer lié, à moins d'un centimètre et de quelques dizaines de millisecondes de l'ancienne approximation, qui ne sert plus que sur le rare lancer qu'elle ne couvre pas.
- **Rejeu : un socle de power-up se vide à l'instant exact du ramassage, plus jusqu'à vingt secondes après** — un socle d'arme lisait déjà l'instant exact de la prise dans le film ; un socle de power-up (camouflage, surbouclier) le fait désormais aussi, au lieu de rester « incertain » jusqu'au prochain relevé programmé, environ toutes les vingt secondes.

### Supprimé
- **Captures mémoire du jeu en cours d'exécution et extraits du jeu inutilisés** — `.ai/archive/V7.5/dumps/` et les captures `tools/ce/*.bin` sortent de l'arbre (copie gardée hors du dépôt) ; les quatre fichiers lus par des tests de la CI (trois cartes Forge, un fichier de zones) et une image lue par les tests `gamefiles` restent, déclarés comme fixtures de test dans `NOTICE`.

### Ops
- **Gamertags des joueurs tiers anonymisés dans les fixtures de films** — pseudonymes de même longueur dans les octets des films et leurs dérivés, décodage identique aux noms près (vérifié sur 11 films) ; une porte réutilisable `cmd/anonymise-gamertags` réécrit toute fixture régénérée depuis le cache des films (la table de correspondance n'est pas versionnée).
- **La purge Docker de nuit retire aussi les images étiquetées inutilisées depuis 30 jours** — les images de base d'un build vivent dans le cache BuildKit ; une image étiquetée restée dans le magasin vient d'un téléchargement manuel et n'était jamais retirée (environ 3,9 Go sur le VPS).
- **Le corps d'une release GitHub reprend la section de sa version dans le changelog** — `release.yml` ne publiait que les instructions d'installation ; une version absente du changelog fait désormais échouer la publication.

## [8.0.1] - 2026-10-20

### Ajouté
- **Tactique : un réglage « Zones nommées »** — le plan affiche ou masque les zones nommées de la carte ; le bouton est centré, sur le même gabarit que les pilules.

### Supprimé
- **L'outil de développement `cmd/prestige-seed`** — exclu de toute compilation (`//go:build ignore`), cité par aucun document, script ni cible du Makefile, il écrivait des données Prestige de test par des `ON CONFLICT` qui échouaient sur une base joueur sans clé, après avoir déjà écrit une première moitié des données. Il est retiré, avec ses entrées de listes d'exceptions.

### Corrigé
- **L'Accueil charge une fenêtre de tuiles de matchs, plus tout l'historique** — la page envoyait tous les matchs du joueur d'un coup (1 182 à 7 242 tuiles, 3 à 18 Mo) et le carrousel les montait tous, ce qui figeait les téléphones ; elle envoie désormais 30 tuiles et demande les suivantes quand le carrousel approche de sa fin (curseur sur l'instant canonique puis l'identifiant du match), les favoris ont leur propre requête, et précédent / suivant sur un match ouvert depuis l'Accueil vient de l'API des voisins sur tout l'historique, avec le vrai total. Mesuré sur une copie de la prod : réponse de 94 à 101 Ko, 0,14 à 0,39 s côté serveur.
- **Rejeu : plus de « Aucun rejeu » sur un match qui en a un** — la construction d'une version du cliché de lecture passe en tâche de fond avec sa propre échéance, et le contrôle de participation revérifie un refus du cliché sur la base vivante : construite dans la requête, elle faisait échouer toutes les requêtes de la page en 503 (vue de match à 9-22 s).
- **La page de rejeu s'affiche d'un bloc, et plus vite** — carte, joueurs, fiches et frise apparaissent ensemble une fois le match connu, au lieu d'une carte seule pendant plusieurs secondes ; la page lit un contexte de match allégé (nouvelle route `GET /api/v1/players/{slug}/matches/{id}/replay/context`, environ 90 ms en local contre 1,3 à 1,5 s pour la vue de match complète).
- **Citations : la progression montrée sur un match est celle de ce match** — sur une tuile et dans la vue match, le cumul d'une citation est la somme des matchs joués jusqu'à ce match, et non plus le total du jour ; une citation n'apparaît maîtrisée que sur le match qui franchit son dernier palier.
- **Les modes à manches affichent toujours les manches remportées** — sur les modes décidés aux manches, le score montre les manches de chaque équipe quel que soit le résultat, égalité comprise ; les points restent au second plan (ADR 0032 amendé).
- **`/en/` et `/fr/` ne mènent plus à la page introuvable** — l'accueil vit désormais sous le segment de langue optionnel.
- **La création d'un profil joueur remarche en production** — `db_profiles.json` est monté en fichier dans le conteneur, où `rename(2)` répond `EBUSY` : toute création de profil (onboarding par l'admin, inscription Xbox d'un nouveau joueur) échouait en `device or resource busy`. Le magasin des profils écrit désormais par `atomicfile.WriteFile`, atomique quand c'est possible et en place sinon, comme `app_settings.json`.
- **Un joueur peut de nouveau retirer son accord de mise en commun du jeton** — la carte du consentement ne vivait que dans les réglages de synchronisation, passés dans l'Admin depuis longtemps : un joueur non admin répondait une fois à la bannière et ne pouvait plus changer d'avis, alors que la politique de confidentialité et les conditions d'utilisation le promettent. La carte est désormais dans Réglages, onglet Compte, pour tout compte relié à Xbox ; les deux pages légales y renvoient (mises à jour le 20 octobre 2026).
- **Rejeu : le son de ramassage d'arme est 20 % plus discret**, et la fiche du joueur n'affiche plus de texte « dégainée ? » quand le sélecteur d'arme a une lacune : un tiret s'affiche, le libellé passe dans l'infobulle.
- **Accueil : la barre des frags assistés revient sur les tuiles de match** — depuis la v8.0.0, sa lecture dépassait son délai (10 s) à chaque chargement de l'Accueil : l'une de ses deux lectures du journal des morts n'était pas limitée aux matchs des tuiles et parcourait tout le journal, grossi par la recuisson. Les deux lectures sont désormais bornées aux matchs demandés (ADR 0036 I2, avec un test garde-fou).
- **Une base restaurée depuis une sauvegarde revient entière** — `cmd/restore` et `cmd/restore_one_player` recréaient chaque table depuis son fichier Parquet par `CREATE TABLE AS`, qui garde les lignes mais perd clés primaires, contraintes UNIQUE, défauts, séquences, index et vues : sur une base restaurée, toute écriture qui s'appuie sur une clé (`ON CONFLICT`, `INSERT OR IGNORE`) échouait, synchronisation des matchs comprise. Les sauvegardes enregistrent désormais aussi le schéma de la base, au même instant que les lignes ; restaurer une telle sauvegarde le rejoue, la base revient donc dans l'état de son époque sans rien écarter, et le démarrage suivant applique les migrations qui lui manquent. Une sauvegarde prise avant cette version ne porte pas de schéma : elle se restaure comme avant, tables et lignes seulement, sans clés, défauts, séquences ni vues, et rien ne les recrée ensuite — faites une sauvegarde juste après la mise à jour.
- **Une table qui a perdu ses clés les retrouve au démarrage** — `CREATE TABLE IF NOT EXISTS` n'ajoute jamais de clé à une table existante : une table recopiée sans ses contraintes (ancienne restauration, repli d'un outil de réparation) en restait privée pour toujours. En fin de chaque cycle de migrations, une table sans aucune clé dont le schéma canonique en déclare (celui que le même jeu de migrations construit sur une base vide) est reconstruite avec elles, ses lignes conservées ; les doublons d'une clé sont écartés de façon déterministe (la plus récente d'abord) et journalisés. Les tables append-only (avec une vue `_latest`), celles dont une ligne a une colonne de clé primaire NULL (aucune ligne n'est jamais supprimée au démarrage) et celles de plus de 5 millions de lignes ne sont pas reconstruites : elles sont journalisées pour décision. Sur les bases locales, cela rend leurs clés à 13 tables d'une base joueur (registre des migrations compris) et à la table `challenge_template` de la metadata (que le seed Prestige écrit en `ON CONFLICT`).
- **Le garde-rail anti-ART couvre désormais les migrations pour les tables protégées** — `no_art_patterns_test.go` écarte tout fichier de migration (une étape ne tourne qu'une fois, au démarrage) : un `ON CONFLICT … DO UPDATE` sur `playlists_catalog` (table protégée : une telle écriture invalide le handle de la metadata) dans le seed des playlists classées passait inaperçu. Un nouveau garde-rail, au niveau de l'ordre SQL, interdit `ON CONFLICT … DO UPDATE` et `INSERT OR REPLACE` sur les tables protégées jusque dans les migrations (les autres tables y restent permises) ; le seed écrit désormais en lecture puis écriture, par l'implémentation unique de ce motif, déplacée dans `pkg/duckdbkeys` pour que les migrations de titre puissent l'appeler.

### Ops
- **Go 1.26.10** — correctif de la bibliothèque standard pour `crypto/x509` (GO-2026-6809, atteinte selon `govulncheck`) ; `go.mod` et l'image de construction passent ensemble.
- **L'Accueil et la vue match chronomètrent chacune de leurs étapes** — sur une requête lente, la ligne `http_timings` du journal liste la durée de chaque étape de l'Accueil (`home_*`, les enrichissements par tuile une fois par liste) et de chaque chargeur de la vue match (`mv_<source>`), pour mesurer en production où passe leur temps (ADR 0036 I6).
- **Le déploiement ne peut plus échouer sur le contrôle de version servie** — après `/health`, `deploy.sh` vérifie que le conteneur sert la version déployée ; ce contrôle est un simple avertissement, mais son enchaînement `docker inspect | sed | head` tournait sous `set -euo pipefail` et pouvait arrêter le script en exit 1 (constaté une fois au déploiement de la v8.0.0, qui a alors sauté la régénération de la démo et le déploiement de l'ouvrier). L'enchaînement se termine désormais par `|| true`.
- **La variable `LEVELUP_REPLAY_PUBLIC` disparaît** — le rejeu est servi comme les autres routes joueur depuis la 8.0.0 ; le garde « local seulement » qu'elle levait et ses tests sont retirés. Les contrôles de propriété du joueur et de participation au match sont inchangés ; la démo ne sert toujours que ses matchs figés. La variable peut être retirée du `.env.local` de production (elle est ignorée).
- **La CLI du conteneur durci se lance en `appuser`** — `docker compose exec -T -u appuser levelup levelup …` : en root, la commande n'a plus les capacités pour écrire les fichiers de l'application (`permission denied` sur `data/auth/watcher_tokens/`). Référence des commandes et runbook de déploiement mis à jour.
- **Protocole ouvrier réservé à csstat dans la configuration nginx versionnée** — `location /api/v1/internal/` porte `allow <csstat>; deny all;`, comme appliqué en production le jour de la release v8.0.0.
- **Résumés par match du journal des morts, et la commande qui les rattrape** — chaque passe de `match_kill_events` écrit désormais, dans sa propre transaction, une tête (`match_kill_heads`), les frags par tueur, victime et source d'arme (`match_kill_pairs`) et les appuis par paire (`match_assist_pairs`) : la brique des pages qui cesseront de recompter le journal à chaque chargement (ADR 0039 ; aucune page ne les lit encore). `levelup backfill-match-summaries --title <slug> [--dry-run] [--batch N]` (serveur arrêté) les écrit pour les passes qui n'en ont pas ou dont la tête date d'une ancienne révision de la règle, sans décoder aucun film ; elle est reprenable et se termine sur une jauge. Le contrôle de santé des données publie la même jauge (`levelup.kill_summaries_pending` dans `/debug/vars`, un WARN par titre quand elle n'est pas nulle), hors de son total d'avertissements.
- **Les passes de décodage supersédées sont compactées automatiquement la nuit** — chaque recuisson ajoute une passe entière aux tables du film et toute lecture les parcourt toutes : les bases de production n'avaient jamais été compactées (26,6 M lignes pour 3,7 M servies ; le compactage seul rend la plupart des pages 2 à 10 fois plus rapides). Le contrôle de santé des données mesure désormais, par titre et par table, le rapport lignes brutes / lignes gardées (fichier `data/global/admin_state/passes_par_match.txt`, expvar `levelup.compaction.*`, avertissement au-delà de 1,5) ; un timer systemd lance chaque nuit à 03:30 UTC `scripts/compact-passes-nuit.sh`, qui ne fait rien sous le seuil et sinon arrête le serveur environ une minute et demie, lance `levelup compact-passes` (sauvegarde fichier d'abord), le redémarre et attend `/health`. Les unités sont à installer une fois sur le VPS (`scripts/systemd/README.md`) ; `compact-passes` reste l'outil manuel (ADR 0026, amendement).

## [8.0.0] - 2026-10-20

> La version du film Theater. 6 182 commits et 980 fusions depuis `v7.3.0` (tag `a2719a68c`, 2026-08-04), 11 555 fichiers touchés — de loin la plus grosse version du projet. Halo écrit un film de chaque match et l'application ne l'avait jamais ouvert ; elle le décode désormais de bout en bout et en tire un **rejeu 2D vu du dessus**, un **onglet Tactique**, et une série de mesures qu'aucun champ d'API ne porte : l'arme de chaque frag, la portée des engagements, le niveau des armes de socle, les prises nettes de drapeau, les statistiques d'Assaut, l'appui entre coéquipiers, et l'équipement lu comme utilisé / gardé / lâché. Tout ce qui vient du film est gardé par des capabilities fines `film.*` et n'existe que sur Halo Infinite. Sept ADR ont été écrits en chemin : **0032** (modes à manches), **0033** (population des sessions d'escouade), **0034** (décodeur de film — cinq couches, une porte unique aux octets, amendé à chaque jalon jusqu'aux faits de film persistés), **0035** (annuaire des joueurs — le xuid comme clé d'identité unique), **0036** (lectures de page par périmètre — une lecture de page paie pour son périmètre, pas pour l'historique du joueur, et elle paie une fois), **0037** (représentation intermédiaire du film — la marche de production devient la lecture unique de la grammaire), **0038** (la mise en commun des jetons est un choix, joueur par joueur). **Des actions post-déploiement sont requises — voir *Ops*.**

### Ajouté

**Le décodeur de film et l'artefact de rejeu**

- **Une grammaire ECS versionnée du film Theater** — la table des records du film est devenue une table versionnée de 1 081 lignes tenue par trois garde-rails, au lieu de constantes éparpillées dans les lecteurs. Le décodeur lit les bits en un seul endroit (`internal/games/halo_infinite/film/`, déplacé sous le paquet par titre selon l'ADR 0012, déplacement pur de 981 renommages), et tout l'aval lit des faits, jamais des octets. L'ADR 0034 fige les cinq couches — `source` → `profile` → `grammar` → `facts` → `replay` — et la règle selon laquelle un **build inconnu est une erreur typée et le film est mis de côté**, jamais décodé au jugé.
- **La clé de déchiffrage est le build, pas la version majeure** — mesuré sur tous les calques : `HI_1_x_0`, lu dans `chunk_00`, est ce qui décide de la lecture d'un film. Une fixture de contrat par build (8 fixtures, 2,01 Mio, un seul jeu vivant par schéma) et un corpus d'équivalence par build (20 films) figent la sortie du décodeur en CI.
- **`ReplayDocument`, schéma 54 (100 à la sortie, voir plus bas)** — l'artefact de rejeu porte toute la trajectoire du match : positions, vies, inventaires, boucliers, épisodes de camouflage et de surbouclier, lignes de grappin, élévation de visée, tirs et frags, vols de grenade, véhicules et leur état inerte, poses d'équipement, ramassages et consommations, armes au sol avec leurs munitions exactes, socles d'armes et de bonus, les objectifs vivants (portages de drapeau, crâne, propriété de colline, bastions, bombe d'Assaut, couronne du VIP), l'état des zones, les scores par manche et la courbe de score. Le document **servi** est une projection pure du document **stocké** (`internal/domain/replaydoc`, 99 types, ratchet archlint) : un artefact sur disque et le contrat public peuvent bouger séparément.
- **Huit capabilities fines** — `film.kill_source`, `film.weapon_shots`, `film.kill_positions`, `film.usage_summary`, `film.bomb_stats`, `film.flag_grabs_net`, `film.weapon_tiers` et `film.replay_artifact`, plus la clé de titre `replay` qui garde la page elle-même. Un titre qui n'en déclare pas une reçoit une réponse partielle propre ou un vrai 503 — jamais les données d'un autre titre, jamais de panique, jamais d'onglet mort (`registry_pages_film.go`, `replay_capability_gate_test.go`).
- **Une chaîne de cuisson bornée** — un film = un processus enfant (`filmproc`, plafond mémoire souple, sentinelle +25 % et verrou solo), une file de construction durable, une étape post-synchronisation, un job d'administration `replay_build`, une purge récurrente, une CLI `backfill-replay` avec `--repair-impoverished`, et une notification Discord groupée quand les rejeux sont prêts. Le déploiement d'un ouvrier distant vers le VPS de calcul existe (job `deploy-worker`, `main` seulement) mais **rien n'est activé**.
- **Le référentiel des cartes** — 109 fonds de carte rendus depuis les fichiers du jeu et convertis en WebP sans perte (−37,2 %), lus quel que soit le format ; un catalogue de socles d'armes de **1 549 emplacements sur 76 cartes**, mesurés au centimètre dans le `.mvar` ; un catalogue d'objectifs couvrant **128 cartes** (régénéré en entier, 73/73 cartes réseau, collines 133 → 273, Total Control et Firefight compris) ; les repères officiels, avec les zones Forge nommées à 100 %.
- **177 sons du jeu** branchés sur le rejeu — armes, grenades, corps à corps, équipements, objectifs, annonceur et fanfare de fin — égalisés à −16 LUFS / −1 dBTP, coupés par défaut et filtrables par catégorie. Les banques de sons se nomment par hachage (les tags `hsc*` sont du Lua en clair), ce qui a débloqué les banques d'objectifs, de bobines et d'équipements.
- **Schéma de rejeu 54 → 100, une montée par changement publié** — 55 `coverage.tracks` (une vie refusée à la publication est comptée au lieu de disparaître) ; 56 le registre d'identité prend la table des 32 emplacements de joueurs du film (`chunk_00`) comme lien direct, et une vie d'un seul échantillon est publiée ; 57 l'équipe de chaque joueur est lue dans le film (`Track.Team`, `roster[].team`) au lieu d'être jointe depuis la base ; 58 `coverage.fallbacks` nomme et compte chaque repli déclenché pendant une cuisson ; 59 l'origine d'une pose d'équipement est lue (`deployed` = ce qu'un événement de type 103 désigne, `dropped` = ce qui quitte son porteur, le reste demeure `unknown`) ; 60 une vie finit à une mort écrite (un trou de réplication devient une lacune comptée), une vie de véhicule finit à son état inerte écrit (`vehicles[].end`), le Wraith, le Scorpion et la tourelle automatique bannie sont nommés, et le désignateur de manche est publié tel qu'écrit ; 61 `coverage.decoder` porte les révisions de couche sous lesquelles l'artefact a été cuit ; 62 `layers` (une révision par calque) et `coverage.deathsPaths` ; 63 la jauge de retour du drapeau (`flagCarries[].spans[].returnProgress`) et les cycles de réapparition des véhicules par emplacement (`vehicleCycles`) ; 64 le camp qui pousse une capture (`zoneStates[].gaugeRamps[].capturingTeam`) ; 65 `stances[]` (accroupi, glissade, action de mobilité) ; 66 le sprint lu dans le film, et `jumpDerived`, calculé sur la vitesse verticale et nommé comme tel ; 67 `rides[].src` = `film` ou `proximity`, avec `coverage.vehicles.ridesRead` / `ridesProximity` ; 68 `mobility` renommé `clamber` après un verdict Theater de 9 sur 9 ; 69 à 76 les vagues de retours du rejeu (pièces montées des véhicules, armes à l'instant, une révision de faits par consommateur, identité par vie, replis nommés et comptés, déterminisme) ; 77 un champ mort sort de la forme ; 78 deux vies de bots anonymes nommées ; 79 la base et le camp de chaque drapeau lus dans le film ; 80 et 81 chaque entrée du roster prend l'équipe que le film écrit, et une équipe a exactement ses places ; 82, 84 et 86 une zone tenue dès le coup d'envoi est publiée tenue, son canal de propriété, son pousseur et sa colline désignés par le nom de la jauge ; 87 à 89 la vue A lue au-delà des messages de frag, les mains nues valent « rien en main », les positions et les objets du monde lus d'abord par la marche des trames ; 90 et 91 un socle d'arme hors de la carte relevé là où ses armes sont prises, une seule prise de socle par réapparition de l'arme ; 92 la colline à sa vraie place et sa capture visible ; 93 l'état complet du bipède lu aux images-clés ; 94 les poussées du répulseur lues ; 95 l'équipement porté lu et la faille posée à sa pose ; 96 les objets que l'équipement porté engendre, et leur fin ; 97 les images-clés lues comme une table d'entrées (ADR 0037) ; 98 l'intégration groupée des lots film du 15 octobre ; 99 les vies sans identité nommées par trois règles générales ; 100 une bande de véhicules vide sur des images-clés lues est un zéro mesuré, pas « non mesuré » (faits de film persistés en révision 17). Les raisons de chaque montée sont écrites dans `film/replay/document_chronicle.go`.
- **Le décodeur en cinq couches tenues par le compilateur, avec des faits de film persistés (ADR 0034, amendé aux jalons M2, M3 et M4)** — `source`, `profile`, `grammar` et `facts` vivent sous `film/internal/` derrière la façade `film/decfilm` (186 symboles, ratchet de surface `archlint/film_facade_surface_test.go`), `film/replay` est la couche de publication ; une porte unique aux octets (`film.Source`) ; plus aucune variable de paquet n'est écrite, si bien que deux films de builds différents se décodent en parallèle sous `-race` ; une révision par couche, chaînée par les valeurs et inscrite dans l'artefact. Le profil est une donnée (`film_profiles.json`, avec les empreintes de registre ; procédure dans `docs/RUNBOOK_FILM_PROFILES.md`), et un film à clé inconnue est mis de côté, compté et journalisé. Les faits d'un film sont persistés (`data/cache/film_facts/{slug}/<short8>.filmfacts.bin`, cinq sections, un en-tête de 110 octets portant les quatre révisions) et la publication rejoue depuis eux quand ils sont frais — identique à l'octet à un décodage sur 10 films, 95 à 442 fois plus rapide ; « à recuire » devient un verdict à trois sorties (à jour / republier / redécoder), et la page d'administration dit ce que les faits occupent.
- **La grammaire de trame lue plus loin (série 5, après le chantier)** — chaque rang de vue est décodé sous la grammaire de sa propre classe (trois classes de vue : les faux `DEL` du pied de trame ne délient plus d'entités vivantes), le rang de vue se lit dans les deux bits de tête d'un identifiant d'image-clé, le lecteur d'image-clé est lu en entier, le bloc de type 1 est la table de datums du chunk, le paquet de type 8 est la liste des joueurs (même corps que la table de `chunk_00`, factorisé), le contrôle de corruption par composant est lu dans le film, et une table anticipée des archétypes est un repli nommé et compté. Sur le film témoin le plus dense (`bfecd02b`), les paquets fermés passent de 888 à 3 919 et les intervalles d'état de mouvement de 616 à 841. Mesuré et écrit plutôt que caché (lot 5.25) : le calque des états de mouvement perd encore 35,4 % des ticks de bipède de joueur sur ce film. Révisions `grammar-2026-09-22.12` et `killsource-2026-09-22.2`.
- **Les états du joueur et des véhicules lus à l'instant** — accroupi, glissade, escalade et sprint sont lus dans le film, par vie et à la milliseconde (le saut n'a pas de champ répliqué : il reste dérivé et le dit) ; le siège d'un occupant de véhicule est lu (`i10 object-parent-state`), la proximité n'est plus qu'un repli qui cède à la lecture ; le cap d'un véhicule est lu dans le film (la vélocité est le repli), un tir de tourelle prend la visée de son tireur, apparié par emplacement ; le camp qui pousse une zone est lu sur un second canal `ti=13`, la déduction survit en repli nommé ; la jauge de retour du drapeau est `ti=13 i1` tag 3.
- **`levelup backfill-killsource` — parallèle, observable, reprenable** — `--workers N` (3 par défaut, 9 au plus face à un pic mesuré de 422 Mio par film ; ×2,7 avec des lignes écrites identiques), un fichier d'état réécrit après chaque film sous `data/global/admin_state/backfill_killsource_<slug>.json` et lu par `--status` sans ouvrir aucune base, une reprise décidée par `decoder_rev` en base, `Ctrl-C` cesse de distribuer, laisse finir les films en vol et sort avec le code 130. La passe de crédit n'est plus quadratique (la vue d'identité est lue une fois par passe, progression tous les 500 matchs). Documenté dans `docs/FR/COMMANDS.md`.
- **Les gates du décodeur** — `replay-corpus-gate` passe à 19 témoins (dont deux à zones) et nomme les changements à part des gains et des pertes ; `replay-equiv` nomme toutes les étapes divergentes et gagne un mode à deux passes (`-deux-passes`) qui prouve qu'un rejeu depuis les faits égale un décodage, sans pouvoir re-figer une référence ; les instruments de recherche lourds passent sous le tag de build `research` (passe unitaire de `filmdec` 89,9 s → 15,0 s), avec `go vet -tags=research` en CI.

**Pages et blocs**

- **La page de rejeu 2D** (`features/match-replay`) — toile avec zoom (paliers, molette, clavier, croix directionnelle) et glissement sans surcoût mémoire, barre de lecture à quatre pistes (Toi / Alliés / Dominance / Médias), pastilles de manche et message inter-manche, bandeau de score portant la cible de victoire, 25 calques composés en donnée, fiches joueur pilotées par la vie en cours de chaque emplacement, fil des éliminations calé sur le curseur avec médailles, icônes d'armes, assistances et parts de dégâts, tiroir de réglages, capture PNG, et un **export vidéo hors temps réel** (encodeur WebCodecs, surimpressions repeintes dans la toile, piste sonore mixée hors du temps réel, muxage MP4 par `mediabunny`).
- **L'onglet Tactique** (`features/tactical`, 5e onglet d'Ascension, gardé par la capability `replay`) — un écran unique en cockpit. À gauche, les cartes jouées avec leur bilan, une recherche et un plancher d'échantillon (la carte la plus jouée s'ouvre d'office) ; au centre, le plan de la carte répondant à sept lectures — morts, frags, solde frags − morts, victoires − défaites, temps de présence, trajets après réapparition, morts seul (rayon lu par match dans le référentiel des variantes) — avec un pas de grille adaptatif, une échelle verticale, ses réglages (lecture, joueurs, réapparition) en pilules et ce qui qualifie la lecture dans l'aide (i) ; à droite, la zone sélectionnée, nommée d'après les appellations du jeu, avec ses mini-tuiles de rejeu (fait, arme ou source du dégât, placement seul / près, date, résultat et score) qui **ouvrent le rejeu à l'instant exact**. La zone la plus chaude est présélectionnée. La fiche du match relie son bloc « Occupation du terrain » à l'onglet, sur la carte du match. Les quatre tuiles de KPI et la carte de coordination d'équipe de la première version ont été retirées avant la sortie, avec les champs d'échange, de coordination et de taux d'isolement qu'elles lisaient.
- **Onglet Tactique : tueurs, victimes et coéquipiers à l'instant de la mort** — un clic sur une zone dessine les tueurs et les victimes de ses morts et de ses frags avec leurs traits ; une tuile de rejeu se sélectionne et ouvre la mort sur le plan ; le lien de rejeu s'ouvre désormais 5 s avant et affiche l'instant sur l'horloge du rejeu (il était converti depuis la mauvaise origine). Pour les morts d'une zone, les coéquipiers de la victime à l'instant de la mort : le bilan de zone (quatre statuts dans le rayon du radar, distance médiane au coéquipier le plus proche, direction des tueurs en rose à traits fins), l'instantané (qui était où, avec les distances à la mort et au tueur) et la séquence (−4 à +3 s, une étape par seconde, traînes), cette dernière derrière le même interrupteur que le rejeu. La colonne de droite devient un en-tête de zone compact, une liste de tuiles qui défile et, en bas, un bloc séparé de hauteur fixe qui porte le bilan de la zone ou, une tuile choisie, le détail de la mort. Aucun chiffre d'échange (« tueur abattu », « abattu en retour ») n'est affiché : décision du 2026-10-15. Nouvelle table `match_death_mates` (append-only, vue `_latest`), remplie par `backfill-killsource` (voir Ops).
- **La portée des engagements** (`features/synthesis`, capability `weapon_range`) — portée basse (p10) / médiane / haute (p90) par arme plus le dénivelé signé, construits sur un proxy d'entame d'engagement validé (écart médian 1,24 m).
- **Le niveau des armes** — les prises de socle ventilées en armes de base / de terrain / de puissance, socles de bonus et emplacement non identifié. La nature d'un emplacement vient de la **carte**, jamais du nom de l'arme (mesure du 2026-09-14 : juger au nom produirait 10 % de faux niveaux). `BaseShareMin = 0,05` dans `internal/analysis/weapontier` (Go), seul lieu de résolution des niveaux depuis que la fiche du match lit ses prises dans l'Emprise du match. Stocké en table append-only par passe de décodage, avec une passe de rattrapage.
- **Les prises nettes de drapeau** (capability `film.flag_grabs_net`) — jonglage replié sur une fenêtre de 1,5 s mesurée sur 13 films de Capture du drapeau ; table append-only par passe, rôle « prendre », publiées sur Escouade et Sessions.
- **Les statistiques d'Assaut** — poses et désamorçages de bombe, porteurs tués et deux mesures de plus, calculées à la cuisson, persistées à la synchronisation et affichées dans la fiche de match ; `bomb_carriers_killed` passe de NULL à mesuré.
- **L'équipement utilisé / gardé / gâché** — les trois issues par famille, avec les charges, lues dans la carte « Usage d'équipements » de l'onglet « Usages » des Séries temporelles et de la page Sessions (servi / gardé / lâché, pour le joueur et le reste de l'équipe).
- **« Les formes retenues »** (bloc Go `formes_retenues`) — la feuille d'objectif de chaque match, les deux camps, lue par les cartes d'objectif de l'Escouade (Contributions) et des Séries temporelles (onglet « Usages »).
- **Les frags hors arme à feu** — répulseur, explosion, chute et sortie de carte ont leur source, leurs agrégats et leurs lignes dans la fiche de match ; le fil dit **de quoi** on est mort quand personne n'a tué.
- **« Où ça se joue »** — les positions des frags et des morts sur la fiche de match, sous forme de plan quand la carte n'a pas d'image figée.
- **Un pied de page projet** — source, licence, retours, soutien (Sponsors et PayPal) et mention de non-affiliation, tous issus d'une source de liens unique ; plus une page de confidentialité bilingue.
- **Coordination : l'Appui** (`internal/analysis/coordination`) — un appui est une assistance entre coéquipiers. Sur l'Escouade, la carte « Appui » de la section « Appui et portée » (onglet Synergies) ; sur les Sessions, l'Appui reçu (des deux côtés du tiroir de comparaison, face au repère habituel) et sur les Séries temporelles (par soirée, en écart au repère). La riposte (une mort reprise sur son tueur dans les 5 secondes) a quitté toutes les pages et le contrat (voir « Modifié »).
- **La portée face au lobby** — la portée de frag de tous les joueurs du lobby, par match (`WeaponRangeFilters.AllPlayers`, borné par `MatchIDs`), pour qu'une médiane de joueur se lise face à celle du lobby plutôt que face à la playlist ; des cartes « Rôles de portée » sur l'Escouade et les Séries temporelles, et un repère de portée de période sur les Sessions avec la session en surbrillance. Les lectures de hauteur (« Rôles de hauteur », « Hauteur d'engagement ») ont quitté toutes les pages et le contrat (voir « Modifié »).
- **Les records de distance par arme** sur la Synthèse — le frag mesuré le plus lointain de chaque arme, les armes écartées nommées dans le (i).
- **Le profil d'armes du Face-à-face** — part des frags par classe d'arme, portée par rôle (P10 / médiane / P90, min / max en infobulle, plancher d'échantillon à 8) et les trois armes de tête avec leurs icônes ; Halo 5 lit ses mécaniques natives.
- **Explorateur** — le briefing montre l'arme favorite de la sélection (une ou deux armes ; le film sur Halo Infinite, les données natives sur Halo 5), un bloc « Portée des frags » du joueur repéré, les assistances échangées avec la cible dans les stats de rencontre, la part des assistances et la répartition des résultats en pistes horizontales, et la section « matchs joués ensemble » sur trois rangées.
- **Les assistances échangées par relation** — une colonne dans les tableaux Relations et la fiche du match, une carte papillon « Binôme » et une carte « Noyau dur » ; les rôles « Larbin / Patron » sur les graphes d'assistances de l'Escouade et de la fiche du match.
- **De nouveaux badges** — « Voleur » dans la matrice d'impact de l'Escouade (le plus de frags volés à un ami : assisté par cet ami, 10 % des dégâts ou moins, ami vivant à ±500 ms), et « Sabordage » / « Abnégation » sur les modes à objectif (l'équipe qui perd au score a dominé aux frags, et son miroir), avec leur couleur propre dans les quatre palettes.
- **La tuile de match de l'accueil** — la part des frags assistés par un coéquipier, par tranche (bornes 25 / 50 %).
- **L'intensité de l'Escouade** — deux courbes de référence, la vraie équipe alliée et le lobby (l'ancienne courbe « Équipe » était le lobby).
- **La fiche du match réorganisée** — un onglet « Armes et terrain » (frags et armes, distance par arme, puis l'équipement et le terrain du match — voir l'entrée de l'Emprise de la fiche du match plus bas), l'occupation du terrain agrandie de 20 % et zoomable.
- **Les Séries temporelles gagnent un onglet « Usages »** (la portée, puis l'Emprise solo — voir plus bas) ; la **balance des dégâts** cumulée arrive dans le Résumé des Séries temporelles ; Impact et Médailles rejoignent Contributions sur l'Escouade ; la page Sessions prend quatre sections (Bilan, Match par match, Frags et usages, Détail des matchs) et une comparaison côte à côte en rangées partagées, avec un espace réservé quand une section n'a pas d'équivalent.
- **Onglet « Emprise » de l'Escouade** (`features/squad/SquadEmprisePage`, remplace l'onglet « Usages » de l'Escouade ; `squad/usages` redirige vers `squad/emprise`, retrait cible 2027-01-01) — un bilan camp contre camp des ressources de la carte (bonus camouflage et surbouclier, armes spéciales des socles de puissance, armes de râtelier) : contrôle des ressources et son cours au fil de la session, répartition des prises dans l'escouade, match par match, frags obtenus avec les ressources, rendement face à l'adversaire, soirée après soirée. Conditionné à `film.usage_summary`, Halo Infinite seul. Cartes sorties de l'ancien onglet : « Répartition des frags » et « Outils de destruction » et les quatre cartes d'objectif vers Contributions, « Écart cumulé au FDA attendu » vers Dynamique ; les cartes squad mortes de `formes/` et le mode `squad` d'`EquipmentUsageSection` sont supprimés.
- **Bloc « Groupés ou isolés » de l'onglet Emprise** — « Placement et rendement de chaque vie » (un point par vie : distance médiane au coéquipier vivant le plus proche en portées de radar, frags de la vie, quatre quarts dont seul « isolé et coûteux » est teinté, un gros point par joueur) et « Part des vies par placement ». Mesuré **au sync** par le collecteur de kills (`match_life_placement`, append-only, lue par `match_life_placement_latest`, révision `PlacementRev` dans `decoder_rev` ; `IsolationDecoderRev` ne bouge pas) : grille de 100 ms sur chaque vie nommée du registre du film, instants écartés de la mesure quand le joueur porte l'objectif, que toute l'équipe est à terre, ou que le joueur ou un coéquipier n'est pas situé ; la portée du radar vient de `regulation.toml [radar_range_m]` et est stockée par ligne. Conditionné à `film.kill_positions`, Halo Infinite seul. Le nuage « Frags non ripostés » quitte l'onglet Synergies (la carte Riposte reste).
- **L'onglet « Usages » des Séries temporelles devient l'Emprise des matchs solo du périmètre** (`features/timeseries/usages/`, plan `PLAN_TIMESERIES_USAGES_EMPRISE_2026-10-05`) — les cartes de l'Emprise de l'Escouade appliquées aux matchs solo de la page, au vocabulaire « Mon camp » : contrôle des ressources et son cours sur la période (la date du premier match de chaque mois sous l'axe), carte par carte (les 12 cartes les plus jouées, puis « Autres cartes »), mes prises dans mon camp, frags obtenus avec les ressources et rendement face à l'adversaire, « Mes vies : près d'un coéquipier ou seul » (distance au coéquipier le plus proche au moment de la mort, rapportée à la portée du radar du match, lue dans `match_death_context_latest`, `match_lives_latest` et `match_kill_events_latest` ; les vies sans coéquipier situé ou sur une carte sans portée connue sont écartées et comptées), le rapport de force par famille de mode et « Ma part à l'objectif », et « Équipement pris, et ce que j'en ai fait » (servi / gardé / lâché pour moi et pour le reste de mon camp ; grappin et propulseur affichés non mesurés, avec mes lâchers). Go : `TimeseriesPageResponse.emprise` (`SoloEmpriseBlock` : le bloc de l'Escouade plus `maps` et `equipment`), `lives_near_teammate`, `player_emblem_url` ; la portée du radar par match est résolue une fois par `mappings.PorteesDuRadarParMatch`. Sans film (Halo 5), seuls les frags aux armes spéciales de la feuille de match restent.
- **La page Sessions lit l'Emprise de ses propres matchs** (`features/session-detail/`, plan `PLAN_SESSIONS_EMPRISE_2026-10-06`) — sous « Frags et usages », une carte par question, pour le seul joueur de la page (aucune barre par coéquipier, en escouade comme en solo) : répartition des frags et outils de destruction (une barre, les six outils les plus meurtriers en vue de comparaison ; Halo 5 garde sa précision par arme), puis « Ressources » (contrôle des ressources, cumul par match — bande de résultats et encoche de dominance tirées des lignes de match —, par match, contribution aux prises), « Rendement des ressources » (frags par ressource, rendement par ressource), « Isolement », l'objectif (rapport de force, part du joueur à l'objectif) et l'usage d'équipements. Textes factuels et sans personne (le joueur par son gamertag, « Équipe », « Adversaire », « Reste de l'équipe »). Dans le tiroir de comparaison, chaque carte a sa rangée des deux côtés, en vue compacte normalisée (parts dans les segments, comptes au survol, une barre par ressource ou par rôle), avec le marqueur existant quand une carte n'a pas d'équivalent. Go : `SessionPageResponse.{emprise, compare_emprise, lives_near_teammate, compare_lives_near_teammate, formes_retenues, compare_formes_retenues, player_emblem_url}`, `SessionCompareEntry.weapon_tools`, `SessionDetailMatchRow.{score_label, dominance_flag}` ; le résumé d'usage est lu une fois par session et partagé (ADR 0036). Retirés : l'ancien bloc d'usage de Sessions (`usage` / `compare_usage`, ses cartes, toute sa chaîne Go), la carte des frags de Sessions, et la carte Riposte avec sa part du contrat `coordination` (`riposte`, `fenetre_ms`).
- **La fiche du match lit l'Emprise de son match** (`features/match-view/`, plan `PLAN_MATCHVIEW_EMPRISE_2026-10-06`) — l'onglet « Armes et terrain » se reconstruit sur les cartes des pages sœurs : « Frags et armes » (anneau de la répartition des frags et outils de destruction côte à côte, distance par arme sans la mêlée), puis « Équipement et terrain » sous sa ligne de couverture (film décodé, joueurs présents à la fin) : contrôle des ressources par match (chaque ressource, puis chaque objet pris, armes de râtelier repliées, prises sur un emplacement non identifié comptées sous les pistes), prises par joueur (le joueur de la page, les profils suivis, puis le reste de l'équipe dans l'ordre du tableau ; bots et partis comptés sans fiche), usage d'équipements par joueur (une grille : servi / gardé sans servir / lâché, tractions de grappin), frags et rendement par ressource avec la raison de chaque ligne non mesurée, isolement par joueur (une ligne par coéquipier, dans l'ordre des fiches), puis les positions du film. Textes factuels et sans personne, tenus par la même garde que ceux des Séries temporelles et de Sessions, étendue à la fiche du match (textes, manifeste et littéraux de phrase). Go : `MatchViewResponse.{emprise, lives_near_teammate}`, `MatchCombatTab.weapon_tools`, `SquadEmpriseMatch.unclassified_pickups` ; les vies de toute l'équipe se lisent en une requête (ADR 0036). Retirés : la carte Riposte de la fiche du match et sa chaîne Go (`combat_tab.riposte`), la hauteur d'engagement sur la fiche du match (`combat_tab.elevation`, `LoadMatchElevation`), le tableau du contrôle des armes spéciales (et `model/weaponTier.ts` avec lui), la part de chaque équipe, le détail des frags par arme ; l'axe du graphe des assistances se lit « a assisté… ».
- **Halo 5 : Appui reçu disponible sur Sessions** — le joueur de la coordination vient désormais du câblage propre de la page, et non plus du résumé d'usage que Halo 5 ne publie pas ; la carte lit le journal des morts (`match.killfeed.per_kill`), sans parité faute d'effectif de camp.
- **`levelup backfill-killsource --match`** — restreint la passe hors ligne à des matchs nommés (identifiants séparés par des virgules, préfixes univoques de 8 caractères acceptés), `--force` et `--dry-run` se combinent avec elle ; refusée avec `--online` et `--credit-only`. Documentée dans `docs/FR/COMMANDS.md`.
- **Les véhicules dans l'onglet Emprise** — une ligne « Véhicules » dans les sept cartes de l'onglet : prises (une vie de véhicule qui passe à un camp : la première montée d'un joueur de ce camp, tout siège), temps à bord, part des frags de classe véhicule (les mêmes classes que la Répartition des frags), rendement en frags par minute à bord qui ne compte que les frags tombés pendant une montée publiée de leur tueur (la part appariée est affichée), grille match par match par famille de véhicule, pas de ligne de pertes (pastilles pleines). Dérivés du calque véhicules de l'artefact de rejeu (schéma >= 67 ; un artefact plus ancien est « véhicules non mesurés », jamais zéro) dans `match_vehicle_takes` (append-only, lue par `match_vehicle_takes_latest`), nouvelle famille du `Deriver`, capability fine `film.vehicle_usage` (Halo Infinite seul), commande `levelup backfill-vehicle-takes` (`--dry-run`, `--match`, `--force` après une recuisson). Le décodeur n'est pas touché.
- **Le rejeu** — les objectifs du mode portent leur étage comme les joueurs, avec une bascule « Objectifs du mode » et son aide ; la jauge de retour du drapeau (« Retour N % ») et le cycle de réapparition des véhicules montré sur la carte ; l'état de mouvement (accroupi, glissade, escalade, sprint, saut dérivé) sur la fiche du joueur ; les armes de véhicule ont leur style d'éclair et leur teinte, les véhicules sont dessinés 20 % plus grands avec des sprites redessinés, les marqueurs sont dimensionnés en espace écran (taille réelle quand l'échelle le permet, un minimum garanti sinon) ; le remplissage d'une capture prend la couleur du camp qui pousse ; l'export vidéo rend aux formats standard 1080p / 720p, avec le cadrage au choix quand la carte est zoomée.
- **Des amis par joueur et des invitations sans groupe** — la liste d'amis appartient à un joueur (points d'entrée `GET`/`PUT`, migration au démarrage), une page « Amis et groupes », une section d'invitation en administration et une page « Rejoindre » générique, avec un droit de provisionnement à usage unique épinglé à l'identité du porteur.
- **L'annuaire des joueurs (ADR 0035)** — le xuid comme clé d'identité unique entre profils, comptes, jetons et suivi en direct ; `GET /admin/identities` et une section « Identités » avec un interrupteur « Instance fermée » sur la page Gestion ; `Onboard` est le seul chemin qui crée un profil (ratchet) ; `levelup identity purge` retire une identité sans toucher la base partagée.
- **Un bouton de copie du code d'appareil Xbox**, confirmé au clic.
- **Des primitives d'interface partagées** — une famille de couleurs dédiée aux stats de combat (frags, morts, assistances, assistance donnée / reçue) dans les quatre palettes, des graphes sans cadre dans les cartes de section (plus de double cadre), un titre de section partagé (`DetailSection`) et un helper de titre à infobulle, et un état vide canonique (`EmptyStateNotice`) qui nomme sa cause sur les blocs d'usage, « les formes retenues » et toutes les cartes de graphe.

**Le délai du débrief et l'indicateur « Analyse en cours »**

- **Le délai du débrief, mesuré de bout en bout par match** — chaque étape du chemin d'un match (fin, détection par le watcher, stats écrites, morts lues, rejeu mis en file ou lancé en local, pris par l'ouvrier, rangé, dérivations, citations par joueur) est captée à l'instant où elle a lieu par un collecteur en mémoire borné, écrite par la boucle de vidage du monitoring dans `match_step_events` (append-only, sans index secondaire, rétention de 50 000 lignes) ; `analysis.DebriefDelay` met bout à bout les instants d'un match et le rapport est joint à `GET /admin/monitoring/build-queue`. Preuve sur deux vrais matchs 4v4 le 2026-10-19 : toutes les données disponibles 2 min 49 s après la fin en mode local et 2 min 45 s en mode ouvrier, pour un objectif de 5 min.
- **Le match frais passe devant l'historique** — trois priorités dans la file de l'ouvrier (inséré par le cycle 100, synchronisé récemment 50, rattrapage 0), posées par la sélection du post-sync ; un job redemandé plus haut est relevé (événement append-only, date de mise en file conservée), jamais abaissé, jamais retouché en cours. En construction locale, un cycle qui insère un match ne cuit plus de films de rattrapage à sa suite.
- **Citations du film recalculées à la livraison** — `internal/service/citationsrelance` (file bornée de 256, dédoublonnée, une goroutine, coupée en démo) recalcule les citations d'un match pour chaque participant suivi dès que ses dérivations sont écrites, seulement pour les joueurs qui ont déjà des citations et seulement si le film a été dérivé après elles ; elles attendaient jusqu'ici le cycle suivant du joueur.
- **« Analyse en cours » sur les tuiles de l'accueil et la vue match** — `analysis_pending` (sur `RecentMatchItem` et `MatchViewHeader`) est vrai quand le match est synchronisé depuis moins de 24 heures et que sa source des frags, ses citations ou son rejeu manquent encore ; `analysis_pending_parts` nomme lesquelles (`kill_source`, `citations`, `replay`) pour que chaque emplacement de la tuile regarde sa propre cause, et `analysis_state` dit `in_progress` (le verrou de décodage de la machine est tenu par le processus vivant de CE match) ou `queued`. Une seule copie de la règle (`analysis.AnalysisPendingParts`, `AnalysisStateOf`) ; Halo 5, qui n'a pas de film, ne le porte jamais.
- **Une seule zone de messages sur la vue match, et des états vides qui disent pourquoi** — un bloc dont le périmètre ne contient aucun match concerné s'affiche avec son intertitre et un constat (`ScopeEmptyState`, `ScopeEmptyCard`, `ScopeEmptySection`) sur l'Escouade, les Sessions, les Séries temporelles, la Synthèse et la vue match, où il disparaissait ; un bloc que le titre ne peut pas produire (capability absente) reste absent. Une lecture d'objectif en échec s'affiche avec son constat au lieu d'un espace vide (`objectiveGap`), et les sections tirées du film disent « Analyse du film en attente » plutôt que « en cours » tant que l'analyse n'a pas démarré.
- **Infobulles à la langue de l'application** — nombres écrits à la langue de l'application (`tipNumber`, `tipNumberAuto`, `tipNumberUpTo`), infobulles qui sortent du cadre du graphe mais jamais de la fenêtre (`placeTooltip`), une ligne par série qui a une valeur, avec un garde-rail contre l'interpolation brute `${p.value}`.

**Quatre citations lues dans le film**

- **« Tick Tick Boom », « Premier coup », « Jouets éducatifs », « Presque, ça ne compte pas »** — gagner des parties d'Assaut (`compute_wins_assault`, sur la variante seule) ; le premier frag d'un match (la règle « Premier sang » extraite en `analysis.FirstBlood`) ; trois prises de socle d'armes ou plus dans un même match d'Assassin (la colonne existante `pad_pickups`) ; tuer un adversaire sans bouclier et survivre à la seconde suivante (`shieldless_kills`, colonne nullable du résumé d'usage, révision `us7`, NULL = non mesuré). Le bouclier se lit à l'instant du frag : une vie sans mesure de bouclier est une vie au bouclier jamais touché (le film ne réplique que les changements), donc l'état est connu pour 96,2 % des frags. Les paliers de « Presque, ça ne compte pas » sont relevés à 50-500. Les prédicats de mode sont uniques (garde-rail `TestCitationsCustom_ModesParPredicat`), la référence compte 110 citations, et des visuels blancs sont livrés pour « Tick Tick Boom », « Premier coup » et « Presque, ça ne compte pas ». Un film dérivé après les citations déclenche leur recalcul (`citationsfilm.SelectMatchesFilmPlusRecent` : pas de jeton, la date de génération comparée à la dernière dérivation, un cycle de latence) ; après la recuisson locale, « Presque, ça ne compte pas » est mesurée sur 98 % des matchs joués depuis le 2025-09-01, les matchs antérieurs restent non mesurés.
- **Images des citations** — une image native ne s'écrase jamais : « Sécurisation du drapeau » sert l'image native Halo 5 « Défenseur du drapeau », une image remaniée vit sous `halo_infinite/` (le crâne de « Chasse au porteur »), et le logo du crâne remplace l'image de « Prise du crâne ».

**Mise en commun des jetons par consentement, conditions d'utilisation et licence**

- **La mise en commun des jetons est un choix, joueur par joueur (ADR 0038)** — un jeton d'actualisation n'entre dans le tourniquet public (`PolicyAnyPublic`) que sur un consentement enregistré dans son fichier de jetons (`UserTokens.PoolSharing`, préservé par `Upsert` comme le jeton d'actualisation) ; sans décision il ne sert que son propriétaire (`PolicyPinnedPlayer`). Le retrait s'applique à la requête suivante (`Pool.IsWithheld`, `Pool.SetShared`, indexés par xuid), la réciprocité est tenue (un joueur qui retient son jeton n'emprunte pas le pool : `PooledHaloClient.WithOwner`, suivi en direct Halo 5), et l'indisponibilité du jeton d'un propriétaire remonte en `pool.ErrNoHealthySlot` pour que la reprise de l'historique attende au lieu d'abandonner la passe. Le bootstrap expose `pool_sharing`, `PUT /me/pool-sharing` enregistre le choix, une bannière (deux boutons égaux, aucun présélectionné) et une carte dans Réglages > Synchronisation le proposent, et `levelup pool-sharing list|grandfather` enregistre l'accord des joueurs existants (`--players` ou `--all`, simulation d'abord). Un profil suivi sans compte connecté et sans jeton partagé n'est plus synchronisé (choix assumé, écrit dans les conditions).
- **Page des conditions d'utilisation (`/terms`) et texte de confidentialité corrigé** — bilingues ; « uniquement en votre nom » était faux depuis l'existence du pool.
- **Licence** — le code passe de MIT à la **GNU AGPL-3.0-only**, la documentation et les comptes rendus de rétro-ingénierie à la **CC BY 4.0** (`LICENSE-DOCS`), avec un `NOTICE` (conditions d'attribution et ce que la licence ne couvre pas), un `CITATION.cff` et un audit du contenu tiers ; les sorties de décompilation Ghidra sont retirées de l'arbre. Les versions publiées avant le 2026-10-16 restent sous MIT pour ceux qui les ont reçues.

**Rejeu, Tactique et démo**

- **L'équipement porté lu plus loin** — l'emplacement d'une faille est lu à sa pose, les utilisations restantes et les sons d'utilisation sont publiés, et les objets qu'un équipement porté engendre sont lus avec leur fin (le son de fin du champ de réparation est rebranché) ; les poussées du répulseur sont lues dans le film (schémas 94 à 96).
- **VIP** — les premiers VIP de chaque camp sont désignés pendant l'intro, avant le premier paquet de position : une période de port ouverte avant l'image 0 commence désormais à l'image 0 au lieu d'être comptée hors fenêtre (aucune forme ne change, pas de montée de schéma) ; la couronne de la carte est redessinée (bandeau, trois pointes, perles, 18 px, liseré à l'encre du fond, forme partagée avec le filigrane de la fiche joueur) et prend les couleurs du camp ; la médaille VIP « Watch the Throne » reçoit son nom et son image d'une ligne semée, sur base neuve comme sur base héritée.
- **Les armes de départ lâchées au sol sont masquées par défaut** — une arme `dropped` dont le modèle figure dans la dotation `birth` du document est masquée, une option (`replay-show-ground-weapons-starting`, éteinte par défaut, fille du calque des armes au sol) les réaffiche ; une arme `spawned` est toujours affichée.
- **Harvest et les repères des cartes Forge** — Harvest entre au catalogue de bornes et d'objectifs ; repères officiels pour **78 cartes de plus** (2 925 zones, 2 924 nommées), les 36 cartes Forge retirées de Waypoint restant sans.
- **Tactique : la zone sélectionnée peut s'écarter, chaque mort affiche son état** — le choix de l'utilisateur gagne une valeur « écartée » (`ZONE_ECARTEE`) : un re-clic sur la zone affichée (présélectionnée comprise), un clic loin de toute cellule servie, ou Échap quand aucune mort n'est choisie l'écarte, et elle ne revient qu'au changement de carte, de lecture, de joueurs ou de réapparition ; la route de séquence (`POST /tactical/{map}/sequence`) dit désormais pourquoi une séquence manque (`sequence_analysis_pending`, `sequence_film_not_analysed`, `sequence_film_clock_missing`, `sequence_map_unmeasured`, `sequence_no_death_position`) tandis que les refus gardent le 404 indiscernable `replay_not_available` (ADR 0029), chaque mort affiche un état et sa séquence se joue seule en mini-rejeu animé ; le plan suit la règle de hauteur de la toile du rejeu et la hauteur du cockpit se compte depuis le contenu sous la barre d'onglets Ascension.
- **Démo** — un rejeu pour chaque mode présent dans les films plus un **match 4v4 avec plusieurs types de véhicules montés** (la famille `vehicles`, rejeu figé `4898d586` sur Behemoth), tous cuits en local ; la démo extrait désormais les 14 tables dérivées du film, le score d'objectif, les synergies d'escouade et le modèle d'assistances, anonymisés et filtrés sur le corpus de la démo. Les rejeux ajoutés à la démo **survivent aux releases suivantes** (émission additive, magasin persistant `data/demo_films/` hors du `git clean`), et les films de la démo se cuisent en local à chaque montée du schéma de rejeu, jamais sur le VPS sauf en secours.
- **Options de `levelup backfill-replay`** — `--since` (date canonique du match, union avec `--demo`), `--match` (résolveur partagé, préfixes acceptés), `--demo` (rejeux figés des manifestes), `--purge-non-geres` (retire l'artefact, la marque `.derived.json` et les autres fichiers des matchs d'un mode non géré, `--dry-run` d'abord), et `levelup replay-parc-vies` (les vies sans identité, film par film).

### Modifié

- **Les manches décident du score (ADR 0032)** — une table mesurée (`config/titles/{slug}/mappings/regulation.toml`, `[rounds_decide]`) plus `analysis.ReadTeamScore` : sur ces modes le score en points peut donner l'avantage au camp qui a perdu, donc ce sont les manches gagnées et perdues qui s'affichent, le score en points de l'API étant conservé à côté. Halo a des manches et des prolongations, jamais de mi-temps.
- **Population d'escouade, un seul compte (ADR 0033)** — l'appartenance d'un match à la session d'une composition est indépendante de la présence à la fin : quitter un match n'est pas quitter la session. `composition_sessions[].match_count` devient la seule source d'un compte de session, `/filters/resolve` un repli de chargement seulement, avec deux ratchets.
- **La cadence est par match, pas par minute** — chaque valeur d'usage est un nombre par **match mesuré**. Décision utilisateur du 2026-09-13, appliquée sur Sessions, Escouade, Synthèse et Séries temporelles.
- **La fiche de match refondue** — un seul gabarit de carte pour la page, les trois tableaux difficiles à comparer deviennent des graphes, la courbe de score suit le mode, la distance par arme passe en sections, la répartition des frags passe à deux niveaux, le contrôle des armes spéciales est ventilé par niveau d'arme, et les équipements et armes qui n'ont rien changé se replient derrière les tournants.
- **Séries temporelles et Synthèse** — objectifs ramenés à ce que le mode offrait, portée migrée sur les Séries temporelles, carte de chaleur d'activité remise au format précédent avec un `visualMap` coloré et des cases vides invisibles, premier frag centré.
- **Les Séries temporelles élaguées autour de l'Emprise solo** — la carte « Riposte » quitte la Progression (« Appui reçu » reste, en demi-largeur) et « Hauteur d'engagement » quitte la section de portée ; le bloc « servi ou gâché » de période (`equipment_usage`) et le nuage d'élévation (`elevation`) quittent le code et le contrat, les cartes des « formes retenues » sont supprimées, et `formes_retenues` ne garde que ce que lisent les cartes d'objectif (12 schémas retirés du contrat, objectif inchangé octet pour octet sous un test golden).
- **Escouade › Synergies sans riposte ni hauteur** (plan `PLAN_ESCOUADE_SYNERGIES_TEXTES_2026-10-07`) — la section de coordination de l'onglet Synergies devient « Appui et portée » : « Appui », puis « Rôles de portée » seule. Les cartes de la riposte (morts ripostées, temps de riposte, frise et matrice « qui riposte pour qui ») et « Rôles de hauteur » quittent la page ; le bloc `echange`, `coordination.Echanges` / `Ripostes` et les champs de dénivelé du profil de portée quittent le code Go et le contrat (cinq schémas `SquadEchange*` retirés). Les textes de l'Escouade, les messages vides des Sessions et des Séries temporelles et le message « Match pas encore synchronisé » de la fiche du match sont réécrits sans pronom de personne ni impératif de la 2e personne, et la garde des textes lit désormais tout le jeu de l'Escouade et `squad.toml`.
- **Page Escouade** — assistances en barres empilées, joueur par carte avec axes partagés et légende unique, médailles en dernier, et « les formes retenues » portées intégralement.
- **`filmdec` et `replay` déplacés sous `internal/games/halo_infinite/film/`** (ADR 0012) — déplacement pur de 981 renommages ; `internal/analysis/` ne porte plus de décodage propre à Halo.
- **Légendes des graphes** — la palette d'ECharts s'était invitée dans 12 légendes ; jetons sémantiques uniquement, partout.
- **Les bornes du rejeu ignorent les échantillons aberrants** — un échantillon aberrant ne définit plus le cadre ; 7 artefacts recuits.
- **`X-Replay-Latest-Schema-Version`** exposé sous CORS, avec un badge d'administration qui dit si un artefact est à jour ou à recuire.
- **`expected_win_prob` retiré de l'interface** — la mesure n'est pas assez fiable pour être montrée.
- **Les mentions J'aime sont par spectateur**, avec un 401 imposé sur les 41 routes mutantes joueur.
- **ADR 0023 phase 5** — les replis d'authentification hérités ont disparu : `MultiUserTokenStore` est l'unique source d'un refresh token. Plus d'environnement `SPNKR_*`, plus de `sync_meta.oauth_refresh_token`, plus de store mono-utilisateur. Les allowlists des sentinelles sont des ratchets vides.
- **Dépendances** — js-yaml 4.3.1 (CVE-2026-59870, alerte haute), 20 montées mineures/correctives sur `apps/web`, kin-openapi 0.147.0, chi 5.3.2, x/crypto 0.55.0 ; la majeure de react-table et TypeScript 7 sont délibérément reportés, avec la raison écrite.
- **`GET /admin/monitoring/errors` supprimée** — soak soldé, 0 appel dans les journaux conservés depuis le 2026-06-13 et route orpheline d'interface.
- **Deux citations d'objectif désactivées, deux visuels corrigés** — `flag_steals` (décision utilisateur du 2026-09-10) et `returner_takedown` (décision utilisateur du 2026-09-19 : citation maison — nom et définition inventés le 2026-07-25, seule la colonne `flag_returners_killed` est native — jugée source de confusion et sans intérêt à suivre) partent avec `Enabled: false`, sans `image_path`, toujours listées pour l'inventaire et la parité EN, ignorées par le moteur ; 8 des 10 citations d'objectif de la v7.2.1 restent actives. Le PNG de `flag_captures` portait un damier de transparence cuit dans ses pixels (rendu sur un carré blanc) : fond retiré, alpha réel. `untouchable_carrier` pointait par erreur un visuel d'**arme** Halo 5 (`Éradicateur`) ; Halo 5 n'a aucune citation Oddball, elle sert donc une silhouette de crâne fournie par l'utilisateur, recadrée 100x100 avec une bordure noire de 2,5 px (`HI_citation_Crane_intouchable.png`). Les trois tests `*_Disabled` se replient en une table `TestDisabledCitations`.
- **La synchronisation par le pool pour tout profil suivi** — un profil suivi sans jeton propre est synchronisé par le pool de jetons ; les points d'extension propres au titre sont câblés dans toutes les CLI ; `--token-pool-size` plafonne le nombre d'emplacements sains, pas les sources tentées ; le rejeu d'historique est borné à une page avec un verdict de passe fidèle ; le point d'entrée du rang de carrière est traité comme public (le client du pool n'est plus épinglé) ; les migrations partagées tournent avant chaque synchronisation de CLI.
- **Rien ne tourne pour un compte sans profil suivi (ADR 0035)** — `domain.ProfileGate` sur le coordinateur de synchronisation, le démon du watcher et le SSO ; le verrou d'instance se décide en un seul point (`authz.InstanceLocked`), avec des défauts sûrs en mode appliqué.
- **Les noms de mode des `pair_name` inversés** — « Slayer:Arena », « CTF:Arena Neutral Flag » et leurs semblables donnent un mode, pas un conteneur (une seule liste des jetons de conteneur dans `analysis/modelabel`) ; seeds français « Assassin en duo » et « Assassin tactique ».
- **Les libellés** — les noms d'armes suivent la locale de la requête (fiche du match, précision par arme, armes marquantes, arme favorite de l'accueil) ; la carte des détournements de la Synthèse porte un seul libellé pour tous les titres (« Dépositaire » était le nom de la médaille Reclaimer) ; vocabulaire français : « hauteur d'engagement » au lieu de « dénivelé », « appui » pour une assistance entre coéquipiers, « usages » au lieu de « gestes », avec des garde-rails contre les anciens mots.
- **Le niveau des armes à l'affichage** — les socles de bonus (camouflage, surbouclier) sont des équipements et quittent les sections d'armes, « non identifié » n'a plus de ligne, et l'ordre d'affichage des niveaux est découplé du départage.
- **Une seule grille de carte de chaleur** — Synthèse, Relations, Explorateur et Escouade partagent un rendu de grille catégorielle unique, sans barre de dégradé.
- **La barre de filtres de l'Escouade hors du layout** — son état transitoire vit dans la barre, si bien qu'un clic ne rejoue plus l'animation des graphes (9 → 0 rendus du contenu de la page, garde-rail de frontière).
- **Le Face-à-face nettoyé** — le champ `filters` de `CompareRequest`, jamais rempli, est retiré, ainsi que le repli « échantillon croisé », qui servait des stats de coopération de campagne Halo 5 comme échantillon de matchmaking.
- **Les budgets de CI** — le job Coverage passe de 45 à 60 minutes (annulé à 45 deux fois de suite sur `feat/v75`, 35 à 41 minutes quand il passe, critère de retour écrit dans le workflow) ; le job unitaire du décodeur reçoit 300 s sur le runner Windows.
- **Performance des chargements** — mesurée sur le serveur de développement local, même protocole le matin et le soir du 2026-09-23 (un joueur, 1 160 matchs, DuckDB aux défauts de la prod, 2 threads / 512 Mo) : Escouade, premier passage 194 s, dont 4 réponses coupées en 502 puis rejouées → 2,6 s ; Escouade, rechargement / clic du rail 26,3 s / 8,2 s à vide + 26,8 s → 1,6 s / 0,24 s ; Synthèse 6,2 s → 2,4 s ; Sessions / Séries temporelles 6,1 s / 9,5 s → 0,7 s / 0,9 s ; Carrière, rencontres et rivaux 10,7 s et 10,1 s → 1,6 à 4,5 s et 2,1 à 6,5 s (trois passages) ; Accueil 4,2 s + 2,6 s → 2,1 s ; `/filters/resolve`, correspondances de champs et `/bootstrap` 0,2 à 0,6 s, deux à trois fois par page → 1 à 8 ms après le premier appel ; l'étape LUSR post-sync 1 243 bascules lecture / écriture en 75 s → 11 par cycle. Les gamertags viennent de l'annuaire propre à la lecture au lieu de la vue des noms `v_gamertag_lookup`, calculée sur tout l'historique. Les lectures des vues `_latest` lient leur périmètre de matchs sous la fenêtre au lieu de la calculer sur toute la table. La page Escouade charge ses données une fois par requête au lieu de N, et une lecture légère des sessions ancre la session avant l'unique requête lourde. Les données relues d'une requête à l'autre (catalogue des saisons, correspondances de champs, filtres, historique, instantané des profils) passent par des caches invalidés au sync, jamais alimentés par un chargement dégradé. L'étape LUSR post-sync lit son filigrane avant de prendre un écrivain, si bien qu'un sync sans rien de nouveau n'en prend aucun. Le délai d'écriture du serveur passe de 30 à 120 s, une requête annulée finit en 499 et une base occupée en 503, et le client transmet son signal d'annulation et ne rejoue plus sur 502 / 504. Chaque lecture de page déclare ses sections de durée (`http_timings`, `LEVELUP_SLOW_REQUEST_MS`), et les bornes DuckDB sont lues à l'ouverture de chaque connexion, si bien que `.env.local` est honoré. Ces règles sont gravées par l'ADR 0036. La fiche du match et la page Relations ne lisent plus non plus la vue des noms (2026-09-26, mesuré sur une copie de la base, 2 threads / 512 Mo, joueur `JGtm`, machine chargée) : chaque lecture de la fiche du match (tableau de score, événements, rencontres, noms des événements) 3,3 à 3,6 s → 5 à 89 ms en médiane ; carte de chaleur de Relations 5,0 à 20,4 s → 78 à 94 ms ; liste de Relations 8,2 à 14,1 s → environ 2 s, le reste étant la fenêtre du fil des frags sur tout l'historique. Aucun nom affiché ne change. Ensuite (même copie, mêmes conditions), les passes de décodage supersédées sont compactées — environ 90 % des lignes des tables du film, 11,27 M → 1,12 M, le fichier 1 264 → 351 Mio avec `--rewrite-file`, chaque vue `_latest` inchangée — et les lectures de la Carrière, de Relations et de l'onglet Tactique sont bornées aux matchs du joueur : rencontres de la Carrière 1,83-1,87 s → 164-187 ms, rivaux 3,07-3,81 s → 133-247 ms (lus une fois au lieu de deux), liste de Relations 1,92-2,43 s → 233-272 ms, rencontres de la fiche du match 1,9-2,5 s → 236-296 ms, morts par carte de l'onglet Tactique 2,70-2,93 s → 227-383 ms (27-53 ms sur un filtre de 30 matchs).

- **Audit de sécurité et durcissements** — un audit adversarial de la surface exposée (9 axes, chaque P0/P1 vérifié par une lecture contradictoire) puis un plan L0 à L11 : 12 P0 et 17 P1 du registre fermés, chacun avec un test rouge puis vert et un garde-rail de classe, deux rondes de revue et une relecture de contrôle (3 P1 en ronde 1, 1 en ronde 2, tous corrigés). L'IP du client ne peut plus être falsifiée et les échecs de connexion sont limités ; les entrées sont bornées (corps de 1 Mio par défaut, forme de `/session/context`, paramètres de classement et de taille) ; une seule décision d'accès à un profil (`middleware.PlayerAccess` : lecture par le propriétaire, un co-membre de groupe ou un admin, écriture par le propriétaire ou un admin, la famille en lecture seule), le like d'un média attribué au profil du visiteur, les notifications réservées à leur propriétaire ; une connexion Microsoft n'écrit plus rien dans la session tant que la stratégie post-flux n'a pas réussi, une session prend fin côté serveur (`Store.Revoke`), renouvelle son identifiant à chaque connexion et est révoquée au changement de mot de passe ; les travaux coûteux sont bornés (device-flow 20 tentatives en attente et 3 par IP, identifiants d'assets validés contre le catalogue local avant tout appel sortant, un recalcul d'exclusion de match à la fois par joueur, un seul lanceur ffmpeg à deux pools nommés) ; fichiers et chemins gardés (médias, slug, `match_id` hexadécimal à la frontière du rejeu, `/static/`, contenu des envois) avec un contrôle CSRF ; la toolchain Go passe à 1.26.9, la CI est bloquante et ses actions épinglées. Durcissements de production faits sur le VPS en cours de route : nginx ne fait plus confiance à un en-tête d'IP falsifiable, les corps sont bornés, des limites de débit sont posées, la version est masquée, TLS 1.2+ est explicite, et le paramètre `v` des images est filtré contre la lecture de fichiers `.png` arbitraires.
- **Ordre du post-sync** — escouade, LUSR, CSR et agrégats passent désormais avant les étapes lentes du film, les citations après le rejeu ; `is_with_friends` est posé dès le premier écrit avec le prédicat du recalcul, en V1 comme en V2, si bien qu'un match d'escouade n'est plus « Solo » sans LUSR pendant des minutes. Le post-sync V2 prend le bail du joueur comme la V1.
- **LUSR v1 retiré (décision D-6)** — la v2 est le seul chemin, sans interrupteur d'environnement : elle saute les matchs exclus, l'exclusion d'un match rejoue la chaîne v2 du joueur (sentinelle de remise à zéro, puis rejeu) en prenant l'écrivain partagé par rafales courtes (50 matchs ou 2 s) et jamais en continu, et les 8 composantes sont de nouveau écrites par la v2 (elles ne l'étaient plus depuis le 2026-07-18).
- **Le rejeu ne gère plus le Firefight** (décision du 2026-10-15 : le PvE n'est pas géré) — un seul prédicat, `analysis.SQLModeNonGere`, employé par la file du post-sync, `backfill-replay`, les actions admin, le dépôt des cartes de rejeu et le choix des rejeux de la démo : aucune cuisson, et le service répond `replay_not_available` pour un tel match même si un artefact traîne sur le disque.
- **La page Citations suit la capability du titre** — une capability de titre `citations` (Infinite seulement, miroir de `citations.engine`) remplace les comparaisons de slug (Infinite sert les citations calculées par LevelUp, Halo 5 celles du jeu, natives) : `POST /pages/citations` passe sous `RequireCapability` (Halo 5 : 503), la route web est gardée deux fois, la navigation et l'accueil lisent la capability, et un ratchet vitest interdit de comparer des slugs côté web (une exception datée, `waypointUrl.ts`). Les passes Halo 5 du `backfill` local prennent leur titre de `--title` ; la passe de citations est gardée par `citations.engine`.
- **Le chargement de la Tactique passe de 96 requêtes à 5** (hors images) — `/tactical/maps` porte le `calage_fond` (cadre du fond figé) de chaque carte au lieu d'une requête par carte, et une vignette ne demande son image qu'une fois entrée dans le champ de vision.
- **Colonnes d'intégrité du registre** — `participants_loaded` et `player_count` quittent `match_registry`, et le bit des participants (512) est réparé par reconstruction du registre ; la Campagne Halo 5 est exclue des lecteurs qui la comptaient (voir *Ops*).
- **Cache des participations** — `RequireMatchParticipation` met en cache les participations confirmées (4 096 entrées, la plus ancienne évincée, ni `false` ni erreur mémorisés).
- **Arrêt du serveur borné sous le délai de Docker** — un budget global de 40 s compté depuis la demande d'arrêt, dont 5 s réservées à la fermeture des bases ; chaque attente reçoit la plus petite de sa borne et du budget restant, une phase en dépassement est nommée dans un WARN, et `docker-compose.yml` pose `stop_grace_period: 45s` sur les deux services.
- **CI en lots parallèles, 49 → 16 minutes** — couverture Go en 6 lots (une machine chacun, `-p 1`) fusionnés dans un job unique, Vitest en 3 lots, un groupe `concurrency` propre au run sur `main` et `feat/v75`, des filtres de chemins, un `gate-push` à deux voies.
- **Dépendances (octobre)** — Go 1.26.9, x/crypto 0.57.0, x/sync 0.23.0, x/sys 0.48.0, x/time 0.16.0, x/image 0.45.0 (GO-2026-6222), modernc sqlite 1.59.0, lockfile npm ; `govulncheck` passe de 19 atteintes à 0.
- **Licence** — voir *Ajouté* (AGPL-3.0-only pour le code, CC BY 4.0 pour la documentation).

### Corrigé

- **La base partagée d'un titre reste inscriptible quand un autre titre écrit (D-15)** — le crochet `pool_swap_hook` rouvrait en lecture, à chaque retour en lecture du provider Infinite, la base partagée de CHAQUE joueur du pool, Halo 5 compris, si bien que le provider Halo 5 ne pouvait plus passer en écriture (« different configuration »), un état collant jusqu'au redémarrage. Le crochet et `Provider.Subscribe` sont supprimés (garde-rail archlint), un refus d'ouverture en écriture est journalisé et compté (`open_rw`), les citations du post-sync sont lues par segments, le balayage des noms d'assets relâche la base avant le réseau, et le job de recalcul des sessions se termine en `failed` quand un joueur échoue au lieu de rendre un succès (ADR 0016 amendée).
- **Le cron du catalogue ne bloque plus les écritures au démarrage (D-17)** — pendant environ quatre minutes après un démarrage, le cron hebdomadaire du catalogue (`ExpandPlaylistChildren`, puis le drain UGC) gardait la base partagée pendant ses appels réseau, si bien que toute écriture demandant la bascule (recalcul des sessions, potentiellement la synchro) expirait en « drain timeout ». La base est désormais rendue avant les jetons et le réseau, et le provider nomme ses lecteurs : un WARN « lecture tenue longtemps » (plus de 2 s, appelant et durée), le compteur `shared_provider_reader_slow_total`, et les lecteurs en vol listés dans le WARN de drain. Vérifié sur les vraies bases : 49 recalculs de sessions de suite, tous `succeeded`.
- **Le recalcul des sessions signale ses échecs** — un profil Halo 5 n'était jamais recalculé (le chemin des sessions ne portait pas de titre), et le job se termine désormais en `failed`, avec les joueurs en erreur nommés, quand un joueur échoue.
- **Positions des frags et vies sans nom** — les positions du coup fatal lisent le journal fusionné par xuid, tiennent la dernière position dans la vie, lisent le siège du véhicule et placent un tueur déjà mort au lieu de sa mort (repli nommé et compté) : tueurs sans position 1 476 → 78 et victimes 1 028 → 85 sur 233 films (22 535 frags) ; vies sans nom 449 → 15 sur 36 films, aucune perdue sur les 2 660 films comparés, par trois règles générales (l'index que les chunks lisent hors de la table, la chaîne de contradictions, un corps de bot arrivé avant sa première déclaration).
- **Score KOTH de Lattice** — le canal B d'un emplacement d'équipe n'est pas un score : une émission hors domaine est jetée à la source (matchs `7de0b91d` et `26602661`) ; six films changent de série, les autres sont inchangés.
- **Les véhicules des cartes d'arène sont un zéro mesuré** — une bande `ti=40` vide sur des images-clés lues (un match d'arène n'a pas de véhicule) était rendue « non mesurée » pour 201 matchs sur 248 (`vehicles_not_scanned`) ; elle compte désormais comme une prise nulle mesurée (schéma 100).
- **Premiers frags et premières morts du profil** — `computeFKFD` lisait des colonnes que `highlight_events` n'a pas (`killer_xuid`, `victim_xuid`) et avalait l'erreur de liaison : le profil affichait 0 / 0 pour tous les titres. Il lit maintenant les événements `kill` / `death` des matchs du joueur (Campagne exclue) par le chargeur unifié, avec un repli sur le journal des frags pour Halo 5, et l'erreur est remontée.
- **Les dérivés Halo 5 ne comptent plus la Campagne** — les lecteurs d'engagement, de score de performance, de modèle d'assistances, de LUSR et de sessions excluent les matchs de Campagne ; `POST /backfill/start` (titre vide résolu au titre par défaut avant la recherche du joueur) et `backfill --csr` / `--shared-csr` (refus décidé sur la capability `match.skill.snapshot` et non sur le slug) sont alignés ; le rattrapage CSR ne prend que les candidats du joueur au lieu d'appeler le service de skill pour tout le registre.
- **La vue match dit quand une lecture a échoué** — une panne de chargeur n'est plus montrée comme « pas de données », toute panne de chargeur est nommée, et les erreurs de lecture avalées par le dépôt de la vue match sont journalisées et remontées (garde-rail archlint).
- **La connexion Xbox ne demande le code qu'une fois** — l'effet de récupération ne relance plus la tentative une fois autorisée, et le sondage partagé s'arrête au succès (le serveur fait tourner la session au succès, ce qui rendait l'ancienne tentative introuvable en 404 que le front prenait pour une tentative perdue).
- **Chaînage et cycles du LUSR** — le précédent du chaînage ignore les matchs exclus et lit la vue `_latest_by_type`, l'option `medal_exploit` s'applique à tous les rejeux (`MedalExploitOption`), et un cycle dont l'écrivain est indisponible ou dont le contexte est annulé entre deux rafales remonte l'erreur.
- **LUSR — la corruption `h5_arena` fermée à la source** — l'index ART de `match_skill_rank` ment aussi ; la cause est corrigée, le lecteur remis sur la bonne vue `_latest`, un outil de diagnostic et de réparation ajouté, et le swap de la purge ne restaure plus une vue sur deux.
- **Une vie n'est jamais anonyme** — chaque vie du film est nommée par l'occupation de son emplacement dans la trame ; les lecteurs qui tenaient « un emplacement = une piste nommée » pour acquis sont corrigés, et `match_lives` accepte les voies de nommage du registre d'identité. Une vie scindée ne perd plus ses portages de drapeau ni ses épisodes d'équipement.
- **Le fil des éliminations ne casse plus sur les bots** — les lignes de bot sont nommées, les agrégats restent humains, et le suffixe `[bot]` ne se rend plus à l'écran.
- **La fiche de match ne meurt plus pour tous les matchs** quand un instantané prend du retard sur sa requête, et l'absence et la panne ne sont plus le même 404.
- **Le tableau des scores, le pont d'identité et les calques d'objectif** — l'affectation des drapeaux parcourt des événements datés et prend le drapeau là où l'objet est tombé (« jamais son propre drapeau » est un invariant), le crâne reçoit le même pont d'identité que le drapeau, la propriété de colline en Roi de la colline est désignée par le film, et la zone aveugle des bastions (un lâcher au pied d'un support n'est pas une rentrée) est fermée.
- **Un film expiré du côté de Microsoft est classé absent** (`IsFilmGoneErr`) au lieu d'être réessayé sans fin ; le verrou de fichier Windows est reconnu en anglais aussi.
- **La médaille VIP « Clash of Kings » retrouve son nom et son image** — seeds sans `ON CONFLICT` (table héritée sans clé primaire), réparation inconditionnelle du bouchon, et traduction bouchon purgée ; les images de médailles se rafraîchissent depuis le `metadata.json` et la planche de sprites du jeu.
- **Le calque du plan tactique se pose sur le fond de carte** — indices signés, cadre du fond, Y inversé ; et le clic ne recharge plus la page.
- **Les lancers de grenade sont rendus à leur lanceur**, le vol de projectile est coupé au pas impossible, et les props Forge sont attribués par carte.
- **Mémoire** — quatre sinistres RAM distincts fermés : le trou était l'opérateur, pas le processus ; la cuisson d'artefacts en lot est désormais interdite sans accord explicite, et `filmproc.AcquireSolo` l'impose.
- **`personal_score_awards` perd ses trois derniers index ART** — récidive de DuckDB #23645 sur des insertions ordinaires ; aucun lecteur ne les empruntait (la vue `_latest` balaie de toute façon) ; la sonde `data_health` PSA et `cmd/repair_psa_index` sont supprimées, le ratchet existant étendu.
- **Le provisionnement d'un titre additionnel traite toutes ses bases** et joint les erreurs — Halo 5 était resté sans ses bases partagée et sociale du 12 au 20 septembre.
- **Les anomalies de démarrage** — la purge des libellés `weapon_families` appartient désormais au jeu de migrations Halo 5 (une ERROR de provisionnement depuis le 12 septembre) ; le fournisseur partagé draine ses lecteurs par un compteur et un canal au lieu d'une WaitGroup (deux plantages le 16 septembre) ; la provenance du `RpsTicket` est mesurée au point de passage XBL et persistée (plus de 401 à chaque démarrage) ; l'avertissement de sécurité de configuration ne se déclenche que si l'instance est exposée.
- **Une arme de départ se lit avant la première prise de la vie** — le canal `loadouts` est publié sur une grille globale d'images-clés de 20 secondes, pas à l'apparition ; l'Empaleur quitte les armes de base de `b1ad85eb` (6,85 % → 4,25 %) et 34 matchs du corpus changent d'ensemble d'armes de base, dans le bon sens (Go et le jumeau TypeScript).
- **Le rejeu** — un bot remplaçant rejoint la bonne équipe (plus jamais deux équipes « Cobra »), un châssis inconnu n'est plus du décor (son occupant et ses tirs reviennent), les effets de tir des véhicules se voient, les sons des bases suivent le geste (rampe de capture, captures dédoublonnées, colline par déplacement, tic de score sur l'horloge du jeu), et les anneaux d'étage (joueurs et objectifs) ne se posent plus sur un terrain plat.
- **Les scores d'équipe de `match_registry` reviennent en `INTEGER`** — une dérive de schéma réparée.
- **La visionneuse de médias** — ouvrir le clip suivant n'avorte plus le manifeste de ses voisins (`stopLoad` HLS réservé aux instances démarrées, vignette en affiche).
- **Les sauvegardes** — `data/global` entre dans le périmètre restic : les amis par joueur et les alias Xbox n'étaient pas sauvegardés.
- **Les passes de citations lisent `metadata` par `OpenReadForQuery`** — le rattrapage d'administration tourne sous un handle en lecture-écriture.
- **Les Sessions** — la colonne de gauche rétrécit quand le tiroir de comparaison s'ouvre (une colonne tiroir ouvert, ratchet transverse).

### Ops

- **(1) Recuire les artefacts de rejeu** — les passes (1) à (4) se jouent dans cet ordre, **serveur arrêté** (un seul writer sur la base partagée). `ReplayDocument.SchemaVersion` vaut 100 (faits de film persistés en révision 17) ; un artefact cuit à un schéma antérieur est servi avec un badge « à recuire » et certains calques restent vides. Lancer `levelup backfill-replay --only-existing` : il ne recuit que les artefacts déjà sur disque, republie depuis les faits de film persistés quand ils sont frais, redécode sinon et écrit les faits au passage (un film = un processus enfant ; **jamais** de cuisson en lot sur des matchs sans artefact, jamais sans accord explicite).
- **(2) Re-projeter les usages d'équipement et de socle** — `levelup backfill-usage-summary`, après la recuisson : il re-résume quand la révision de projection ou le schéma de l'artefact a bougé.
- **(3) Re-projeter le niveau des armes des prises de socle** — `levelup backfill-pad-tiers --force`, après la recuisson lui aussi : il lit les artefacts de rejeu, donc le lancer plus tôt calculerait des niveaux sur des artefacts au schéma 62. `--force` parce qu'une arme de départ se lit désormais avant la première prise de la vie, et que les lignes déjà écrites portent l'ancienne règle, que la reprise ne reviendrait jamais visiter. C'est aussi ce qui alimente l'onglet « Emprise » de l'Escouade : les matchs dérivés pendant que les niveaux étaient cassés portent leur marque et ne sont jamais repris d'eux-mêmes, si bien que sans cette passe l'onglet les affiche « non classé ». Aucun film n'est décodé ; `--dry-run` d'abord pour lire la liste.
- **(4) Recalculer la source des frags** — `levelup backfill-killsource` (100 % hors ligne, depuis le cache local des films, indépendant des trois passes précédentes) : la révision `killsource-2026-09-22.2` a changé les faits, donc chaque match décodé sous une révision antérieure est décodé de nouveau. 3 ouvriers par défaut, `--status` depuis un autre terminal, reprenable en relançant la même commande. La révision d'isolement `isolement-2026-10-14-coequipiers` périme aussi chaque match une fois de plus, pour remplir `match_death_mates` : l'onglet Tactique ne montre les coéquipiers que pour les matchs décodés sous elle.
- **(4b) Calculer le placement des vies** — le bloc « Groupés ou isolés » de l'onglet Emprise lit `match_life_placement_latest`, qui n'existe que pour les matchs synchronisés après le déploiement. Même commande que (4) : `levelup backfill-killsource --films-only`, **serveur arrêté**, `--dry-run` d'abord. Un match n'est à jour que lorsqu'une passe de placement à `PlacementRev` est écrite après sa passe de vies courante : la commande redécode donc chaque film qui a des vies et pas cette passe — **un film décodé par match éligible, environ une minute par film et par ouvrier** (mesuré en local : 12 films en 1 min 14 s avec 3 ouvriers). `--match id1,id2,...` borne la passe à des matchs nommés. Lancer (4) une fois couvre les deux ; le déploiement ne lance aucun redécodage de lui-même.
- **(4c) Dériver les prises de véhicules** — après la recuisson des artefacts au schéma >= 67, `levelup backfill-vehicle-takes --force` (serveur arrêté, `--dry-run` d'abord, `--match` pour borner). Sans lui, tout match existant affiche « véhicules non mesurés ».
- **(5) Compacter les passes de décodage supersédées** — `levelup compact-passes`, **après (1) à (4)** (chacune AJOUTE des passes), serveur arrêté ; `--dry-run` d'abord pour lire le gain par table. Elle reconstruit les tables du film avec les lignes que leurs vues `_latest` servent (aucun `DELETE` ; sortie des vues, DDL, index et séquences vérifiés avant chaque COMMIT), après une sauvegarde obligatoire du fichier, octet pour octet (chemin affiché). Mesuré sur une copie de la base locale du 2026-09-26 : 11,27 M lignes brutes ramenées à 1,12 M (90 %), les rencontres et rivaux de la Carrière, la liste Relations, les rencontres de la vue match et les morts par carte de la Tactique lues 2 à 11 fois plus vite selon la lecture et le joueur ; `--rewrite-file` rend ensuite la place au disque (1 264 Mio ramenés à 351 Mio). Documenté dans `docs/FR/COMMANDS.md`.
- **Rafraîchir les catalogues de métadonnées** — `refresh-metadata medal-images` pour la planche de sprites des médailles ; les catalogues d'objectifs, de socles d'armes et de repères sont livrés avec la version sous `data/titles/halo_infinite/reference/`.
- **Re-seeder les correspondances de citations** — `levelup seed citation-mappings` (serveur arrêté : un seul writer sur `metadata.duckdb`) pour que les quatre citations du film (« Tick Tick Boom », « Premier coup », « Jouets éducatifs », « Presque, ça ne compte pas », paliers 50-500 pour la dernière) existent, que `flag_steals` et `returner_takedown` lisent `enabled = false` et que `untouchable_carrier` / `flag_captures` servent leurs nouveaux visuels. Aucun recalcul nécessaire : la progression stockée est ignorée pour une citation désactivée.
- **Recalculs post-déploiement** — le déploiement livre du code et ne recalcule rien : le geste ordonné de l'opérateur R1 à R10 vit dans `docs/RUNBOOK_DEPLOY_CHECKLIST.md` (section *Post-deploy recomputes*) : le bit de skill de 157 matchs Infinite (`levelup reset-bitmasks --apply`), les dérivés Halo 5 qui comptaient la Campagne (engagement, score de performance, modèle d'assistances, dates de paliers par `backfill_milestone_dates`, LUSR, sessions), le rejeu LUSR v2 de chaque joueur suivi (les lignes v1 restent servies jusqu'à être écrasées), la séquence film de (1) à (4), le recalcul des sessions et le re-semis de la démo en dernier (elle copie les données de production recalculées). `levelup backfill --title <slug>` choisit le titre de toutes les passes locales.
- **Consentements de mise en commun des jetons** — les joueurs existants ne gardent leur jeton dans le pool que si leur accord est enregistré : `levelup pool-sharing list`, puis `levelup pool-sharing grandfather --players GT1,GT2` (ou `--all` ; simulation d'abord, `--yes` pour appliquer) pour les joueurs qui ont donné leur accord (étape R9 du runbook, serveur démarré). Sans décision, un jeton ne sert que son propriétaire.
- **Rejeux cuits en local, puis copiés** — les artefacts des matchs joués depuis le 2025-09-01 et tous les films de la démo sont cuits sur la machine de développement (`levelup backfill-replay --since 2025-09-01 --demo`, un film = un processus fils, jamais deux passes de cuisson à la fois) puis copiés ; une recuisson sur le VPS reste le secours, et les films de la démo se cuisent en local à chaque montée de schéma.
- **Rejeux de mode non géré** — `levelup backfill-replay --purge-non-geres --dry-run`, puis sans `--dry-run`, sur la machine qui tient `data/` (artefacts de Firefight restés sur le disque).
- **Le rejeu est public en production dès la 8.0.0** (décision de l'utilisateur du 2026-10-17) — `LEVELUP_REPLAY_PUBLIC=1` est déjà dans le `.env.local` de production ; sans elle le rejeu répond 404 à tout visiteur alors que l'ouvrier construit quand même les artefacts. Le critère du garde « rejeu local seulement » (87,39 % de couverture des tirs pour 88 % exigés à la dernière mesure) n'est sciemment pas atteint : la disponibilité a été arbitrée contre la précision.
- **L'ouvrier de rejeu distant est déployé mais non activé** — le job `deploy-worker` ne tourne que sur `main` et exige ses secrets ; rien ne change tant qu'il n'est pas allumé.
- **Les tests `gamefiles` restent hors CI** — le corpus `internal/himap` exige une installation locale de Halo ; le tag est imposé sur tout le module par `internal/archlint/gamefiles_tag_test.go`. Le `go vet` de `himap` / `himodule` exige `CGO_ENABLED=1` (`ooz` est un paquet CGO).
- **Réglage, pas une action requise : `LEVELUP_SLOW_REQUEST_MS`** — défaut `1000` (`internal/api/middleware/slog_logger.go`), lu une fois au démarrage du serveur : une requête au moins aussi longue est journalisée dans `logs/http.log` avec `slow: true`, suivie d'une ligne `http_timings` quand elle a chronométré des sections.
- **Réglage, pas une action requise : `LEVELUP_DUCKDB_THREADS`** — défaut `2` (`internal/platform/duckdb/db.go`), la calibration du VPS de prod ; désormais lu à l'ouverture de chaque connexion, si bien que `.env.local` est honoré (l'environnement du processus reste prioritaire). Un poste de développement peut le relever : avec 8 threads et 4 Go, les rencontres et rivaux de la Carrière ont pris 0,8 à 2,0 s.
- **Réglage, pas une action requise : `LEVELUP_DUCKDB_MEMORY_LIMIT`** — défaut `512MB` (même fichier), même règle de lecture ; au-delà de la limite DuckDB déborde sur disque au lieu d'échouer, donc sur le VPS elle reste sous la RAM laissée libre par le conteneur.

## [7.3.2] - 2026-09-05

> Version corrective sur `main` : les collections de la page Classements ne peuvent plus sérialiser `null`.

### Corrigé

- **Classements — les collections ne sérialisent plus jamais `null`** — la garantie remonte des dépôts au service (`GetPage` + `GetCatalog`), avec le ratchet étendu aux 4 sorties de `GetPage` et aux 2 de `GetCatalog`. Un titre actif qui ne déclare pas `world.leaderboard` (`halo_5`) et une base sans instantané rendent tous deux `[]`. Revue adversariale : 0 constat.

## [7.3.1] - 2026-09-03

> Version corrective sur `main` : la page Classement mondial réparée, la démo publique débarrassée de tout identifiant, et une vague de montées de dépendances.

### Corrigé

- **Classement mondial — la page se répare et ne peut plus se dégrader en silence** — les pages qu'elle moissonne avaient déménagé, et la page servait un classement périmé au lieu de signaler l'échec. Un classement qui n'a pas pu être récupéré est désormais signalé comme tel ; un classement vide et une récupération en échec ne se rendent plus de la même façon.
- **La démo publique n'embarque plus aucun identifiant** — `sync_meta` passe d'une liste d'exclusion à une entrée à une liste d'**inclusion** à défaut-refus : un champ ajouté en amont ne peut plus fuir dans le seed de démonstration par omission.

### Modifié

- **Dépendances** — js-yaml 4.3.1 (CVE-2026-59870, alerte haute), 20 montées mineures/correctives sur `apps/web` (PR #77), kin-openapi 0.147.0 / chi 5.3.2 / x/crypto 0.55.0 / modernc.org/sqlite 1.57.0 (PR #76). La majeure de react-table et TypeScript 7 sont reportés avec leurs raisons consignées (un `tsconfig` sans `baseUrl` est valide sous TS 6).

## [7.3.0] - 2026-07-26

> Version d'ajustement bâtie sur le « backlog Notion v7.3 » (branche `feat/v7.3-notion-batch`) : un indicateur de prolongation mesuré sur une table réglementaire déclarative, un graphe premier frag / première mort qui remplace deux histogrammes qui se contredisaient, la rotation des journaux par taille, et une série de correctifs sur les objectifs Prestige, la démo, la page Réalisations de Halo 5, la bascule de langue et le chemin d'écriture DuckDB. Elle absorbe aussi le lot de corrections rapides **déployé par anticipation le 2026-07-26** (`1b18ae609` : assets `public/` dans l'image de production, vue objectifs dans le snapshot, mise en page de la vue de match, axe de participation Objectifs), qui n'a jamais porté de numéro de version propre. **Des actions post-déploiement sont requises — voir *Ops*.**

### Ajouté

- **Indicateur de prolongation (`is_overtime` / `overtime_seconds`)** — aucun champ de l'API ne le porte (vérifié sur 56 payloads réels) : la règle est donc mesurée. `elapsed` = médiane du `time_played` des joueurs présents du début à la fin (repli `MAX`), prolongation si `elapsed > T_reg(variante) + 40 s`. Calibrée sur 1 793 matchs (démonstration sur `bc918a5a` : 990 s jouées pour 720 s de temps réglementaire), elle donne **0 faux positif sur 724 matchs Slayer de contrôle** et signale 761 matchs. Les temps réglementaires sont déclaratifs — `config/titles/{slug}/mappings/regulation.toml`, 9 variantes Arena à 720 s côté Halo Infinite, **vide côté Halo 5** — donc une variante non déclarée n'est jamais signalée (dégradation sûre, zéro comparaison de slug). `internal/analysis/overtime.go` porte le helper pur et la constante documentée `OvertimeMarginSeconds = 40`, avec un garde-rail contre toute redéfinition de la marge ailleurs ; `platform/duckdb/elapsed_seconds.go` est l'estimateur best-effort (WARN structuré avant toute dégradation). Calculé à la lecture : **aucune migration, aucun backfill, rétroactif sur tout l'historique**. Front : `lib/narrative/overtime.ts` comme source unique, `narrative.overtime.*` FR/EN, badge d'en-tête plus une pastille dans l'Explorateur via un `NarrativePill` extrait pour l'occasion (coexistence avec le repère de domination).
- **Graphe `FirstBloodLanes`** — une bande par joueur : nuage des premiers frags au-dessus, des premières morts en dessous, marqueurs de médiane, et une barre de fenêtre étirée entre les deux médianes (interpolation linéaire, valeurs nulles exclues), avec des libellés riches à gauche (joueur, `méd. X → Y`, avance signée) et des bandes triées par médiane de premier frag. Jetons d'issue uniquement, zéro hexadécimal ; une série personnalisée pour la barre de fenêtre (étirée entre deux X, hauteur en pixels) et des nuages de points pour les semis et les médianes. Constructeur pur testé sans locale, manifest partagé `first_blood.toml` (FR/EN), vitrine sur `/lab/charts`.
- **Rotation des journaux par taille** — il n'existait aucun mécanisme à étendre : les fichiers `app.log.1-3` de production sont les restes du `RotatingFileHandler` Python supprimé lors de la migration vers Go, et le README du paquet le supposait déjà. `rotatingWriter` maison (~200 lignes, zéro dépendance — `lumberjack` n'est pas sûr en multi-process) branché sur le writer des catégories du `MultiModuleHandler` : **100 Mo × 3 archives par catégorie** par défaut, pilotable sans redéploiement via `LEVELUP_LOGS_MAX_SIZE_MB` / `LEVELUP_LOGS_MAX_BACKUPS`. Durcissement multi-process : fermeture avant renommage (Windows), détection `SameFile` du perdant d'une course (réouverture au lieu d'un double décalage), temporisation d'une minute après un échec, et garde contre une rotation à chaque ligne. Les archives `.log.N` sont invisibles du visualiseur d'administration et de `logtail` par construction (filtre `.log` existant).
- **Les réponses 429 sont enfin observables** — compteur expvar `rate_limit_429_total` plus un WARN échantillonné toutes les 30 s via `WithLimitHandler` ; `httprate` ne journalisait strictement rien, ce qui est la classe de l'incident des images du 2026-05-06.
- **`/docs` (Stoplight) sur le routeur racine** — gardé par `IsProduction` **ou** `DemoMode` (la démo publique ne pose pas `LEVELUP_ENV`), aux côtés de `securitySchemes.sessionCookie` déclaré au contrat, son nom lu à sa source (`session_platform.CookieName`). Aucune exigence `security` n'est posée : le garde-rail `bare_routes` reste l'autorité sur les routes protégées.
- **Axe de participation Objectifs** *(déployé par anticipation)* — un index par opportunité calculé sur `match_objective_stats_latest`, en remplacement d'une somme PSA diluée par le nombre total de matchs face à des seuils (350×N) jamais calibrés. 7 familles (`ctf`, `zones_koth`, `zones_strongholds`, `oddball`, `stockpile`, `extraction`, `vip`), poids alignés 1:1 sur `awards.toml`, `r = min(1,25 ; 0,65 × actions/P80 + 0,35 × possession/P80)`, agrégation pondérée par `n_f`. Injecté dans la comparaison et le détail de Session, le radar de synergie d'Escouade, le radar de la vue de match et le profil Ascension ; l'axe est retiré quand aucun match à objectif n'est dans le périmètre ou quand la capability est absente (Halo 5), et les coéquipiers non suivis sont couverts (source partagée). Le lecteur `ObjectiveScores` (PSA), devenu mort, est supprimé.
- **Deux lots d'assets rangés par titre** — capacités spartan (11 × 2 variantes plus un index FR/EN, `static/abilities-assets/halo_infinite/`) et grenades (4 types × 2 variantes plus un index, `static/grenades-assets/halo_infinite/`), même convention que `weapons-assets`. Aucune page ne les consomme encore.

### Modifié

- **Premier frag / première mort — un seul noyau, plus de découpage serveur** — le délai était calculé **deux fois** (escouade en tranches de 15 s, séries temporelles en tranches de 10 s) sur la même chaîne `highlight_events` → correction T0 → minimum par (joueur, match, type), et les deux graphes racontaient deux histoires différentes. Noyau unique (`firstEventsAcc` + `ComputeFirstEventsByActor`), valeurs **par match** exposées dans les réponses de page (`first_blood` et `compare_first_blood`), et plus aucun découpage côté serveur. Escouade : le graphe quitte les Contributions pour l'onglet **Dynamique** (après l'Intensité). Séries temporelles : il remplace l'histogramme de 10 s au même emplacement (onglet **Progression**). Sessions : nouveau bloc sous l'Intensité, présent aussi dans le volet de comparaison. Adaptateur partagé `_shared/firstBlood.ts` ; `maxSec` = p99 arrondi à la minute supérieure avec un plancher de 300 s, si bien qu'un match interminable n'écrase plus l'échelle. Ancien code **supprimé** (2 constructeurs Go, 4 types, 2 composants web, i18n orpheline) ; les tests de décalage T0 et de décompte ignoré sont réécrits sur le nouveau constructeur.
- **Les fichiers statiques ne sont plus affamés par la limitation de débit** — la liste des extensions est centralisée dans `middleware.IsStaticAssetPath` (source unique, garde-rail archlint contre une seconde liste, détecteur auto-testé) ; les chemins statiques sont exemptés de la limitation de débit (jamais `/api/*`, sauf `/api/v1/assets`) ; `Cache-Control: public, max-age=3600` sur les fichiers non hachés du dist, `index.html` exclu — un nouveau build est toujours servi.
- **Écriture atomique des réglages d'exécution** — nouveau paquet `atomicfile` (fichier temporaire + renommage, repli sur place borné à `EBUSY` et au fichier temporaire impossible — un seul `Write` puis `fsync`, limite documentée) appliqué aux 3 écritures d'exécution d'`app_settings.json` (`Save`, `SaveTitleOverlay`, `last_notified_version`). Seule la dernière était réellement cassée en conteneur ; les bascules d'administration gagnent l'atomicité qu'elles n'ont jamais eue. Garde-rail archlint contre une écriture nue.
- **La télémétrie fine du writer n'est plus écrasée** — la ventilation `sync_v2_postsync/{weapons,events,psa_aliases}` existait, mais `acquireSharedRW` (`sync_v2_wiring`) écrasait l'étiquette fine juste avant `AcquireWriter` : **100 % des WARN de production tombaient sous l'étiquette grossière**. `ctxkeys.WithDBWriterLabelIfAbsent` posé au seul site fautif, avec des tests de la propriété. Taille de lot, chien de garde et seuil sont délibérément intacts — ils seront resserrés après lecture de la télémétrie en production.
- **Notification de version — démarrage moins bruyant** — `app_release: emit` filtre les comptes `auth_only` de façon déclarative **avant** résolution (5 WARN par redémarrage → 1 `DebugContext` groupé) et déduplique par joueur ; chaque joueur était auparavant résolu une fois par titre, un bug latent.
- **`ApiError.details`** — `oneOf[object, array]` rétabli via le `SchemaTransformer` avec un `additionalProperties` explicite : un `{type: object}` nu génère `Record<string, never>` côté `openapi-typescript`.
- **Mise en page de la vue de match** *(déployée par anticipation)* — le bloc Médias passe en dernier, seul et en pleine largeur ; la grille des frags est portée par `MatchFragCard` avec un prédicat miroir de `FragSunburst` (plus d'« Outils de destruction » orphelin sur un tiers de largeur) ; la rangée de graphes et la rangée médailles/citations deviennent des grilles fluides auto-ajustées sans orphelin ; les vignettes de médias passent en `auto-fill minmax(200px)` au lieu de 5 colonnes de fenêtre (~65 px chacune).
- **`echarts` 5.6.0 → 6.1.0 reporté de nouveau** — l'entrée v7.2.1 annonçait le saut de version pour la v7.3 ; la décision du 2026-07-26 le maintient reporté et `.ai/BACKLOG.md` le consigne comme tel. Écrit ici pour que l'entrée précédente ne reste pas une promesse non tenue.

### Corrigé

- **Prestige — les objectifs cumulatifs ne pouvaient jamais être complétés** — la jauge (`computeCurrentValue`) et la persistance (`evaluateOne`) mesuraient chacune la progression à leur façon : un objectif cumulatif affichait une moyenne et n'atteignait jamais sa cible. Point de mesure unique `evaluateChallengeNow` pour les deux, avec un test de non-divergence qui rend l'écart inexprimable. `CumulativeSince` est une somme SQL non plafonnée bornée à `created_at` : le plafond `WindowMatches = 20` aurait tronqué un objectif « 220 au total ». `MedalEvent` supprimé — aucun écrivain, code mort.
- **Démo — campagnes d'amélioration invisibles** — l'insertion dans `improvement_campaign` utilisait le slug du joueur alors que la lecture filtre sur le XUID : le profil de démonstration n'affichait aucune campagne ; `plan.XUID` est désormais écrit. Le statut `'closed'`, hors énumération, devient `StatusCompleted`, et `CampaignStatus.Valid()` garde l'écriture du seed : la colonne est un `VARCHAR` libre, une valeur invalide produisait donc une invisibilité silencieuse au lieu d'une erreur SQL.
- **Démo — statistiques d'objectif absentes et XUID publiés en clair** — `match_objective_stats` est désormais extraite vers la démo **sans** le marqueur `appendOnly` (la table naît en forme append-only ; basculer ce drapeau produit une Binder Error prouvée). La colonne `xuid` est ajoutée à l'anonymisation universelle du corpus de démonstration — sans quoi l'extraction publiait les vrais XUID sur la démo publique.
- **Tableau des scores cassé par une vue objectifs absente** — le `LEFT JOIN match_objective_stats_latest` quitte Q12 pour une requête isolée (Q12b) chargée en best-effort avec un `slog.WarnContext` avant dégradation : une vue absente donne désormais un tableau des scores servi et une section Objectifs vide, au lieu d'un échec total. Aucune duplication (le SQL de 41 colonnes et le scan Go ont été déplacés, pas copiés). Diagnostic en local : l'hypothèse d'un décalage A/B est **infirmée** (le B-swap opère sur un seul fichier) ; la vraie cause est un snapshot v65 sans le parquet des objectifs, dont le DDL manuscrit n'a jamais été migré. Le repli live est correct et se réarme à la prochaine coupe de snapshot.
- **Halo 5 — la page Réalisations renvoyait 500** — `milestone_catalog` pour `halo_5` n'avait ni `condition_fr` ni `condition_en`, et `CREATE TABLE IF NOT EXISTS` n'ajoute jamais de colonne à une table existante. Colonnes ajoutées au `CREATE` plus un step `ALTER` idempotent pour les bases existantes (un step tracé n'est jamais rejoué), seed aligné sur Halo Infinite, et un commentaire trompeur corrigé. Front : les 3 états de la grille des Réalisations conservent leur titre de section (FR/EN).
- **Les libellés de citations ne suivaient pas la bascule de langue** — `queryKeys.citations` et `commendationTotals` portent désormais la locale (même motif que les médailles) : les libellés préparés par le serveur suivent un changement de langue effectué en cours de session.
- **`headshot_kills` jamais traduit** — la forme snake_case du contrat retombait sur `humanizeMetricKey` ; la clé canonique est ajoutée FR/EN dans `metricLabel` et l'alias `FieldHeadshotKills` est réaligné.
- **Référentiel des champs récupéré deux fois au démarrage** — `useFieldMappings` est gardé par `isBootstrapped`, ce qui ferme la fenêtre d'hydratation pendant laquelle le slug et la locale valent encore leurs valeurs par défaut.
- **Fuite de référence DuckDB à l'arrêt** — `MonitoringStore` est fermé par `ServiceRegistry.Close` : fin du `shutdown_db_leak rw:monitoring.duckdb refCount 1` signalé à chaque arrêt, et le WAL est enfin checkpointé. `SetCronRunSink(nil)` en ceinture, test `DumpCachedLeaks` ajouté.
- **Un panic pouvait retenir le writer RW jusqu'au redémarrage suivant** — les 4 libérations non `defer` du chemin d'écriture partagé (rafales d'événements, d'armes et de `psa_aliases`, plus `combined_persister`) passent sous une fermeture `defer`. Un panic d'analyse de film rattrapé par le recover global laissait auparavant le writer retenu. Le moment nominal de libération est strictement inchangé.
- **Images de production dépouillées des assets `public/`** *(déployé par anticipation)* — `.dockerignore` ré-inclut `apps/web/public/` ; tous les PNG/WebP étaient retirés de l'image de production (logo Waypoint des tableaux de matchs, `logo.png`, `og-default.png`, emblèmes Halo 5). Un asset à extension connue renvoie désormais un 404 franc au lieu du 200 silencieux de repli SPA sur `index.html`, un garde-rail `verify-public-in-dist.mjs` s'exécute au stage `web-builder` du Dockerfile, et les dépendances `useMemo` sur `currentTitleSlug` sont corrigées dans `ExplorerMatchesTable` et `SquadSynergyHistoryTable`.
- **Bandeau « match incomplet » sur tous les matchs du snapshot** *(déployé par anticipation)* — régression de la v7.2 : Q12 joignait `match_objective_stats_latest`, absente du snapshot partagé → Catalog Error → `scoreboard_empty` → bandeau affiché sur des données parfaitement saines. La table est désormais exportée dans la coupe et la vue `_latest` recréée à la lecture, son DDL centralisé (`internal/migration/objective_stats_view.go`, 5 sites migrés) avec un garde-rail archlint contre les copies et un test de contrat du schéma de snapshot (16 relations) ; un snapshot plus ancien se soigne tout seul via `ErrSnapshotIncomplete` et un repli live propre.

### Ops

**Actions post-déploiement (requises)**

- **Backfill des objectifs à rejouer** — le backfill côté serveur a été interrompu avant la fusion de cette branche, et les références P80 de l'axe de participation Objectifs sont mesurées pour `ctf`, `strongholds` et `koth` mais **provisoires** pour `oddball`, `stockpile`, `extraction` et `vip`. Séquence : réinitialisation du bit `MBitObjectiveStats` (SQL exact dans le commentaire de tête de `cmd/backfill_objective_stats/main.go`), backfill, puis re-mesure des P80 provisoires.
- **Régénération de la démo requise** — les statistiques d'objectif et l'anonymisation des XUID n'atteignent la démo publique que par une nouvelle coupe, et les campagnes d'amélioration ont besoin de la même régénération pour apparaître.
- **Stock de journaux de production à purger** — la rotation ne s'applique qu'à partir de ses propres écritures. Les fichiers historiques `app.log.1-3` (restes du gestionnaire Python) se tronquent **sur place**, jamais par suppression : un descripteur de fichier ouvert survit à un `rm`.
- **L'`ALTER` de `milestone_catalog` s'exécute au démarrage** — un step DDL idempotent sur les bases `halo_5` existantes au premier démarrage suivant le déploiement. Aucune donnée n'est perdue.

**Divers**

- **Aucune migration ni backfill pour l'indicateur de prolongation** — il est calculé à la lecture et s'applique donc rétroactivement à tout l'historique dès le déploiement de la version.
- **La rotation des journaux se pilote sans redéploiement** — `LEVELUP_LOGS_MAX_SIZE_MB` (défaut 100) et `LEVELUP_LOGS_MAX_BACKUPS` (défaut 3), par catégorie.
- **`/docs` n'est exposé ni en production ni sur la démo publique** — la garde couvre les deux, démo comprise, qui ne pose pas `LEVELUP_ENV`.

## [7.2.5] - 2026-07-26

> Version corrective fermant la traîne opérationnelle de la v7.2.1 : le pipeline de déploiement de la démo, le logo Waypoint qui s'affichait sous Chrome mais pas sous Firefox, et deux commentaires de documentation inversés. Aucun changement de schéma, aucune migration, aucune action post-déploiement.

### Corrigé

- **Logo Waypoint invisible dans les tableaux de matchs** — trois causes distinctes, dont une seule propre à un navigateur. (1) Le lien était un conteneur flex sans dimension propre, dans une cellule de tableau en largeur automatique ; Chrome et Firefox ne résolvent pas la taille intrinsèque de la même façon dans ce cas, et Firefox écrasait l'image à zéro. Le lien porte désormais une taille fixe : plus rien ne se négocie. (2) Les attributs HTML `width`/`height` manquaient, laissant le moteur sans taille avant la résolution du CSS — c'est le point qui comptait pour Firefox. (3) L'asset est un logotype 360×160 forcé dans un carré de 16×16 sans `object-fit` : le `fill` par défaut l'écrasait en traits sub-pixel sur **tous** les navigateurs, y compris ceux où il apparaissait, ce qui explique que ce volet n'ait jamais été signalé. `object-contain` rétabli, boîte à 20×16, et largeur réservée par colonne d'icône (`w-9`) plutôt qu'un élargissement du padding commun, qui aurait décollé tout le tableau de ses bordures. Correctif identique sur `ExplorerMatchesTable.tsx` et son jumeau `SquadSynergyHistoryTable.tsx` — les deux alimentent aussi les pages Session, Timeseries et Carrière.
- **Jalons de la démo bloqués à 0 (pipeline de déploiement)** — `insertDemoMilestonesEarned` attache la metadata démo en lecture seule pour dériver les jalons du vrai catalogue, mais le job de régénération n'arrêtait que le service de prod ; le conteneur de la démo gardait le fichier verrouillé et l'étape échouait en best-effort (`Conflicting lock is held in PID 0`). Le job stoppe désormais `levelup-demo` aussi, avec un piège `EXIT/INT/TERM/HUP` qui remet les deux services en service quoi qu'il arrive — une régénération qui échoue en cours de route ne peut plus laisser la démo à terre. Les jalons passent de 0 à 6 sur les deux titres. La publication des DuckDB de la démo est maintenant atomique (échange d'inode) avec gestion du WAL, de sorte qu'un lecteur n'observe jamais une base à moitié écrite.
- **Documentation inversée** — `discovery_client.go` affirmait que l'API de découverte UGC ne nécessite pas d'authentification Spartan ; elle renvoie 401 aujourd'hui (mesuré en anonyme le 2026-07-25). Le commentaire décrivait un état révolu de l'API et induisait en erreur quiconque écrivait un nouvel appel. À côté, la voie anonyme qui fonctionne réellement est désormais documentée : le chemin blob des variantes de carte, qui a permis de récupérer 120 cartes sur 123 sans authentification. Le commentaire de la capability Waypoint prétendant que Halo 5 ne déclare pas `waypoint_match_url` est corrigé lui aussi — c'est le cas depuis le 2026-07-24, et c'est ce qui a produit un faux diagnostic — et la mention désormais périmée de Halo 5 est retirée du libellé d'aide de la colonne, dans les deux langues.

### Ajouté

- **Garde-rail de parité des capabilities** — `capabilities_parity_test.go` et `capabilities_parity_scan_test.go` : la liste des capabilities existait en trois endroits (le descripteur Go, une liste de validation, une liste côté front) sans rien qui les relie, ce qui est précisément ce qui a laissé les commentaires diverger. Mordant prouvé par mutation : retirer `CapWaypointMatchURL` de `knownCapabilities` faisait disparaître le titre Halo 5 entier du registre. Le vrai trou était `knownCapabilities` — le miroir Go↔TS existait déjà depuis la v7.2.
- **Tests d'intégration du seed de la démo** — publication atomique, récupération du WAL et échange d'inode couverts (`seed_demo_integration_test.go`, `seed_demo_wal_test.go`).

## [7.2.1] - 2026-07-25

> Version corrective consolidant le « backlog Notion v7.2.1 » (items V721-01 à V721-15, branche `feat/v7.2.1-notion-batch`) : trois modes à objectif de plus collectés de bout en bout, dix nouvelles citations d'objectif, ventilation par saison de l'Explorer complétée, vivier de défis d'escouade réparé, 35 routes ajoutées au contrat publié, retrait de la structure `arc_titles`, et sortie de la version applicative du build. Résumé par domaine. **Des actions post-déploiement sont requises — voir *Ops*.**

### Ajouté (API Go)

- **Stats objectifs — Stockpile, Extraction et VIP (V721-02)** — mapping figé sur 10 payloads réels `GetMatchStats` : `StockpileStats` (6 champs, 2 durées ISO 8601), `ExtractionStats` (5 champs, aucune durée) et `VipStats` (7 champs, 2 durées) — ce dernier était **réel mais non déclaré dans `StatsBundle`** (`internal/openspartan/halo_api_payload.go`) et y a été ajouté. Step de migration SÉPARÉ `shared_objective_stats_add_stockpile_extraction` (`TargetShared`) : 18 `ALTER TABLE match_objective_stats ADD COLUMN IF NOT EXISTS` nullables **plus `CREATE OR REPLACE VIEW match_objective_stats_latest` dans le MÊME step** — DuckDB fige la liste de colonnes d'une vue à sa création, sans quoi les 18 colonnes seraient invisibles pour TOUS les lecteurs. Le `CREATE` existant n'est pas édité (migrations keyées par nom : les bases déjà migrées ne le rejoueraient jamais). `ObjectiveStatsInsert` gagne 18 champs pointeurs, `buildObjectiveRow` les 3 blocs, et `persistObjectiveStats` passe à 43 colonnes / 43 emplacements / 43 arguments — toujours un **INSERT pur**, sans `ON CONFLICT` ni `INSERT OR REPLACE` ; les 4 durées passent par `objectiveDurationSeconds` (fractions préservées). Chaîne de lecture étendue en parallèle (`ObjectiveRaw`, Q12, scan du scoreboard, `buildScoreboardObjective`, `MatchScoreboardObjective`). Fixtures anonymisées sous `internal/sync/objective/testdata/objective_stats/`. `ALTER ADD COLUMN` est du DDL pur, hors périmètre ART #23645 ; aucun garde-rail ART touché, aucune nouvelle capability (`CapMatchObjectiveStats` / `CapObjectiveStats` sont déjà génériques à la table ; Halo 5 reste `not_exposed`, la table reste simplement vide pour ce titre).
- **Elimination et Infection délibérément NON spécifiés (V721-02)** — aucun payload du corpus ne porte ces blocs : les 2 matchs Arena:Attrition (`GameVariantCategory` 7) n'exposent que `CoreStats`, au niveau joueur comme au niveau équipe, et le seul candidat Infection est un Firefight UGC (`GameVariantCategory` 41). Aucun schéma n'a été déduit par analogie. Condition de reprise : un match matchmaking d'un de ces modes joué puis synchronisé, puis réplication du même patron (1 migration ALTER, 1 bloc dans `buildObjectiveRow`, 1 jeu de colonnes UI).
- **Dix citations d'objectif (V721-03)** — `flag_captures`, `flag_secures`, `flag_steals`, `returner_takedown`, `unstoppable_carrier`, `aggressive_return`, `zone_defense`, `untouchable_carrier`, `skull_carrier_takedown` et `skull_grabs` amorcées dans `defaultCitationMappings()` (`seed_citation_data.go`) avec 8 constantes de paliers calibrées sur `match_objective_stats_latest` (joueur de référence : 304 matchs à objectifs) plutôt que sur l'échelle générique, qui en aurait rendu quatre littéralement inatteignables. Parité EN complète (`citationDisplayEN` **et** `citationDescriptionEN`, 98/98, zéro orphelin) et quatre garde-rails : unicité des norms, existence sur disque de tout `image_path`, couverture EN du nom affiché, et une fixture figeant les 10 colonnes sources et leurs paliers. Le registre porte désormais **98** citations.
- **Explorer — ventilation par saison complète (V721-06)** — `deterministicSeasonPath` (id de catalogue `^season(\d+)$` → `Seasons/Season{N}.json`, surcharge `extra.matchmade_path` pour l'opération intra-saison) et `seasonCMSPaths` (union dédupliquée, chemin déterministe en tête) dans `explorer_target_seasons.go`. `computeSeasonBreakdown` ne tente plus uniquement les saisons présentes dans `rec.SeasonIDs` — la cause du « 5 sur 14 » diagnostiqué. `domain.SeasonMatchCount.Unresolved` (optionnel, `omitempty`) plus un statut de section (`ok` / `local_partial` en résolution partielle / `failed` si aucune saison ne résout) distinguent « saison non jouée » de « saison non remontée ». Le plafond de concurrence (`seasonBreakdownConcurrency = 6`) est inchangé et le fan-out CSR — le plus coûteux, un appel par playlist classée engagée — n'est désormais demandé que pour les saisons à `matches > 0` : budget CSR identique à avant.
- **Garde-rails** — `no_cross_title_aggregation_test.go` (scan AST, 4 détecteurs, liste d'autorisation datée, morsure prouvée sur le code exact retiré ci-dessous) ; `bare_db_recovery_routing_test.go` (interdit tout accès plat sur un champ NU `db *duckdb.DB` dans `platform/duckdb/prestige/` — le trou par lequel les deux incidents de reprise sont passés, invisible à `player_db_recovery_routing_test.go` qui ne voit que les formes `pdb.Player.Query(`) ; `default_status_ratchet_test.go` ; `TestSharedObjectiveStatsStockpileExtractionColumns` (18 colonnes, nullabilité, famille de type, aller-retour **par la vue `_latest`**).

### Ajouté (React / TypeScript)

- **Trois jeux de colonnes d'objectif** — `ObjectiveMode` gagne `stockpile` | `extraction` | `vip` ; `detectObjectiveMode` et `objectiveColsFor` étendus dans `MatchScoreboard.logic.ts` : 4 colonnes Stockpile, 4 Extraction, 5 VIP sur les 18 champs exposés (les 5 restants demeurent dans le DTO sans colonne dédiée, même proportion que la CTF, qui en expose 11 et en affiche 4). `longest_time_as_vip_seconds` s'agrège en `max`, jamais en somme (même règle qu'Oddball). 13 clés de libellé/infobulle ajoutées dans les **deux** locales dans `match-view/i18n.ts`.
- **`lib/charts/avgLife.ts`** — l'unique helper de durée de vie moyenne côté front (valeur réelle, repli sur le proxy), et `lib/narrative/dominance.ts` comme source unique des jetons de domination.
- **Outillage de revue** — `ReviewBadge` + `lib/review`, inerte hors tournée de revue, câblé par une propriété `reviewKey` sur les graphes en revue.

### Modifié

- **Contrat publié complété (V721-04)** — les quatre portes du harnais de rendu (`BuildDemoRouter`) ont été assouplies pour monter Prestige, catalogue, diagnostics de synchronisation automatique et métadonnées d'assets : **+38 opérations, −3, soit 35 routes nouvellement publiées** dans `api/openapi.yaml`. `EmptyCatalogRepo` (repli démo, même parti pris qu'`EmptyAssetMetadataHandler`) est injecté dans le **même** `CatalogHandler` : les 3 routes catalogue ne sont déclarées qu'une fois, il n'y a pas de handler jumeau à re-synchroniser, et il ne sert jamais hors mode démo. Un **seul harnais** a été conservé délibérément — un second rouvrirait le canal de dérive fermé en v7.2.
- **Statuts de réponse nominaux (V721-04)** — `humacore.DefaultStatus` posé sur **23 routes** (11 × 201 Created, 12 × 202 Accepted). Le statut est déclaré une fois au montage et fait source unique pour le runtime ET le document ; `default_status_ratchet_test.go` le verrouille. `api/openapi_manual_fragment.yaml` diminue d'autant.
- **La version applicative sort du build (V721-15)** — `ARG VERSION` et `-X main.version` retirés du `Dockerfile`, `build.args` retirés des deux services de `docker-compose.yml`. La version transite désormais **uniquement** par l'environnement d'exécution (`LEVELUP_APP_VERSION`), que `scripts/deploy.sh` persiste dans `.env` — docker compose le lit donc pour TOUS les services et à TOUTE commande (`up`, `--force-recreate`, redémarrage, session ssh manuelle), ce qui couvre le cas ayant motivé le bakage à l'origine (environnement perdu au recreate de la régénération démo). Deux conséquences : taguer une version n'invalide plus la couche de compilation CGO, et les images production et démo ne peuvent plus diverger — cause des deux compilations CGO parallèles qui ont épuisé la mémoire du VPS au déploiement de la v7.2.0. La divergence devient impossible par construction au lieu d'être évitée en alignant deux valeurs à la main. Le service démo affiche la vraie version au lieu de `dev`. `main.version` reste un repli utile pour un `go build` local avec ldflags.
- **Dependabot (V721-01)** — surcharge `js-yaml` relevée à `^4.3.0`, surcharges `brace-expansion` ajoutées (`^5.0.7`, et `^2.1.2` cantonnée sous `@redocly/openapi-core` → `minimatch`) : les trois alertes `high` sont fermées. Toutes trois sont des dénis de service dans de l'outillage de build jamais chargé par le navigateur, et les trois correctifs sont des correctifs de patch. **`echarts` 5.6.0 → 6.1.0 délibérément reporté à la v7.3** (entrée de backlog datée, critère : suite de graphes verte + tournée visuelle) — un saut de version majeure sur le moteur de TOUS les graphes de l'app n'a pas sa place dans une version corrective.
- **Lectures Prestige routées vers la reprise** — `prestige_metadata_repo.go` et les cinq lectures mono-ligne plates de `prestige_social_repo.go` (`GetUserPrestige`, `GetUserPrestigeCrossTitle`, `SquadRepo.Get`, `SquadChallengeRepo.Get`, `CountActiveParticipants`) passent aux variantes `*Recovered` ; la contention fichier est traduite en `dblease.ErrDBLocked` par `translateSocialLockErr` (`prestige_social_recovery.go`, 2e copie du patron — centralisation et garde-rail à la 3e).
- **Vivier de défis d'escouade** — `squadEligibleTemplates` écarte les templates `eval_type=threshold`, dont la règle affichée ne correspond pas à l'évaluation réellement pratiquée (cumulative pour tous en V1). Un ensemble éligible vide dégrade en `200 []` avec un log structuré distinguant un catalogue vide d'un catalogue entièrement filtré ; aucune comparaison de slug introduite.
- **Durée de vie moyenne** — `avg_life_seconds` (valeur native de l'API) exposée et préférée au proxy `temps joué / (morts + 1)`. `buildCorrelationPoints` en était un **3e** consommateur, avec son propre proxy calculé en dur — l'histogramme et le nuage racontaient deux histoires de la même métrique — et est rebasé sur le helper partagé `matchAvgLifeSeconds`, avec la même télémétrie Debug (replis / utilisés / total). Il est extrait vers `timeseries_service_correlation.go` (l'ajout de la télémétrie portait `timeseries_service_tabs.go` à 517 lignes, au-delà du seuil de 500) ; le commentaire du champ `LifeBuckets` (`domain/timeseries.go`) est corrigé en cohérence.
- **Taux de victoire et MMR sur des axes séparés** — Y2 devient le taux de victoire borné [0,100] avec un formateur `%`, Y3 porte le MMR (`offset: 48`, ajouté seulement quand le titre le fournit, donc aucun axe fantôme sur Halo 5) ; la marge droite de la grille ne s'élargit que quand l'axe MMR est présent. Les deux partageaient un Y2 auto-échelonné sur lequel le MMR écrasait la courbe de victoire sur la ligne du bas. Le graphe d'escouade était déjà correct et n'est pas touché.
- **Radar de synergie** — la valeur brute est affichée à côté du score normalisé 0-100 dans l'infobulle (`SquadSynergyRadarAxis.raw` était déjà porté par le DTO), avec une précision adaptée à l'ordre de grandeur de chaque axe plutôt qu'un arrondi unique qui écraserait les axes ratio.
- **Domination sur la bande de résultats** — `dominance_flag` ajouté aux deux DTOs concernés (`omitempty`, le 0 disparaît du JSON) et rendu en repère sur `OutcomeSequenceTape`.
- **Documentation** — ADR 0014 §6.1 amendé : le signal coach « soft-négatif » était livré alors que l'ADR annonçait encore « alertes positives uniquement » (doc inversée), ses garde-fous sont désormais écrits (seuil −0,10 sur ≥ 14 jours, catégorie neutre, jamais `outcome-loss`). `docs/COMMENDATIONS_REFERENCE.md` et son renvoi FR mis à jour (88 → 98 citations, table « PvP — Game mode » de 11 à 21 lignes, dont 4 corrigées d'`award` en `objective_stat`). `internal/openspartan/doc.go` pointe désormais vers `docs/ARCHITECTURE_V6.md`, où la fonctionnalité d'import OpenSpartan est documentée pour la première fois hors du code — la vraie cause de la question récurrente « pourquoi un dossier openspartan ? » (743 occurrences, zéro code mort, protégé par `RequireAuth`, 73 % de couverture). L'objet de chaînes de `CoachFocusCard.tsx` est migré vers le manifest i18n `profile.coach.*` (ADR 0003), dernier composant coach avec un objet `STR` en dur.
- **Plans clos et archivés** — `PLAN_COACH_V3_GENERATION.md` (livré à ~95 % le 2026-06-09, encore affiché « Proposé », avec des références de lignes périmées) et `PLAN_CROSS_TITLE_ARCS_2026-07.md` déplacés dans `.ai/archive/` avec un journal d'exécution corrigé ; `.ai/BACKLOG.md` trié (4 entrées livrées retirées, l'entrée `seedWeapons` corrigée — `weapon_labels.name_fr` est un **3e maillon VIVANT** du `COALESCE` du résolveur, pas de la plomberie vestigiale — et une entrée `echarts` 5→6 datée ajoutée).

### Corrigé

- **Sécurité — trois routes catalogue montées sans garde d'authentification** — `/titles/{slug}/catalog/{playlists,pairs,maps}` étaient hors de toute garde tout en acceptant `?xuid=` et `only_played`, ce qui laissait fuiter l'activité d'un joueur sans authentification. `RequireAuth` appliqué sur les **deux** branches (nominale et repli démo) ; aucun appelant front n'était concerné, vérifié. Le garde-rail ne les avait jamais vues parce que le harnais de démo ne les montait pas — c'est leur montage pour V721-04 qui a révélé le trou.
- **`GET /prestige/me` sans `title_slug` renvoyait 500** — `GetUserPrestigeCrossTitle` scannait `MAX(updated_at)` (un agrégat, donc NULL sur un ensemble vide) directement dans `prestige.UserPrestige.UpdatedAt` (`time.Time`) ; aucune sentinelle n'était reconnue par `serviceError`, la branche par défaut répondait donc 500. Scanné en `sql.NullTime` puis converti : un joueur sans PP obtient un prestige vide, même contrat que `GetUserPrestige`. L'audit des autres agrégats du fichier (`COALESCE(SUM(...), 0)`, `COUNT(*)`) n'a révélé aucun second site à risque.
- **Le vivier de défis d'escouade renvoyait un 500 permanent** — `prestige_metadata_repo.go` utilisait un `r.db.Query` plat : `dblease.ErrDBLocked` n'était jamais émis et le mapping 503 du handler ne se déclenchait donc jamais ; une seule invalidation concurrente laissait `POST /squads/{id}/challenges/pool/refresh` en erreur jusqu'au redémarrage suivant.
- **Rejoindre ou abandonner un défi d'escouade répondait 400 au lieu de 503** — la chaîne d'erreur était ré-emballée en `ErrInvalidInput` ; la cause est désormais conservée par un 2e `%w`.
- **Commentaire de `stats_canonical.go`** — il affirmait qu'`OffensiveConversion` / `DefensiveResistance` « restent nil » alors qu'ils sont calculés par `ComputeCombatYield` ; seul `MedalExploitScore` reste effectivement nil dans ce converter.
- **Bloc de doc mal placé dans `seed.go`** — il documentait `defaultCitationMappings` tout en surmontant `SeedMedalDefinitions`, dont il couvrait le `//nolint` par accident ; déplacé au-dessus de la fonction qu'il décrit, dans `seed_citation_data.go`.

### Ops

**Actions post-déploiement (requises)**

- **Backfill des objectifs, précédé d'une réinitialisation ciblée** — `markObjectiveDone` pose le bit `MBitObjectiveStats` pour TOUT match récupéré, y compris ceux n'ayant produit aucune ligne — le cas de tous les matchs Stockpile / Extraction / VIP sous la v7.2 — et `listCandidateMatchIDs` les exclut donc. Le SQL exact de réinitialisation figure dans le commentaire de tête de `cmd/backfill_objective_stats/main.go`. Les matchs synchronisés après le déploiement n'en ont pas besoin : la synchronisation native ne pose jamais ce bit.
- **Re-seed et recalcul complet des citations** — `levelup seed citation-mappings` (attendu : 10 insérées, 88 mises à jour) puis `levelup backfill --all --citations-recompute-all`. Le chemin incrémental `--citations` ne suffit **pas** : les matchs déjà traités portent une ligne sentinelle et ne seraient pas rejoués, ce qui laisserait les dix nouvelles citations à zéro sur tout l'historique. Les deux écrivent dans DuckDB — arrêter le serveur avant (un seul process writer par base, ADR 0013/0016).
- **`drop_arc_titles` s'exécute au démarrage sur toutes les bases joueur** — aucune donnée n'est perdue (la table était un miroir 1:1 d'`arc.title_slug`), mais le DDL s'exécute au premier démarrage suivant le déploiement.

**Divers**

- **Deux des dix nouvelles citations partent avec un visuel provisoire fait en interne** — `flag_captures` et `flag_steals` pointent des SVG bouche-trous. Le remplacement consiste à déposer les PNG définitifs dans `static/commendations/halo_infinite/`, à basculer `.svg` → `.png` dans les deux `ImagePath` et à re-seeder ; `TestCitationImagePaths_ExistOnDisk` échoue si l'extension bascule avant l'arrivée des fichiers.
- **La version applicative vient désormais du seul environnement d'exécution** — voir *Modifié* ; `scripts/deploy.sh` l'écrit dans `.env`.

### Supprimé

- **`arc_titles` (V721-09)** — la capacité d'arc multi-titres est retirée : step de migration `drop_arc_titles` (l'entrée historique `create_arc_titles_join` est conservée — c'est un enregistrement de `schema_migrations`, pas du code mort exécutable — avec une dépendance déclarée créateur → suppresseur et son `ApplyBackfill` retiré), `ArcTitlesRepo` et son implémentation, l'invariant `Create`, `creditTitlesFor` (les appelants retombent sur `[challenge.TitleSlug]`), `internal/prestige/cross_title.go` et les trois fichiers de tests dédiés. `order_audit_test.go` affirme désormais que la table est **absente**, et un garde-rail de Phase 2 interdit de réintroduire une agrégation entre titres. La règle et sa justification sont consignées dans le skill `arch-rules`.
- **`PrestigeRepo.GetLeaderboard(titleSlug=nil)`** — la branche entre titres n'avait aucun appelant de production (la page « Leaderboard PP » du front est un emplacement réservé qui ne récupère rien) et était de toute façon interdite par le garde-rail. Le paramètre passe de `*string` à `string` : la voie entre titres n'est plus exprimable à la compilation, et un slug vide est refusé par `prestige.ErrInvalidInput` au lieu d'être dégradé en « tous titres ».
- **`CountActiveParticipants`** — aucun appelant de production : une déclaration d'interface, une implémentation, deux bouchons de test et une étape du test de reprise retirés.
- **Colonne `weapons.name_fr` (V721-05)** — retirée du `CREATE` du registre dès la V72-06 et lue par plus personne depuis, la colonne subsistait pourtant sur les `metadata.duckdb` déjà migrées : DuckDB refuse `ALTER … DROP COLUMN` tant que la clé primaire ART (`title_slug` + `weapon_key`) existe. Nouveau step `purge_weapons_name_fr_column` (reconstruction CTAS-swap, `TargetMetadata`), ordonné après `add_weapon_registry` avec la dépendance déclarée dans `order_dependency_test.go`. Idempotent (sans effet quand la colonne a déjà disparu, quand la table est absente, et à la seconde exécution), protégé contre la perte (nombres de lignes comparés dans la transaction avant tout `DROP`), clé primaire composite recréée après le renommage. Le commentaire de non-DROP de `weapon_registry.go` pointe désormais vers la migration au lieu du backlog. **À ne pas confondre avec `weapon_labels.name_fr`**, bien vivante — c'est le 3e maillon du `COALESCE` du nom d'affichage, le filet de sécurité des identifiants d'armes qui n'ont pas encore de `weapon_key` dans le registre.

## [7.2.0] - 2026-07-25

> Version d'ajustement consolidant le « backlog Notion v7.2 » (items V72-01 à V72-34, branche `feat/v7.2-notion-batch`) : statistiques des modes à objectif de bout en bout, `api/openapi.yaml` désormais **généré** par Huma, éradication des fuites entre titres, lectures live Explorer via le vivier de jetons, fiabilisation des alertes Discord, et une vingtaine de correctifs UI/i18n. Résumé par domaine. **Des actions post-déploiement sont requises — voir *Ops*.**

### Ajouté (React / TypeScript)

- **Stats objectifs — 4 surfaces** — `MatchObjectivesSection` (section de scoreboard par équipe, une colonne par statistique du mode joué, ligne « Total équipe » agrégée à la lecture), bloc `objective_stats` de la Synthèse, `SquadObjectiveStatsPanel` (cumul escouade) et `TimeseriesObjectiveCard` (KPI de scope, délibérément préféré à des champs par match `omitempty`). Toutes doublement gatées (capability de titre `objective_stats` + data-driven), zéro code mort ; Halo 5 ne déclare pas la capability, les sections restent donc masquées.
- **Explorer — badges d'état live** — `ExplorerLiveStatus` (`ok` / `failed` / `no_auth` / `local_partial`) surfacé sur les 5 fetchs live, avec un badge discret par section (fin de la dégradation muette, plan A3).
- **Recherche gamertag — interrogation Xbox explicite** — `useGamertagSuggestions` gagne `liveResults` / `isLiveLoading` / `liveAttempted` / `triggerLiveSearch` ; bouton « Rechercher sur Xbox » dans `GamertagSearchInput` (Explorer) et `GamertagCombobox` (générique), i18n dans `common.toml` ; plus de résultats live périmés et état explicite « aucun résultat Xbox ».
- **Admin — synchronisation initiale d'un joueur** — carte sur `AdminSyncPage` (`GamertagCombobox` max=1, plafond optionnel, `AdminActionButton` suivi inline, `useRunInitialSync`, pastille du titre actif) plus une légende `SyncActionsHelp` documentant la portée des quatre actions de synchronisation (cycle forcé / manuelle globale / convergence / initiale).
- **Infobulles d'en-têtes de tableaux** — `SortableTh.tooltip` + `ColumnMeta.headerTooltip`, les deux familles de tableaux couvertes, contenu FR/EN aligné sur l'ADR 0006.
- **Légendes en pied de bloc** — `ChartCard.legend` + nouveau composant `ChartLegend` ; blocs informatifs migrés (les légendes interactives sont documentées comme restant sur le canvas).
- **Badge « En placement »** — variante `perf` de `PlacementPendingCell` sur Perf / ΔPerf dans les tableaux et sur les tuiles d'accueil, alimentée par les nouveaux champs `perf_placement_done/total` ; la colonne Note garde `placement_*`, et aucun zéro n'est jamais fabriqué.
- **Sessions** — graphe `SessionCareerXP` (XP par match + XP cumulée, miroir des Séries temporelles, gate data-driven) et bouton « Voir les synergies » dans l'en-tête L3 d'une session d'escouade.
- **Menu Escouade** — l'entrée L1 « Dynamique » manquante (`navL1Sections.tsx` + `common.nav.tab_dynamique`) ; la page, la route et l'i18n existaient déjà.
- **Match non synchronisé** — écran `PageUnavailable` dédié sur `match_not_found` (FR/EN), en remplacement de l'écran d'erreur générique.
- **Garde-rails de contrat** — `contract-surface.guard` (snapshot statique de `generated.ts` : 176 chemins / 522 schémas / 30 enums, disparition = rouge, morsure prouvée par mutation), `response-types.guard` durci (274 citations résolues, 20 réponses critiques ré-exportées), et un garde vitest verrouillant `generated.ts` sur `openapi.yaml` en CI.

### Ajouté (API Go)

- **Stats objectifs (V72-03)** — mapping figé sur 8 payloads réels `GetMatchStats` (CTF 11 champs, Zones 6 partagés Strongholds/KOTH, Oddball 6 ; KOTH = `ZonesStats` confirmé, colline discriminée par `StrongholdScoringTicks > 0`) ; table `match_objective_stats` créée **directement append-only** (séquence + `written_at` + vue `_latest` + index `match_id`, garde-rails ART étendus) ; `ExtractObjectiveStats` pur + `persistObjectiveStats` INSERT-only dans la transaction partagée, peuplé par `engine_fetch` et `engine_v2bridge` ; extracteur isolé dans le sous-package `sync/objective` (ratchet god-package). Fixtures anonymisées sous `internal/sync/testdata/objective_stats/`.
- **Capabilities objectifs — deux axes** — `CapMatchObjectiveStats = "match.objective.stats"` (axe serveur, gouverne le chemin de données ; `halo_infinite = supported`, `halo_5 = not_exposed`) et `CapObjectiveStats = "objective_stats"` (axe titre, gouverne l'affichage, miroité en TS `TITLE_CAPABILITIES` avec son garde-rail de parité).
- **CLI de backfill objectifs** — `cmd/backfill_objective_stats`, append-only via `persist.InsertObjectiveStats` ; candidats = matchs sans le bit `MBitObjectiveStats` (1<<23) et sans ligne `_latest`, bit posé systématiquement. Passage local : 5 656 lignes.
- **Citations d'objectif** — nouveau type de mapping `objective_stat` + loader `loadObjectiveStats` lisant `match_objective_stats_latest` (23 colonnes mappées, best-effort intégral) ; quatre citations basculées des awards vers les compteurs : `charge`→`zone_captures`, `got_you`→`flag_returns`, `stakeholder`→`zone_secures`, `flag_carrier_hunter`→`flag_carriers_killed`.
- **Live Explorer via le vivier de jetons** — ordre de résolution session fraîche stricte → profil → **vivier** (`PolicyAnyPublic`), WARN structuré + compteurs expvar ; validé de bout en bout sur une cible dont le jeton de rafraîchissement est mort (carrière, identité, médailles et saisons servies à l'identique d'un jeton sain).
- **Synchronisation initiale admin** — `POST /admin/actions/initial-sync/run {player_slug, title_slug?, max_matches?}` → `RunPlayerInitialSync` (miroir RunFull de `RunPlayerConvergence`, type de job distinct `JobTypeAdminInitialSync` passant par le vivier de jetons ADR 0023, `resolveInitialMaxMatches` borné 1..2000), mêmes 400/409/503 que la convergence.
- **Notification de médaille inédite** — catégorie `medal_first_earned` : diff des totaux de médailles après synchronisation, amorçage silencieux au démarrage à froid, récapitulatif au-delà de 3 médailles, noms FR/EN, déduplication Discord par agrégation.
- **Catégories de médailles Halo 5** — résolveur à la lecture, miroir de Halo Infinite : 215 médailles en 11 catégories sous les 4 super-sections (0 non classée), sans re-seed ni backfill ; garde-rail de complétude et liste d'autorisation catégorie→super-section.
- **Noms d'armes par titre** — `weapon_names.toml` par titre (29 Infinite / 55 Halo 5), loader validé, amorçage au démarrage de `weapon_name_labels`, résolveur `weapon_id` → `weapon_key` → `{en, fr}` ; deux garde-rails (complétude registre↔TOML, anciennes sources interdites dans le résolveur).
- **Signal de placement de la performance** — `perf_placement_done/total` (nullable, `omitempty`) calculés par l'unique `computePerfPlacements` partagé (chaîne via `GetPerformanceChain`, éligibilité miroir du batch perf, renseignés uniquement si `1 ≤ taille de chaîne ≤ seuil` et si le match n'a pas de `perf_score`), indépendants de l'état LUSR/CSR.
- **XP de carrière sur les Sessions** — `CareerXPEstimated` sur `SessionDetailMatchRow`, miroir exact du calcul des Séries temporelles, gaté par `games.ProvidesCareerXPEstimate` / `CareerXPErasFor`.
- **Notification Discord de fin de cycle** — `scheduler/auto_sync_notify.go` : `notifyDiscordSyncCycle` câblé sur le tick périodique du planificateur (bascule existante `discord_notify_sync`, sans effet sans webhook ou sans nouveau match), `mergeCycleNewMatchPlayers` fusionnant les joueurs du moteur V2 et ceux du live/filet, dédupliqués par gamertag ; garde-rail de relais coach intact.

### Modifié

- **`api/openapi.yaml` est désormais GÉNÉRÉ (V72-01)** — `make openapi-gen` rend le document Huma partagé en trois passes (chemins serveur, retrait des wrappers opaques, fusion JSON Merge Patch du fragment manuel) avec une sérialisation déterministe et un vrai OpenAPI 3.1. `api/openapi_manual_fragment.yaml` est versionné (9 routes chi brut, 15 `RawBody`, erreurs et descriptions d'opération, 55 schémas non dérivables ; le fragment est prioritaire). Les golden `TestOpenAPIYAMLIsUpToDate` et `TestManualFragmentPathsSurviveGeneration` remplacent le test de dérive supprimé. Diff sémantique vs la baseline H0 : 597 ajouts, 16 pertes toutes inventoriées (yaml périmé), 530 noms de schémas inchangés. **Ne jamais éditer `openapi.yaml` à la main** — éditer le handler/DTO Go, ou le fragment.
- **Document OpenAPI partagé sur les 74 points de montage Huma** — `NewAPI` variadique + `WithSharedDoc(cfg, docPrefix)` (le legacy est inchangé sans l'option), préfixes absolus au point de composition, `MarkRequestBodyOptional` résolvant local→absolu, hook anti-collision `OnOperationRegistered`, test de fidélité `TestSharedOpenAPIDocCoversAllHumaRoutes`.
- **Métadonnées d'opération sur les 204 routes Huma** — helper `humacore.Op` (operationID / summary / tags), parité verbatim avec l'ancien yaml (159 exactes, 45 supplémentées documentées), gate `openapi_operation_metadata_test`.
- **Sémantique portable des DTOs en tags Huma** — 19 descriptions, 11 enums et 5 valeurs par défaut portées par 10 types domaine ; gate `openapi_schema_semantics_test` (35 sémantiques vérifiées, 0 perte hors inventaire fermé).
- **Modèle d'erreur unifié** — un seul type Go porté par `humacore.apiError`, enrichi de `Details any` + `FieldErrors []FieldError` (les deux `omitempty`) → contrat runtime `{code, message, retryable}` inchangé sur 458 points d'appel ; `ApiErrorSchema` / `FieldErrorSchema` abandonnés au profit de `ApiError` / `FieldError`.
- **Routes `groups` migrées en Huma typé** — les 7 routes quittent le `writeJSON` manuel / chi brut pour le document partagé (`RawBody` + décodage maison préservant le 400 `invalid_body`), contrat JSON runtime identique, zéro assertion de test modifiée ; `Group` / `GroupMember` dérivés fidèlement (enum `Role`, `members` jamais nil à la source).
- **Étanchéité entre titres (V72-29)** — `useCapabilityStrict` (fail-closed) sur les portes de synthèse des bandeaux ; `titleSlug` ajouté en 2e segment de toutes les fabriques de clés de requête par joueur (48 clés, 27 fichiers de points d'appel, invalidations par préfixe préservées) avec un garde-rail de complétude des clés et un garde-rail anti fail-open `spartan_customizer` ; caches serveur keyés par titre (`HomeMatchesCache`, `CachedRecentMatchesProvider`, `seasonEntries`) ; `CareerLiveCache` keyé `(xuid, titleSlug)` ; store d'apparence re-keyé `titre::joueur` (migration v3 avec réinitialisation), couleurs d'emblème et de bannière stockées séparément.
- **Course de bascule de titre (V72-29bis)** — le middleware Go fait l'écho de `X-LevelUp-Title-Resolved` sur chaque réponse (exposé en CORS) ; le client rejette toute réponse dont l'écho diverge du titre actif (`title_mismatch`, limité aux GET/HEAD — les mutations se contentent d'un avertissement, en anti double-soumission) ; `applyActiveTitle` annule **avant** le `POST /session/context`, valide le slug après confirmation, puis vide et ré-amorce, le refetch de focus du bootstrap étant neutralisé pendant la bascule.
- **Recherche gamertag** — nouveau paramètre `live` sur l'endpoint (`ctxkeys.WithGamertagLiveSearch` gatant `LiveFallbackGamertagSearch`) ; **tous les appelants sont en `live=0` par défaut** (local seul, ~200 ms), l'interrogation Xbox devenant une action explicite — aucune latence surprise nulle part, un seul point d'armement.
- **Sunburst des frags** — grenades ventilées par famille (fragmentation / plasma / dynamo / éclats) réconciliées avec le total natif ; `mechanic_kills` retranché des classes d'armes, ce qui met fin au double comptage Halo 5 (un frag au corps-à-corps en tenant une arme comptait deux fois). La somme des arcs égale désormais le total sur Halo 5 ; la liste « Frags par arme » est inchangée.
- **Vue de match** — le repli LIVE disparaît : `GetMatchView` renvoie un 404 typé `match_not_found` dès que le match est absent du substrat local (voir *Supprimé*) ; le contrat openapi préexistant est inchangé.
- **`mode_name_tr` centralisé** — 6 copies convergées vers `duckdb/mode_name_tr.go` avec un garde-rail à liste d'autorisation vide ; deux erreurs auparavant avalées sont désormais loguées. Les sous-titres de composition d'escouade reçoivent leurs modes en FR depuis l'API (`ModeTranslatorFR` injecté dans le provider, `analysis.NormalizeModeLabel` pour les libellés composés) et leurs playlists en FR résolues par `playlist_id` (id > `name_fr` > EN).
- **Formulation française** — « Lobby » → « Partie », les axes « OC / DR » → « Rendement / Résistance » (EN « Yield / Resistance »), « Net score cumulé » → « Solde frags − morts cumulé », et la description FR de la médaille Méganaute corrigée par une migration idempotente (la localisation officielle Waypoint est défectueuse).
- **Tri de LeaderboardBlock** — migré vers le `SortableTh` partagé (13 en-têtes, `aria-sort` gagné), exemption datée retirée ; garde-rail AST bidirectionnel de parité entre `registry.go` (Go) et `TITLE_CAPABILITIES` (TS), avec liste d'autorisation datée pour `weapon_kills`.

### Corrigé

- **Stats objectifs sur les matchs live** — le watcher dérive ses options de `DefaultSyncOptions` et un garde-rail par réflexion interdit d'oublier un drapeau d'extraction ; sans cela, la fonctionnalité serait restée vide sur les matchs fraîchement synchronisés.
- **Invalidation du cache Accueil** — keyée sur les vrais `(xuid, titre)` de la base joueur ; elle était sans effet, keyée sur le slug du joueur.
- **XUID de bots** — `cleanXUID` traite la forme canonique `bid(x.y)` sur le chemin objectifs **et** PvE (le contrat des chiffres nus est préservé).
- **Instantané des médailles** — `rows.Err` vérifié ; un ensemble invalide amorce désormais en silence au lieu d'émettre de fausses notifications.
- **Explorer** — `navigate(..., { replace: true })` à la sélection de mode/cible (fini l'empilement d'historique à chaque clic) ; axe horizontal rétabli sur le graphe « Écart de frags cumulé » (Relations inchangé) plus un état explicite « aucun match en commun » ; le bouton de repli du bandeau de briefing ne casse plus la mise en page avec le libellé long, et son aria reprend le vocabulaire du libellé visible.
- **Notifications** — noms de rang de carrière traduits par id (`RankLabelResolver`), paramètres `gap` / `current_mu` / `next_tier_mu` arrondis par défense.
- **Page Carrière** — blocs Classements et Évolution LUSR/CSR alignés en hauteur (`h-full` + fluid).
- **Menu déroulant d'escouade** — largeur minimale du popover et sous-titre sur deux lignes ; clés React composites sur les listes de joueurs (XUID Halo 5 vides et dupliqués).
- **Médailles fantômes Halo 5** — 3 `medal_name_id` gagnés en partie mais absents du catalogue officiel comme de halopedia (contenu coupé/bêta) exclus de la page Médailles par une liste datée ; les données sous-jacentes sont conservées.
- **Éligibilité au placement de la performance** — alignée sur le batch (`start_time`) ; top 2 des playlists résolu par id.
- **Lecture des erreurs côté front** — le front lisait un `status.error.message` inexistant côté serveur ; bascule vers `error_detail` / `error_code`, avec gardes de nullabilité. Les corps sont désormais déclarés sur les 7 réponses 201/202 et 4 `requestBody` manquants ont été ajoutés.
- **Tri des escouades** — `scoreSquad` compare les deux côtés normalisés ; les libellés composés résiduels ne cassent plus le tri en silence.

### Ops

**Actions post-déploiement (requises)**

- **Backfill des objectifs** — exécuter `cmd/backfill_objective_stats` en production, serveur arrêté. Sans lui, les statistiques d'objectif ne couvrent que les matchs synchronisés après le déploiement.
- **Re-seed et recalcul des citations** — `levelup seed citation-mappings` puis `levelup backfill --all --citations-recompute-all`. Les quatre citations d'objectif sont recalculées depuis `match_objective_stats` : rien n'est perdu, mais leurs valeurs sont révisées (source : awards → compteurs).
- **Contributeurs** — `api/openapi.yaml` est généré : lancer `make openapi-gen` puis `make generate-types` ; `make openapi-check` échoue en cas de dérive.

**Divers**

- **Alertes disque — anti-rafale persistant** — `DiskWatchState` persisté hors DuckDB (JSON atomique, `PathResolver.DiskWatchStatePath()` = `data/global/admin_state/disk_watch_state.json`, survit au recréation du conteneur grâce au montage lié de `data/`). L'entrée en alerte, l'aggravation et l'unique notification de rétablissement survivent désormais aux redémarrages ; le rappel périodique en dépassement stable a été retiré.
- **Version applicative bakée dans le binaire** — `build.args.VERSION` dans `docker-compose.yml` + `scripts/deploy.sh` calculant et exportant `LEVELUP_APP_VERSION` **avant** le build. Les releases ne dépendent plus de l'environnement d'exécution — cause racine des notifications de version manquées en v7.0.0 / v7.1.0, qui sortaient tôt sur `AppVersion == "dev"`.
- **Dependabot** — #65 (postcss 8.5.16 → 8.5.23, dépendance de développement) mergée, #51 (actions/checkout) fermée.

### Supprimé

- **Repli LIVE de la vue de match** — toute la chaîne supprimée avec ses tests et ses imports : `tryCanonicalMatchView`, les champs `dataAdapter` / `viewerGamertag` et leurs setters `With*`, `LoadMatchDetail` sur `games.TitleDataAdapter` et ses 3 implémentations, le fichier Halo 5 `mapping_carnage_detail.go`, `enrichCommendations` (les totaux à vie sont conservés), `ctxkeys.WithViewerGamertag`, les types canoniques `MatchDetail` / `Commendation`, ainsi que le `WithRankedClassifier` orphelin et le chargement de `ranked_hoppers.toml` au démarrage.
- **Code mort** — `queryKeys.player()` (0 appelant), package `weaponregistry` (0 import), `CareerPage` et `CareerTopMatchesTable` avec leurs tests (non routés), le repli `name_fr` inventé du registre d'armes, et le test de dérive OpenAPI avec ses helpers (supplanté par les golden).

## [7.1.0] - 2026-07-24

> Version d'ajustement consolidant le travail du « backlog v7.1 » plus les chantiers mergés sur `main` depuis le tag v7.0.0 (Intensité en profil médian, Médailles Carrière, Dynamique d'escouade, différentiel FDA attendu, quick wins accueil/scoreboard, diagnostic d'apparence admin). Résumé par domaine.

### Ajouté (React / TypeScript)

- **Escouade — onglet Dynamique** — nouvel onglet `/squad/dynamique` regroupant les sections intensité, rendement/résistance et engagement. L'intensité passe d'une heatmap match × phase à un profil médian de part de frags par phase avec une enveloppe interquartile P25–P75 (`lib/charts/phaseProfile`) ; Rendement et Résistance séparés en deux graphes multi-séries par joueur (`buildSquadEfficiencyMultiOption`) ; balance des dégâts en vies du titre (`netLives`, 225 Infinite / 115 H5) sur Sessions et Dynamique via le générique `lib/charts/cumulativeSeries` ; graphes d'écart d'engagement cumulé (`TimeseriesEngagementGapTrend`, `SquadEngagementGapChart`, `SessionEngagementCumulative`).
- **Objectifs d'escouade (défis)** — boucle UI complète : libellés localisés, retour au moment de rejoindre, `SquadProgressList` par membre, abandon/suppression (confirmation en 2 clics), cycle de vie (expiration selon la cadence du template). « Cap d'escouade » renommé « Objectifs d'escouade » ; ~40 libellés migrés vers le manifest `squad.toml` (`[squad.focus.*]`, interpolation ICU, ADR 0003).
- **Carrière — page Médailles** — nouvelle sous-page `/career/medals` sur le modèle des Citations : catalogue complet des médailles du titre y compris celles jamais obtenues, regroupées super-section → catégorie (taxonomie SpartanRecord), filtre toutes/obtenues/non-obtenues et trois tris côté client ; multi-titre (pastille de rareté Halo Infinite, regroupement générique ailleurs).
- **Carrière — XP estimée** — courbe d'XP cumulée + XP par match sur les Séries temporelles, gated par capability (`analytics.career_xp_estimate`), tooltip méthodologique.
- **Explorer — face-à-face** — « Sur XX matchs joués ensemble » ajoute des donuts de taux de victoire (ensemble / face à lui, donuts Relations réutilisés) et un graphe d'écart de frags cumulé par rapport à la cible ; toggle de synthèse repliable persistant (`explorerPrefsStore`).
- **Graphes FDA attendu** — `TimeseriesFdaGapTrend`, `SessionFdaGapCumulative`, `SquadFdaGapCumulativeCard` par membre ; une fine courbe de FDA attendu par match ajoutée sur le graphe d'écart (axe partagé) ; helper canonique `divergentZeroGradient` (deux copies inline migrées + garde-rail).
- **Accueil / Synthèse** — date d'obtention du pic sur les cartes meilleur LUSR/CSR ; carte KPI de plus longue série de défaites.
- **Scoreboard** — couleurs d'identité par équipe + logos d'équipe (data-driven, `/titles/{slug}/teams/{team_id}.png`), largeur de colonne joueur commune.
- **Colonne Halo Waypoint** — deuxième colonne d'action optionnelle sur les listes de matchs (logo conscient du thème).
- **Médias — rôles des pistes audio par joueur** — modale engrenage dans la galerie du joueur pour déclarer les rôles voix/jeu/autres par piste (manuel > auto NNLS), FR/EN.
- **Tableaux triables** — 16 tableaux rendus triables (activation TanStack sur les 4 consommateurs `ExplorerMatchesTable`, `SortableTh` partagé sur 8 tables Carrière/Admin avec garde-rail anti-redéfinition, en-têtes cliquables de la vue match, `SortingFn<T>` générique).
- **Admin — diagnostic d'apparence Spartan** — panneau par joueur (onglet Données) avec logique pure `appearanceDiagDisplay` (verdict → badge de statut + clés i18n), mutation au clic et CTA de reconnexion vers le SSO existant.

### Ajouté (API Go)

- **Estimation d'XP de carrière** — `analysis.xp_estimate` pure (multiplicateur d'era × personal_score, eras versionnées en TOML : ×1 avant 2025-11-18, ×2 après), champ additif `career_xp_estimated` sur `TimeseriesMatchRow`, capability opt-in `analytics.career_xp_estimate` (Halo Infinite) ; calibrée à ~98,9 % sur données réelles.
- **Path to Hero title-agnostic** — libellé du rang max résolu côté serveur (source du titre → sommet du catalogue de rangs → repli générique), transporté dans `HeroProgress` (`max_rank_name_fr/en`) ; corrige la ligne-repère XP Halo 5 (9,3 M → 50 M / SR152).
- **FDA attendu** — `analysis.ExpectedFDA` / `FDADiff` (gardes NaN/Inf), `CapExpectedStats` (Halo Infinite seul), `MatchParticipant.KillsExpected/DeathsExpected` canoniques, batch d'assistances attendues par mode + résolveur par membre ; garde-rail archlint `no_inline_expected_fda`.
- **Véhicules & Vol à la tire Halo 5** — lecture scopée de `match_commendations` (PK naturelle, `INSERT OR IGNORE` → `SUM` exact), résolution bilingue des 9 commendations « Destructeur » + « Grand Theft », capability `commendations.native` ; libellé hijack par titre (« Dépositaire » Infinite / « Vol à la tire » H5).
- **Composition exacte d'escouade** — prédicat de composition exacte centralisé (`filterExactComposition`, pool = amis + top-teammates) appliqué aux trois maillons d'intersection (`GetPage`, en-tête briefing, anti-join Q42) ; garde-rail grep `no_raw_squad_intersection`. Compositions résolues par le XUID absolu du joueur courant (`SquadContext`, `findSquadByRoster` clé-xuid) ; backfill append-only `levelup backfill-squad-creators` pour les escouades legacy sans créateur persisté.
- **Ordre chronologique des graphes d'escouade** — `computeMapBreakdown` calcule l'ordre de première apparition côté serveur (pattern heatmap, tie-break `mapUI` déterministe) ; le front ne re-trie plus.
- **Cycle de vie des défis d'escouade (Go)** — `SquadChallengeView` (libellé + participants), `DELETE /squad-challenges/{id}` → `AbandonSquadChallenge` (`archived_at` nullable, UPDATE non indexé, sûr vis-à-vis d'ART), archivage en cascade à la suppression de l'escouade, expiration selon la cadence du template.
- **Season pass** — signal brut `premium_owned` (`state.IsOwned`, non dilué) exposé pour un badge Premium fiable ; locale côté serveur pour les Défis et le Battle Pass (colonne locale de `challenge_snapshots` + locale dans la clé de dédup, migration append-only ; `preferEN` threadé dans les builders Battle Pass).

### Modifié

- **Segment de langue dans l'URL** — la langue active est désormais un segment de route `{-$lang}` (mécanisme déjà livré mais dormant), donc les liens partagés conservent leur langue.
- **Titres d'onglet navigateur** — mécanisme unique `resolvePageTitle` conscient de la locale, en remplacement de l'approche concurrente `__root` vs effets locaux.
- **Formulation française** — passe de purge des anglicismes avec un garde-rail i18n (backstop grep) interdisant les anciens littéraux.
- **Légendes de graphe** — légende « Outils de destruction » centrée sous le graphe ; étiquettes de pourcentage sur les segments et les légendes ; hauteurs de graphe alignées sur Synthèse, Sessions et Escouade.
- **Scoreboard** — noms d'équipe Halo 5 dédupliqués (`labelHasTeamWord`) ; le départage MVP/LVP exclut les kills de mécanique (assassinat / charge spartane / coup au sol) côté serveur et client.
- **Vue match** — colonnes assassinat/coup au sol/charge spartane gated par `useCapability('native_kill_mechanics')` (absente sur Infinite, où elles sont stockées à `0`, pas `null`).

### Corrigé

- **Citations (données)** — les « Éliminations Firefight » comptent désormais les victoires Firefight (`compute_wins_firefight`, paliers 5/10/15/25/50) ; kills de grenade restaurés ; « Virée sur la route » remappée sur la médaille Écrasement (`221693153`) ; « Défenseur du drapeau » désactivée (aucun award ne la mesure) ; requête stats PvE corrigée (`total_enemy_kills`, pas la colonne inexistante `total_kills`) ; le recompute-force recrée désormais `match_citations` via le chemin append-only (`EnsureMatchCitationsAppendOnly`, ADR 0026), plus le schéma legacy 3 colonnes.
- **Mécaniques de combat Halo 5 (données)** — backfill one-shot ciblé (`backfill-h5-kill-mechanics`) des lignes `match_participants` écrites à zéro avant l'activation du mapper (2 742 carnages, 4 990 lignes sur 1 883 matchs).
- **Escouade** — le bouton « Proposer des défis » n'avale plus son erreur (toast d'erreur côté front, `slog.ErrorContext` sur la branche 500 auparavant masquée, sur les routes prestige).

### Ops

- **Déploiement — purge Docker réelle** — cause racine de la saturation VPS du 23/07 : `--keep-storage` déprécié (Docker 29) remappé silencieusement vers un plancher → prunes no-op. Fix : plafond réel `--max-used-space`, échecs loggés (sans masquage ni abort après bascule), `image prune --filter until=24h` (garde N-1 pour rollback jour-même), garde pré-build < 10 Go, unités systemd quotidiennes versionnées (installation VPS manuelle, pas de daemon cron).

### Supprimé

- **Code mort** — builder `winRateVsHistoryChart` (0 caller) supprimé avec sa clé i18n orpheline ; le builder d'efficacité d'escouade 1-joueur + son toggle/légende footer supprimés (supplantés par les graphes multi-joueurs).

## [7.0.0] - 2026-07-23

> Entrée consolidée regroupant le travail livré depuis le 2026-05-02 — auparavant étiquetée « Non publié » en attendant le tag ; déployée en prod sous le tag git `v7.0.0` le 2026-07-23. Résumé par domaine, pas commit par commit. *Note de numérotation : une entrée `[7.0.0]` plus ancienne et sans rapport, issue de l'app Python/Streamlit pré-migration (2026-04-12), existe déjà plus bas dans ce journal — conservée telle quelle pour la continuité historique ; les deux étiquettes `7.0.0` désignent des produits différents (Python vs la stack Go/React actuelle), pas une re-publication.*

### Ajouté (React / TypeScript)

- **Page Sessions — refonte** — refonte UX complète : graphes F/D/A par match et par minute, score de performance par tier, radar F/D/A, nuage TC/RD et engagement par match avec axes explicites et bandes de sous-palier ; drawer de comparaison A/B avec échelles partagées ; métriques en vue solo (Taux de victoire, KDR, kills/match, delta de rang) ; fenêtre de session adaptative ; les sessions d'un seul match ne sont plus listées.
- **Explorer — profils de combat & rivalités** — profil de combat en live (lecture seule) de n'importe quel joueur non suivi (rang de carrière + grade Spartan, graphes de cadence, cache court) ; métriques de dominance et rencontres issues de l'historique partagé ; export CSV ; filtres en cascade sur cinq dimensions ; barres de matchs par saison avec badge rang CSR ; recherche partielle par ID de match.
- **Explorer — briefing V2** — ajustements du briefing rétrospectif (mode Matchs) : la carte de classement est scindée **par type de rating** (CSR / LUSR), chacun affiché en progression de paliers connus (ex. `Or II → Or VI`) plus la moyenne de points par match — plus aucun cumul brut ; nouvelles cartes **Séries** (meilleure série de victoires / pire série de défaites sur tout le scope filtré) et **Moments forts** (compteurs de dominance) ; carte contexte **solo/escouade conditionnelle** (affichée uniquement quand les deux sous-groupes sont pertinents) ; les deltas `vs habituel` sont masqués quand le scope = tout l'historique (ils réapparaissent dès qu'un filtre le rétrécit), avec les dimensions du plein historique triées par taux de victoire ; en-têtes de cartes-sections unifiés ; les plages de dates incluent désormais l'année ; la dimension playlist est renommée `Par sélection`. Cela remplace l'ancien bloc `attendu vs réel` (probabilité de victoire pré-match), retiré car non fiable.
- **Explorer — briefing V3 (compaction)** — le bandeau de briefing (mode Matchs) est compacté pour faire remonter le tableau de résultats au-dessus de la ligne de flottaison : **Classement** et **Séries** deviennent des tuiles KPI du socle, la tendance du taux de victoire devient une micro-courbe nue dans la tuile **Taux de victoire**, le contexte solo/escouade est fusionné dans la carte `Par contexte` de la grille `Par…`, les **Moments forts** deviennent une bande de pastilles nue, et la frise des résultats est retirée ; tooltips de légende `(i)` sur les tuiles, les cartes `Par…` et la bande ; le FDA net est coloré sur toutes les surfaces du bandeau.
- **Explorer — briefing V4** — refonte post-revue du bandeau (mode Matchs) : le module **Classement** est recalculé **par chaîne de playlist** (une ligne par chaîne `(type, playlist_group)`, jamais de flèche inter-chaînes) et quitte le socle de tuiles pour une 4ᵉ colonne scindée sous `Par contexte` ; les tuiles du socle sont refondues autour de la tuile hero **Taux de victoire** (`OutcomeBar` + V-D-N + tooltip des 4 issues) avec **Perf colorée**, **Durée totale**, **Pic FDA**, et une **cascade** de tuiles conditionnelles par priorité (Meilleure série > Pic rang > Pic MMR, au plus deux sur trois, jamais plus de huit tuiles) ; la sparkline de tendance est retirée ; les tooltips `(i)` sont désormais rendus via un **portal** et ne sont plus rognés par l'`overflow-hidden` des tuiles ; le tableau de résultats surligne le **meilleur/pire par colonne clé** (MVP/LVP, style du scoreboard réutilisé) et resserre le padding des cellules.
- **Explorer — briefing V5** — finitions post-revue du bandeau (mode Matchs) : les tuiles **FDA** et **Perf** deviennent des triptyques **min · moyenne · max** (bornes calculées côté serveur, la moyenne mise en avant colorée par le FDA net / le palier de perf), absorbant et supprimant la tuile autonome **Pic FDA** ; la cascade conditionnelle affiche désormais les **trois** tuiles présentes (Séries marquantes, Pic rang, Pic MMR — Pic MMR de nouveau visible, plafond à huit) ; le **Classement** rejoint `Par…` / `Par contexte` en sibling sur une seule rangée auto-fit (plus de 4ᵉ colonne empilée) ; le tableau de résultats surligne désormais le **décile haut / bas** (p90/p10 sur tout le scope chargé) par colonne clé en teinte plus douce au lieu d'un meilleur/pire unique, et les **colonnes numériques sont alignées à droite** (en-tête et cellules ; le texte reste à gauche) ; chaque tuile KPI porte un **accent** (jeton neutre sans sentiment), les valeurs de première ligne sont **centrées**, le compteur redondant « N matchs » est retiré et l'**export CSV déplacé sous le tableau** ; **Séries** est renommé **Séries marquantes**, et les compteurs de dimension/contexte perdent le mot « matchs » (conservé en survol).
- **Explorer — briefing V6** — finitions post-revue du bandeau (mode Matchs) : le surlignage par décile du tableau (MVP/LVP) porte désormais sur le **MMR d'équipe** (plus haut = meilleur) au lieu de la colonne Score (seul son surlignage part ; la colonne Score reste affichée) ; les bornes min/max des triptyques **FDA** et **Perf** deviennent plus lisibles (contraste plein `text-foreground`, un peu plus grandes) tandis que la moyenne colorée reste dominante ; tous les tooltips du bandeau sont réécrits en registre **factuel et impersonnel** (sans vouvoiement ; le triptyque se lit « plus bas · moyen · plus haut ») ; la tuile **Séries marquantes** est rendue ~10 % plus large et **Pic MMR** ~10 % plus étroite (socle flex, sans trou quand des tuiles conditionnelles sont absentes).
- **Compare / Face-à-face** — page dédiée avec mode miroir 3 joueurs (B vs A vs C), rang de carrière lisible + CSR all-time pour les joueurs non-locaux, stats et badges de rencontre.
- **Citations** — page dédiée avec score composite, badges LUSR/CSR et `CitationProgressRing`.
- **Ascension** — profil joueur V3 (radar, badge de style, composantes LUSR, panneau de leviers), détection de patterns comportementaux (tilt / fatigue / plateau / plafond), grille de contexte (par mode/carte/escouade), suivi de campagne avec modale de démarrage, layout 2 onglets.
- **Objectifs / Prestige** — défis + défis d'escouade (collectifs / compétitifs), arcs narratifs (création libre, presets, suppression, bonus de complétion), mode guidé/piloté par le coach, leaderboard PP.
- **Coach d'escouade** — strip d'orientation d'escouade, biais du pool de défis par axes de performance, `CoachFocusCard` (« cap du moment ») avec signal soft-négatif.
- **Classement mondial** — classement CSR mondial enrichi de stats natives par joueur, multi-saisons avec indicateur de tendance inter-saison, joueurs locaux remontés en tête.
- **Médias — lecteur HLS** — lecture des clips dans le navigateur (`hls.js`) avec sélecteur de piste audio (jeu / voix / mix complet) ; modale de réassociation manuelle `MediaMatchPicker` (fenêtre ±15 / ±60 / ±180 min, miniature de carte, lobby par équipe, badge de résultat) appelant `POST /players/{slug}/media/associate`.
- **Dashboard admin** — UI de monitoring complète (cycles de sync + sparklines de tendance, convergence, invariants d'intégrité des données, santé des tokens, attribution des appels API Halo par joueur, collecteur d'erreurs récurrentes, logs, perf).
- **Paramètres — onglet Sauvegarde** — statut des snapshots restic, déclenchement manuel, contrôle d'intégrité par base.
- **CSR / saisons** — sélecteur de saison CSR + saisons disponibles, seuils de placement dynamiques, badges classés, pastilles de saison avec repli cascade-aware.

### Ajouté (API Go)

- **CSR par match & par playlist** — `GetPlaylistCsr`, CSR par match via RankRecap, `season_id` + `is_ranked` à l'écriture, seuils de placement dynamiques par saison, référence autoritative des playlists classées, distribution automatique du CSR des coéquipiers, CLI `backfill-csr-history`.
- **LUSR v2 (TrueSkill2)** — `internal/analysis/skill_v2/` graphe de facteurs + expectation propagation, pondération par temps joué, ordre des abandons, probabilité de victoire pré-match, calibration des paliers, protections anti-volatilité ; mode shadow puis canonical, avec replay offline et outillage de ré-estimation des hyperparamètres par lot.
- **Classement CSR mondial** — scraper Halo Waypoint, enrichissement `world_player_season_stats` (append-only), agrégateur multi-tokens, cron dédié + header provider, CLI de backfill.
- **Coach advisor & coach d'escouade** — orchestration génération/acceptation des propositions (ADR 0020/0028), hook post-sync, endpoints HTTP, orientation d'escouade + biais du pool de défis.
- **Sauvegarde / restauration** — `pkg/duckdbbackup` scheduler restic générique + adaptateur LevelUp, `cmd/restore` restauration à une date, logging structuré.
- **Sync convergent** — résolution autonome des noms d'assets au primary write, filet hebdomadaire pour la traîne, cron de rafraîchissement du catalogue in-cycle, gate de déduplication cross-source, gate d'invariants de qualité des données.
- **Timeline de match / T0** — `MatchTimeline` + `ComputeT0`, vraie durée de gameplay (décompte pré-partie soustrait), câblage `CorrectEvents`/`CorrectImpactEvents`, re-normalisation TZ de `first_joined_time`/`last_leave_time`.
- **Succès (Xbox)** — CLI `sync-achievements` + `RunAchievementsOnly`, service de merge cross-DB, handler HTTP, filtre par catégorie.
- **Contrôle d'accès** — ownership joueur multi-user + middleware `RequirePlayerOwnership` (ADR 0029), verrouillage d'instance, gating « page indisponible » avec `apiErrorCode`.
- **Observabilité** — `event_id` propagé à tous les flows sync/auth/watcher, métriques de concurrence expvar, invariants d'intégrité des données, endpoints de diagnostic admin.
- **DTO briefing Explorer — classement par type & nouvelles sections** — `ExplorerBriefingRanked` refondu pour émettre un `ExplorerBriefingRankedKind` par type de rating (paliers début/fin, flags de placement, points par match) au lieu d'un cumul brut ; champ additif `KPIStats.RankDeltas []RankDelta` exposant les buckets par `RatingType` existants ; nouveaux blocs `ExplorerBriefingContextSplit` (solo/escouade), `ExplorerBriefingStreaks` et `ExplorerBriefingDominance` ; re-tri des dimensions par taux de victoire en plein historique. Le calcul `expected_win_prob` et ses champs DTO ont été retirés. Le champ `outcome_sequence` et son type `ExplorerBriefingOutcome` ont été retirés du DTO de briefing (la frise front a été retirée en V3).
- **DTO briefing Explorer — classement par chaîne & agrégats du socle (V4)** — `ExplorerBriefingRankedKind` gagne `playlist_group` ; le classement est recalculé par chaîne `(rating_type, playlist_group)` via l'algo pur `analysis.ComputeRankProgressionByChain` (variation nette du rating par chaîne, co-signée avec la progression de paliers), en remplacement du bucket cross-chaînes `KPIStats.RankDeltas` (désormais retiré). Le sous-DTO `trend` (`ExplorerBriefingTrend`/`...TrendPoint`) est retiré ; `ExplorerBriefingScope` gagne `total_duration_seconds`, `peak_kda`, `peak_team_mmr` et `peak_ranks` (meilleur palier atteint par système de rating, via `analysis.CSRTierOrdinal`).
- **DTO briefing Explorer — agrégats Min/Max du scope (V5)** — `ExplorerBriefingScope` gagne `min_kda`, `min_perf` et `max_perf` (`*float64`, `omitempty`), calculés en mémoire par les helpers de service symétriques `minScopeFloat`/`maxScopeFloat` sur les `KDA`/`PerformanceScore` par match DÉJÀ scannés (aucun SQL neuf, aucune migration) ; ils alimentent les triptyques FDA et Perf min·moy·max du front, aux côtés des `kda`/`avg_perf`/`peak_kda` existants.
- **Briefing Explorer — chaînes de classement pertinentes (V6)** — le module Classement ne liste plus toutes les chaînes : le service ne garde que les chaînes d'au moins `MinRankedChainMatches` (= `MinDimensionGroupMatches`, 10) matchs, plafonnées aux `RankedChainMaxCount` (3) les plus jouées (`selectTopByMatches`, restituées en ordre canonique), avec un **fallback** conservant la chaîne principale (type de rating majoritaire) quand aucune n'atteint le seuil — en miroir de la politique top/flop des dimensions. Filtrage en mémoire sur l'algo pur inchangé `analysis.ComputeRankProgressionByChain` ; la forme du DTO `ExplorerBriefingRanked` est inchangée (il émet simplement moins d'entrées).

### Modifié

- **Auth** — provider SISU par défaut (MSAL retiré de l'UI) ; `MultiUserTokenStore` source unique des identifiants (ADR 0023), avec détection de refresh-token mort, bannière de reconnexion et mot de passe opt-in pour re-login SSO rapide.
- **Sûreté des écritures DuckDB** — tables critiques migrées en append-only / INSERT-only pour éviter le bug de corruption ART (`match_skill_rank`, `match_csrs`, `player_csr_snapshots`, `pve_match_stats`) ; provider de base partagée (B-swap) activé par défaut.
- **Pool de tokens** — honore `Retry-After` (429/503) avec backoff exponentiel, singleflight sur le resolver pour éviter les bursts `invalid_grant`, re-scan périodique pour ajouter des tokens à chaud sans reboot.

### Corrigé

- **Affichage gamertag** — vue de lookup source unique, noms masqués résolus via `killer_victim_pairs`.
- **Fuseau horaire** — re-normalisation de `first_joined_time` (corrige les décalages T0 + ordre des abandons).
- **LUSR v2** — désync watermark vs ligne (matchs sautés), delta ordonné par `start_time`.
- **Médias** — sélection de piste audio HLS sur Chrome, remux HEVC au scan, fallback `data/media` quand le dossier de captures est invalide.
- **Escouade** — graphes vides avec 2+ coéquipiers (intersection dédupliquée), session affichée = composition exacte.

## [7.0.1] - 2026-04-29

### Ajouté

- **Module Objectifs** — nouveau centre de défis accessible depuis la barre de navigation (`/objectifs`). Page en deux onglets :
  - **Défis** — créez des défis individuels ou d'escouade sur n'importe quelle métrique Halo (kills, KDA, précision, dégâts…) avec une fenêtre temporelle, un palier (Normal / Heroic / Legendary / Mythic) et un mode d'évaluation (seuil ou cumulatif). Les défis d'escouade fonctionnent en mode **collectif** (objectif commun partagé entre membres) ou **compétitif** (les membres se classent entre eux sur la même métrique). Toggle « Défis pilotés » pour des suggestions auto-calibrées sur votre historique.
  - **Mon parcours** — rétrospective de vos arcs narratifs (séquences d'objectifs thématiques) et progression Prestige globale.

- **Système Prestige** — points Prestige (PP) gagnés en complétant des objectifs. Quatre paliers : Normal (gris), Heroic (bleu), Legendary (violet), Mythic (or). Nouveau sous-onglet **Communauté** dans Palmarès : leaderboard PP comparant votre score à ceux de votre escouade et de vos relations, dérivé automatiquement des données partagées.

- **Centre de notifications in-app** — cloche dans la barre de navigation avec badge de non-lus. Page `/notifications` : liste paginée filtrable par catégorie ou « non lus uniquement », groupée par jour, avec sélection multiple et actions groupées (marquer lu, supprimer). Rafraîchissement automatique toutes les 60 secondes. Préférences par joueur configurables depuis les Paramètres.

## [7.0.0] - 2026-04-12

### Ajouté

- **Home V7 — défis actifs restaurés via HaloStats `/decks`** — la home Mission Control réaffiche la carte des défis actifs, avec compteurs de deck, échéance réelle, titre/description localisés, dérivation du badge Waypoint et vraie progression joueur au format `x/y`.

- **Page Synthèse V7** — la nouvelle section de premier niveau après Escouade travaille désormais sur tout l'historique par défaut avec son propre sélecteur de période, regroupe les graphes de vue d'ensemble existants, ajoute un duel chart Solo vs Escouade auto-suffisant, et améliore le bucketting long terme du graphe top-vs-total pour les historiques multi-années clairsemés.

- **Media V2 — likes persistants et groupements enrichis** — les captures et vidéos peuvent désormais être likées directement dans la grille Media V2, groupées par état aimé, session ou contexte solo/escouade, avec les vrais assets coeur fournis localement.

- **Couche de persistance des défis** — nouveau module de domaine `src/data/challenges.py`, scindé en interne entre `src/data/_challenge_catalog.py` et `src/data/_challenge_snapshots.py` :
  - `challenge_definitions` + `challenge_translations` dans `metadata.duckdb`
  - `challenge_snapshots` dans chaque `stats.duckdb` joueur
  - versionnement des définitions par `content_hash`
  - snapshots joueur append-only, dédupliqués sur changement d'état via `state_hash`

- **Catalogue multi-langue des défis** — toutes les traductions titre/description exposées par le CMS sont stockées localement, normalisées en BCP-47, avec fallback `en-US` si la langue demandée n'est pas disponible.

- **Page d'authentification et d'inscription par invitation** — nouvelle page `/register` : la création de compte est réservée aux personnes disposant d'un code d'invitation transmis par l'administrateur. Le code est validé par l'API avant toute création de compte ; un code expiré ou déjà utilisé affiche un message d'erreur explicite.

### Modifié

- **Chargement des migrations** — les steps de migration sont maintenant chargés dynamiquement ; les nouveaux modules `add_challenge_metadata` et `add_challenge_snapshots` ne dépendent plus d'une liste d'imports maintenue à la main.

- **Pipeline de rendu Media V2** — la grille médias utilise maintenant des thumbnails Streamlit natifs au lieu d'une iframe par carte, avec une lightbox partagée et une avance automatique optionnelle en fin de vidéo.

### Corrigé

- **Défis home en mode live-first et failsafe** — si `metadata.duckdb` est temporairement verrouillée par un autre process Python, la carte de défis V7 continue de s'afficher depuis l'API live et saute simplement la persistance pour ce refresh, au lieu de retourner `None`.

- **Likes médias persistants au rerun et au reload** — `data/ui_prefs.json` préserve désormais correctement `media_likes` lors des merges de préférences, répare les anciens formats stringifiés et évite le cas de double bascule sur le contrôle coeur.

### Tests

- Couverture ciblée ajoutée pour la persistance des défis et l'enrichissement Home V7 dans `tests/test_challenges_data.py`, `tests/test_home_mission_control_challenges.py` et `tests/test_home_mission_control.py`.

- Couverture ciblée ajoutée pour le rendu natif des thumbnails Media V2, la persistance des likes et le fallback des callbacks de bouton dans `tests/test_media_components_sprint4.py`, `tests/test_media_v2_grid_interactions.py` et `tests/test_ui_persistence_v64.py`.

## [6.5.0] - 2026-04-10

### Ajouté

- **Coéquipiers — heatmap d'intensité par joueur** — une nouvelle section après "Complémentarité de l'escouade" affiche une heatmap match × phase (début/milieu/fin) du profil de kills de chaque membre. Un sélecteur bascule (Tous / par joueur) change de vue sans re-requêter la DB — les données sont chargées en une seule passe. Réutilise `compute_match_intensity_profiles` + `plot_match_intensity_heatmap`.

- **Discord — notifications sync/backfill séparées** — un nouveau toggle indépendant `discord_notify_backfill` distinct de `discord_notify_sync`. Les deux cases sont maintenant affichées verticalement. `notify_operation_done` route vers le bon flag selon `operation.startswith("backfill")`. La section Backfill dans les Paramètres est déplacée en dernière position, sous un `st.subheader` avec une légende d'avertissement et un expander réduit par défaut.

- **Composant info-layer partagé** — `_render_note` extrait en fonction publique `render_info_note(key, lang)` dans `src/ui/components/info_note.py`, partagée par les pages Coéquipiers et Séries temporelles.
  - 6 nouvelles clés i18n dans `teammates.py` : `tm_no_data`, `tm_impact_caption`, `tm_weapons_chart_caption`, `tm_metrics_caption`, `tm_note_radar`, `tm_note_cadence`.
  - Légendes ajoutées : heatmap d'impact, graphique barres armes, graphiques barres métriques.
  - Notes post-graphique ajoutées après le radar de synergie et la carte de cadence.
  - Toutes les légendes conditionnelles enveloppées dans `hints_visible()` sur Coéquipiers et Séries temporelles.
  - Import `EXCLUDED_WEAPON_IDS` unifié depuis `_weapon_data.py` (remplace la constante locale `_FILM_EXCLUDED_IDS`).

### Modifié

- **Paramètres V3 — `frozen=True`, `patch_settings`, écriture atomique** — refonte interne majeure de la couche paramètres :
  - `AppSettings` est désormais `frozen=True` — plus de mutation silencieuse en mémoire.
  - `patch_settings(key, value)` remplace les appels directs à `save_settings()` dans toute la base de code.
  - `_WRITE_LOCK` garantit les écritures thread-safe ; `_PROCESS_CACHE` déduplique le contenu pour éviter les I/O inutiles.
  - Pages UI de paramètres entièrement migrées vers des callbacks `on_change` — `_auto_save_show_*` et `_build_settings_from_ui` supprimés.
  - `_render_backfill_checkboxes` extrait ; `_check_settings_consistency` rendu non-bloquant.
  - `save_settings()` conservé comme wrapper CLI uniquement.
  - `path_picker.directory_input` supporte maintenant `on_change` / `args`.
  - `__init__.py` exporte `patch_settings`.

### Corrigé

- **Paramètres — écriture atomique + cascade de récupération multiplateforme** — les paramètres sont désormais écrits atomiquement via `os.replace()` après écriture dans un fichier temporaire. Cascade de récupération : restauration de sauvegarde valide → réinitialisation usine → protection fichier vide. Prévient la corruption de `app_settings.json` en cas de crash.
  - `_atomic_write` : retry `os.replace()` jusqu'à 4 tentatives (50/100/200/500 ms) pour le verrouillage de fichiers Windows.
  - `save_settings()` : traceback complet journalisé (5 niveaux) pour tracer tout écrasement accidentel futur.

- **Paramètres — `show_records` réinitialisé silencieusement à `True`** — valeur par défaut de repli corrigée de `True` → `False` dans 3 fichiers.

- **`plot_map_outcome_timeline` supprimé** — le graphique était désactivé via `if False:` dans tous les points d'appel. La fonction et son fichier source (`_maps_outcome_timeline.py`) ont été supprimés ; les clés i18n orphelines également retirées.

- **`app_settings.json.bak` exclu du contrôle de version** — contient les mêmes données sensibles que `app_settings.json` (webhook Discord, chemins locaux) ; ajouté au `.gitignore`.

### Tests

- **Paramètres V3 + écriture atomique** — 76 nouveaux tests (31 + 45) ; couverture paramètres : 77,5 % → 87,7 %.
- `TestRenderInfoNote` — 10 nouveaux cas : `hints_visible`, listes, texte gras, paragraphes, entrée vide.

---

## [6.4.0] - 2026-04-07

### Ajouté

- **Bibliothèque médias — filtres & tri** — la page Médias dispose désormais d'un panneau de filtres complet :
  - **Propriétaire** — multiselect pour afficher/masquer les sections (Mes captures / Coéquipier(s) / Non associés)
  - **Carte** — filtre par nom de carte (provenant des données de match)
  - **Mode** — filtre par label de mode normalisé
  - **Résultat** — multiselect (Victoire / Défaite / Égalité / Non terminé) basé sur les codes de résultat
  - **Contexte** — radio pour restreindre aux matchs Solo ou en Escouade
  - **Tri** — trier par date de capture (par défaut), carte, mode, résultat ou propriétaire ; bascule croissant/décroissant
  - Les filtres type (image/vidéo) et nom de fichier sont conservés depuis l'ancien panneau
  - Les médias non associés (sans match) ne sont pas affectés par les filtres de match et apparaissent toujours dans leur propre section quand elle est sélectionnée

- **Fanout CSR coéquipiers** — lors de la synchronisation d'un match classé, les données CSR de tous les co-joueurs enregistrés sont désormais automatiquement collectées depuis le payload API `skill_json` et distribuées à chaque DB joueur. Auparavant, chaque joueur devait synchroniser son propre compte pour alimenter son historique CSR sur les matchs communs.

- **Fanout badges comeback** — les badges Remontada / Débandade / Contre-Remontada sont désormais calculés pour les co-joueurs enregistrés lors du fanout de sync, en parallèle de la distribution PSA et CSR.

### Ajouté (suite)

- **Healthcheck DB** — nouveau module (`src/utils/healthcheck_db.py`) qui vérifie l'état de toutes les bases DuckDB à chaque démarrage et après chaque déploiement :
  - Vérifie la présence des tables, des vues v6 (`v_gamertag_lookup`, `v_match_full`, `v_killer_victim_full`, `v_weapon_kills`) et des colonnes critiques
  - Vérifie que `metadata.duckdb` est attachable depuis `shared_matches`
  - Détecte les migrations en attente
  - Auto-répare les vues v6 manquantes/cassées via `ensure_resolution_views()`
  - Mode `--deep` : intégrité référentielle (participants orphelins, doublons)
  - CLI : `python scripts/healthcheck_db.py [--verbose] [--deep] [--player GT] [--json]`
  - Intégré dans `launcher.py` — s'exécute automatiquement après les migrations au démarrage, affiche ✅/⚠️/❌ dans la console
  - Intégré dans `deploy.sh` — smoke test post-déploiement, résultats ajoutés dans `data/logs/healthcheck_deploy.log` (persisté entre les déploiements via le volume Docker)

### Ajouté (suite)

- **Bascule "Aides à la lecture"** — une nouvelle case à cocher dans la sidebar permet d'afficher ou masquer les ~45 bandeaux d'aide contextuels présents sur chaque page. Le paramètre est persisté dans `ui_prefs.json` (clé `show_hints`) et actif par défaut. `hints_visible()` est le prédicat global utilisé dans tous les modules de page.
  - Plusieurs blocs `st.expander` convertis en `st.popover` pour une expérience plus légère (`match_view_players`, `match_view_encounters`, `career_top_matches_render`, `career_encounters_render`, `teammates_impact`)
  - `restore_hints_from_prefs()` restaure la valeur persistée depuis `ui_prefs.json` au redémarrage

- **Cases KPI carrière refondues** — la ligne de résumé au-dessus des graphes carrière est désormais une rangée compacte de 8 cases :
  - **Matchs joués**, **Durée totale**, **Frags**, **Morts**, **Assists**, **Précision**, **Durée de vie**, **Résultats**
  - Frags, Morts, Assists : valeur principale avec une sous-valeur `/min` inline en petite police
  - Code couleur (vert / or / rouge) par rapport à la moyenne all-time (seuil ±8 %)
  - Case Résultats : barre segmentée avec compteurs bruts V/D/E/DNF et légende colorée
  - `render_top_summary()` supprimé (redondant) ; `_build_kpi_cards()` extrait pour respecter la limite 80L

- **Page Win/Loss fusionnée dans Timeseries** — la page Win/Loss autonome a été absorbée dans la page Timeseries sous forme d'un nouvel onglet. La route `win_loss` est supprimée de `page_router.py`. Onglets Timeseries renommés : Résumé · Cartes & Modes · Progression · Avancé.

### Modifié

- **Image Docker** — `ffmpeg` est désormais installé dans l'image, permettant la génération de miniatures vidéo dans les déploiements conteneurisés sans étape d'installation manuelle supplémentaire.

- **Coéquipiers — panneau légende fixe** — un panneau flottant (en bas à droite, `position: fixed`) affiche la couleur de chaque membre de l'escouade tout au long de la section escouade. Il apparaît à partir de l'en-tête escouade et reste visible au scroll. Les légendes ont été supprimées de tous les graphes individuels (kills/morts, stats/min, métriques, killing sprees, HS+PK, premier événement, kills par arme) car remplacées par ce panneau. Changer de stratégie via `_PANEL_MODE` dans `teammates_legend.py` (`"fixed"` / `"sidebar"` / `"hidden"`).

  - `MetadataResolver.resolve()` accepte désormais un paramètre `lang`
  - Peuplement : `python scripts/populate_asset_translations.py` (supporte `--dry-run`, `--force`, `--types map playlist pair game_variant`)

- **Tooltips descriptions des médailles** — survoler une médaille dans la grille du dernier match ou la section Citations affiche sa description. Repli sur le nom de la médaille si la description est indisponible.

- **Records historiques de l'escouade** (page Coéquipiers) — les meilleurs scores all-time par joueur s'affichent sur la page Escouade avec des annotations rectangulaires colorées par joueur et un classement par carte. Les records sont chargés depuis l'historique complet de chaque joueur (pas seulement les sessions partagées).
  - `compute_squad_records()` — fonction d'analyse pure retournant le meilleur all-time par métrique par joueur
  - Overlays rectangles colorés par joueur + graphes records par carte
  - Intégré dans `render_trio_charts` et `render_metric_bar_charts`

- **Badge Top Killer** 🔫 — nouveau badge sur la timeline Impact pour le premier joueur de l'équipe à atteindre 10 kills. Ajouté à `_EVENT_TO_EMOJI`. Explicitement exclu de la détection des badges *Héros silencieux* et *Faux-frère*. Légende ajoutée dans l'expander sous la grille.

- **Histogramme en papillon — Premier frag / Première mort** (page Coéquipiers) — la distribution premier-frag / première-mort devient un histogramme en miroir avec des tranches de 15 secondes, des séparateurs visuels et des étiquettes de graduation à chaque bordure. Le countdown pré-match est soustrait pour afficher le temps réel de jeu ; `NULL` préservé si aucun kill/mort dans le match.

- **`playable_duration_seconds` + `real_start_time`** dans `match_registry` (migration schéma v6.3) — `playable_duration_seconds` est la durée totale du match moins le countdown ; `real_start_time` est l'horodatage UTC absolu du début du gameplay. Backfill : `python scripts/backfill_data.py --playable-duration`.

- **Fanout PSA coéquipiers** — les Personal Score Awards des membres de l'escouade sont distribués dans toutes les DBs joueur concernées lors du post-sync.

- **Histogramme win rate enrichi** — le tooltip des barres affiche désormais le total de matchs par carte ; la colonne carte utilise le nom traduit (`map_ui`).

- **Page Paramètres V2** — réorganisée en sections fixes (Général, Sync, Performance, Affichage) avec une signature de fonction interne simplifiée. Aucun changement comportemental.

- **Artefacts déploiement VPS Ionos** — configuration `packaging/nginx/`, `deploy.sh`, guide étape par étape (`docs/DEPLOY_GUIDE_ETAPES.md`) et guide VPS Ionos (`docs/DEPLOY_VPS_IONOS.md`).

### Modifié

- **`shared_matches.duckdb` → `shared_matches_v2.duckdb`** — la base de données des matchs partagés a été renommée. Helper `get_shared_matches_path()` introduit ; tous les chemins hardcodés mis à jour ; `compute_sessions.py` mis à jour.

- **Radar escouade** — seuils de l'axe complémentarité recalibrés à p90 (était p80) ; la vue all-time supprimée, le radar est filtré par session uniquement.

- **Seed incrémental LUSR** — bug de cascade corrigé : `seed_ratings` était muté avant d'être lu par `existing_states` en mode incrémental.

- **Sidebar i18n** — `_filters_cascade()` utilise `playlist_name_fr` / `map_name_fr` quand la langue de l'interface est le français.

- **`_try_attach_meta_for_views()`** — vérifie désormais `meta.asset_translations` (présente en v6) au lieu de `meta.maps` (supprimée en v6).

### Corrigé

- `v_match_full` était silencieusement créée sans i18n — `map_name_fr` était toujours `NULL` en production car `_try_attach_meta_for_views()` cherchait `meta.maps` (supprimée en v6) et basculait sur le chemin sans métadonnées.
- `map_name_fr` / `playlist_name_fr` / `pair_name_fr` propagés dans tous les chemins de données Polars via `COLUMNS_COMMON` ; mismatch entre valeurs du filtre sidebar et colonnes du DataFrame corrigé.
- Noms de cartes/modes affichés en français partout : sidebar, graphes bullet + perf, heatmaps, historique de matchs, graphes Escouade et page Records.
- Timeseries : countdown soustrait des timestamps premier-frag et première-mort dans `load_first_event_times()` ; `NULL` préservé après soustraction.
- Apostrophes échappées dans les attributs `title=` des tooltips médailles et citations (HTML brisé corrigé).
- `_build_map_id_index` lit `asset_translations` au lieu de la table `maps` supprimée.
- Miniature carte résolue via `map_id` (asset_id) indépendamment de la langue affichée.
- Radar escouade : l'intersection `shared_match_ids` ne s'effondre plus si un membre n'a pas de matchs.
- Radar escouade : `compute_participation_profile` appelé avec `ProfileOptions` (corrige `TypeError`).
- Page Records : barres hachurées fantômes supprimées ; `offsetgroup` corrigé sur les couches de données.
- Overlay Records : ligne correctement colorée, largeur exacte, repli sur `duration_seconds`.
- `playlist_name_fr` utilise le nom EN comme fallback dans `v_match_full` si la traduction FR est absente.
- Page Performance : graphe score équipe affiche bonus ou base selon le contexte.
- Stats/min escouade visibles pour tous les membres (pas seulement le joueur focal).
- Aliases armes `Mutilator` / `Mutilateur` ajoutés dans `_scoreboard_asset_urls`.
- `top_killer` ajouté à `_EVENT_TO_EMOJI` (entrée manquante causait un repli d'affichage emoji).
- Panneau légende coéquipiers : visibilité conditionnée à la section Escouade uniquement — le panneau démarre en `display:none`, apparaît quand la sentinelle `#llp-squad-start` entre dans le viewport et se masque quand la sentinelle Impact (`#llp-impact-end`) atteint le haut de l'écran.
- Barre native Streamlit masquée — header, toolbar, menu et barre de décoration supprimés via `.streamlit/config.toml` et surcharges CSS.
- Deep links Explorer : `open_match_button` utilise désormais `session_state` au lieu de `query_params` pour éviter le changement de DB lors de la navigation ; `_scroll_into_view` fait défiler la ligne correspondante via un `scrollIntoView` JS same-origin ; le deep link gamertag bénéficie aussi du scroll automatique.
- Ratio KDA/efficacité : valeur lue directement depuis le champ API `mean(ratio)` au lieu d'être recalculée en `(K + A/3) / D`, corrigeant une divergence systématique pour les joueurs avec beaucoup d'assists.
- Watcher media : guard process-level (`_PERIODIC_LOCK` / `_PERIODIC_STARTED`) déplacé avant le branchement Linux/Windows pour éviter la création d'instances `watchdog.Observer` dupliquées lors des reruns Streamlit ; mode actif (inotify vs. polling) logué au démarrage.
- Migrations sync : la DB est marquée comme migrée uniquement après le succès de `ensure_resolution_views()` (guard success-based) ; les `duckdb.connect()` nus dans `_engine_connections.py` et `launcher.py` remplacés par des context managers.
- Healthcheck : statut `'repaired'` traité comme warning (était ignoré silencieusement) ; `recompute_status()` ajouté pour recalculer le résultat global après mutation de checks individuels ; `deploy.sh` mis à jour en conséquence.
- Runner migrations : la DB `metadata` est traitée avant `shared` pour que les vues i18n v6 puissent attacher `metadata.duckdb` à la création ; un `logger.warning()` est désormais émis quand les vues basculent en mode dégradé (colonnes FR = NULL).

### Tests

- `test(ui_persistence)` : 9 nouveaux tests pour `hints_visible()` / `restore_hints_from_prefs()` ; 5 930 tests passent au total
- `test(remediation)` : tests de non-régression P0.2 (suppression code mort `browser_storage`), P0.3 (corrections commentaires localStorage), P1.2 (4 cas supplémentaires)

- `test(i18n)` : couverture `resolve_map_display_names()` + assertions colonnes `map_ui` / `mode_ui`
- `test(radar)` : cas limite `f1_vide` + régression effondrement `shared_match_ids`
- Suite mise à jour pour la signature V2 des Paramètres, la propagation i18n, le refactoring médailles/playlists
- Baseline taille mise à jour (`scripts/size_baseline.txt`)

---

## [6.2.1] - 2026-03-29

### Ajouts

- **Badges "Héros silencieux" & "Faux-frère"** (`src/analysis/impact_analysis.py`) — deux badges d'impact narratifs détectés depuis `match_participants` + `medals_earned` :
  - *Héros silencieux* : top assists sans être top kills dans l'équipe (formule B : assists ≥ seuil × bonus médailles)
  - *Faux-frère* : nombreux kills dans une équipe perdante où les coéquipiers ont sous-performé
  - Variantes single-match et multi-match ; visibles sur la timeline Impact et la page Coéquipiers
  - Légende exposée dans un expander sous la grille de badges
- **Tableau ranking d'impact** — tableau HTML (`os-impact-table`) remplace la heatmap précédente ; affiche le score d'impact classé par joueur par match avec lignes colorées
- **Graphe combiné Tirs à la tête + Frags parfaits** (page coéquipiers) — `plot_headshots_perfect_kills()` affiche un seul histogramme groupé par coéquipier au lieu de deux graphes séparés
- **Top matchs — exclusion BTB** — paramètre `career_top_exclude_btb` dans `AppSettings` ; quand activé, les matchs Big Team Battle sont exclus du classement pour une comparaison Arena/BTB équitable
- **`--btb-only` / `--arena-only`** — nouvelles options dans `scripts/backfill_data.py` pour réparer ciblé les scores d'équipe corrompus CTF/TC/KOTH/Assault
- **`monitor_uptime.sh`** — équivalent shell bash de `monitor_uptime.py` pour les environnements sans Python

### Changements

- **Renommage KDA → Efficiency** — toutes les variables agrégat locales nommées `kda` dans `src/analysis/` renommées en `efficiency` ; API publique inchangée
- **Score impact** — poids *Héros silencieux* relevé à +1.5 ; constantes manquantes (`SILENT_HERO_MEDAL_BOOST`, `FALSE_BROTHER_LOSS_PENALTY`) centralisées
- **Page Impact** — heatmap remplacée par le tableau HTML de ranking ; badges d'impact en premier, section coéquipiers en dernier
- **Page Coéquipiers** — section médailles déplacée en fin de page ; graphes individuels Tirs à la tête et Frags parfaits remplacés par le graphe combiné
- **Normalisation labels modes de jeu (phases 1 + 2)** — `resolve_display_mode()` ajouté comme résolveur unifié ; `translate_pair_name()` lui délègue ; `mode_pair_overrides` étendu avec 29 surcharges FR/EN ; filtre sidebar et tableaux de matchs utilisent les labels normalisés
- **Normalisation score top matchs** — écart de score divisé par le max du match pour équité Arena/BTB ; tri par `performance_score` (pas le `score_diff` brut)
- **`waypoint_player` propagé** dans les liens Explorer des top matchs pour les deep links joueur
- **Docker** — montage `.env.local` désormais obligatoire (suppression de `required: false`)

### Corrections

- **Scores d'équipe corrompus** — `team_score` mis à `NULL` quand contaminé par `ps_score` (CASTLE WARS, Sentry Defense, et tous les modes objectifs) ; `backfill_fix_score_inversions` étendu à Slayer, KOTH et Assault
- **Inversions de score** — inversion Bleu/Rouge corrigée pour Slayer + KOTH/Assault ; seuil comeback rendu proportionnel à la durée du match
- **Flag dominance** — `WHERE dominance_flag IS NULL` corrigé en `WHERE dominance_flag NOT IN (1, 2)` pour ne plus ignorer les lignes avec valeur par défaut `0`
- **Ordre badges comeback** — `CONTRE_REMONTADA` évalué avant `REMONTADA` (chemin mort corrigé)
- **Seuil comeback** — formule symétrique via `_resolve_threshold()` pour éviter une détection asymétrique
- **Navigation deep link** — DB joueur correctement restaurée à la navigation directe via paramètres URL `gamertag + match_id`
- **`run.sh`** — fichier `nul` parasite créé par Git Bash sous Windows supprimé au démarrage
- Badge Faux-frère : emoji 🗡️ appliqué uniformément ; label "assists" corrigé en français

### Tests

- `identify_silent_hero_multi` + `identify_false_brother_multi` : 16 nouveaux tests
- `infer_mode_category` + format inversé sidebar : couvert
- Top matchs : cas E/F/G — filtre BTB, exclusion score NULL, tri priorité badge
- `test(analysis)` : logging + couverture efficiency/cumul (renommage v6.2.1)
- **Total : suite précédente + ~25 nouveaux tests, 0 échecs**

---

## [6.2.0] - 2026-03-28

### Ajouté

- **`src/analysis/comeback_analysis.py`** — module d'analyse pure pour la détection des badges narrative depuis les kill-events highlight (`event_type='kill'`, `time_ms`). Expose `build_score_snapshot()` et `detect_comeback_badge()`. Aucun accès DB.
- **`src/data/comeback_backfill.py`** — couche service qui charge les events/participants depuis `shared_matches.duckdb`, appelle `comeback_analysis`, et écrit le résultat dans `player_match_enrichment.dominance_flag`. Même pattern que `dominance_backfill.py`.
- **`DominanceFlag.REMONTADA = 3`**, **`DominanceFlag.DEBANDADE = 4`**, **`DominanceFlag.CONTRE_REMONTADA = 5`** — nouvelles valeurs dans `src/analysis/_medal_verdicts.py`. Stockées dans la colonne `dominance_flag` TINYINT existante (aucune migration requise). Mutuellement exclusives avec DOMINATION/HUMILIATION.
- **Constantes de seuil** dans `src/analysis/_medal_verdicts.py` : `COMEBACK_DEFICIT_THRESHOLD`, `COMEBACK_COUNTER_GAP`, `COMEBACK_EARLY_CUTOFF`, `COMEBACK_COLLAPSE_CUTOFF`. Centralisées pour faciliter l'ajustement.
- **`SyncScope.comeback_badges`** + **`SyncScope.force_comeback_badges`** — activé par `--all-data`.
- **Arguments CLI `--comeback-badges` / `--force-comeback-badges`** dans `scripts/backfill/cli.py`.
- **Vue escouade unifiée** — `f2_xuid` est désormais optionnel dans `render_trio_view` ; la vue trio gère 2, 3 ou 4 joueurs. `render_single_teammate_view` supprimé.
- **Graphe combiné Frags ↑ / Morts ↓** — `plot_trio_kills_deaths()` remplace les deux graphes séparés par un graphe miroir avec axe Y symétrique.

### Modifié

- `render_trio_view` supporte 1 coéquipier (duo) sans changement de chemin de code — `f2_xuid = None` quand un seul ami est sélectionné.
- `_merge_trio_dataframes`, `render_trio_synergy_radar`, `_render_per_minute_stats`, `_render_trio_performance_charts`, `_render_trio_medals` acceptent tous `f2_name/f2_df = None`.
- `_TRIO_METRIC_SPECS` ne contient plus les entrées kills/deaths (remplacées par le graphe combiné).

### Supprimé

- `render_single_teammate_view()` et fonctions associées dans `teammates_views.py`.
- `render_comparison_charts()` (code mort) dans `teammates_charts.py`.
- Branch de routage `elif len(picked_xuids) == 1` dans `teammates.py`.
- Classes de test `TestRenderSingleTeammateView`, `TestRenderSingleMapSection`, `test_render_comparison_charts_exists`.

### Tests

- **5 178 tests, 0 échec** (4 ignorés)

---

## [6.0.0] - 2026-03-15

> ⚠️ **Extraction d'armes toujours en bêta** — la précision de l'attribution n'est pas garantie dans tous les cas (couverture estimée 70–100 % selon les matchs) ; catalogue d'armes en cours de complétion.

### Ajouté

- **Couche d'abstraction résolution IDs** — trois vues SQL dans `shared_matches.duckdb` remplaçant toutes les cascades 5-sources ad hoc :
  - `v_gamertag_lookup` — FULL OUTER JOIN `xuid_aliases` + `match_participants` avec déduplication et priorité
  - `v_match_full` — `match_registry` enrichie des métadonnées i18n (cartes, playlists, variantes de jeu)
  - `v_killer_victim_full` — paires killer/victim avec gamertags résolus
  - Helper `ensure_metadata_attached(conn)` ajouté dans `src/utils/db.py`

- **Table `weapon_labels`** dans `metadata.duckdb` (`src/data/migration/steps/add_weapon_labels.py`)
  - Schéma : `weapon_labels(weapon_id UBIGINT PK, name_en VARCHAR, name_fr VARCHAR)`
  - Résolution DB-first : `_resolve_weapon_from_db()` avec `@lru_cache` + fallback dicts Python
  - Migration automatique `add_weapon_labels` (`target_db="metadata"`) enregistrée dans le système de migrations
  - `src/ui/i18n/weapons.py` nettoyé : `get_all_weapon_ids`, `get_weapon_ids_by_faction`, `translate_weapon_name` supprimés

- **Package `src/auth/`** — nouvelle couche d'authentification remplaçant toute configuration Azure/env manuelle :
  - `LEVELUP_CLIENT_ID` intégré dans la codebase — aucune configuration Azure requise pour l'utilisateur
  - `_msal.py` : `SerializableTokenCache` persisté en DuckDB (`sync_meta`) via MSAL
  - `provider.py` : point d'entrée unique — cache process (TTL 4 h), refresh MSAL silencieux, `AuthRequiredError`, `start/complete_device_flow`
  - `_halo_exchange.py` : échange stateless `access_token → (spartan, clearance)` via spnkr.auth

- **Launcher — SSO automatique** (`launcher.py`)
  - Gamertag résolu automatiquement depuis le login Microsoft via l'API Halo (plus de saisie manuelle)
  - Nouveau flux premier lancement : Device Code → DuckDB MSAL → sync → Streamlit (zéro configuration manuelle)
  - Menu de récupération simplifié : Device Code Flow uniquement

- **Helper `resolve_medal_name`** (`src/analysis/`) — résolution du nom des médailles depuis `metadata.duckdb`, sans dicts codés en dur

- **Dernier match — navigation précédent/suivant** — boutons `◀ Précédent` / `Suivant ▶` pour naviguer entre les matchs filtrés sans rechargement

- **`populate_metadata_from_discovery.py` réécrit** pour v5.1+
  - Lit `match_registry` dans `shared_matches.duckdb` (remplace `match_stats` dépréciée)
  - DDL étendu avec colonnes i18n (`name_en`, `name_fr`, `mode_name`, `playlist_canonical_*`)
  - Logique extraite dans `scripts/_metadata_db.py` (DDL + enrichissement i18n)

- **Scoreboard — panel détail joueur inline** — un clic sur une ligne dérouler un panel inline (toggle checkbox HTML/CSS pur, sans rerun Streamlit)
  - 4 meilleures armes, 5 meilleures médailles, antagoniste principal résolu via `v_killer_victim_full`
  - Score de performance, citations et contexte de session affichés si la DB locale du joueur est disponible
  - Nouveau fichier `match_view_scoreboard_detail.py` : `load_scoreboard_player_extra_data()` + `render_scoreboard_player_detail_html()`

- **Badges Domination / Humiliation** — enrichissement du résultat basé sur la médaille Steaktacular ("À table")
  - Enum `DominanceFlag` (`NONE / DOMINATION / HUMILIATION`) + `dominance_backfill.py` persistant le flag dans `player_match_enrichment.dominance_flag`
  - Domination : l'équipe du joueur obtient Steaktacular, l'adversaire non ; Humiliation : l'inverse
  - Badge coloré dans l'en-tête du résumé du match (vert = domination, violet = humiliation)
  - Backfill : `python scripts/backfill_data.py --dominance` (ou `--force-dominance`)

- **Carrière — Top meilleurs / pires matchs** — nouvelle section "Top matchs" en bas de la page Carrière
  - Top 10 meilleurs matchs (score de performance le plus élevé) et Top 10 pires, côte à côte
  - Chaque carte : K/D/A, carte, mode/playlist, durée, score, date — avec lien direct vers Match View
  - Badge Domination/Humiliation affiché sur les cartes concernées
  - Implémenté dans `career_top_matches_data.py` + `career_top_matches_render.py`

- **Images commendations — citations d'armes** — illustrations H5G ajoutées pour les 16 commendations d'armes (UNSC, Covenant, Banished)
  - Nouvelle citation : *Maîtrise du MLRS-2 Hydra* avec image dédiée `H5G_citation_Hydra.png`
  - Correction image SPNKr : `H5G_citation_Lance-roquettes.png` → `H5G_citation_SPNKR.png`
  - `WEAPON_FUSION_MAP` : les kills MLRS-2 Hydra (variante alt) comptent désormais vers la citation Hydra de base

- **Médaille custom Vengeur (Avenger)** — détecte les kills de vengeance (tuer l'adversaire responsable de votre mort précédente)
  - ID custom `9 000 000 001` (au-delà de la plage officielle Halo)
  - Backfill global via `killer_victim_pairs` : sous-requête corrélée identifiant pour chaque kill si la victime est l'auteur de la mort précédente du joueur
  - CLI : `python scripts/backfill_data.py --avenger` (ou `--force-avenger` pour recalcul complet)
  - Noms (`medals_fr/en.json`) et descriptions (`medals_descriptions_fr/en.json`) en fichiers JSON statiques
  - `resolve_medal_description()` enrichi d'un fallback JSON quand `metadata.duckdb` ne contient pas de table `medals`
  - 18 tests (12 backfill + 6 description)

- **Étiquette Top Gun** 🔫 — badge sur la timeline d'Impact pour le premier joueur de votre équipe à atteindre 10 kills dans un match
  - Constante `TOP_GUN_KILL_THRESHOLD = 10` ; fonction `_find_top_gun_event()` scanne les `highlight_events` en ordre chronologique
  - Intégré dans le pipeline d'événements d'impact existant (aucune modification des pages UI appelantes)
  - Labels bilingues : « As de la gâchette » (FR) / « Top Gun » (EN)

### Modifié

- **Resolver gamertag** (`src/data/sync/_gamertag_resolver.py`) — cascade 5-sources remplacée par un JOIN unique sur `v_gamertag_lookup` ; `load_match_player_gamertags()` passe de 4 requêtes séquentielles à 1
- **Consommateurs `match_registry`** migrés vers `v_match_full` (asset loader, career encounters, etc.)
- **`killer_victim_repo`** et `career_encounters_data` migrés vers `v_killer_victim_full`
- **Migration i18n DuckDB** — `modes_fr/en.json` migré dans `metadata.duckdb` ; dicts JSON playlists et variantes supprimés du code source
- **`get_tokens_from_env()`** (sync) — wrapper déprécié délégant vers `src.auth` ; appelants mis à jour
- **Parser d'armes — corrélation globale** — taux de correspondance fire_event corrigé de 15 % à 95 % après correction du routage `b2_dispatch` ; logs COMPLETE compacts avec distinction sentinel/no_weapon et taux de rejet `b2_dispatch` exposé
- **Backfill `--weapons --all`** — déduplication des match_ids sur tous les joueurs, chaque film téléchargé une seule fois

### Supprimé

- **Colonne `highlight_events.gamertag`** — migration `drop_highlight_events_gamertag` ; gamertag résolu via `v_gamertag_lookup`
- **Wrapper `resolve_xuid_from_input`** — code mort supprimé
- **`get_outcome_name_fr`** et `_refdata_outcomes`** — remplacés par une résolution via metadata.duckdb
- **14 fonctions Azure/OAuth** dans `launcher.py` (−652 lignes nettes) : wizard Azure, `has_client_id`, options de récupération `config-az`/`paste-id`, variable d'environnement `SPNKR_AZURE_CLIENT_ID` non requise

### Tests

- `tests/test_resolution_views.py` — 11 tests : priorité des vues, fallback alias/participants, filtre NULL, déduplication, colonnes EN toujours peuplées, colonnes FR NULL sans metadata, idempotence, résolution gamertag killer/victim
- `tests/test_global_correlation.py` — 19 tests : **couverture 100 %** sur `_global_correlation.py` (38/38 stmts, 12/12 branches)
- `_parser_logging.py` — **couverture 100 %** (57/57 stmts, 10/10 branches)
- **4 719 tests au total, 0 échec**

---

## [5.7.0] - 2026-03-13

### Ajouté

- **Traductions FR des rangs Halo** (`src/ui/i18n/ranks.py`)
  - 17 rangs de carrière (Recruit→Recrue, General→Général, Hero→Héros…) + 6 paliers CSR (Silver→Argent, Gold→Or…)
  - Helper `translate_rank()` avec fallback sur le nom anglais original
  - Intégré dans le script de migration metadata (`migrate_metadata_to_duckdb.py`)

- **Launchers bilingues FR/EN** (`LevelUp.sh`, `LevelUp.bat`)
  - Détection automatique de la langue système (POSIX `LC_ALL`/`LANG`, Windows Registry `LocaleName`)
  - ~30 messages localisés dans chaque launcher (premier lancement, erreurs, winget, etc.)

### Modifié

- **Pandas→Polars** : suppression de 7 appels `.to_pandas()` dans les modules UI/viz
  - `participation_charts.py` (camembert, barres, empilé) : Polars natif bout en bout
  - `participation_charts_extra.py` (sunburst) : `.to_pandas()` conservé uniquement à la frontière `px.sunburst`
  - `objective_analysis.py` (3 tables assist/awards) : `st.dataframe` Polars natif
  - `duckdb_analytics.py` (tendance KDA) : `st.line_chart` avec `x=`/`y=` Polars natif

- **Miniatures de cartes CSS-only** : remplacement du script JS sandboxé (non fonctionnel) par un système hover CSS pur
  - Suppression de `_MAP_TOOLTIP_SCRIPT` dans `styles.py` (38 lignes JS)
  - Classes `.map-hover` + `.map-popup` dans `static/styles.css`
  - `match_table_html.py` et `win_loss_table_style.py` mis à jour
  - `_build_map_url_index()` amélioré : `lru_cache(maxsize=None)`, normalisation Unicode

### Supprimé

- Guard `was_pandas` dans `_performance_relative.py` : `compute_performance_series()` accepte désormais uniquement `pl.DataFrame`

### Tests

- `TestHighlightEventsSequenceIdempotent` ajouté dans `test_migrations.py` (couverture A.4)
- 45/45 tests migrations passants

---
## [5.6.0-bêta] - 2026-03-10

> ⚠️ **Bêta** — la précision de l’attribution n’est pas encore garantie dans tous les cas (couverture estimée à 70–100 % selon les matchs) ; le catalogue d’armes est en cours de complétion.

### Ajouté

- **Extraction d’armes depuis les films SPNKr** (`src/analysis/weapon_parser.py`, `src/data/services/weapon_extraction_service.py`)
  - Analyse des chunks `REPLICATION_DATA` des films de match pour identifier l’arme utilisée à chaque kill POV (player_index=1, invariant universel)
  - Corrélation kill→dernier fire event dans une fenêtre de 2 000 ms ; kills melee/grenade/véhicule détectés via médailles
  - Table `weapon_kills (match_id, xuid, weapon_id, kills)` dans `shared_matches.duckdb` + migration automatique
  - Architecture hexagonale : domaine pur (`weapon_parser.py`), service d’orchestration, port API étendu

- **Câblage sync** (`src/data/sync/_engine_weapon_kills.py`)
  - Extraction automatique au sync des nouveaux matchs via `WeaponKillsEngineMixin`
  - Contrôlé par `SyncOptions.with_weapons` et `spnkr_refresh_backfill_weapons` dans `app_settings.json` (case à cocher dans Paramètres)

- **Backfill weapon_kills** (`scripts/backfill_data.py --weapons`)
  - `--weapons [--force-weapons] [--gamertag <GT>]` via le CLI backfill unifié
  - Bit `MatchBits.WEAPON_KILLS` (1 << 21) posé sur `match_registry.backfill_completed` après traitement

- **Section armes dans Match View** (`src/ui/pages/match_view_weapon_kills.py`)
  - Onglet Résumé : tableau des kills par arme pour le joueur POV

- **Onglet Armes coéquipiers** (`src/ui/pages/teammates_weapons.py`)
  - Kills par arme pour tous les coéquipiers sur les matchs partagés

- **MSAL Device Code Flow** (`src/utils/msal_device_flow.py`, `src/ui/xbox_oauth_ui.py`)
  - Remplace le flux OAuth redirect : l’utilisateur entre un code court sur xbox.com/activate (sans URI de redirection ni `client_secret`)
  - Wrapper MSAL pur : `initiate_device_flow()`, `acquire_token_blocking()`, `DeviceCodeResult`, `DeviceFlowError`
  - Composant Streamlit : démarrage / polling / réinitialisation (intégré dans le Wizard étape 2 et Paramètres)
  - `setup_wizard_xbox.py` extrait de `setup_wizard.py` pour respecter la limite 500 lignes
  - Option `--device-code` ajoutée dans `scripts/spnkr_get_refresh_token.py` pour acquisition CLI
  - `msal>=1.28.0` ajouté comme dépendance optionnelle
  - Configuration Azure simplifiée : seul `client_id` requis (ni `client_secret`, ni `redirect_uri`)

- **Matrice d’impact** (`src/visualization/friends_impact_heatmap.py`)
  - Séparateurs verticaux (Plotly shapes) entre chaque colonne de match pour améliorer la lisibilité
  - Renommage i18n FR : « Heatmap d’Impact » → « Matrice d’Impact »

- **Documentation** (`docs/FR/CONFIGURATION.md`)
  - Guide Azure simplifié pour le Device Code Flow — étapes `client_secret` et `redirect_uri` supprimées

### Corrigé

- **Discord notifier** (`src/utils/discord_notifier.py`) — Embed allégé restauré quand tous les joueurs sont inactifs (avait été accidentellement supprimé)

### Tests

- **51 tests unitaires** (`tests/test_weapon_parser.py`, `tests/test_weapon_service.py`) : constantes, `find_frame_positions`, `build_frame_estimator`, `correlate_kills_to_weapons`, `WeaponExtractionService` (mocks, dry-run, upsert, erreurs), `WeaponKillsMixin` (upsert/conflit, bit marking)
- **28 tests** ajoutés/réécrits pour le Device Code Flow (`tests/test_msal_device_flow.py`, `tests/test_auth.py`, `tests/test_xbox_oauth.py`) : `authorization_pending`, `slow_down`, pattern sans secret, `get_spartan_tokens`, `resolve_player_identity`
- **4 041 tests, 0 failure**

### Supprimé

- **Flux OAuth redirect Xbox** — `build_xbox_auth_url()`, `generate_oauth_state()`, `exchange_code_for_refresh_token()`, `run_xbox_oauth_callback()`, `_handle_xbox_oauth_callback()` supprimés ; remplacés par le Device Code Flow
- **`client_secret` / `redirect_uri`** — Plus nécessaires pour l’obtention du token ; variables `SPNKR_AZURE_CLIENT_SECRET` et `SPNKR_AZURE_REDIRECT_URI` dépréciées
- **`scripts/backfill/backfill_weapon_kills.py`** — Script standalone supprimé (violait CLAUDE.md : le backfill doit passer par `scripts/backfill_data.py`)

---
## [5.5.0] - 2026-03-06

### Ajouté

- **Page Comparaison de sessions entièrement revue** (`src/ui/pages/session_compare.py` et modules associés)
  - Répartition des résultats : 2 donuts W/L/T/DNF par session avec taux de victoire au centre
  - Highlights : meilleur/pire match par session (ratio F/D, nom du mode)
  - Courbe F/D + précision : K/D renommé F/D, précision sur axe Y secondaire (tirets), durée de vie en hover
  - Modes joués : barres horizontales groupées par session
  - Tableau par carte : victoires/défaites par carte pour chaque session
  - Net score cumulé : coloration des marqueurs par score de performance (vert ≥70 / orange ≥45 / rouge <45) + overlay LUSR ou CSR sur axe secondaire (détecté automatiquement depuis `match_skill_rank`)
  - Profil de participation : radar opaque remplacé par barres horizontales groupées ; seuils mis à l'échelle par nombre de matchs

- **Wizard de configuration — Configuration initiale guidée** (`src/ui/pages/setup_wizard.py` + `setup_wizard_logic.py`)
  - Deux parcours : **Xbox Express** (recommandé, 2 étapes) et **Azure manuel** (avancé, 3 étapes)
  - Cards CSS personnalisées avec icônes, barre de progression animée, étapes numérotées
  - Logique séparée de l'UI (`SetupStatus`, `validate_azure_credentials()`, `validate_gamertag()`, `create_player_profile()`, `save_azure_credentials()`)
  - Guard dans `main()` : le wizard s'affiche automatiquement si credentials ou joueur manquants
  - i18n FR/EN (~49 clés) dans `src/ui/i18n/setup.py`

- **Xbox OAuth — Connexion Xbox en 1 clic** (`src/ui/xbox_oauth.py` + `xbox_oauth_ui.py`)
  - Flux complet : URL Microsoft → callback `?code=XXX&state=YYY` → échange code → refresh_token → spartan/clearance tokens → résolution gamertag+XUID → provisionnement automatique
  - `xbox_oauth.py` (436L) : logique OAuth pure sans dépendance Streamlit
  - `xbox_oauth_ui.py` (163L) : composant Streamlit intégré dans Paramètres (bouton login, statut, déconnexion)
  - Protection CSRF avec `state` aléatoire validé au retour du callback
  - i18n FR/EN dans `src/ui/i18n/pages/xbox.py`

- **Provisionnement automatique** (`src/app/player_provisioning.py`)
  - `provision_player()` : crée `data/players/{gamertag}/stats.duckdb` + table `sync_meta` + enregistre dans `db_profiles.json` — idempotent

- **État d'authentification** (`src/utils/auth.py`)
  - `AuthStatus` dataclass + `get_auth_status()`, `check_credentials()`, `write_env_local()` (écriture/mise à jour de `.env.local` en préservant les commentaires)

- **Compatibilité macOS / Linux** — `LevelUp.sh` (nouveau) : lanceur premier-lancement équivalent à `LevelUp.bat` pour macOS/Linux, écrit en POSIX sh (sans bashism — compatible macOS bash 3.2, dash, zsh). Détecte Python 3.10+ via binaires versionnnés (`python3.12` → Homebrew), chemins Homebrew Intel/Apple Silicon (`/opt/homebrew`, `/usr/local`), puis générique. Messages d'aide ciblés par distribution. `run.sh` corrigé cross-platform. `launcher.py` enrichi : candidats Python versionnnés, chemins Homebrew, `doctor` cross-platform.

- **`launcher.py setup`** — Commande d'installation interactive : détecte Python (py launcher → PATH → emplacements standard → installation via winget), crée le `.venv`, installe les dépendances (`pip install -e ".[spnkr]"`). Supporte `--update` pour mettre à jour un environnement existant.

- **`launcher.py doctor`** — Diagnostic complet de l'environnement : OS, Python, venv, versions des packages critiques vs attendues, nombre de joueurs configurés, présence de `metadata.duckdb`

- **Packaging portable** (`packaging/build_release.py`)
  - Génère un zip autonome `LevelUp-v{version}-win64-portable.zip` contenant Python Embeddable 3.12 (~15 Mo) + le projet complet
  - Premier lancement : installation automatique des dépendances via pip

- **Release GitHub Actions** (`.github/workflows/release.yml`)
  - Déclenché sur push de tag `v*.*.*`
  - Build du zip portable + publication automatique en GitHub Release

- **Mode portable `%APPDATA%`** (`src/utils/paths.py`, `auth.py`, `env.py`)
  - Données stockées dans `%APPDATA%/LevelUp/` (Windows) ou `$XDG_DATA_HOME/levelup/` (Linux) quand pas de `.venv` à la racine
  - Mode développeur : `./data/` si `.venv` existe
  - Override possible via variable d'environnement `LEVELUP_DATA`
  - `.env.local` cherché dans `DATA_DIR` en priorité, puis à la racine du repo

- **Fallback token DB** (`src/ui/profile_api_tokens.py`)
  - Fallback 3 : lecture du refresh_token depuis `sync_meta` de la DB joueur si absent des variables d'environnement

- **Documentation**
  - `docs/CONFIGURATION.md` : réécriture complète avec sommaire, guide Azure pas-à-pas avec 11 captures d'écran annotées
  - `docs/FR/CONFIGURATION.md` : version FR mise à jour
  - `docs/SYNC_GUIDE.md` : réécriture avec architecture sync v5.1, diagramme ASCII
  - `docs/FR/SYNC_GUIDE.md` : mise à jour

- **Migrations de schéma automatiques** (`src/data/migration/`) — runner versionné appliqué automatiquement au démarrage (`launcher.py → _run_migrations()`). Chaque DB (`player`, `shared`, `shared_pve`) trace les migrations dans une table `schema_migrations`. 11 migrations initiales enregistrées. Pour ajouter un changement de schéma : créer une fonction `ensure_xxx` idempotente dans `src/data/sync/migrations.py`, créer le step dans `src/data/migration/steps/` et l'importer dans `steps/__init__.py`.

### Corrigé

- **CSRF** (`streamlit_app.py`) — Correction comparaison `_xbox_state != _xbox_state` (auto-comparaison, toujours False) → `_xbox_state != _expected_state`
- **`_repo_root` indéfini** (`src/ui/profile_api_tokens.py`) — `_repo_root()` jamais importée → remplacée par `REPO_ROOT` depuis `src.utils.paths`
- **DuckDB retry élargi** (`src/data/sync/_engine_connections.py`) — `except duckdb.IOException` → `except duckdb.Error` + délai retry `0.15s → 0.5s`
- **GC mode sync** (`src/ui/_sync_duckdb_ops.py`) — `gc.collect()` + `time.sleep(0.3)` pour libérer les handles fichiers DuckDB sous Windows
- **Guard OAuth consumed** (`streamlit_app.py`) — Flag `_xbox_oauth_consumed` pour éviter le double-traitement du callback au rerun Streamlit
- **Isolation test webhook** (`tests/test_monitor_uptime.py`) — Patch `get_secret` au lieu de manipuler `os.environ` pour éviter le rechargement `.env.local`

### Tests

- **75 tests ajoutés** (1 482 lignes) couvrant l'ensemble des nouveaux modules :
  - `test_auth.py` (13 tests) : `AuthStatus`, `get_auth_status()`, `write_env_local()`
  - `test_setup_wizard_logic.py` (20+ tests) : `SetupStatus`, validations, création de profil
  - `test_xbox_oauth.py` (18 tests) : URL OAuth, échange de code, store/load token, provisionnement
  - `test_xbox_oauth_callback_e2e.py` (9 tests) : flux complet code→player, erreurs, CSRF
  - `test_setup_wizard_page.py` (15 tests) : UI mockée (MockStreamlit), modes Xbox/Azure, progression

### Supprimé

- **`scripts/_archive/`** — 89 fichiers de code mort supprimés (anciens scripts d'analyse d'armes, diagnostics, patchs i18n, utilitaires obsolètes)
- **`requirements.txt`** — Supprimé, remplacé par `pyproject.toml` (source unique de vérité pour les dépendances)
- **`setup.bat`** — Remplacé par `LevelUp.bat` (détection Python améliorée, installation via winget, utilisation de `pip install -e .`)
- **`scripts/install_dependencies.py`** — Workaround MSYS2 SSL, utilisait `requirements.txt`
- **`scripts/setup_env.ps1`**, **`scripts/setup_env.sh`**, **`scripts/activate_env.sh`** — Remplacés par `launcher.py setup`
- **`tests/test_spnkr_refactoring.py`** — Tests pour du code archivé supprimé

### Maintenance

- Rangement racine : `ACKNOWLEDGMENTS.md`, `CHANGELOG.md`, `CONTRIBUTING.md` déplacés vers `docs/`
- Scripts déplacés : `activate_env.sh`, `run_monitor_hidden.vbs` → `scripts/`
- `LevelUp.bat` remplace `setup.bat` comme point d'entrée Windows
- `Dockerfile` et `e2e-browser-optional.yml` mis à jour pour utiliser `pyproject.toml` au lieu de `requirements.txt`
- `run.sh` redirige vers `launcher.py setup` au lieu de `activate_env.sh`

## [5.4.0] - 2026-03-06

### Ajouté

- **Page Explorer — recherche et navigation unifiée dans les matchs** (`src/ui/pages/explorer.py`)
  - Remplace l'ancienne page "Match" avec 6 modules (explorer, explorer_results, explorer_enrich, explorer_data, explorer_logic, match_table_html)
  - Filtres en cascade : date, escouade, type, playlist, mode, carte
  - Recherche floue par gamertag avec suggestions et résolution XUID
  - Tableau HTML OS-style avec KDA, MMR delta, performance, liens deep-link
  - Deep linking : `?page=Explorer&gamertag=XXX` ou `&match_id=XXX`
  - Badges encounter : rival, mentor, proie
  - i18n FR/EN complet + logging structuré + 40 tests unitaires

- **Historique des rencontres — section sous le scoreboard** (`src/ui/pages/match_view_encounters.py`)
  - Tableau HTML affiché sous le scoreboard sur la page Vue Match
  - Par joueur non-ami : fréquence de rencontres, répartition allié/ennemi, win rate allié/ennemi, K/D croisé, date de dernière rencontre
  - Tri : ennemis en premier, puis alliés ; dans chaque groupe par `total_encounters DESC`
  - Badges automatiques : **Dur à cuire**, **Allié+**, **Coriace**

- **Loader SQL dédié** (`src/data/repositories/_encounter_loader.py`)
  - `load_encounter_stats()` — 3 CTEs sur `shared_matches.duckdb`

- **Logique pure testable** (`src/ui/pages/match_view_encounters_logic.py`)
  - `EncounterStats` (Pydantic v2), `Badge`, `build_friends_set()`, `compute_encounter_badges()`
  - 28 tests unitaires dans `tests/test_match_view_encounters.py`

### Refactoring & Architecture

- **Split `transformers.py` (2 095L → package)** — `src/data/sync/transformers/` avec 7 sous-modules (`_helpers`, `_match`, `_skill`, `_events`, `_medals`, `_personal_scores`, `_pve`) + `__init__.py` ré-exportant tout ; aucun breaking change
- **Split `filters_render.py` (1 460L → 4 modules)** — `_filters_period.py`, `_filters_session.py`, `_filters_cascade.py` extraits
- **`_SyncProtocol`** (`src/data/sync/_protocol.py`) — contrat `Protocol` explicite pour les 8 mixins du `DuckDBSyncEngine` ; élimine 70+ `# type: ignore[attr-defined]`
- **`PageContext` + `MatchViewParams`** (`src/app/_page_context.py`) — types réels à la place de 5 champs `Any`
- **`SessionKeys` / `SK`** (`src/app/session_keys.py`) — 20+ clés `st.session_state` centralisées
- **`_sql_fragments.py`** (`src/data/query/_sql_fragments.py`) — source de vérité unique pour `WIN_RATE_EXPR` (dénominateur WIN+LOSS, NULLIF division) ; 7 duplications supprimées dans `analytics.py` et `trends.py`
- **Dettes techniques v4→v5 supprimées** : guard `_PERF_SCORE_AVAILABLE` (always-True), dead method `_ensure_performance_score_column()`, magic number `outcome == 4` → `Outcome.DID_NOT_FINISH`
- **Système de logs centralisé** (`src/utils/log_config.py`) — `setup_app_logging()` : logs fichiers uniquement (`data/logs/app.log` 5 Mo×3, `data/logs/sync.log` 10 Mo×5), aucune sortie console ; `setup_script_logging()` pour les scripts CLI ; `log_duration()` context manager avec seuil ms configurable. Câblé dans : lancement app, chargement joueur, sélection session, changements filtres, chargement DataFrame, KPIs, navigation match (boutons dernier match / carnage / match précédent), sync UI, backfill CLI, tailscale, RAG. `data/logs/` exclu du dépôt.
- **`.gitattributes`** — enforce `eol=lf` sur tout le dépôt ; résout les conflits pre-commit mixed-line-ending sur Windows
- **`pyproject.toml`** — `per-file-ignores` pour `scripts/*` et `launcher.py` (complexité tolérée dans les scripts utilitaires)
- **Enforcement qualité** : `scripts/check_code_size.py` (ratchet 247 violations connues), `tests/test_code_quality.py` (3 tests qualité structurelle), règles CLAUDE.md 13-17

### Corrections de bugs

- **Filtres auto-invalidation post-sync** — `_filters_db_key_{player}` remplace le booléen write-once ; les filtres se réinitialisent quand la DB change (sync, CLI, backfill, changement de profil)
- **Citations calculées post-sync** (`src/data/citations_backfill.py`) — module incrémental appelé après chaque sync ; plus de matchs sans citations
- **SyncLock câblé à l'UI** — `SyncLock(timeout=0)` protège contre les syncs concurrents inter-processus ; flush WAL DuckDB avant `end_sync_mode()`
- **Tailscale guard process-level** — `threading.Event` module-level remplace `st.session_state` ; une seule notification Discord par démarrage de processus
- **Fausse alerte Discord webhook** — skip du check si Doppler est actif ; chargement `.env.local` avant vérification
- **`_PERF_SCORE_AVAILABLE` manquant** (`src/data/sync/_performance.py`) — variable absente après le split en mixins ; guard `try/except ImportError` ajouté ; corrige `NameError` à l'exécution
- **NaN-check fragile** (`match_view.py`) — `x == x` (idiome NaN flottant) → `x is not None`
- **i18n** — 2 clés `PAIR_FR` tronquées restaurées, doublon `tm_session_trend` supprimé, 343 entrées redondantes nettoyées (399 → 56 entrées utiles)
- **Détection backfill per-player** (`detection.py`) — les 6 flags per-player (medals, personal_scores, performance_scores, accuracy, shots, enemy_mmr) vérifient les données réelles du joueur au lieu du bitmask global `backfill_completed` ; corrige un masquage entre joueurs lors du premier sync ; `_player_done_guard()` + 15 tests multi-joueur + 9 tests adaptés

---

## [5.3.0] - Non publié

### Ajouté

- **LUSR (LevelUp Skill Rank) — Système de rating TrueSkill 2 per-groupe** (`src/analysis/`)
  - `skill_rating_config.py` : constantes TrueSkill 2, tiers Bronze→Onyx I-VI, score composite 5 composantes
  - `playlist_groups.py` : 6 groupes Halo Infinite isolés (ranked 1.00, arena 0.80, tactical 0.70, btb 0.60, social 0.40, fun 0.15) avec détection par `pair_name` prefix ou `playlist_name`
  - `skill_rating.py` : algorithme complet — `PlayerState` par groupe, `compute_composite_score()`, `trueskill_update()`, `compute_enemy_strength()`, inactivité par groupe, `compute_skill_ratings_batch()` séquentiel
  - `skill_rating_calibration.py` : module de calibration des poids COMPOSITE_WEIGHTS par comparaison avec `team_mmr` API (grid search aléatoire, métrique MAE ou corrélation Pearson)
  - 68 tests unitaires couvrant l'algorithme, les groupes, l'inactivité, les tiers et la calibration

- **LUSR per-groupe : état TrueSkill indépendant par contexte**
  - `existing_states: dict[str, PlayerState]` remplace `existing_state: PlayerState` — un match ranked n'affecte plus le rating arena
  - `states.setdefault(group, PlayerState())` crée un état au premier match de chaque groupe
  - Inactivité, historique précision et σ decay sont désormais par-groupe

- **Backfill LUSR/CSR** (`scripts/backfill_data.py`, `scripts/backfill/`)
  - `--lusr` / `--force-lusr` : calcul local du LUSR depuis `shared.match_participants` (séquentiel, incrémental)
  - `--csr` / `--force-csr` : récupération CSR depuis l'API Halo pour les matchs ranked
  - `compute_lusr_for_player()` dans `strategies.py` : UPSERT dans `match_skill_rank` avec `rating_delta`, tier et tier_label
  - Table `match_skill_rank` créée automatiquement par `ensure_match_skill_rank_table()` dans `migrations.py`
  - Bits backfill : `lusr = 1 << 16` (65536), `csr = 1 << 17` (131072) dans `BACKFILL_FLAGS`

- **Flags SyncScope** : `lusr`, `force_lusr`, `csr`, `force_csr` dans `src/data/sync/scope.py`

- **Modèle de données CSR** (`src/data/sync/models.py`, `src/data/sync/transformers.py`)
  - `SkillParticipantUpdate` étendu : `pre_match_csr`, `post_match_csr`, `csr_tier`, `csr_sub_tier`
  - Extraction `RankRecap.PreMatchCsr` / `PostMatchCsr` dans `transform_all_skill_stats()`

- **Visualisation LUSR** (`src/visualization/timeseries_combat.py`)
  - `plot_lusr_timeseries()` : zones de tier semi-transparentes, bande de confiance `rating ± deviation`, tendance lissée 20 matchs

- **UI — Page Carrière et Vue Match** (`src/ui/pages/`)
  - `career.py` : cartes visuelles par groupe (image rang 90px centrée, badge LUSR/CSR, delta ▲/▼) + sélecteur de groupe (`st.selectbox`) pour le graphe d'évolution — remplace le tableau en expander et les onglets
  - `match_view.py` : onglet 🏅 Rang avec badge rang, barre de progression colorée, delta vert/rouge

- **Calibration CLI**
  - `python -m src.analysis.skill_rating_calibration --player <GT> [--n-samples 300] [--metric corr]`
  - Grid search sur le simplexe des poids (distribution Dirichlet uniforme, graine reproductible)
  - Affiche les poids optimaux prêts à copier dans `skill_rating_config.py`

- **Notifications Discord post-sync/backfill** (`src/utils/discord_notifier.py`)
  - Nouveau module failsafe — aucune dépendance externe (stdlib `urllib.request` uniquement)
  - Envoi d'un Rich Embed Discord à la fin de chaque `sync.py` et `backfill_data.py`
  - Contenu de l'embed : opération, heure début/fin, durée totale, nombre de joueurs et matchs traités
  - Par joueur : matchs synchronisés (ou traités par backfill), complétude des données (médailles + events), dernier match (carte, mode, FDA, résultat, playlist)
  - Couleur de la barre : vert ✅ (tout OK), jaune ⚠️ (données incomplètes), rouge ❌ (erreur)
  - Flag `--no-discord` sur `sync.py` et `backfill_data.py` pour désactiver ponctuellement
  - `notify_operation_done()` : entrypoint public — `disabled=True` court-circuite immédiatement
  - `fetch_last_match_info(xuid)` : SQL sur `shared_matches.duckdb` (JOIN `match_registry` + `match_participants`)
  - `count_new_matches(xuid, gamertag, since)` : compte les matchs avec `first_sync_at >= since`
  - `count_matches_missing_data(xuid)` : compte les matchs avec `medals_loaded=FALSE OR events_loaded=FALSE`

- **Configuration webhook Discord sécurisée**
  - Toggle `discord_notifications_enabled: false` dans `app_settings.json` (pas de secrets dans ce fichier)
  - URL webhook lue depuis `DISCORD_WEBHOOK_URL` dans `.env.local` (gitignored) via `_load_dotenv_if_present()`
  - Fallback rétrocompatible sur la clé `discord_webhook_url` dans `app_settings.json`
  - Section documentée dans `.env.local.example`

- **Internationalisation FR/EN complète (i18n)** (`src/ui/i18n/`)
  - Package i18n dédié avec modules spécialisés : `common.py`, `pages.py`, `widgets.py`, `viz.py`, `cli.py`
  - Fonctions : `t(key, lang=None)` (UI Streamlit), `viz_t(key, lang)` (Plotly), `discord_t(key, **kwargs)` (Discord), `ct(key, **kwargs)` (CLI/scripts)
  - Langue stockée dans `st.session_state["lang"]` (Streamlit) ou variable d'env `LEVELUP_LANG` (scripts)
  - Sélecteur de langue 🇫🇷/🇬🇧 dans la sidebar (`_render_lang_selector()` dans `src/app/sidebar.py`)
  - Trois champs dans `AppSettings` : `lang`, `discord_lang`, `cli_lang` (défaut `"fr"`)
  - `src/ui/translations.py` bilingue : `translate_playlist_name(name, lang)` et `translate_pair_name(name, lang)` — conserve le regroupement `" on Map"` et les préfixes Halo (Arena, BTB, Ranked)
  - `src/analysis/mode_categories.py` : `normalize_pair_name_to_mode_ui(pair_name, lang)` bilingue
  - `src/utils/discord_notifier.py` entièrement bilingue : `_format_player_field`, `build_embed_payload`, outcomes (🏆/💀/⚖️/🚶), KDA (`{k}K / {d}D / {a}A` vs `{k}F / {d}D / {a}A`), labels opération, footer
  - `src/visualization/distributions_outcomes.py` bilingue : traces Wins/Losses/Ties/Unfinished, buckets temporels (match/hour/day/week/month), heatmap win rate (jours EN/FR), `plot_matches_at_top_by_week` (Others/Top Rate)
  - `src/visualization/antagonist_charts.py` bilingue : `plot_duel_history` traduit Win/Loss/Tie dans l'annotation de duel
  - `src/ui/pages/win_loss.py` : tous les appels viz passent `lang=get_lang()`

### Modifié

- **Algorithme LUSR — mise à jour Elo-style (`K_ELO = 32`)** remplace la zone draw TrueSkill
  - Cause racine de la divergence : `v_draw(t > 0)` donnait des deltas positifs même sur composite=0.5, créant un drift infini quand `state.mu > INITIAL_MU` ou quand le joueur sur-fragait ses `kills_expected`
  - Nouvelle formule mu : `delta_mu = K_ELO × (composite − 0.5) × weight_factor` → ZÉRO exact à composite=0.5, indépendant de `mu_opp`
  - Sigma conserve la réduction TrueSkill évaluée à t=0 (symétrique, `mu_opp` influence `c²` uniquement)
  - Résultat : ratings stabilisés — SpartanA (Diamant V) → Platine IV BTB / Platine VI Arena / Diamant IV Ranked, SpartanB/SpartanC → Or II-IV selon mode
- **Score composite calibré sur 1765 matchs** (SpartanA, SpartanC, SpartanB — Argent → Diamant)
  - Signal cible : `individual_mmr = team_mmr × (kills_expected / ke_avg_match)`
  - Pondération par `nb_matchs × amélioration_MAE` : SpartanA 36.7%, SpartanC 40.0%, SpartanB 13.3%
  - Nouveaux poids : kills_vs_expected=31%, deaths_vs_expected=28%, damage_efficiency=23%, accuracy_delta=13%, win_factor=5%
- **Élimination du biais damage_efficiency** : `PlayerState.damage_eff_history` per-groupe — le composant damage utilise un delta vs historique personnel (comme accuracy_delta) au lieu de la valeur brute
- **Ancrage mu_opp sur `state.mu`** : `compute_enemy_strength` utilise `player_mu=state.mu` comme base d'estimation des adversaires (matchmaking met des joueurs de niveau similaire)
- **Paramètres d'inactivité réduits** : `INACTIVITY_SIGMA_PER_DAY` 3.5→1.0, `MAX_INACTIVITY_DAYS` 30→14 — évite les swings de ±200 pts après une longue pause
- **Seed sigma CSR réduit** : `PlayerState.from_csr()` démarre à `sigma=MIN_SIGMA` (60) au lieu de `INITIAL_SIGMA × 0.6` (210) — le CSR est un ancrage fort, démarrer en état stable évite la volatilité initiale

- **Page Carrière — Comparaison XP & projections multi-joueurs** (`src/ui/pages/career.py`, `career_logic.py`, `career_data.py`)
  - Pour chaque joueur possédant un refresh token, le graphe affiche désormais ses courbes côte à côte avec le joueur courant :
    - Courbe XP réelle (lignes + marqueurs, couleur distincte par joueur)
    - Courbe XP estimée pré-sync (pointillés même couleur) — interpolation linéaire sur les matchs antérieurs au premier sync
    - Projection « à ce rythme » → Héros (tirets) et projection optimiste défis + boost×2 (tirets-points)
    - Toutes les courbes secondaires masquées par défaut — cliquer dans la légende pour les afficher
  - **Niveau de précision variable** selon l’historique disponible :
    - Niveau 1 (fallback) : XP total / jours depuis le premier match connu — actif dès le première sync
    - Niveau 2 (delta réel) : delta XP inter-snapshots / jours actifs — plus précis, s’active automatiquement quand le joueur a joué entre deux syncs
  - Nouvelles clés i18n : `career_xp_other_estimated`, `career_projection_other_hero`, `career_projection_other_optimistic`
  - `_compute_fallback_xp_per_day()` ajoutée dans `career_logic.py`

- **Page Carrière — Courbe XP estimée pré-sync** (`src/ui/pages/career.py`)
  - Trace violette pointillée estimant l'XP pour les ~561 matchs joués avant le premier sync
  - XP moyen/match = `first_xp / n_matchs_pré_sync` — la courbe part de ~0 au match le plus ancien et rejoint le premier snapshot réel
  - Visuellement distincte de la courbe XP réelle (violet `#CE93D8` pointillé)

- **Page Carrière — Courbes de projection vers le rang Héros** (`src/ui/pages/career.py`)
  - **Projection standard** (orange, tirets) : extrapole depuis le rythme actif XP/jour en excluant les gaps d'inactivité > 14 jours
  - **Projection optimiste** (vert, tirets-points) : ajoute les défis hebdomadaires (950 XP/semaine = 4×50 + 3×100 + 3×150) et le défi quotidien (500 XP/jour), le tout avec boost XP ×2 — soit +4 450 XP/semaine en défis
  - Les deux courbes masquées par défaut — cliquer sur la légende pour les afficher
  - Ligne horizontale dorée au seuil Héros (9 319 350 XP)
  - Projection plafonnée à 10 ans pour éviter les graphes infinis
  - Légende déplacée en dessous du graphe (centrée)
  - 23 tests unitaires dans `tests/test_career_xp_projection.py`

### Corrigé

- **20 tests pré-existants corrigés** suite à la migration v5.1 (architecture shared)
  - Groupe A (assertions/fixtures) : `test_backfill_bitmask`, `test_backfill_detection`, `test_xuid_resolution_regression` (×2), `test_post_refactor_perf_contracts`, `test_data_services_contracts`, `test_media_components_sprint4` (×2), `test_media_improvements`, `test_legacy_free_global`
  - Groupe B (mocks v4→v5) : `test_lazy_loading` (×5 — `_get_match_source` v5.1), `test_data_contract_sessions` (réécriture fixture v5 shared + player_match_enrichment)
  - Groupe C (source + mocks) : `test_sessions_integration` (fallback DB production masqué par `__file__` patch), `test_duckdb_repository_schema_contract` (schéma `xuid/gamertag` dans shared fixture), `test_teammates_impact_tab` (×2 — mock `_ensure_shared_attached` + `_load_highlight_events`)

---

## [5.2.0] - 2026-02-20

### Ajouté

- **Filtres v5.2 — Persistance intent-based** (`src/ui/filter_state.py`)
  - `FilterPreferences` : dataclass sauvegardée en JSON par joueur
  - Modes persistés : `playlist_mode`, `mode_mode`, `map_mode` (`"exclude"` / `"include"`)
  - Listes d'exclusions : `excluded_playlists`, `excluded_modes`, `excluded_maps`
  - `_detect_filter_mode()` : heuristique 70/30 — si > 70% des options sont cochées, mode "exclude" ; sinon "include"
  - `reconcile_filter_prefs()` : auto-réconciliation lors de l'apparition de nouvelles options — nouvelles playlists/modes/cartes incluses par défaut sans reset des préférences existantes
  - 45 tests unitaires dans `tests/test_filter_state.py`

- **Filtres v5.2 — Sélecteur "Type d'expérience"** (`src/app/filters_render.py`)
  - Pré-filtre statique : "PVP non classé", "PVP classé", "PVE (Firefight)" activant le filtre `is_firefight`
  - Cascade suppression correcte : modes/cartes calculés depuis `dropdown_base` complet (avant filtre playlist)
  - Intégration des `FilterPreferences` dans le rendu des filtres cascades

- **Stats PvE / Firefight v5.2 — Base dédiée `shared_pve.duckdb`**
  - Nouvelle base `data/warehouse/shared_pve.duckdb` séparée de `shared_matches.duckdb` (évite les colonnes NULL sur 90%+ des matchs PvP)
  - Table `pve_match_stats` : stats par joueur par match Firefight — waves, boss kills, kills par type d'ennemi (Banished : Grunt, Elite, Jackal, Brute, Hunter, Skimmer ; Forerunner : Crawler, Soldier, Knight, Warden)
  - `ensure_pve_schema()` dans `src/data/sync/migrations.py` — création idempotente du schéma
  - `PVE_SCHEMA_DDL` : DDL complet + index `idx_pve_xuid` + `idx_pve_match_id`

- **Stats PvE — Modèles Python** (`src/data/sync/models.py`)
  - `PveMatchStatsRow` : dataclass avec 20 colonnes (waves, boss, ennemi par type, pve_bits)

- **Stats PvE — Transformer** (`src/data/sync/transformers.py`)
  - `extract_pve_stats(match_json)` : extraction pour tous les joueurs d'un match Firefight
  - `_find_pve_stats_dict(player)` : recherche récursive du bloc PvE (EliminationStats / PveStats / FirefightStats / détection par clés)
  - `_extract_enemy_kills_by_type(pve_dict)` : support double structure (champs directs `GruntKills` + sous-dict `EnemyKillsByType`)
  - `_is_firefight_match()` enrichie : 3 critères — `GameVariantCategory` (IDs 41, 42 validés sur JSON API réels), `UgcGameVariant.PublicName`, `Playlist.PublicName` (firefight/baptême/survive)

- **Stats PvE — Pipeline insertion** (`src/data/sync/batch_insert.py`)
  - `batch_insert_pve_stats(conn, rows)` : insertion batch avec `INSERT OR REPLACE`

- **Stats PvE — Bitmask** (`src/data/sync/constants.py`)
  - `PveBits(IntFlag)` : bitmask granulaire pour `pve_match_stats.pve_bits` — TOTAL_KILLS, BOSS_KILLS, GRUNT, ELITE, JACKAL, BRUTE, HUNTER, SKIMMER, SENTINEL, MARINE + combinaisons ALL_ENEMIES, FULL_PVE
  - `MatchBits.PVE_STATS = 1 << 20` : guard global dans `match_registry.backfill_completed` — posé pour tout match traité (Firefight ou non) pour éviter la re-détection infinie

- **Stats PvE — Sync Engine** (`src/data/sync/engine.py`)
  - `_pve_connection` : connexion lazy-init vers `shared_pve.duckdb`
  - `_pve_db_lock` : verrou asyncio dédié
  - `_get_pve_connection()` : lazy init + `ensure_pve_schema` au premier accès
  - `_try_insert_pve_stats(stats_json, match_id, shared_conn)` : extraction + insertion + pose du bit `MatchBits.PVE_STATS` — appelé dans `_process_new_match` et `_process_known_match`

- **Stats PvE — SyncScope** (`src/data/sync/scope.py`)
  - Champs `pve_stats: bool` et `force_pve_stats: bool` dans `SyncScope`
  - Registrés dans `_FORCE_MAP` et `_ALL_DATA_FIELDS`

- **Stats PvE — Détection backfill** (`scripts/backfill/detection.py`)
  - Double guard : `mr.is_firefight = TRUE AND (COALESCE(mr.backfill_completed, 0) & PVE_STATS) = 0`
  - `force_pve_stats` : ignore le guard, retourne tous les matchs Firefight
  - `MatchBits.PVE_STATS` ajouté à `compute_bits_needed_from_scope`

- **Stats PvE — CLI backfill** (`scripts/backfill/cli.py`)
  - Arguments `--pve-stats` et `--force-pve-stats`

- **Stats PvE — Orchestrateur backfill** (`scripts/backfill/orchestrator.py`)
  - `_backfill_pve_for_match()` : ouverture `shared_pve.duckdb`, `ensure_pve_schema`, `batch_insert_pve_stats`, pose du bit guard dans `match_registry`
  - Compteur `pve_stats_inserted` dans `_empty_result()`

- **Citations PvE** (`src/analysis/citations/engine.py`)
  - `load_match_pve_stats(match_id)` : lecture depuis `shared_pve.duckdb`
  - Fusion des stats PvE dans `match_stats` avant calcul des citations
  - `pve_stat` reconnu comme `mapping_type` (traité identiquement à `stat`)

- **81 nouveaux tests** :
  - `tests/test_filter_state.py` : 45 tests — `FilterPreferences`, `_detect_filter_mode()`, `reconcile_filter_prefs()`, save/load
  - `tests/test_pve_transformers.py` : 36 tests — `_is_firefight_match()`, `_extract_enemy_kills_by_type()`, `extract_pve_stats()`, schéma DuckDB, batch insert, `PveMatchStatsRow`, `PveBits`, `SyncScope.pve_stats`

- **Scoreboard "Dernier match"** (`src/ui/pages/match_view_players.py`, `src/data/repositories/_roster_loader.py`)
  - `load_match_scoreboard(match_id)` : requête DuckDB joignant `match_participants` + `xuid_aliases` + sous-requête `medals_earned` (Perfect Kill, ID 1512363953). 20 champs par joueur, trié par `(team_id, rank)`.
  - `render_match_scoreboard()` : tableau HTML par équipe avec 18 colonnes — Gamertag, Rang, Score, Frags, Morts, Assist., FDA, Folie meurtrière, Tirs à la tête, Frags parfaits, Tirs, Tirs au but, Précision, Corps à corps, Armes lourdes, Dégâts infligés, Dégâts subis, Durée de vie moy.
  - Gestion N équipes + joueurs sans `team_id` (NULL → groupe séparé en fin)
  - En-têtes couleur Okabe-Ito : bleu `#0072B2` pour l'équipe du joueur, vermillon `#D55E00` pour les adversaires
  - Ligne du joueur surlignée (cyan `#00e5ff`)
  - Résolution gamertags via `load_match_gamertags_fn` (même pipeline que l'ancien roster)
  - CSS `.os-scoreboard` / `.os-sb-*` avec wrapping colonnes (`max-width: 80px`, `word-break`)
  - Remplace la section "Joueurs" (roster) supprimée

- **Tokens per-player pour endpoints player-gated** (`src/data/sync/api_client.py`, `src/ui/profile_api_tokens.py`)
  - `SPNKR_OAUTH_REFRESH_TOKEN_<GT_NORMALISÉ>` dans `.env.local` pour chaque joueur (ex: `_SPARTANC`, `_MON_GT_2`)
  - Normalisation : `re.sub(r"[^A-Za-z0-9]", "_", gt.strip()).upper()`
  - `get_tokens_for_player(gamertag)` : async, retourne `Tokens | None` — skip + warning si absent (pas de fallback global sur endpoint restreint)
  - `get_player_token_env_key(gamertag)` : retourne la clé env normalisée
  - `profile_api_tokens.get_tokens()` enrichi : param `gamertag` optionnel — priorité token joueur > token global (fallback naturel pour endpoints publics)
  - `profile_api.py`, `get_profile_appearance()` : param `gamertag` propagé jusqu'au fetch SPNKr
  - `load_profile_api()` : dérive le gamertag depuis la DB et le passe à `get_profile_appearance()` — corrige l'adornment/career rank pour les joueurs non-propriétaire du token global

- **Sync Career Rank player-gated** (`src/data/sync/engine.py`)
  - `sync_career_rank()` utilise `get_tokens_for_player()` — skip silencieux + warning si absent
  - Persiste `spartan_id` dans `career_progression` (colonne ajoutée via migration `add_spartan_id_to_career_progression()`)
  - `CareerRankRow.spartan_id` dans `src/data/sync/models.py`

- **Spartan ID dans le hero banner** (`src/ui/styles.py`, `src/app/main_helpers.py`)
  - `get_hero_html()` : nouveau paramètre `spartan_id` — affiché dans la section career-rank sous le label de rang (`.career-rank__spartan-id`)
  - `render_profile_hero()` : charge `spartan_id` depuis `career_progression` (DB, source de vérité) et le passe au hero HTML
  - CSS `.career-rank__spartan-id` : style compact, semi-transparent, lettres espacées

- **32 nouveaux tests** (`tests/test_player_tokens.py`)

### Modifié

- **Accessibilité daltonisme — Migration palette Okabe-Ito** (`src/visualization/`)
  - 7 fichiers de visualisation mis à jour : `antagonist_charts.py`, `performance.py`, `objective_charts.py`, `participation_charts.py`, `team_dominance_timeline.py`, `match_impact_timeline.py`, `friends_impact_heatmap.py`
  - Remplacement des couples rouge/vert néon saturés (incompatibles deuteranopie et protanopie) par la palette **Okabe-Ito** (Wong 2011), référence internationale pour les graphiques accessibles
  - Correspondances principales : vert néon `#00ff00` → vert bleuté `#009E73` · rouge `#ff4444` → vermillon `#D55E00` · magenta `#ff66ff` → rose mauve `#CC79A7` · couleurs équipe `#3DFFB5`/`#FF4D6D` → bleu `#0072B2`/vermillon `#D55E00`
  - Chaque palette documentée avec les anciens hex et la justification dans un bloc de commentaires

- **`_is_firefight_match()`** — Fusion des deux définitions dupliquées en une seule fonction unifiée couvrant les 3 critères (GameVariantCategory + UgcGameVariant.PublicName + Playlist.PublicName)

### Déprécié

- **`display_name_from_xuid()` et `get_xuid_aliases()`** (`src/ui/aliases.py`) — Marquées `.. deprecated::`. Utiliser `load_match_gamertags_fn` pour le contexte match. Conservées pour scripts/migration/export.

### Supprimé

- **Section "Joueurs" (roster)** de la page Dernier match — Remplacée par le scoreboard. `render_roster_section` n'est plus appelée depuis `match_view.py`.

### Corrigé

- **Duplication `_is_firefight_match()`** — Deux définitions coexistaient dans `transformers.py`. La deuxième écrasait silencieusement la première, rendant inopérante la détection via `UgcGameVariant`. Fusion en une seule définition complète.

---

## [5.1.0] - 2026-02-17

### Ajouté

- **Module `src/data/sync/scope.py`** — Dataclass **SyncScope** centralisant les flags
  - Remplace les 30+ kwargs booléens copiés dans 6 fichiers (cli → backfill_data → orchestrator → detection → API)
  - `SyncScope.from_cli_args(args)` : construction depuis argparse
  - `SyncScope.make_all()` : factory pour `--all-data`
  - `resolve()` : implications automatiques (`all_data` → champs, `force_X` → X)
  - Propriétés : `has_any_option()`, `needs_api`, `needs_local_only`, `requested_types`
  - Registres : `_ALL_DATA_FIELDS`, `_FORCE_MAP`, `_REQUESTED_TYPE_MAP`
  - 98 tests unitaires dans `tests/test_sync_scope.py`
  - **Ajouter un nouveau type** : 1 champ dans SyncScope + 1 arg CLI + implémentation métier
- **Module `src/ui/streamlit_modern.py`** — Wrappers compatibilité Streamlit moderne
  - `fragment_if_available` : décorateur graceful-degradation pour `@st.fragment`
  - `PLOTLY_CLEAN_CONFIG` : config Plotly sans barre d'outils
  - `plotly_chart` : wrapper avec config propre par défaut
  - `HAS_FRAGMENT`, `HAS_NAVIGATION` : détection de version
- **Module `src/ui/vectorize_helpers.py`** — Remplacement vectorisé de `map_elements()`
  - `build_mapping()` : pré-calcul dict mapping sur valeurs distinctes
  - `vectorized_apply()` : apply vectorisé via `replace_strict()`
  - `safe_int_format()`, `format_score_pair()` : expressions Polars réutilisables
- **Helpers `get_shared_matches_path()`** — Fonctions centralisées dans `src/utils/paths.py`
  - `get_shared_matches_path()` : chemin absolu vers `shared_matches.duckdb`
  - `get_shared_matches_path_from_player()` : déduction depuis path joueur
- **Script `cleanup_legacy_tables.py`** — Suppression tables obsolètes
  - 9 tables supprimées : `match_stats`, `medals_earned`, `highlight_events`, `player_stats`, `xuid_aliases`, + 4 vues `mv_*`
  - Options : `--dry-run`, `--backup`, `--all`
  - Backups automatiques dans `backups/pre_cleanup/`
- **Vue matérialisée `mv_player_matches`** — Optimisation performance v5.1
  - Pré-calcul jointures match_participants + match_registry + metadata
  - Réduction parsing SQL de 170→10 lignes par requête
  - Gain performance : -70% parsing SQL
- **Cache Repository Streamlit** — `get_cached_repository_st()` avec `@st.cache_resource(ttl=3600)`
  - Connexion DB persistante entre pages UI
  - Gain : 80ms→<20ms connexion
- **Index DuckDB Performance** — 16+ index créés sur 9 tables
  - Index composites `(xuid, match_id)`, `(match_id, xuid)`
  - Index triés sur `start_time`
- **Cache schema metadata** — `_has_column()` et `_has_shared_mp_column()` cachés
  - Évite requêtes `information_schema` répétées
- **Scripts migration bannières LEGACY** — 5 scripts marqués + README.md
  - Bannière claire "HORS SERVICE POST-V5.1"
  - Documentation dans `scripts/migration/README.md`

### Modifié

- **`backfill_data.py` refactoré** — `main()` utilise `SyncScope.from_cli_args()` (−90 lignes)
  - Plus besoin de copier 30+ `args.X` deux fois pour `--all` et `--player`
- **`orchestrator.py` refactoré** — `backfill_player_data`, `backfill_all_players`, `_backfill_with_api` acceptent `scope=SyncScope`
  - Anciens kwargs conservés (marqués `LEGACY`) pour rétro-compatibilité
  - `requested_types` construit via `scope.requested_types` au lieu de 16 `if/append`
- **`detection.py` refactoré** — `find_matches_missing_data` accepte `scope=SyncScope`
  - Anciens kwargs conservés (marqués `LEGACY`) pour rétro-compatibilité
- **Bump Streamlit ≥1.37.0** — Requis pour `@st.fragment` et futures migrations `st.navigation`
- **Plotly `config={"displayModeBar": False}`** — Appliqué sur 69 `st.plotly_chart` (15 fichiers)
  - Suppression barre d'outils Plotly pour une UI plus propre
- **`@fragment_if_available`** — Décorateur appliqué sur 5 pages multi-charts
  - timeseries, session_compare, win_loss, objective_analysis, career
  - Réduit le re-render au fragment seul lors d'interactions filtre
- **`match_history.py` modernisé** — Remplacement HTML custom par `st.dataframe` + `column_config`
  - Suppression dead code : `_format_score_label`, `_fmt`, `_fmt_mmr_int`
  - Virtualisation native Streamlit pour tableaux larges
- **`st.navigation` lazy loading** — 11 page closures dans `streamlit_app.py`
  - `build_navigation()` + `render_page_selector_nav()` dans `page_router.py`
  - Fallback legacy `dispatch_page()` pour Streamlit < 1.36
  - Seules les pages visitées sont importées → -60% mémoire initiale
- **Centralisation `duckdb_read_only()`** — Context manager dans `src/utils/db.py`
  - 7 fichiers migrés (career, cache_loaders, cache_filters, media_library, multiplayer, data_loader)
  - `duckdb.connect` directs : 14 → 4 (restants : sync engine, écriture légitime)
- **Réduction `st.rerun()`** — 32 → 14 dans `src/`
  - `checkbox_filter.py` : 16 reruns → 0 via callbacks `on_click`/`on_change`
  - Trio button filters : `on_click=_apply_trio_filter`
- **Sécurisation `unsafe_allow_html`** — html.escape() sur données dynamiques
  - `kpi.py` et `performance.py` : XSS protection
  - `sidebar.py` brand : HTML → `st.header()` + `st.divider()`
- **Tests non-régression modernisation** — 30 tests dans `test_8ter_modernisation.py`
  - Couverture : staticPlot, fragments, st.navigation, duckdb_read_only, st.rerun, html.escape
- **Éradication complète `map_elements()`** — 28 occurrences remplacées dans 15 fichiers
  - Remplacement par `build_mapping()` + `replace_strict()` ou expressions Polars natives
  - Fichiers : filters.py, filters_render.py, win_loss.py, last_match.py, stats.py,
    match_view_charts.py, media_library.py, teammates_helpers.py, session_compare.py,
    session_compare_charts.py, duckdb_analytics.py, match_view.py, citations.py,
    teammates_service.py, media_indexer.py
- **Migration `xuid_aliases` → `shared_matches.duckdb`** — Source unique centralisée
  - 9 fichiers migrés pour lire depuis `shared.xuid_aliases` (13 955 rows)
  - Suppression fallbacks locaux `stats.duckdb`
  - Fichiers : `aliases.py`, `xuid.py`, `multiplayer.py`, `cache_loaders.py`, `engine.py`, `_roster_loader.py`, `sessions_backfill.py`, `sync.py`, `resolve_missing_gamertags.py`
- **`_get_match_source()`** retourne maintenant un 3-tuple `(source_sql, params, uses_mv)`
  - Permet skip jointures redondantes en mode v5.1
- **8+ fonctions cache_loaders** migrées vers `get_cached_repository_st()`
  - Suppression connexions neuves redondantes
- **Jointures metadata/MMR** skippées en mode v5.1 quand `uses_mv=True`
  - RC3/RC4 : -3 LEFT JOIN sur chemin critique

### Corrigé

- **Onglet Citations affichait 159 citations au lieu de 45** — Filtrage par `citation_mappings.enabled` réactivé
  - Le JSON `halo5_commendations_fr.json` contient 159 citations (armes, Spartan Companies, etc.)
  - Le filtrage avait été supprimé, affichant toutes les citations y compris celles sans mapping
  - Correction : les items JSON sont maintenant filtrés par les noms normalisés des citations activées via `CitationEngine.load_mappings()`
  - Fichier : `src/ui/commendations.py`

### Supprimé

- **Tables legacy player DBs** — 9 tables par joueur, données centralisées
  - `match_stats`, `medals_earned`, `highlight_events`, `player_stats`, `xuid_aliases`
  - Vues obsolètes : `mv_match_stats_with_context`, `mv_recent_matches`, `mv_team_stats`, `mv_opponent_stats`
  - 38 528 rows libérées sur 4 joueurs
- **Références SQLite runtime** — 0 `import sqlite3` dans `src/`
- **Références `metadata.db`** — Tout migré vers `metadata.duckdb`
- **Méthode dépréciée `attach_sqlite`** — Supprimée de duckdb_engine.py

### Performance

| Métrique | v5.0 | v5.1 | Gain |
|----------|------|------|------|
| Connexion DB | 80ms | <20ms | **-75%** |
| load_matches(100) | 200ms | <80ms | **-60%** |
| Première page UI | 1500ms | <800ms | **-47%** |
| Parsing SQL/requête | 170 lignes | 10 lignes | **-94%** |

---

## [5.0.0] - 2026-02-15

### Ajouté

- **Architecture shared_matches.duckdb** — Base de données partagée centralisant les matchs de tous les joueurs
  - 6 tables : `match_registry`, `match_participants`, `highlight_events`, `medals_earned`, `xuid_aliases`, séquence `highlight_events_id_seq`
  - 14 index optimisés (match_id, xuid, start_time, composites)
  - Schéma DDL complet : `scripts/migration/schema_v5.sql`
  - Documentation : `docs/SHARED_MATCHES_SCHEMA.md`
- **Migration v4 → v5** — Scripts de migration incrémentale par joueur
  - `scripts/migration/create_shared_matches_db.py` : création de la DB partagée
  - `scripts/migration/migrate_player_to_shared.py` : migration par joueur
  - Résultat : 1289 matchs migrés, 285 partagés (22.1%), 0 orphelins
- **Détection matchs partagés dans Sync Engine** — Sync allégée pour matchs déjà connus
  - `_process_known_match()` : enrichissement personnel uniquement (économie 1-2 appels API/match)
  - `_process_new_match()` : sync complète vers shared (registry + participants + events + medals)
  - `extract_all_medals()` : extraction des médailles de TOUS les joueurs du match
  - `extract_match_registry_data()` : extraction données communes du match
- **ATTACH multi-DB dans DuckDBRepository** — Lecture transparente depuis `shared_matches.duckdb`
  - `shared_db_path` auto-détecté ou configurable
  - Queries natives `shared.match_participants`, `shared.match_registry`, `shared.medals_earned`
  - Propagation dans la factory repository
- **Sous-requête `_get_match_source()`** — Abstraction permettant à toutes les pages UI de lire depuis shared sans modification
- **Optimisations API Sync v5**
  - Parallélisation appels API skill + events (`asyncio.gather`)
  - Batching des insertions DB (commit tous les 10 matchs)
  - Performance scores calculés en batch post-sync
  - Rate limit optimisé (10 req/s, parallel_matches=5)
- **Citations DuckDB-first** — Nouveau système de citations stockées par match
  - `CitationEngine` : moteur de calcul et agrégation SQL
  - Table `citation_mappings` dans `metadata.duckdb` : 14 règles (8 existantes + 6 réintégrées)
  - Table `match_citations` dans chaque `stats.duckdb` joueur
  - Backfill CLI : `--citations` / `--force-citations` dans `scripts/backfill_data.py`
  - 6 citations objectives réintégrées : Défenseur du drapeau, Je te tiens !, Sus au porteur du drapeau, Partie prenante, À la charge, Annexion forcée
  - Colonne `enabled` dans `citation_mappings` pour désactivation sans suppression
  - Support V5 (shared_matches) dans `CitationEngine` avec fallback V4
  - Documentation : `docs/CITATIONS.md`
- **Framework de test MockStreamlit** — Fixture `MockStreamlit` dans `conftest.py` pour tester les pages UI en mode headless
- **+946 tests** ajoutés (S1→S7ter) — total 2768 passed, 0 failed, 38 skipped
- **Script de nettoyage post-migration** — `scripts/cleanup_player_dbs_v5.py`
  - Supprime les tables redondantes des player DBs après migration v5 (match_stats, match_participants, highlight_events, medals_earned)
  - Mode --dry-run pour simulation sans modification
  - Backup optionnel avant nettoyage
  - Validation automatique de l'existence de shared_matches.duckdb
  - VACUUM automatique pour récupération d'espace disque (-85% de taille en moyenne)
  - Documentation : `docs/CLEANUP_V5.md`
- **Documentation** : `docs/SHARED_MATCHES_SCHEMA.md`, `docs/SYNC_OPTIMIZATIONS_V5.md`, `docs/TESTING_V5.md`, `docs/ARCHITECTURE_V5.md`, `docs/MIGRATION_V4_TO_V5.md`, `docs/CLEANUP_V5.md`

### Modifié

- **`DuckDBSyncEngine`** refactoré pour écrire dans `shared_matches.duckdb` (matchs, participants, events, médailles)
- **`DuckDBRepository`** refactoré avec ATTACH `shared_matches.duckdb` en read-only
  - `load_match_participants()` → lecture depuis `shared.match_participants`
  - `load_highlight_events()` → lecture depuis `shared.highlight_events`
  - `load_medals_for_match()` → lecture depuis `shared.medals_earned`
  - `load_matches()` → JOIN `shared.match_participants` + `shared.match_registry` + `player_match_enrichment`
- **Toutes les pages UI** utilisent `_get_match_source()` au lieu de `match_stats` directement
- **`render_h5g_commendations_section()`** utilise `CitationEngine` (agrégation SQL, ~90% plus rapide)
- **`render_citations_page()`** simplifié — ne pré-agrège plus les médailles/stats pour les citations
- **Filtrage des citations** piloté par `citation_mappings.enabled` (plus besoin du JSON d'exclusion)
- **Version `pyproject.toml`** bumpée de 3.0.0 à 5.0.0
- **Statut projet** : Development Status 4-Beta → 5-Production/Stable

### Supprimé

- **VIEWs de compatibilité v4** supprimées (`scripts/migration/remove_compat_views.py`)
- **Données dupliquées** dans les player DBs : `match_participants`, `highlight_events`, `medals_earned` centralisés dans shared
- **Shim `src/db/migrations.py`** — déprécié, supprimé en faveur de `src.data.sync.migrations`
- `CUSTOM_CITATION_RULES` dict (ancien `commendations.py`)
- `_compute_custom_citation_value()` (itérations lentes, remplacé par SQL)
- `load_h5g_commendations_tracking_rules()` (remplacé par `citation_mappings` DuckDB)
- Constantes `DEFAULT_H5G_TRACKING_ASSUMED_PATH` / `DEFAULT_H5G_TRACKING_UNMATCHED_PATH`
- Dépendance aux fichiers JSON de tracking commendations
- Logique d'exclusion JSON dans `render_h5g_commendations_section()`

### Corrigé

- **Tests flaky Windows** : `tmp_dir` → `tmp_path` pour éviter DuckDB `WinError 32` (file locking)
- **Tests lazy_loading** : mode v4 forcé pour compatibilité

### Performance

| Métrique | v4 | v5 | Gain |
|----------|----|----|------|
| Stockage (4 joueurs) | 800 MB | 250 MB | **-69%** |
| DB size par joueur | 200 MB | 30 MB | **-85%** |
| Appels API (sync 4 joueurs) | 12 000 | 3 300 | **-72%** |
| Temps sync (100 matchs) | 45 min | 12 min | **-73%** |
| Temps/match (partagé) | 16s | 0.5s | **-97%** |
| Temps/match (nouveau) | 16s | 2-3s | **-81%** |
