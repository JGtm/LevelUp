## Dernières nouveautés

**v8.4.1 — Plus de message d'erreur sur les pages de match d'une installation neuve**

- **Page du match** — sans dossier de captures, chaque page de match annonçait à tort qu'une partie du match n'avait pas pu être lue.

**v8.4 — Un rejeu 3D plus rapide, des rejeux plus justes et des matchs vraiment exclus**

- **Le rejeu 3D s'ouvre plus vite** — surtout la première fois qu'on ouvre une carte et sur les Grandes batailles. La scène reprend les derniers progrès de Hindsight, le projet de llampwall.
- **Plus d'objets manquants en 3D** — ouvrir plusieurs matchs à la suite en moins d'une minute pouvait laisser des armes et des morceaux de décor absents.
- **« Seul » et « Masquer » coupent aussi les sons** — dans les rejeux 2D et 3D, un joueur masqué ne se voit plus et ne s'entend plus, exports compris.
- **Des clips depuis la page du match** — cocher un temps fort ne fige plus la page.
- **Des parties de drapeau complètes** — presque toutes les prises, captures et retours du drapeau apparaissent maintenant dans le rejeu ; il en manquait plus d'un tiers.
- **Davantage de précision par arme sur les anciens matchs** — des matchs joués sous d'anciennes versions du jeu, jusque-là illisibles, donnent leurs tirs et leurs touches.
- **Un match exclu ne compte plus nulle part** — il quitte aussitôt toutes les statistiques, et revient quand tu le réintègres ; les notes se recalculent en arrière-plan.
- **Les nombres dans ta langue** — « 1,50 » en français, sur toutes les pages.

Un rejeu généré par une version précédente reste lisible ; il gagne les nouveautés ci-dessus une fois généré de nouveau.

**v8.3.6 — Des pages plus lisibles et des objectifs du coach qui s'affichent**

- **Les objectifs du coach apparaissent** — un objectif accepté se voit tout de suite dans les objectifs en cours ; ceux acceptés auparavant y reviennent à la synchronisation suivante. Le mode pilote ne propose plus de cible impossible.
- **Des textes entiers** — Précision, Tendances, Séries temporelles, Escouade à quatre, Médias et la page du match ne coupent plus leurs libellés sur une fenêtre étroite, et la comparaison de sessions tient dans la fenêtre.
- **Des graphiques plus justes** — les nombres des axes s'écrivent dans ta langue, les noms d'axe se lisent aussi en thème sombre, et un graphique qui compte ne montre plus de demi-graduation.
- **Des heures à l'heure de ton appareil** — les sessions et les matchs s'affichent partout à la même heure que dans l'historique.
- **Un record de précision juste sous Halo 5** — un match mal compté par le jeu ne donne plus un record au-dessus de 100 %.
- **Un seul ton** — l'application tutoie partout.

**v8.3.5 — Les couleurs des joueurs dans les objectifs d'escouade**

- **Une couleur par joueur** — dans « Orientation de l'escouade », le point de chaque membre prend la couleur du joueur sur le reste de la page, et la légende nomme chaque joueur.

**v8.3.4 — Tous les coéquipiers dans l'Escouade, des messages clairs et des mots plus simples**

- **Tous les coéquipiers dans l'Escouade** — un coéquipier que LevelUp ne synchronise pas encore apparaît maintenant dans chaque bloc, avec ses matchs avec l'escouade. Seuls sa note de performance et son rang attendent que tous ses matchs soient synchronisés ; un administrateur (l'utilisateur de l'application de bureau en est un) synchronise tous ses matchs en un clic, en choisissant jusqu'où remonte l'historique.
- **Des messages clairs** — la liste des éléments « non chargés » disparaît. Quand l'application est occupée, par exemple à recalculer les notes après l'ajout d'un ami, la page indique que les données se mettent à jour et réessaie seule ; une vraie panne s'affiche en une phrase.
- **Aucune note inventée** — un joueur sans note de performance n'en reçoit plus une devinée d'après son ratio frags/morts, et le score de l'escouade ne compte que les joueurs notés.
- **Les pages attendent au lieu de revenir vides** — pendant un recalcul des notes, une page attend la fin de l'écriture en cours, 10 secondes au plus.
- **« Synchronisé » au lieu de « suivi »** — tous les écrans disent qu'un joueur, un ami, un coéquipier ou un jeu est synchronisé : LevelUp tient ses matchs à jour.
- **Joueur par défaut de l'application de bureau** — le profil du compte connecté sur le poste.

**v8.3.3 — Entretien sous le capot**

- **Des fondations à jour** — le serveur, les pages web et l'application Windows passent à des versions récentes de leurs bibliothèques, dont une pour fermer une faille connue qui ne touchait pas l'application Windows. Rien ne change à l'écran.

**v8.3.2 — Les rejeux 2D des matchs les plus longs arrivent**

- **Plus de rejeu manquant sur les longs matchs** — sur le site hébergé, le rejeu 2D des matchs les plus longs était trop lourd pour être reçu, et le match restait sans rejeu. Il arrive maintenant compressé. Les matchs déjà refusés devraient retrouver leur rejeu au fil des prochaines synchronisations, tant que leur film est disponible.
- **Mises à jour de sécurité** — les outils qui construisent les pages web passent à des versions sans faille connue. Rien ne change à l'écran.

**v8.3.1 — Le rejeu en 3D, les temps forts et leurs clips, une nouvelle page de rejeu et une Ascension refaite**

Première version publiée de la série 8.3 : aucune 8.3.0 n'est sortie.

- **Le rejeu en 3D** — dans l'application Windows, un match se regarde aussi en 3D, avec la carte, les armures et les armes du jeu installé sur le poste : vue à la première personne, à la troisième personne, libre ou de dessus, image en 16:9 dans les trois cadres, mini-carte carrée et fil des éliminations de LevelUp. La 3D d'une carte se prépare la première fois qu'on l'ouvre ; les matchs des 30 derniers jours joués sur une carte déjà prête se préparent ensuite d'eux-mêmes (réglage dans Réglages > Jeux > Rejeu 3D). Quitter la page du rejeu libère toute la mémoire de la 3D
- **Un fond « Satellite » pour la carte 2D** — la vue de dessus de la carte, dessinée par la scène 3D et calée sur le plan. Il est publié avec l'application pour les cartes couvertes, et remplace « Rendu » dans le choix des fonds quand il existe. Il se choisit dans le rejeu 2D, dans « Occupation du terrain » et dans la Tactique ; sur le bureau, une carte ouverte en 3D peut aussi fabriquer le sien
- **Les temps forts** — chaque rejeu repère ses moments marquants (séries d'éliminations, tirs lointains, gestes d'adresse et d'objectif, fins de match serrées, dernières secondes) pour le joueur et ses amis. Ils se lisent dans un nouvel onglet « Temps forts » de Médias, au format d'Explorer, et dans une section repliée de la page du match, avec à chaque fois le score, l'écart, la dominance, les joueurs en vie, le temps restant, F, D, A, FDA et la série à l'instant du moment ; un clic ouvre le rejeu au bon instant, le bon joueur suivi. L'idée de noter, regrouper et borner les meilleurs moments d'un match vient de csstat, un projet de statistiques CS2 ; aucun code n'en est repris
- **Des clips des temps forts** — dans l'application Windows, cocher des moments puis « Générer les clips » rend chaque moment en vidéo 1080p de 8 à 20 s, avec le son et l'affichage du jeu (radar, fil, chrono, munitions). Les clips rejoignent la Galerie, datés de leur match ; la file se suit dans Administration > Tâches, qui s'ouvre désormais sur le bureau
- **Ascension, refaite** — quatre onglets : Profil, Progresser, Parcours et Tactique. Le Profil te situe parmi les joueurs humains de tes propres matchs dans six dimensions (tir, survie, duels, jeu d'équipe, objectif, ressources), sur 30 jours, 90 jours, la saison ou 12 mois, en tout, en classé ou hors classé. Il montre tes points forts, la distance des frags de chaque arme et l'écart au palier suivant
- **Ce qu'il faut travailler d'abord** — le Profil désigne la part de ta note qui la ferait le plus monter, avec les mesures qui la nourrissent. Les formules de la note ne changent pas
- **Un coach aux cibles atteignables** — une suggestion n'est faite que si tu as atteint sa cible 3 à 12 fois sur tes 20 derniers matchs, et une suggestion écartée ne revient pas avant 14 jours
- **Des objectifs d'escouade** — un objectif est réussi quand tous les inscrits atteignent sa cible ; chacun est crédité une seule fois, et l'avancement se met à jour après la synchronisation de chaque membre
- **Le bonus de série est vraiment versé** — une série en cours ajoute son bonus aux points de prestige d'un objectif, d'un arc ou d'un objectif d'escouade
- **Un onglet Parcours** — ta note sur 12 mois, le prestige, les records, les séries, les objectifs terminés et les prochains jalons, dans un seul journal
- **Trois notifications au plus par synchronisation** — les plus importantes d'abord ; le reste se range sous une ligne « autres nouveautés » qui ouvre le Parcours. Les notifications d'après-match arrivent aussi avec la synchronisation automatique
- **La précision par arme, sur six pages** — un même bloc Précision (tête, corps, manqué) sur la page du match, Sessions et leur comparaison, Escouade, Séries temporelles, Synthèse et Tendances, avec les armes rangées par rôle. Halo 5 a le même bloc, sans la tête
- **Où vont tes tirs** — sur Halo Infinite, une silhouette montre les zones du corps touchées : tête, torse, bassin, bras et jambes. Un match dont le rejeu date d'avant cette version montre ses zones une fois son rejeu généré de nouveau
- **MVP et LVP dans le temps** — les Séries temporelles les montrent par session sur tout ton historique, puis par semaine ou par mois quand il y en a beaucoup
- **Un nouvel en-tête de match** — l'en-tête de la page du match se pose sur la grande image de la carte, sous un voile sombre, et garde toutes ses informations ; au défilement, il se replie en une barre d'une ligne, les onglets collés juste dessous. Les onglets des réglages, des séries temporelles, de l'aide, de l'administration et de l'Escouade restent aussi visibles, et l'image de la carte sert de fond à sa cellule dans le tableau de l'Explorateur et dans l'historique de l'Escouade
- **Des pages qui occupent l'écran** — sur un grand écran, les pages ne s'arrêtent plus à une largeur fixe : le rejeu et la Tactique d'abord, les tableaux défilent au lieu de retirer une colonne, et les images de fond ne sont jamais étirées. Pareil sur le site et dans l'application Windows
- **Un premier lancement qui t'installe** — la langue se choisit dès le premier écran ; la profondeur de l'historique (et, dans l'application Windows, le dossier des films) se choisit avant la première synchronisation ; un nouvel écran « Personnalisation » propose thème, palette et couleurs des équipes pendant que les premiers matchs arrivent, et, sur le site en ligne, le choix de partager ta connexion
- **Générer le rejeu d'un match qui n'en a pas** — dans l'application de bureau, un match sans rejeu propose un bouton « Générer le rejeu », sur la page du rejeu et dans l'en-tête de la page du match. Le film est téléchargé puis analysé sur le poste, un film à la fois ; la page montre la place dans la file et l'avancement. Quand le film n'est plus disponible, la page le dit et ne propose plus le bouton
- **Échap et clic dehors, partout pareil** — une douzaine d'écrans et de menus (médias, tiroirs, personnalisation du Spartan, passe de combat, campagne, menus d'en-tête, recherche de pseudo, notifications) se ferment de la même façon : Échap ferme une couche à la fois, un clic en dehors ferme l'écran. Les boîtes de dialogue, les infobulles, le bouton d'aide, le sélecteur de joueur et les filtres s'y joignent, et les menus d'expérience et de vue sont annoncés comme ouverts aux lecteurs d'écran
- **Escouade : un coéquipier aux chiffres incomplets ne fausse plus les taux** — un match où les frags, les morts ou les assistances d'un coéquipier sont inconnus ne compte plus pour zéro dans son taux par minute
- **Où l'adversaire réapparaît, selon la zone tenue** — une nouvelle lecture « Réapparitions adverses » dans Tactique : on choisit une zone que l'équipe tient et chaque zone se teinte selon la part des réapparitions adverses qui y tombent, avec l'écart à la répartition d'ensemble
- **Où un joueur mort a des chances de réapparaître** — sur la carte du rejeu, pendant le compte à rebours d’un joueur mort, les zones où il avait le plus de chances de revenir se teintent, les trois plus probables portent leur part, et un anneau autour de la croix se vide jusqu’à la réapparition ; puis le point réel se verrouille avec sa zone et son rang, et tout s’efface après environ 3 secondes. Les points de réapparition pesés se dessinent par-dessus la teinte (choix Zones et points / Zones / Points). Interrupteur dans le bouton « Vue », groupe « Vies » (« Probabilité de réapparition », allumée par défaut) ; elle suit Seul et Masquer
- **Des zones coupées au bord du plan** — les zones nommées, dans Tactique et sur la carte du rejeu, et la teinte de probabilité de réapparition s'arrêtent au bord du plan de la carte au lieu de déborder ; une carte sans vue plan garde ses zones entières
- **La vue plan par défaut** — les vignettes des cartes dans Tactique montrent la vue plan, et le rejeu s'ouvre sur le fond « Plan » ; le fond rendu reste à un clic dans le bouton « Vue »
- **Un rejeu plus léger à charger** — les plus gros rejeux arrivent environ quatre fois plus petits (8,5 Mo ramenés à 2,1 Mo pour le plus gros), la page du rejeu s'ouvre donc plus vite, surtout sur une connexion lente.
- **Touches et dégâts lus dans le film** — le film donne désormais chaque touche et les dégâts qu'elle a faits, au bouclier et au corps, ainsi que le compte à rebours avant le retour d'un drapeau lâché. Ils ne s'affichent que pour les joueurs dont le film est assez complet pour les compter de façon fiable
- **Chaque joueur à sa place** — la place de chaque joueur dans le film est lue dans les listes du jeu
- **Pourquoi une réapparition ne peut pas être estimée** — quand la probabilité de réapparition sur la carte du rejeu, ou la lecture « Réapparitions adverses » de Tactique, ne peut pas être calculée, elle dit désormais pourquoi (pas de modèle, carte inconnue, pas assez de matchs sur la carte, pas de zone, pas de réapparition) au lieu de rester vide
- **Les réapparitions ne s'appuient que sur le film** — un match dont le film n'a pas pu être lu n'a pas de lecture de réapparition, plutôt qu'une lecture devinée sur l'écart entre une mort et la vie suivante
- **Les anciens rejeux non compressés ne sont plus lus** — un rejeu rangé en simple fichier `.json` par une ancienne version vaut « manquant », sans rien supprimer sur votre disque. Seuls les 64 matchs les plus récents voient leur rejeu refait tout seul (quelques-uns à chaque synchronisation, tant que le film est disponible) ; pour un match plus ancien, la page du rejeu dit qu'il n'y a pas de rejeu 2D, et l'application ne propose aucun bouton pour le générer. L'étape de compression et la commande `levelup replay compress` disparaissent, ainsi que le réglage `LEVELUP_SYNC_RESOLVE_ASSETS` (les noms sont toujours résolus)
- **Escouade : un rythme plus juste** — les frags, morts et assistances par minute de l'Escouade ne comptent plus les matchs sans durée enregistrée, qui faisaient monter ces taux
- **Trois manières de regarder un rejeu** — des icônes à droite de la barre de lecture passent du Standard au Cinéma (touche T) puis au Plein cadre (touche F). Changer de cadre ne recharge ni la carte ni le fil. Le Cinéma prend toute la largeur de l'application ; le Plein cadre recouvre la fenêtre du navigateur, sans l'application autour, et Échap ramène en arrière. Le bouton « Plein écran » du navigateur reste un bouton à part, et la touche F ouvre désormais le Plein cadre au lieu du plein écran du navigateur. Chaque nouveau match s'ouvre en Standard
- **Un nouveau cadre Standard** — la page garde une largeur confortable, avec le score au centre de l'en-tête, la carte à gauche et une colonne à droite : les équipes en lignes (nom, barres de bouclier et de santé, arme, grenades, équipement, frags / morts / assistances), puis le fil. La ligne du joueur regardé se déplie et montre ses munitions, ses grenades et les charges de son équipement. La barre de lecture et le zoom restent à leur place
- **Des fiches au-dessus de la carte au Cinéma et au Plein cadre** — une rangée de fiches de part et d'autre du score court au-dessus de la carte, sur toute la fenêtre : bouclier et santé en deux barres, arme, grenades et équipement, le joueur regardé étant mis en valeur. Les cinq dernières éliminations se posent en bas à gauche de la carte (interrupteur « Fil des éliminations » du panneau « Vue »), et la barre de lecture tient sur une ligne, avec une frise compacte qui montre les éliminations et l'équipe en tête. Quand la fenêtre est trop étroite pour la rangée, les équipes passent dans la colonne de droite, comme en Standard
- **Les grands matchs restent lisibles** — à 12 joueurs par camp, les fiches deviennent compactes, deux joueurs par emplacement, avec le nom, le bouclier et la santé ; l'arme, les grenades, l'équipement et les frags sont à un clic, dans la fiche du joueur
- **Un fil plus net** — une ligne par élimination : instant, lieu, tueur, arme, victime, puis les médailles. Le lieu est désormais celui de la victime, et non plus celui du tueur. L'assistance et le porteur de drapeau apparaissent au survol d'une ligne. Les médailles viennent maintenant du rejeu lui-même ; un rejeu dont le document ne porte pas ses médailles n'en affiche plus, jusqu'à ce qu'il soit régénéré
- **Une fiche de joueur bien plus complète** — un clic sur un joueur ouvre sa fiche. En Standard, elle remplace la colonne de droite (un sélecteur change de joueur, « Équipes » revient en arrière) ; au Cinéma et au Plein cadre, elle s'ouvre en fenêtre sous la fiche cliquée, sans interrompre la lecture, et le pion du joueur est cerclé sur la carte. Elle montre l'état à l'instant regardé (bouclier, santé, armes, grenades, équipement), puis ce que le joueur a fait depuis le début du match : FDA, séries, tirs à la tête, éliminations parfaites, réapparitions, durée de vie, boucliers perdus, score et rang. Viennent ensuite les éliminations par arme, avec une barre aux couleurs des classes d'armes, les tirs et dégâts, les grenades lancées, les ramassages, l'équipement par famille (pris, utilisé, perdu), les médailles, les totaux du match et les gestes (temps de sprint, sauts). Les valeurs marquées « estimation » sont estimées à partir du film, pas des totaux officiels, et une valeur que le rejeu ne permet pas d'établir est omise plutôt qu'affichée à zéro
- **Un menu caméra dans la barre de lecture** — au Cinéma et au Plein cadre, le menu « Caméra » suit un joueur (ou « Aucun ») et choisit le point de vue. « Suivre » ne s'éteint plus quand on ferme la fiche du joueur
- **La carte se tourne toute seule** — quand aucune orientation n'est retenue pour une carte, elle se tourne d'un quart de tour de son propre chef lorsque cela lui donne plus de place à l'écran. « Auto » rejoint les choix d'« Orientation » du panneau « Vue », et un bouton « Plan tourné » dans la barre de lecture remet la carte droite. Un choix déjà retenu est gardé. Tactique et Occupation du terrain tournent la carte toutes seules de la même façon, sur leur propre zone
- **Les équipements lâchés en mourant comptés correctement** — sur la page du match, la grille « Usage d'équipements, par joueur » sous-comptait les équipements que les joueurs lâchaient en mourant : ils sont désormais attribués au joueur qui vient de mourir, si bien que les parts « Lâché » de la grille montent et que les parts « Gardé sans servir » baissent d'autant
- **Un fond Relief pour les cartes** — un troisième fond, à côté de « Plan » et de « Rendu », montre le terrain vu de dessus : plus clair quand il est plus haut, ombré, découpé à la zone jouable, avec des traits du relief en option (ruptures de hauteur, courbes de niveau). D'après OpenSpartan Cartographer, de Den (licence MIT).
- **Un étage à la fois** — dans le rejeu, la Tactique et l'Occupation du terrain, on choisit un étage (ou « Tout », ou une hauteur) et les autres s'estompent ; dans le rejeu, « Suivre le joueur ouvert » déplace la coupe avec lui.
- **Des marqueurs lisibles sur tous les fonds** — chaque marqueur reçoit une bande sombre bordée d'un filet clair, pour se détacher du Plan, du Rendu et du Relief, dans les quatre palettes de couleurs.
- **Live Fire, complète** — son fond est refait d'après le maillage de navigation du jeu : elle gagne son plan des murs, son Relief et les zones praticables qui lui manquaient.
- **Rechargements et temps de déplacement dans la fiche du joueur** — la section « Gestes » gagne « Déplacement, temps cumulé » et « Rechargements », affichés seulement quand le film les a lus, avec la mention « estimation » ou « minimum » quand il n'a pas tout montré
- **Tir à la tête et frag parfait dans le fil** — une ligne d'élimination montre une icône de tir à la tête et une icône de frag parfait, tirées des compteurs du jeu
- **Huit événements d'objectif de plus dans le fil** — éliminations d'un joueur qui rend le drapeau, en rendant ou en portant le drapeau, d'un défenseur ou d'un attaquant de base, du VIP adverse, aides contre le VIP et éliminations en étant VIP ; le filtre du fil les couvre et l'infobulle d'une ligne les énumère
- **Anneaux d'objectif seulement pour les actions d'objectif** — sur la carte, un anneau s'ouvre pour une capture, une sécurisation, une prise, un retour, un vol ou une détonation ; une élimination liée à l'objectif n'en ouvre plus
- **Tourelles rattachées à leur véhicule, plus de tirs lus** — une tourelle montée est rattachée à son véhicule, et les tirs sont lus en plus grand nombre
- **Des scores plus justes** — quand le film montre plus de points qu'on ne sait en expliquer, la fiche n'affiche ni score ni rang à l'instant ; les scores sont justes en Grande bataille sur une ancienne version du jeu, et un faux porteur de drapeau en Grande bataille est corrigé
- **Coup d'envoi lu à l'horloge du jeu** — le début d'un match tombe 0,3 à 0,9 s plus tôt qu'avant, et le temps de jeu suit
- **Rejeux générés deux à trois fois plus vite** — le décodeur de film passe à la v1.6.1 : lire un film prend deux fois moins de temps sur un fil et environ trois fois moins sur quatre (13 films de référence en 71,6 s avant, 35,8 s sur un fil et 27,8 s sur quatre). L'application de bureau et le poste de développement emploient quatre fils, un serveur hébergé un seul. Les rejeux portent désormais davantage de ce que le film contient (répliques, gestes, santé et bouclier par vie, arme en main, munitions, projectiles collés, socles d'équipement, pénalité de suicide ou de trahison dans la courbe du score personnel) ; les répliques et les gestes s'affichent (voir plus bas), le reste ne s'affiche pas encore. Un rejeu pèse environ 45 % de plus, donc tous les rejeux se régénèrent une fois.
- **Mise à jour, pour l'exploitant** — au premier démarrage de la version, deux étapes de schéma passent (les temps forts écrits deux fois sont retirés, la vue des médailles du bouclier est reconstruite), le coup d'envoi de tous les matchs est rattrapé, puis les notes de tous les joueurs sont recalculées ; les rejeux se régénèrent avec le décodeur v1.12.2 (schéma 157) avant ce premier démarrage. Ensuite, serveur arrêté, `levelup backfill-usage-summary` est relancé, puis le recalcul des citations (`levelup backfill --gamertag <joueur> --citations-recompute-all`), `levelup backfill-lead-share --force --match <identifiants>` pour les matchs dont la durée au registre est fausse, et `levelup backfill-killsource`, qui recalcule la part de vies « hors radar » et demande les films à l'archive. Avant de déployer, vérifier le réglage « archiver les films » du site hébergé (voir « Le site hébergé n'archive plus les films par défaut »)
- **Précision par arme calculée sur le film retirée** — l'ancien calcul, jamais affiché à l'écran, disparaît
- **Un joueur qui quitte n'est plus donné mort** — dans le rejeu, un joueur qui quitte la partie n'a plus de ligne « mort » dans le fil ; sa fiche et sa tuile disent « a quitté la partie » de son départ jusqu'à la fin du match. Un joueur mort puis parti garde sa ligne « mort »
- **Des pictogrammes de ramassage** — une ligne de ramassage du fil montre une flèche qui monte du sol pour une arme, la même avec une étoile pour une arme spéciale, une caisse pour un équipement, et une caisse avec une étoile pour un équipement qui change la partie (surbouclier, camouflage)
- **« Seul » et « Suivre » ne se contredisent plus** — choisir « Seul » sur un joueur arrête le suivi d'un autre, et suivre un autre joueur lève « Seul ». Le point de vue repart de zéro à chaque match, et quitter le Plein cadre quitte aussi le plein écran du navigateur
- **Une rangée de fiches qui ne clignote plus** — près de la largeur de fenêtre où la rangée cesse de tenir, elle ne bascule plus d'une disposition à l'autre, et l'orientation Auto ne dépend plus du match précédent ni ne change pendant un export vidéo
- **Une barre de lecture fine au Plein cadre** — la barre se pose sur le bas de la carte, fine et translucide pendant la lecture, et reprend sa taille à la pause, au survol, au clavier et juste après une touche. Quand la fenêtre est trop étroite, la barre passe sur deux lignes au lieu d'écraser la frise
- **Des corrections du rejeu** — boutons de lecture carrés, capture et export sans leur cartouche, fenêtre de fiche sous le haut de la carte, Standard présenté en un seul bloc, marges plus serrées au Plein cadre, lignes du fil du joueur suivi légèrement teintées, barre du Cinéma sous la carte, et Suivre / Seul / Masquer en un seul segment
- **Les tirs à la tête lus sur le compteur du jeu** — la ligne « Tirs à la tête » de la fiche montre le compteur du jeu lui-même, sans « sur N mesurées » ; la ligne est omise quand le film ne le donne pas
- **Une fiche de joueur plus juste** — une vie finie avant le coup d'envoi ne compte plus comme une réapparition, « Tirs et dégâts » montre une ligne par arme, le nom de repli d'une grenade est traduit, et l'infobulle de la tuile et la fiche affichent le même score
- **Un seul coup d'envoi par match** — chaque match a un coup d'envoi unique, le même sur toutes les pages : temps de jeu, taux par minute, Dominance et rejeu s'accordent. Le premier démarrage de cette version remet à jour les matchs déjà rangés et recalcule les notes : certains temps de jeu et certaines notes peuvent donc bouger légèrement (médiane de 8 secondes)
- **Les téléchargements de fond respectent la mise en commun des jetons** — le catalogue et les films téléchargés en arrière-plan n'emploient que la connexion des joueurs qui ont accepté la mise en commun ; sans aucun, rien n'est téléchargé
- **Un rejeu à la demande plus fiable** — le bouton « Générer le rejeu » n'est plus proposé quand il échouerait (connexion à renouveler), une demande interrompue par un redémarrage est revérifiée, et un match qui vient de finir, dont le film n'est pas encore publié, dit « film pas encore disponible » au lieu de « film absent »
- **Escouade : un trou plutôt qu'un zéro** — un coéquipier dont aucun chiffre n'est connu laisse un trou dans le graphe par minute au lieu d'un zéro
- **Les répliques des Spartans** — dans le rejeu, une bulle de texte apparaît sur le Spartan qui parle, avec une icône de voix ; les répliques entrent aussi dans le fil (un filtre « Répliques ») et la voix se joue quand le son du rejeu est activé. Seules les répliques parlées s'affichent, pas les cris, rangées en cinq familles (ennemi repéré, boucliers, équipier tombé, félicitations, autres) et filtrables par fréquence (toutes, sans les plus fréquentes, rares seulement). Le texte suit la langue de l'interface : français en français, anglais partout ailleurs. Les voix sont françaises pour l'instant : les répliques anglaises s'affichent sans voix, et les voix anglaises restent à venir. Seuls les matchs joués sur des versions récentes du jeu portent ces répliques
- **Un panneau « Vue » refait** — cinq rubriques (Joueurs, Carte, Objets, Fil, Son). Les préréglages (Complet, Combat, Déplacements, Objectif) sont des points de départ, pas des modes fermés : on change un réglage et le préréglage affiche « modifié », « Revenir à… » le rétablit, et « Enregistrer comme ma vue » garde vos réglages sous un nom (trois vues au plus). On choisit quelle vue s'ouvre avec chaque rejeu, ou l'on rattache une vue à un type de partie (à drapeau, à crâne, à VIP, à bombe, à zones, ou sans objectif). Jusqu'à cinq réglages s'épinglent dans une rangée d'accès rapide. Un préréglage ne change jamais ce que montrent la Tactique et l'Occupation du terrain, et les préférences déjà enregistrées sont reprises. Sur la fiche d'un joueur, « Prendre le point de vue » regarde depuis ce joueur ; le menu dit désormais « Caméra : suivre » et « Point de vue »
- **Des distances en vrais mètres** — une unité du jeu vaut 3,048 m, et les distances lues dans le film étaient affichées comme si elles étaient en mètres. La portée des armes, les distances et records d'élimination, les rôles de portée, la Tactique et la flèche hors cadre du rejeu affichent maintenant de vrais mètres : toute distance est environ trois fois plus grande qu'avant. Dans la Tactique, la portée du radar est maintenant comparée dans la même unité que les distances : le rayon appliqué était d'environ 55 m et il est maintenant d'environ 18 m, donc davantage de morts comptent comme « isolées » et les chiffres « dans le radar » changent
- **Emprise : la part de vies hors radar corrigée** — elle était sous-estimée. Elle est recalculée à la prochaine passe sur les matchs, qui demande leurs films ; d'ici là, et pour un match sans film, l'ancienne valeur reste affichée
- **Les collines dans l'ordre, en Roi de la colline** — une pastille sur la carte du rejeu écrit les collines jouées jusque-là (Collines A › B › C), et la prochaine quand la suite a montré un cycle complet
- **Plus de gestes dans la fiche du joueur** — coups de mêlée, lancers amorcés, accroupissements et sauts rejoignent le groupe « Gestes », en minimum quand le film ne montre pas tout
- **Les bots comptent comme antagonistes** — dans le rejeu, la némésis et le souffre-douleur peuvent être un bot : ses éliminations et ses actions de score sont maintenant lues dans le film
- **Éliminations liées à l'objectif, sur la page du match** — la section Objectifs gagne des colonnes : porteurs et rapatrieurs du drapeau éliminés, éliminations en attaque et en défense sur les zones, porteurs du crâne éliminés, aides sur le VIP
- **Un tableau « Impact des coéquipiers » plus net** — le bloc par session n'apparaît plus quand l'équipe alliée du joueur n'a pas pu être lue, et chaque colonne de match garde une largeur minimale, le tableau défilant au lieu de les écraser
- **Un ordre stable pour les rencontres** — dans l'onglet d'équipe de la page du match, les matchs en commun ne sont plus réordonnés d'une visite à l'autre
- **Des temps forts qui ne sont plus écrits deux fois** — les éliminations, morts et médailles écrites deux fois sur 172 matchs sont retirées au premier démarrage, et la citation « Annexion forcée » compte une capture de zone une fois par joueur et par instant (en Bases seulement)
- **« Film absent » n'est plus faux** — les matchs marqués « film absent » alors que leur film est archivé (34 sur le poste de développement) sont repris
- **Le bon coup d'envoi et la Mainmise sur les matchs à durée de registre fausse** — un match rangé à 21 s pour 7 minutes jouées refusait son vrai coup d'envoi ; la fenêtre suit maintenant le plus long temps de jeu, et la Mainmise est mesurée sur la même fenêtre. Le temps de jeu d'environ 35 matchs (quelque 550 joueurs) qu'un calcul antérieur avait déjà raccourci n'est PAS réparé par cette version : ces matchs demandent une nouvelle lecture de leurs statistiques
- **Médailles du bouclier, trois corrections** — deux éliminations au même instant ne s'inversent plus dans le fil, un match dont le fil ou les équipes n'ont pas été lus ne reçoit plus la révision des Vengeurs et du bouclier, et une médaille Vengeur héritée ne revient plus sur un match où aucune n'a été trouvée
- **Un serveur qui démarre plus vite** — il n'attend plus la résolution des comptes Xbox pour ouvrir : ils se résolvent en tâche de fond et rejoignent le pool de connexions au fur et à mesure
- **Le site hébergé n'archive plus les films par défaut** — le calcul des frags suit maintenant le réglage « archiver les films », coupé par défaut sur le site hébergé ; l'application de bureau archive comme avant. Une valeur enregistrée dans les réglages gagne toujours
- **Des alertes plus discrètes** — l'alerte « aucun match n'est arrivé depuis un moment » sonne une fois à son seuil puis tous les 48 cycles, et plus quand un match est arrivé par une autre voie ; l'avertissement qu'aucun compte n'a accepté la mise en commun des jetons part une fois par épisode
- **Administration : rejeux par version de schéma** — la vue d'ensemble compte, par jeu, les rejeux rangés au schéma courant, à un schéma plus ancien, et illisibles

**v8.2.3 — Les nouveaux matchs arrivent même quand Halo limite les requêtes**

- **Les nouveaux matchs n'attendent plus l'historique ancien** — sur le site hébergé, une réponse « trop de requêtes » de Halo pendant la lecture d'un historique ancien bloquait la synchronisation automatique du joueur. Les nouveaux matchs arrivent désormais en premier, et l'historique ancien reprend au cycle suivant.

**v8.2.2 — Les anciennes parties reviennent avec la synchronisation automatique**

- **L'historique ancien est rattrapé** — la synchronisation automatique récupère aussi les parties plus anciennes, jusqu'à 200 par passe et une passe toutes les 10 minutes, jusqu'au premier match, pour Halo Infinite et Halo 5. Ensuite, seules les nouvelles parties sont récupérées. Les parties personnalisées ne sont pas synchronisées.
- **Synchroniser maintenant et voir où on en est** — Paramètres › Données & Médias porte un bouton « Synchroniser maintenant » et, par jeu, l'état de l'historique : complet ou en rattrapage, matchs enregistrés, plus ancien match, dernière et prochaine passe.
- **Plus de parties oubliées** — une partie jouée juste avant une partie déjà synchronisée par un coéquipier n'est plus sautée.
- **Application Windows : les films suivent** — les films des parties rattrapées sont traités au fil des passes (« Analyse en cours ») ; l'historique ne s'affiche complet qu'une fois leur traitement à jour.
- **Fermer l'application en pleine synchronisation ne bloque plus rien** — la reprise se fait au lancement suivant, sans perte ni doublon.

**v8.2.1 — Le film lu plus complètement : médailles, tableau des scores, présence et bots**

- **Toutes les médailles nommées** — les 157 médailles du jeu sont lues dans le film avec leur vrai nom. Le rejeu ne les affiche pas encore
- **Un tableau des scores juste pour tous les joueurs** — chaque ligne du tableau des scores de fin de match est rattachée au bon joueur, y compris sur les matchs à plusieurs manches, et les compteurs de tous les sièges sont lus (au-delà de huit joueurs). Le rejeu n'affiche pas encore ces compteurs
- **La présence exacte des joueurs** — qui était dans le match, et quand chacun est arrivé et parti, se lit dans les listes du jeu : un joueur arrivé en cours de match n'est plus montré avant son arrivée
- **La bonne place des arrivants, et les bots nommés** — quand des bots complètent un match, un joueur qui arrive prend la place qu'il avait vraiment, et les bots gardent leur nom
- **Une mort sans cause connue est maintenant marquée** — sur la carte du rejeu, le calque « Morts » pose désormais une croix partout où le film montre un joueur mourir, même s’il ne dit pas de quoi : le joueur lâche son corps, ou son compte à rebours de réapparition démarre. Une fin de manche, qui ferme toutes les vies sans mort, n’est toujours pas marquée. Un rejeu généré avant cette version garde ses croix telles qu’elles étaient.
- **Les réapparitions lues dans le film** — la vue Tactique reconnaît désormais une réapparition à ce que dit le film (le joueur lâche son corps, ou son compte à rebours de réapparition démarre), et non plus à l’écart entre deux vies. Un début de manche n’est plus compté comme une réapparition. Un rejeu généré avant cette version garde l’estimation par l’écart.
- **Un fond « Plan » transparent** — le fond « Plan » ne repose plus sur un rectangle blanc : autour du sol jouable et dans ses trous (rochers, piliers), la page se voit au travers, comme avec le fond rendu
- **Défis sans départ mesuré** — un défi dont la fenêtre de départ n’a aucun match mesuré affiche un tiret au lieu de « 0.00 », et les défis Halo 5 de l’axe Objectif ne sont plus remis à zéro quand les notes sont recalculées

**v8.2 — Un rejeu plus complet, des fonds de carte plus justes, la Mainmise, de nouveaux graphiques de match et des rejeux compressés**

**Le rejeu**
- **Un fil d'événements qui se filtre** — le titre du fil ouvre un menu : Tout, Éliminations, Objectifs, Armes et bonus, Véhicules, Médailles, Assistances. Les actions d'objectif apparaissent en bandeaux, les armes ramassées au sol entrent dans le fil, et un filtre sans aucune ligne dans le match le dit au lieu de rester vide. Ton choix est mémorisé
- **Un clic sur une élimination** — la lecture se met en pause à cet instant, et le tueur et la victime sont mis en valeur sur la carte, avec leur nom et l'arme
- **La zone de l'élimination** — chaque élimination du fil indique la zone de la carte où se tenait le tueur, quand la carte en nomme une
- **Un bouton « Vue »** — dans le coin de la carte, quatre préréglages de calques (Complet, Combat, Déplacements, Objectif) et un panneau qui regroupe les effets, la chaleur, la couleur des points et le son. Le bouton Réglages de la barre de lecture disparaît
- **La fiche d'un joueur dans un panneau** — un clic sur une fiche remplace le fil par ses totaux de fin de match (précision, dégâts, détail du score, objectif, armes), avec Suivre, Seul et Masquer. Échap referme le panneau
- **Seul et Masquer sur toute la carte** — « Seul » et « Masquer » de la fiche d'un joueur s'appliquent désormais à tout ce qui lui appartient sur la carte du rejeu (effets de mort, objets posés, armes lâchées, véhicules, objectifs portés, chaleur). Une élimination appartient au tueur comme à la victime, sauf la croix de mort, qui suit la victime seule. Le décor reste affiché, tout comme ce dont le propriétaire est inconnu. Rien à régénérer
- **Le film mieux lu** — les positions sont lues aux bonnes largeurs sur les cartes à plusieurs régions, le type des objets et les capacités du Spartan sont reconnus avec plus de rigueur : un rejeu régénéré gagne en précision
- **Tourelles fixes, bots et lieux de mort** — une tourelle fixe est reconnue comme telle, des pistes parasites ne s'affichent plus, les bots d'un film sans fil d'éliminations gardent leur nom, et des éliminations qui n'avaient aucun lieu en retrouvent un
- **Des icônes du jeu pour les grenades et les capacités** — les vignettes du rejeu viennent des planches d'interface du jeu, au trait pour les grenades
- **Les véhicules détruits** — le fil et son filtre « Véhicules » listent chaque destruction de véhicule (« Ghost détruit », ou « a détruit : Ghost » quand le destructeur est connu), avec entre parenthèses le joueur à bord, ou leur nombre quand ils sont plusieurs. Les joueurs morts avec leur véhicule sont lus dans le film ; un joueur éjecté puis tué, ou tué juste avant le véhicule, n'est pas compté. Les destructions apparaissent dans un rejeu régénéré
- **Des postures et des armes au sol lues plus justement** — un sprint ou une escalade ne reste plus ouvert après la mort du joueur, et une arme au sol est plus souvent reliée à celui qui la ramasse
- **Des fonds de carte tenus par le maillage de navigation** — les fonds sont coupés au contour de la zone réellement jouable, cartes natives comme cartes Forge : le décor hors d'atteinte, le sol du canevas Forge et l'eau hors de la carte disparaissent. Le sol de référence vient du maillage du jeu, et un nouveau calque « Plan des murs » trace les murs en vecteurs entre le fond et les zones (interrupteur dans le panneau « Vue », allumé par défaut, présent pour 111 fonds sur 114). Live Fire n'a pas de maillage : son fond reste celui d'avant
- **Un fond « Plan »** — dans le panneau « Vue », « Fond : Rendu / Plan » remplace la carte rendue par un plan net du sol praticable, teinté selon la hauteur (sombre et froid en bas, clair et chaud en haut, lisible par les daltoniens), avec une ombre à chaque marche et des arêtes en pointillé là où un niveau supérieur en recouvre un autre. Le choix vaut pour le rejeu, la Tactique et « Occupation du terrain »
- **Une carte qu'on tourne** — un réglage « Orientation » du panneau « Vue » fait tourner la carte par quarts de tour, dans le sens horaire, et le retient pour chaque carte. La Tactique et « Occupation du terrain » lisent la même orientation et le même plan des murs
- **Rejeux à 30 images par seconde** — les mouvements sont plus fluides, position, visée et bouclier compris. Un rejeu généré à 10 images par seconde est reconnu comme « à refaire » (« cadence périmée ») : dans l'application Windows, un bandeau propose de le régénérer, et rien n'est lancé seul
- **Les destructions de véhicule, complétées** — la ligne « a détruit » du fil porte le pictogramme de l'arme qui a détruit le véhicule, et la parenthèse dit « (N tués avec le véhicule) » quand des joueurs sont morts avec lui
- **Apparitions, morts et tueurs sur la carte** — trois nouveaux calques, réunis sous « Vies » dans le panneau « Vue » : où chaque vie a commencé (une goutte creuse pointée dans le sens du regard), où chaque joueur est mort (une croix) et où se tenait le tueur (un triangle creux relié à la victime). Pour tous, votre équipe ou le joueur suivi, sur toute la partie ou jusqu'à l'instant lu, les marques anciennes plus pâles. « Combat » allume les morts et les tueurs, « Déplacements » les apparitions. Rien à régénérer. Les morts sans tueur ne sont marquées que lorsque le film en établit la cause : une mort sans cause connue n’est pas marquée, car à la fin d’une manche le film ferme toutes les vies sans mort et rien ne permet de les distinguer.
- **Ce qui a été pris, d'un coup d'œil** — dans le fil du rejeu, une prise d'arme ou de bonus porte un pictogramme selon ce qui est pris : une arme de râtelier, une arme spéciale (marquée d'une étoile) ou un équipement (un bouclier), comme les couleurs des socles sur la carte.
- **Le jeu d'objectif, dans le fil du rejeu** — un frag sur le porteur du drapeau est marqué « Porteur » au lieu de faire une seconde ligne, et une capture nomme les joueurs qui y ont aidé. Le fil dit aussi la fin de chaque manche avec son score, qui prend et perd le crâne en Oddball, et quand la colline change d'équipe en Roi de la colline. Le tout sous le filtre Objectifs.
- **Fiches de joueur plus nettes** — le petit texte « sél. ? », coupé sur la fiche quand le joueur porte deux sortes de grenades sans que le film dise laquelle il a en main, disparaît ; l'information passe dans l'infobulle de la case des grenades (« Grenade en main : inconnue »).
- **La direction des tirs** — la direction de chaque tir suit la visée réelle du tireur ; elle était fausse sur la plupart des tirs
- **Véhicules et visée à bord mieux lus** — les trajectoires de véhicule sont plus denses, et la visée à bord n'a plus de lectures aberrantes
- **Une régénération plus rapide** — la régénération des rejeux est plus rapide sur les gros matchs (environ 15 à 25 % de moins), sans changement de ce qui s'affiche

**La Tactique**
- **Réapparitions : « Départ » ou « Toutes les vies »** — une nouvelle bascule à côté du filtre de réapparition. « Départ » (par défaut) est ce que la Tactique a toujours montré : l'endroit où le match commence. « Toutes les vies » compte chaque apparition, au début et après chaque mort, et regroupe ces endroits en points de réapparition. Avec l'un de ces points choisi, la lecture « Trajets après réapparition » ne montre que la sortie des vies parties de là ; la liste d'une zone cliquée suit aussi le point de réapparition choisi en Départ

**La vue du match et la Mainmise**
- **Deux graphiques dans l'onglet Chronologie** — « Écart de score » et « Supériorité numérique » (joueurs en vie, bots compris), en aires autour de zéro et aux couleurs des équipes. Avec plus de deux équipes, la comparaison se fait contre la meilleure équipe adverse ; sans rejeu, la carte le dit
- **Mainmise** — la part de la durée du match passée seul en tête du score, avec le nombre de retournements. Sur la vue du match, dans Sessions, Séries temporelles (par match, par mois, par carte) et Escouade, pour Halo Infinite. Un tiret remplace le chiffre quand il ne peut pas être calculé, par exemple dans un mode où le score avance trop rarement (drapeau, colline, bombe)

**Des rejeux compressés**
- **Cinq fois moins de place** — les rejeux sont rangés compressés, contenu identique : sur un parc local, 3,6 Go deviennent 0,75 Go. Les anciens rejeux restent lisibles sans rien faire
- **Compression depuis l'application Windows** — la mise à jour des rejeux lancée depuis l'application les écrit compressés, et propose aussi de compresser ceux qui ne peuvent plus être refaits

**Notes et statistiques**
- **Les stats par minute dans Tendances** — un groupe « Rythme » dans la matrice (frags, morts, assistances, dégâts infligés et subis par minute, sur le temps réellement joué, pour comparer à égalité une longue Grande Bataille et une arène courte) et deux graphiques par minute dans l'Évolution, en vue solo
- **Les dégâts par minute dans Sessions, Séries temporelles et Escouade** — les dégâts infligés et subis par minute rejoignent le graphique par minute des Sessions (axe de droite, y compris dans la comparaison côte à côte, sur une échelle commune), celui des Séries temporelles (deux courbes sur l'axe de droite) et celui de l'Escouade (deux catégories de plus sur l'axe de droite) ; un match dont les dégâts sont inconnus laisse un trou, jamais un zéro
- **Les notes sont recalculées seules au premier démarrage** — rien à faire. Les notes de performance (0 à 100) des modes à objectif sont celles qui bougent le plus : mesuré sur 684 matchs à objectif (Drapeau, Bases, Colline, Oddball, VIP) des joueurs suivis, l'écart médian est de +0,6 point, neuf matchs sur dix bougent de moins de 12 points et 32 % changent de palier (35 / 50 / 65 / 80) — Drapeau 36 %, Bases 32 %, Colline 23 %. Les notes de performance des autres modes ne bougent pas. Les notes LUSR sont recalculées aussi : un match que le calcul ne parvenait pas à résoudre reçoit enfin une note, et comme chaque note dépend des précédentes, la plupart de celles de ton historique bougent. Les chiffres de Rendement et de Résistance (la vie d'un Spartan est maintenant comptée à 229 points au lieu de 225, la valeur mesurée sur 1 614 rejeux) se décalent d'environ 2 %
- **Une nouvelle note de performance sur les modes à objectif** — en Drapeau, Bases, Colline, Oddball et les autres modes à objectif, la note pèse maintenant ta part de l'objectif de ton équipe (captures, zones, crâne) et de son soutien (retours, sécurisations, porteurs et retourneurs abattus), comparée à tes propres habitudes dans le même mode, d'autant plus que tu en fais beaucoup. Celui qui porte l'objectif avec peu de frags n'est plus pénalisé pour cela ; celui qui ne fait que se battre, sans rien pour l'objectif, peut perdre quelques points. Les notes des autres modes gardent leur calcul
- **L'axe Objectif des radars et des profils, aligné** — sur la vue Match, l'axe Objectif du radar se lit dans ce match seul : ta part de l'objectif de ton équipe, prise et soutien compris (escorter, retourner, abattre les porteurs), de 0 à 100 (50 pour une part équitable), sans comparaison à ton historique. Les profils de participation (Ascension, Sessions, Escouade) comptent le soutien de la même façon et font la moyenne de cette note sur les matchs, et les défis de campagne sur l'axe Objectif peuvent maintenant progresser. Un match que tu n'as pas terminé n'entre pas dans la moyenne, et sur le radar de l'Escouade l'axe n'apparaît que si chaque joueur sélectionné a une note mesurée (sinon il est masqué pour tous, jamais affiché à 0). Les défis de campagne déjà commencés sur l'axe Objectif repartent d'un point de départ mesuré comme le suivi.
- **FDA nette dans Solo contre Escouade et dans les alertes de comportement** — la FDA se lit en frags plus un tiers des assistances moins les morts, par match, et non plus en quotient ; la formule de l'Aide est corrigée dans chaque langue, et l'alerte de série de défaites se juge sur une chute de FDA en points
- **Les alertes de comportement dans ta langue** — onze phrases composées en français par le serveur passent par le catalogue de langues
- **Probabilité de victoire retirée** — statistique abandonnée, retirée des tableaux Synergies et Progression et du détail d'un match

**L'Escouade**
- **Groupé ou isolé, en carte de chaleur** — chaque vie tombe dans une case (distance au coéquipier le plus proche × frags dans la vie), avec les quatre quarts, la portée du radar et un point par joueur ; la section s'appelle désormais « Groupé ou isolé »
- **Les rôles de portée en ruban** — une ligne par joueur, une colonne par match, couleur du rôle (Ligne de front, Polyvalent, Tireur d'élite), lu sur les cinq derniers matchs : une colonne se lit comme la composition de l'escouade sur ce match. Une case reste vide pour les quatre premiers matchs d'un joueur (la fenêtre de cinq matchs n'est pas encore pleine) et pour un match où trop peu de frags comptent ; le survol dit laquelle des deux
- **Le rang en bandeaux** — un bandeau par joueur à la même échelle, la courbe à la seule couleur du joueur, un triangle plein quand le rang tient ou monte, creux quand il baisse (un rond quand la variation n'est pas disponible), et le rang de fin de session avec son gain à gauche. Un rang ne se compare qu'à l'intérieur de sa chaîne : quand la session en mélange plusieurs (CSR classé, une chaîne LUSR par groupe de playlists), une rangée de boutons au-dessus du graphe en choisit une, avec son nombre de matchs, la plus jouée par défaut ; le gain et l'échelle sont calculés sur cette chaîne seule. Des rangs proches ne se recouvrent plus
- **L'appui en flux** — « Assistant : prépare le frag → Finisseur : conclut le frag », sur l'Escouade et sur la vue du match, avec des phrases qui nomment toujours l'assistant en premier

**L'interface et l'application Windows**
- **Les records de précision se posent de nouveau** — la précision d'un match était lue en pourcentage là où un rapport était attendu, et aucun nouveau record de précision ne pouvait se poser ; les records existants sont convertis au premier démarrage
- **Plus d'instantané de carrière perdu pendant le recalcul des notes** — l'enregistrement de la carrière attend la fin du recalcul au lieu d'abandonner
- **Un échec de connexion plus clair** — quand les services Halo ne répondent pas pendant une connexion par code, le message le dit et invite à réessayer plus tard, au lieu du message donné à un compte que Halo refuse
- **La connexion par le navigateur dit ce qui s'est passé** — sur le site comme dans l'application Windows, la connexion indique désormais quand les services Halo ne répondent pas (réessayer plus tard) et quand Halo refuse le compte choisi, au lieu d'un seul message « réessaie »
- **Un accueil qui dit où en est la synchronisation** — un joueur sans match ne lit plus « Synchronisation en cours » par défaut : la page interroge le serveur et dit si une synchronisation est en cours (y compris automatique, et après un rechargement de la page), en attente de connexion, en pause, en échec (avec la cause) ou terminée sans aucun match. Elle ne propose de la lancer ou de la relancer que si c'est possible : pas pendant les cinq minutes qui suivent une synchronisation manuelle (le temps restant est affiché), et jamais sur le profil d'un autre joueur. L'invitation à se reconnecter n'apparaît que sur le profil du compte connecté, un job d'un jeu ne s'affiche plus sur l'autre, et quand le serveur ne répond pas la page le dit avec un bouton « Réessayer » au lieu de rester vide
- **La version de l'application dans les signalements** — un signalement envoyé depuis l'application Windows porte désormais sa version
- **L'application Windows range sa base au démarrage** — quand les données de rejeu se sont accumulées, elles sont compactées avant l'ouverture (une dizaine de secondes, de temps en temps), après une copie de sécurité
- **Un journal de démarrage beaucoup plus court** — les avertissements répétés pendant un recalcul sont résumés en une ligne, les pannes des services Halo (classement, catalogue) en une ligne par passe, et les limites de débit abaissées à une ligne d’information
- **Une barre latérale plus compacte** — le pied devient une rangée d'icônes, replié il garde un menu « Plus », et une infobulle ne s'ouvre au focus que si le focus vient du clavier
- **Des infobulles visibles en partage d'écran** — les infobulles des boutons, icônes et repères sont désormais dessinées par l'application elle-même : un auditeur sur Discord ou Teams les voit quand vous partagez la fenêtre, ce que les infobulles du système ne permettaient pas
- **Un volet des référentiels qui glisse** — cartes, armes et médailles s'ouvrent par le côté, avec un mode épinglé
- **Un bouton « Parcourir »** dans les réglages de l'application Windows pour choisir un dossier
- **Des mises à jour plus propres** — les anciens fichiers de l'interface sont retirés à la mise à jour et à la désinstallation
- **Des aperçus de liens dans ta langue** — un lien copié depuis l'application porte ta langue, un lien nu s'affiche en anglais
- **Un même tri dans les tableaux** — les tableaux d'administration, les joueurs croisés de la Carrière et le Classement trient par la même règle : premier clic dans le sens propre à la colonne, bascule ensuite entre croissant et décroissant, valeurs absentes toujours en dernier
- **Deux graphes qui suivent la palette d'accessibilité** — l'écart cumulé de frags (Palmarès, Explorateur) et la bande des séquences changent de couleur dès que la palette change, sans recharger la page

**v8.1.3 — La connexion depuis le navigateur fonctionne sur l'application Windows**

- **Connexion depuis le navigateur** — sur l'application Windows, le retour de Microsoft était refusé (« Host non autorisé ») et la connexion n'aboutissait jamais. Elle aboutit maintenant, et l'application s'ouvre sur ton profil.
- **L'écran du code aligné sur le site** — si tu te connectes par code, l'écran de premier lancement a désormais le bouton « Copier le code » et la même présentation que le site ; la mention « Enregistré » ne tombe plus sur le texte explicatif quand tu changes le réglage des films.

**v8.1.2 — Tous les matchs se synchronisent, et l'application Windows démarre seule sa synchronisation**

- **Tout ton historique est récupéré** — une première synchronisation arrêtée en route (application fermée, page perdue en chemin) laissait les matchs plus anciens de côté pour de bon. L'application remonte désormais ton historique jusqu'au bout, puis revient aux synchronisations rapides.
- **L'application Windows synchronise dès la connexion** — un joueur connecté après le démarrage de l'application n'était jamais synchronisé avant le démarrage suivant, et l'accueil restait sur « Synchronisation en cours ». La première synchronisation part désormais dans la minute.
- **Performance d'escouade par session** — la barre lit maintenant la performance d'escouade de chaque match (la moyenne des membres qui ont une note), comme le tableau de l'historique, et non plus ta seule note ; une session sans aucune note n'a pas de barre plutôt qu'un zéro.
- **Les bonus hors des armes de râtelier** — un surbouclier n'apparaît plus sous son nom technique parmi les armes de râtelier de « Contrôle des ressources, par match ».
- **Deux graphiques mis de côté** — « Écart d'engagement cumulé » et « Balance des dégâts cumulée » sont masqués sur l'Escouade, les Sessions et les Séries temporelles, le temps de repenser leur format.
- **Des textes plus courts** — la note sous une soirée à objectif trop courte ne compte plus les précédentes, et la mention Microsoft du pied de page se tient seule.

**v8.1.1 — Les notes se stabilisent après une mise à jour, et une page de téléchargement plus courte**

- **Les notes ne sont plus recalculées à chaque démarrage** — quand une mise à jour change une formule de note, un match que le calcul ne parvient pas à résoudre pouvait relancer le recalcul à chaque démarrage. Il aboutit désormais une seule fois. Ce match ne reçoit pas de nouvelle note.
- **Une page de téléchargement plus courte** — elle présente l'installeur et les fichiers serveur. Les fichiers des mises à jour dans l'application sont publiés à part.

**v8.1 — LevelUp pour Windows, la performance par carte et par mode, les variantes de carte comptées ensemble**

**LevelUp pour Windows**
- **Une application qui s'installe** — Windows 10 ou 11, 64 bits, sans droits d'administrateur. Tes données, ta connexion et tes films restent sur ton ordinateur ; les mises à jour sont proposées, jamais imposées. L'installeur n'est pas signé par un certificat payant : Windows SmartScreen avertit une fois à l'installation (« Informations complémentaires », puis « Exécuter quand même ») ; la page de téléchargement l'explique
- **Connexion Microsoft dans ton navigateur** — un clic, aucun code à recopier ; l'application passe seule à la suite
- **Une barre latérale repliable en icônes** (`Ctrl+B`), une fenêtre « À propos » avec la version, les licences et un bouton de recherche de mise à jour, et les cartes, armes et médailles qui s'ouvrent dans un volet à côté de la page
- **Mode jeu** — tant que Halo Infinite tourne, rien de lourd ne s'exécute en arrière-plan ; tes matchs sont synchronisés à la fermeture du jeu
- **Notifications Windows, icône de la zone de notification, démarrage avec Windows et tâche qui garde ta connexion vivante** — dans Paramètres, onglet Application, tout désactivé par défaut
- **Une sauvegarde automatique vers un dossier de ton choix, le passage du site à l'application, et un rapport de diagnostic** en un clic, sans jeton ni mot de passe dedans
- **Ta langue et ton fuseau horaire** sont repris de Windows au premier lancement
- **Le même en-tête sur toutes les sections hors accueil**, sur le site comme dans l'application, une page « Télécharger LevelUp pour Windows » et la mention Microsoft dans le pied de page

**Aussi dans cette version**
- **Score de performance par carte et par mode** — dans la Synthèse, les graphiques « Par carte » et « Par mode » portent une courbe de ton score de performance moyen (de 0 à 100, axe de droite) au-dessus des barres de résultats ; chaque point prend la couleur de son palier
- **Les variantes de carte comptées avec leur carte de base** — les variantes « - Ranked » et « Heavies » comptent désormais sous leur carte de base dans toutes les statistiques par carte : Tactique, Explorateur, Synthèse, Escouade, Séries temporelles et page d'accueil. Le rejeu et la vue du match gardent le nom de la variante réellement jouée
- **Le filtre de cartes ramène les variantes** — dans la Synthèse, l'Escouade et Coéquipiers, comme il le faisait déjà dans l'Explorateur
- **Le briefing de l'Explorateur garde ses cartes** — un filtre trop étroit pour comparer affiche la carte avec la raison au lieu de la retirer ; sous 10 matchs tout reste, avec un avertissement sur la tuile Matchs ; sur les écrans plus étroits, les tuiles se répartissent en lignes égales
- **Les modes de Halo 5 partout** — le graphique « Par mode » de la Synthèse, vide jusqu'ici pour Halo 5, liste tes modes (Assassin, Capture du drapeau, Bases...)
- **Les noms dans ta langue, partout** — les noms de cartes, de modes, de listes de jeu, d'armes et de médailles et les textes rédigés par le serveur suivent la langue de l'interface sur toutes les pages ; changer de langue recharge toutes les données dans la nouvelle langue, et l'export CSV est rédigé dans la langue de la page
- **Les noms de Halo 5** — en français, certains noms qui restaient en anglais apparaissent en français ; en anglais, les cartes et les listes de jeu qui n'affichaient aucun nom l'affichent
- **Les rangs dans ta langue** — « Diamant IV » plutôt que « Diamond 4 » en français, « Gold VI » plutôt que « Or VI » en anglais, sur toutes les pages ; les défis créés en anglais suivent aussi la langue de l'interface
- **Capteur, traqueur, écran occultant et champ de réparation de retour sur la carte du rejeu** — dessinés là où ils retombent, aussi longtemps que le film dit qu'ils durent
- **Le mur de protection et l'écran occultant durent autant que le film le dit** — leur fin est lue dans le match au lieu d'une durée fixe
- **Traductions dans l'administration** — le formulaire propose un champ par langue ; l'application est prête à accueillir d'autres langues
- **Option « Exclure BTB du classement carrière » retirée** — elle n'avait aucun effet
- **La médiathèque suit le disque** — renommer, déplacer ou supprimer une capture dans l'explorateur ne casse plus la galerie, et supprimer depuis l'application envoie l'original à la Corbeille
- **L'équipement reçu à la réapparition s'affiche au rejeu** — effets, sons et compteurs, et les joueurs immobiles restent visibles jusqu'à leur mort
- **Un match exclu disparaît aussitôt du graphe de carrière**, et les nouvelles citations arrivent toutes seules au démarrage
- **Des mises à jour Windows plus légères** — l'application et ses ressources se mettent à jour séparément : une nouvelle version ne télécharge le plus souvent qu'environ 30 Mo

**v8.0 — Le rejeu 2D, le film Theater décodé & un onglet Tactique**

La plus grosse version à ce jour. Halo enregistre un film de chaque match ; jusqu'ici l'application ne l'avait jamais ouvert. C'est fait — et un match se revoit désormais vu du dessus, seconde par seconde, avec tout ce que le film sait écrit autour : qui a tué qui et avec quoi, à quelle distance, qui portait le drapeau, qui a raflé l'arme de puissance, qui est mort avec un équipement qu'il n'a jamais utilisé.

**Revoir son match en 2D**
- **Une page de rejeu par match** — tous les joueurs se déplacent sur le vrai fond de la carte, sous leur nom, du coup d'envoi à la fin ; lecture, pause, reculer ou avancer de 10 secondes, et une vitesse au choix
- **Une barre de lecture à pistes** — Toi, Alliés, Dominance et Médias sur une même frise, avec les pastilles de manche et le score de la manche en cours au-dessus du terrain
- **Le fil des éliminations suit le curseur** — tueur, arme, victime, médaille, et l'assistance avec sa part de dégâts quand le film la mesure ; une mort sans tueur crédité le dit, au lieu d'inventer un coupable
- **Une fiche par joueur** — armes portées, grenades, bouclier, camouflage et surbouclier en cours, grappin, temps passé mort, et un filigrane tant que le joueur porte un objectif
- **Des calques à cocher** — visée, traînée, effets de tirs et de mort, carte de chaleur (temps passé ou éliminations), emplacements d'armes, armes laissées au sol, équipements posés, objets lâchés, véhicules, zones nommées, et les objectifs vivants : drapeau, crâne, colline, bastions A/B/C, bombe, couronne du VIP
- **Le son du jeu** — 177 sons tirés du jeu, coupés par défaut, filtrables par catégorie
- **Zoom et cadrage** — molette, clavier ou croix directionnelle ; la toile prend tout le bloc et le zoom ne recadre jamais la carte
- **Capture et enregistrement** — une image PNG en un clic, ou une vidéo du rejeu avec sa bande-son, encodée hors du temps réel pour que le fichier soit net quoi que fasse la machine
- **On y entre de partout** — la fiche du match, les tuiles de l'accueil, l'Explorateur et l'onglet Tactique
- **Les gestes du Spartan, à l'instant** — la fiche du joueur dit quand un Spartan est accroupi, glisse, escalade ou sprinte, lu dans le film lui-même ; le saut, que le film n'écrit pas, s'affiche comme dérivé et le dit
- **Les véhicules, siège par siège** — qui est assis où se lit dans le film, un véhicule pointe là où il va vraiment, un tir de tourelle part là où vise son tireur, et la carte montre quand un véhicule réapparaît à son emplacement
- **Les captures de la bonne couleur** — une zone se remplit de la couleur du camp qui pousse vraiment, bases neutres comprises, et un drapeau au sol montre sa jauge de retour (« Retour N % »)
- **Les matchs chargés lus plus complètement** — sur les matchs les plus denses, le rejeu suit désormais bien plus du film, et des mouvements qui se perdaient apparaissent
- **Un terrain plus lisible** — les objectifs du mode se posent sur leur étage comme les joueurs, avec une bascule « Objectifs du mode » et son aide ; les véhicules sont plus grands, avec des silhouettes redessinées et leurs propres éclairs de tir ; les marqueurs gardent une taille lisible à tous les zooms ; les sons des bases suivent l'action, et le tic de score bat au rythme de l'horloge du jeu
- **L'export vidéo aux formats standard** — 1080p ou 720p, avec le cadrage de ton choix quand la carte est zoomée

**Ce que le film sait, et que l'API n'a jamais dit**
- **L'arme de chaque élimination** — lue dans la source de dégât du film au lieu d'être devinée sur le tableau des scores, y compris pour les morts sans arme à feu : répulseur, chute, environnement
- **Où l'on meurt** — les positions des frags et des morts sur la carte, et le bloc « Où ça se joue » sur la fiche du match
- **La portée des engagements** — portée basse (p10), médiane et haute (p90) par arme, plus le dénivelé signé : l'arme avec laquelle on gagne au contact n'est pas celle avec laquelle on gagne à distance
- **Le niveau des armes** — les prises de socle ventilées en armes de base, armes de terrain, armes de puissance et socles de bonus. Ce que vaut un emplacement vient de la carte, jamais du nom de l'arme : la même Hydra est une arme de terrain sur une carte et une arme de puissance sur une autre
- **Les prises nettes de drapeau** — le jonglage replié sur une fenêtre de 1,5 seconde : reprendre son propre drapeau deux fois en une seconde compte pour une prise
- **Assaut** — poses et désamorçages de la bombe, porteurs tués, et le reste des statistiques du mode
- **Les manches comptent comme des manches** — sur les modes qui se jouent en manches, le score affiché est le nombre de manches gagnées et perdues ; le score en points de l'API est conservé à côté, parce que sur ces modes il peut donner l'avantage au camp qui a perdu
- **L'appui** — les assistances entre coéquipiers, sur l'Escouade, sur les Sessions et dans le temps sur les Séries temporelles
- **La portée face à ton lobby** — ta portée de frag, lue face à tout le lobby de chaque match plutôt que face à la playlist : rôles de portée
- **Les records de distance par arme** — ton frag mesuré le plus lointain avec chaque arme, sur la Synthèse
- **Les armes de départ lues juste** — une arme ramassée dans les premières secondes d'une vie ne compte plus comme une arme de départ

**L'équipement : utilisé, gardé ou gâché**
- **Les trois issues de chaque équipement** — utilisé, gardé sans l'utiliser, ou lâché en mourant, famille par famille
- **Sur les Sessions et les Séries temporelles** — tes objets face au reste de ton camp, famille par famille
- **Les charges sont visibles** — un déployable montre ce qu'il lui reste avant la première utilisation

**Un onglet Tactique**
- **Un seul écran** — les cartes que tu joues à gauche, le plan de la carte au centre, la zone que tu choisis à droite ; la carte que tu joues le plus s'ouvre d'elle-même
- **Sept lectures sur le plan** — où tu meurs, où tu tues, ton solde frags − morts, où les victoires et les défaites se séparent, où tu passes ton temps, les trajets après ta réapparition, et où tu meurs seul
- **Des zones avec leur nom du jeu** — la plus chaude est choisie pour toi, et ses mini-tuiles disent ce qui s'est passé, avec quelle arme, seul ou près d'un coéquipier, et comment le match a fini
- **Droit au rejeu** — chaque mini-tuile ouvre le rejeu à la seconde près, et l'« Occupation du terrain » de la fiche du match ouvre l'onglet sur la carte de ce match

**Escouade, sessions et progression**
- **Les formes retenues** — les cartes d'objectif : le rapport de force par famille de mode, et la part de chaque joueur dans l'objectif de son camp
- **La cadence par match** — chaque valeur d'usage est désormais un nombre par match mesuré, plus un nombre par minute
- **L'échange en six cartes** — assistances en barres empilées, joueur par carte avec une légende unique, médailles en dernier
- **Premier frag / première mort, portées et usages** sur les Séries temporelles, et des objectifs ramenés à ce que le mode offrait vraiment
- **De nouveaux badges** — « Voleur » (le plus de frags volés à un ami) dans la matrice d'impact de l'Escouade, « Sabordage » et « Abnégation » sur les modes à objectif quand le score et les frags racontent deux histoires opposées, et les rôles « Larbin / Patron » sur les graphes d'assistances
- **Les assistances échangées avec chaque relation** — une colonne dans Relations, une carte « Binôme » et une carte « Noyau dur »
- **L'onglet « Usages » des Séries temporelles devient ton Emprise** — l'Emprise de l'Escouade lue sur tes matchs solo : ce que ton camp a pris (bonus, armes spéciales, armes de râtelier), son cours sur la période, carte par carte, ta part des prises, ce qu'elles ont rapporté face à l'adversaire, si tu meurs près d'un coéquipier ou seul, ta part de l'objectif, et ce que tu as fait de l'équipement ramassé ; la carte Riposte et la hauteur d'engagement quittent la page, et la balance des dégâts cumulée est dans le Résumé des Séries temporelles
- **Un onglet « Emprise » sur l'Escouade** — qui a pris quoi sur la carte, camp contre camp : les bonus de camouflage et de surbouclier, les armes spéciales des socles de puissance et les armes de râtelier. On y lit le bilan de la soirée et son évolution au fil de la session, qui a pris quoi dans l'escouade, match par match, ce que vos frags doivent à ces ressources, votre rendement face à l'adversaire quand vous les tenez, et la comparaison de ce soir avec vos soirées habituelles. Il remplace l'ancien onglet « Usages » de l'Escouade (les anciens liens y mènent), et les cartes qu'il contenait sont passées dans Contributions et Dynamique.
- **« Groupés ou isolés »** — dans l'onglet Emprise, un point par vie : à quelle distance vous étiez du coéquipier vivant le plus proche (en portées de radar) et combien de frags cette vie a rapportés, réparti en quatre quarts pour repérer d'un coup d'œil les vies isolées qui coûtent cher, et la part de vos vies par placement. Mesuré pour chaque match au moment de sa synchronisation. Le nuage « Frags non ripostés » quitte l'onglet Synergies ; la carte Riposte reste.
- **Les Sessions en quatre sections**, et une comparaison côte à côte en rangées partagées qui reste lisible quand le tiroir s'ouvre
- **La page Sessions devient l'Emprise de ta soirée** — tes frags et tes outils, ce que ton camp a pris et son cours sur la session, match par match, ce que ces ressources ont valu face à l'adversaire, si tu meurs près d'un coéquipier ou seul, ta part de l'objectif et ce que tu as fait de ton équipement ; dans le tiroir de comparaison, chaque carte est sur la même rangée des deux côtés, en vue compacte en pourcentages. La carte Riposte quitte la page ; sur Halo 5, l'Appui reçu s'affiche désormais
- **L'intensité de l'Escouade face à ta vraie équipe et au lobby**, et une barre de filtres qui ne rejoue plus l'animation de chaque graphe à chaque clic
- **Explorateur et Face-à-face** — le briefing montre l'arme favorite de la sélection et la portée de frag du joueur que tu repères ; le Face-à-face gagne un profil d'armes : part des frags par classe d'arme, portée par rôle, trois armes de tête
- **La tuile de match de l'accueil** montre combien de tes frags un coéquipier a assistés
- **Des chargements bien plus courts** — la première ouverture de l'Escouade passe de 194 secondes à 2,6 ; la Synthèse, les Sessions, les Séries temporelles, la Carrière et l'Accueil se chargent eux aussi plus vite, et une requête longue n'est plus coupée puis rejouée

**Fiche du match**
- **Un seul gabarit de carte pour toute la page** — les trois tableaux difficiles à comparer sont devenus des graphes
- **Le score dans le temps, selon le mode** — un mode à manches ne trace plus une courbe de points qui contredit son propre résultat
- **La distance par arme** (mêlée exclue) et la répartition des frags en deux niveaux, à côté des outils de destruction
- **Un onglet « Armes et terrain » qui lit l'Emprise du match** — ce que ton équipe a pris et ce que l'adversaire a pris, objet par objet, qui a pris quoi dans ton équipe, ce que ces ressources ont valu en frags et face à l'adversaire (et pourquoi une ligne n'est pas mesurée quand elle ne l'est pas), ce que chaque joueur a fait de l'équipement, si chaque coéquipier est mort près de quelqu'un ou seul, et une occupation du terrain plus grande et zoomable

**Cartes, médailles et médias**
- **109 fonds de carte**, convertis sans perte et lus quel que soit leur format, avec les zones Forge nommées à 100 %
- **Les zones nommées** — les repères officiels de la carte sous le rejeu
- **La médaille VIP « Clash of Kings » retrouve son nom et son image**, et les images de médailles se rafraîchissent depuis le catalogue du jeu
- **Les mentions J'aime sont par spectateur** — ton J'aime est le tien, pas celui du compte
- **Les médias dans le rejeu** — tes captures et tes clips occupent leur propre piste, à la seconde où ils ont été pris
- **Les noms de mode lus juste** — les playlists dont le nom interne s'écrit à l'envers affichent enfin leur vrai mode
- **Les clips s'enchaînent** — ouvrir le clip suivant dans la visionneuse ne casse plus ses voisins

**Un débrief plus rapide, et un « Analyse en cours » qui dit ce qui manque**
- **Le match que tu viens de jouer est analysé en premier** — il passe devant l'historique dans la file
- **« Analyse en cours » nomme la partie** — sur les tuiles de l'accueil et la fiche du match, un match encore en analyse le dit, et dit quelle partie est en cours de traitement ou en attente : l'arme de chaque frag, les citations ou le rejeu
- **Citations mises à jour à l'arrivée du film** — plus besoin d'attendre le sync suivant
- **Un bloc vide dit pourquoi** — quand aucun match de ta sélection ne concerne un bloc, il reste sur la page avec son titre et une phrase au lieu de disparaître ; un bloc qui ne peut pas exister sur un titre reste absent
- **Nombres et infobulles à ta langue**, et des infobulles qui ne sortent jamais de la fenêtre

**Quatre nouvelles citations, dont trois lues dans le film**
- **« Tick Tick Boom »** — gagner des parties d'Assaut
- **« Premier coup »** — réaliser le premier frag d'une partie
- **« Jouets éducatifs »** — prendre au moins trois armes sur socle au cours d'une même partie d'Assassin
- **« Presque, ça ne compte pas »** — tuer un Spartan adverse sans plus aucun bouclier, et survivre ; le film dit l'état du bouclier à l'instant du frag, et les paliers vont de 50 à 500. Elle est mesurée sur les matchs joués depuis septembre 2025 dont le film a été lu
- **Recalculées quand le film arrive** — un match dont le film est lu après coup voit ses citations remises à jour automatiquement
- **Des visuels à leur place** — « Sécurisation du drapeau » reprend l'emblème de « Défenseur du drapeau » de Halo 5, « Chasse au porteur » un crâne dans un anneau, et les nouvelles citations ont leur version blanche
- **La page Citations suit le titre** — Halo Infinite montre les citations calculées par LevelUp, Halo 5 celles du jeu

**Tes jetons, ton choix**
- **La mise en commun des jetons devient un choix, joueur par joueur** — ta connexion n'est partagée avec les autres joueurs de l'instance que si tu dis oui ; sans réponse, elle ne sert que toi, et tu peux la retirer à tout moment dans Réglages > Synchronisation
- **Conditions d'utilisation** — une page bilingue, et un texte de confidentialité corrigé
- **Une licence libre** — le code passe sous GNU AGPL-3.0 et la documentation sous CC BY 4.0 ; les versions publiées avant le 16 octobre 2026 restent sous MIT
- **Un audit de sécurité** — 29 constats fermés : qui peut voir ou modifier quoi, sessions et connexion, limites sur les envois et les requêtes coûteuses, fichiers et chemins

**Le rejeu, l'onglet Tactique et la démo**
- **L'équipement porté, plus loin** — une faille apparaît à sa pose, avec ses utilisations restantes et ses sons ; le champ de réparation rejoue son son de fin
- **Les VIP dès la première seconde** — le premier VIP de chaque équipe est montré dès le début avec une couronne redessinée aux couleurs de son camp, et la médaille « Garde du trône » a son nom et son image
- **Les armes de départ lâchées au sol sont masquées** — une option du tiroir les réaffiche
- **Des zones nommées sur 78 cartes de plus**, Harvest comprise
- **Tactique : écarter la zone** — re-clique dessus, clique dans le vide ou appuie sur Échap pour vider la sélection ; chaque mort affiche son état et sa séquence se joue seule ; l'onglet s'ouvre avec bien moins de requêtes (96 contre 5)
- **Pas de rejeu pour le Firefight** — le mode n'est pas géré, donc aucun rejeu n'est construit ni servi
- **Une démo plus riche** — un rejeu pour chaque mode, plus un match 4v4 avec plusieurs véhicules ; ce qui est ajouté à la démo est conservé d'une version à l'autre

**Réparations**
- **La page Classement mondial refonctionne** (livrée en v7.3.1) — les pages qu'elle lit avaient déménagé, et la page servait un classement périmé au lieu de le dire ; elle ne peut plus se dégrader en silence, et un classement vide ne s'affiche plus comme une récupération en échec
- **LUSR** — une note d'arène Halo 5 corrompue est réparée à la source, le lecteur corrigé, et un outil de purge ajouté
- **La fiche du match ne meurt plus pour tout le monde** quand un instantané prend du retard sur la requête
- **Un rejeu illisible le dit** — un film expiré du côté de Microsoft est classé absent au lieu d'être réessayé sans fin
- **Halo 5 et Halo Infinite ne se bloquent plus mutuellement à l'écriture** — une écriture sur un titre pouvait laisser l'autre inscriptible seulement après un redémarrage, et les écritures calaient pendant des minutes après un démarrage le temps que le catalogue se rafraîchisse
- **Le recalcul des sessions dit quand il échoue** — un profil Halo 5 n'était jamais recalculé ; un joueur en échec fait désormais échouer le job, nommément
- **Tes premiers frags et premières morts sur le profil** valaient 0 pour tout le monde ; ils comptent maintenant
- **Les chiffres Halo 5 ne comptent plus la Campagne** — engagement, score de performance, modèle d'assistances, note et sessions
- **Une lecture en échec est dite sur la fiche du match** au lieu d'être montrée comme « pas de données »
- **La connexion Xbox ne demande son code qu'une fois**
- **Un rejeu plus complet** — la position de presque chaque frag est retrouvée (tueurs sans position 1 476 contre 78), les vies sans nom passent de 449 à 15, le score Roi de la colline sur Lattice est juste, et les matchs d'arène ne sont plus « véhicules non mesurés »
- **Un seul chemin de note** — l'ancienne version du LUSR a disparu, et exclure un match ne fait plus reculer la note

**Le projet**
- **Un pied de page** — la source, la licence, les retours et un bouton de soutien, avec la mention de non-affiliation
- **Une page de confidentialité bilingue**
- **La démo publique n'embarque plus aucun identifiant** — le seed est passé d'une liste d'exclusion des secrets connus à la publication d'une liste explicite de champs inoffensifs
- **Les amis appartiennent à un joueur**, les invitations fonctionnent sans groupe, et un administrateur peut fermer l'instance et voir toutes les identités au même endroit
- **Le code de connexion Xbox se copie en un clic**
- **Un bloc vide dit pourquoi** — chaque carte de graphe et chaque bloc d'usage nomme la raison quand il n'a rien à montrer
- **Les sauvegardes incluent les listes d'amis et les alias Xbox**

**Halo 5** — tout ce qui se lit dans un film est réservé à Halo Infinite : Halo 5 garde ses propres pages et n'emprunte jamais les données d'un autre titre. Là où une fonctionnalité ne peut pas exister, l'application le dit au lieu d'afficher un onglet vide.

**v7.3 — Prolongation, premier frag / première mort & la page Réalisations réparée**

**La prolongation sur vos matchs**
- **Un badge dans l'en-tête du match** — un match allé au-delà de son temps réglementaire porte désormais la mention « Prolongation », avec le temps de jeu supplémentaire au survol
- **Une pastille dans l'Explorateur** — le même repère apparaît à côté du résultat dans votre liste de matchs : les prolongations se repèrent sans ouvrir les matchs
- **Tout votre historique, tout de suite** — le repère est déterminé au moment de la lecture : il couvre tous les matchs que vous avez joués, sans resynchronisation et sans attente
- **Mesuré, pas deviné** — le jeu ne fournit aucun signal de prolongation ; le repère compare le temps réellement joué au temps réglementaire de la variante jouée, avec une marge de sécurité
- **Halo 5 volontairement écarté** — aucun temps réglementaire n'y est encore déclaré, et une variante non déclarée n'est jamais signalée plutôt que signalée à tort

**Premier frag / première mort — un nouveau graphe**
- **Une bande par joueur** — les premiers frags de chaque match sont tracés au-dessus de la ligne et les premières morts en dessous : celui qui ouvre vite et celui qui tombe vite se distinguent d'un coup d'œil
- **Médianes et fenêtre d'avance** — chaque bande porte sa médiane de premier frag, sa médiane de première mort et la barre entre les deux : l'avance dont vous disposez habituellement
- **Trié par précocité** — les bandes sont classées par médiane de premier frag
- **Sur trois pages** — Escouade (onglet « Dynamique », après l'Intensité), Séries temporelles (onglet « Progression ») et détail de session, où il figure aussi dans le volet de comparaison
- **Il remplace les anciens histogrammes** — les graphes par tranches de 10 et de 15 secondes étaient illisibles et se contredisaient ; les deux disparaissent
- **Une échelle qui tient** — un match interminable n'écrase plus la bande de tous les autres

**Halo 5 — page Réalisations réparée**
- **La page s'ouvre de nouveau** — elle répondait par une erreur au lieu d'afficher vos jalons
- **Titre de section toujours présent** — la grille des Réalisations garde son titre, qu'elle charge, qu'elle soit vide ou en erreur

**Lecture dans votre langue**
- **Les citations suivent la bascule de langue** — leurs libellés venaient du serveur dans la langue du moment et y restaient jusqu'au rechargement de la page
- **« Tirs à la tête » est traduit** — la statistique s'affichait sous son nom de champ brut à plusieurs endroits
- **Un démarrage plus rapide** — le référentiel des champs n'est plus récupéré deux fois à l'ouverture de l'application

**Vue de match**
- **Une statistique d'objectif manquante ne casse plus le tableau des scores** — un match dont les données d'objectif ne pouvaient pas être lues s'affichait comme incomplet en entier ; seule la section Objectifs reste désormais vide, tout le reste est servi

**Démo**
- **Campagnes d'amélioration visibles** — le profil de démonstration n'affichait aucune campagne
- **Statistiques d'objectif incluses** — la démo porte désormais les données d'objectif que possède l'application réelle
- **Anonymisation renforcée** — les identifiants de joueur sont anonymisés comme le reste

**Aussi livré en amont**
- **Vue de match réorganisée** — le bloc Médias passe en dernier, seul et en pleine largeur, et les rangées de frags, de graphes et de médailles ne laissent plus une carte esseulée sur un tiers de largeur
- **Participation aux objectifs revue** — l'axe Objectifs de votre profil est désormais un indice de ce que vous avez réellement fait au regard de ce que les modes joués avaient à offrir, au lieu d'un score brut dilué par l'ensemble de vos matchs

**v7.2.1 — Modes à objectif, étanchéité entre titres & recherche de joueur instantanée**

**Trois modes à objectif de plus — Stockage, Extraction et VIP**
- **Stockage** — graines d'énergie déposées et volées, porteurs adverses éliminés, et votre temps passé à porter une graine
- **Extraction** — extractions réussies, amorçages menés à terme, balises adverses converties et conversions empêchées
- **VIP** — VIP adverses abattus, nombre de fois désigné VIP, frags réalisés en étant le VIP, temps cumulé et plus longue survie en VIP
- **Où les lire** — dans la section « Objectifs » de la vue de match, exactement comme la Capture de drapeau, les Bases, le Roi de la colline et Oddball : une colonne par statistique du mode joué, avec une ligne « Total équipe »

**Huit nouvelles citations d'objectif**
- **Autour du drapeau** — Capture du drapeau, Sécurisation du drapeau, Porteur imparable et Rapatriement agressif
- **Zones et Oddball** — Défense de zone, Crâne intouchable, Chasse au porteur et Prise du crâne
- **Des paliers réglés sur le jeu réel** — chaque palier est calibré sur vos vraies données de match plutôt que sur une échelle générique, pour que les exploits rares (réaliser des frags en portant le drapeau ou le crâne) restent atteignables

**Explorer — toutes les saisons, plus seulement une partie**
- **« Matchs par saison » est complet** — la ventilation ne couvrait que les saisons que le jeu voulait bien renvoyer ; elle couvre désormais toutes les saisons du catalogue
- **Plus rien ne manque en silence** — une saison que vous n'avez jamais jouée et une saison qui n'a pas pu être récupérée ne s'affichent plus de la même façon

**Objectifs d'escouade & Prestige**
- **« Proposer des défis » refonctionne** — le bouton pouvait tomber en erreur définitivement jusqu'au redémarrage du serveur
- **Fini les défis dont la règle ne correspond pas** — les défis dont la règle annoncée ne correspondait pas à la façon dont ils étaient réellement évalués ne sont plus proposés
- **Prestige sans point** — ouvrir votre prestige avant d'avoir gagné le moindre point renvoyait une erreur au lieu d'un récapitulatif vide

**Des graphiques qui se lisent droit**
- **Durée de vie moyenne réelle** — le graphe de durée de vie utilise la valeur mesurée en jeu au lieu d'une estimation tirée du temps joué et des morts, et le nuage de corrélation raconte enfin la même histoire que l'histogramme
- **Taux de victoire et MMR sur leur propre axe** — la courbe de taux de victoire n'est plus écrasée en bas du graphe par l'échelle du MMR qu'elle partageait
- **Domination sur la bande de résultats** — un repère signale les matchs que votre équipe a dominés
- **Radar de synergie** — l'infobulle affiche la valeur brute à côté du score normalisé

**Modes à objectif — Capture de drapeau, Bases, Roi de la colline, Oddball**
- **Statistiques d'objectif collectées à chaque match** — captures, retours, vols de drapeau et temps en tant que porteur ; captures et sécurisations de zone et temps passé en zone ; récupérations du crâne, temps de possession et plus longue possession
- **Dans la vue de match** — une nouvelle section « Objectifs » par équipe, une colonne par statistique du mode joué, avec une ligne « Total équipe »
- **Dans vos totaux** — les chiffres d'objectif agrégés sur la Synthèse, l'Escouade et les Séries temporelles, affichés uniquement là où le titre les fournit
- **Citations d'objectif** — « À la charge », « Je te tiens ! », « Partie prenante » et « Sus au porteur du drapeau » progressent désormais sur les vrais compteurs d'objectif au lieu des médailles

**Fini les données Halo 5 qui fuyaient sur Halo Infinite**
- **Porte de titre stricte** — le bandeau Spartan (bannière, emblème, arrière-plan, indicatif de service) n'affiche plus les éléments d'un autre titre pendant le chargement d'une page ni pendant un changement de jeu
- **Changement de jeu sans données croisées** — chaque réponse du serveur indique désormais pour quel titre elle a été résolue, et l'app refuse tout ce qui ne correspond pas au titre affiché
- **Apparence par joueur et par titre** — les bannières et emblèmes Halo 5 ne sont plus partagés entre joueurs, et les couleurs d'emblème et de bannière sont conservées séparément

**Explorer — recherche instantanée et données en direct honnêtes**
- **Recherche de joueur instantanée** — les suggestions de gamertag viennent de vos données locales en 200 ms environ ; un bouton explicite « Rechercher sur Xbox » va interroger Xbox quand vous en avez besoin
- **N'importe quel joueur redevient lisible** — la carrière, l'identité, les médailles et les saisons d'un joueur recherché passent par le vivier d'identifiants valides : une cible dont les identifiants sont morts n'est plus une impasse
- **Fini la dégradation muette** — quand les données en direct ne peuvent pas être récupérées, un badge discret le dit (« Données live indisponibles (authentification) », « (erreur) », « Live partiel ») au lieu de laisser une carte vide
- **Navigation plus fluide** — sélectionner un joueur n'empile plus une entrée d'historique par clic, le graphe « Écart de frags cumulé » retrouve son axe horizontal, et un message explicite le remplace quand vous n'avez aucun match en commun

**Halo 5 — catégories de médailles**
- **215 médailles en 11 catégories** — les médailles Halo 5 sont désormais regroupées comme celles de Halo Infinite (Bases, Zone de combat, Objectif, Capture du drapeau, Oddball, séries, multi-éliminations, armes, véhicules, infection, style) sous les quatre super-sections habituelles
- **Médailles fantômes masquées** — trois médailles gagnées en partie mais absentes du catalogue officiel ne polluent plus la page Médailles (leurs données sont conservées)

**Lisibilité**
- **Infobulles de colonnes partout** — survolez n'importe quel en-tête de tableau pour obtenir la définition de la colonne
- **Légendes en pied de bloc** — les légendes de graphe sortent de la zone de dessin, ce qui rétablit au passage l'épaisseur des barres d'« Outils de destruction »
- **Grenades ventilées par type** — le sunburst des frags détaille les grenades en fragmentation / plasma / dynamo / éclats, et un double comptage Halo 5 (corps-à-corps en tenant une arme) disparaît
- **Un seul nom d'arme par titre** — les noms d'armes viennent d'un référentiel unique par titre : « SPNKr à combustible », « Grenade à fragmentation » ou « Fusil léger » s'écrivent partout pareil
- **« En placement » au lieu du vide** — une note de performance encore en calibration affiche « En placement (8/10) » dans les tableaux et les tuiles d'accueil plutôt qu'un tiret nu
- **Libellés plus clairs** — « Net score cumulé » devient « Solde frags − morts cumulé », « Lobby » devient « Partie », « OC / DR » devient « Rendement / Résistance », les playlists et modes du sélecteur d'escouade sont traduits, la description de la médaille Méganaute est réparée, et les blocs de la page Carrière sont alignés en hauteur

**Notifications & alertes**
- **Notification de médaille inédite** — vous êtes prévenu la première fois que vous décrochez une médaille
- **Alertes Discord qui se tiennent** — les alertes disque ne partent plus en rafale après chaque redémarrage, le retour à la normale est annoncé une seule fois, la notification de version porte la vraie version, et le cycle de synchronisation automatique annonce ses nouveaux matchs
- **Notifications lisibles** — les noms de rang de carrière sont traduits et les valeurs sont arrondies

**Administration & synchronisation**
- **Synchronisation initiale d'un seul joueur** — une nouvelle carte d'administration ré-importe tout l'historique d'un joueur, avec une légende expliquant la portée de chacune des quatre actions de synchronisation

**Confort d'utilisation**
- **« Dynamique » dans le menu Escouade** — l'onglet existait mais manquait dans la navigation
- **« Voir les synergies »** — un raccourci depuis une session d'escouade vers la vue Synergies
- **XP de carrière sur les Sessions** — la courbe d'XP cumulée et l'XP par match, déjà présentes sur les Séries temporelles, couvrent maintenant une session
- **Match pas encore synchronisé** — ouvrir un match absent de vos données affiche un écran dédié au lieu d'une erreur générique

**v7.1 — Escouade fiabilisée, données de combat Halo 5 & XP de carrière**

**Escouade — plus fiable**
- **Historique en composition exacte** — « Performance d'escouade par session », « Performance par carte — session vs historique » et « Taux de victoire — session vs historique » comparent désormais chaque session à votre historique avec cette composition *exacte*, au lieu d'une moyenne floue tous coéquipiers confondus
- **Compositions enregistrées corrigées** — une escouade enregistrée affiche les mêmes membres pour tout le monde ; fini les doublons ou le coéquipier manquant chez un autre joueur
- **Graphes d'escouade en ordre chronologique** — les comparaisons par carte et de taux de victoire se lisent de gauche à droite dans l'ordre d'apparition des cartes, comme la vue d'intensité
- **Axe de taux de victoire plus clair** — le compteur « (n) » de l'axe est désormais expliqué par une infobulle au survol
- **Nouvel onglet « Dynamique »** — les graphes d'intensité, de rendement/résistance et d'engagement sont regroupés dans un onglet Escouade dédié
- **Intensité en profil médian** — la heatmap match × phase laisse place à un profil médian de part de frags par phase, avec une enveloppe interquartile qui rend visible l'irrégularité
- **Rendement & Résistance** — séparés en deux graphes multi-joueurs, une couleur par joueur
- **Balance des dégâts en vies** — cumul des dégâts infligés moins subis, exprimé en vies du titre, sur Sessions et Dynamique
- **Écart d'engagement cumulé** — une nouvelle courbe d'écart d'engagement cumulé sur Séries temporelles, Dynamique et Sessions

**Objectifs d'escouade**
- **Boucle de défis d'escouade** — libellés localisés, retour au moment de rejoindre, progression par membre en direct, et cycle de vie complet (abandon, suppression, expiration)
- **Renommage** — « Cap d'escouade » devient « Objectifs d'escouade »
- **Plus d'échec silencieux** — le bouton « Proposer des défis » affiche désormais une erreur explicite au lieu de ne rien faire

**Halo 5 — données de combat réparées**
- **Véhicules détruits & Vol à la tire** — compteurs de véhicules détruits et de « Vol à la tire » sur la carte « Outils de destruction » de la Synthèse
- **Mécaniques de combat restaurées** — les assassinats, coups au sol et charges spartanes sont réparés pour les matchs dont les valeurs avaient été enregistrées à zéro
- **Scoreboard assaini** — noms d'équipe Halo 5 dédupliqués, et MVP/LVP ne sont plus départagés par les kills de mécanique
- **Colonnes de mécanique masquées hors Halo 5** — les colonnes assassinat / coup au sol / charge spartane n'affichent plus des zéros sur Halo Infinite

**Citations réparées**
- **Firefight** — les « Éliminations Firefight » comptent désormais vos victoires Firefight
- **Remaps & correctifs** — citations de grenade restaurées, « Virée sur la route » remappée sur la médaille Écrasement, et « Défenseur du drapeau » désactivée proprement (aucune source de données pour l'instant)

**Carrière**
- **XP de carrière estimée** — une courbe d'XP cumulée et l'XP par match sur les Séries temporelles, calibrées sur des données réelles
- **Path to Hero multi-titre** — progression vers le rang maximum propre au titre (corrige Halo 5 qui visait le mauvais plafond)
- **Page Médailles** — une nouvelle sous-page Carrière listant le catalogue complet des médailles du titre, y compris celles jamais obtenues, regroupées par section, avec filtres toutes / obtenues / non obtenues et tris

**Accueil & Synthèse**
- **Date du pic sur les cartes de rang** — vos cartes de meilleur LUSR / CSR affichent la date à laquelle le pic a été atteint
- **Plus longue série de défaites** — une nouvelle carte KPI à côté de votre série de victoires

**Explorer**
- **Face-à-face** — la section « Sur XX matchs joués ensemble » ajoute des donuts de taux de victoire (ensemble / face à lui) et un graphe d'écart de frags cumulé par rapport à la cible
- **Synthèse repliable** — la synthèse du mode Matchs peut être repliée, et ce choix est mémorisé

**Écart au FDA attendu**
- **Courbes d'écart attendu** — de nouveaux graphes « écart au FDA attendu » sur les Séries temporelles et les Sessions, plus un écart cumulé par membre sur les Synergies d'escouade, avec un KPI d'écart moyen par match
- **Superposition du FDA attendu** — une fine courbe de FDA attendu par match est ajoutée sur le graphe d'écart, sur le même axe

**Médias**
- **Rôles des pistes audio par joueur** — déclarez le rôle voix / jeu / autres de chaque piste audio de vos clips, par joueur, depuis une modale engrenage dans la galerie (manuel, ou automatique)

**Confort d'utilisation**
- **Langue dans l'URL** — la langue active fait désormais partie de l'adresse, donc les liens partagés conservent leur langue
- **Colonne Halo Waypoint** — une colonne optionnelle pour ouvrir n'importe quel match sur Halo Waypoint
- **Tous les tableaux triables** — cliquez sur n'importe quel en-tête de colonne pour trier, sur tous les tableaux de l'app
- **Titres d'onglet stables** — des titres d'onglet conscients de la page et de la langue au lieu d'un simple « LevelUp »
- **Identité du scoreboard** — couleurs d'identité par équipe et logos d'équipe, plus une largeur de colonne joueur cohérente
- **Formulation française** — une passe de purge des anglicismes remplacés par des termes français
- **Légendes & pourcentages** — la légende « Outils de destruction » est centrée sous le graphe, avec des étiquettes de pourcentage sur les segments et les légendes et des hauteurs de graphe alignées sur Synthèse, Sessions et Escouade

**Admin**
- **Diagnostic d'apparence Spartan** — un panneau par joueur dans l'onglet Données de l'admin explique pourquoi une bannière, un emblème, un arrière-plan ou un indicatif de service n'a pas pu se charger, avec un raccourci de reconnexion

**v7.0 — Nouvelle app React, Mission Control & multi-titres**

Refonte majeure. LevelUp quitte Streamlit pour une app **React 19 + Go API** avec **une UX/UI entièrement repensée** et **une synchronisation désormais automatique**. Près de 400 commits de travail — voici ce que ça change pour vous :

**Une app entièrement repensée — nouvelle UX/UI**
- **Frontend React 19 + Tailwind** — navigation instantanée entre pages, URL partageables pour chaque match/session/joueur, thème clair/sombre, i18n FR/EN complète
- **Design system unifié** — palette, typographie, espacements et composants (cartes, boutons, modales, tooltips, carousels, lightbox) harmonisés sur toute l'app ; fini les pages Streamlit disparates
- **Navigation à deux niveaux** — barre L1 (Accueil / Synthèse / Explorer / Escouade / Communauté / Ascension / Médias / Aide / Paramètres) plus onglets L2 contextuels ; tout est à un clic, plus de sidebar qui défile
- **Interactions modernes** — transitions de page, deep-links (`?session=`, match précédent/suivant), survols, drawers latéraux, retours visuels sur chaque action, UI responsive
- **Backend Go API** — bascule Python → Go pour un serveur plus léger, un démarrage plus rapide et une empreinte mémoire réduite
- **Support multi-titres** — l'app gère désormais plusieurs jeux Halo (Infinite et au-delà) via un **TitleSwitcher** dans la barre de navigation ; commande CLI `levelup add-title` pour enregistrer un nouveau titre
- **Page d'aide intégrée** — Notes de version (changelog consultable dans l'app) et Glossaire des termes Halo, avec cache local 24 h pour lecture hors-ligne
- **Mode démo multi-joueur** — démo publique en lecture seule avec un corpus multi-joueur anonymisé (un Spartan et deux coéquipiers), de vrais clips HLS et des fixtures de prestige, avec changement de langue côté client

**Accueil « Mission Control » — entièrement redessiné**
- **Hero banner multi-titres** — bannière dynamique par jeu avec artwork dédié
- **Panneau Battle Pass live** — carte dédiée avec artwork d'opération, progression de tier et récompense à venir, rafraîchie à chaque visite
- **Défis actifs restaurés** — cartes de challenges Mission Control avec expiry du deck, badge, titre/description localisés et votre progression `x/y` en temps réel
- **Catalogue de défis multilingue** — titres et descriptions stockés dans **26 langues** (BCP-47), avec fallback `en-US` si la langue demandée manque
- **Historisation propre** — vos défis sont snapshotés dans votre DB joueur (`challenge_snapshots`), les définitions partagées vivent dans `metadata.duckdb`
- **Live-first, failsafe** — si la base metadata est verrouillée, la Home affiche quand même les défis en live et skip la persistance proprement (pas de blocage)
- **Tuiles de match enrichies** — KDA, escouade, rang, headshots, citations, score de perf et scores des deux équipes directement sur chaque tuile
- **Carousel de sessions** — FDA coloré, playlist et mode dominants, tooltip au survol
- **Onglet médias aimés** et carousel des derniers matchs sur la Home

**Synthèse — hub d'analytique carrière**
- **Dashboard vue d'ensemble** — KDA, précision, dégâts infligés/reçus, headshots, perfect kills et séries de kills en une grille de cartes, chacune colorée par rapport à votre moyenne historique ; filtres locaux : expérience (classé / non classé), période, saison, playlist et mode
- **Kills par arme** — décomposition complète des kills par arme avec nombre et part en pourcentage
- **Solo vs escouade** — graphique bipolaire comparant vos métriques clés en solo vs avec votre escouade
- **Meilleures semaines** — identifiez vos périodes de jeu les plus performantes d'un coup d'œil
- **Résultats par carte & mode** — répartition V/D/É pour chaque carte et chaque mode que vous avez joués
- **Heatmap d'activité** — fréquence des sessions et densité de kills par jour de la semaine et plage horaire
- **Profil de combat** — évolution du Taux de Conversion Offensif (TC) et de la Résistance Défensive (RD) dans le temps
- **Aperçu des relations** — meilleurs coéquipiers et adversaires les plus fréquents issus de votre historique de matchs
- **Bande Rendement/Résistance** — Taux de Conversion Offensif / Résistance Défensive affichés en une bande unifiée sur Synthèse, Sessions et Escouade
- **Vraie durée de jeu** — les durées soustraient désormais le décompte pré-partie, donc le temps joué et les stats par minute reflètent le vrai temps de combat

**Médias V2 — likes, notifications Discord, upload**
- **Likes persistants** — aimez vos screenshots et clips directement depuis la grille, état conservé entre les rechargements
- **Groupage intelligent** — par favoris, par session ou par contexte solo/escouade
- **Grille allégée** — thumbnails natifs, lightbox partagée, icônes cœur pour liked / unliked
- **Upload glisser-déposer** — ajoutez vos captures manuelles directement depuis la page Médias
- **Scan non-destructif** — ré-indexation automatique en arrière-plan avec option `--captures-dir` dédiée
- **Notifications Discord pour nouveaux médias** — embed avec GIF ou miniature screenshot à chaque nouvelle capture indexée ; anti-spam (chaque fichier notifié une seule fois) ; toggle `discord_notify_new_media` dans les paramètres
- **Réassociation manuelle avec suggestions de matchs** — modale intégrée qui liste vos matchs dans une fenêtre ±15 / ±60 / ±180 min autour de la capture, avec miniature de la carte, carte · mode · playlist, heure locale + écart, badge de résultat et lobby complet par équipe ; un clic + confirmation pour corriger un média associé au mauvais match
- **Lecteur vidéo HLS** — lecture des clips dans le navigateur avec sélecteur de piste audio (jeu / voix / mix complet) et transcodage multipiste à l'ingestion (clips HEVC remixés automatiquement)

**Page Match dédiée & visualisations enrichies**
- **URL propre par match** — `/players/{gamertag}/matches/{id}`, partageable, avec navigation match précédent/suivant
- **Timeline Tug-of-War** — courbe dynamique des retournements de score entre équipes
- **KD Timeline** — évolution kills/morts par phase avec moyenne mobile
- **Impact Badges** — badges narratifs (Top Killer, Silent Hero, False Brother, Comeback Champion…) calculés par match
- **Panneau Encounters** — liste des joueurs déjà croisés lors de matchs précédents
- **Combat Yield & Perfect Kills** — nouvelles métriques dans la vue match
- **Scoreboard V7** — densité d'info accrue : expected stats, skill rank, média liée, citations
- **Comparaison de sessions** — page A/B dédiée : choisissez deux sessions et comparez KDA, score de performance, Taux de Conversion Offensif / Résistance Défensive, distribution des résultats et playlist dominante côte à côte
- **Exclusion d'un match** — retirez un match de vos stats avec recalcul complet en cascade (sessions, score de performance, citations) et garde-fou pour les matchs classés
- **Badge de rang toujours visible** — palier LUSR/CSR affiché sur le scoreboard, y compris les CSR partagés pour les joueurs non suivis

**Authentification repensée**
- **Provider SISU/PoP** — nouvelle authentification Xbox avec Proof-of-Possession pour des sessions plus stables et moins de reconnexions
- **Flux OAuth redirect** — connexion Xbox via navigateur (`/auth/xbox/login` → Microsoft → callback) comme alternative au Device Code ; configurable via `LEVELUP_OAUTH_REDIRECT_URI`
- **Auth locale** — mode nom d'utilisateur/mot de passe pour déploiements mono-utilisateur / LAN
- **Inscription par invitation** — nouvelle page `/register` : créez votre compte LevelUp uniquement via un lien d'invitation envoyé par l'administrateur ; les codes expirés ou déjà utilisés sont refusés avec un message clair
- **SISU par défaut & verrouillage d'instance** — le provider SISU est désormais l'auth Xbox par défaut ; l'instance peut être fermée et des contrôles d'ownership par joueur isolent les données de chacun (pas d'accès inter-comptes)
- **Mot de passe opt-in pour re-login rapide** — définissez un mot de passe pour rouvrir vite votre session SSO sans repasser par tout le flux Xbox à chaque fois
- **Bannière de reconnexion & détection de token mort** — une bannière in-app détecte un refresh-token Xbox mort et vous guide pour vous reconnecter avant que le sync ne casse ; le token store est la source unique des identifiants

**Achievements Xbox & événements de match**
- **Sync des achievements Xbox** — vos succès Xbox sont récupérés automatiquement depuis l'API Halo à chaque sync
- **Suivi des achievements** — parcourez votre liste complète de succès Xbox sur la page Carrière : filtrez par débloqué / en cours / non commencé, suivez votre Gamerscore (obtenu vs total) et filtrez par jeu pour le support multi-titres
- **Highlight events** — parseur binaire des films de match pour extraire tous les événements majeurs (medals, clutchs, spawns)
- **Backfill weapon kills** — arme utilisée par frag reconstruite depuis le film (POV ~87 %)
- **Badges Comeback pour coéquipiers** — Remontada / Collapse / Contre-Remontada calculés pour vos co-joueurs synchronisés en même temps que vous
- **Filtre par catégorie de succès** — filtrez vos succès Xbox par Multijoueur / Campagne / Autres, Multijoueur affiché par défaut

**Communauté — Palmarès, Relations & Face-à-face**
- **Season Pass multilingue** — traductions des Battle Pass dans 26 langues, tier images depuis GameCMS
- **Relations** — suivez tous les joueurs que vous avez croisés : stats par joueur, historique de matchs partagés, badges alliance et rivalité, micro-leaderboard de carrière
- **Face-à-face** — page de comparaison 1v1 (ou 1v1v1 en miroir) : opposez deux ou trois joueurs sur les métriques Combat, Précision et Bilan ; badges de rencontre (allié, rival, adversaire coriace) issus de votre historique partagé

**Objectifs & Prestige**
- **Objectifs** — système de défis individuels et d'escouade : fixez des objectifs personnels ou créez des défis d'escouade (collectifs ou compétitifs) sur n'importe quelle métrique Halo avec des fenêtres temporelles, des paliers et des arcs narratifs ; gagnez des Prestige Points (PP) à la complétion ; deux modes d'évaluation (seuil / cumulatif) et deux modes de création (libre / piloté)
- **Leaderboard Prestige** — classement PP dans Palmarès comparant votre score à ceux de votre escouade et de vos relations ; quatre paliers : Normal / Heroic / Legendary / Mythic
- **Arcs narratifs** — regroupez des défis en arcs avec création libre, presets prêts à l'emploi et suppression ; un bonus de complétion d'arc est crédité et affiché à l'étape finale
- **Défis pilotés par le coach** — le mode guidé propose des défis auto-calibrés sur vos axes de performance les plus faibles

**Ascension — suivi de progression & profil de jeu**
- **Dashboard de séries** — séries de victoires, défaites et kills suivies dans le temps, avec vos records personnels all-time mis en avant
- **Records & jalons** — meilleurs scores all-time (meilleur KDA, plus de kills en un match, plus longue série de victoires…) et grille de jalons montrant à quelle distance vous êtes du prochain objectif
- **Radar profil de jeu 6 axes** — forces et faiblesses cartographiées sur six axes : Létalité, Précision, Résilience, Impact Équipe, Survie et Régularité
- **Badge de style** — classification du style de jeu calculée à partir de votre historique (Fragger, Support, Sniper…)
- **Décomposition du rating LUSR** — chaque composante de votre rating visualisée et expliquée pour savoir exactement sur quoi travailler pour progresser
- **Détection de patterns comportementaux** — détection automatique de tilt, fatigue, plateaux d'engagement et plafonds de compétence dans vos récents matchs
- **Patterns contextuels** — comment vos stats évoluent selon le mode, la carte et la composition d'escouade
- **Carte solo vs escouade** — comparaison côte-à-côte de votre style de jeu en solo vs avec des coéquipiers
- **Coach proactif** — moteur d'analyse en tâche de fond qui observe votre progression après chaque sync et envoie des alertes exclusivement positives dans le centre de notifications : nouveaux records personnels, quasi-records, palier LUSR en approche, jalons débloqués, améliorations de stats soutenues et forces contextuelles par carte, mode et type d'escouade
- **Suivi de campagne** — lancez une campagne d'amélioration sur un objectif choisi et suivez votre progression dans le temps, avec un tracker dédié et une modale de démarrage

**Centre de notifications in-app**
- **Centre de notifications** — fil par joueur avec badge non-lus dans la barre de navigation, filtres par catégorie, timeline groupée par jour, actions groupées et rafraîchissement live toutes les 60 secondes ; préférences configurables par joueur dans les Paramètres

**Synchronisation automatique & présence temps réel**
- **Sync 100 % automatique** — finis les `python scripts/sync.py` à lancer à la main : l'app synchronise vos matchs toute seule en arrière-plan, en continu, dès qu'une nouvelle partie est jouée
- **Déclenchement immédiat fin de partie** — dès qu'un joueur termine un match, le watcher récupère les stats sans attendre le prochain tick
- **Présence RTA Xbox + polling Steam** — détection en ligne temps réel pour savoir qui joue et synchroniser au bon moment
- **Scheduler intelligent** — cadence de sync adaptative selon l'activité des joueurs ; pas de requêtes inutiles quand personne ne joue
- **Rafraîchissement autonome des tokens** — plus d'interruptions : les tokens Halo se renouvellent tout seuls en tâche de fond
- **Reconnexion proactive** — gestion du status=3 avec refresh XSTS à la demande, reconnexion automatique au démarrage
- **Sync convergent** — les noms d'assets (cartes, modes, playlists) se résolvent tout seuls pendant le sync, avec un filet hebdomadaire de rafraîchissement du catalogue pour la traîne
- **Déduplication cross-source** — les syncs concurrents d'un même match sont dédupliqués pour ne rien récupérer ni écrire deux fois

**Paramètres & admin**
- **Auto-save des paramètres** — les réglages se sauvegardent immédiatement avec indicateur visuel éphémère
- **Page admin** — UI de supervision (auth provider, état des jobs, privacy)
- **Préférences navigateur** — joueur sélectionné, langue et filtres mémorisés entre sessions
- **API endpoints configurables** — Halo Stats, SPNKr, CMS… tous paramétrables depuis les Paramètres
- **Sauvegarde & restauration automatiques** — snapshots restic de chaque base, avec un onglet dédié dans les Paramètres (déclenchement manuel, statut par base, contrôle d'intégrité informationnel) et restauration à une date donnée
- **Dashboard de monitoring** — supervision admin complète : cycles de sync et sparklines de tendance, convergence, invariants d'intégrité des données, santé des tokens (MSAL/XSTS/Refresh), attribution des appels API Halo par joueur, collecteur d'erreurs récurrentes, logs et performance

**Assets & cartes**
- **Cache-aside des images de cartes** — artworks de maps téléchargés et mis en cache local, plus aucune requête externe répétée
- **CLI `populate-assets`** — commande Go pour pré-télécharger tous les assets (cartes, medals, tiers Battle Pass) avant usage hors-ligne

**Accessibilité des couleurs**
- **Palette adaptée aux daltoniens** — une nouvelle palette Okabe-Ito (conçue en 2008, recommandée universellement) est disponible dans Paramètres → Accessibilité ; elle remplace toutes les couleurs de l'app — graphiques, indicateurs de performance, résultats de match, K/D — par des teintes distinguables en cas de deutéranopie, protanopie et tritanopie
- **Aperçu en direct** — la palette bascule instantanément sur toute l'app sans rechargement de page ; un aperçu en pastilles permet de comparer avant de valider
- **Préférence persistante** — votre choix est sauvegardé dans le navigateur et restauré automatiquement à chaque visite

**Page Sessions repensée**
- **Graphes enrichis** — F/D/A par match et par minute, score de performance par tier, radar F/D/A, nuage TC/RD et engagement par match, avec axes explicites et bandes de sous-palier
- **Drawer de comparaison A/B** — choisissez deux sessions et comparez-les côte à côte, avec des échelles partagées sur tous les graphes
- **Métriques en vue solo** — Taux de victoire, KDR, kills/match, précision moyenne et delta de rang affichés directement en vue simple
- **Delta de rang par match** — mouvement LUSR/CSR affiché match par match, avec une fenêtre de session adaptative

**Explorer — profils de combat & rivalités**
- **Profil de combat de n'importe quel joueur en live** — consultez le profil de combat récent d'un joueur non suivi en live (lecture seule, cache court), avec rang de carrière et grade Spartan
- **Dominance & rencontres** — métriques de dominance et rencontres issues de l'historique partagé (allié / rival / adversaire) affichées par joueur
- **Export CSV** — exportez le tableau de matchs filtré en un clic
- **Filtres en cascade** — cinq dimensions de filtre dont les options disponibles s'ajustent au fur et à mesure que vous affinez les autres
- **Matchs par saison** — barres de matchs par saison avec un badge de rang CSR
- **Briefing de recherche** — un récapitulatif compact au-dessus des résultats : matchs, taux de victoire, FDA et performance (affichés en plus bas · moyen · plus haut), temps total et pics ; répartitions par carte / mode / sélection / contexte ; progression de classement par sélection ; meilleures séries et moments forts — chaque bloc avec un tooltip de légende
- **Tableau triable & mise en valeur des extrêmes** — cliquez sur l'en-tête d'une colonne numérique pour trier l'ensemble des résultats ; les 10 % meilleures et pires valeurs de chaque colonne clé sont surlignées pour repérer d'un coup d'œil vos meilleurs et pires matchs

**Classé (CSR)**
- **CSR par match & par playlist** — CSR capturé pour chaque match classé et pour chaque playlist classée active
- **Sélecteur de saison CSR** — basculez entre les saisons CSR disponibles ; les saisons passées peuvent être backfillées
- **Seuils de placement dynamiques** — le nombre de matchs de placement est résolu par saison
- **CSR des coéquipiers automatique** — le CSR de chaque co-joueur enregistré est récupéré et distribué lors d'un sync classé
- **Référence autoritative des playlists classées** — le statut classé est lu depuis une référence stable au lieu d'être deviné depuis les matchs

**Classement mondial**
- **Classement CSR mondial** — un classement CSR mondial scrapé depuis Halo Waypoint, enrichi de stats natives par joueur (KDA, précision, dégâts) sur plusieurs saisons
- **Tendance inter-saison** — un indicateur coloré montre le mouvement de chaque joueur par rapport à la saison précédente
- **Joueurs locaux en avant** — vos joueurs suivis sont toujours remontés en tête

**Coach d'escouade**
- **Orientation d'escouade** — le coach affiche le cap actuel de l'escouade et biaise le pool de défis vers vos axes de performance les plus faibles
- **Carte « Cap du moment »** — une CoachFocusCard met en avant la seule chose la plus utile à travailler ensuite, avec un signal soft-négatif qui reste encourageant

**Précision du rating (LUSR v2)**
- **Moteur de rating refondu** — un nouveau modèle TrueSkill2 (graphe de facteurs + expectation propagation) avec pondération par temps joué, prise en compte des abandons, probabilité de victoire pré-match et protections anti-volatilité à l'affichage, pour que votre rating bouge pour les bonnes raisons

**v6.5 — Heatmap escouade & paramètres fiabilisés**
- **Heatmap d'intensité par joueur** (Teammates) — nouvelle visualisation : heatmap match × phase (début/milieu/fin) pour chaque membre de l'escouade. Voir qui frappe tôt, qui accélère en fin de match. Toggle pour afficher tous ensemble ou joueur par joueur
- **Notifications Discord séparées** — les alertes sync et backfill ont maintenant chacune leur propre toggle ; désactiver l'une n'affecte pas l'autre
- **Paramètres plus robustes** — les réglages sont écrits de façon sécurisée (écriture atomique + sauvegarde automatique) ; le fichier ne peut plus se corrompre en cas de crash ou d'arrêt forcé
- **Corrections** — les records (meilleure performance) ne s'affichent plus par défaut quand ils avaient été désactivés

**v6.4 — Filtres médias, CSR escouade & aides à la lecture**
- **Filtres de la médiathèque** — filtrez vos clips et screenshots par propriétaire (mes captures / coéquipiers / sans match associé), carte, mode, résultat (victoire / défaite…) et contexte solo vs escouade. Triez par date, carte, mode ou résultat en un clic
- **Aides à la lecture** — une case à cocher dans la barre latérale affiche ou masque les ~45 cartouches d'explication sur chaque page ; désactivable pour une interface plus épurée
- **Récapitulatif carrière redessiné** — 8 cartes compactes côte à côte : Matchs, Durée totale, Frags, Morts, Assists, Précision, Temps en vie, Résultats. Chaque carte compare votre valeur à votre moyenne historique (code couleur vert/or/rouge à ±8 %)
- **Win/Loss intégré dans Timeseries** — la page Win/Loss devient un onglet dans Timeseries ; onglets renommés : Résumé · Cartes & Modes · Progression · Avancé
- **CSR des coéquipiers automatique** — lors d'un sync sur un match classé, le rang de tous les co-joueurs enregistrés est récupéré et distribué automatiquement — plus besoin que chacun synchronise son propre compte
- **Badges Remontada/Collapse pour les coéquipiers** — calculés pour vos co-joueurs synchronisés en même temps que vous
- **Panneau de légende fixe** (Teammates) — un panneau flottant affiche la couleur de chaque membre de l'escouade pendant tout votre défilement dans la section squad
- **Préférences mémorisées entre sessions** — le joueur sélectionné et la langue sont mémorisés dans le navigateur ; les filtres survivent aux mises à jour

**v6.3 — Noms localisés, records escouade & détails médailles**
- **Cartes et modes dans votre langue** — noms de cartes, playlists et modes de jeu en français (ou anglais) sur toutes les pages : filtres, tableaux, graphiques et histogramme de winrate
- **Description des médailles au survol** — survolez une médaille dans le scoreboard ou la section Citations pour lire sa description
- **Records all-time de l'escouade** — la page Teammates affiche les meilleurs records en carrière pour chaque membre (K/D, kills, séries…) avec annotations colorées par joueur et vue détaillée par carte
- **Badge Top Killer** — affiché sur la timeline Impact pour le premier joueur à atteindre 10 kills dans le match
- **Histogramme temps de premier kill/mort revu** — graphique en papillon miroir avec intervalles de 15 secondes et temps réel de jeu (décompte pré-partie soustrait)
- **Dernier match amélioré** — carte et mode fusionnés ; les cartes MMR, Kills et Deaths affichent aussi le score équipe adverse avec un écart coloré ; le score de performance apparaît directement à côté du rating
- **Médailles et citations en grille 4 colonnes** — scoreboard plus lisible ; armes en grille 2 colonnes avec bonne proportion de miniatures
- **Recherche partielle par ID de match** (Explorer) — tapez 3+ caractères d'un ID de match pour filtrer instantanément la liste
- **Histogramme de cadence de kills** — nouveau graphique (onglet Combat) : kills par intervalles de 15 secondes pour vous et les ennemis, avec moyenne mobile par équipe
- **Heatmap d'intensité de match** — visualise la densité de kills par phase sur l'ensemble de vos matchs
- **Auto-indexation de la médiathèque** — vos clips sont re-scannés automatiquement en arrière-plan après chaque sync
- **Corrections** — citation Spartan Carnage corrigée ; noms corrects dans les notifications Discord ; calendar de filtres avec navigation libre entre les années

**v6.2 — Badges Comeback & vue escouade unifiée**
- **Badges Remontada / Collapse / Contre-Remontada** — l'app détecte les scénarios de comeback dans votre historique : *Remontada* (vous étiez perdants à mi-match et vous avez gagné), *Collapse* (vous meniez et avez perdu), *Contre-Remontada* (vous avez stoppé le comeback adverse)
- **Vue escouade unifiée** — les vues 1-vs-1 et escouade fusionnent ; vous obtenez les mêmes graphiques riches pour 1, 2 ou 3 amis
- **Graphique Kills ↑ / Morts ↓** — kills et morts fusionnés en un seul graphique miroir par membre, pour comparer les arcs K/D d'un coup d'œil
- **Noms de modes cohérents** — les libellés de modes de jeu sont désormais homogènes sur toutes les pages et tous les graphiques

**v6.1 — Sync plus rapide, bugs corrigés**
- **Sync ~30–40 % plus rapide** — chaque synchronisation se termine nettement plus vite
- **Noms de rangs corrects** — le rang affiché correspond désormais au vrai palier (ex. « Lance Corporal Diamond 1 »)
- Corrections : scores de performance et vues matérialisées toujours à jour après sync
