# Plan : retours à l'écran du 29 novembre (8.3.0)

Objectif : traiter les retours du user sur la 8.3.0 (rejeu, Escouade, Tendances, Tactique, Carrière,
Relations). Critère de succès : chaque retour a un item statué, les lignes « problème » de l'artefact
des vérifications repassent « à faire » avec le correctif décrit, CI verte sur `release/v8.3.0`.

- Source des retours : le fichier de retours du user du 29/11, reporté dans la collection `verifs`
  de l'artefact des vérifications (19 lignes « problème », notes « Retours du 29/11 »).
- Contrat d'exécution : skill `plan-execution` + `levelup-plan`. Statuts : `[x]` fait, `[~]` couvert
  ailleurs (référence), `[!]` non traité (justification). Aucune case vide à la clôture.
- Branches : une branche par piste, `fix/retours-1129-<piste>`, depuis `release/v8.3.0`, un worktree
  par agent sous le dossier parent du dépôt, sans jonction vers `data/`. Intégration dans
  `release/v8.3.0`. `main` reste le geste du user.
- Reprise de session : lire les cases de ce fichier, puis `git log --oneline -15` sur la release.

## Décisions

Tranchées par le user le 29/11 (« ok avec tes recos »), sauf mention.

- D-1 Un seul cadre large : il s'appelle « Cinéma » et prend le comportement du Plein cadre (carte sur
  toute la fenêtre, barre fine posée dessus). L'autre disparaît.
- D-2 Le bouton « plan tourné » de la barre est retiré. L'orientation se règle dans le réglage
  d'orientation existant (Auto, 0°, 90°, 180°, 270°) ; aucun réglage neuf.
- D-3 Le bouton des réglages est une icône seule, avec un point quand les réglages diffèrent de la vue
  enregistrée. La mention « modifié » disparaît. La sauvegarde est une icône, active seulement s'il y
  a une différence.
- D-4 Répliques : un seul bloc de réglages, trois interrupteurs (bulles, fil, voix).
- D-5 « Mes vues » : un menu en tête du panneau, plus une section parmi les réglages.
- D-6 Caméra : le bouton caméra ne propose que « Suivre ». Le point de vue se prend depuis la fiche
  du joueur.
- D-7 Les interrupteurs « Traits du relief » et « Plan des murs » sont retirés, dans le rejeu et la
  Tactique. Traits toujours actifs sur le Relief ; murs toujours tracés sur le Rendu.
- D-8 Couleurs vert / rouge / bleu de la fiche détaillée : seulement sur les paires opposées.
- D-9 Tactique : une seule infobulle, près du choix d'étage, pour les calques qui ne portent pas la
  hauteur.
- D-10 Relations « par jour et moment » : maquette validée le 29/11 avec quatre moments (matin, après-midi, soir, nuit de minuit à 6 h rattachée au jour d'avant), vue par défaut ; le code
  part après la 8.3.0 (entrée au backlog).
- D-11 Le filtre du fil devient des cases à cocher, réglées dans le fil lui-même et plus dans le
  panneau des réglages.
- D-12 « Lancers amorcés » devient « Lancers de grenades » (user, 29/11).
- D-13 Le curseur de volume sort du panneau des réglages ; celui de la barre de lecture reste.
- D-14 Un réglage indisponible est grisé avec une infobulle, jamais remplacé par un texte ni masqué.
- D-15 Une infobulle tient en une phrase courte.

- D-16 (user, 29/11) Chaque fond de carte ne garde que ce qui lui est propre : plus de plan des murs tracé
  par-dessus le Rendu ni le Relief, dans les trois vues. Remplace la fin de D-7.
- D-17 (user, 29/11) Le réglage « Barre de lecture fine » est retiré ; le Cinéma garde la barre posée sur le plan.
- D-18 (user, 29/11) Panneau des réglages : maquette `maquette_reglages_v2` validée telle quelle (menu des vues
  dans le panneau, recherche, réglages grisés, quatre interrupteurs de répliques sans choix des familles,
  « Non identifiés » retiré, une règle unique pour les réglages enfants, le clic en dehors ne ferme pas le panneau).
- D-19 (user, 29/11) Fiches de joueur : maquette `maquette_fiches_joueur` validée (une seule fiche, barres
  pleine largeur, effets d'origine posés sur le bord, objectif porté en simple icône, aucune pilule d'état) ;
  couleurs des camps selon la palette de l'utilisateur ; règle des places inchangée.
- D-20 (user, 29/11) Rôles de portée : un rôle dès le premier match assez fourni, fenêtre de 5 matchs au plus.
- D-21 (user, 29/11) Le lien de l'en-tête s'appelle « Détails du match ».
- D-22 Fil sans zones nommées sur la carte : aucune colonne réservée (comportement déjà en place, à vérifier à l'écran).

Au user seul : la validation des maquettes du jalon 2, la fusion dans `main`.

## Jalon 1 : corrections sans choix de design

Quatre pistes parallèles, agents Sonnet, aucune dépendance entre elles. Effort : moyen par piste.
Chaque agent commence par localiser l'item sur pièces et note toute découverte hors périmètre en bas
de ce fichier, sans la corriger.

### Piste A : fil et frise du rejeu

- [x] A1 La liste du filtre du fil n'est plus coupée par le cadre de la carte.
- [!] A2 La zone nommée apparaît juste après le chrono sur les lignes d'élimination ; diagnostiquer
      pourquoi elle est absente, sur un match d'une carte à zones.
- [x] A3 Les pseudos ne sont tronqués que si la place manque réellement.
- [x] A4 Infobulles des lignes du fil ramenées à une phrase (D-15).
- [x] A5 Lignes d'objectif : le symbole de l'objectif après le pseudo.
- [x] A6 Lignes de réplique : plus de symbole de bulle de discussion, le symbole de son reste.
- [x] A7 Symbole de tir à la tête ou de frag parfait juste après l'arme, à la couleur de l'icône d'arme.
- [x] A8 Frise : médailles agrandies jusqu'à être reconnaissables.

### Piste B : barre de lecture, cadres et carte

- [x] B1 Rond de la barre de lecture centré sur la barre dans le cadre large.
- [x] B2 Infobulle de la lecture automatique en une phrase (D-15).
- [x] B3 Bouton « plan tourné » retiré avec son code et ses tests (D-2) ; vérifier que le réglage
      d'orientation offre bien Auto et les quatre angles.
- [x] B4 Rotation automatique : diagnostiquer pourquoi elle ne semble pas agir (carte allongée,
      fenêtre large), corriger si c'est un défaut, sinon écrire la cause en découverte.
- [x] B5 Repli des pistes : la carte et les commandes s'ajustent par une transition douce.
- [x] B6 Un seul cadre large « Cinéma » (D-1) : l'autre cadre, son raccourci, son icône et ses
      textes sont supprimés ; les réglages enregistrés sur l'ancien cadre retombent sur « Cinéma ».
- [x] B7 Interrupteurs « Traits du relief » et « Plan des murs » retirés du rejeu et de la Tactique
      (D-7), réglages enregistrés ignorés sans erreur.
- [x] B8 Lien « Fiche » de l'en-tête (il mène à la page du match) : renommé « Détails du match » (user, 29/11), au style des boutons
      de l'application.

### Piste C : fiche détaillée du joueur

- [x] C1 « Lancers de grenades » (D-12), en français et en anglais.
- [x] C2 Antagonistes : le texte passe sur plusieurs lignes au lieu de recouvrir les libellés ; la
      section descend après celle de l'usage des armes.
- [x] C3 Barre composite des éliminations par arme supprimée, avec son code.
- [x] C4 Bouton Échap masqué.
- [x] C5 Ramassages : la ligne Équipement toujours présente, à 0 sans ramassage.
- [x] C6 Toutes les sections toujours affichées, avec un texte dans un cadre pointillé quand elles
      sont vides.
- [x] C7 Le contour du joueur choisi n'est plus masqué à gauche quand il est le premier.
- [x] C8 Médailles : diagnostiquer leur absence dans la fiche ; les afficher si la donnée est servie,
      sinon écrire la cause en découverte.
- [x] C9 La rangée du nom du joueur et de l'équipe reste collée en haut au défilement.

### Piste D : autres pages

- [x] D1 Tendances : « Façon de jouer » devient « Style ».
- [x] D2 Escouade, Appui : mentions « prépare le frag » et « conclut le frag » retirées.
- [x] D3 Escouade : « Mainmise, match par match » devient « Mainmise », sur la même rangée que
      « Engagement équipe ».
- [x] D4 Escouade : la barre des onglets revient sous la barre des indicateurs et des objectifs.
- [x] D5 Escouade, Rôles de portée : diagnostiquer les deux premiers matchs vides, corriger si défaut.
- [!] D6 Escouade, Rang et MMR d'équipe : une courbe par joueur.
- [x] D7 Escouade, distance au coéquipier le plus proche : titre court, texte rouge hors des cases,
      un clic sur un nom de la légende masque tout ce qui appartient au joueur.
- [x] D8 Tactique : conseils au-dessus de la barre d'onglets ; une seule infobulle pour les calques
      sans hauteur (D-9).
- [x] D9 Carrière : « Joueurs les plus croisés » et « Rivalités » dans la norme de l'application
      (titre neutre, (i), tableau pleine largeur).

### Gate du jalon 1

Par agent, dans son worktree (`apps/web`) : `npx tsc -b --noEmit`, `npx vitest run <dossiers touchés>
--maxWorkers=2`, `npx vitest run guard --maxWorkers=2`, `node tools/lint-cross-feature-imports.mjs`.
Piste D si du Go est touché : `go test` des paquets touchés et `go test ./contracttest/...
./internal/archlint/...`.
Pilote, avant chaque fusion de piste : gardes du front, contrat Go, tests supprimés retirés de la
référence. Après la dernière fusion : `npx vitest run` complet une fois, poussée, lecture de la CI.
Revue adversariale : une ronde Sonnet sur le diff cumulé du jalon.

## Jalon 2 : maquettes (pilote, validation du user avant tout code)

Prototypes interactifs, au plus près de l'application.

- [x] M1 Fiches de joueur : un seul style dans le Standard et le Cinéma, effets refaits sans
      débordement, paquetage qui ne désaligne plus, icônes alignées avec le nom, boutons Suivre et
      Masquer qui ne recouvrent rien.
- [x] M2 Panneau des réglages : D-3, D-4, D-5, D-11, D-13, D-14 ; réglages retrouvables (zones
      nommées, probabilité de réapparition, tueur) ; panneau qui survole les fiches et le fil ;
      barre du bas qui ne recouvre rien ; curseur d'étage toujours visible.
- [x] M3 Fiche détaillée : boutons plus légers, couleurs (D-8), santé et bouclier aux couleurs des
      fiches, inventaire.
- [x] M4 Bulles de réplique et étiquettes d'élimination sur la carte, sans chevauchement de noms.
- [~] M5 (jointe à M3) Caméra et point de vue (D-6).
- [x] M6 Relations par jour et moment : maquette validée le 29/11 (D-10).

## Jalon 3 : code des maquettes validées

- [x] E1 Plan des murs retiré des trois vues (D-16). Découverte : le champ `plan` du sidecar reste servi par le
      serveur sans lecteur web ; son retrait côté Go est à décider.
- [x] E2 Réglage « Barre de lecture fine » retiré (D-17).
- [x] F Code des fiches de joueur (D-19), d'après la maquette.
- [x] G Code du panneau des réglages (D-18), d'après la maquette, après E.
- [x] H Code de la fiche détaillée et de la caméra, après validation de sa maquette.
- [x] I Code des bulles et étiquettes sur la carte, après validation de sa maquette. Découverte de la maquette :
      le voile de la mise en valeur d'un frag se referme là où les deux trous se recouvrent (mêlée).

Détaillé item par item à la validation de chaque maquette. Y entrent aussi : la rationalisation des
réglages de la Tactique sur le modèle de M2, son mode plein cadre, et la lenteur du changement de
fond ou d'étage (à mesurer avant tout correctif).

- [x] J Page Tactique : panneau de réglages unique, plein cadre à colonne repliable, état d'attente, cadre du
      fond mémoïsé (maquette `maquette_tactique`). Briques du panneau mises en commun (`components/settings-panel/`).
- [x] K Libellés de probabilité de réapparition et étiquettes des flèches de bord placés par la planche commune.

Clôture du 30/11 : jalons 1 à 3 fusionnés dans `release/v8.3.0`, suite web complète verte avant chaque poussée,
une ronde de revue adversariale par jalon (aucun P0 ; P1 corrigés : stabilité du placement des écrits, remise à
zéro de la Tactique qui écrasait des réglages partagés). Restent au user : les vérifications à l'écran.

## Découvertes du jalon 3 (notées au backlog le 30/11)

- Lenteur des fonds : le recalcul d'ombrage inutile du moteur du relief (carte tournée, étage choisi) et le
  démarrage du worker attendent une mesure en navigateur, sur une version de production.
- Champ `plan` du sidecar des fonds : toujours servi par le serveur, sans lecteur web.
- Placement des écrits : en foule très dense, clignotements résiduels de 6 à 9 images quand deux pions se croisent vite.
- Fiches de joueur : calcul de la mesure précédente de vitalité à borner ; la Grande bataille reste à 12 mini-fiches
  par camp.
- Fichiers au-delà de 500 lignes allongés ou non réduits : `ReplayCanvas.tsx`, `vehiclesPaint.ts`,
  `i18n/i18nContract.ts`, `ReplayRosterColumn.test.tsx`.
- Tests : `TestProviders` recrée le client de requêtes à chaque rendu ; `ReliefPills` ne sert plus que
  « Occupation du terrain ».
- Fil : colonne des médailles trop étroite pour une médaille sans image ou un « +N » à deux chiffres.

## Découvertes et items non traités (jalon 1, fusionné le 29/11)

- A2 [!] La colonne du lieu existe et suit le chrono ; elle manque sur une carte sans zones nommées et reste vide
  quand la victime n'a pas de position. Le lieu est celui de la victime. Il faut le match du user pour conclure.
- B4 Aucun défaut dans la règle : un choix « 0° » retenu pour la carte (l'ancien bouton l'écrivait) bloque l'Auto ;
  le réglage « Auto » la rétablit. Une carte plus large que haute ne tourne jamais.
- C8 Les rejeux portent leurs médailles (contrôlé sur un rejeu du poste) ; la section ne s'écrivait que si le joueur
  en avait déjà une à l'instant lu. Elle est maintenant toujours écrite.
- D5 Le rôle se lisait sur une fenêtre pleine de 5 matchs, les 4 premiers restaient vides. Décision du user
  (29/11) : un rôle dès le premier match assez fourni, sur une fenêtre de 5 matchs au plus.
- D6 [!] Le rang par joueur est déjà tracé quand il est servi ; le MMR servi est celui de l'équipe. Un MMR par
  joueur demande un champ serveur : non retenu sans demande du user.
- B6 Le lien « Détails du match » n'existe pas dans le cadre Cinéma (l'ancien Plein cadre n'en avait pas) : ligne
  dans l'artefact des vérifications.
- B7 Les murs restent tracés sur le Relief comme sur le Rendu : ligne dans l'artefact des vérifications.
- D4 La barre d'onglets de l'Escouade n'est plus collée en haut au défilement, et elle est absente pendant le
  chargement de la page.
- Revue (une ronde, aucun P0 ni P1). Corrigé : retour du focus après Tab dans le filtre du fil. À noter au backlog :
  colonne des médailles du fil trop étroite pour une médaille sans image ou un « +N » à deux chiffres ;
  `ReplayCanvas.tsx` et `ReplayTimelineTracks.tsx` au-delà de 500 lignes, allongés par ce jalon ; clés de
  stockage `replay-relief-lines.*` et `replay-show-wall-plan` restées dans le navigateur sans lecteur ; noms
  `thinBarAtFullFrame` gardés pour ne pas perdre la préférence ; la fonction des gestes de la fiche proche du
  plafond de complexité.
- Entrées du backlog et du journal : à écrire dès que le dossier de la branche de version n'a plus de travail non
  commité d'autres sessions sur ces deux fichiers.
