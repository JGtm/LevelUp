# Fiche détaillée du joueur : notes de la maquette

Maquette : `index.html` (autonome, aucun réseau). Elle part de la fiche réelle (mêmes onze sections, même ordre, mêmes libellés français) et applique les neuf retours. Bandeau violet = hors page simulée (cadre, thème, disposition de l'inventaire, Lecture, Début du match).

## Ce qui change, section par section

| Où | Aujourd'hui | Maquette |
|---|---|---|
| Rangée du joueur | Pastille, nom, camp, F/D/A ; collée seulement dans la colonne Standard ; le sélecteur (`ReplayPlayerPicker`) défile avec le corps et n'existe pas dans la fenêtre | Rangée collée dans les deux cadres, avec le sélecteur : nom cliquable (liste des deux équipes, camp du point de vue en premier), flèches précédent / suivant. Hairline qui apparaît dès que le corps défile |
| F / D / A | Chiffres neutres | `stat-kills`, `stat-deaths`, `stat-assists`, comme les petites fiches |
| Actions | Deux boutons pleine largeur de 32 px | Deux boutons de 24 px côte à côte : « Seul » (devient « Tout réafficher » une fois actif) et « Lire de son côté » |
| À l'instant, santé et bouclier | Libellé, piste neutre, santé en encre du texte | Mêmes couleurs et même dessin que les petites fiches : bouclier `info`, santé `success`, couche `legendary` du surbouclier, traînée des dégâts, clignotement au bris, pulsation à la recharge, halo rouge au coup, éclat vert à la réapparition |
| À l'instant, inventaire | Lignes de texte ; mort = tout disparaît sous l'encadré « Éliminé » | Cases fixes (arme en main, arme en réserve éteinte, grenades, équipement avec pastilles de charges). Mort = cases éteintes (34 % et gris), jamais retirées ; « Réapparition dans N s » prend la place des barres. La boîte ne change jamais de taille |
| Depuis le début du match | Valeurs neutres | Boucliers brisés en rouge, recharges en vert, différentiel selon son signe (vert, rouge, bleu à zéro). Tout le reste reste neutre |
| Tirs et dégâts, Totaux | « 1 240 / 980 » neutre | Infligés en vert, subis en rouge, plus une barre d'équilibre de 4 px. Bleu si les deux sont égaux |
| Antagonistes | Icônes neutres | Icône de némésis en rouge, de souffre-douleur en vert (paire opposée). Les noms gardent l'encre du camp, vue du point de vue de la page |
| Médailles | Icône, nom tronqué, « ×n » | Icône et « ×n » ; le nom et la description sont en infobulle (focus clavier aussi) |
| Sections vides | Déjà un cadre pointillé | Inchangé ; le bouton « Début du match » les montre toutes |
| Barre de lecture, menu caméra | Deux colonnes : « Caméra : suivre » et « Point de vue » | Une seule liste « Caméra : suivre » (Aucun, puis joueurs). Une ligne de rappel : « Le côté de lecture se prend depuis la fiche d'un joueur. » |
| Point de vue | « Prendre le point de vue » absent pour le joueur déjà regardé | « Lire de son côté », grisé avec infobulle quand le joueur est déjà le point de vue. Le bandeau sur la carte dit « Lu du côté de Joueur X » |

Ce qui passe à ce vocabulaire : « point de vue » reste le nom de l'état de la page, mais la commande ne l'emploie plus, pour ne pas ressembler à « Suivre ».

## Disposition de l'inventaire : A (recommandée) ou B

- **A, cases nommées** : nom de chaque objet écrit, tag « en main » / « en réserve », munitions et barre de chargeur. Lisible sans survol. Hauteur du bloc d'inventaire : 66 + 6 + 54 px.
- **B, bande compacte** : noms en infobulle seulement, 44 + 6 + 36 px. Plus court, mais demande de connaître les icônes.

## Cotes et paramètres utiles au codage (px)

- Rangée collée : 40 de haut, plus 14 de recouvrement sous elle (comme `PINNED_COVER_PX` d'aujourd'hui). Nom 15,5 gras, camp 12, F/D/A 14 mono demi-gras, flèches et croix 26 × 26 (icône 14), écart 6. Étage de fond : `card` en Standard, `popover` dans la fenêtre.
- Menu des joueurs : deux colonnes égales, entrée 28 de haut (nom 12, F/D/A 10,5 mono), joueur mort à 42 %, entrée ouverte `accent`. Navigation clavier : flèches, Échap referme et rend le focus au nom.
- Boutons d'action : 24 de haut, rayon 6, marge 7 / 9, texte 11,5 demi-gras, icône 12, écart 6, contour `border`, encre `muted-foreground` ; actif = fond `accent` + contour `ring` ; indisponible = opacité 45 %, `aria-disabled`, infobulle (jamais caché).
- Barres : bouclier 8, santé 6, écart 4, colonne de libellé 54, colonne de valeur 52, écart de colonnes 8 (le double de la géométrie 4 / 3 des petites fiches). Zone de 34 de haut, fixe.
- Boîte « À l'instant » : rayon 10, marge 10, écart 10, fond `tile` ; mort = `tile-dead` + bordure `destructive` à 28 % ; surbouclier = cadre `legendary` + halo.
- Cases : rayon 8, écart 6 ; arme 66 de haut (icône 50 × 17, munitions 14 mono, barre de chargeur 3) ; grenade et équipement 54 de haut (icône 18, pastilles de charge 7, écart 4). En main et grenade désignée : fond `foreground` 8 % et contour `foreground` 38 %. Case à zéro grenade : opacité 40 %, gardée en place.
- Paires opposées seulement : `divergent-pos`, `divergent-neg`, `divergent-neutral`. Dans la maquette, en thème clair, le texte est mélangé au noir (34 %, 18 %, 30 %) pour la lisibilité : à confirmer avec les contrastes réels.
- Médailles : icône 32, largeur 44, compte 11 demi-gras, halo de rareté (`dropShadowForDifficulty`, exception de couleur existante). Les icônes de la maquette sont des dessins de substitution.
- Fenêtre du Cinéma : 330 de large, haut = bas des fiches + 8, rangée et actions fixes, corps qui défile.
- Mouvement réduit : plus aucune animation ni transition ; les états restent lisibles.

## Fichiers réels concernés (`apps/web/src/features/match-replay`)

- `ui/ReplayPlayerPanelBody.tsx`, `ui/ReplayPlayerPanel.tsx`, `ui/ReplayPlayerPopover.tsx`, `ui/ReplayPlayerPicker.tsx` : la rangée collée porte le sélecteur dans les deux cadres.
- `ui/fiche/FicheIdentite.tsx` (rangée, couleurs F/D/A), `FicheActions.tsx` et son test (boutons, état grisé), `FicheDepuisDebut.tsx`, `FicheTirs.tsx`, `FicheGroupes.tsx` (paires colorées), `FicheAntagonistes.tsx`, `FicheMedailles.tsx`, `ficheParts.tsx`.
- `ui/ReplayPlayerNow.tsx` : réécriture du bloc. `model/playerNowReadings.ts` : aujourd'hui le composant n'affiche rien d'autre que l'encadré quand `eliminated` est vrai ; il faudra vérifier (déduit, non relu) que la lecture donne encore l'inventaire d'un joueur mort. `ui/ReplayVitality.tsx` (`EliminatedBox`) n'est plus appelé ici.
- `model/cotesFicheInstant.ts`, `cotesFicheStandard.ts`, `cotesFenetreFiche.ts`, `cardGabarit.ts` (`COTES_BLOC_INSTANT`).
- `ui/ReplayCameraMenu.tsx` et `i18n/roster.i18n.ts` : retrait de la liste « Point de vue » (`cameraViewpointHeading`).
- `i18n/playerPanel.i18n.ts` : libellés et infobulles de « Seul » et du point de vue, en français et en anglais.
- Tests à réécrire (déduit) : `fiche.sections.test.tsx`, `fiche.vides.test.tsx`, `FicheActions.test.tsx`, `ReplayPlayerPicker.test.tsx`, le test du menu de caméra, et les gardes de cotes.

## Ce que la maquette simplifie

- « Début du match » force toutes les sections à l'état vide, totaux compris. Dans l'app, un tableau à colonne « Match » garde ses lignes à zéro au début d'un vrai match, et « Totaux du match » ne se vide que sans ligne de feuille de score.
- Le bloc « À l'instant » n'a pas d'état vide : il montre l'équipement de départ.
- Nombres, armes, médailles et antagonistes sont d'exemple, calculés de façon plausible mais fictive. Les joueurs du camp adverse se comptent un frag de plus à chaque mort d'un allié, sans mise à jour de leurs autres totaux.

## Questions pour toi

1. Libellé de la commande : « Lire de son côté » te convient, ou tu préfères un autre mot (par exemple « Voir de son côté ») ?
2. Médailles sans nom à l'écran : tu confirmes (nom en infobulle seulement), ou le nom reste sous l'icône comme aujourd'hui ?
3. Disposition A ou B pour l'inventaire (A recommandée) ?
