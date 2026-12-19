# LevelUp - Dashboard Halo

> **Analysez vos stats de Halo 5: Guardians et de Halo Infinite match par match, suivez votre progression dans le temps, et comparez vos performances avec votre escouade.**

[![Version](https://img.shields.io/github/v/release/JGtm/LevelUp.svg?label=Version&color=blue)](https://github.com/JGtm/LevelUp/releases/latest)
[![Go](https://img.shields.io/badge/Go-1.26%2B-00ADD8.svg)](https://go.dev/)
[![React](https://img.shields.io/badge/React-19-61DAFB.svg)](https://react.dev/)
[![DuckDB](https://img.shields.io/badge/DuckDB-1.5%2B-FEE14E.svg)](https://duckdb.org/)
[![ECharts](https://img.shields.io/badge/ECharts-5-AA344D.svg)](https://echarts.apache.org/)
[![License: AGPL-3.0](https://img.shields.io/badge/License-AGPL--3.0-blue.svg)](../../LICENSE)
[![Feedback issues](https://img.shields.io/github/issues-search/JGtm/LevelUp?query=label%3Afeedback%20is%3Aopen&label=feedback&color=0e8a16)](https://github.com/JGtm/LevelUp/issues?q=is%3Aissue+is%3Aopen+label%3Afeedback)

---

## Dernières nouveautés

**v8.3 — Le rejeu en 3D, les temps forts et leurs clips, une nouvelle page de rejeu et une Ascension refaite**

L'application Windows montre les matchs en 3D et transforme leurs temps forts en clips, le rejeu est refait autour de trois manières de regarder, Ascension te montre quoi travailler, et la précision se lit arme par arme.

- **Le rejeu en 3D** — dans l'application Windows, un match se regarde aussi en 3D, avec la carte, les armures et les armes du jeu installé : vue à la première ou à la troisième personne, libre ou de dessus.
- **Les temps forts et leurs clips** — les moments marquants de chaque match, pour toi et tes amis, dans un onglet de Médias et sur la page du match ; dans l'application Windows, un clic les transforme en clips vidéo avec le son et l'affichage du jeu.
- **Trois manières de regarder un rejeu** — Standard, Cinéma (touche T) et Plein cadre (touche F), avec les fiches des joueurs au-dessus de la carte, les dernières éliminations posées dessus et une barre de lecture sur une ligne.
- **Une fiche de joueur bien plus complète** — un clic sur un joueur : bouclier, santé, armes et équipement à l'instant regardé, puis tout ce qu'il a fait depuis le début du match (frags par arme, tirs et dégâts, ramassages, médailles, déplacements).
- **Générer un rejeu absent** — dans l'application Windows, un match sans rejeu propose un bouton « Générer le rejeu » ; la page affiche la place dans la file et l'avancement.
- **Où les joueurs réapparaissent** — pendant qu'un joueur mort attend, la carte teinte les zones où il a le plus de chances de revenir ; la Tactique montre où l'adversaire réapparaît quand ton équipe tient une zone.
- **Les Spartans parlent** — leurs répliques s'affichent en bulles sur la carte et dans le fil, avec la voix quand le son du rejeu est activé (voix françaises pour l'instant).
- **Ascension, refaite** — ton profil te situe parmi les joueurs de tes propres matchs dans six dimensions (tir, survie, duels, jeu d'équipe, objectif, ressources) et désigne ce qui ferait le plus monter ta note ; l'onglet Parcours raconte tes douze derniers mois.
- **Un coach aux cibles atteignables, et des objectifs d'escouade** — une suggestion n'est faite que si tu as déjà atteint sa cible dans une partie de tes matchs récents ; un objectif d'escouade est réussi quand tous les inscrits l'atteignent, et chacun est récompensé une fois.
- **La précision par arme, et où vont tes tirs** — un même bloc Précision sur la page du match, Sessions, Escouade, Séries temporelles, Synthèse et Tendances, avec les armes rangées par rôle et, sur Halo Infinite, les zones du corps touchées (tête, torse, bassin, bras, jambes).
- **Des fonds Satellite et Relief, un étage à la fois** — deux fonds de carte de plus montrent le terrain vu de dessus, et un choix d'étage estompe les autres, dans le rejeu, la Tactique et « Occupation du terrain ».
- **Tes propres vues** — le panneau « Vue » est refait en cinq sections ; enregistre tes réglages comme une vue et associe-la à un type de partie.
- **Un nouvel en-tête de match** — la grande image de la carte derrière l'en-tête, une barre d'une ligne au défilement et des onglets qui restent visibles.
- **Des pages qui occupent l'écran** — sur un grand écran, le rejeu, la Tactique et les tableaux prennent la place dont ils ont besoin au lieu d'une largeur fixe, sur le site comme dans l'application.
- **Un premier lancement qui t'installe** — ta langue dès le premier écran, la profondeur de l'historique (et, dans l'application Windows, le dossier des films) avant la première synchronisation, puis thème et couleurs pendant que tes matchs arrivent.

**Aussi** : des rejeux générés deux à trois fois plus vite, les plus lourds environ quatre fois plus légers à charger, des distances en vrais mètres (environ trois fois plus grandes qu'avant), un seul coup d'envoi par match sur toutes les pages, trois notifications au plus par synchronisation, et Échap ou un clic dehors ferme les écrans et les menus de la même façon partout.

**À savoir** : l'application Windows (depuis la v8.1) demande Windows 10 ou 11 (64 bits). L'installeur n'est pas signé par un certificat payant : Windows affiche un avertissement à l'installation (« Informations complémentaires », puis « Exécuter quand même ») ; la page de téléchargement t'explique tout.

Tous les détails dans le [journal des modifications](CHANGELOG.md).

## Fonctionnalités

> Tout ce qui se lit dans le film Theater — le rejeu 2D, l'onglet Tactique, l'arme de chaque frag, la portée des engagements, le niveau des armes, les usages d'équipement, les prises nettes de drapeau, les statistiques d'Assaut — est réservé à **Halo Infinite** et gardé par des capabilities fines. Halo 5 garde ses propres pages et n'emprunte jamais les données d'un autre titre.

### Le rejeu 2D — revoir son match
- **Tout le match, vu du dessus** — chaque joueur se déplace sur le vrai fond de la carte, sous son nom, du coup d'envoi à la fin, décodé depuis le film Theater que le jeu enregistre
- **Une barre de lecture à quatre pistes** — Toi, Alliés, Dominance et Médias sur une même frise, avec les pastilles de manche, les messages inter-manches, la lecture/pause, les sauts de 10 secondes, un menu de vitesse et des raccourcis clavier
- **Le fil des éliminations calé sur le curseur** — tueur, icône d'arme, victime, médaille, et l'assistance avec sa part de dégâts ; une mort sans tueur crédité le dit au lieu d'inventer un coupable, et dit *de quoi* on est mort
- **Une fiche par joueur** — armes portées, grenades, bouclier, camouflage et surbouclier en cours, grappin, temps passé mort, et un filigrane tant que le joueur porte un objectif
- **25 calques à cocher** — visée, traînées, éclairs de bouche, effets de tirs et de mort, vols de grenade et explosions, étoiles de corps à corps, carte de chaleur (temps passé ou éliminations), emplacements d'armes et socles de bonus, armes laissées au sol avec leurs munitions exactes, équipements posés (mur, faille, capteur, translocateur…), objets lâchés, véhicules, zones nommées, chevrons hors cadre
- **Les objectifs vivants** — portages et zone de retour du drapeau, crâne d'Oddball, jauge de propriété de colline en Roi de la colline, bastions A/B/C, bombe d'Assaut avec son décompte de mèche, couronne du VIP
- **Un bandeau de score** — le score de la manche en cours, la cible de victoire, et la courbe de score du mode
- **Le son du jeu** — 177 sons tirés du jeu (armes, grenades, corps à corps, équipements, objectifs, annonceur, fanfare de fin) et 519 répliques des Spartans à voix française (bulles de texte, lignes du fil et voix, filtrées par famille et par fréquence), coupés par défaut, filtrables par catégorie
- **Zoom, glissement et cadrage** — paliers, molette, clavier ou croix directionnelle ; la toile prend tout le bloc et le zoom ne recadre jamais la carte
- **Capture et enregistrement** — une image PNG en un clic, ou un export vidéo complet du rejeu avec sa bande-son mixée, encodé hors du temps réel

### Lire un match
- **Tableau des scores complet** — F/M, médailles, armes, note de performance, repères d'impact, et un panneau d'historique des rencontres pour les adversaires récurrents
- **L'arme de chaque élimination** — lue dans la source de dégât du film au lieu d'être devinée sur le tableau des scores, y compris les morts sans arme à feu : répulseur, explosion, chute, sortie de carte
- **« Où ça se joue »** — les positions des frags et des morts sur la carte, tracées en plan quand la carte n'a pas d'image figée
- **La distance par arme**, la répartition des frags en deux niveaux, et le contrôle des armes spéciales ventilé par niveau d'arme (armes de base / de terrain / de puissance, socles de bonus)
- **Section Objectifs** — une colonne par statistique du mode joué, avec un total d'équipe, pour Capture du drapeau, Bastions, Roi de la colline, Oddball, Réserve, Extraction, VIP et Assaut
- **Les manches comptent comme des manches** — sur les modes à manches, le score affiché est le nombre de manches gagnées et perdues, le score en points de l'API restant à côté puisqu'il peut donner l'avantage au camp qui a perdu
- **Cadence des frags** — frags par tranches de 15 secondes pour vous et l'équipe adverse avec une moyenne mobile, plus une courbe de tir à la corde et un F/M cumulé
- **Repères de retournement** — *Remontada*, *Effondrement* et *Contre-Remontada*
- **Onglets Chronologie et Médias** — les événements du match dans l'ordre, et les clips et captures qui lui sont rattachés

### Suivez votre carrière
- **Historique des rangs** — rating LUSR et CSR par playlist dans le temps, avec votre nom de rang à chaque étape
- **Path to Hero** — graphique de projection montrant à quelle distance vous êtes du rang Hero
- **Citations** — suivez vos citations Halo avec grilles de médailles et distributions par médaille
- **Médailles** — le catalogue complet des médailles avec vos compteurs, les images servies depuis le catalogue du jeu
- **Pass saisonnier** — progression des paliers avec le carrousel des récompenses et un résumé du contenu
- **Progression d'XP** — courbe d'XP avec superposition de comparaison multi-joueurs
- **Rivaux et rencontres** — qui vous croisez, qui vous battez, et qui vous bat
- **Matchs marquants** — vos matchs saillants, filtrables en classé / non classé

### Analysez vos matchs
- **Explorateur** — parcourez tous vos matchs avec filtres en cascade (carte, mode, playlist, résultat, date, session), recherche partielle par identifiant de match, repères de rencontre, une bande de briefing et un profil de combat ; fonctionne aussi sur **un autre joueur** pour le repérer avant un match
- **Séries temporelles** — tendance, densité et barres de KDA, histogrammes de distribution, progression du niveau, écart d'engagement, et premier frag / première mort sur une bande par joueur
- **Sessions** — détail par session avec frags, dégâts, profil d'intensité, ventilation par mode, placement, vies nettes, participation, haltère de MMR, XP de carrière, et le bloc des usages d'équipement
- **Comparaison de sessions** — analyse côte à côte de deux sessions de jeu
- **Carte de chaleur d'activité** — taux de victoire et activité par jour de la semaine et par plage horaire

### Équipement, armes et objectifs — utilisé, gardé ou gâché
- **Les trois issues de chaque équipement** — utilisé, gardé sans jamais l'utiliser, ou lâché en mourant, famille par famille, avec les charges restantes
- **Sur trois pages** — Synthèse, Escouade et Sessions, depuis un bloc partagé unique : variantes comptes et parts, trait de parité, bande de régularité match par match, et une piste de lobby qui montre qui ramasse réellement les armes spéciales
- **Le niveau des armes** — les prises de socle ventilées en armes de base, armes de terrain, armes de puissance et socles de bonus ; ce que vaut un emplacement vient de la carte, jamais du nom de l'arme
- **Les prises nettes de drapeau** — le jonglage replié sur une fenêtre de 1,5 seconde : reprendre son propre drapeau deux fois en une seconde compte pour une prise
- **Les objectifs par rôle et par famille** — prendre, défendre, tenir, sur le Drapeau, le Roi de la colline, les Bastions et le Crâne

### Escouade & coéquipiers
- **Vue d'escouade unifiée** — les mêmes graphes riches pour 1, 2 ou 3 amis ; fonctionne pour toutes les tailles d'escouade
- **« Les formes retenues »** — six lectures d'une escouade sur dix-neuf cartes et trois blocs (équipement, armes spéciales, objectifs), solo contre escouade, votre part face à la parité de votre équipe
- **L'échange en six cartes** — qui donne et qui reçoit, le délai, la matrice, le taux de session et le compte, avec les assistances en barres empilées
- **Carte de chaleur d'intensité par joueur** — le profil de frags de chaque membre par phase de jeu sur les matchs partagés
- **Records d'escouade** — meilleurs scores de carrière pour chaque membre (F/M, frags, séries…) avec détail par carte
- **Radar de synergie** — statistiques par minute et complémentarité dans votre escouade
- **Nuage d'isolement** — où et à quelle fréquence un membre meurt loin du groupe
- **Cadence des frags par joueur** — tempo synchronisé sur les matchs partagés
- **Frise d'impact** — repères narratifs (Meilleur tueur, Héros silencieux, Faux frère…) par match
- **Panneaux d'objectifs** — les statistiques d'objectif de l'escouade, par mode et par rôle

### Ascension — profil, progresser, parcours, tactique
- **Profil** — votre position parmi les joueurs de vos propres matchs dans six dimensions (tir, survie, duels, jeu d'équipe, objectif, ressources), sur 30 jours, 90 jours, la saison ou 12 mois, avec vos points forts, ce qu'il faut travailler d'abord et l'écart au palier suivant
- **Objectifs** — créez des défis individuels ou d'escouade (collectifs ou compétitifs) sur n'importe quelle métrique Halo, avec des fenêtres configurables, des paliers (Normal / Heroic / Legendary / Mythic) et des arcs narratifs ; gagnez des Prestige Points (PP) à la complétion
- **Coach** — des propositions construites sur vos propres mesures, avec des cibles déjà atteintes dans une partie de vos matchs récents
- **Parcours** — votre note sur 12 mois, le prestige, les records, les séries, les objectifs terminés et les prochains jalons dans un seul journal
- **Tactique** — un écran unique en cockpit : les cartes que vous jouez avec leur bilan, une recherche et un plancher d'échantillon ; le plan de la carte qui répond à sept lectures (morts, frags, solde frags − morts, victoires − défaites, temps de présence, trajets après réapparition, morts seul, cette dernière avec un rayon lu par match dans le référentiel des variantes), ses réglages en pilules et une échelle verticale ; et la zone sélectionnée, nommée d'après les appellations du jeu, dont les mini-tuiles (ce qui s'est passé, arme, seul ou près, résultat et score) ouvrent le rejeu à l'instant exact. L'« Occupation du terrain » de la fiche du match ouvre l'onglet sur la carte du match

### Communauté
- **Classements** — le classement mondial à côté du classement local, avec un état vide honnête quand un classement n'a pas pu être récupéré
- **Prestige** — classement des PP qui vous situe parmi votre escouade et vos relations ; quatre paliers avec badges colorés
- **Relations** — avec qui et contre qui vous jouez, anneaux de taux de victoire, cartes de rivalité, barres de répartition et carte de chaleur des moments
- **Face-à-face** — une comparaison en miroir de deux joueurs, statistique par statistique

### Clips & médias
- **Médiathèque** — parcourez captures et clips vidéo liés à leur match ; filtrez par propriétaire, carte, mode, résultat ou contexte solo/escouade
- **Indexation automatique** — clips rebalayés automatiquement toutes les quelques heures et après chaque synchronisation
- **Gestion des médias** — corrigez en un clic un clip mal associé : un sélecteur intégré propose les matchs autour de l'horodatage de capture (±15 / ±60 / ±180 min) avec vignettes des cartes, résultat et lobby complet, ou supprimez simplement un média directement depuis l'application
- **Mentions J'aime par spectateur** — votre J'aime est le vôtre, pas celui du compte
- **Dans le rejeu** — vos captures occupent leur propre piste de la frise, à la seconde où elles ont été prises

### Notifications & configuration
- **Centre de notifications intégré** — fil par joueur avec repère de non-lus, filtres par catégorie, frise groupée par jour et actions groupées ; rafraîchissement toutes les 60 secondes ; préférences par joueur
- **Alertes Discord** — notifications configurables après la synchronisation, après le rattrapage et quand les rejeux sont prêts, indépendamment
- **Configuration en un clic** — connexion Xbox par code d'appareil (`xbox.com/activate`) avec provisionnement automatique du joueur ; aucun compte Azure requis
- **Mise en commun des jetons par consentement** — la connexion d'un joueur suivi n'entre dans le pool partagé de l'instance que s'il est d'accord (bannière et carte dans Réglages > Synchronisation, retrait à tout moment) ; sans réponse, elle ne sert que son propriétaire. Conditions d'utilisation sur `/terms`
- **Personnalisation du Spartan de Halo 5** — votre armure et vos couleurs, recolorées en direct
- **Multi-titre** — Halo Infinite et Halo 5: Guardians côte à côte, chacun avec son stockage, ses catalogues et ses capabilities

---

## Captures d'écran

### Vue d'ensemble

![Dashboard d'accueil](../screenshots/home-dashboard.png)

*Accueil : les tuiles de maîtrise d'armes les plus proches d'être complétées et vos matchs les plus récents, recherchables et mettables en favori.*

---

### Rejeu 2D

![Rejeu 2D](../screenshots/replay-2d.png)

*Un match revu depuis le dessus — fond de carte réel, quatre pistes de timeline, un fil de kills, des fiches par joueur et le scoreboard en direct, seconde par seconde.*

---

### Vue de match

| En-tête & déroulé du match | Scoreboard & historique des rencontres |
|:-:|:-:|
| ![En-tête & déroulé du match](../screenshots/match-header-flow.png) | ![Scoreboard & historique des rencontres](../screenshots/match-scoreboard.png) |
| Dominance, cadence & engagement | Antagonistes, assistances & frags cumulés |
| ![Dominance, cadence & engagement](../screenshots/match-dominance-cadence.png) | ![Antagonistes, assistances & frags cumulés](../screenshots/match-antagonists-assists.png) |

*Qui a fait quoi et quand — badges first blood, finisher et héros silencieux dans la timeline, dominance et cadence de kills, frags cumulés face à votre némésis et votre souffre-douleur, scoreboard complet avec efficacité et résistance par joueur, et adversaires récurrents dans l'historique des rencontres.*

![Ramassages d'armes & usage de l'équipement](../screenshots/match-equipment-usage.png)

*Ramassages d'armes de puissance et de power-ups par joueur, et équipement lu comme utilisé, gardé sans être utilisé, ou lâché à la mort.*

---

### Tactique — un écran cockpit

![Tactique](../screenshots/tactics.png)

*Le plan de carte des endroits où vous mourez, en dégradé selon les morts par match, avec les morts récentes de la zone sélectionnée qui ouvrent le rejeu à la seconde exacte.*

---

### Suivre sa carrière

| Season pass | Citations |
|:-:|:-:|
| ![Season pass](../screenshots/season-pass.png) | ![Citations](../screenshots/commendations.png) |
| Historique XP & Path to Hero | Rivaux & rencontres |
| ![Historique XP & Path to Hero](../screenshots/career-xp-history.png) | ![Rivaux & rencontres](../screenshots/career-rivalries.png) |

*Progression des paliers avec le carrousel de récompenses, grilles de citations par mode de jeu et par arme, courbe d'XP face à Hero et à vos vrais concurrents, et vos rivaux les plus fréquents avec leur win rate et leur K/D.*

---

### Explorer

![Matchs de l'Explorer](../screenshots/explorer-matches.png)

*Filtres en cascade (carte, mode, playlist, résultat, date, session), temps forts de carrière, win rate par carte/playlist/mode et l'historique complet des matchs avec la variation de note par match.*

| Profil de combat | Types de kills & win rate |
|:-:|:-:|
| ![Profil de combat](../screenshots/explorer-combat-profile.png) | ![Types de kills & win rate](../screenshots/explorer-kill-types.png) |

*Le bandeau de briefing (win rate, soutien donné/reçu, portée d'engagement par arme) et le profil de combat (tendance KDA, dégâts infligés/subis) fonctionnent aussi pour scouter un autre joueur ; distribution des types de kills et armes principales, avec l'écart de frags cumulé face à un rival.*

---

### Séries temporelles

![Performance solo par mois, Win rate & Performance par carte — Session vs Historique](../screenshots/timeseries-summary.png)

*Score de performance et win rate par mois face au MMR de votre équipe, puis votre session en cours confrontée à votre historique, win rate et performance par carte.*

| Progression | Distributions |
|:-:|:-:|
| ![Progression](../screenshots/timeseries-progression.png) | ![Distributions](../screenshots/timeseries-distributions.png) |

*Kills/morts et assistances par match, durée de vie moyenne, et distribution du KDA — puis histogrammes de distribution pour la précision, les kills, la durée de vie moyenne, le score personnel, le score de performance et la meilleure série, chacun avec sa médiane marquée.*

---

### Escouade & Coéquipiers — « les formes que vous gardez »

| Contrôle des ressources & rapport de force | Performance — frags, assistances, précision |
|:-:|:-:|
| ![Contrôle des ressources & rapport de force](../screenshots/squad-session-resources.png) | ![Performance](../screenshots/squad-performance.png) |
| Intensité & premier kill / première mort | Timeline d'impact & résumé des médailles |
| ![Intensité & premier kill / première mort](../screenshots/squad-intensity.png) | ![Timeline d'impact & résumé des médailles](../screenshots/squad-impact-medals.png) |
| Objectifs, par rôle | Stats par minute & radar de synergie |
| ![Objectifs, par rôle](../screenshots/squad-objectives.png) | ![Stats par minute & radar de synergie](../screenshots/squad-synergy-radar.png) |

*Six façons de lire une escouade : qui contrôle la carte session par session, frags/assistances/précision par match, intensité des kills par phase de match, badges narratifs d'impact et le catalogue de médailles de l'escouade, statistiques d'objectifs par rôle, et un radar de synergie par minute sur Combat, Survie, Impact, Objectif, Score et Soutien.*

---

### Synthèse joueur & Tendances

| Résumé | Activité par jour & semaine |
|:-:|:-:|
| ![Résumé](../screenshots/player-synthesis.png) | ![Activité par jour & semaine](../screenshots/synthesis-activity.png) |

*Records de carrière, distribution des frags par famille d'arme, win rate, KDA, incidents (trahisons/suicides) et les armes avec lesquelles vous tuez le plus — ainsi que l'activité par jour et par heure, et les victoires face aux autres matchs par semaine.*

| Grille de tendances | Évolution face au MMR adverse |
|:-:|:-:|
| ![Grille de tendances](../screenshots/trends-grid.png) | ![Évolution face au MMR adverse](../screenshots/trends-evolution.png) |

*Indicateurs de niveau, résultats et combat mois par mois en un coup d'œil, et votre KDA/kills/morts/win rate tracés face à la force réelle des adversaires affrontés.*

---

### Communauté

| Classements | Face-à-face |
|:-:|:-:|
| ![Classements](../screenshots/leaderboards.png) | ![Face-à-face](../screenshots/head-to-head.png) |

*Le classement CSR mondial par playlist et saison (source : Halo Waypoint), et une comparaison miroir de deux joueurs sur le combat, la précision/survie, les stats/rang et le profil d'armes.*

![Relations](../screenshots/relations.png)

*Votre partenaire de duo et votre némésis avec les win rates en face-à-face, la forme récente de votre cercle proche, et la liste complète des joueurs croisés.*

---

### Clips & Médias

| Médiathèque | Visionneuse |
|:-:|:-:|
| ![Médiathèque](../screenshots/media-library.png) | ![Visionneuse](../screenshots/media-lightbox.png) |

*Parcourez et filtrez vos clips et screenshots liés à leurs matchs, et revoyez une capture en plein écran avec son contexte de match.*

---

## Démarrage rapide

[![Télécharger pour Windows](https://img.shields.io/github/v/release/JGtm/LevelUp.svg?label=T%C3%A9l%C3%A9charger%20pour%20Windows&color=blue)](https://github.com/JGtm/LevelUp/releases/latest)

**Application Windows** : télécharge l'installeur (`LevelUp_X.Y.Z_x64-setup.exe`) depuis le badge ci-dessus ou depuis la page « Télécharger LevelUp pour Windows » du site hébergé, puis lance-le. L'installeur n'est pas signé par un certificat de code : Windows SmartScreen avertit une fois (« Informations complémentaires », puis « Exécuter quand même »). Tes données vivent dans `%LOCALAPPDATA%\LevelUp` et y restent après une désinstallation. Détails : [docs/RUNBOOK_DESKTOP.md](../RUNBOOK_DESKTOP.md) (en anglais). Le reste de cette section sert à lancer LevelUp depuis les sources.

**Prérequis** : Go 1.26+, Node.js + npm, GNU Make, Air pour le rechargement à chaud du Go, et une **chaîne C** — le pilote DuckDB est en CGO, et sous Windows un `gcc` absent du `PATH` fait servir à Air un binaire périmé sans le dire (MinGW/UCRT64 ; voir [INSTALL.md](INSTALL.md)).

```bash
git clone https://github.com/JGtm/LevelUp.git
cd LevelUp
cd apps/web && npm install && cd ../..
go install github.com/air-verse/air@latest
make dev
```

Ouvrez http://localhost:5173 dans votre navigateur, puis suivez le wizard intégré.

Variantes utiles :

```bash
make go-api-dev
make web
```

**Doc détaillée** : [INSTALL.md](INSTALL.md)

**README anglais** : [../../README.md](../../README.md)

---

## Configuration

**Zéro configuration.** LevelUp embarque son propre client ID Azure.
Lancez simplement l'app, entrez votre gamertag, et authentifiez-vous via Device Code Flow
(`https://xbox.com/activate`). Pas de fichier `.env.local` ni de compte Azure requis.

### Refresh token (avancé / headless)

Si vous ne pouvez pas utiliser le wizard interactif (setup serveur/headless par exemple),
ouvrez la page de connexion à `http://localhost:5173/auth/xbox/login` depuis n'importe quel
navigateur sur le même réseau et suivez le Device Code Flow. Alternativement, configurez
un URI de redirect via `LEVELUP_OAUTH_REDIRECT_URI` pour un flux entièrement navigateur.

### Note pour les forks / développeurs

Le `LEVELUP_CLIENT_ID` embarqué est une Azure App Registration liée à ce projet.
**Si vous forkez LevelUp**, créez votre propre Azure App Registration gratuite
(voir [CONFIGURATION.md](CONFIGURATION.md)) et définissez :

```env
# .env.local
SPNKR_AZURE_CLIENT_ID=votre_propre_client_id
```

Cette variable d'environnement a priorité sur l'ID embarqué.

**Référence complète de configuration** : [CONFIGURATION.md](CONFIGURATION.md)

---

## Documentation

| Document | Contenu |
|----------|---------|
| [INSTALL.md](INSTALL.md) | Guide d'installation détaillé (chaîne C comprise, pour CGO) |
| [CONFIGURATION.md](CONFIGURATION.md) | Configuration des jetons et des profils |
| [COMMANDS.md](COMMANDS.md) | Aide-mémoire des commandes courantes |
| [FAQ.md](FAQ.md) | Questions fréquentes |
| [ARCHITECTURE_V6.md](ARCHITECTURE_V6.md) | Architecture courante (matchs partagés, isolation par titre, assets i18n) |
| [FOUNDATIONS_GUIDE.md](FOUNDATIONS_GUIDE.md) | Fondations du front : mise en page, graphes, jetons |
| [adr/](../adr/) | 34 décisions d'architecture — le *pourquoi* des choix structurants (en anglais) |
| [SYNC_GUIDE.md](SYNC_GUIDE.md) | Guide de synchronisation |
| [ADD_TITLE.md](ADD_TITLE.md) | Ajouter un nouveau titre Halo |
| [BACKUP_RESTORE.md](BACKUP_RESTORE.md) | Sauvegarde et restauration |
| [RUNBOOK_*.md](../) | Runbooks d'exploitation : déploiement, ouvrier de rejeu, test de restauration, outils DuckDB (en anglais) |
| [testing.md](../testing.md) | Stratégie de tests Go (CGO, ratchet de couverture, tag `gamefiles`) |
| [WEAPONS.md](WEAPONS.md) | Référentiel des armes (clés, familles, icônes) |
| [CITATIONS.md](CITATIONS.md) · [référence](CITATIONS_REFERENCE.md) | Système de citations et référence complète |
| [COMMENDATIONS.md](../COMMENDATIONS.md) · [référence](../COMMENDATIONS_REFERENCE.md) | Citations (Commendations) : architecture et référence complète (en anglais) |
| [CHANGELOG.md](CHANGELOG.md) · [RELEASE_NOTES.md](RELEASE_NOTES.md) | Journal technique · notes de version utilisateur |
| [ACKNOWLEDGMENTS.md](ACKNOWLEDGMENTS.md) | Remerciements et travaux tiers |

Docs anglaises : [../](../)

Docs archivées (non traduites) : [../archive/](../archive/)

---

## Contribution

Les contributions sont les bienvenues ! Voir [CONTRIBUTING.md](../CONTRIBUTING.md) pour les guidelines.

---

## Stack technique

| Technologie | Usage |
|-------------|-------|
| **Go 1.26+** | Backend API |
| **React 19 + Vite** | UI frontend |
| **TanStack Query / Router / Table** | Données, routing, tableaux |
| **ECharts 5** | Graphiques interactifs |
| **DuckDB 1.5+** (1.5.5 embarquée) | Moteur de requêtes OLAP |
| **Client Go maison** | Services Halo : synchronisation, catalogues, téléchargement des films — aucune bibliothèque d API Halo tierce |
| **Décodeur de film maison** (Go) | Film Theater → faits → artefact de rejeu |
| **WebCodecs + mediabunny** | Export vidéo hors temps réel du rejeu |

---

## Limitations connues

- **Services Halo** : les points d'entrée ne sont pas documentés et peuvent changer ou limiter le débit sans préavis ; le client est le nôtre, le terrain sous lui ne l'est pas.
- **Le film Theater est la source de tout ce qui se mesure au-delà de l'API de statistiques** — l'arme d'un frag, les positions, la portée des engagements, le niveau des armes, les usages d'équipement, les objectifs vivants et le rejeu 2D viennent tous du film, pas d'un champ de statistiques.
- **Les films expirent du côté de Microsoft** — un match assez ancien pour avoir perdu son film garde ses statistiques d'API mais n'a ni rejeu ni mesure tirée du film ; l'application le classe absent au lieu de le réessayer sans fin.
- **Un build de jeu inconnu est un refus, pas une supposition** — la clé de déchiffrage d'un film est son build ; un film issu d'un build que le décodeur n'a jamais vu est mis de côté avec une erreur typée plutôt que décodé au jugé.
- **Les fonctionnalités tirées du film sont réservées à Halo Infinite** — Halo 5 n'expose aucun équivalent, et l'application le dit au lieu d'afficher une page vide.

---

## Licence

Le code est sous licence **GNU AGPL-3.0** ([LICENSE](../../LICENSE)), avec des conditions
d'attribution et la liste de ce que la licence ne couvre pas dans [NOTICE](../../NOTICE). La
documentation et les comptes rendus de rétro-ingénierie sont sous **CC BY 4.0**
([LICENSE-DOCS](../../LICENSE-DOCS)) : réutilisables en citant la source. Pour citer le projet,
voir [CITATION.cff](../../CITATION.cff).

Halo et tout ce qui est extrait du jeu appartiennent à Microsoft et ne sont pas couverts. Les
versions publiées avant le 2026-10-16 l'ont été sous MIT et le restent pour ceux qui les ont
reçues.

---

## Remerciements

LevelUp parle aux services Halo via son propre client Go — aucune bibliothèque d'API Halo tierce.

- **Jordan Hewitt** ([llampwall](https://github.com/llampwall)) pour [Installation 08](https://github.com/llampwall/installation-08) — la scène du rejeu 3D de l'application de bureau, intégrée par notre fork public [Hindsight](https://github.com/JGtm/installation-08) (AGPL-3.0)

Les travaux ci-dessous sont des références dont nous avons appris, pas du code embarqué :

- **Den Delimarsky** ([dend](https://github.com/dend)) pour [Grunt](https://github.com/dend/grunt) et [OpenSpartan](https://github.com/OpenSpartan) — documentation communautaire et voie d'import OpenSpartan
- **Gravemind2401** ([Gravemind2401](https://github.com/Gravemind2401)) pour [Reclaimer](https://github.com/Gravemind2401/Reclaimer) — formats de fichiers de cartes, référence de notre décodeur de géométrie

Voir aussi [ACKNOWLEDGMENTS.md](ACKNOWLEDGMENTS.md).

---

**Fait avec passion pour la communauté Halo**
