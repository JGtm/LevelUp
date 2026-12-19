# Clips des temps forts — instruction de D-10 (item 0.0)

Rédigé le 2026-11-30, en lecture seule. Les clips (lot C) sortent dans la version qui suit la 8.3.0. Ce texte
prépare la décision C.0 : pour chaque point, les options et une recommandation. Les chiffres de rendu (temps,
mémoire, taille réelle) viendront de la mesure C.1 ; ceux d'ici sont calculés depuis le code.

Chaque affirmation porte « vérifié » ou « déduit ». Chemins relatifs à `apps/go-api/` et `apps/web/src/`.

## Chiffres de départ

- **Débit vidéo.** Le module d'export vise 0,1 bit par pixel et par image, borné entre 2 et 40 Mbit/s
  (`features/match-replay/export/replayVideoEncoder.ts:100-103,157-159`, vérifié). En 1080p à 60 images par
  seconde : 12,4 Mbit/s, soit 1,56 Mo par seconde. Le son ajoute 128 kbit/s (`:231`, vérifié).
- **Taille d'un clip** (déduit de ce débit ; C.1 mesure) :

| Durée | 1080p, 60 i/s | 1080p, 30 i/s |
|---|---|---|
| 8 s | 12,6 Mo | 6,4 Mo |
| 15 s | 23,6 Mo | 11,9 Mo |
| 20 s | 31,5 Mo | 15,9 Mo |

- **Cadence.** L'export 2D de LevelUp tourne à 30 images par seconde (`EXPORT_FPS`, `:83`, vérifié). La mesure
  C.1 demande 60. La cadence des clips est donc un choix à part : voir le point 1.
- **Nombre de moments.** Avant tout seuil, un joueur a 5 à 17 moments bruts par match (vérifié sur 7 rejeux,
  `conception.md` § 2). Le détecteur final en gardera bien moins.

## 1. Durée et bornes

| Option | Effet |
|---|---|
| A. Bornes du détecteur, de 8 à 20 s | chaque clip a la durée de son moment ; un moment court est allongé à 8 s, un long coupé à 20 s |
| B. Durée fixe de 15 s | simple, mais coupe les longues séries et délaie les actions courtes |
| C. Bornes du détecteur sans plafond | une longue série donne un clip de 40 s et plus : rendu long, fichier lourd |

**Recommandation : A.** Trois règles l'accompagnent.

1. Le clip s'arrête au plus tard 1,5 s après la mort du joueur : après, la vue subjective ne montre plus rien
   d'utile. (déduit ; à voir sur un clip de C.1)
2. Un moment de plus de 20 s garde la fenêtre de 20 s la mieux notée, pas son début.
3. Cadence : 60 images par seconde si C.1 montre un rendu de 15 s en moins d'une minute, sinon 30. Le fichier
   pèse alors deux fois moins.

## 2. Nombre de clips

| Option | Effet |
|---|---|
| A. Au plus 3 par match et par joueur sélectionné | même nombre que le seuil de qualité D-2, qui juge les 3 premiers moments |
| B. 1 par match et par joueur | le meilleur moment seul ; peu de disque, mais un bon match en perd deux |
| C. Tous les moments au-dessus d'un seuil de note | nombre variable ; un match chargé peut en produire dix |

**Recommandation : A.** Le plafond porte sur les moments proposés. Le rendu reste à la demande (point 4) : la
liste montre au plus 3 moments par joueur, et « Créer le clip » agit sur un moment à la fois.

## 3. Place sur le disque

Ordre de grandeur : 3 clips de 15 s font environ 70 Mo par match et par joueur à 60 images par seconde. Cent
matchs entièrement rendus pour un joueur font 7 Go. (déduit du débit) À la demande, le total réel sera bien
plus bas.

| Option | Effet |
|---|---|
| A. Total affiché, aucun plafond | simple ; le disque peut se remplir sans alerte |
| B. Total affiché et avertissement au-delà d'un seuil réglable | le user garde la main ; rien n'est supprimé |
| C. Plafond dur qui refuse tout nouveau rendu | protège le disque, mais bloque sans que le user l'ait choisi |

**Recommandation : B**, avec un seuil par défaut de 10 Go, et une garde simple : un rendu ne démarre pas s'il
reste moins de 2 Go libres sur le disque, avec un message qui le dit. Aucune suppression automatique (D-6).
Les clips ne comptent pas dans le plafond du cache 3D (D-6).

## 4. Moment du rendu

| Option | Effet |
|---|---|
| A. À la demande seulement | le user clique « Créer le clip » ; une file, un rendu à la fois |
| B. Automatique après la synchronisation, pour les joueurs sélectionnés | les clips sont prêts sans geste ; c'est un rendu en lot, soumis à l'accord du user (D-5) |
| C. Automatique quand le poste est inactif | comme B, mais demande de détecter l'inactivité ; rien n'existe pour cela |

**Recommandation : A pour la première version.** B se réexamine après C.1, une fois connue la durée d'un rendu.
Si B est retenu plus tard : réglage désactivé par défaut, limité aux 3 moments du joueur actif, dans la même
file.

## 5. Rendu pendant une partie

La file de régénération des rejeux attend déjà la fin d'une partie, et l'affiche
(`internal/replayregen/service.go:352`, `waitTurn` et `setWaitingGame`, vérifié).

| Option | Effet |
|---|---|
| A. La file attend la fin de la partie | le jeu garde la carte graphique ; le clip arrive après |
| B. Rendu pendant la partie | clip plus tôt, au prix de saccades possibles en jeu |
| C. Réglage laissé au user | souplesse, mais un réglage de plus à expliquer |

**Recommandation : A**, avec l'état « en attente de la fin de la partie » visible dans la file. Si une partie
démarre pendant un rendu : le rendu en cours est abandonné et remis en tête de file. Un clip de 15 s se refait
vite, et le jeu passe d'abord. (déduit ; la durée de C.1 confirme ou non)

## 6. Rendu pendant une préparation 3D

| Option | Effet |
|---|---|
| A. Le clip attend la fin de la préparation de sa carte | un seul travail lourd à la fois sur le poste |
| B. En parallèle | impossible pour la même carte (elle n'est pas prête) ; pour une autre carte, deux travaux lourds ensemble |

**Recommandation : A**, étendue à toute préparation en cours, quelle que soit la carte. Ordre entre les
travaux de fond du bureau : régénération des rejeux, puis préparation 3D, puis clips. Le clip dépend des deux
premiers.

## 7. Serveur hébergé

Acquis par D-8 : aucun rendu et aucune section « Clips » sur le serveur hébergé. Il n'a ni carte graphique ni
fichiers du jeu. La détection y tourne quand même (D-4), sans rien afficher.

Reste la question du partage d'un clip vers le site.

| Option | Effet |
|---|---|
| A. Pas de partage | le clip reste sur le poste ; rien à construire |
| B. Envoi manuel d'un clip vers le site | demande un stockage et un débit côté serveur, des droits d'accès, une modération |
| C. « Ouvrir le dossier » depuis la section « Clips » | le user partage le MP4 par ses propres moyens |

**Recommandation : A et C.** Le clip est un MP4 ordinaire (H.264 et AAC, D-5), lisible partout. « Ouvrir le
dossier » est déjà prévu en C.4. B sort du périmètre : à inscrire au backlog seulement si le user le demande.

## 8. Sens de « amis »

Trois listes de joueurs existent déjà.

| Liste | Où | Ce qu'elle contient |
|---|---|---|
| Profils suivis | `db_profiles.json` | les joueurs que LevelUp synchronise |
| Amis par joueur | `data/global/player_friends.json`, lue par `friendstore.FriendStore.Get` (`internal/platform/friendstore/friend_store.go:109`, vérifié) | les amis de chaque joueur, rangés sous son xuid, en gamertags |
| Groupes et escouades | `data/auth/groups.json` | des compositions nommées |

| Option | Effet |
|---|---|
| A. Amis par joueur | c'est déjà le sens de « avec amis » dans l'application ; une route de mise à jour de cette liste existe déjà (déduit du commentaire de `service/friends_orchestrator_service.go`) |
| B. Profils suivis | tous les joueurs synchronisés, amis ou non ; trop large sur un poste à plusieurs comptes |
| C. Groupes et escouades | plus fin, mais un joueur hors groupe ne pourrait pas être choisi |
| D. Une liste nouvelle, propre aux clips | une quatrième liste à tenir à jour |

**Recommandation : A.** Les joueurs sélectionnés sont le joueur actif, coché par défaut, plus les amis du
joueur actif que le user coche. Deux précisions.

1. Un ami n'a un clip que s'il est dans le film du match. Le film porte tous les joueurs, et le fichier des
   temps forts aussi (D-7) : aucun calcul de plus. (vérifié : chaque joueur du roster a ses pistes)
2. La liste d'amis est en gamertags, les temps forts sont rangés par xuid. La file de clips (C.3) fait le lien
   par le roster du film ou par la table des alias. (déduit ; à vérifier en C.3)

## Récapitulatif des recommandations

| Point | Recommandation |
|---|---|
| 1. Durée | bornes du détecteur, de 8 à 20 s ; arrêt 1,5 s après la mort du joueur |
| 2. Nombre | au plus 3 moments par match et par joueur sélectionné |
| 3. Disque | total affiché, avertissement à 10 Go réglable, pas de rendu sous 2 Go libres, aucune suppression |
| 4. Moment | à la demande ; rendu automatique réexaminé après C.1 |
| 5. Partie en cours | la file attend ; un rendu en cours est abandonné et remis en file |
| 6. Préparation 3D | la file attend ; ordre : rejeux, préparation 3D, clips |
| 7. Hébergé | ni rendu ni section ; pas de partage vers le site ; « ouvrir le dossier » |
| 8. Amis | la liste d'amis par joueur, limitée aux joueurs présents dans le film |

## Ce que C.1 doit rapporter pour trancher

- Temps de rendu d'un clip de 15 s, à 30 et à 60 images par seconde (points 1, 4 et 5).
- Taille réelle du fichier, contre les 23,6 Mo calculés (point 3).
- Mémoire et charge de la carte graphique pendant le rendu (points 5 et 6).
- Ce que montre la vue subjective après la mort du joueur (point 1).
