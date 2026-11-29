# Page Tactique : réglages en un panneau et plein cadre, notes de la maquette

Fichier : `index.html` (autonome, aucun réseau). Le bandeau violet n'appartient pas à la page simulée : thème, accès aux panneaux d'analyse au plein cadre (A ou B), « Cette carte n'a pas… » (relief, maillage, zones nommées) et « Ce titre n'a pas… » (réapparitions) pour voir les réglages grisés, « Simuler un recalcul lent » et « À chaque changement » pour voir l'attente, réinitialisation. Sur écran étroit, le bandeau se replie derrière « Options de la maquette ».

## Ce qui est supposé

- Le plan, les zones nommées, les mesures et les rejeux sont inventés (un seul plan de carte pour les quatre cartes de la colonne). Rien n'est mesuré : la durée de l'attente est une durée simulée de quelques secondes.
- « Ouvrir le rejeu » et les filtres du périmètre sont du décor (un message le dit). Seule la composition d'escouade agit : elle sert à voir « Escouade » grisé puis disponible.
- Les libellés viennent de `lib/i18n/manifests/tactical.toml` et de `components/map-relief/text.ts` (vérifié). Les phrases d'infobulle neuves sont à relire.

## 1. Inventaire des réglages réels de la page d'aujourd'hui (vérifié dans le code)

Source : `TacticalPlanCard.tsx` (`ReglagesEnPilules`), `TacticalPilulesFond.tsx`, `TacticalPiluleLecture.tsx`, `TacticalPlanVies.tsx`, `TacticalReapparitionsPlan.tsx`, `TacticalAnalysisView.tsx` (`useReglages`).

| # | Réglage (libellé affiché) | Forme aujourd'hui | Présent quand | Mémorisation | Place dans le panneau |
|---|---|---|---|---|---|
| 1 | Lecture : Morts, Frags, Solde frags − morts, Victoires − défaites, Temps de présence, Trajets après réapparition, Morts seul, Réapparitions adverses | pilule à liste | toujours ; « Réapparitions adverses » seulement avec la capacité `spawn_forecast` | état de la vue, remis à zéro à chaque carte | Lecture, liste |
| 2 | Joueurs : Moi, Escouade, Adversaires | pilule segmentée | toujours ; « Escouade » sans composition reste cliquable, ouvre le sélecteur de la barre de filtres, la lecture reste sur « Moi » et le texte « Aucune composition choisie » s'affiche | idem | Lecture, segmenté |
| 3 | Réapparition : Toutes + un amas nommé | pilule à liste | quand la lecture sert au moins un amas, ou quand un amas est déjà choisi | idem ; remis sur « Toutes » quand « Vies » change | Lecture, enfant de « Vies » |
| 4 | Vies : Départ, Toutes les vies | pilule segmentée | seulement avec `spawn_forecast` | idem | Lecture, segmenté |
| 5 | Fond : Plan, Rendu, Relief | pilule segmentée | quand la carte offre un fond de plus que le rendu (déduit de `TacticalPilulesFond`) | la préférence du fond du rejeu, une seule clé lue et écrite des deux côtés | Carte, segmenté |
| 6 | Étage : Tout, une pastille par étage, curseur de hauteur, infobulle des calques sans hauteur | pilule avec curseur | seulement avec un maillage | propre à la Tactique, jamais mémorisé, repart de « Tout » à chaque carte | Carte, ligne d'étage (curseur toujours visible) |
| 7 | Zones nommées | bouton à bascule | seulement si la carte a des zones | état de la vue | Calques, interrupteur |
| 8 | Zone tenue : Aucune + les zones (« … (hors de l'étage affiché) » sous une coupe) | pilule à liste | seulement dans la lecture « Réapparitions adverses » (qui a sa propre carte du plan, avec Lecture, Fond et Étage) | état de la vue | Lecture, enfant de « Lecture » |

Huit réglages. La lecture « Réapparitions adverses » reprend les pilules 1, 5 et 6 telles quelles et ajoute la 8 : aucun neuvième.

Réglage lu mais sans commande aujourd'hui : l'**orientation** (par quarts de tour ou Auto, par carte). La page lit la préférence du rejeu (`useMapViewPreferences`, `useOrientationDuPlan`) ; sa commande n'existe que dans le panneau du rejeu.

### Ce qui reste hors du panneau (et pourquoi)

- **Cadrage** (zoom de 1x à 3x, croix de déplacement, retour à la vue entière) : commande posée dans l'angle du plan (`ReplayZoomControl`), geste du plan et non réglage.
- **Choix d'une zone** (clic sur le plan, Échap pour l'écarter), **tuiles du rejeu** (survol, choix), **zone « séquence »** (Instantané, Séquence, Rejouer) : interactions sur ce qui est affiché.
- **Barre de filtres** (période, expérience, playlists, modes, vue, sessions, composition, Analyser) : elle choisit quels matchs sont lus, pas comment le plan se dessine. À garder en barre.
- **Colonne « Cartes jouées »** : choix de la carte.

### Calques dessinés qui n'ont aucun interrupteur aujourd'hui

La chaleur (peinte dès qu'une lecture est prête), la couche des tueurs et victimes (tant qu'une zone est choisie), la scène des coéquipiers (nuage, instantané, séquence, cercle du radar), l'étiquette de la zone, la légende. Les zones nommées sont le seul calque avec un interrupteur.

## 2. Le panneau proposé

Même famille que celui du rejeu : bouton en icône seule avec un point quand les réglages diffèrent de ceux d'origine, rubriques, maître, enfants alignés sur une règle unique, réglages indisponibles grisés avec une phrase au survol et au focus, curseur d'étage toujours là, pied « Réinitialiser » avec confirmation, pas de fermeture au clic dehors, Échap ferme.

| Rubrique | Lignes |
|---|---|
| Lecture | Lecture (liste) · Zone tenue (enfant, liste) · Joueurs (segmenté) · Vies (segmenté) · Réapparition (enfant de Vies, liste) |
| Carte | Fond (Plan, Rendu, Relief) · Étage (Tout, Bas, Étage 1, Étage 2, et Hauteur) · Orientation (Auto, 0°, 90°, 180°, 270°) |
| Calques | Chaleur · Tueurs et victimes · Coéquipiers et trajets · Zones nommées, avec un maître « Tout activer ou désactiver » |

Douze lignes : les huit réglages réels, l'orientation (commande nouvelle sur cette page), trois interrupteurs nouveaux (Chaleur, Tueurs et victimes, Coéquipiers et trajets). Les trois seuls sont à confirmer (question 1).

- **Règle des enfants** (`.child`, comme au rejeu) : retrait de 16 px, libellé estompé, même bord droit ; vaut pour Zone tenue et Réapparition quelle que soit leur forme. La maquette est testée : deux lignes portent la classe, et elles seules.
- **Un seul maître** : seule la rubrique Calques a des interrupteurs. Lecture et Carte portent des choix, pas des oui/non ; un maître n'y aurait pas de sens.
- **Rien n'est masqué.** Raisons écrites, une phrase chacune :
  - Pas de maillage : « Cette carte n'a pas de maillage de navigation. » (Étage et Hauteur grisés)
  - Pas de relief : « Cette carte n'a pas de relief. » (segment « Relief » grisé ; le fond retombe sur le Plan)
  - Pas de zones : « Cette carte n'a pas de zones nommées. » (Zones nommées, Zone tenue)
  - Titre sans réapparitions : « Ce titre ne mesure pas les réapparitions. » (Vies, Réapparition, option « Réapparitions adverses »)
  - Pas de composition : « Choisissez des coéquipiers dans la barre de filtres. » (segment « Escouade »)
  - Lecture « Réapparitions adverses » : « Cette lecture ne dessine pas ce calque. » (Chaleur, Tueurs et victimes, Coéquipiers et trajets) ; Zones nommées : « Cette lecture dessine déjà les zones nommées. » ; Joueurs, Vies, Réapparition : « La lecture « Réapparitions adverses » n'utilise pas ce réglage. »
  - Lecture autre que celle des réapparitions : « Choisissez la lecture « Réapparitions adverses ». » (Zone tenue)
  - Aucune zone choisie sur le plan : « Choisissez d'abord une zone sur le plan. » (Tueurs et victimes, Coéquipiers et trajets)
  - Aucune coupe d'étage : « Choisissez un étage pour régler la hauteur. » (curseur)
- **Étage, une seule infobulle** : un ⓘ à côté du mot « Étage » dans le panneau, qui liste Chaleur, Tueurs et victimes, Coéquipiers et trajets quand une coupe est choisie et que le calque est à l'écran (même règle que `calquesSansHauteur`, vérifié). Une pastille « Étage : Étage 1 » reste sur le plan, sans infobulle, pour qu'une coupe active se voie panneau fermé.
- **Accès rapide** (épingles) : repris du rejeu pour les quatre calques ; deux épinglés par défaut (Chaleur, Zones nommées), à gauche du bouton.
- **Fonds** : le Plan garde ses murs (dans son image), le Relief ses traits de niveau, le Rendu l'image seule. Aucun interrupteur « Traits du relief » ou « Plan des murs ». Sur la Tactique, le code trace déjà les traits seulement pour le Relief (`useReliefView`, `linesOn = wanted === 'relief'`, vérifié) et n'a aucun interrupteur : le retrait se joue surtout au rejeu et au panneau de l'Occupation du terrain.
- **Conseils** : au-dessus de la barre d'onglets, ce que fait déjà `SectionHeader` (`aboveTabs`, vérifié). La maquette le montre ainsi.

### Mon avis sur la recherche

Pas de recherche. Douze lignes tiennent sans défiler beaucoup, rangées en trois rubriques lisibles d'un coup d'œil. Celle du rejeu se justifie à 42 réglages ; je placerais le seuil vers 25 à 30. Si la page gagnait des réglages, `ReplaySettingSearch` se brancherait tel quel. Je n'ai pas non plus repris les onglets verticaux de rubriques : trois rubriques se lisent en une seule colonne qui défile.

Pas de menu des vues ni de préréglages non plus : on ne règle pas assez de choses pour justifier de nommer des combinaisons.

## 3. Plein cadre

Un bouton « Plein cadre » dans l'en-tête de la carte. Le plan occupe toute la fenêtre ; disparaissent la barre de l'application, l'en-tête de section, les conseils, les onglets, la barre de filtres et la colonne des cartes. Reste une bande : nom de la carte (un menu pour changer de carte, remplaçant la colonne « Cartes jouées »), accès rapide, bouton des réglages, « Analyse » (avec le nombre de rejeux de la zone) et « Quitter le plein cadre Échap ».

**Échap ferme la couche la plus récente** : menu des cartes, puis panneau de réglages, puis panneau d'analyse, puis la mort choisie, puis quitte le plein cadre. Hors plein cadre, la dernière étape écarte la zone, comme aujourd'hui.

### Accès aux panneaux d'analyse : A ou B (bascule du bandeau)

- **A, tiroir (recommandé).** Fermé au départ ; « Analyse » le fait glisser par-dessus le bord droit du plan. Le plan ne change pas de taille : pas de saut de mise en page, pas de nouveau calcul de cadre ni d'orientation Auto. Prix : il cache la droite du plan, légende et zoom compris, tant qu'il est ouvert. Le panneau de réglages se pose alors à gauche du tiroir.
- **B, colonne repliable.** Même bouton ; la colonne pousse le plan, qui rétrécit et se recadre (avec l'Auto, la carte peut même se tourner). Avantage : tout reste visible. Prix : un saut de taille à chaque ouverture, au moment où l'on vient de dire que le changement est lent. Sous 760 px de large, B se comporte comme A.

Je recommande A : la page se plaint déjà de lenteur au recadrage.

## 4. Attente pendant un recalcul

Un changement de lecture, de joueurs, de vies, de réapparition, de zone tenue, de fond, d'étage ou de carte met la **commande à jour tout de suite** (le segmenté, le curseur) ; le plan, sa légende, la colonne de zone et le pied gardent **l'ancienne image, atténuée à 60 %** (la page réelle utilise 50 % pour la relecture, `ESTOMPE`) jusqu'à la réponse. Une pastille « Mise à jour… » avec un point qui tourne se pose dans l'angle haut gauche du plan, et un filet de 2 px court en haut du cadre : tous deux sont déjà là sous forme invisible, rien ne bouge. `aria-busy` est posé sur la carte. Avec « réduire les animations », le point et le filet ne bougent pas.

Aujourd'hui la page a cet état pour la relecture d'une lecture (`etat === 'relecture'`) mais pas pour le fond ni l'étage (déduit : `useTacticalRelief` ne remonte aucun état d'attente). Les couches (zones, chaleur, tueurs, coéquipiers) et l'orientation s'appliquent sans attente : ce sont des calques ou un redessin local.

## 5. Ce qui change par rapport à la page actuelle

- Les sept pilules du bandeau (et les trois de la lecture des réapparitions) disparaissent au profit d'un bouton en icône seule. Le bandeau garde le nom de la carte, le ⓘ de la mesure et un résumé en texte de ce qui est dessiné (« Morts · Moi »).
- Un réglage indisponible n'est plus absent : Réapparition (aujourd'hui posée seulement si des amas existent), Vies (seulement avec la capacité), Étage (seulement avec un maillage), Zones nommées (seulement avec des zones) restent à leur place, grisés avec la raison.
- « Escouade » sans composition : aujourd'hui cliquable (il ouvre le sélecteur de la barre), ici grisé avec la phrase qui renvoie à la barre. Perte : le raccourci. À confirmer si on le veut (voir « Ce que ça coûte »).
- Le texte « Aucune composition choisie » disparaît : l'état se dit par le segment grisé.
- L'orientation devient réglable depuis la page (même clé par carte que le rejeu : tourner ici tourne aussi au rejeu).
- Trois calques gagnent un interrupteur.
- Le préchargement des lectures à l'intention (survol de la pilule « Lecture ») est à reporter : au survol ou à l'ouverture du panneau.
- Le plein cadre est nouveau pour cette page.

## 6. Ce qui peut être partagé avec le panneau du rejeu (pas de troisième copie)

Aujourd'hui les lignes du rejeu sont liées au modèle du rejeu (`ReplayViewPanelModel`, `settingsTable.ts`, `settingsAvailability.ts`). Les copier ici ferait une deuxième copie, et l'Occupation du terrain en réclamerait une troisième. À faire d'abord : extraire la partie qui ne dépend pas du rejeu vers `components/` (par exemple `components/settings-panel/`), faire consommer cet extrait par le rejeu, puis par la Tactique.

À extraire, à interface neutre (valeur, écriture, `{ actif, raison }`, texte) :

- `settingRowStyle.ts` : `CHILD_CLASS`, `DISABLED_ROW`, `inertProps` (la règle des enfants et la ligne grisée focusable) ; `useRowState` reste côté rejeu.
- `ReplaySettingRows.tsx` : `Switch`, la ligne à interrupteur, la ligne segmentée ; à ajouter, la ligne à liste (aucune n'existe au rejeu).
- `ReplayFloorRow.tsx` : la ligne d'étage (segmenté et curseur) ; elle lit déjà `ReplayViewPanelModel['floor']`, une forme que `useReliefView` produit aussi pour la Tactique.
- `useAnchoredPanel.ts` et `panelPlacement.ts` : la pose du panneau (la Tactique ajoute un cas : à gauche du tiroir).
- `ReplayViewMenu.tsx` (bouton, point), `ReplayQuickAccess.tsx`, `SlidersIcon`, `SettingIcons`, `ReplaySettingLabel`.
- Le cadre du panneau (`ReplayViewPanel.tsx`) : en-tête, corps qui défile, pied « Réinitialiser » avec confirmation.

À ne pas reprendre : les onglets de rubriques, la recherche, le menu des vues (propres à 42 réglages).

`components/map-relief/ReliefPills.tsx` et `text.ts` : la Tactique ne s'en servirait plus ; l'Occupation du terrain les garde. À décider avec elle (question hors de ces trois : l'Occupation du terrain aurait-elle aussi un panneau ?).

## 7. Fichiers réels concernés

- À réécrire : `TacticalPlanCard.tsx` (`ReglagesEnPilules` remplacé par le bouton et le panneau), `TacticalPilulesFond.tsx` et `TacticalPlanVies.tsx` (pilules supprimées), `TacticalPiluleLecture.tsx` (pilule supprimée, la liste devient une ligne), `TacticalReapparitionsPlan.tsx` (`PiluleZoneTenue` devient une ligne), `TacticalAnalysisView.tsx` (`useReglages` : le calque Chaleur, Tueurs et Coéquipiers gagnent leur état ; les lectures lisent le même état), `useOrientationDuPlan.ts` et `useMapViewPreferences.ts` (l'orientation devient aussi écriture, via `useReplayOrientation`).
- Nouveaux : `tacticalSettings.logic.ts` (table des douze réglages, disponibilité `{ actif, raison }`), `TacticalSettingsPanel.tsx`, `TacticalFullFrame.tsx` (cadre large, tiroir, Échap), un état d'attente `tacticalPending` pour le fond et l'étage.
- Plein cadre : `TacticalPage.tsx` (grille, bande d'en-tête), `TacticalMapsColumn.tsx` (liste des cartes réutilisée dans le menu), `useHauteurDuPlan.ts` (la boîte prend la fenêtre). Pour Échap, deux écouteurs de fenêtre existent déjà dans `TacticalAnalysisView.tsx` (`useEchapEcarteLaZone`, `useContributionChoisie`) : le plein cadre doit se ranger derrière eux, selon le protocole que le rejeu applique à son mode plein écran (`useDismissable` de `lib/hooks/useDismissable.ts`, attribut de couche d'Échap lu par `useReplayFullscreen`, gardes `escapeLayers.guard.test.ts` et `dismissableLayers.guard.test.ts`), sinon une frappe ferme la mort choisie et quitte le cadre d'un seul coup (déduit du garde-rail du rejeu, non rejoué).
- Textes : `lib/i18n/manifests/tactical.toml` (libellés des rubriques, raisons, phrases d'infobulle ; à écrire dans chaque langue de `config/locales.toml`).
- Tests à réécrire : `TacticalPlanCard.*.test.tsx`, `TacticalAnalysisView.*.test.tsx`, `TacticalMapsColumn.fonds.test.tsx` ; à créer : disponibilité, maître, ordre d'Échap, état d'attente.

## 8. Ce que ça coûte à coder

Le plus lourd est l'extraction du partage (section 6) : elle touche le rejeu, dont le panneau est jugé parfait et ne doit pas bouger d'un pixel. Ensuite la table des réglages et la disponibilité (logique pure, testable), puis l'état d'attente du fond et de l'étage, qui demande de remonter un état « en cours » depuis `useReliefView`. Le plein cadre est surtout de la mise en page.

## À trancher

1. **Trois interrupteurs neufs** (Chaleur, Tueurs et victimes, Coéquipiers et trajets) : aujourd'hui seules les zones nommées s'éteignent. Je les ai ajoutés, allumés par défaut, parce qu'une rubrique « Calques » avec un seul interrupteur n'aurait pas de maître. À garder, ou on s'arrête à « Zones nommées » seule dans Carte ?
2. **Lecture et Joueurs dans le panneau** : ce sont les deux choix qui changent ce que mesure le plan, et on les fait souvent. Ici ils sont dans le panneau, un clic de plus. Ou on garde un sélecteur de lecture visible dans l'en-tête de la carte ?
3. **Orientation réglable depuis la Tactique** : ici oui, avec la même clé par carte que le rejeu. D'accord, ou la page reste en lecture seule comme aujourd'hui ?

## Ce que je n'ai pas pu vérifier

Aucun navigateur, comme demandé : le rendu à l'écran (mise en page des trois largeurs, plein cadre, thème clair, canvas) n'est pas vu. Vérifié par un parcours scripté sous un faux DOM (les actions, les états grisés, l'Échap, les capacités, l'attente, aucun texte « NaN » ou « undefined ») et par `node --check` sur le script.
