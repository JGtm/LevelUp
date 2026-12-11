package archlint

// film_facade_surface_test.go — LE COMPTEUR DE SURFACE DE LA FRONTIERE DU DECODEUR.
//
// # POURQUOI IL EXISTE (lot 4.1.1-a, 2026-09-17)
//
// La facade `film/decfilm` pese 166 declarations exportees, et RIEN NE LE COMPTAIT : le chiffre
// ne vivait que dans trois commentaires (`decfilm.go:22`, ADR 0034 `:340` et `:511`), tous
// ecrits a la main et tous deja perimes (163 avant la fusion du lot 3.4.1). La seule borne
// effective etait le plafond de 500 lignes par fichier (`film_file_size_test.go`), soit ~20
// symboles de marge au rythme mesure (446 lignes / 166 symboles = 2,69 L par symbole).
//
// M4 AJOUTE a cette frontiere sans rien lui retirer, et c est la raison d etre de ce compteur :
// 4.1 y ajoute une porte d ecriture et une porte de lecture des faits, 4.4.1 les quatre
// revisions de couche la ou la facade n en exporte qu une. Sans ce test, la surface grossit sans
// qu aucune mesure ne le dise (note de preparation de M4, §1.2 et §1.4).
//
// CE N EST PAS UN LOT DE REDUCTION. V16 a reporte 4.3 et la note §1.3 a ecarte le lot « 4.0
// facade reduite » : ce test MESURE, il ne prescrit pas. Un plafond qui descend est le sens de la
// marche ; il se descend DANS LE COMMIT qui retire le symbole.
//
// # ET LA REDUCTION N ARRIVERA PAS : DECISION V25 (2026-09-18, utilisateur, cloture de M4)
//
// « Laisser les deux facades telles quelles, avec un ratchet. » La reduction de la facade (166) et
// de la surface compagnon (257) est NON RETENUE — ce n est plus un report, c est une decision, et
// elle est consignee a l ADR 0034
// (annexe `docs/adr/0034-annex-history.md`, section « State reached at M4 », D-1). CONSEQUENCE POUR CE FICHIER : il n est plus la mesure
// d entree d un lot a venir, il est LA SEULE CHOSE qui tient la ligne — d ou la phrase
// [exigenceDeJustificationDatee] dans ses trois messages d erreur.
//
// Mesure re-verifiee a la cloture de M4 (base `896a9ce04`) : facade **166**, INCHANGEE depuis la
// cloture de M3 — la projection de la note de preparation (« M4 augmente la facade ») est refutee
// par la mesure, les portes neuves de 4.1 et les deux accesseurs de revisions de 4.4.1 servant
// `replaybuild`, qui importe la couche de publication directement. Le compagnon, lui, est passe de
// 245 a **258**, chaque marche datee ci-dessous.
//
// # LA METHODE DE COMPTAGE, ECRITE ET REPRODUCTIBLE EN UNE COMMANDE
//
// Un plafond dont la valeur ne se reproduit pas n est pas un ratchet. Les deux mesures sont donc
// reproductibles a la main, et les commandes sont LE controle croise du compte par AST :
//
//	# (a) surface de la facade
//	grep -cE '^(const|type|var|func) [A-Z]' \
//	  libs/film/decfilm/decfilm.go
//	#   -> 166 sur a5d15e634
//
//	# (b) plafond compagnon : IDENTIFIANTS DISTINCTS cites hors de film/, tests compris
//	find apps/go-api -name '*.go' -not -path '*/film/*' -print0 \
//	  | xargs -0 grep -hoE '\breplay\.[A-Z][A-Za-z0-9_]*' | sort -u | wc -l
//	#   -> 245 sur a5d15e634
//
// Definitions, sans lesquelles les valeurs ne sont pas reproductibles :
//
//   - PERIMETRE (a) : le SEUL fichier `film/decfilm/decfilm.go`, declarations de premier niveau
//     (colonne 0) dont le nom est exporte. Le test les compte par `go/parser` ; le grep ci-dessus
//     est le controle croise, et les deux rendent le meme nombre.
//   - PERIMETRE (b) : tout fichier `.go` du module DONT LE CHEMIN NE CONTIENT PAS `/film/`,
//     TESTS COMPRIS, y compris les occurrences en COMMENTAIRE — c est ce que le grep voit, et la
//     mesure doit etre celle de la commande ecrite, sinon elle ne se reproduit pas.
//   - IDENTIFIANTS DISTINCTS, JAMAIS OCCURRENCES. Les occurrences valent 1 277 sur la meme base
//     et ne mesurent que la verbosite du code appelant.
//   - CONTROLE CROISE DE (b) : restreindre l ensemble aux seuls fichiers qui IMPORTENT
//     `halo_infinite/film/replay` rend 244 sur cette base, et l unique ecart est nomme :
//     `replay.TestScanFilmPlayerTableCableLeCompteurDeBuildInconnu`, un NOM DE TEST cite dans le
//     commentaire d en-tete de `internal/sync/killcollector/cle_inconnue_test.go:13`. Le lecteur
//     qui refait la mesure doit retrouver le meme ecart ; s il en trouve un autre, c est le
//     perimetre qui a bouge.
//   - DATE ET BASE : les valeurs gelees portent leur date et le sha de leur base. Elles se
//     RE-MESURENT a l entree d un lot, jamais ne se recopient d un document.
//
// # LE RATCHET ROUGIT DANS LES DEUX SENS, ET C EST VOLONTAIRE
//
// L egalite, pas l inegalite. Un symbole de plus rougit (c est l objet du compteur) ; un symbole
// de MOINS rougit aussi, parce qu un plafond laisse au-dessus de la mesure reconstitue une marge
// en silence — et une marge silencieuse est exactement ce que les trois commentaires perimes de
// `decfilm.go` ont produit. Les deux sens ont ete prouves par mutation a la main avant le commit
// de pose.
//
// # LE PLANCHER ANTI-MUET
//
// Un compteur qui ne compte plus rien passe au vert. Les deux mesures font donc `t.Fatalf` quand
// le fichier de la facade manque ou quand le compte tombe a zero.

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"testing"
)

// cheminDeLaFacade — le fichier mesure par (a), relatif a la racine du depot.
const cheminDeLaFacade = racineBriqueFilm + "/decfilm/decfilm.go"

// exigenceDeJustificationDatee — LA PHRASE QUE LES TROIS MESSAGES D ERREUR DOIVENT DIRE.
//
// POURQUOI ELLE EST ECRITE UNE SEULE FOIS (regle des 2 copies du depot) : les trois plafonds de
// ce fichier — surface de la facade, plafond compagnon, ventilation par famille — posent la MEME
// exigence, et une phrase recopiee trois fois aurait derive au premier lot qui en reformule une.
//
// POURQUOI ELLE EXISTE (cloture M4, 2026-09-18, decision V25) : la reduction des deux facades est
// NON RETENUE, et ce ratchet est DESORMAIS LA SEULE CHOSE qui tient la ligne. Un message qui dit
// seulement « le plafond a bouge » laisse croire qu on le remonte en changeant le chiffre ; la
// regle du depot est qu une hausse se JUSTIFIE, avec sa date, dans ce fichier — c est ce que
// l historique des montees du plafond compagnon fait deja, ligne par ligne.
const exigenceDeJustificationDatee = "UNE HAUSSE EXIGE UNE JUSTIFICATION DATEE DANS CE FICHIER " +
	"(une ligne : la date, le sha de la base re-mesuree, et les symboles qui la font monter) — " +
	"jamais un chiffre change seul."

// plafondSurfaceFacade — declarations exportees de premier niveau de la facade.
// 170 LE 2026-09-26 (lot J4.2 du PLAN_SUITE_AUDIT_DECODEUR_FILM, base `7e8730281` re-mesuree : 166) :
// QUATRE renvois neufs de la famille `grammar` — `ScanClockOrigin`, `ScanDeaths`, `ScanFilmDeaths`,
// `ScanPlayerIndices`. Ce ne sont pas des symboles NEUFS du decodeur : ce sont les quatre lectures du
// pont d identite que `sync/killcollector`, `replaybuild` et quatre outils `cmd/` appelaient dans la
// couche de publication, descendues en `grammar` (DU-3 = S1, « replay ne decode rien »). Le
// compagnon baisse d autant (281 -> 276, ci-dessous).
// 173 LE 2026-09-26 (lot J4.3, base `4c4452c05` re-mesuree : 170) : L ETAGE UNIQUE du pont d identite
// — `ScanPontDIdentite` et ses deux types, `OptionsDuPont` / `LecturesDuPont`, que
// `sync/killcollector` doit NOMMER pour fournir sa politique (roster de l index) et lire les
// six lectures. Les quatre renvois de J4.2 restent : des tests et `replaybuild` les citent.
// 165 LE 2026-09-26 (lot J4.5, meme base) : HUIT symboles sans consommateur retires. L unique
// consommateur hors du decodeur de `LecteurSur` et `Paquets` (le lecteur de bits et le marcheur de
// paquets), l outil de recherche `cmd/rdata_weapon_scan`, est descendu sous
// `film/research/cmd_rdata_weapon_scan` et lit les couches internes ; avec eux tombent les six
// symboles qu il etait seul a citer (`DecodeFrameRecords`, `FrameConfig`, `NewWorld`,
// `ProfilDeBalayageParDefaut`, `Registry`, `World`). `Inflate` reste : il a des consommateurs de
// production (ADR 0034, amendement du 2026-09-26 bis, D-2).
// 167 LE 2026-09-27 (lot J8.7, sous-lot objectives, base `5fad0cc93` re-mesuree : 165) : les replis
// d `objectives` comptes EN DONNEES (decision 1 du superviseur) — `StatRecordsAvecReplis` (le balayage
// du statborg qui rend ses comptes a `replaybuild`) et l alias `ComptesDesReplisObjectifs` (le champ
// qui les porte jusqu aux options de la cuisson).
// 176 LE MEME JOUR (sous-lot replaybuild) : NEUF constantes de nom de repli (`Nom*`, famille `fallback`)
// que `replaybuild` et `sync/replayartifacts` DECLENCHENT eux-memes et ne peuvent citer que par la
// facade — la hausse que la decision 4 du superviseur accepte.
// 185 LE MEME JOUR (sous-lot collecteur) : NEUF constantes de nom de plus, celles des replis que
// `sync/killcollector` declenche sur le compteur de sa passe.
// 186 A LA FUSION DE J7 (2026-09-27, `feat/suite-audit-decodeur-j7` dans `feat/suite-audit-decodeur`) :
// les deux hausses s ADDITIONNENT — J8.7 (+20, ci-dessus) et le correctif killsource « carte
// obligatoire » de J7 (+1, base `cb6d9e96a` re-mesuree : 165) : UN renvoi neuf, `ErrCarteAbsente`.
// Sans carte du match, `killsource.Decode` refuse le film au lieu de le decoder aux largeurs d une
// autre carte (regle utilisateur « pas de repli ») ; le collecteur doit NOMMER cette erreur pour
// classer le film « mis de cote » et non « panne », comme la cle de film inconnue.
// 187 LE 2026-09-28 (lot J8.7-bis, base `48f7fb143` re-mesuree : 186) : UN alias neuf, `ReplisALaConsultation`
// (famille `objectives`). Les deux replis qui se declenchent a la LECTURE des series nommees et du resolveur
// d identite par manche se comptent par evenement distinct dans un enregistreur PAR DOCUMENT ; la cuisson
// (`replaybuild`) le cree — ses propres lectures (actions nommees, signaux du drapeau, pont par manche) y
// notent deja — et le passe aux options du rejeu : elle doit NOMMER le type. Aucune constante `Nom*` n entre
// dans la facade (les trois noms neufs sont verses par `replay`).
// 181 LE 2026-11-08 (decouplage de la brique film, item 4.6b, base `7eb05c19e6` : 179) : DEUX constantes neuves,
// `ErrUnknownBuild` et `ErrUnknownFormat` — le contrat d erreurs typees de l ADR 0034 D-4 rendu nommable
// (`errors.Is`) par un consommateur hors du module, qui ne peut pas importer la couche `profile` ; decision
// du pilote du 2026-11-08.
// 182 LE 2026-11-10 (plan v8.1.2, item 4.3, base `85b5513c77` re-mesuree : 181) : UN renvoi neuf,
// `ResultatDeBotsSansKillFeed`. Un match sans aucun frag n a pas de kill-feed, `Decode` rend `ErrNoKillFeed`
// avant son roster, et `replaybuild` n avait alors aucun bot a donner au registre d identite : les six vies
// des trois bots de `5da6fd30` restaient sans nom alors que BOT_METADATA les declare. La lecture ne peut
// pas se poser dans `killsource` (toute modification de la couche monte `killsource.Rev` et perime les faits
// du parc entier, decision du 2026-11-09) ; elle vit hors couche, dans `decfilm/bots_sans_kill_feed.go`, et
// ce renvoi est le seul symbole qu un appelant hors du module en cite.
// 180 LE 2026-11-22 (montee du decodeur v1.5.0, premiere etape) : les deux constantes `NomPrecisionParArmePasseSautee` et
// `NomDistancesDeToucheDesactivees` quittent la facade avec le retrait de la precision par film : -2, famille `fallback`.
// 181 LE 2026-11-22 (montee du decodeur v1.5.0, version finale) : UNE constante neuve, `ObjectiveTypeVip`, famille
// `objectives` : la cuisson (`replaybuild.objectiveFamilyOfVariant`) la passe a `NamedEventsFrom` sur une variante VIP,
// que `ObjectiveTypeOf` ne reconnait pas ; le VIP nomme ainsi ses actions dans `objectives[]`.
// 182 LE 2026-12-10 (montee du decodeur v1.11.1, base re-mesuree sur ce tag) : UNE constante neuve, `OriginOtherSource`,
// famille `killsource` : l origine « autre source » d une arme, introduite par le decodeur apres v1.9.5 et jamais
// comptee ici ; +1, famille `killsource`.
const plafondSurfaceFacade = 182 // 2026-12-10 — decodeur v1.11.1 : +1 (OriginOtherSource) ; 2026-11-22 — decodeur v1.5.0 : 182 - 2 (deux noms de repli retires) + 1 (ObjectiveTypeVip) ; cf. l historique ci-dessus

// plafondSurfaceReplay — identifiants `replay.<Symbole>` DISTINCTS cites hors de `film/`.
//
// 1,5 fois la facade : c est la mesure qui dit ou est le vrai poids de la frontiere (note de
// preparation de M4, §1.3 point 4). L ADR 0034 en annoncait 239 a la cloture de M2 (section M2,
// aujourd hui dans `docs/adr/0034-annex-history.md`).
//
// HISTORIQUE DES MONTEES, une ligne par commit qui la fait bouger — c est ce qui rend le ratchet
// lisible plutot qu une valeur qui change sans raison ecrite :
//
//	245  4.1.1-a (2026-09-17, base a5d15e634)  pose du compteur
//	246  4.1.1-c (2026-09-17)                  `replay.FilmFacts` nomme dans le godoc de
//	                                           `domain/title/registry_film_facts.go` (la
//	                                           distinction avec `.facts.json`)
//	253  4.1.2   (2026-09-17)                  la bascule : `replaybuild` cite les sept symboles
//	                                           du fichier de faits (`FilmFactsFile`,
//	                                           `FilmStatborg`, `DecodeFilmFactsEntete`,
//	                                           `DecodeFilmFactsFile`, `EncodeFilmFactsFile`,
//	                                           `BuildFromFacts`, `BuildFromFilmAvecFaits`)
//	255  fusion  (2026-09-18, integration 4.2)  la montee de schema 62 : `replaybuild/kills.go`
//	                                           cite `DeathsPathsCoverage` et `DeathsPathTally`
//	                                           pour publier `coverage.deathsPaths`. RE-MESURE A
//	                                           L ENTREE de la fusion (`comm` sur les deux
//	                                           inventaires : 2 ajouts, 0 disparition) — un
//	                                           plafond gele sur la base d un lot rougit a la
//	                                           fusion sur tout ce qui a grossi ailleurs.
//	257  4.4.1   (2026-09-18)                  le verdict par couche : `replaybuild` cite
//	                                           `RevisionsCourantesDesCouches` et `FamilleDeRevision`,
//	                                           les deux seuls symboles par lesquels un paquet hors du
//	                                           decodeur peut connaitre les revisions courantes (les
//	                                           quatre couches vivent sous `film/internal/`, le
//	                                           compilateur les refuse). RE-MESURE A L ENTREE du lot :
//	                                           255 sur la base fusionnee, 257 apres.
//	258  5.1.7   (2026-09-19)                  la ventilation des vies de vehicule : l instrument
//	                                           `replaybuild/ventilation_vies_research_test.go` cite
//	                                           `replay.VehicleScan` — le type que l observateur rend
//	                                           a l etape `vehicles`, et la SEULE facon de mesurer la
//	                                           cause par vie sans redeviner une largeur. Un seul
//	                                           symbole neuf. RE-MESURE A L ENTREE du lot : 257 sur
//	                                           `50136328c`, 258 apres.
//	259  5.1.5   (2026-09-19)                  la montee de schema 63 : `replay.VehicleCycle`, le
//	                                           type publie du cycle de reapparition par
//	                                           emplacement, cite par le convertisseur jumeau
//	                                           `service/replayview/convert_vehicles.go`. Un seul
//	                                           symbole neuf — `returnProgress` n en ajoute AUCUN,
//	                                           il reutilise `replay.GaugePoint`, deja cite par le
//	                                           meme convertisseur pour la jauge des zones.
//	                                           RE-MESURE A L ENTREE du lot : 258 sur `8b8d93c87`,
//	                                           259 apres.
//	260  5.2-A   (2026-09-20)                  la montee de schema 64 : `replay.ZoneGaugeRamp`, le
//	                                           span de rampe de jauge qui porte `capturingTeam`,
//	                                           cite par le convertisseur jumeau
//	                                           `service/replayview/convert_objectives.go`. Un seul
//	                                           symbole neuf : le champ `GaugeRamps` de
//	                                           `ZoneState` n en ajoute AUCUN, `replay.ZoneState`
//	                                           etant deja cite par le meme convertisseur.
//	                                           RE-MESURE A L ENTREE du lot : 259 sur `65e5c0731`,
//	                                           260 apres.
//	263  ajsup-E (2026-09-21)                  le correctif des ARMES DE BASE (constat utilisateur
//	                                           sur `b1ad85eb` : l Empaleur classe « arme de base »
//	                                           alors que le loadout de depart est egal pour tous).
//	                                           La cause est que le canal `loadouts` est publie sur
//	                                           une grille d images-cles GLOBALE, jamais au spawn :
//	                                           le convertisseur doit donc ECARTER une emission qui
//	                                           suit une prise d arme de la meme vie, et il nomme
//	                                           pour cela les natures de prise du film —
//	                                           `replay.PickupWeapon`, `replay.WeaponTaken`,
//	                                           `replay.WeaponSwapped`. TROIS symboles neufs, tous
//	                                           dans le seul `sync/replayartifacts/padtiers_prises.go` ;
//	                                           les canaux eux-memes (`Pickup`, `WeaponChange`,
//	                                           `GroundWeapon`, `Track`) n en ajoutent AUCUN, ils
//	                                           sont lus par champ sur `ReplayDocument`, deja cite.
//	                                           Les comparer a des litteraux aurait evite la montee
//	                                           en recreant le vocabulaire du film hors du film :
//	                                           c est exactement ce que la frontiere interdit.
//	                                           RE-MESURE A L ENTREE du lot : 260 sur `1840d0cbc`,
//	                                           263 apres.
//	262  5.3.6   (2026-09-21)                  la montee de schema 65 : `replay.Stance` et
//	                                           `replay.StanceCoverage`, l intervalle d etat de
//	                                           mouvement et sa couverture, cites par les deux
//	                                           convertisseurs jumeaux
//	                                           `service/replayview/convert_inventory.go` et
//	                                           `convert_coverage.go`. DEUX symboles neufs — le
//	                                           champ `Stances` du document et celui de `Coverage`
//	                                           n en ajoutent aucun, `replay.ReplayDocument` et
//	                                           `replay.Coverage` etant deja cites.
//	                                           RE-MESURE A L ENTREE du lot : 260 sur `0fc6a3349`,
//	                                           262 apres.
//	265  fusion serie 5 -> feat/v75 (2026-09-22)  les deux rangs ci-dessus sont INDEPENDANTS (ajsup-E : +3 natures
//	                                           de prise d arme ; 5.3.6 : +2 pour replay.Stance et
//	                                           replay.StanceCoverage) et se cumulent : 260 + 3 + 2 = 265,
//	                                           re-mesure a la fusion.
//	269  retours du rejeu M4a (2026-09-23)       +4 : le registre des armes de vehicule pose a la
//	                                           requete (`replay.VehicleWeapon`,
//	                                           `replay.VehicleWeaponMount`, `replay.VehicleWeaponKey`,
//	                                           cites par `service/replay_vehicle_weapons.go` et
//	                                           `replayview`) et la reference de vie des pieces
//	                                           montees (`replay.VehicleLifeRef`, `replayview`).
//	                                           RE-MESURE A L ENTREE du lot : 265 sur `b74c8f294`.
//	273  retours du rejeu M7 (2026-09-24)        +4 : le verdict de decor de carte pose a la requete
//	                                           (`replay.VehicleScenery`, `replay.VehicleSceneryLife`,
//	                                           cites par `service/replay_vehicle_scenery_rule.go`
//	                                           et `replayview`) et les deux fins de vie que la
//	                                           regle de pose lit (`replay.VehicleEndFilmEnd`) et que
//	                                           son test ecarte (`replay.VehicleEndDestroyed`). La
//	                                           regle elle-meme vit dans le service : ses constantes
//	                                           et fonctions n entrent pas dans cette surface.
//	                                           RE-MESURE A L ENTREE du lot : 269 sur `cd60b6ac5`.
//	275  rr(m3)  (2026-09-24)                  la montee de schema de la vague D des « retours
//	                                           rejeu » (69 sur la branche, 70 a l integration) :
//	                                           `replay.KeyframeCoverage` (sante de la
//	                                           marche d image-cle, lot M3.1) et
//	                                           `replay.BirthLoadoutCoverage` (dotations de
//	                                           naissance, lot M3.2), cites par le convertisseur
//	                                           jumeau `service/replayview/convert_coverage_armes.go`.
//	                                           DEUX symboles neufs — les champs `Coverage.Keyframes`,
//	                                           `Coverage.BirthLoadouts`, `Loadout.Src`/`K` et
//	                                           `WeaponChange.K` n en ajoutent aucun.
//	                                           RE-MESURE A L ENTREE du lot : 265 sur `fe7079f41`,
//	                                           267 apres ; a l integration de la vague D
//	                                           (2026-09-24), sur la vague C (269) : 271 ; a la
//	                                           fusion de la campagne a jour (M7 compris, lot
//	                                           D-fix) : 273 + 2 = 275.
//	278  rr(m4b) (2026-09-24)                  la montee de schema 71 (le tir continu) : le calque
//	                                           racine `bursts` et sa couverture, cites par le
//	                                           convertisseur jumeau `service/replayview/
//	                                           convert_tir_continu.go` — `replay.FireBurst`,
//	                                           `replay.FireBurstHole`, `replay.ContinuousFireCoverage`.
//	                                           TROIS symboles neufs ; les champs `ByUnit`,
//	                                           `UnitOtherIndex`, `ShotsByUnit`, `TirsParPlace` n en
//	                                           ajoutent aucun. RE-MESURE A L ENTREE du lot : 275 sur
//	                                           `c9ef97ec6` (feat/rr-vague-d).
//	280  audit(J3.4) (2026-09-26)              les gardes de l appelant comparees a la bascule
//	                                           (constat RA1-1) : `replaybuild` nomme l EN-TETE des
//	                                           faits (`replay.FilmFactsEntete`, garde dans ses
//	                                           entrees de cuisson) et derive les gardes des options
//	                                           (`replay.GardesDe`). DEUX symboles neufs, re-mesure
//	                                           sur la base `08293ae55` : 278.
//	281  audit(J3.5) (2026-09-26)              la cle de cuisson COMPLETE (constat RA1-4) : le test
//	                                           de la bascule de `replaybuild` fabrique des faits
//	                                           frais pour une entree de catalogue, donc nomme
//	                                           `replay.EmpreinteDeCle`. UN symbole neuf.
//	276  audit(J4.2) (2026-09-26)              BAISSE : les lectures du pont d identite quittent la
//	                                           couche de publication pour `grammar` (DU-3 = S1).
//	                                           CINQ identifiants disparaissent hors de `film/` —
//	                                           `Death`, `PlayerIndexTable` (devenus `types.X`),
//	                                           `ScanClockOrigin`, `ScanFilmDeaths`,
//	                                           `ScanPlayerIndices` (devenus `decfilm.X`) ;
//	                                           `ScanDeaths` reste cite par deux commentaires
//	                                           historiques de
//	                                           `film_finalise_predicate_test.go`. Re-mesure sur
//	                                           `7e8730281` : 281.
//	277  audit(J8.7) (2026-09-27)              les replis comptes EN DONNEES (decisions 1 et 2 du
//	                                           superviseur) : `replaybuild` pose le champ d options
//	                                           que l assemblage verse au compteur
//	                                           (`replay.ReplisHorsBalayage`). UN symbole neuf,
//	                                           re-mesure sur la base `5fad0cc93` : 276.
//	278  J12.3   (2026-09-30)                  les diagnostics des couches (ADR 0034 D-4) : les
//	                                           orchestrateurs hors de `film/` (`replaybuild`,
//	                                           `sync/killcollector`, `cmd/killsource`,
//	                                           `cmd/oddball-terrain`, `cmd/statnames-sweep`)
//	                                           journalisent par `replay.JournaliserDiagnostics`.
//	                                           UN symbole neuf, re-mesure sur la base `e3e322b74` :
//	                                           277.
//	291  emprise-vies V1 (2026-09-28)           +13, le placement des vies et les porteurs lus au
//	                                           sync.
//	                                           HUIT par `replaybuild`, qui appelle desormais le pont
//	                                           par manche, les gardes de mode et les entrees des
//	                                           calques de porteur DEPLACES dans `replay` pour que
//	                                           le sync les partage sans copie : `PontParManche`,
//	                                           `NouveauPontParManche`, `GardesDeLaVariante`,
//	                                           `EntreeDuDrapeau`, `EntreeDuCrane`,
//	                                           `EntreeDeLaCouronne`, `EntreeDeLaBombe`, et
//	                                           `PortagesAuSync` (nomme dans le commentaire de
//	                                           `matchfacts.go`). CINQ par le temoin du collecteur
//	                                           (`sync/killcollector/emprise_v1_temoin_research_test.go`) :
//	                                           `PlacementDesVies`, `EntreePlacement`,
//	                                           `FragDuJournal`, `PlacementVie`, `BilanPlacement`.
//	                                           RE-MESURE A L ENTREE du lot : 278 sur `6466b11ef`
//	                                           (`comm` des deux inventaires : 13 ajouts, 0 retrait).
//	293  emprise-vies V2 (2026-09-29)           +3 -1, le placement des vies ecrit par le collecteur
//	                                           (`sync/killcollector/placement_des_vies.go`), qui
//	                                           lit les porteurs au sync : `EntreePorteursAuSync`,
//	                                           `BilanPortages`, `IntervalleDePort`. UN RETRAIT :
//	                                           `PointObjective`, que `replaybuild/flagspawns.go` et
//	                                           son test ne citent plus — la projection des socles
//	                                           vit dans `replay` (`MapObjectivesEntry.SoclesDeDrapeau`,
//	                                           une methode : aucun identifiant compte en plus).
//	                                           RE-MESURE A L ENTREE du lot : 291 sur `e893ed8dd`
//	                                           (`comm` des deux inventaires : 3 ajouts, 1 retrait).
//	298  emprise-vehicules L7.2 (2026-09-30)    +5, la ressource vehicules ecrite au fil de l eau
//	                                           (`sync/replayartifacts/vehicletakes.go`) : `ProjectVehicleTakes`,
//	                                           `PairVehicleFrags`, `VehicleFragRef`,
//	                                           `VehicleFragsCoverage`, `VehicleFragsNoSource`. Les
//	                                           tests citent les raisons et la provenance `film` en
//	                                           LITTERAUX (oracles independants), donc ne comptent pas.
//	                                           RE-MESURE A L ENTREE du lot : 293 sur `707d4e983`
//	                                           (`comm` des deux inventaires : 5 ajouts, 0 retrait).
//	297  fusion J11.6 (2026-10-01)              `origin/feat/v75` (emprise-vies, emprise-vehicules)
//	                                           fusionnee dans `feat/suite-audit-decodeur` : les deux
//	                                           histoires ci-dessus partent de 278 (rr(m4b)) et sont
//	                                           INDEPENDANTES. Branche de l audit : -1 net (+4
//	                                           `FilmFactsEntete`, `GardesDe`, `EmpreinteDeCle`,
//	                                           `ReplisHorsBalayage` ; -5 `Death`, `PlayerIndexTable`,
//	                                           `ScanClockOrigin`, `ScanFilmDeaths`,
//	                                           `ScanPlayerIndices`, descendus dans `types` et
//	                                           `grammar` par J4.2). Emprise : +20 net (291, 293, 298
//	                                           ci-dessus). Le test d integration du rattrapage
//	                                           convergent (`cmd/levelup/..._placement_integration_test.go`)
//	                                           citait `Death` et `PlayerIndexTable` sous `replay` :
//	                                           reecrits `types.X` a la fusion, ils ne comptent pas.
//	                                           RE-MESURE A LA FUSION : 278 - 1 + 20 = 297 (`comm`
//	                                           des inventaires des deux tetes et de l arbre fusionne).
//	298  fusion J12 (2026-10-01)                `feat/suite-audit-decodeur` (`8b894a677`, 297)
//	                                           fusionnee dans `feat/suite-audit-decodeur-j12`
//	                                           (`78d8d5482`, 278) : les deux histoires ci-dessus
//	                                           (J12.3 a 278, J11.6 a 297) sont INDEPENDANTES. +1 sur
//	                                           la branche du plan : `replay.JournaliserDiagnostics`
//	                                           (J12.3), qu emprise ne citait pas. Aucun retrait.
//	                                           RE-MESURE A LA FUSION : 297 + 1 = 298 (`comm` des
//	                                           inventaires des deux tetes et de l arbre fusionne).
//	299  revue finale D2 (2026-10-02)           base `06afd4566` re-mesuree a 298. +1 :
//	                                           `replay.VerserLesReplisDuContexte`, la porte par
//	                                           laquelle le collecteur verse le rapport de SON contexte
//	                                           de film (la table de versement vit dans `replay`,
//	                                           sous ADR 0034 DU-2 (c) ; la recopier serait une
//	                                           seconde table). Aucun retrait.
//	301  lot F des ajustements (2026-10-14)     base `origin/feat/v75` (`d33f21227`) re-mesuree a 299.
//	                                           +2 : `replay.Knockback` et `replay.KnockbackCoverage`,
//	                                           le calque des poussees et sa couverture, que le jumeau
//	                                           servi (`service/replayview`) convertit comme chaque
//	                                           calque (ADR 0034 D-7). Aucun retrait.
//	309  citations Halo 5 E3 (2026-10-16)       base `27947da10` re-mesuree a 306. +3 :
//	                                           `replay.AttachShieldlessKills`, `replay.ShieldlessKillsInput`,
//	                                           `replay.ShieldlessKillRef` : les frags sans bouclier du
//	                                           resume d usage, que `replayartifacts` et le backfill
//	                                           alimentent depuis le fil des morts en base. Aucun retrait.
//	310  backlog E8.1 (2026-10-17)              base `d8356df11` re-mesuree a 309. +1 :
//	                                           `replay.EntreeDesPositions`, l entree de
//	                                           `BuildKillPositions` (couples, morts du journal pour la
//	                                           regle du tueur posthume D-17, compteur de replis) : six
//	                                           entrees ne tiennent plus en parametres. Aucun retrait.
//	312  backlog E8.1 (b) (c) (2026-10-18)      base `9d8879471` re-mesuree a 310. +2 :
//	                                           `replay.LectureDuBord` (occupation des vehicules et leur
//	                                           nuage, decision D-16) et `replay.LireLesVehicules` (le nuage
//	                                           `ti=40` lu comme la cuisson le lit ; PositionsDesVehicules
//	                                           jusqu au 2026-11-10, qui ajoute les records de creation), que
//	                                           la passe des positions du collecteur fournit. Aucun retrait.
//	314  decouplage D2, item 2.8 (2026-10-29)  base `86b7924a1` re-mesuree a 312. +2 :
//	                                           `replay.EquipmentOutcomeFamilies` et `replay.UsageFamilySpawnsPiece`,
//	                                           la copie jumelle du perimetre du bilan d equipement que le
//	                                           decodeur porte depuis qu il n importe plus
//	                                           `domain/equipmentusage` ; le garde-rail de LevelUp
//	                                           (`domain/equipmentusage/jumeau_film_test.go`) les compare a
//	                                           l original (regle 6). Aucun retrait.
//	315  decouplage D2, item 2.9 (2026-10-29)  base `464f7feb8` re-mesuree a 314. +1 :
//	                                           `replay.Text`, le libelle par langue propre au decodeur
//	                                           (il n importe plus `internal/i18n`) ; LevelUp le convertit
//	                                           dans `replaylabels` (`TexteVersFilm`, `TexteDepuisFilm`) et
//	                                           son garde-rail de fil (`fil_jumeau_test.go`) le nomme.
//	                                           Aucun retrait.
//	316  decouplage D2, item 2.11 (2026-10-29)  base `0bfe57feb` re-mesuree a 315. +1 :
//	                                           `replay.ContinuousWeaponKeys`, les cles d arme que la table
//	                                           des chassis declare a tir continu ; la garde de LevelUp
//	                                           (`internal/filmcorpus/armes_continues_registre_test.go`) la
//	                                           confronte au registre du titre, que la brique ne charge plus.
//	                                           Aucun retrait.
//	319  destructions de vehicule (2026-11-12)  base `923644b919` re-mesuree a 316. +3 :
//	                                           `replay.VehicleDestruction`, `replay.VehicleDestroyer` et
//	                                           `replay.VehicleDestructionCoverage`, les trois types du bloc de
//	                                           destruction du schema 109 que le document servi projette
//	                                           (`service/replayview`) ; la parite exige une decision par
//	                                           champ du document du decodeur. Aucun retrait.
//	320  pas de la page (2026-11-13)             base `6bb63bff25` re-mesuree a 319. +1 :
//	                                           `replay.HistoricalFrameIntervalMS`, le pas d'un document sans
//	                                           `frameIntervalMs` ; `replaybuild.HistoricalFrameIntervalMS` le relit
//	                                           (le pas de cuisson, lui, est `CookFrameIntervalMS`). Aucun retrait.
//	328  montee du decodeur (2026-11-15)        base `010e65bbc4` re-mesuree a 320. +8 : `replay.Medal`,
//	                                           `replay.MedalCoverage`, `replay.ScoreAction`,
//	                                           `replay.ScoreActionCoverage`, `replay.ClockSample`,
//	                                           `replay.RespawnCountdown`, `replay.MatchRules` et
//	                                           `replay.ClocksCoverage`, les types des calques des schemas
//	                                           117 a 121 que le document servi projette (`service/replayview`) ;
//	                                           la parite exige une decision par champ. Aucun retrait.
//	329  fins de vie du schema 123 (2026-11-15)  base `ee35b45882` re-mesuree a 328. +1 :
//	                                           `replay.LifeEndCoverage`, la couverture `coverage.tracks.lifeEnds`
//	                                           que le document servi projette (`service/replayview`). Aucun retrait.
//	331  reapparitions lues au film (2026-11-15)  base `82e6969d12` re-mesuree a 329. +2 :
//	                                           `replay.EndReasonReleased` et `replay.EndReasonDeleted`, les deux
//	                                           fins de vie que l'entree de l'occupation traduit
//	                                           (`sync/replayartifacts`, `finDeLaPiste`). Aucun retrait.
//	335  schema 125 du decodeur (2026-11-16)       base `c96242b8aa` re-mesuree a 331. +4 :
//	                                           `replay.Hit`, `replay.Damage`, `replay.ShotStat` et
//	                                           `replay.HitCoverage`, les types des touches, des degats et du bilan de
//	                                           tirs que le document servi projette (`service/replayview`). Aucun retrait.
//	332  coup d envoi unique (2026-11-18)          base `c804e8fbbd` re-mesuree a 335. -3 :
//	                                           le detecteur `DetectT0Film` et ses types `T0FilmTrack`, `T0FilmPoint`,
//	                                           que seule la commande supprimee `cmd/backfill_t0_film` citait (le coup
//	                                           d envoi se lit tel que le document le publie, ADR 0050). Aucun ajout.
//	338  decodeur v1.5.0 (2026-11-22)               base 332 (apres la fusion de la version) re-mesuree. +6 : `replay.Reload`,
//	                                           `replay.ReloadCoverage`, `replay.Elimination`,
//	                                           `replay.EliminationCoverage`, `replay.StanceControlCoverage` et
//	                                           `replay.MedalLabel`, les types que le document servi projette
//	                                           (`service/replayview`) : rechargements, eliminations avec leurs marques,
//	                                           commande de deplacement, et la table des medailles que le decodeur
//	                                           declare desormais. Aucun retrait.
//	339  decodeur v1.6.0 (2026-11-24)               base 338 re-mesuree. +1 : `replay.OptionsVitesse`, le porteur du
//	                                           nombre de fils du decodeur (`replay.Options.Vitesse`), que
//	                                           `replaybuild` pose depuis la configuration de l installation. Aucun retrait.
//	341  decodeur v1.6.1 (2026-11-24)               base 339 re-mesuree. +2 : `replay.Gesture` et `replay.GestureCoverage`,
//	                                           les types des gestes du joueur (coup de melee, lancer amorce) que le
//	                                           document servi projette (`service/replayview`). Aucun retrait.
//	342  piste R des repliques (2026-11-25)         base 341 re-mesuree sur la base 1d00ee5869. +1 : `replay.Chatter`, le type d une
//	                                           replique de Spartan (instant, joueur, son, nom court) que le document servi
//	                                           projette (`service/replayview`) depuis que l ecran les lit. Aucun retrait.
//	343  montee du decodeur v1.7.0 (2026-11-29)     base 342 re-mesuree sur `11cd1b53b5`. +2 -1 : `replay.EntreeDuDrapeauAvecScripts` et
//	                                           `replay.ScriptsDuFilm` remplacent `EntreeDuDrapeau` dans `replaybuild` : les scripts de
//	                                           mode du film fondent le verdict du drapeau (un film de grande bataille a rafales periodiques
//	                                           reste sinon sans pont d identite). Un retrait : `EntreeDuDrapeau`, qui n est plus cite sous le prefixe `replay`.
//	344  precision par arme d Infinite (2026-12-07)  base 343 re-mesuree sur `405afd229e`. +1 : `replay.WeaponStat`, la ligne par arme du
//	                                           bilan de tir (`shotStats[].weapons[]`, schema 130) que `sync/replayartifacts` projette en
//	                                           base (`match_weapon_accuracy`). Aucun retrait.
const plafondSurfaceReplay = 344 // 2026-12-07 — precision par arme : 343 + 1 ; cf. l historique ci-dessus

// plafondsParFamilleFacade — la surface de la facade VENTILEE PAR PAQUET D ORIGINE.
//
// LA FAMILLE EST LE PAQUET DE DESTINATION DU RENVOI, pas la section du godoc de `decfilm.go` :
// les deux divergent, et c est mesure (note §5, decouverte 9 — 10 alias de `film/types` sont
// ranges sous les sections `source` / `killsource` / `objectives`). Le total est le meme ; la
// ventilation par paquet est celle qui se reproduit par AST.
//
// A quoi elle sert : un total qui ne bouge pas peut cacher un symbole retire d un cote et ajoute
// de l autre. La ventilation nomme alors la couche qui a grossi.
var plafondsParFamilleFacade = map[string]int{
	"grammar":    45, // 2026-09-30 — J12.4 : -1 (BuildBipedTracks) ; 2026-09-26 — J4.2 : +4 (lectures du pont) ; J4.3 : +3 (etage du pont) ; J4.5 : -7 (DecodeFrameRecords, FrameConfig, LecteurSur, NewWorld, ProfilDeBalayageParDefaut, Registry, World)
	"objectives": 40, // 2026-11-22 — decodeur v1.5.0 : +1 (ObjectiveTypeVip, famille VIP des actions nommees) ; 2026-09-27 — J8.7 : +2 (StatRecordsAvecReplis, ComptesDesReplisObjectifs) ; 2026-09-28 — J8.7-bis : +1 (ReplisALaConsultation) ; 2026-10-03 — lot 2.6 de la RI sur 129512162 : -1 (CaptureBurstTimes, re-exporte depuis signaux ; total inchange)
	"killsource": 37, // 2026-12-10 — decodeur v1.11.1 : +1 (OriginOtherSource) ; 2026-09-26 — lot J3.3 : `decfilm.Rev` renvoie a `killsource.Rev` (la famille `facts` disparait avec son paquet ; total inchange) ; 2026-09-27 — carte obligatoire (J7) : +1 (`ErrCarteAbsente`) ; 2026-10-02 — retrait des replis nuls (DU-7) : -1 (`XUIDNamePrefix`)
	"fallback":   21, // 2026-11-22 — decodeur v1.5.0 : -2 (NomPrecisionParArmePasseSautee, NomDistancesDeToucheDesactivees, retires de la facade) ; 2026-09-27 — J8.7 : +18 (noms des replis declenches par replaybuild, sync/replayartifacts et sync/killcollector) ; 2026-10-02 — retrait des replis nuls (DU-7) : -6 (noms des replis retires)
	"types":      10,
	"profile":    10, // 2026-11-08 — item 4.6b : +2 (ErrUnknownBuild, ErrUnknownFormat)
	"source":     6,  // 2026-09-26 — J4.5 : -1 (Paquets)
	"weaponscan": 5,
	"weaponv3":   4,
	"positions":  2,
	"signaux":    1, // 2026-10-03 — lot 2.6 de la RI sur 129512162 : +1 (CaptureBurstTimes, lu par la grammaire ; venu de la famille objectives, total inchange)
	// 2026-11-10 — item 4.3 : +1, `ResultatDeBotsSansKillFeed`, le seul renvoi de la facade vers du code
	// du paquet lui-meme (`bots_sans_kill_feed.go`) et non vers une couche : il n a donc pas de paquet de
	// destination, d ou cette famille, qui ne doit jamais depasser un symbole.
	"(aucune)": 1,
}

// TestSurfaceDeLaFacadeDuDecodeur : (a) — le compte par AST, et sa ventilation par famille.
func TestSurfaceDeLaFacadeDuDecodeur(t *testing.T) {
	parFamille, total := surfaceDeLaFacade(t)
	if total == 0 {
		t.Fatalf("zero declaration exportee lue dans %s : le compteur ne compte plus rien "+
			"(fichier vide, parseur en echec, ou la facade a DEMENAGE — deplacer "+
			"`cheminDeLaFacade` avec elle)", cheminDeLaFacade)
	}
	if total != plafondSurfaceFacade {
		t.Errorf("surface de la facade : %d declarations exportees, plafond gele a %d.\n"+
			"Ce test rougit DANS LES DEUX SENS : au-dessus, la frontiere a grossi (c est ce que "+
			"le compteur mesure) ; en dessous, baisser la constante DANS CE COMMIT — un plafond "+
			"laisse au-dessus de la mesure reconstitue une marge en silence.\n%s\n"+
			"Controle croise : grep -cE '^(const|type|var|func) [A-Z]' decfilm/decfilm.go (a la racine du depot de la brique du decodeur, pas sous apps/go-api)",
			total, plafondSurfaceFacade, exigenceDeJustificationDatee)
	}
	for famille, n := range parFamille {
		plafond, connue := plafondsParFamilleFacade[famille]
		if !connue {
			t.Errorf("famille %q (%d symbole(s)) absente de `plafondsParFamilleFacade` : une "+
				"couche neuve traverse la facade sans etre comptee — l inscrire avec sa valeur.",
				famille, n)
			continue
		}
		if n != plafond {
			t.Errorf("famille %q : %d symbole(s), plafond gele a %d.\n%s",
				famille, n, plafond, exigenceDeJustificationDatee)
		}
	}
	for famille, plafond := range plafondsParFamilleFacade {
		if _, vivante := parFamille[famille]; !vivante {
			t.Errorf("famille %q est au plafond (%d) mais ne traverse plus la facade : entree "+
				"perimee, la retirer dans le commit qui l a videe.", famille, plafond)
		}
	}
}

// TestSurfaceDeReplayCiteeHorsDuDecodeur : (b) — le plafond compagnon.
func TestSurfaceDeReplayCiteeHorsDuDecodeur(t *testing.T) {
	ids := identifiantsReplayHorsDuDecodeur(t)
	if len(ids) == 0 {
		t.Fatal("zero identifiant `replay.<Symbole>` lu hors de `film/` : le compteur ne compte plus " +
			"rien (perimetre de balayage casse). `replay` (brique du decodeur) est cite par une trentaine de " +
			"paquets — un zero est une panne, pas une victoire.")
	}
	if len(ids) != plafondSurfaceReplay {
		sort.Strings(ids)
		apercu := ids
		if len(apercu) > 12 {
			apercu = apercu[:12]
		}
		t.Errorf("surface de `replay` (brique du decodeur) citee par apps/go-api : %d identifiants distincts, "+
			"plafond gele a %d.\nCe test rougit DANS LES DEUX SENS (cf. en-tete).\n%s\n"+
			"Controle croise : find apps/go-api -name '*.go' -not -path '*/film/*' -print0 "+
			"| xargs -0 grep -hoE '\\breplay\\.[A-Z][A-Za-z0-9_]*' | sort -u | wc -l\n"+
			"Douze premiers lus : %s",
			len(ids), plafondSurfaceReplay, exigenceDeJustificationDatee, strings.Join(apercu, " "))
	}
}

// racineAPIDuCompteur rend `.../apps/go-api`.
func racineAPIDuCompteur(t *testing.T) string {
	t.Helper()
	_, ici, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller a echoue")
	}
	return filepath.Dir(filepath.Dir(filepath.Dir(ici)))
}

// surfaceDeLaFacade compte PAR AST les declarations exportees de premier niveau de la facade, et
// les ventile par paquet d origine.
//
// LA FAMILLE EST LUE DANS LE RENVOI : le qualifieur de paquet de la valeur renvoyee (alias, const,
// var) ou du corps du renvoi (func). Un renvoi qui ne nommerait aucun paquet de couche serait de
// la LOGIQUE posee dans la facade — ce que son en-tete interdit — et sort en famille `(aucune)`,
// donc en famille inconnue, donc en rouge.
func surfaceDeLaFacade(t *testing.T) (map[string]int, int) {
	t.Helper()
	chemin := surDisque(t, cheminDeLaFacade)
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, chemin, nil, 0)
	if err != nil {
		t.Fatalf("analyse de %s : %v — si la facade a DEMENAGE, deplacer `cheminDeLaFacade` "+
			"avec elle", cheminDeLaFacade, err)
	}
	paquets := paquetsImportes(f)
	parFamille := map[string]int{}
	total := 0
	for _, decl := range f.Decls {
		for _, nom := range nomsExportesDeLaDeclaration(decl) {
			total++
			parFamille[familleDuRenvoi(decl, nom, paquets)]++
		}
	}
	return parFamille, total
}

// paquetsImportes rend les noms locaux des paquets importes : l ensemble des qualifieurs qui
// peuvent NOMMER une famille.
func paquetsImportes(f *ast.File) map[string]bool {
	out := map[string]bool{}
	for _, imp := range f.Imports {
		chemin := strings.Trim(imp.Path.Value, `"`)
		nom := chemin[strings.LastIndex(chemin, "/")+1:]
		if imp.Name != nil {
			nom = imp.Name.Name
		}
		out[nom] = true
	}
	return out
}

// nomsExportesDeLaDeclaration rend les noms EXPORTES declares au premier niveau par une
// declaration. Une declaration groupee (`const (...)`) compte chacun de ses noms.
func nomsExportesDeLaDeclaration(decl ast.Decl) []string {
	var out []string
	switch d := decl.(type) {
	case *ast.FuncDecl:
		if d.Recv == nil && d.Name.IsExported() {
			out = append(out, d.Name.Name)
		}
	case *ast.GenDecl:
		for _, spec := range d.Specs {
			switch s := spec.(type) {
			case *ast.TypeSpec:
				if s.Name.IsExported() {
					out = append(out, s.Name.Name)
				}
			case *ast.ValueSpec:
				for _, n := range s.Names {
					if n.IsExported() {
						out = append(out, n.Name)
					}
				}
			}
		}
	}
	return out
}

// familleDuRenvoi rend le paquet d origine d un symbole re-exporte : le PREMIER qualifieur de
// paquet importe rencontre dans la declaration, `nom` servant a isoler le bon `ValueSpec` d une
// declaration groupee.
func familleDuRenvoi(decl ast.Decl, nom string, paquets map[string]bool) string {
	noeud := noeudPorteurDuNom(decl, nom)
	if noeud == nil {
		return "(aucune)"
	}
	famille := "(aucune)"
	ast.Inspect(noeud, func(n ast.Node) bool {
		if famille != "(aucune)" {
			return false
		}
		sel, ok := n.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		if id, ok := sel.X.(*ast.Ident); ok && paquets[id.Name] {
			famille = id.Name
			return false
		}
		return true
	})
	return famille
}

// noeudPorteurDuNom isole la portion de declaration qui porte LA VALEUR RENVOYEE pour `nom` —
// jamais la signature.
//
// LA DISTINCTION EST LA MESURE ELLE-MEME. `func ScanFilmDeaths(f *source.Film) []types.Death`
// NOMME `source` et `types` dans sa signature et renvoie `grammar.ScanFilmDeaths(f)` : sa famille
// d origine est `grammar`, et prendre le premier qualifieur de la declaration rangerait 15
// symboles sous `source` (mesure du 2026-09-17, avant correction). Pour une fonction, seul le
// CORPS compte ; pour un alias, le type renvoye ; pour un `const`/`var`, la valeur (ou le type, a
// defaut de valeur).
func noeudPorteurDuNom(decl ast.Decl, nom string) ast.Node {
	switch d := decl.(type) {
	case *ast.FuncDecl:
		if d.Body == nil {
			return nil
		}
		return d.Body
	case *ast.GenDecl:
		for _, spec := range d.Specs {
			switch s := spec.(type) {
			case *ast.TypeSpec:
				if s.Name.Name == nom {
					return s.Type
				}
			case *ast.ValueSpec:
				for _, n := range s.Names {
					if n.Name != nom {
						continue
					}
					if len(s.Values) > 0 {
						return valeurDuNom(s, nom)
					}
					return s.Type
				}
			}
		}
	}
	return nil
}

// valeurDuNom rend l expression affectee a `nom` dans un `ValueSpec`. Une declaration groupee de
// la facade affecte un nom par valeur ; le cas « moins de valeurs que de noms » (heritage d un
// `const` implicite) retombe sur la premiere valeur, qui est celle qui nomme le paquet.
func valeurDuNom(s *ast.ValueSpec, nom string) ast.Expr {
	for i, n := range s.Names {
		if n.Name == nom && i < len(s.Values) {
			return s.Values[i]
		}
	}
	return s.Values[0]
}

// motifIdentifiantReplay — le MEME motif que le grep de l en-tete, a la lettre.
var motifIdentifiantReplay = regexp.MustCompile(`\breplay\.[A-Z][A-Za-z0-9_]*`)

// identifiantsReplayHorsDuDecodeur rend les identifiants `replay.<Symbole>` DISTINCTS cites par un
// fichier `.go` du module dont le chemin ne contient pas `/film/`.
//
// SUR LES OCTETS BRUTS, ET PAS PAR AST : la mesure doit etre celle de la commande ecrite en
// en-tete, commentaires compris. Un compte par AST serait plus « propre » et ne se reproduirait
// pas a la main — ce qui est precisement le defaut que ce fichier ferme.
func identifiantsReplayHorsDuDecodeur(t *testing.T) []string {
	t.Helper()
	racine := racineAPIDuCompteur(t)
	vus := map[string]bool{}
	err := filepath.WalkDir(racine, func(chemin string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			nom := d.Name()
			if chemin != racine && (strings.HasPrefix(nom, ".") || nom == "node_modules") {
				return fs.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(chemin, ".go") {
			return nil
		}
		rel, rerr := filepath.Rel(racine, chemin)
		if rerr != nil {
			return rerr
		}
		if strings.Contains(filepath.ToSlash(rel), "/film/") {
			return nil
		}
		blob, rerr := os.ReadFile(chemin) //nolint:gosec // chemin derive du module
		if rerr != nil {
			return rerr
		}
		for _, m := range motifIdentifiantReplay.FindAll(blob, -1) {
			vus[string(m)] = true
		}
		return nil
	})
	if err != nil {
		t.Fatalf("balayage de %s : %v", racine, err)
	}
	out := make([]string, 0, len(vus))
	for id := range vus {
		out = append(out, id)
	}
	return out
}
