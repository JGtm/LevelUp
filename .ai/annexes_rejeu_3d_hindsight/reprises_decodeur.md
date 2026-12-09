# Reprises du décodeur : liste fermée (étape A.0)

Date : 2026-12-09. Lecture seule. Notre décodeur : tag `v1.9.4`. Sa copie : `hs/main` au commit `eef64907`,
dossier `third_party/film-decoder/`. Les numéros de ligne renvoient à `inventaire_decodeur.md`.

« vérifié » = relu dans le code des deux côtés, ou obtenu par une commande rejouée. « déduit » = raisonné sans preuve.

## 0. Suppositions, et trois constats qui changent le plan

Suppositions :

- Les chemins de fichiers « chez nous » sont ceux du tag `v1.9.4`. Un fichier marqué « à créer » n'y existe pas (vérifié par la
  liste des fichiers du tag).
- Les effets chiffrés (lignes de kill gagnées, tirs gagnés) sont SES mesures, sur ses films. Aucune n'est refaite sur notre parc.
- Je n'ai décodé aucun film. La seule exécution est un essai de compilation (constat 1).

Constats :

1. **Les 28 symboles ne suffisent pas à faire compiler son hôte** (vérifié). J'ai compilé une copie jetable de son hôte
   (`hs/main`, copies des images de carte et du lecteur rangées dans son module comme en B.1) contre notre `v1.9.4`, avec un
   vérificateur de types qui continue après la première erreur. Résultat : environ 200 erreurs hors `third_party`. Elles couvrent les 28
   symboles, plus des **champs et des signatures** que la liste des symboles ne voyait pas (elle ne comptait que les
   identifiants `replay.X` et `decfilm.X`) : voir le paragraphe 2.3. C'est un plancher : une erreur sur un type absent cache les
   erreurs sur ses champs.
2. **Quatre canaux « déjà chez nous » le sont sous un autre nom et une autre forme** (vérifié). Son hôte lit `doc.Damages`,
   `doc.Actions`, `doc.EntityDamages`, `doc.KillCauses`. Nous publions `damage`, `gestures` et `reloads`, `offUnitDamage`,
   `eliminations`. Le type Go `replay.Damage` existe des deux côtés avec des champs incompatibles (`By` est un pointeur chez
   lui, une valeur chez nous ; `Src` et `Category` n'existent pas chez nous). Les lignes 31, 34, 36, 37 et 38 de l'inventaire,
   classées « oui », demandent donc quand même du travail : elles sont ajoutées au tableau sous les numéros 31a, 31b, 34a, 36a,
   37a, 38a.
3. **La phrase « la mêlée d'abordage ne compte plus comme une touche » du plan (A.7.7) est fausse pour la v1.9.4** (vérifié).
   Ce qui décide qu'un message de dégât est une touche est `damageeffects.EstUneTouche`, qui lit `damageeffects/data/effects.tsv`
   (table reprise de libfilmshell). Dans cette table les effets `00002805` et `00002b4f` sont déjà `melee`, et les deux effets du
   Scrap Cannon déjà `weapon`. Les étiquettes de `damagetag/data/labels.tsv` (ligne 3) ne changent donc ni les touches ni la
   précision ; elles changent la classe et le nom de la cause d'un KILL et son icône. La note de version ne doit pas annoncer un
   changement de touches.

## 1. Tableau des reprises

Couches et révisions de départ (vérifié) : `grammar-2026-12-08`, `killsource-2026-11-10`, `objectives-2026-11-29`,
`profile-2026-11-29`, `source-2026-09-16.2`, schéma des faits 35, schéma du document 130, `UsageSummaryRev` `us8`.
Chez lui : `grammar-2026-12-05.4`, `killsource-2026-12-05.2`, `objectives-2026-12-05.2`, schéma des faits 29, schéma 150.

Abréviations : G = `grammar.Rev` à monter ; K = `killsource.Rev` ; O = `objectives.Rev` ; P = `profile.Rev` ;
F = schéma des faits (35 vers 36, une seule montée pour toute la piste) ; D = schéma du document (130 vers 151, A.6) ;
« table » = fichier de données seul. Une montée de G entraîne K et O (ils hachent sa valeur).

### Lot A.1 : fil des morts

| # | Ce que ça change dans le rejeu | Fichiers de sa copie | Fichiers chez nous | Couche, révision | Dépend de | Risque |
|---|---|---|---|---|---|---|
| 3a | Un kill à la grenade à pointes porte une clé d'arme (`hinf_spike_grenade`), donc une arme par kill et une ligne de statistiques. | `killicon/data/rules.tsv` (ligne `GGGL 3`) | `killicon/data/rules.tsv` (modifier), en-tête `regles=` | table ; K à monter (la sortie d'un kill change) | aucune | faible ; la clé doit exister dans le registre d'armes de l'hôte (question Q18) |
| 3b | Un kill au Scrap Cannon affiche sa vignette (14). | `killicon/data/rules.tsv` (règle `NOM Scrap Cannon`), `damagetag/data/labels.tsv` (`4785ef5e`, `8cf1b446`) | les deux mêmes fichiers (modifier) ; `killicon/killicon_test.go` (effectifs) | table ; K | aucune | faible ; statut « sous réserve » chez lui |
| 3c | Un kill au lance-grenades du Falcon affiche sa vignette pour les trois tags que la règle par banque n'atteint pas. | `killicon/data/rules.tsv` (règle `PORTEUR 1a043c29`), `killicon/killicon_porteur_test.go` (nouveau) | `killicon/data/rules.tsv` (modifier), `killicon/killicon_porteur_test.go` (créer), `killicon/killicon_test.go` | table ; K | aucune | faible ; notre règle `BANQUE veh_un_falcongrenadelauncher` reste |
| 3d | Un kill par mêlée d'abordage ou d'éjection est classé « mêlée » au lieu d'« inconnu ». | `damagetag/data/labels.tsv` (`00002805`, `00002b4f`) | `damagetag/data/labels.tsv` (modifier), `damagetag/damagetag_test.go` (effectifs par classe) | table ; K | aucune | faible |

Les effectifs de `TestCouvertureParClasse` se recalculent sur NOTRE table (57 règles chez nous, 59 chez lui) : ne pas recopier
les siens (déduit).

### Lot A.2 : kills

| # | Ce que ça change dans le rejeu | Fichiers de sa copie | Fichiers chez nous | Couche, révision | Dépend de | Risque |
|---|---|---|---|---|---|---|
| 1a | Un joueur que le film fait passer d'un index à un autre garde son index final : ses lignes de kill sont publiées au lieu d'être toutes écartées. | `internal/facts/killsource/index_motif_deplace.go` (nouveau), `index_motif.go`, `roster.go`, `roster_table_pinning.go` | `internal/facts/killsource/index_motif_deplace.go` (créer), `index_motif.go`, `index_motif_tueurs.go`, `roster.go`, `roster_table_pinning.go`, `rev_chronique.go`, `testdata/` | K | aucune | fort : nos fichiers de roster ont divergé depuis la v1.3.6 (`roster_espace_humains.go`, `roster_releve.go`, `film_table.go` n'existent pas chez lui) ; c'est un portage à refaire, pas une copie (Q12) |
| 1b | Un joueur assis à un index par la table du film et écrit à un autre par la réplication reçoit le second index. | `roster_second_indice.go` (nouveau), `roster.go`, `roster_table_pinning.go` | `internal/facts/killsource/roster_second_indice.go` (créer), mêmes fichiers que 1a | K | 1a (mêmes fichiers) | fort, même raison ; à confronter à notre lecture du siège aux listes de la session |
| 2 | Une mort dont le dégât vient d'un coéquipier de la victime est publiée, créditée comme le fil des morts, et marquée divergente. | `hybrid_autre.go` (nouveau), `hybrid.go`, `kill.go` (`Stats.OtherSource`, nouvelle origine) | `internal/facts/killsource/hybrid_autre.go` (créer), `hybrid.go`, `hybrid_concordance.go`, `kill.go`, `kill_publication.go` | K | aucune | moyen : nouvelle valeur d'origine publiée, que l'hôte doit accepter |
| 24 | Une mort auto-infligée au paquet de la ligne du fil passe avec un tag catalogué. | `match_paquet.go` (nouveau), `hybrid.go` | `internal/facts/killsource/match_paquet.go` (créer), `hybrid.go` | K | 2 (même fichier `hybrid.go`) | faible (2 lignes sur ses films) |
| 23 | Le résultat des kills donne la carte « nom du fil vers identifiant de joueur », et la façade donne la table des joueurs du film : un tueur jamais mort garde ses kills. | `killsource/kill.go`, `decode.go` (`Result.FeedXUIDs`) ; `decfilm/film_table.go` (`FilmPlayerTable`, `ScanFilmPlayerTable`) | `internal/facts/killsource/kill.go`, `decode.go` ; `decfilm/film_table.go` (créer : alias et fonction ; `grammar.ScanFilmPlayerTable` existe déjà) | K ; façade seule pour la table | aucune | faible ; quelle lecture exposer (Q11) |
| 31a | Le document publie la cause de chaque kill (`killCauses[]` : classe, catégorie, source), que l'appelant fournit. | `replay/document_actions_joueur.go` (`KillCause`, `keepKillCausesOfPublishedTracks`), `replay/options.go` (`Options.KillCauses`), `document.go`, `build_inventaire.go`, `layers.go` | `replay/document_kill_causes.go` (créer), `replay/options.go`, `replay/document.go`, `replay/build_inventaire.go`, `replay/layers.go`, `replay/coverage.go` | D | 23 (son hôte remplit les causes avec la carte du fil) | moyen : double de notre `eliminations[]` (Q1) |

### Lot A.3 : grammaire

| # | Ce que ça change dans le rejeu | Fichiers de sa copie | Fichiers chez nous | Couche, révision | Dépend de | Risque |
|---|---|---|---|---|---|---|
| 4 | Sur les films des versions 1.9 et 1.10, une trame ne s'arrête plus sur le message d'activation d'équipement : ce qui suit dans la trame (tir, dégât, mort, geste) est lu. | `internal/grammar/vue_a_charge_activation.go` (nouveau), `vue_a_charges.go` (`case 30`), `vue_a_charge_activation_test.go` | `internal/grammar/vue_a_charge_activation.go` (créer), `vue_a_charges.go` ; si ouverture par build : `internal/profile/ecriture.go`, `internal/profile/rev.go` | G (donc K, O) ; P si ouverture par build | aucune | moyen : deux largeurs supposées par lui, non vérifiables dans libfilmshell (paragraphe 4) ; notre règle ouvre une charge build par build, la sienne partout (Q5) |
| 5 | Chaque dégât porte sa catégorie (tir à la tête, point faible, mêlée silencieuse...). | `internal/grammar/vue_a_charges.go` (`chargeDegatsApres`), `lecture/actions.go`, `actions_du_film.go`, `types/grammar_actions.go`, `replay/filmfacts_actions.go`, `replay/document_actions_joueur.go` (`Damage.Category`), `vue_a_modificateur_test.go` | `internal/grammar/vue_a_charges.go` (ligne du `Skip(bitLen(10))`), `internal/grammar/degats_de_joueur.go` (`DegatLu`), `replay/filmfacts_degats.go`, `replay/filmfacts_schemas.go`, `replay/document_damage.go`, `replay/document_hits.go` selon Q6, `types/testdata/shapes.golden` | G, F, D | aucune | faible côté lecture (le saut est au même endroit, vérifié ; la table des dix noms existe déjà dans `killsource/kill.go`) ; ses fichiers `lecture/actions.go` et `types/grammar_actions.go` n'existent pas chez nous : le champ se pose sur `DegatLu` |
| 8 | Un tir dont l'en-tête dépasse le paquet garde son instant (sans tireur). | `internal/grammar/fire_events.go` (`FireEvent.Truncated`) | `internal/grammar/fire_events.go`, type `FireEvent` | G | aucune | faible ; effet sur notre bilan des tirs à dire (Q13) |
| 34a | Le document publie les dégâts sur une cible sans piste sous la forme que sa scène lit (`entityDamages[]`). | `replay/document_actions_joueur.go` (`EntityDamage`, `buildEntityDamages`), `document.go`, `layers.go`, `coverage.go` (`damagesToEntities`) | `replay/document_entity_damages.go` (créer) ou adaptation de son hôte à `offUnitDamage[]` ; `replay/document.go`, `replay/layers.go`, `replay/coverage.go` | D | 31a (même décision Q1) | moyen : double de notre `offUnitDamage[]`, qui en dit plus (type de cible, arme) |

### Lot A.4 : mode et score

| # | Ce que ça change dans le rejeu | Fichiers de sa copie | Fichiers chez nous | Couche, révision | Dépend de | Risque |
|---|---|---|---|---|---|---|
| 9 | Le décodeur dit le mode que le match déclare (catégorie de variante, puis options de la variante du film), sans passer par le nom de la variante. | `internal/facts/objectives/declared_mode.go`, `declared_mode_test.go` (nouveaux), `decfilm/declared_mode.go` (nouveau) | les trois mêmes fichiers (créer) ; `internal/facts/objectives/rev.go`, `testdata/objectives_rev.golden` | O (empreinte, valeur à décider : aucune sortie de la couche ne lit ce code chez lui) | 10 | moyen : sa table d'options est mesurée sur 54 films à lui, à remesurer sur notre parc |
| 10 | La façade rend ce que la variante du film déclare (score à atteindre, durée, prolongation, dotation) avec un booléen. | `decfilm/declared_mode.go` (`DeclaredMatchInfo`, `VariantOptionHashes`, alias `DotationDeDepart`) | `decfilm/declared_mode.go` (créer) ; s'appuie sur `decfilm/infos_de_match.go` (`ReadMatchInfo`, existe) et `profile.DotationDeDepart` (existe) | façade seule | aucune | faible |
| 37a | Les calques de porteur s'ouvrent sur le mode déclaré : un film de drapeau sans rafale de capture garde ses portages. | `replay/porteurs_entrees.go` (`GardesDuMode`, `EntreeDuDrapeau` à quatre arguments), `build_objectives_live.go` (`FlagInput.ModeDeclared`), `gardes_de_cuisson.go`, `internal/facts/objectives/flagfilm.go` (`Declared`, `SignalsAgree`), `porteurs_au_sync.go`, `flag_declared_mode_test.go` | `replay/porteurs_entrees.go`, `replay/build_objectives_live.go`, `replay/gardes_de_cuisson.go`, `internal/facts/objectives/flagfilm.go`, `replay/porteurs_au_sync.go` | O ; D | 9 | fort : nous avons réglé le même défaut autrement (verdict par les scripts du film, `EntreeDuDrapeauAvecScripts`) ; signature de `EntreeDuDrapeau` incompatible (Q3, Q4) |
| 38a | La façade porte la table « variante vers score à atteindre ». | `replay/score_target_table.go` (nouveau) | `replay/score_target_table.go` (créer) | aucune | aucune | faible ; copie d'une table de configuration de l'hôte (Q10) |
| 27 | La courbe de score se pose sur un document déjà construit, pour un film encore en cours d'écriture ; un match sans équipe lit ses joueurs aux bons emplacements. | `replay/build_score.go` (`AttachScoreTimeline`), `replay/score_timeline.go` (`ScoreInput.Slots`, `NoTeams`), `score_timeline_players.go`, `internal/grammar/pont_identite.go` | `replay/build_score.go` (`attachScoreTimeline` existe en privé), `replay/score_timeline.go`, `replay/score_timeline_players.go`, `internal/grammar/pont_identite.go` | G si le pont change ; sinon aucune | aucune | moyen : `NoTeams` change la courbe d'un match sans équipe quand l'appelant le pose |

### Lot A.5 : 3D et reste de la liste

Calques que le rejeu 2D lit aussi :

| # | Ce que ça change dans le rejeu | Fichiers de sa copie | Fichiers chez nous | Couche, révision | Dépend de | Risque |
|---|---|---|---|---|---|---|
| 6 | Le tir d'un joueur immobile est posé à sa position tenue au lieu de sortir du calque des tirs. | `replay/shots.go` (`slotTrack.posee`), `coverage_decoder.go`, `shots_tenue_test.go` | `replay/shots.go`, `replay/coverage_decoder.go`, test à créer | D | aucune | moyen : notre `shots.go` a changé depuis la v1.3.6 |
| 7 | Tout enregistrement de tir devient un tir du calque : placé par interpolation, dernier point connu, ou sans position ; la source est publiée (`shots[].ps`). | `replay/shots_remplissage.go` (nouveau), `shots.go` (`slotLePlusProche`), `shots_visee.go`, `vehicle_shots.go`, `build_pistes.go`, `build_calques.go` | `replay/shots_remplissage.go` (créer), les cinq mêmes fichiers (modifier), `replay/coverage.go` | D | 6 | fort : des tirs sans position et des tirs ambigus entrent dans `shots[]` ; les identités de `coverage.shots` changent (Q13) |
| 11 | Un lancer de grenade que rien ne place est posé sur l'échantillon le plus proche au lieu d'être écarté. | `replay/grenades.go` (`locateThrow`), `grenades_auteur_test.go` | `replay/grenades.go` | D | aucune | moyen : le nombre de lancers publiés monte, donc le compte du résumé d'usage (Q14) |
| 12 | Un tir chargé (Pistolet à plasma) est marqué (`shots[].charged`). | `replay/shot_charge.go` (nouveau), `document_schema.go` | `replay/shot_charge.go` (créer), `replay/shots.go` (champ), `replay/build_calques.go` | D | 7 (ordre de pose) | faible ; lit la jauge de `ammoReads`, que nous avons |
| 14 | Sur un film sans tir, une commande de contrôle se rattache au siège du roster : glissade et accroupi réapparaissent. | `replay/postures_de_controle_vies.go`, `build_postures.go`, `postures_de_controle.go`, `tirs_par_place.go` | `replay/document_stances_commandes.go`, `replay/tirs_par_place.go` (ses trois fichiers de postures n'existent pas chez nous) | D | aucune | moyen : portage sur une autre structure |
| 21 | La barre de bouclier d'un point de piste prend le dernier enregistrement de la trame ; les pistes plein débit gagnent les colonnes de vitalité. | `replay/tracks_publication.go` (`vitaliteDuDernierRecord`), `tracks_vitales_seules.go`, `internal/grammar/vitales_sans_position.go`, `visees_lues.go`, `offline_aim.go`, `offline_aim_only.go`, `replay/filmfacts_vitales.go`, `filmfacts_complet.go` | `replay/tracks_publication.go` (lignes de `pt.Sh` / `pt.Hp`), `replay/tracks_vitales_seules.go` (créer) ; lecture : `internal/grammar/canal_des_vitalites.go` (existe, lit déjà la vitalité sans position) | D ; G et F seulement si un champ lu manque à notre canal | aucune | moyen : deux sources de bouclier dans le document (`vitals[]` et les points de piste), Q17 |
| 13 | Une zone d'objectif porte l'identifiant de type de son objet et son étendue verticale. | `replay/objectives_catalog.go` (`TypeID`), `map_objectives.go` (`UpZ`, `DownZ`) | les deux mêmes fichiers | D (champs de `mapObjectives`) | aucune | faible ; l'appelant fournit les valeurs |

Calques propres à la 3D :

| # | Ce que ça change dans le rejeu | Fichiers de sa copie | Fichiers chez nous | Couche, révision | Dépend de | Risque |
|---|---|---|---|---|---|---|
| 15 | Les pings des joueurs sont publiés (`pings[]` : position, auteur, ennemi, lieu). | `internal/grammar/pings.go`, `vue_a_pings.go`, `lecture/paquet_pings.go` (nouveaux), `vue_a_charges.go` (`chargeAppelDeJoueur`), `vue_a_charges_sacs.go`, `vue_a_lecture.go`, `distribuer_tetes.go`, `lecteur.go`, `types/grammar_monde.go`, `replay/document_pings.go` (nouveau), `film_scan_pont.go`, `film_inputs.go`, `options.go`, `build_inventaire.go`, `layers.go` | les mêmes (créer les quatre nouveaux, modifier les autres) ; faits : `replay/filmfacts_*.go` | G, F, D | aucune | moyen : touche la lecture des sacs de propriétés du genre 82, que tous nos kills traversent ; un canal neuf doit entrer dans nos faits persistés (Q7, Q16) |
| 16 | Les grenades posées sur un distributeur sont publiées, avec leur détonation quand on les tire (`grenadeItems[]`). | `replay/grenade_items.go` (nouveau), `build_inventaire.go`, `document.go`, `coverage.go`, `layers.go` | les mêmes (créer le premier) | D | aucune | faible : construit sur ce que le balayage lit déjà |
| 17 | Toute poussée d'un objet par un équipement est publiée (`objectKnockbacks`), pas seulement celle d'un joueur. | `internal/grammar/poussees.go` (`ScanAllKnockbacks`, `ObjectKnockback`), `replay/document_knockbacks.go`, `filmfacts_poussees.go` | les trois mêmes fichiers (existent) | G, F, D | aucune | faible ; `knockbacks[]` ne change pas |
| 18 | Un grappin accroché à un objet (arme au sol) est lu et publié (`grappleLines[].item`). | `internal/grammar/components_biped_anchor.go`, `grapple_state.go`, `types` (`GrappleRead.HasTarget`, `TargetSlot`, `TargetGen`), `replay/grapple_items.go` (nouveau), `grapple_lines.go`, `build.go`, `build_calques.go`, `filmfacts_encode.go`, `filmfacts_decode.go` | les mêmes (créer `replay/grapple_items.go`) | G, F, D | aucune | moyen : des lignes de grappin en plus, donc le compte de tractions du résumé d'usage (Q14) |
| 19 | Une arme de socle reste sur son socle jusqu'à son premier mouvement, le socle se vide à cet instant, et l'arme déplacée porte sa trajectoire. | `replay/ground_weapon_bounds.go` (`gwRestUntil`), `ground_weapon_objects.go`, `ground_weapon_pads.go`, `document_ground_weapon_items.go` (`GroundWeaponFlight`), `ground_weapon_rest_until_test.go` | les quatre mêmes fichiers (existent), test à créer | D | aucune | fort : change les occupations de socle, donc les prises par niveau que l'hôte persiste (Q15) |
| 20 | Les occupations terminées des candidats de socle sont publiées (`padCandidatePicks`). | `replay/ground_weapon_pads.go`, `pad_pickup_dating.go` (`daterLesCandidats`), `build_calques.go` | `replay/ground_weapon_pad_candidates.go`, `replay/pad_pickup_dating.go`, `replay/build_calques.go`, `replay/document.go` | D | 19 (mêmes fichiers) | faible : `padPickups` et sa couverture ne bougent pas chez lui |
| 31b | Le document publie les gestes par vie (`actions[]` : rechargement, lancer amorcé, mêlée, saut) sous la forme que sa scène lit. | `replay/document_gestes.go` (`PlayerAction`, `buildPlayerActions`), `document_actions_joueur.go` (couverture) | `replay/document_actions.go` (créer) ou adaptation de son hôte à `gestures[]` et `reloads[]` ; `replay/document.go`, `replay/layers.go` | D | 31a (même décision Q1) | moyen : double de nos `gestures[]` et `reloads[]`, rangés par place et non par piste |
| 36a | La façade porte les socles d'équipement de la carte et les champs que son hôte pose sur un socle d'arme. | `replay/map_weapon_pads.go` (`EquipmentPadDTO`, `MapWeaponPads.EquipmentPads`, `MapWeaponPadDTO.EquipClass`, `EquipGlow`) | `replay/map_weapon_pads.go` | aucune (couche servie à la demande, hors empreinte) ; golden de forme | aucune | moyen : `Forward`, `Up` et `Scale` sont des tranches chez lui, des pointeurs de tableau chez nous (Q2) |
| 25 | Le balayage d'un chunk est gardé en mémoire d'un décodage à l'autre (gain de vitesse de son application). | `internal/source/chunk_cache.go` (nouveau), `film.go` (`ChunkKey`), `internal/grammar/signaux/statborg_film.go`, `keyframe_datums.go`, `fil_des_kills.go`, `decfilm/decfilm.go` (`SetChunkCaches`) | les mêmes | `source` (empreinte à refiger) | aucune | fort : trois variables de paquet écrites et un interrupteur global, ce que les gardes de l'hôte refusent (Q9) |

Lot A.6 (rappel, hors tableau) : schéma 151, une entrée de chronique, `FORMAT.md`, `replay/structure_test.go`,
`replay/testdata/document_shape.golden`, `types/testdata/shapes.golden`, plafonds de taille de `internal/depottest`.

## 2. Couverture

### 2.1 Lignes « non » (19) et « en partie » (6) de l'inventaire

| Ligne | Classement | Où |
|---|---|---|
| 1 | non | A.2, 1a et 1b |
| 2 | non | A.2 |
| 3 | en partie | A.1, 3a à 3d |
| 4 | non | A.3 |
| 5 | non | A.3 |
| 6 | non | A.5 |
| 7 | non | A.5 |
| 8 | en partie | A.3 |
| 9 | en partie | A.4 |
| 11 | non | A.5 |
| 12 | non | A.5 |
| 13 | non | A.5 |
| 14 | non | A.5 |
| 15 | non | A.5 |
| 16 | non | A.5 |
| 17 | non | A.5 |
| 18 | non | A.5 |
| 19 | non | A.5 |
| 20 | en partie | A.5 |
| 21 | en partie | A.5 |
| 23 | en partie | A.2 |
| 24 | non | A.2 |
| 25 | non | A.5 (au tableau, sous réserve de Q9) |
| 26 | non | exclue |
| 27 | non | A.4 |

Exclues :

- **26**, traduction des journaux et des messages d'erreur vers l'anglais : exclue par D-4.
- **22** (défaut de son assemblage) et **28** (sonde de test) : classées « sans objet » par l'inventaire, hors compte.

Lignes « oui » rouvertes par l'essai de compilation (constat 2) : 10 (A.4), 31 (31a en A.2, 31b en A.5), 34 (34a en A.3),
36 (36a en A.5), 37 (37a en A.4), 38 (38a en A.4). Les lignes 29, 30, 32, 33 et 35 restent « oui », sans travail (déduit :
aucune erreur visible de l'essai ne les concerne, et l'essai est un plancher).

### 2.2 Les 28 symboles

| Symbole | Ligne |
|---|---|
| `replay.AttachScoreTimeline` | 27 |
| `replay.EntityDamage` | 34a |
| `replay.EquipmentPadDTO` | 36a |
| `replay.GardesDuMode` | 37a |
| `replay.GrappleItem` | 18 |
| `replay.GrenadeItem` | 16 |
| `replay.KillCause` | 31a |
| `replay.ObjectKnockback` | 17 |
| `replay.PlayerAction` | 31b |
| `replay.ScoreTarget` | 38a |
| `decfilm.DeclaredMatchInfo` | 10 |
| `decfilm.DotationDeDepart` | 10 |
| `decfilm.DeclaredMode` | 9 |
| `decfilm.DeclaredModeOf` | 9 |
| `decfilm.ModeAssault`, `ModeCTF`, `ModeElimination`, `ModeExtraction`, `ModeFirefight`, `ModeInfection`, `ModeKOTH`, `ModeLandGrab`, `ModeOddball`, `ModeSlayer`, `ModeStockpile`, `ModeStrongholds`, `ModeTotalControl` (13) | 9 |
| `decfilm.ScanFilmPlayerTable` | 23 |

Note : le plan range `ScanFilmPlayerTable` en A.5 et `KillCause` en A.2. Je rattache `ScanFilmPlayerTable` à la ligne 23 (A.2),
où est son seul usage (les kills d'un tueur jamais mort).

### 2.3 Membres manquants hors des 28 symboles (vérifié par l'essai de compilation, plancher)

| Membre que son hôte emploie | Ligne |
|---|---|
| champs du document `Actions`, `Damages`, `EntityDamages`, `KillCauses` | 31b, 5 et Q1, 34a, 31a |
| champs du document `GrenadeItems`, `ObjectKnockbacks`, `PadCandidatePicks`, `Pings` | 16, 17, 20, 15 |
| `replay.Options.KillCauses` | 31a |
| `replay.Damage` : `By` en pointeur, `Src`, `Category` | 5, Q1 |
| `replay.GrappleLine.Item` | 18 |
| `replay.MapWeaponPads.EquipmentPads`, `MapWeaponPadDTO.EquipClass`, `EquipGlow` ; `Forward`, `Up`, `Scale` en tranches | 36a, Q2 |
| `replay.ScoreInput.Slots`, `NoTeams` | 27 |
| `decfilm.Result.FeedXUIDs` | 23 |
| `replay.EntreeDuDrapeau` à quatre arguments | 37a, Q3 |

### 2.4 Contrôle

**Lignes couvertes : 25 / 25** (24 au tableau, 1 exclue avec sa raison). **Symboles couverts : 28 / 28.**
Hors gate : 6 lignes « oui » rouvertes et 9 groupes de membres manquants, tous rattachés à une ligne du tableau.

## 3. Reprises qui changent une sortie existante : ce qui change pour l'hôte

Ajouts purs (rien à dire au-delà du nouveau champ) : 5, 12, 13, 15, 16, 17, 20, 31a, 31b, 34a, 36a, 38a, 9, 10, 23 (côté façade).

| # | Sortie changée | Rejeu 2D | Kills | Précision | Objectifs |
|---|---|---|---|---|---|
| 3a à 3d | cause et icône d'un kill | icônes du fil des morts : grenade à pointes avec arme, Scrap Cannon, lance-grenades du Falcon | arme par kill pour la grenade à pointes ; classe « mêlée » pour l'abordage et l'éjection | aucun effet (vérifié, constat 3) | aucun |
| 1a, 1b, 2, 24 | lignes de kill publiées par la source des kills | plus de lignes du fil avec leur arme | le journal des morts de l'hôte gagne des lignes après son rattrapage ; une nouvelle valeur d'origine et plus de lignes divergentes (ligne 2) ; les résumés par match se recalculent | aucun effet direct | aucun |
| 23 | victimes rattachées par le fil | aucun | des kills d'un tueur jamais mort gardés (déduit : dépend de ce que l'hôte passe) | aucun | aucun |
| 4 | trames lues plus loin sur 35 films des versions 1.9 et 1.10 | des tirs, dégâts, gestes en plus sur ces films seulement | des morts en plus possibles sur ces films | les comptes de tirs et de touches de ces 35 films peuvent monter ; `stoppedFrames` baisse | possible sur ces films (déduit) |
| 8 | événements de tir | aucun (tir sans tireur, non placé ; déduit) | aucun | à mesurer : un tir sans tireur n'entre dans le bilan d'aucun joueur (déduit) | aucun |
| 6, 7 | contenu de `shots[]` et `coverage.shots` | plus de tirs dessinés ; certains sans position (`ps` « none ») ou ambigus, que le lecteur doit savoir écarter ; document plus lourd | aucun | aucun (vérifié : le bilan compte les événements de tir, pas `shots[]`) | aucun |
| 11 | lancers publiés | plus de lancers visibles | aucun | aucun | aucun ; le compte de grenades du résumé d'usage monte |
| 14 | postures | glissades et accroupis en plus sur les films sans tir | aucun | aucun | aucun |
| 18 | lignes de grappin | une traction d'objet devient visible | aucun | aucun | aucun ; le compte de tractions du résumé d'usage monte |
| 19 | occupations de socle, début des armes au sol | un socle reste plein jusqu'au premier mouvement de son arme | aucun | aucun | aucun ; les prises de socle par niveau persistées par l'hôte peuvent changer |
| 21 | `tracks[].points[].sh` / `hp`, colonnes plein débit | la barre de bouclier se remplit jusqu'au bout après une recharge ; fixtures en colonnes à régénérer | aucun | aucun | aucun |
| 37a | ouverture du calque du drapeau | selon Q4 : des portages en plus sur un film de drapeau sans rafale ni script | aucun | aucun | portages et captures de drapeau |
| 27 | courbe de score d'un match sans équipe | selon que l'hôte pose `NoTeams` | aucun | aucun | score |
| A.6 | schéma 151 | tout document rangé se régénère | | | |

Toute montée de `grammar.Rev` change l'empreinte des couches, donc le dossier des rejeux partagés : une seule régénération,
déjà prévue (C.5).

## 4. Le message d'équipement (genre 30) et l'usage d'équipement

Réponse courte : **la lecture du genre 30 n'apporte rien au rejeu au-delà des 35 films des versions 1.9 et 1.10**, et sur ces
35 films elle ne fait que laisser lire la suite de la trame. Elle ne publie aucune donnée d'équipement.

Preuves :

1. **Sa lecture ne garde aucun champ** (vérifié). `chargeActivationDEquipement` ne fait que sauter des bits (poignée, nom de
   variante, mode, cible) et rend « lu ». Aucun type, aucun canal, aucun champ du document n'en sort dans sa copie
   (recherche du nom de la fonction et du message : la charge, son test et trois entrées de chronique, rien d'autre).
2. **Sur 1.11 à 1.13, aucune trame ne s'arrête sur ce genre** (vérifié, annexe `mesure_genre30.md` : 0 sur 1 410 films). Une
   charge absente arrête la lecture au premier message du genre. La version 1.11 n'a aucune trame arrêtée, toutes causes
   confondues (0 sur 1 275 251) ; la 1.13 en a une, la 1.12 en a 743, sur d'autres genres. Donc le message n'est pas écrit
   dans les films de ces versions, sauf à se cacher derrière l'une de ces 744 trames (déduit ; se vérifierait en lisant la
   suite de ces 744 trames une fois leurs genres ouverts).
3. **L'usage d'équipement sur 1.11 à 1.13 ne passe ni par le genre 30 ni par le genre 93** (vérifié). Il se lit sur l'état de
   l'objet porté : son activation (composant i21) et son énergie (i24), publiées dans `carriedEquipment[].uses` et
   `carriedEquipment[].energy` (`internal/grammar/equipement_porte.go`, `replay/document_equipement_porte.go`). S'y ajoutent
   `equipmentEpisodes` (camouflage, surbouclier), `grappleLines`, `translocations` (événement 117), `abilityImpulses`
   (propulseur), `knockbacks` (effet du répulseur), `riftPoses`, `equipmentChanges` (prises et consommations). C'est ce que dit
   la référence des canaux d'équipement, et le code de la v1.9.4 le confirme.
4. **Le genre 93 (`activate_spartan_ability`) est lu pour rester aligné, rien n'en est publié** (vérifié,
   `internal/grammar/vue_a_charges_effets.go`). Seule sa charge « inhibée » se lit, la seule que les films montrent :
   15, 14 et 52 messages sur les versions 1.11, 1.12 et 1.13 (`internal/profile/ecriture.go`). Ce n'est pas un canal d'usage.
5. **Sur les 35 films, le gain est borné** (vérifié, même annexe) : 195 trames sur 45,7 millions. Sur ces versions, d'autres
   genres arrêtent bien plus de trames (16 511 arrêts en 1.10, dont 172 sur le genre 30).

Deux réserves pour le lot A.3 :

- **Les deux largeurs supposées ne se vérifient pas dans libfilmshell** (vérifié sur le clone local, commit `84ad5ec`) : la
  bibliothèque nomme le genre 30 et donne ses domaines de référence, mais son lecteur de charges n'a pas de cas pour lui. La
  preuve doit donc venir des films : les 195 trames se ferment au bit, ou non.
- **Sur les versions 1.9 et 1.10, notre profil dit que la fin de la vue A lue contredit le début de la vue B**
  (`internal/profile/ecriture.go`, preuve de la ligne du build 1.11). Lire plus loin dans ces trames peut donc produire des
  messages faux. Le gate du lot (« aucune section ne baisse ») ne voit pas une hausse fausse : voir Q5.

Ce que la reprise garde comme intérêt : l'unification (même lecture que sa copie sur les vieux films) et 195 trames de moins
arrêtées. Rien pour l'usage d'équipement.

## 5. Questions ouvertes

Aucune n'est tranchée ici.

- **Q1. Canaux en double.** Son hôte lit `damages`, `actions`, `entityDamages`, `killCauses` ; nous publions `damage`,
  `gestures` et `reloads`, `offUnitDamage`, `eliminations`. Publier les deux séries (document plus lourd, deux vérités à tenir)
  ou adapter son hôte aux nôtres dans le fork (B.2) ? Le type Go `replay.Damage` ne peut pas avoir les deux formes : changer
  `By` en pointeur casse la promesse de compatibilité de la v1 ; garder le nôtre impose un autre nom de type pour sa forme.
- **Q2. `MapWeaponPadDTO.Forward`, `Up`, `Scale`.** Tranches chez lui, pointeurs de tableau chez nous. Même choix : casser, ou
  adapter son hôte.
- **Q3. Signature de `EntreeDuDrapeau`.** Quatre arguments chez lui (garde du mode), trois chez nous, plus notre
  `EntreeDuDrapeauAvecScripts`. Ajouter une troisième entrée, ou adapter son hôte.
- **Q4. Verdict « film de drapeau ».** Chez lui, le mode déclaré décide seul et la règle des trois signaux devient un contrôle.
  Chez nous, les scripts du film décident. Lequel prime quand ils divergent ? Décision de produit sur les objectifs.
- **Q5. Genre 30 : ouverture.** Partout comme chez lui, ou build par build derrière `profile.EcritureDuBuild` comme nos genres
  13, 27, 93 et 117 (ce qui monte `profile.Rev`) ? Quel critère de preuve pour 1.9 et 1.10, où la fermeture au bit n'est pas
  établie pour la vue A ? Le chemin « mode 3 avec cible » se lit-il sur un film du parc ? Faut-il garder la poignée et le nom
  de variante au lieu de les sauter (un événement d'activation pour les vieux films) ? Le gate doit-il aussi refuser une
  hausse qui ne se ferme pas au bit ?
- **Q6. Où poser la catégorie d'un dégât.** Le plan écrit `damages[].category` ; notre clé est `damage[]`, et nos touches sont
  `hits[]`. Sur `damage[]`, sur `hits[]`, sur les deux ? La mesure de concordance de C.3 dépend de ce choix.
- **Q7. Faits persistés.** Chez nous la publication rejoue depuis les faits. Chaque canal neuf de la grammaire (pings,
  poussées d'objet, cible du grappin, catégorie du dégât) doit entrer dans notre codec des faits, qui n'est pas le sien
  (schéma 35 chez nous, 29 et un autre en-tête chez lui). Une seule montée à 36 pour toute la piste, ou une par lot ?
- **Q8. Révisions de couche.** Une valeur par couche posée en A.6, ou une par lot ? Un type ajouté au paquet `types` change
  l'empreinte de la couche `source` (il a mis `ObjectKnockback` dans `grammar` pour l'éviter) : monter `source.Rev` ou refiger
  l'empreinte à révision constante ?
- **Q9. Cache de chunks (ligne 25).** Trois variables de paquet écrites et un interrupteur global `SetChunkCaches`. Les gardes
  de l'hôte les refusent (`TestAucunVarDePaquetEcriteDansFilmdec`, `TestFilmdecPackageVarsNeCroitPas` au plafond 23,
  `TestAucuneVarExporteeModifiableDansLeDecodeur`). D-4 dit « tout » : reprendre sous une autre forme (cache porté par
  l'appelant), ou exclure avec l'accord du user ? Son hôte n'appelle aucun symbole de ce cache (vérifié par la compilation).
- **Q10. Table `ScoreTarget`.** C'est une copie de la table `[score_target]` de la configuration de l'hôte. Sa production ne la
  lit plus (elle lit la variante du film) ; seul un de ses tests l'appelle. La porter dans le décodeur (deux copies d'une même
  table), ou retirer ce test dans le fork ?
- **Q11. Table des joueurs du film.** Exposer `ScanFilmPlayerTable` tel quel, ou la lecture « aux listes de la session » que
  notre cuisson emploie ? La façade gagne au moins 18 symboles `decfilm` et une dizaine de `replay` : les plafonds de
  `archlint/film_facade_surface_test.go` de l'hôte sont à relever en C.1.
- **Q12. Portage des kills.** Ses règles (index déplacé, second index) partent de la v1.3.6. Certains de ses cas sont-ils déjà
  couverts chez nous par une autre voie (siège lu aux listes de la session, espace des humains) ? Ses films témoins ne sont
  pas dans notre parc : sur quels films de notre parc prouver chaque règle, et avec quel seuil de non-régression ?
- **Q13. Remplissage des tirs.** Un tir sans position sort à (0, 0) avec `ps` « none » ; un tir ambigu est publié et marqué.
  Le rejeu 2D doit-il les dessiner ? Les lecteurs de `coverage.shots` de l'hôte tiennent-ils ? Le tir tronqué (ligne 8)
  entre-t-il dans `shotEvents` ?
- **Q14. Résumé d'usage.** Les lignes 11 et 18 changent des comptes que `UsageSummaryRev` (`us8`) couvre. Monter à `us9`
  (rattrapage des résumés côté hôte) ?
- **Q15. Socles.** La ligne 19 change les occupations de socle. Faut-il prévoir le rattrapage des prises par niveau dans la
  séquence de production ?
- **Q16. Pings.** Dans la forme brute (genre 120), il n'a pas décidé quelle référence est l'auteur ; aucun de ses films ne
  porte ce genre. Publier ces champs bruts quand même ? Le lieu est un identifiant de chaîne : qui le nomme ?
- **Q17. Bouclier des pistes.** Le rejeu 2D lit-il `tracks[].points[].sh` ou `vitals[]` ? Si les deux restent, lequel fait
  foi ?
- **Q18. Clé `hinf_spike_grenade`.** Sa note dit « absente du registre d'armes ». Le registre de l'hôte doit la connaître,
  sinon le kill sort sans libellé.
- **Q19. Langue du code repris.** Ses fichiers neufs ont des commentaires et des journaux en anglais. D-4 exclut ses
  traductions ; un fichier repris s'écrit-il en français comme le reste du dépôt ?
- **Q20. Témoin d'unification (A.7.5).** « Écarts limités à la liste A.0 » ne peut pas tenir tel quel : sa copie n'a rien de
  ce que nous avons ajouté entre la v1.3.6 et la v1.9.4 (touches, bilan des tirs, éliminations, médailles, 19 champs du
  document absents chez lui, vérifié). Il faut une liste des écarts attendus par section, ou restreindre le témoin aux sections
  reprises.
- **Q21. Chronique.** Une entrée 151 pour toute la piste, ou une par reprise ? Ses numéros 131 à 150 sont-ils cités ?
