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

Au user seul : la validation des maquettes du jalon 2, la fusion dans `main`.

## Jalon 1 : corrections sans choix de design

Quatre pistes parallèles, agents Sonnet, aucune dépendance entre elles. Effort : moyen par piste.
Chaque agent commence par localiser l'item sur pièces et note toute découverte hors périmètre en bas
de ce fichier, sans la corriger.

### Piste A : fil et frise du rejeu

- [ ] A1 La liste du filtre du fil n'est plus coupée par le cadre de la carte.
- [ ] A2 La zone nommée apparaît juste après le chrono sur les lignes d'élimination ; diagnostiquer
      pourquoi elle est absente, sur un match d'une carte à zones.
- [ ] A3 Les pseudos ne sont tronqués que si la place manque réellement.
- [ ] A4 Infobulles des lignes du fil ramenées à une phrase (D-15).
- [ ] A5 Lignes d'objectif : le symbole de l'objectif après le pseudo.
- [ ] A6 Lignes de réplique : plus de symbole de bulle de discussion, le symbole de son reste.
- [ ] A7 Symbole de tir à la tête ou de frag parfait juste après l'arme, à la couleur de l'icône d'arme.
- [ ] A8 Frise : médailles agrandies jusqu'à être reconnaissables.

### Piste B : barre de lecture, cadres et carte

- [ ] B1 Rond de la barre de lecture centré sur la barre dans le cadre large.
- [ ] B2 Infobulle de la lecture automatique en une phrase (D-15).
- [ ] B3 Bouton « plan tourné » retiré avec son code et ses tests (D-2) ; vérifier que le réglage
      d'orientation offre bien Auto et les quatre angles.
- [ ] B4 Rotation automatique : diagnostiquer pourquoi elle ne semble pas agir (carte allongée,
      fenêtre large), corriger si c'est un défaut, sinon écrire la cause en découverte.
- [ ] B5 Repli des pistes : la carte et les commandes s'ajustent par une transition douce.
- [ ] B6 Un seul cadre large « Cinéma » (D-1) : l'autre cadre, son raccourci, son icône et ses
      textes sont supprimés ; les réglages enregistrés sur l'ancien cadre retombent sur « Cinéma ».
- [ ] B7 Interrupteurs « Traits du relief » et « Plan des murs » retirés du rejeu et de la Tactique
      (D-7), réglages enregistrés ignorés sans erreur.
- [ ] B8 Lien « Fiche » de l'en-tête (il mène à la page du match) : renommé « Page du match », au style des boutons
      de l'application.

### Piste C : fiche détaillée du joueur

- [ ] C1 « Lancers de grenades » (D-12), en français et en anglais.
- [ ] C2 Antagonistes : le texte passe sur plusieurs lignes au lieu de recouvrir les libellés ; la
      section descend après celle de l'usage des armes.
- [ ] C3 Barre composite des éliminations par arme supprimée, avec son code.
- [ ] C4 Bouton Échap masqué.
- [ ] C5 Ramassages : la ligne Équipement toujours présente, à 0 sans ramassage.
- [ ] C6 Toutes les sections toujours affichées, avec un texte dans un cadre pointillé quand elles
      sont vides.
- [ ] C7 Le contour du joueur choisi n'est plus masqué à gauche quand il est le premier.
- [ ] C8 Médailles : diagnostiquer leur absence dans la fiche ; les afficher si la donnée est servie,
      sinon écrire la cause en découverte.
- [ ] C9 La rangée du nom du joueur et de l'équipe reste collée en haut au défilement.

### Piste D : autres pages

- [ ] D1 Tendances : « Façon de jouer » devient « Style ».
- [ ] D2 Escouade, Appui : mentions « prépare le frag » et « conclut le frag » retirées.
- [ ] D3 Escouade : « Mainmise, match par match » devient « Mainmise », sur la même rangée que
      « Engagement équipe ».
- [ ] D4 Escouade : la barre des onglets revient sous la barre des indicateurs et des objectifs.
- [ ] D5 Escouade, Rôles de portée : diagnostiquer les deux premiers matchs vides, corriger si défaut.
- [ ] D6 Escouade, Rang et MMR d'équipe : une courbe par joueur.
- [ ] D7 Escouade, distance au coéquipier le plus proche : titre court, texte rouge hors des cases,
      un clic sur un nom de la légende masque tout ce qui appartient au joueur.
- [ ] D8 Tactique : conseils au-dessus de la barre d'onglets ; une seule infobulle pour les calques
      sans hauteur (D-9).
- [ ] D9 Carrière : « Joueurs les plus croisés » et « Rivalités » dans la norme de l'application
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

- [ ] M1 Fiches de joueur : un seul style dans le Standard et le Cinéma, effets refaits sans
      débordement, paquetage qui ne désaligne plus, icônes alignées avec le nom, boutons Suivre et
      Masquer qui ne recouvrent rien.
- [ ] M2 Panneau des réglages : D-3, D-4, D-5, D-11, D-13, D-14 ; réglages retrouvables (zones
      nommées, probabilité de réapparition, tueur) ; panneau qui survole les fiches et le fil ;
      barre du bas qui ne recouvre rien ; curseur d'étage toujours visible.
- [ ] M3 Fiche détaillée : boutons plus légers, couleurs (D-8), santé et bouclier aux couleurs des
      fiches, inventaire.
- [ ] M4 Bulles de réplique et étiquettes d'élimination sur la carte, sans chevauchement de noms.
- [ ] M5 Caméra et point de vue (D-6).
- [x] M6 Relations par jour et moment : maquette validée le 29/11 (D-10).

## Jalon 3 : code des maquettes validées

Détaillé item par item à la validation de chaque maquette. Y entrent aussi : la rationalisation des
réglages de la Tactique sur le modèle de M2, son mode plein cadre, et la lenteur du changement de
fond ou d'étage (à mesurer avant tout correctif).

## Découvertes

(vide)
