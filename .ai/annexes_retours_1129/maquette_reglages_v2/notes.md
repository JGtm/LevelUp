# Réglages du rejeu, version 2 : notes de la maquette

Fichier : `index.html` (autonome, aucun réseau). Le bandeau violet n'appartient pas à la page simulée : thème, match (Capture du drapeau ou Assassin), « Ce match n'a pas… » (zones nommées, probabilité de réapparition, maillage des étages : pour voir les réglages grisés et le fil sans colonne de zone), réinitialisation de la maquette.

Point de départ : le panneau réel d'aujourd'hui (`settingsTable.ts`, 52 réglages). Deux cadres (Standard, Cinéma), plus de « Traits du relief » ni de « Plan des murs », plus de langue des répliques. Menu des vues : variante A retenue (dans le panneau), la variante B et sa bascule sont retirées.

## Table des réglages maquettés (contrôle d'exhaustivité)

Identifiants de `settingsTable.ts`. 42 réglages dans le panneau + 10 retirés par décision = 52 : le contrôle automatique n'a trouvé aucun oubli ni aucun réglage inventé.

| Rubrique | Réglages (libellé affiché) |
|---|---|
| Joueurs (12) | `aim` Visée · `trail` Traînée · `colors` Couleur des points · `shotFx` Effets de tirs · `killFx` Effets de mort. Sous-titre Vies : `spawns` Apparitions · `deaths` Morts · `killers` Tueurs · `livesWho` Qui · `livesWhen` Quand · `forecast` Probabilité de réapparition · `forecastDraw` Dessin |
| Carte (9) | `bg` Fond · `floor` Étage (segmenté + curseur Hauteur, toujours visible) · `floorFollow` Étage de la fiche ouverte · `orientation` · `zones` Zones nommées · `planFeed` Fil posé sur le plan · `heatmap` Carte de chaleur · `heatMode` Mesure · `heatSpan` Durée |
| Objets (12) | `weaponPads` · `groundWeapons` · `groundSpecial` · `groundStarting` · `vehicles` · `placements` · `placeDropped` · `objectives` · `flags` · `vip` · `skull` · `bomb` |
| Répliques (4) | `chatterBubbles` Bulles sur la carte · `chatterIcon` Icône de voix · `chatterFeed` Lignes dans le fil · `chatterVoice` Voix |
| Son (5) | `sound` Son · `catWeapon` · `catGrenade` · `catMelee` · `catEquip` |
| Pied du panneau | « Réinitialiser » seul (avec sa confirmation) |
| Retirés | `feedFilter` (cases à cocher du fil) · `volume` (reste dans la barre) · `thinBar` (la barre garde son comportement par défaut au Cinéma) · `famEnemy`, `famShields`, `famSquadDown`, `famPraise`, `famOther`, `chatterFreq` (groupe « Quelles répliques », fréquence comprise) · `placeUnnamed` (Non identifiés) |

Où trouver les trois réglages longtemps « introuvables » : Tueurs et Probabilité de réapparition sont sous « Vies » dans Joueurs ; Zones nommées est dans Carte ; la recherche en tête les trouve dans toutes les rubriques et donne leur chemin (« Joueurs · Vies »).

## Règles de mise en page

- **Réglage enfant, une seule règle** (`.child`) : même retrait de 16 px à gauche, même bord droit que les autres lignes, libellé estompé ; la ligne garde sa hauteur de 28 px ou son gabarit de segmenté sur la largeur qui reste. Elle vaut quel que soit le parent (Carte de chaleur, Dessin, armes au sol, objectifs, étage) et quelle que soit la forme (interrupteur ou segmenté) ; la maquette est testée : les 11 enfants, et eux seuls, portent la classe.
- **Fonds de carte** : le Plan garde ses murs (dans son image), le Relief ses traits, le Rendu rien de plus ; aucun tracé de mur n'est ajouté, aucun réglage n'existe.
- **Fil sans zones nommées** : la colonne de la zone n'existe pas (ni cellule ni espace réservé) ; le chrono est suivi directement du tueur.

## Ce qui change par rapport au panneau actuel

- **Bouton** : une icône de réglages seule, avec un point quand les réglages diffèrent de la vue. Le mot « modifié » et le mot « Vue » disparaissent.
- **Menu des vues** (D-5), en tête du panneau : préréglages et vues enregistrées, étoile de la vue d'ouverture, crayon (renomme, rattache à un mode), corbeille, « Enregistrer sous un nouveau nom ». Disquette active seulement s'il y a une différence : sur une vue enregistrée elle la met à jour, sur un préréglage elle demande un nom. Trois vues au plus.
- **Recherche** en tête : filtre par nom à travers les cinq rubriques.
- **Rien n'est masqué** (D-14) : un réglage indisponible (match, cadre ou parent éteint) reste en place, grisé, avec une phrase au survol et au focus clavier ; il ne compte pas dans le maître de sa rubrique.
- **Répliques** : une rubrique de quatre interrupteurs ; la rubrique Fil disparaît (le fil sur le plan est dans Carte).
- **Filtre du fil** : cases par catégorie dans le menu du titre du fil ; la case « Répliques » est la même que « Lignes dans le fil ».
- **Position** : en Standard le panneau se pose au-dessus de la colonne et laisse la carte ; au Cinéma, sur le bord droit. Il ne se ferme plus au clic dehors. Le pied est une rangée à part.
- En-tête : « Détails du match ».

## Ce que ça coûte à coder

- Table et disponibilité : `settingsTable.ts` (rubrique `fil` remplacée par `repliques`, retrait de `feedFilter`, `volume`, `thinBar`, des cinq familles, de `chatterFreq` et de `placeUnnamed`), `settingsAvailability.ts` (`isShown` et `visibleRubrics` laissent place à une disponibilité `{ actif, raison }`), `viewPresets.ts`, `savedViews.ts` et `settingsMigration.ts` (valeurs retirées ignorées).
- Fonds : le calque des traits et des murs par-dessus le Rendu et le Relief est supprimé côté rendu (`lib/replay`, calques de carte), ainsi que les clés de réglage associées.
- Barre : `useReplayFrame` et le Cinéma posent toujours la barre fine ; le réglage et ses clés de stockage disparaissent.
- Textes : `settings.i18n.ts` (raisons FR et EN) ; les infobulles des dictionnaires d'origine sont des paragraphes à raccourcir en une phrase.
- Panneau : `ReplayViewPanel.tsx`, `ReplayRubricTabs.tsx`, `ReplaySettingRows.tsx` (une classe de retrait pour tout enfant, ligne grisée focusable), `ReplayFloorRow.tsx`, nouveaux `settingsSearch.ts` et `ReplaySettingSearch.tsx`.
- Vues : `ReplayViewChips.tsx` et `ReplayMyViews.tsx` fusionnés en `ReplayViewsMenu.tsx` ; `ReplayViewMenu.tsx` (icône et point) ; `ReplayQuickAccess.tsx`.
- Fil : `ReplayFeedFilterMenu.tsx` (cases), `feedFilterLogic.ts`, `useFeedFilter.ts`, `replayPreferences.ts` (le filtre unique devient un ensemble de catégories) ; la ligne du fil sans colonne de zone quand la carte n'en a pas (`ReplayFeedLines.tsx`, `cotesFeedLine.ts`).
- Position : `useAnchoredPanel.ts`, `useDismissable` (pas de fermeture au clic dehors).
- Tests à réécrire : disponibilité, maître, préréglages, migration des préférences, panneau, accès rapide, menu du fil.

## À trancher

1. **Icône de voix** : D-4 parle de trois interrupteurs ; j'en garde un quatrième parce que l'icône s'affiche même son coupé. À garder, ou à lier aux bulles ?
2. **Fermeture au clic dehors** : retirée pour que la carte reste utilisable pendant le réglage. D'accord, ou on la garde comme aujourd'hui ?
