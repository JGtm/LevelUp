# 0.4 — De l'effet de dégât à l'arme (2026-12-06)

Mesure d'un agent Fable en lecture seule sur le parc du poste (1 457 rejeux, 1 449 505 touches, décodeur v1.7.1), revérifiée
par le pilote sur pièces (`damagetag/data/labels.tsv` du module v1.7.1 : 17d6bd23 Sentinel Beam, 7e6a7461 Disruptor,
f3c1f9a8 Bandit Evo / M392 Bandit partagé, fc1ca9c2 Mk51 Sidekick ; `replay/document_hits.go`, `cleDeTouche`). Table de tous
les effets vus : `04_effets_table.tsv` (une ligne par effet : volume au parc et en Fiesta 1.13, cause, propriétaire
libfilmshell, nom du décodeur, montants, projectiles, part sans arme de tir, arme de tir dominante).

## Méthode : effet -> identifiant d'arme du document

- L'identifiant d'arme du document vaut `(tag weap << 32) | variante`, la variante `0x42c9679f` étant `"default"`
  (libfilmshell `src/game/items_data.rs` ; décodeur `filmshell/unarmed.go`, `internal/grammar/weaponv3/canon.go`).
- **Source 1, la table du décodeur** : `damagetag/data/labels.tsv` (468 effets, 115 nommés), lue par `damagetag.Lookup` et
  déjà utilisée par `killsource` (`internal/facts/killsource/label.go`, `sourceTruthOf`) ; le nom mène à l'identifiant par
  le catalogue `filmshell/catalogue.go` (table inverse `weaponNameToID`, non exportée).
- **Source 2, le propriétaire libfilmshell** (`src/game/damage_data.rs`, colonne `weapon` = « the weapon that deals it, when
  exactly one does ») : couvre les véhicules que la table du décodeur ne nomme pas. Comparer par arme, pas par filiation de
  tag (VK78, Shock Rifle, Banshee et Wasp ont un propriétaire qui n'est pas un ancêtre du tag du film).
- Les deux sources ne se contredisent jamais : 1 105 156 touches portent les deux, 100 % d'accord.
- Comparer sur les 32 bits hauts : le MA5K vaut `…e7232c0f` au catalogue et `…e7232c0b` dans les films.

## Couverture

| | Parc | Fiesta 1.13 |
|---|---|---|
| Touches | 1 449 505 | 247 794 |
| Sans arme de tir (`w`) | 10,5 % | 30,1 % |
| Arme par le propriétaire libfilmshell seul | 78,5 % | 17,0 % |
| Arme par la table du décodeur | 96,7 % | 98,4 % |
| Table du décodeur, sinon propriétaire | 99,0 % | 99,2 % |
| Accord avec `w` quand les deux existent | 99,8 % | 99,5 % |
| Ni effet ni `w` | 0,8 % | 0,4 % |

La Fiesta 1.13 utilise ses propres effets (fc1ca9c2 Sidekick, 67db304a MA40, 83225b95 BR75, 7d012346 S7…), sans propriétaire
mais nommés par la table du décodeur. Les désaccords restants viennent d'un `w` périmé (Sentinel Beam, dégât continu du
Disrupteur).

## Effets sans arme unique ou à répétition

| Effet | Touches parc / Fiesta 1.13 | Ce que c'est | Comportement |
|---|---|---|---|
| 17d6bd23 | 70 605 / 69 521 | Sentinel Beam, 12 pts | Une touche par trame ; 99,1 % sans tir rattachable |
| 8b1f83ee | 11 733 en Fiesta | Sentinel Beam, 3,5 pts | Idem ; 96,9 % sans tir |
| 7e6a7461 | 33 139 / 1 890 | Disrupteur, dégât sur la durée, 1 pt | 12,6 touches par tir ; 38,5 % plus de 0,5 s après le tir |
| eea85c26 | 9 012 / 8 781 | Disrupteur, zone, rayon 1,5 | 1,27 touche par tir |
| 7fe3cedc | 11 401 / 11 129 | Disrupteur, coup direct 7 pts | 1 touche par tir |
| f3c1f9a8 | 30 761 / 233 | Bandit, projectile partagé par M392 et Bandit Evo | L'effet ne tranche pas ; seul `w` départage |
| ffebe84e, d1e01803 | 1 634, 566 | Souffle partagé Disrupteur / Shock Rifle | Arme ambiguë |
| 0e7eac6d | 6 750 en Fiesta | Crémateur, zone rayon 2,2 | 1,40 touche par tir, 59 % après 0,5 s |
| 0000d580, ec919da5 | 29 995, 3 781 en Fiesta | Needler | 1,36 à 1,41 touche par tir |
| 13ff7bdf | 5 915 en Fiesta | Calcineur (Heatwave) | 1,24 touche par tir |
| cf2285af, 1b6370f9 | 2 105, 4 989 en Fiesta | Carabine à impulsion | 1,94 et 1,34 touche par tir |

Témoins de la méthode : MA40 1,03 et BR75 1,02 touche par tir. Aucun drapeau d'effet ne signale un dégât sur la durée ; le
rayon ne marque que les zones. La publication garde une touche par (auteur, unité, trame), sans l'effet dans la clé.

## Conséquences pour la table des règles (0.6)

- Arme d'une touche : table du décodeur, puis propriétaire libfilmshell, puis `w` (amende D-6, décision du pilote : les
  chiffres la tranchent).
- Bandit : `w` départage les deux variantes quand il existe ; sinon la famille.
- Le compte des touches à répétition (Sentinel Beam, dégât continu du Disrupteur, zones) se règle sur l'API par la mesure
  de 0.2, pas a priori.
