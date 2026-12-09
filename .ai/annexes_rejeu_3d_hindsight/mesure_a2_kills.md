# Mesure du lot A.2 (regles de kills) sur le parc

Date : 2026-12-09. Avant = v1.9.4 (ed2b8b0). Apres = branche `feat/reprises-hindsight` avec le lot A.2 (la branche contient aussi A.1, tables du fil des morts).

## Methode (verifie)
- Films : archive des films du poste en lecture seule, 1 470 films presents dans la copie du registre (1 605 dans l archive). Un film a la fois, decodes par `decfilm.Decode` avec la carte du registre (catalogue de bornes du depot), meme chemin que la production.
- Oracle : kills par joueur de `match_participants`, dans une COPIE de la sauvegarde `avant-regen-2026-12-07` (la sauvegarde du 12-09 ne contient que shared_social). Le gamertag y est presque toujours vide : joint par `xuid_aliases` de la meme copie. 14 289 joueurs de 1 462 films rapproches.
- Lignes publiees d un film = ses lignes de kill si `LineByLinePublishable`, sinon 0.

## Resultats
| Mesure | Valeur |
|---|---|
| Films decodes dans les deux versions | 1 462 (8 refuses dans les deux : carte absente 3, film illisible 2, decodage refuse 3) |
| Lignes publiees avant / apres | 142 533 / 142 656 |
| Films qui PERDENT une ligne publiee | 0 |
| Lignes de la v1.9.4 absentes ou changees de tueur apres | 0 |
| Films qui gagnent des lignes | 94 (123 lignes) |
| Lignes gagnees par origine | `source-autre-joueur` 71, `source-victime` 52 |
| Joueurs dont l ecart a l API se degrade | 0 |
| Joueurs dont l ecart baisse | 121 |
| Joueurs attribues au-dessus de l API apres | 0 |
| Ecart total (kills API moins attribues), avant / apres | 3 802 / 3 679 |

## Application par regle
- Index deplace (1a) : s applique a 2 films, sans changement de lignes (deja publiables).
- Second index (1b) : ne s applique a AUCUN film du parc ; prouvee par test synthetique seulement.
- Source d un coequipier (2) : 57 films, 71 lignes gagnees.
- Source de la victime au paquet (24) : 52 lignes gagnees (deduit : aucun compteur propre ; l effet des tags de melee d abordage de A.1 n est pas isole).
- Carte du fil vers xuid (23) : champ de plus, aucun effet sur les lignes.
