# Concordance de la catégorie de touche (hits[].category) avec les têtes

Date : 2026-12-11. Dossier mesuré : `couches-629f91be4244` (1 463 documents lus, tous en schéma 154, décodeur v1.11.1).

## Écart avec la demande (à lire d'abord)

- **Vérifié : aucun des 1 463 documents ne contient `killCauses[]`.** La couche existe dans la liste des couches, mais le décodeur ne la publie que si l'appelant lui passe les causes de mort ; l'archive mesurée n'en a pas. La mesure demandée (catégorie de la mort contre catégorie de la touche) est donc impossible sur ces fichiers.
- **Mesure de remplacement (vérifié) :** la marque `headshot` de `eliminations[]`, tirée du compteur de têtes du tableau des scores du jeu (pas d'une estimation). Elle vaut vrai, faux ou absente (inconnue). Elle dit « mort à la tête », pas la catégorie complète. On ne peut donc comparer que « tête » contre « pas tête », pas la matrice complète des dix catégories de la mort.
- Pour LevelUp, c'est voulu (vérifié dans `internal/domain/replaydoc/kill_cause.go`) : les causes des frags sont rangées à part, un fichier par match dans un sous-dossier des rejeux, produit à l'ouverture du rejeu 3D seulement (`replay3DKillCauses`), et ajoutées au document servi au bureau. La catégorie d'une cause vient de l'état mort de la victime ; la marque de tête du compteur du jeu est une référence au moins aussi sûre pour la question « tête ou pas », qui est celle de l'affichage (déduit). La mesure d'origine demanderait d'ouvrir chaque match en 3D ou un outil qui range les causes en lot : non retenu.

## Méthode

- Horloge (vérifié) : `hits[].t` et `eliminations[].t` sont dans la même horloge du document. Écart entre la dernière touche et la mort : 0 ms pour 68 792 morts, au plus 33 ms pour 86 195 sur 96 171 appariées (fenêtre 2 s). Le décalage `feedMs` ne sert donc pas ici.
- Touche fatale = dernière touche du même auteur sur la même victime à un instant inférieur ou égal à celui de la mort. Les bots (sans identifiant joueur) sont exclus.
- Fenêtre retenue : 500 ms (la quasi-totalité des écarts réels est sous 100 ms ; au-delà, c'est une autre touche plus ancienne). Sensibilité : résultat aussi à 2 000 ms.
- « Touche à la tête » = catégorie `Headshot`. `HeadshotMultiplier` est compté à part (voir limites).
- 144 749 morts dans les documents ; 4 130 sans joueur (bots), 31 341 sans marque tête connue (compteur absent) ; 109 278 morts utilisables. Sans touche fatale dans la fenêtre : 17 878 (500 ms) ou 13 107 (2 000 ms), publiées à part, hors dénominateur.

## Résultats au total (touche = Headshot seul)

| Fenêtre | Morts appariées | Concordance | Têtes retrouvées | Fausses têtes |
|---|---|---|---|---|
| 500 ms | 91 400 | 97,5 % | 93,0 % (30 372 sur 32 670) | 0,05 % (27 sur 58 730) |
| 2 000 ms | 96 171 | 96,8 % | 92,3 % (30 440 sur 32 979) | 0,9 % (555 sur 63 192) |

Matrice (500 ms), mort contre catégorie de la touche fatale :

| Mort | nulle | Headshot | HeadshotMultiplier | AttachedDamage | ChainedProjectile | VehicleTransferDamage |
|---|---|---|---|---|---|---|
| tête | 2 200 | 30 372 | 85 | 0 | 5 | 8 |
| pas tête | 53 705 | 27 | 2 139 | 2 221 | 115 | 523 |

Avec `HeadshotMultiplier` compté comme tête : concordance 95,2 %, fausses têtes 3,7 % (2 166), concentrées sur des armes sans tir à la tête (Rayon de Sentinelle, Bulldog, Fusil traqueur, Pistolet à plasma).

## Par arme (500 ms, touche = Headshot ; armes à au moins 30 morts appariées, hors armes non nommées)

Colonnes : morts appariées, têtes retrouvées (sur les morts à la tête), fausses têtes, concordance.

| Arme | Morts | Têtes retrouvées | Fausses têtes | Concordance |
|---|---|---|---|---|
| BR75 | 18 589 | 93,6 % | 12 | 94,8 % |
| MK50 Sidekick | 16 202 | 95,2 % | 7 | 97,4 % |
| MA40 AR | 15 942 | 85,2 % | 1 | 99,7 % |
| S7 Sniper | 5 418 | 97,1 % | 3 | 98,1 % |
| M41 SPNKr | 4 987 | sans objet | 0 | 99,8 % |
| Bandit EVO | 3 557 | 85,0 % | 1 | 90,2 % |
| Needler | 2 666 | sans objet | 0 | 100 % |
| Rayon de Sentinelle | 2 519 | sans objet | 0 | 100 % |
| CQS48 Bulldog | 1 760 | sans objet | 0 | 99,9 % |
| Disrupteur | 1 557 | 55,6 % (9 morts) | 0 | 99,7 % |
| Déchiqueteur | 1 460 | 91,5 % | 1 | 97,6 % |
| VK78 Commando | 1 352 | 89,6 % | 1 | 93,4 % |
| Ravageur | 1 230 | sans objet | 0 | 99,5 % |
| Fusil traqueur | 1 105 | 79,2 % | 0 | 94,0 % |
| Empaleur | 1 060 | 97,5 % | 0 | 99,7 % |
| Carabine Vestige | 1 030 | 95,5 % | 1 | 96,9 % |
| Fusil électrique | 983 | 77,9 % | 0 | 86,7 % |
| Calcineur, Crémateur, SPNKr à combustible, Hydra, Marteau antigravité, Mutilateur, MA5K Avenger, Carabine à impulsion, Pistolet à plasma | 290 à 1 308 | sans objet | 0 | 98,0 à 100 % |

Les 5 armes les plus fréquentes (BR75, Sidekick, MA40, S7 Sniper, M41) : matrices ci-dessus par arme, sous forme vrai/faux positif/négatif : BR75 13 755 / 12 / 3 875 / 947 manquées ; Sidekick 8 377 / 7 / 7 397 / 421 ; MA40 312 / 1 / 15 575 / 54 ; S7 3 334 / 3 / 1 982 / 99 ; M41 0 / 0 / 4 975 / 12.

## Verdict

- Sens utile à l'affichage (vérifié, 500 ms) : parmi les morts à la tête, 93,0 % ont une touche fatale marquée Headshot (sous 95 %). Parmi les morts sans tête, 0,05 % ont une touche Headshot (très bon).
- Concordance totale (tête contre pas tête) : 97,5 % à 500 ms, au-dessus de 95 %, mais elle est portée par les morts sans tête, majoritaires. Sur les morts à la tête seules, le seuil de 95 % n'est pas atteint.
- Armes à balles principales : BR75 94,8 %, Sidekick 97,4 %, MA40 99,7 % (mais 85 % des têtes retrouvées), S7 98,1 %, Bandit EVO 90,2 %, Commando 93,4 %. Seuil atteint pour Sidekick, MA40, S7, pas pour BR75, Bandit EVO, Commando.
- Lecture déduite : `hits[].category` ne donne presque jamais de fausse tête, mais en rate 7 % (jusqu'à 15 % sur MA40 et Bandit EVO). Un taux de touches à la tête par arme serait plutôt sous-estimé que gonflé. À vérifier : regarder si les têtes manquées viennent d'un message de dégât sans catégorie sur la touche fatale (hypothèse, non testée).

## Limites

- Ce n'est pas la mesure demandée (pas de `killCauses`) ; la catégorie de la mort autre que tête n'est pas mesurée.
- Les morts à compteur de têtes absent (31 341, 22 % des morts) sont exclues ; si ces films diffèrent, le résultat peut changer (déduit).
- La touche fatale est la dernière touche de l'auteur sur la victime : un mort au corps à corps ou à la grenade juste après une touche à la tête peut fausser un cas (marginal, 27 fausses têtes à 500 ms).
- `HeadshotMultiplier` (11 949 touches au total) n'est pas une tête : il suit des morts sans tête dans 96 % des cas appariés (2 139 sur 2 224).
- Les morts de bots et les armes non nommées dans le document (identifiant brut) ne sont pas détaillées.
- Le dossier mesuré est celui d'une seule empreinte de couches du décodeur.

## Décision

Le user, le 2026-12-11 : « Oui 93% c'est bien, ça donne une très bonne idée du rendement ». La catégorie par touche suffit pour afficher un taux de touches à la tête par arme.
