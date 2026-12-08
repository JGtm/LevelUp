— Tâches et TODO centralisés

---

## 🔄 En cours

- **Backlog du 6 décembre (plan `.ai/PLAN_BACKLOG_2026-12-06.md`)** : exécuté sur la branche d'intégration `feat/backlog-2026-12-06` ; décodeur v1.8.0, brique des cartes v1.6.0 et brique de l'API Halo v1.3.0 publiés et montés. Les entrées traitées sont retirées du backlog (la trace est dans le plan, section 14, et dans « Récemment complété ») ; les découvertes du plan y sont versées, et les reports sont au registre (`.ai/REGISTRE_REPORTS.md`). Restent : le choix du user sur les deux maquettes (items C.2 et C.3), la régénération du parc des rejeux (G.3) et la recuisson des fonds de carte (G.5), gestes du user ; les gestes de production (`.ai/gestes_prod_8_3_0.md`, section « Plan du backlog du 6 décembre ») ; les vérifications à l'écran, la revue finale, la fusion dans `release/v8.3.0`, `make gate-push`, puis `main`.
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

Rangé par nature le 2026-11-25 (63 entrées) ; le 2026-11-29, cinq entrées retirées par le user (deux de confidentialité, bouclier brisé et rejeux du site hébergé en section 1 ; écarts de maquette du rejeu en section 2, repris par une autre session) : 58 entrées. Le 2026-11-30, clôture du plan du 29 novembre : 46 entrées (20 de la section 1, 26 de la section 3) et les trois blocs de découvertes des 22 et 23 novembre sortent du backlog (traitées, écartées ou reportées au registre), 14 entrées neuves y entrent. Total au 2026-11-30 : 34 entrées (14 en section 1, 2 en section 2, 8 en section 3, 10 en section 4, dont une ajoutée le même jour), sans compter le bloc de découvertes de l'en-tête du match ni la section « précision ». Dans une section, l'ordre est celui d'arrivée, pas une priorité. Le 2026-11-30, lot « lectures pendant le rattrapage » : 5 entrées neuves en section 4 (39 entrées). Le 2026-12-01, revue du suivi de présence : 1 entrée neuve en section 4 (40 entrées). Le 2026-12-06, retours à l'écran du bureau : 6 entrées neuves en section 1. Le 2026-12-06, étape 0 du plan du 6 décembre : deux entrées retirées (une en section 1, une en section 3) et deux constats retirés de la liste P2. Le 2026-12-07, clôture documentaire du plan du 6 décembre : 39 entrées de la section 1, 3 de la section 2, 9 de la section 3 et 16 de la section 4 avant ; après, 37, 3, 5 et 6 (29, 7 et 12 entrées traitées retirées, 5 entrées de la section 1, 1 de la section 2, 2 de la section 3 et 1 de la section 4 réécrites pour ne dire que ce qui reste, 27, 3 et 2 découvertes versées en sections 1, 3 et 4) ; les blocs de découvertes de l'en-tête du match (2026-11-29), du premier lancement (2026-12-01) et de l'audit depuis la 8.2.0 (2026-12-06) sortent entièrement du backlog, chacun de leurs points étant traité par un item du plan ou versé dans une entrée.

---

## 1. À faire dans LevelUp (39)

Sujets que LevelUp peut traiter seul : restes des retours à l'écran, découvertes du plan du 29 novembre, dette, idées. Aucun ne bloque la 8.3.0.

---

### [fonds] Fonds Satellite : cartes manquantes et cartes à retravailler

Noté le 2026-12-08 (plan `.ai/PLAN_VUE3D_PUBLIEE_2026-12-08.md`, D-9 et Découvertes). 66 cartes sur 114 ont leur image Satellite publiée. Restent : 44 cartes sans aucune partie jouée sur le poste et 2 dont la seule partie n'a pas de rejeu (l'outil hors dépôt part d'une partie jouée ; le rendu se fera quand une partie existera, puis `mapfond-build --vue3d-seul`). Refuge et Corpo échouent autrement : la scène 3D se charge, mais la page n'envoie aucune image et ne journalise aucune erreur (Corpo réussissait avec l'ancien calage d'avant la recuisson). Liste et galerie : artefact « Fonds Satellite des cartes ». Point de départ pour Refuge et Corpo : la condition de production de `useVue3dBackground` / `topViewToProduce` sur ces deux matchs.

À retravailler (retour du user du 2026-12-08, à différents degrés ; probablement après la revue de la scène 3D par son contributeur) : Vagabond, Thunderhead, Launch Site et Illusion, retirés de la publication ; Smallhalla, publiée, à reprendre pour retirer l'eau à droite (seule une partie de la plage est praticable). Outils hors dépôt à garder : `D:LevelUpoutils-gestesue3dgenere-vues3d.mjs` (rendu) et `coupe-vues3d.mjs` (coupe à la silhouette du fond, encodage avec perte), puis `mapfond-build --vue3d-seul`.

---

### [accueil/thème clair] Nom et tag illisibles quand l'image de la plaque du joueur ne se charge pas

Noté le 2026-12-07 (contrôle à l'écran du pilote, plan du 6 décembre, item D.1 ; vu sur une copie des bases sans images, à confirmer sur l'application réelle). En thème clair, le nom et le tag sont en texte clair, posé sur l'image de la plaque. Si cette image ne se charge pas, le texte se retrouve sur le fond clair de la fiche et ne se lit plus. Piste : une couleur de repli sous l'image, ou le texte du thème quand l'image manque.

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

### [rejeu-3d/perf] Clé du cache de la carte 3D : par match et par qualité, pas par carte

Noté le 2026-12-03, repris par le plan du 2026-12-06 (item C.8, fait pour l'essentiel : cache d'une seule carte, plafonné,
ressources partagées libérées à la sortie définitive). Reste (`[!]` de C.8) : la clé du cache est par match et par qualité, parce
que le cache du paquet de scène est par match ; un autre match sur la même carte la recharge. Une clé par carte demande de
modifier le fork de la scène (module `infinite-theater-3d`), donc une demande au contributeur. **Pour reprendre :** décider si
le gain (réouvrir un autre match de la même carte sans recharger) vaut cette modification.

---

### [rejeu/tactique] Clignotement résiduel des noms en foule très dense

Noté le 2026-11-30 (plan `.ai/PLAN_RETOURS_ECRAN_2026-11-29.md`), repris par le plan du 2026-12-06 (item C.11 : les autres
restes de l'entrée d'origine sont faits, un seul est `[!]`). Reste : un clignotement résiduel de 6 à 9 images des noms en foule
très dense, non reproductible sans écran. **Pour reprendre :** le juger aux vérifications à l'écran du user (ligne de
l'artefact des vérifications) ; sans constat, fermer l'entrée.

---

### [fonds/perf] Lenteur du changement de fond et d'étage : non reproduite, à revoir à l'écran

Noté le 2026-11-30, mesuré le 2026-12-06 (plan du 2026-12-06, item 0.9 puis C.10, `[!]` : aucun correctif sans mesure). Mesures
au navigateur, build de production : le nouveau fond s'affiche en 16 à 32 ms, aucun délai posé à la main ; revenir au Plan
prend 1 s fixe ; le premier étage coûte 0,3 s (calcul gardé ensuite) ; aucune tâche longue. Non mesuré : une carte tournée.
Deux candidats restent, non corrigés faute de mesure : la clé des tranches du moteur du relief inclut l'orientation (un
étage choisi sur une carte tournée recalculerait un ombrage inutile) ; le repli sur le fil principal après 5 s si le worker
n'annonce pas son démarrage. **Pour reprendre :** un constat de lenteur du user aux vérifications à l'écran, sur une carte
tournée ; sinon fermer l'entrée. Pièce : `.ai/annexes_backlog_1206/etape0_mesures_navigateur.md`.

---

### [bureau/auth] Connexion Microsoft dans le navigateur : « redirect_uri » refusé par Azure

**Constaté le 2026-11-11** (poste de l'utilisateur, v8.1.1). Le serveur construit `http://localhost:<port lié>/auth/xbox/callback` (`handlers/auth_browser_login.go`, port mémorisé dans `desktop/port`, 53891 sur ce poste). Microsoft répond `invalid_request … redirect_uri … not valid` : l'enregistrement Azure du client `e1cb35ab` ne porte pas `http://localhost/auth/xbox/callback` sous la plateforme « Applications mobiles et de bureau » (seule plateforme où le port est libre ; sous « Web » le port doit correspondre exactement). Rien dans le code ni dans les bases copiées ne change cette adresse. **Réglé côté Azure le 2026-11-11 par l'utilisateur** (adresse ajoutée à l'inscription) ; reste à vérifier depuis l'application une fois les services Halo revenus. Le code d'appareil avait échoué le même jour pour une autre raison : `settings.svc.halowaypoint.com/spartan-token` en dépassement de délai (service de jetons Halo injoignable ce jour-là, voir l'entrée du journal). **Mis à jour le 2026-11-30** (plan du 29 novembre, D.2) : la vérification est une ligne de l'artefact des vérifications (ordre 1011) ; l'entrée se ferme sur le constat du user.

---

### [docs/outillage] La CLI `duckdb` n'est pas installée sur le poste, alors que la documentation la cite

**Relevé le 2026-11-29** (sous-piste « gestes » du décodeur, plan du 29 novembre). `CLAUDE.md` et les consignes des agents donnent des requêtes `duckdb <base> "SELECT ..."` ; l'exécutable est absent du poste. Un agent a lu une copie de la base par Python, ce que le projet interdit (sans écriture ni fichier versionné ; déduit : faute de la CLI). **Pour reprendre :** installer la CLI sur le poste, ou remplacer la consigne par un outil Go du dépôt. **Effort : S. Priorité : basse.**

---

### [temps forts] Table des catégories de médaille figée : le test d'empreinte cité n'existe pas

Noté le 2026-12-07 (ADR 0052, limites connues, écrit à l'item T.9 du plan du 6 décembre). Les classes de médaille du détecteur
viennent d'une table figée (lue le 2026-11-30, jamais relue en base à l'exécution), pour qu'une révision donne toujours le même
fichier. Un commentaire de cette table cite un test d'empreinte qui n'existe pas : une médaille reclassée n'est pas détectée,
la révision du détecteur doit se monter à la main. **Pour reprendre :** écrire le test d'empreinte, ou corriger le commentaire.

---

### [match/rejeu] Panneau de détail du joueur : ses antagonistes excluent encore les bots

Noté le 2026-12-07 (plan du 6 décembre, section 13, à la suite de A.6). La page du match compte maintenant les bots comme le
rejeu (A.6, règle du user : les bots comptent partout). Le panneau de détail du joueur (`PlayerDetailPanel.tsx`) garde ses
antagonistes sans bots ; sa source est autre (paires de l'onglet combat). **Pour reprendre :** aligner le panneau sur la même
règle, ou dire pourquoi il diffère.

---

### [code mort] `ActiveSyncJobID` de `domain/session.go` n'a pas d'écrivain

Noté le 2026-12-07 (plan du 6 décembre, section 13, à la suite de A.11, qui a retiré `activeSyncJobId` du bootstrap). Le champ
`ActiveSyncJobID` de `domain/session.go` n'a toujours aucun écrivain. **Pour reprendre :** vérifier par recherche (hors tests),
puis le supprimer avec ses tests (règle 7).

---

### [bureau/clips] Fenêtre fermée : seul le clip en cours de rendu retient la page

Noté le 2026-12-07 (plan du 6 décembre, section 13, à la suite de B.1). Quand la croix détruit la fenêtre, seul le clip en cours
de rendu retient la page jusqu'à sa fin (le moteur de rendu vit dans la page) ; les clips en file attendent la prochaine
ouverture. La file est rangée sur disque : rien ne se perd. **Pour reprendre :** décider si c'est le comportement voulu
(décision D-12 : « un clip en cours se termine d'abord ») ou si la file entière doit se terminer fenêtre cachée.

---

### [tests/charge] Le paquet `archlint` dépasse le délai de 10 minutes sous charge

Noté le 2026-12-07 (plan du 6 décembre, section 13). Sous charge, les tests du paquet `internal/archlint` dépassent le délai
par défaut de 10 minutes ; avec `-timeout 40m` ils passent. **Pour reprendre :** mesurer la durée au repos, puis relever le
délai de la cible `make` et de la CI ou découper la famille.

---

### [dette] Restes de la découpe des fichiers du serveur (E0) : une fonction longue et trois commentaires faux

Noté le 2026-12-07 (plan du 6 décembre, section 13, après E0.1, E0.2 et E0.4). `HealthScheduler.runCycle` fait aussi 103 lignes
(au-delà de 80) ; des commentaires citent encore `server_apiv1.go` comme lieu de montage des routes (le fichier est découpé par
domaine) ; la documentation du paquet dans `port/tactical.go` dit à tort que `services.go` dépasse 500 lignes. **Pour reprendre :**
sortir des étapes de la fonction, corriger les trois commentaires (règle 17).

---

### [web/explorateur] Restes de la découpe du tableau de l'Explorateur (E0.3)

Noté le 2026-12-07 (plan du 6 décembre, section 13, après E0.3). Le tableau de l'Explorateur garde son propre tri au lieu de
`lib/table/useColumnSort` (règle 13) ; un commentaire de `apps/web/eslint.config.js` cite encore l'exemption de taille retirée ;
l'en-tête du composant cite une fonction et une liste de colonnes périmées. **Pour reprendre :** passer le tri à
`useColumnSort` (témoins de rendu avant/après), corriger les deux commentaires.

---

### [mvp/badge] Le badge de fin de match lit ses éliminations parfaites dans une table incomplète

Noté le 2026-12-07 (plan du 6 décembre, section 13, étape 0 de MVP et LVP). Le badge de fin de match lit ses éliminations
parfaites dans `medals_earned`, incomplète pour une partie des joueurs (30 lignes sur 769 en écart avec le film). La dernière
tranche de MVP et LVP concorde avec le badge par construction (elle applique le même calcul au tableau final), donc l'écart
touche les deux. **Pour reprendre :** mesurer l'effet sur le rôle affiché, puis lire ces éliminations ailleurs ou compléter la
table.

---

### [suivi de présence] Une erreur de lecture du magasin de jetons efface l'état du suivi, avec un message faux

Noté le 2026-12-07 (relecture de S.2, plan du 6 décembre). Au démarrage, une erreur de lecture du magasin de jetons est traitée
comme un refus de l'accord de mise en commun : l'état du suivi est effacé et le journal donne une cause fausse. **Pour
reprendre :** désactiver le suivi sans effacer son état, et journaliser la vraie cause.

---

### [suivi de présence] Un retrait d'accord n'agit qu'au redémarrage suivant

Noté le 2026-12-07 (relecture de S.2, plan du 6 décembre ; écrit dans l'ADR 0038, amendement du 2026-12-06). L'accord du compte
de suivi est relu à chaque démarrage, pas en cours de route : après un retrait d'accord, le jeton continue de servir jusqu'au
redémarrage suivant. **Pour reprendre :** relire l'accord à chaque rafraîchissement du jeton, ou garder la limite assumée dans
l'ADR.

---

### [suivi de présence] Sans compte consentant, le journal dit « jetons expirés » au lieu de dire que l'accord manque

Noté le 2026-12-07 (relecture de S.2, plan du 6 décembre). Quand aucun compte n'a donné son accord, le journal écrit « jetons
expirés, se reconnecter » ; la cause réelle est l'accord manquant. `EnsureWatcherAccessToken` ne revérifie pas l'accord
lui-même. **Pour reprendre :** un message distinct pour l'accord manquant, et la revérification dans la fonction.

---

### [web/lecture] Le bandeau « Données en cours de mise à jour » ne couvre que la base occupée

Noté le 2026-12-07 (plan du 6 décembre, à la suite de S.5). Une page déjà chargée garde ses données, avec un bandeau, quand un
rechargement échoue parce que la base est occupée. Toute autre erreur sur une page déjà chargée remplace toujours la page.
**Pour reprendre :** décider si toute erreur de rechargement garde les données affichées avec un bandeau.

---

### [scheduler] En-têtes `Package scheduler` en double dans plusieurs fichiers

Noté le 2026-12-07 (plan du 6 décembre, découvertes). Plusieurs fichiers du planificateur portent chacun un en-tête
`Package scheduler`, ce qui donne une documentation de paquet en double. **Pour reprendre :** garder un seul commentaire de
paquet et retirer les autres.

---

### [garde-rails] La porte « profil suivi » est écrite en quatre exemplaires

Noté le 2026-12-07 (plan du 6 décembre, découvertes). La porte qui refuse tout travail pour un joueur sans profil suivi est
écrite quatre fois (démarrage du suivi de présence, authentification de l'API, rattrapage du coup d'envoi, artefacts de rejeu),
plus l'accesseur de la configuration : la règle des deux copies (règle 6) est dépassée et aucun garde-rail ne l'impose.
**Pour reprendre :** un helper canonique (la porte `domain.ProfileGate` existe côté coordinateur, daemon et SSO), les copies
migrées, et un garde-rail qui interdit l'ancien littéral.

---

### [sync/bureau] Vérification rapide quand le jeu tourne : deux détections, choix du compte, définition du « joueur du poste »

Noté le 2026-12-07 (plan du 6 décembre, découvertes de S.7). (1) Avec le suivi de présence actif, les deux détections (celle du
jeu sur le poste et celle de la présence) lisent chacune l'historique ; il n'y a pas de double synchronisation, mais deux
lectures. (2) Avec plusieurs comptes connectés, le premier par identifiant est pris. (3) La définition du « joueur du poste »
(compte connecté à jeton valide et profil suivi sur un titre à client PC, premier par identifiant) a été posée à l'exécution et
soumise au user. **Pour reprendre :** confirmer la définition avec le user ; ne lire l'historique qu'une fois par cycle ; dire
quel compte est pris quand il y en a plusieurs.

---

### [sync/recalculs] Match ancien sans marque de rejeu des notes, et report d'un rejeu qui lit l'arriéré du titre entier

Noté le 2026-12-07 (plan du 6 décembre, découvertes de S.4). Un match ancien rangé par le cycle d'un coéquipier, ou dont
l'après-synchronisation a été sautée faute de verrou, reste sans marque de rejeu jusqu'au prochain recalcul complet. Le report
d'un rejeu (borné à 2 h au plus par l'exécution de S.4) lit l'arriéré du titre entier, pas celui du joueur. **Pour reprendre :**
poser la marque à l'insertion du match ancien, et lire l'arriéré du joueur seul.

---

### [lecture/réactivité] Pendant un rejeu complet des notes, une lecture attend environ 2 s en médiane

Noté le 2026-12-07 (plan du 6 décembre, découvertes de S.1 et S.4). Pendant un rejeu complet des notes, une lecture attend
environ 2 s en médiane : la durée des rafales d'écriture. Sujet de réactivité à part, hors du verrou lui-même. **Pour
reprendre :** mesurer l'attente page par page, puis décider de raccourcir les rafales.

---

### [lecture/serveur] Le budget d'attente d'une lecture, hérité par un travail détaché de la requête, ne se renouvelle pas

Noté le 2026-12-07 (plan du 6 décembre, découvertes de S.3). Le budget d'attente d'une lecture est compté par requête (S.3) ;
un travail détaché de la requête (`context.WithoutCancel`) hérite du budget déjà entamé et ne le renouvelle pas. Sites
candidats : le handler des médias manquants et le paquet de mise en commun des exécutions. Le commentaire de l'emprunteur
partagé de la synchronisation est devenu faux dans ce cas. **Pour reprendre :** un budget neuf à l'entrée d'un travail
détaché, et corriger le commentaire.

---

### [profils/sync] La création d'un profil sans jeton relance un cycle de tous les profils, hébergé compris

Noté le 2026-12-07 (plan du 6 décembre, découvertes de S.6). Créer un profil sans jeton relance un cycle de tous les profils,
y compris sur le site hébergé. **Pour reprendre :** ne relancer que le profil créé, ou rien tant qu'il n'a pas de jeton.

---

### [rejeu 2D partagés] Faits de film hors du dossier partagé, parc non déplacé, réglage sans écran

Noté le 2026-12-07 (plan du 6 décembre, découvertes de S.8). Trois limites de `replay_artifacts_dir` : les faits de film
restent sous le cache local, hors du dossier partagé (la republication depuis les faits n'est donc pas mutualisée) ; changer le
réglage ne déplace pas le parc existant ; le réglage n'a pas d'écran. **Pour reprendre :** décider si les faits de film se
partagent aussi, et s'il faut un écran de réglage.

---

### [explorateur/sessions] Places de l'Explorateur : 277 ms pour 10 000 matchs ; deux tailles de lobby

Noté le 2026-12-07 (plan du 6 décembre, découvertes de la piste M). La lecture des places est passée de 403 ms à 277 ms pour 10 000
matchs après allègement, résultat identique ; piste suivante si besoin : calculer le badge côté SQL. La taille du lobby de la
page Sessions (présents à la fin) diffère de celle de l'Explorateur (lignes du tableau du match). **Pour reprendre :** décider
quelle taille fait foi, ou les nommer différemment à l'écran.

---

### [sessions/MVP] État vide des rôles MVP et LVP sans cause, et pas de garde sur la clé des rôles

Noté le 2026-12-07 (plan du 6 décembre, découvertes de la piste M). Quand les rôles MVP et LVP sont vides, l'état vide ne dit pas la
cause (film absent ou illisible). Rien ne garantit, dans la page de détail, que la clé des rôles est liée à la capacité de rejeu :
pas de garde. **Pour reprendre :** deux textes d'état vide selon la cause, et un garde qui lie la clé à la capacité.

---

### [docs] `docs/ACKNOWLEDGMENTS.md` cite encore le décodeur v1.6.1

Noté le 2026-12-07 (plan du 6 décembre, découvertes). Le fichier de crédits cite la v1.6.1 du décodeur ; la version montée est
la v1.8.0. **Pour reprendre :** mettre la version à jour.

---

### [films] `DownloadBlobLimite` pourrait aussi borner la lecture d'un morceau de film

Noté le 2026-12-07 (plan du 6 décembre, découvertes de A.15, qui a passé une limite de lecture aux images de carte). La même
limite pourrait borner la lecture d'un morceau de film : taille annoncée plus une marge. **Pour reprendre :** mesurer la marge
sur le parc, puis passer la limite aux appels de téléchargement des films.

---

### [lint Go] Plusieurs dizaines de constats anciens hors baseline sur les paquets lintés entiers

Noté le 2026-12-07 (plan du 6 décembre, découvertes). Sans `--new-from-rev`, lint de paquets entiers (config, handlers,
`cmd/levelup`, `service/replay3d`) remonte plusieurs dizaines de constats anciens qui ne sont pas à la baseline. **Pour
reprendre :** les traiter paquet par paquet, ou les ajouter à la baseline avec la date.

---

### [outillage/poste] Fichiers en CRLF dans le dossier de travail : `gofmt -l` échoue en local

Noté le 2026-12-07 (plan du 6 décembre, découvertes). Plusieurs fichiers du dépôt et des briques sont en CRLF dans le dossier
de travail du poste (`core.autocrlf`), ce qui fait échouer `gofmt -l` localement alors que l'index est en LF. **Pour reprendre :**
un `.gitattributes` qui fixe `eol=lf` sur les sources, ou contrôler le format sur l'index.

---

### [sync/verrou] Trois passes s'exécutent sans le verrou d'écriture de la base du joueur

Noté le 2026-12-07 (journal du plan du 6 décembre, piste S : découverte de S.1). Le LUSR incrémental de Halo 5, le post-score de
Halo 5 et les étapes d'après-import OpenSpartan écrivent la base du joueur sans tenir son verrou d'écriture. **Pour reprendre :**
les passer sous `AcquirePlayerWriterTimeout`, par rafales courtes comme le recalcul des notes.

---

## 2. En attente du user ou d'une ressource (3)

Rien à coder tant que la vérification à l'écran n'est pas faite ou que la ressource n'est pas arrivée.

---

### [temps forts/3D] Clips vidéo des temps forts : livrés au bureau, reste le site hébergé

**Décisions du user le 2026-11-25, livrées par le plan des temps forts et le plan du 2026-12-06 (ADR 0052, items T.1 à T.10).** Les
temps forts sont repérés côté serveur à partir du rejeu (un fichier par match), et un clip vidéo se rend depuis la vue 3D, vue
subjective du joueur qui réalise le temps fort, rangé dans la bibliothèque des Médias avec une miniature animée. Rendu sur
l'application de bureau seulement, en arrière-plan, une file groupée par match.

**Reste (hors plan du 2026-12-06, décision D-2) :** aucun clip sur le site hébergé, qui n'a ni carte graphique ni fichiers du
jeu ; la démonstration cache les clips (D-8). **Pour reprendre :** un besoin de clips hébergés, qui demanderait un autre
moteur de rendu (sort des clips sur le site hébergé à décider alors). **Effort : L. Priorité : très basse.**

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

## 3. Décodeur de film (5)

Chaque entrée demande une recherche ou une version de la brique `halo-infinite-film-decoder` (la v1.8.0 est publiée et montée), puis, le cas échéant, une montée dans LevelUp. Les restes `[!]` du plan du 29 novembre, dont la reprise dépend d'une condition, sont au registre des reports (`.ai/REGISTRE_REPORTS.md`).

---

### [décodeur/gestes] Gestes écrits par le film sans index de joueur : six lancers de bots restent sans joueur

**Relevé le 2026-11-29** (contrôle du corpus de la v1.7.0, item F3.3), instruit par le plan du 2026-12-06 (item F6a, `[!]`).
Décodage propre : 6 gestes sans joueur sur 292 (l'écart annoncé de 44 sur 340 venait de l'outil de mesure). Les 6 sont des
lancers de bots : la référence d'unité de l'en-tête désigne la piste du bot. La règle « unité vers piste », contrôlée sur les
gestes qui portent déjà un joueur, ne retrouve pas ce joueur dans 37 cas sur 286 (13 %) sur le premier film et 5 sur 259 sur le
second ; aucun geste de bot ne permet de la contrôler. Sans preuve, pas d'attribution. Sur un film de build 1.10, 2 corps à
corps restent sans propriétaire lisible. Voir aussi l'entrée « [décodeur/touches] » ci-dessous et le registre des reports.
**Pour reprendre :** un film de bots dont on connaît le propriétaire du geste, pour contrôler la règle.

---

### [décodeur/variantes] Option de variante `0x8d9d0ac5` sans nom

**Relevé le 2026-11-29** (item F5.2 du plan du 29 novembre), instruit par le plan du 2026-12-06 (item F7, `[!]`). L'option
`0x8d9d0ac5` figure dans 36 des 41 films qui portent des options et reste sans nom : sa source n'a pas été trouvée (table des
modes de libfilmshell et listes publiques essayées). Les 50 autres noms trouvés sont ajoutés, crédités : 64 hachages sans nom
sur le parc avant, 14 après. **Pour reprendre :** chercher la source du nom (exécutable du jeu, dépôts de Den), sans le
deviner. **Effort : S à M. Priorité : basse.**

---

### [décodeur/touches] La règle « unité vers piste » désigne un autre joueur que l'index du geste dans 13 % des gestes

Noté le 2026-12-07 (plan du 6 décembre, découvertes de F6a). La règle qui relie une unité à une piste (celle qui nomme la
victime d'une touche) désigne un autre joueur que l'index du geste dans 13 % des gestes d'un film de Grand combat, toujours les
mêmes paires, piste d'un humain. Cause non élucidée (corps repris par un bot, ou décalage de numérotation). **Pour reprendre :**
l'instruire avant de se fier aux victimes des touches sur les matchs à bots (chantier « précision »).

---

### [décodeur/drapeau] Deux films gardent un écart entre les portages du sync et ceux du document

Noté le 2026-12-07 (plan du 6 décembre, découvertes de F5b). Après le nommage par l'entrée, deux films gardent un écart entre
les portages du sync et ceux du document, sans lien avec l'entrée : un joueur décalé de 28 s sur l'un, de 198 ms sur l'autre.
**Pour reprendre :** chercher la cause dans le film (lecture de la grammaire, pas d'heuristique).

---

### [décodeur] Restes de la v1.8.0 : fenêtres en images, vies sans mort, vitesse, un film sans victime

Noté le 2026-12-07 (plan du 6 décembre, découvertes de F2, F3, F8 et F10). (1) Deux fenêtres de la cause de fin de vie sont
exprimées en images (5 et 1) au lieu de millisecondes ; LevelUp les tolère par des entrées datées ; à convertir dans une
prochaine version. (2) `deathsWithoutLife` vaut 1 et 2 sur deux témoins. (3) La vitesse de la v1.8.0 n'est pas mesurée ; sur la
v1.7.1, la mesure appariée donnait de 4,1 à 9,9 % de plus que la v1.6.1, la lecture d'octets de la couche source en tête du
profil, sans correctif prouvé à sortie identique. (4) Un film reste à 0 victime retrouvée sur 120 (fil non transmis ligne à
ligne, F2). (5) Deux cas de fin de vie restent `unknown` : remise en place horloge en marche, fin d'une prolongation (F3).
**Pour reprendre :** à la prochaine version du décodeur, avec la mesure de vitesse appariée au repos.

---

## 4. Après la 8.3.0, ou bloqué faute de donnée (6)

Prévu pour une version suivante, ou impossible tant que le jeu ne fournit pas la donnée.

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

### [fonds de carte] 44 cartes au calage dérivé, gardées au fond publié : recuisson carte par carte

**Relevé le 2026-11-30, repris par le plan du 2026-12-06 (item G.5, ouvert : geste du user).** La recuisson des fonds Rendu et
Relief avec les briques `halo-infinite-map-images` v1.5.0 et `halo-infinite-files-reader` v1.3.0 a installé 70 cartes sur 114. Les
44 autres (42 cartes Forge, plus les natives `sgh_blueprint` et `sgh_interlock`) sortent avec un calage différent du publié
(taille du cadre, origine ; une carte Forge change d'échelle) et gardent leur fond publié. Vérifié sur Isolation : les anciennes
briques donnent le même écart, donc les fonds publiés viennent d'une cuisson plus ancienne (déduit pour les 43 autres). Les
recuire décale les repères posés sur ces cartes.

Ce qui change depuis : la brique des cartes v1.6.0 est montée (G.4) ; une seule recuisson, après les corrections de la brique
(sonde de lumière et coupe de maillage retirées des volumes de mort, K.1 ; passages couverts et contremarches du Relief, K.3 ;
plan par mode, K.5) ; les cartes Forge déjà recuites sont remesurées aussi. Décision du user du 2026-12-06 : les fonds Rendu
des cartes Forge ne sont pas recuits pour l'échelle des objets ; le Plan reste la référence. Reste, carte par carte, avec
vérification à l'écran par le user : relire d'abord les avis par carte (`data/titles/halo_infinite/reference/map_fond_avis_2026-11-13.json`
et `map_fond_avis_lot2_2026-11-14.json`), puis recuire. Liste des cartes et des deux calages :
`.ai/annexes_rejeu_3d/fonds_sautes_2026-11-30.txt`. Gestes : `.ai/gestes_prod_8_3_0.md`, section « Plan du backlog du 6 décembre ».

**Effort : moyen. Priorité : basse.**

---

### [fonds de carte] Security Zone : plan « autres modes » refusé par le garde-fou, comprendre l'écart

Noté le 2026-12-07 (demande du user).

**Constat :** à l'ajout du plan par mode sans recuisson (commande `mapfond-build --plan-seul`), la famille « autres modes » de Security Zone a été refusée par le garde-fou de surface : elle diffère de 36,5 % du plan de base, pour un seuil de 25 %. La carte garde son plan habituel dans tous les modes.

**À faire :** comprendre d'où vient l'écart (objets propres à un mode qui changent vraiment la surface praticable, ou défaut de lecture de la variante), puis décider : accepter ce plan par une exception datée, corriger la lecture, ou laisser la carte au plan de base.

Origine : demande du user du 2026-12-07.

---

### [fonds de carte] Points d'apparition des cartes natives : rien n'est écrit aujourd'hui

Noté le 2026-12-07 (demande du user).

**Constat :** `mapfond-build --apparitions-seul` ajoute les points d'apparition aux fonds des cartes Forge, mais n'écrit rien pour les cartes natives (celles lues dans les modules du jeu). Les fonds publiés des cartes natives n'ont donc pas de points d'apparition.

Les variantes des cartes natives portent ces points. On les rapatrie avec `mapnav-fetch -fichier map.mvar` (appel anonyme). L'aperçu du 7 décembre les a dessinés à partir de ces variantes, hors du dépôt.

Limite connue : 28 variantes rapatriées sur 35. Environ 7 sont refusées parce que leur nombre d'objets diffère de celui du catalogue (la jointure entre catalogue et variante casse). Ces cartes resteraient sans points tant que cette jointure n'est pas comprise.

**À faire :** écrire le chemin natif de `--apparitions-seul` : lecture de la variante, projection dans le calage publié du fichier annexe du fond, écriture du seul champ des apparitions, avec un test. Puis l'appliquer aux fonds natifs, sans recuire.

**Effort : moyen.**

Origine : demande du user du 2026-12-07.

---

### [rejeu 3D/sync] Savoir qu'un match commence, et sur quelle carte, pour préparer la carte 3D pendant le match

Noté le 2026-11-30 (lot « lectures pendant le rattrapage », plan `.ai/PLAN_LECTURES_PENDANT_RATTRAPAGE_2026-11-30.md`).
Chantier à part, décidé par le user le 2026-11-30. Aujourd'hui LevelUp ne le sait pas : la présence Xbox telle qu'elle est lue (`internal/presence`) ne retient que en ligne, titre, actif. Pistes à vérifier : (a) le texte de présence du Xbox Live (ce que les amis voient), peut-être porteur du mode et de la carte : enregistrer une réponse brute pendant un match ; (b) sur le poste, les fichiers que le jeu charge au lancement d'une carte (plus fragile). Usage : construire la carte 3D (600 à 900 Mo) pendant la partie pour qu'elle soit prête à la fin. À trancher avec le chantier 3D : pendant une partie, les tâches lourdes sont mises en pause ; la construction d'une carte en fait-elle partie ?

---

### [fonds de carte/plan par mode] Restes du plan par mode : garde, journal superflu, lecture de la table des familles

Noté le 2026-12-07 (plan du 6 décembre, K.5, `[!]` pour la garde, et découvertes). (1) Garde par positions jouées non faite :
les positions rangées n'ont ni mode ni match, donc rien ne permet de vérifier le plan par mode contre des positions jouées.
(2) `-relief-seul` calcule aussi le plan par mode, ce qui rend son journal superflu. (3) La table des familles de mode est lue
par le service et non par l'adaptateur sémantique. (4) Mesures de K.5 à relire : seule l'Infection change des passages ; Live
Fire perd 38,7 m² hors Infection (accord avec la recherche) ; Streets perd 55,0 m² (la recherche en donnait 70,4) ; une carte
Forge est refusée par le garde-fou de 25 %. **Pour reprendre :** donner un mode et un match aux positions rangées, puis écrire
la garde ; déplacer la lecture de la table.

---

### [brique des cartes] README : lien vers l'ancien dossier et exemple du fichier du relief

Noté le 2026-12-07 (plan du 6 décembre, découvertes). Le README de la brique `halo-infinite-map-images` garde un lien
vers l'ancien dossier `libs/himap` (qui n'existe plus dans ce dépôt) et un exemple qui cite `.relief.json` alors que le fichier
est `<clé>.relief.json.gz`, jamais `.json` (ADR 0049). **Pour reprendre :** corriger dans le dépôt de la brique, à la prochaine
version.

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
| 2026-12-07 | **[précision] Précision des armes à énergie** — traité (plan `.ai/V8.3/PLAN_PRECISION_FIESTA_2026-12-06.md`, étapes 3 et 4) : le décodeur v1.9.x compte les tirs par les projectiles créés et les touches par arme, armes à énergie comprises ; la précision par arme d'Infinite est rangée et servie par LevelUp, marquée approximative quand une part de ses comptes vient d'une règle ajustée. Reste au backlog le cas des projectiles de plasma sans tir écrit (entrée du décodeur v1.9.1 ci-dessous). |
| 2026-12-07 | **[plan du 6 décembre] Entrées du backlog traitées par le plan `.ai/PLAN_BACKLOG_2026-12-06.md`** — retirées à la clôture (item par item dans le journal du plan et dans git) : section 1 (menu de l'icône B.2 B.3, barre de défilement B.5, tailles des marquages en pixels CSS C.1, croix de la fenêtre B.1, titre de test de l'installeur B.6, HLS d'un clip A.14, branche morte de `MatchEncountersTable` D.8, marques de notes A.5, deux tests instables A.12, gardes web D.9, portages du sync F5b, bots antagonistes A.6, `Q15MatchEvents` A.11, outils `replay-equiv` et `replay-corpus-gate` A.13, avertissement du registre des matchs A.8, six constats P2 de la 3D R.1 à R.5, largeur des pages D.10, session par défaut des 90 jours A.1, part attendue des tendances A.4, retouches web D.1 à D.6, titre d'un défi D.16, bannière du score C.9 par F11, goutte d'apparition C.5 et K.6) ; section 3 (secours du drapeau F4, vitesse F8, clé de saut de `backfill-killsource` F9 et G.1, nommage d'un bot F5, gestes figés F6b, messages en anglais F1, victime absente F2) ; section 4 (MVP et LVP dans le temps M.1 à M.8, plan par mode K.5, passages couverts et contremarches K.3 et K.4, types de volumes de mort K.1, échelle des objets Forge K.2, verrou de la base du joueur S.1, rejeux 2D partagés S.8, vérification rapide quand le jeu tourne S.7, découvertes des lectures S.3 à S.5, consentement du suivi de présence S.2) ; blocs de découvertes de l'en-tête du match, du premier lancement et de l'audit depuis la 8.2.0 (A.2, A.3, A.7, A.9 à A.11, A.15, B.7, B.8, C.7, C.12, D.7 à D.15, E0.1 à E0.4, F3 et G.2, R.6, R.7, S.2, S.6, T.1). Les restes sont réécrits dans leurs entrées ou au registre des reports. |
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

## Chantier « précision » (tirs, touches, précision par arme) — section dédiée

Ouverte le 2026-11-22 à la demande du user (« mets ça dans une section dédiée pour pas qu'on confonde avec les autres
travaux de type décodeur »). Le user a annoncé ce chantier le même jour, avec ses propres idées, à recueillir avant
d'ouvrir un plan. Tout ce qui touche à la justesse des tirs, des touches et de la précision par arme se note ICI, pas
dans les découvertes du décodeur. Les écarts que le gate du corpus accepte pour la v1.5.0 du décodeur renvoient à cette
section : à la reprise, relire les décisions datées du 2026-11-22 de `config/replay_corpus.toml`.

État au 2026-12-07 (plan `.ai/V8.3/PLAN_PRECISION_FIESTA_2026-12-06.md`, clos) : la précision par arme d'Infinite est lue dans le film (décodeur v1.9.1), rangée et servie. Modes classiques à 90,6 % des joueurs à 3 points ou moins de l'API ; Fiesta à 70,7 %, sous la cible, affichée approximative (décision du user D-15). Les écarts restants sont au registre des reports, les constats de la revue finale ci-dessous.

- **Tirs du BR75 sur un film de build ancien** : trois joueurs passent hors des 10 % de l'API après la lecture des tirs à tout rang ; des numéros de tir alternent entre deux unités en moins de 500 ms, cause non prouvée. Baisse acceptée par le user le 2026-11-22.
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
- **Précision par arme sur les vieux matchs et en Grande bataille : à investiguer ou non** : depuis le décodeur v1.9.0 (seuils de lecture suffisante à 0,90 et 1,20, armes ordinaires seules), trois matchs témoins du contrôle des rejeux ont moins de joueurs à lecture suffisante (deux en Grande bataille, un Arena ancien : de 11 à 3, de 11 à 9, de 7 à 6). Les joueurs écartés étaient surtout faux, mais parmi ceux qui restent suffisants, plusieurs ont encore 15 à 130 points d'écart avec la précision de l'API (Grande bataille, versions du jeu antérieures à la 1.13). Écarts acceptés par le user le 2026-12-07, inscrits en décisions du contrôle des rejeux (`config/replay_corpus.toml`). **Pour reprendre :** évaluer s'il est pertinent d'investiguer et de corriger.
- **Décodeur v1.9.1, éclats de Marteau d'un bot comptés à un joueur** (revue finale du plan précision, 2026-12-07) : `replay/bilan_creations.go:123` ne teste que l'attaquant ; quand un bot frappe au Marteau pendant qu'une tête de Marteau d'un joueur est encore en vol, ses secondaires (environ 21 par coup) s'ajoutent aux tirs de ce joueur, sans marque approximative, et sa précision au Marteau baisse. Prouvé par un test jetable du relecteur. Correctif = nouvelle version du décodeur et régénération des rejeux : décision du user.
- **Décodeur v1.9.1, rapport des doublons sur deux populations** (même revue) : `replay/bilan_tirs.go:327` divise les messages d'effet (objets, véhicules, après la coupure, effets nuls compris) par la somme des touches selon les règles (coefficients de cible et de Fiesta). Un joueur qui frappe beaucoup d'objets peut passer « non suffisant » sans doublon, et le verdict d'un film change selon `RandomStarts`. Déduit du code ; pour le confirmer, compter sur le parc les joueurs dont le verdict change entre l'ancien et le nouveau dénominateur. Le commentaire de `replay/document_hits.go:96` décrit encore l'ancien compte.
- **Décodeur v1.9.1, projectiles de plasma sans tir écrit non comptés** (même revue) : `replay/bilan_creations.go:93` et `:233` ; un joueur dont les projectiles de Pistolet à plasma n'ont aucun tir écrit à son nom n'a ni tir ni ligne d'arme, contrairement à l'en-tête du fichier. Déduit, jamais observé sur un film réel.
