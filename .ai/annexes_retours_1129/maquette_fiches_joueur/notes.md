# Maquette des fiches de joueur du rejeu (retours du 29/11)

Maquette : `index.html` (autonome). Trois directions (A, B, C), deux cadres, trois formats, lecture animée, déclencheurs à la main.

## Ce que le code actuel fait (relu dans `apps/web/src/features/match-replay`)

- Retour 1 : les cadres d'effet (surbouclier, réparation, écran occultant, verre) sont des `box-shadow` *inset* de 2 px sur une couche `inset-0` (`model/playerCardFx.ts`, `ui/ReplayCardFx.tsx`). La ligne du Standard n'a aucune marge intérieure (`ROW_BASE` = bordure seule, `ui/ReplayRosterRow.tsx`) : le cadre tombe sur le nom et les icônes du bord.
- Retour 2 : la ligne du joueur suivi se déplie (`ui/ReplayRosterRowDetail.tsx`) ; un joueur mort n'a pas de dépli, d'où le saut de hauteur.
- Retour 4 : la grille de la ligne centre l'arme sur les 34 px de la ligne (`items-center`), alors que le nom est sur la première des deux lignes de sa cellule.
- Retour 5 : le Cinéma rend `ui/ReplayPlayerCard.tsx` (tuile 115 × 62, nom en capitales, triplet en pastille, encadré « Éliminé ») et `ui/ReplayCompactCard.tsx` en Grande bataille : un autre dessin que la ligne. Les boutons y sont posés en `absolute` sur la ligne du nom (`ACTIONS_PLACE`).

## Les trois directions

Socle commun aux trois : une seule anatomie pour la ligne (Standard), la tuile (Cinéma) et la mini-fiche (12 contre 12). Une colonne d'actions réservée, toujours là, où Suivre et Masquer apparaissent au survol. Une hauteur fixe, que l'état ne change pas. L'arme est sur la ligne du nom. La sélection ouvre la fiche détaillée, qui porte le paquetage complet ; la tuile ne le recopie pas. Un joueur parti laisse une « Place libre » de même boîte.

### A · Visière (recommandée)
- Parti pris : un viseur de jeu. Ligne 1 : nom, arme en main, seconde arme, grenade, équipement, F / M / A. Dessous : une visière pleine largeur, bouclier en segments et santé en filet. Une bande d'état au bout de la visière (drapeau, surbouclier, capteur...). La sélection est un verrou de visée aux quatre coins, dessiné dans la marge. L'encre du camp est un filet en haut de la tuile.
- Retours : 1, effets dans la visière ou la marge, jamais sur un texte ; les éclats de bouclier, la recharge et les dégâts récents (fantôme qui retombe) se lisent sur la barre. 2, plus de dépli ; mort, la visière devient le compte à rebours, le reste ne bouge pas. 3, segments, éclats et verrou donnent une identité de jeu. 4, arme et nom sur la même ligne. 5, même dessin dans les deux cadres, actions dans leur colonne.
- Coût : moyen. Une tuile unique remplace `ReplayPlayerCard`, `ReplayRosterRow` et `ReplayCompactCard` (trois gabarits dans `model/cardGabarit.ts` ramenés à trois cotes d'une même forme). `playerCardFx.ts` passe d'ombres *inset* à des classes d'état. Les animations se réécrivent dans `styles/globals.css` (segments, éclats, verrou). On supprime `ReplayRosterRowDetail.tsx` et le dépli. `ReplayTileActionButtons.tsx` est gardé, seule sa place change. Les tests de DOM des tuiles (`ReplayPlayerCard.*.test.tsx`, `ReplayRosterRow.*`, `ReplayTeamsRow.places`) sont à réécrire.

### B · Médaillon
- Parti pris : la tuile reprend le pion de la carte. Un médaillon à l'encre du camp, avec la lettre du joueur, porte bouclier et santé en deux anneaux. Tous les effets se jouent sur lui : anneau doré qui tourne, tirets rouges du capteur, fumée, croix, crâne et compte à rebours en anneau.
- Retours : 1, rien ne touche le texte. 2 et 4 comme A. 3, c'est la direction la plus marquée, et elle relie la tuile au pion. 5, même dessin partout.
- Coût : le plus élevé. Mêmes fichiers que A, plus des anneaux en SVG (traits pointillés animés) et un état mort en anneau. Les anneaux se lisent moins vite qu'une barre : à vérifier à l'œil en 12 contre 12 (anneaux de 24 px).

### C · Ourlet
- Parti pris : la tuile actuelle, corrigée. Une marge intérieure réservée. Les effets passent à l'extérieur, en halo décollé du bord d'un filet de fond. Les états sont nommés par des pastilles (icône, plus le mot en ligne).
- Retours : 1, 2, 4 et 5 réglés. 3 ne l'est qu'à moitié : propre, mais encore « du texte posé là ».
- Coût : faible. Une marge et une place d'actions dans les trois composants, les ombres passées *outset* dans `playerCardFx.ts`, une rangée de pastilles. Le dépli est retiré. `ReplayPlayerCard` est aligné sur la ligne.

## Recommandation

A. Elle règle les cinq retours, garde les barres (lisibles d'un coup d'œil) et donne une identité de jeu sans le coût des anneaux de B. On peut prendre à B le crâne et le compte à rebours sur l'élément de vitalité ; c'est déjà le cas dans A.

## Questions à trancher (trois au plus)

1. Encre des camps : vert / rouge (comme le demandait le retour) ou bleu / rouge (palette actuelle, `team-ally` = `#3B82F6`) ? Avec le bleu, l'encre alliée a la couleur du bouclier (`info` = `#3B82F6`) ; avec le vert, elle a la couleur de la santé. La maquette peut basculer de l'une à l'autre (« Encre des camps »).
2. Le joueur sélectionné ne voit plus son paquetage sur la tuile, seulement dans la fiche détaillée (ouverte au clic) : est-ce acceptable dans le Cinéma, où la fiche couvre une partie de la carte ?
3. En 12 contre 12, les mini-fiches n'ont ni armes ni F / M / A (comme aujourd'hui). Faut-il au moins l'arme en main ?

## Non vérifié

- Le rendu n'a pas été vu dans un navigateur (consigne : aucun navigateur). Vérifié : la syntaxe du script, et une passe automatique dans un DOM simulé (18 combinaisons direction × cadre × format, tous les déclencheurs, sélection, Suivre, Masquer, mort scriptée, zéro erreur). Les animations, les masques CSS et les effets visuels ne sont donc pas vérifiés à l'œil.
- Silhouettes d'armes et d'équipements dessinées à la main, approximatives. L'app utilise les vraies icônes du jeu (`WeaponIcon`).
