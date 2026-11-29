# Maquette des fiches de joueur du rejeu : version finale

Maquette : `index.html` (autonome). Il ne reste qu'une fiche, en trois formes : ligne (Standard), tuile (Cinéma) et mini (12 contre 12).
- Géométrie : celle de C2.
- Effets : ceux de C2 bis, sauf l'objectif porté, rendu comme dans C2 (icône dans sa cellule, sans filigrane).
- Commandes conservées : Standard / Cinéma, écran du Cinéma (1440 / 1920 px), formats de match, lecture, déclencheurs, thème, mouvement réduit, et un sélecteur « Palette » qui reprend les quatre palettes d'accessibilité de l'app.
- Une légende repliable, « Dans l'app aujourd'hui » / « Retenu », reprend le tableau ci-dessous.

## Décisions appliquées

1. Effets de C2 bis, objectif en C2 : le drapeau est une icône dans sa cellule réservée, au bout des armes.
2. Une seule fiche : le sélecteur de variante et la vue « Comparer » sont retirés.
3. Couleur des camps : `--camp-a` et `--camp-e` ne lisent que `--ac-team-ally` et `--ac-team-enemy`. Ces deux jetons sont définis par palette, aux valeurs de `apps/web/src/lib/accessibility/palettes/*.ts` :

   | Palette (libellé de l'app) | Allié | Adverse |
   |---|---|---|
   | Standard (défaut) | `#3B82F6` | `#EF4444` |
   | Okabe-Ito (daltonisme) | `#0072B2` | `#D55E00` |
   | Cividis (séquentiel CVD) | `#0072B2` | `#D55E00` |
   | Tol Bright (catégoriel) | `#4477AA` | `#EE6677` |

   Les autres jetons lus par la fiche suivent aussi la palette : `info`, `success`, `destructive`, `legendary`, `warning`, `bonus`, `stat-kills`, `stat-deaths`, `stat-assists`. Les libellés viennent de `features/settings/i18n/fr.ts`. La palette Spartan existe dans le dossier, mais elle n'est pas proposée par le sélecteur de l'app (`app/providers/palette-picker.ts`) : elle n'est pas reprise.
4. Règle des places, celle de `model/seatLogic.ts` et `seatWaitingReading` (`model/playerCardReadings.ts`). Un parti n'est jamais affiché.
   - Sa place reste, tiretée, à la même taille : « Place libre », sans nom (texte de `seatVacant`).
   - Un occupant sans corps : son nom et « Pas encore apparu » (`seatNotSpawned`). Les infobulles sont celles de l'app.
   - Ni vitalité, ni armes, ni compteurs, ni actions sur ces places.
   - Le déclencheur « Départ et remplacement » joue : départ, place libre pendant 2,5 s, un bot nommé « Pas encore apparu » pendant 1,5 s, puis son apparition. La séquence de lecture le fait à 15 s.
   - Une fiche ouverte ou un suivi caméra sur le partant se ferment.
   - Le traitement « nom éteint + a quitté la partie » est retiré.

## Légende des effets

| État | Dans l'app aujourd'hui | Retenu |
|---|---|---|
| Surbouclier | Cadre doré 2 px à l'intérieur (`legendary`) + halo 10 px à 60 %, fixe | Cadre doré 2 px sur le bord + halo 10 px à 60 % ; couche dorée sur la barre de bouclier ; icône dorée à la place de l'équipement |
| Camouflage | Verre : flou 6 px, voile 12 %, deux reflets à 115°, liseré, filet clair en haut ; fixe | Même verre dans le fond, sous le contenu ; pointillés décollés de 3 px ; bouclier évidé ; icône à la place de l'équipement |
| Coup fatal, mort | Fond qui clignote rouge 42 % / 10 %, 3 × 0,62 s ; puis teinte rouge 6 %, bordure rouge 28 %, encadré « Éliminé » | Même clignotement + anneau rouge synchronisé hors du bord ; même teinte et même bordure ; « Réapparition dans N s » à la place des barres |
| Réapparition | Éclat vert 52 % qui s'éteint en 1,2 s | Même éclat + anneau vert qui s'éteint sur 1,2 s + barres qui se remplissent en 0,9 s |
| Champ de réparation | Cadre vert 2 px à l'intérieur + halo 8 px à 45 % ; trois croix qui montent par-dessus le contenu (2,4 s) | Cadre vert 2 px sur le bord + halo 8 px à 45 % ; santé qui pulse (1,2 s) ; croix dans la colonne des actions |
| Écran occultant | Flou 3 px, voile sombre 14 %, cadre sombre 2 px ; nuage et trois éclairs bleus par-dessus le contenu (2,6 s ; décalages 0 / 1,3 / 2,05 s) | Voile 14 % ; cadre sombre sur le bord extérieur, qui s'éclaire en bleu aux trois instants des éclairs ; barres qui vacillent (1,3 s) |
| Capteur adverse | Tirets rouges 1,5 px, battement 0,95 à 0,35 en 1,8 s (révélation 41,7 %) | Mêmes tirets et même battement, décollés de 3 px |
| Translocation | Lumière `bonus` puis `warning` qui tourne sur la bordure, 0,9 s par tour, éteinte en 1,2 s | Même lumière sur un anneau dans l'ourlet, à 5 px du bord |
| Porteur d'objectif | Filigrane du drapeau 34 px, `extreme` à 22 %, derrière le contenu | Icône du drapeau (`legendary`) dans sa cellule ; pas de filigrane |
| Permutation d'arme | Vignette entrante qui glisse de la largeur de sa cellule, 0,34 s | Inchangé |
| Grenade lancée | Badge qui naît (0,55 vers 1), 0,18 s | L'icône de grenade naît de la même façon, 0,18 s |
| Dégâts, bouclier brisé, recharge | Rien sur la fiche, la barre change seule | Halo rouge 0,45 s ; flash de la barre au bris ; pulsation pendant la recharge ; trace des dégâts récents |
| Fiche ouverte | Bordure à l'encre de texte + voile 10 % | Inchangé |
| Joueur suivi (caméra) | Bordure `ring` | Bordure `ring` (même sélectionné) + bouton « Suivre » affiché actif ; pas de soulignement ; infobulle « La caméra suit ce joueur. » |
| Joueur au point de vue | Mention « point de vue » écrite après le nom, sur la ligne | Pas de bordure. Option 1, viseur : cadre à quatre coins de 10 px, encre `foreground`, devant le nom, dans une place réservée chez tous les joueurs. Option 2, pastille évidée : la pastille de camp devient un anneau de 1,5 px, sans place en plus. Infobulle « Le match est lu du côté de ce joueur. » Les deux états ensemble : bordure et marque. |
| Parti, remplaçant | Règle des places | Inchangé, à la géométrie de la fiche |

## Pour le codage

### Composants à remplacer ou modifier (`apps/web/src/features/match-replay`)

Remplacés par une seule fiche en trois formes (même squelette, gabarit par forme) :
- `ui/ReplayRosterRow.tsx` : la ligne du Standard. `ReplayRosterWaitingRow` devient la place en attente de la même fiche.
- `ui/ReplayPlayerCard.tsx` : la tuile du Cinéma. `TileFrame` et `ReplaySeatWaiting` sont à réécrire ; les boutons quittent `ACTIONS_PLACE` (position absolue) pour une colonne réservée.
- `ui/ReplayCompactCard.tsx` : la mini-fiche du 12 contre 12, dans ses deux emplois (paires dans la colonne, piles de deux dans la rangée).

Supprimé :
- `ui/ReplayRosterRowDetail.tsx` (dépli du joueur suivi) et `COTES_DEPLI_LIGNE`, avec leurs tests. Le paquetage complet reste dans la fiche détaillée.

Modifiés :
- `model/cardGabarit.ts` : `GABARIT_COMPACT`, `GABARIT_LIGNE` et `GABARIT_FICHE_COMPACTE` deviennent trois cotes d'une même fiche (cotes ci-dessous). `COTES_RANGEE.ficheMinW` passe de 115 à 128 px, `COTES_RANGEE_GRANDE_EQUIPE.ficheMinW` de 80 à 84 px.
- `model/rowLayout.ts` : la règle de tenue relit ces minimums. Les nombres de fiches par rangée annoncés ici supposent des largeurs FIXES, alors que l'app répartit la place en parts égales.
- `model/playerCardFx.ts` :
  - `cardChrome` perd son dégradé (aplat) ;
  - les cadres internes (surbouclier, réparation, écran) deviennent des cadres sur le bord (`border-color` + 1 px d'ombre externe) ;
  - le cadre de l'écran passe à l'extérieur ;
  - `CardFx` porte les nouvelles classes d'état.
- `ui/ReplayCardFx.tsx` :
  - `CardUnderLayers` ne garde que le fond (verre, voiles, éclats) et ne rend plus le filigrane (`ReplayObjectiveMark`) sur la fiche ;
  - `ZoneFxOverlay` perd le nuage et les éclairs ;
  - les croix vont dans la colonne des actions, le fourreau de translocation sur un anneau extérieur (`inset:-5px`).
- `ui/ReplayTileActionButtons.tsx` : inchangé sur le fond ; il reçoit une place (colonne réservée de 18 px, 16 px en mini).
- `ui/ReplayWeaponsRow.tsx`, `ui/ReplayRosterCells.tsx`, `ui/ReplayInventoryRow.tsx` : cellules à largeur fixe, plus une cellule d'objectif (`ReplayObjectiveGlyph`). L'équipement actif (surbouclier, camouflage) prend la cellule de l'équipement.
- `ui/ReplayCountersBadge.tsx` : le triplet devient la colonne F / M / A de la fiche, sans pastille de fond.
- `ui/ReplayVitality.tsx` : `VitalityBar` aux nouvelles hauteurs ; `EliminatedBox` est remplacé par la ligne de texte dans la zone des barres.
- `ui/ReplayTeamsRow.tsx`, `ui/ReplayRosterColumn.tsx` : largeurs de fiche fixes, écarts ci-dessous.
- `apps/web/src/styles/globals.css` : les animations retenues (ci-dessous), à côté des `replay-flash-*` et `replay-zone-*` existants. On retire `replay-zone-cloud` et `replay-zone-bolt` côté fiche, s'ils n'ont plus d'autre usage (à vérifier par recherche).
- Tests à réécrire (déduit, à confirmer en lançant la suite) :
  - `ReplayPlayerCard.*.test.tsx`, `ReplayRosterRow*.test.tsx`, `ReplayCompactCard*.test.tsx`, `ReplayTeamsRow.places.test.tsx`, `ReplayRosterColumn*.test.tsx` ;
  - `playerCardFx.test.ts` ;
  - les gardes `ui/cardGabarit.guard.test.ts` et `ui/rosterHeight.guard.test.ts`.

### Cotes de la fiche (px)

Communes aux trois formes :
- bordure 1 px, rayon 8 ;
- marge intérieure 7 en haut, 6 en bas, 8 à gauche, 4 à droite (mini : 6 en haut, 5 en bas) ;
- écart entre colonnes 4 ; écart entre rangées 4 (mini : 3).

Cellules d'armes (ligne et tuile), 96 px en tout :
- arme en main 26 (vignette 26 × 10) ;
- seconde arme 14 (vignette 14 × 6, opacité 0,45) ;
- grenade 18 (icône 11 + nombre en 10 px mono) ;
- équipement 16 (icône 11 + charges) ;
- objectif 10 (icône 10) ;
- écart 3.

Barres (ligne et tuile) : zone de 12 px, bouclier 4 au-dessus, santé 3, écart 2, pleine largeur.

| Forme | Largeur | Hauteur | Colonnes | Rangées | Texte | Actions |
|---|---|---|---|---|---|---|
| Ligne (Standard) | 274 | 47 | nom 84 · armes 96 · F/M/A 54 · actions 18 | nom/armes/F/M/A 16 · barres 12 | nom 12,5 demi-gras ; F/M/A 12 mono | 2 boutons 16 × 16, icônes 11, écart 3 |
| Tuile (Cinéma) | 128 | 65 | nom 54 · F/M/A 38 (armes 96 en dessous) · actions 18 | nom/F/M/A 14 · armes 16 · barres 12 | nom 11,5 ; F/M/A 10,5 mono | idem |
| Mini (12 contre 12) | 84 | 39 | nom 54 · actions 16 | nom 14 · barres 9 (bouclier 3, santé 2) | nom 11 | 2 boutons 13 × 13, icônes 9, écart 2 |

Autres cotes :
- Disposition : colonne du Standard = largeur de la fiche + 2 × 10 ; écart 6 entre lignes et entre mini-fiches.
- Rangée du Cinéma : écart 8 entre tuiles (6 en 12 contre 12, piles de deux mini-fiches écartées de 6), cellule de score 270, écart 10 entre cellules, marges 16.
- Place à 1440 px : 4 fiches par camp en 4 contre 4, 12 en 12 contre 12. À 1920 px : 5 et 16.
- Ourlet extérieur à réserver : jusqu'à 5 px hors du bord (anneau de translocation) ; anneau de focus à 6 px.
- Texte de la mort et des places, dans la zone des barres :
  - mort : « Réapparition dans N s » en 10,5 px `destructive` (« Réapp. N s » en tuile et en mini, 10 px) ;
  - places en attente : 9,5 px en capitales, espacement 0,06 em, `muted-foreground`.

### Effets retenus : paramètres

| Effet | Couleur (jeton) | Durée, rythme | Où il se dessine |
|---|---|---|---|
| Surbouclier | `legendary` ; halo `legendary` à 60 % | fixe pendant l'épisode | bord : `border-color` + ombre externe 1 px + halo 10 px ; barre : couche `legendary` de largeur = surbouclier restant ; cellule d'équipement : icône `legendary` |
| Camouflage | voile `foreground` 12 % sur `card` ; reflets `foreground` 9 % ; filet haut `foreground` 28 % ; pointillés `foreground` 70 % | fixe, aucune animation ; flou 6 px | fond (sous le contenu) : reflets à 115° entre 30-46 % et 58-64 % ; contour 1,5 px en pointillés à 3 px du bord ; barre de bouclier évidée (contour 1 px `info`) |
| Capteur adverse | `destructive`, puis `destructive` à 30 % | 1,8 s en boucle, éclat de 0 à 42 % du cycle, phase du ping | contour 1,5 px en tirets à 3 px du bord |
| Écran occultant | voile `label-stroke` 14 % ; cadre `label-stroke` ; éclairs `info` | cycle de 2,6 s, trois doubles battements à 8-14 %, 30-35 %, 59-64 % du cycle ; barres qui vacillent sur 1,3 s (0,75 / 0,35) | fond ; cadre de 2 px hors du bord qui s'éclaire d'un anneau `info` de 1,5 px et d'une lueur de 8 à 10 px |
| Champ de réparation | `success` ; halo `success` à 45 % ; croix `success` | fixe ; santé qui pulse sur 1,2 s (opacité 0,55) ; croix sur 2,4 s, décalées de -0,3 / -1,1 / -1,9 s, montée de 38 px | bord (`border-color` + ombre externe 1 px + halo 8 px) ; croix de 10 px dans la colonne des actions |
| Surbouclier et réparation ensemble | `legendary` puis `success` | fixe | cadre doré sur le bord, puis 3 px de vide, puis anneau `success` de 1,5 px |
| Coup fatal | `destructive` 42 % / 10 % sur `card` ; anneau `destructive` | 3 × 0,62 s en marches (1,86 s), délai négatif = avancement réel | fond de la tuile + anneau de 2 px à 2 px du bord |
| Mort (état) | fond `destructive` 6 % sur `card` assombri de 10 % (`label-stroke`) ; bordure `destructive` 28 % | jusqu'à la réapparition | fond et bordure ; armes à 30 % en gris, F/M/A à 60 %, nom `muted-foreground` |
| Réapparition | fond `success` 52 % sur `card`, vers l'aplat ; anneau `success` | 1,2 s, sortie amortie ; barres qui se remplissent en 0,9 s | fond + anneau de 1,5 px à 2 px du bord ; barres (agrandissement depuis la gauche) |
| Translocation | `bonus` puis `warning` | rotation 0,9 s en boucle, extinction 1,2 s (opacité pleine jusqu'à 75 %) | anneau de 2 px à 5 px du bord (masque, propriété d'angle enregistrée) |
| Dégâts | anneau `destructive` + lueur `destructive` 60 % | 0,45 s ; trace des dégâts récents `foreground` 55 % qui retombe en 0,55 s après 0,3 s | hors du bord ; barres |
| Bouclier brisé | `on-scrim` vers la piste | 0,5 s en deux marches | barre de bouclier |
| Recharge | `info` | pulsation de 0,9 s (opacité 0,55) tant que le bouclier remonte | barre de bouclier |
| Permutation d'arme | aucune | 0,34 s, `cubic-bezier(.22,.61,.36,1)`, glissement de la largeur de la cellule (26 px), opacité de 0,25 à 1 | cellule de l'arme en main |
| Grenade lancée | aucune | 0,18 s, échelle de 0,55 à 1 | cellule de grenade |
| Objectif porté | `legendary` | apparition de 0,5 s à la prise | cellule d'objectif |
| Fiche ouverte | bordure `foreground` ; voile `foreground` 10 % | fixe | bordure et fond |
| Joueur suivi | bordure `ring` ; soulignement `ring` 1,5 px | fixe | bordure (hors sélection) et nom |
| Mouvement réduit | mêmes couleurs | aucune animation ni transition ; dégâts et coup fatal en anneau fixe le temps de l'éclat ; croix posées à 0,7 | inchangé |

### Suivi et point de vue

- Suivi par la caméra :
  - bordure `ring`, prioritaire sur la bordure de sélection ;
  - le bouton Suivre de la colonne des actions reste visible, à l'état actif (`aria-pressed`).
- Point de vue, option viseur :
  - une place de 10 × 10 avant la pastille de camp, chez tous les joueurs (rendue invisible hors point de vue) ;
  - marge droite -2, donc 13 px pris au nom ;
  - glyphe en traits de 1,4, encre `foreground`.
- Point de vue, option pastille évidée : la pastille de 7 px devient un anneau intérieur de 1,5 px à l'encre du camp ; aucune place prise.
- Ce que l'option viseur coûte au nom, à texte visible égal (déduit de la largeur moyenne d'une lettre) :
  - ligne : environ 8 caractères au lieu de 10, soit 2 de moins ;
  - tuile : environ 4 au lieu de 6 ;
  - mini : environ 4 au lieu de 6.
- Changer de point de vue change les encres allié / adverse et met le camp du point de vue à gauche dans la rangée du Cinéma (rebâti en entier).
- Un joueur au point de vue ne peut pas partir dans la maquette : la séquence de remplacement ne s'applique pas à lui.

## Questions à trancher

1. Point de vue : viseur devant le nom (plus visible, 2 caractères de nom en moins), ou pastille de camp évidée (rien de perdu, plus discrète) ?

## Non vérifié

- Rien n'a été vu dans un navigateur (consigne). Ce qui est vérifié :
  - `node --check` du script ;
  - une passe automatique dans un DOM simulé, zéro erreur : 48 combinaisons vue × format × écran × palette, tous les déclencheurs, sélection, Suivre, Masquer ;
  - la séquence de départ : la place est libre et sans nom, puis « Bot 1 » avec « Pas encore apparu », puis le bot présent, à largeur constante (274 px) ;
  - aucune couleur écrite hors des blocs de thème et de palette.
- Non vérifié : le rendu réel des cadres, du verre, du clignotement, des éclairs sur le bord, de la lumière qui tourne et des croix ; la lisibilité de chaque palette à l'œil (en Cividis, `info` est un gris-bleu sombre, à regarder) ; la largeur réelle des noms.
