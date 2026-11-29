# Réglages du rejeu, version 2 : notes de la maquette

Fichier : `index.html` (autonome, aucun réseau). Le bandeau violet n'appartient pas à la page simulée : thème, match (Capture du drapeau ou Assassin), « Ce match n'a pas… » (zones nommées, probabilité de réapparition, maillage des étages : pour voir les réglages grisés), place du menu des vues (A ou B), réinitialisation de la maquette.

Point de départ : le panneau réel d'aujourd'hui (`settingsTable.ts`, 52 réglages), pas la maquette du 24/11. Deux cadres seulement (Standard, Cinéma), plus de « Traits du relief » ni de « Plan des murs », plus de langue des répliques.

## Table des réglages maquettés (contrôle d'exhaustivité)

Identifiants de `settingsTable.ts`. 50 réglages dans le panneau + 2 retirés par décision = 52 : le contrôle automatique n'a trouvé aucun oubli ni aucun réglage inventé.

| Rubrique | Réglages (libellé affiché) |
|---|---|
| Joueurs (12) | `aim` Visée · `trail` Traînée · `colors` Couleur des points · `shotFx` Effets de tirs · `killFx` Effets de mort. Sous-titre Vies : `spawns` Apparitions · `deaths` Morts · `killers` Tueurs · `livesWho` Qui · `livesWhen` Quand · `forecast` Probabilité de réapparition · `forecastDraw` Dessin |
| Carte (9) | `bg` Fond · `floor` Étage (segmenté + curseur Hauteur, toujours visible) · `floorFollow` Étage de la fiche ouverte · `orientation` · `zones` Zones nommées · `planFeed` Fil posé sur le plan (venu de la rubrique Fil) · `heatmap` Carte de chaleur · `heatMode` Mesure · `heatSpan` Durée |
| Objets (13) | `weaponPads` · `groundWeapons` · `groundSpecial` · `groundStarting` · `vehicles` · `placements` · `placeDropped` · `placeUnnamed` · `objectives` · `flags` · `vip` · `skull` · `bomb` |
| Répliques (10), rubrique nouvelle | `chatterBubbles` Bulles sur la carte · `chatterIcon` Icône de voix · `chatterFeed` Lignes dans le fil · `chatterVoice` Voix. Sous-titre Quelles répliques : `famEnemy` · `famShields` · `famSquadDown` · `famPraise` · `famOther` · `chatterFreq` Fréquence |
| Son (5) | `sound` Son · `catWeapon` · `catGrenade` · `catMelee` · `catEquip` |
| Pied du panneau (1) | `thinBar` Barre de lecture fine (grisée au Standard) |
| Retirés | `feedFilter` (devient les cases à cocher du fil) · `volume` (reste dans la barre de lecture) |

Où trouver les trois réglages « introuvables » : Tueurs et Probabilité de réapparition sont sous le sous-titre « Vies » de Joueurs, lisibles sans clic ; Zones nommées est dans Carte ; la recherche en tête (« tueur », « zone », « réapparition ») les trouve dans toutes les rubriques et dit où ils sont (« Joueurs · Vies »).

## Ce qui change par rapport au panneau actuel

- **Bouton** : une icône de réglages seule ; un point quand les réglages diffèrent de la vue. Le mot « modifié » et le mot « Vue » disparaissent.
- **Menu des vues** (D-5), en tête du panneau : préréglages et vues enregistrées, étoile de la vue d'ouverture (sur n'importe quelle ligne, sans étoile = derniers réglages), crayon (renomme et rattache à un mode), corbeille, « Enregistrer sous un nouveau nom ». Disquette à côté, active seulement s'il y a une différence : sur une vue enregistrée elle la met à jour, sur un préréglage elle demande un nom. Trois vues au plus.
- **Recherche** en tête : filtre par nom à travers les cinq rubriques, avec le chemin de chaque réglage.
- **Rien n'est masqué** (D-14) : un réglage indisponible (match, cadre ou mère éteinte) reste en place, grisé, avec une phrase au survol et au focus clavier. C'est vrai aussi du curseur d'étage, du fil sur le plan, de la barre fine, des filles d'un réglage éteint, de VIP, crâne et bombe dans un match qui n'en a pas. Les réglages grisés ne comptent pas dans le maître de leur rubrique.
- **Répliques** (D-4) : un seul bloc, une rubrique. La rubrique Fil disparaît (il ne lui restait que le fil sur le plan, passé dans Carte).
- **Filtre du fil** (D-11) : des cases par catégorie dans le menu du titre du fil (Éliminations, Objectifs, Armes et bonus, Véhicules, Médailles, Assistances, Répliques), avec « Tout » et « Aucune » ; le titre dit « Tout » ou « 5 sur 7 ». La case « Répliques » est la même que « Lignes dans le fil » (un seul état). Au Cinéma le fil sur le plan ne montre que les éliminations : pas de filtre à y poser.
- **Volume** (D-13) : sorti du panneau.
- **Position** : en Standard le panneau se pose au-dessus de la colonne (fiches, fil) et laisse la carte ; au Cinéma il se pose sur le bord droit, sous l'icône. Le pied (barre fine, « Réinitialiser » et sa confirmation) est une rangée à part, le corps défile au-dessus. Le panneau ne se ferme plus au clic dehors : on règle en regardant la carte (fermeture par l'icône, la croix ou Échap).
- **Infobulles** : une phrase courte chacune.

## Ce que ça coûte à coder

- Table et disponibilité : `settingsTable.ts` (rubrique `fil` remplacée par `repliques`, retrait de `feedFilter` et `volume`, `planFeed` dans `carte`), `settingsAvailability.ts` (`isShown` et `visibleRubrics` laissent place à une disponibilité `{ actif, raison }` ; `masterState` ne compte que les actifs).
- Textes : `settings.i18n.ts` (raisons en FR et EN) ; les infobulles des dictionnaires d'origine (`fr.ts`, `en.ts`, `chatter.i18n.ts`, `lives.i18n.ts`, `relief.i18n.ts`, `respawnForecast.i18n.ts`) sont des paragraphes : à raccourcir à une phrase.
- Panneau : `ReplayViewPanel.tsx` (en-tête, recherche, pied), `ReplayRubricTabs.tsx` et `ReplaySettingRows.tsx` (ligne grisée focusable, mode résultats de recherche), `ReplayFloorRow.tsx` (curseur toujours là), nouveau `settingsSearch.ts` (logique pure) et `ReplaySettingSearch.tsx`.
- Vues : `ReplayViewChips.tsx` et `ReplayMyViews.tsx` fusionnés en `ReplayViewsMenu.tsx` ; `ReplayViewMenu.tsx` (icône et point) ; `ReplayQuickAccess.tsx` (raisons issues de la nouvelle disponibilité).
- Fil : `ReplayFeedFilterMenu.tsx` (cases), `feedFilterLogic.ts`, `useFeedFilter.ts`, `useFeedFilterChoice.ts`, `replayPreferences.ts` et `settingsMigration.ts` (le filtre unique mémorisé devient un ensemble de catégories), `viewPresets.ts` et `savedViews.ts` (Combat = éliminations seules, Objectif = objectifs et répliques).
- Position : `useAnchoredPanel.ts` (colonne en Standard, bord droit au Cinéma), `useDismissable` (pas de fermeture au clic dehors).
- Tests à réécrire : disponibilité, maître, préréglages, migration des préférences, panneau, accès rapide, menu du fil.

## À trancher

1. **Menu des vues : A (dans le panneau, recommandé) ou B (au bord de la carte) ?** B permet de changer de vue sans ouvrir le panneau, au prix d'une commande de plus au bord de la carte.
2. **Icône de voix** : D-4 parle de trois interrupteurs ; j'en garde un quatrième parce que l'icône s'affiche même son coupé. À garder, ou à lier aux bulles ?
3. **Fermeture au clic dehors** : je l'ai retirée pour que la carte reste utilisable pendant le réglage. D'accord, ou on la garde comme aujourd'hui ?
