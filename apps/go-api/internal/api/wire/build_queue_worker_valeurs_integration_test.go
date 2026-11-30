//go:build integration && cgo

// Package api — build_queue_worker_valeurs_integration_test.go : CE QUE VAUT LE DOCUMENT CUIT
// PAR L'OUVRIER, ET PAS SEULEMENT SA FORME.
//
// # LE TROU QUE CE FICHIER FERME (registre d'audit 2026-09-05, constat G1)
//
// La preuve voisine (`build_queue_worker_binary_integration_test.go`) fait décoder un VRAI film
// par le VRAI binaire de l'ouvrier, en CI. Elle ne vérifiait jusqu'ici que la FORME du document
// rangé : schéma courant, trajectoires non vides, courbe de score non vide. Une régression qui
// décale l'origine de l'horloge, qui divise par dix le nombre de trajectoires, qui perd un
// joueur du pont d'identité ou qui inverse un camp passait VERTE.
//
// # CE QUE L'ORACLE DE L'API PROUVE, ET CE QU'IL NE PROUVE PAS
//
// Le fixture porte son propre ORACLE : `facts.players[]` (frags, morts, assistances par xuid) et
// `facts.teamScores` viennent du SERVICE HALO, pas du film.
//
// UNE SEULE DES DEUX CONFRONTATIONS EST UN DIFFÉRENTIEL DE DEUX CHAÎNES INDÉPENDANTES, et la
// distinction a été payée par la revue adversariale du 2026-09-06 (F-R1-1) :
//
//   - LE ROSTER, OUI. `assertRoster` vérifie que le film ne NOMME que les joueurs auxquels
//     l'API donne au moins une mort. Les noms de vies sont lus du fil des morts du chunk
//     highlight (`games/halo_infinite/film/replay/deaths_source.go` : « aucune base n'intervient ») ; ils ne
//     passent pas par `facts`. Les deux chaînes sont bien indépendantes, et l'égalité des deux
//     ensembles est un fait, pas une définition.
//   - LES COMPTEURS DE JOUEUR, NON. Le pont d'identité apparie un slot d'entité à un xuid par
//     ÉGALITÉ EXACTE du triplet frags/morts/assistances contre la ligne de l'API
//     (`objectives/slotidentity.go` : `l.Kills == kills[slot] && l.Deaths == ... && ...`).
//     Le TRIPLET-CLÉ de tout joueur publié dans `ScoreTimeline.Players` égale donc, PAR
//     CONSTRUCTION, celui de l'API. C'EST LA CLÉ, PAS LA SÉRIE PUBLIÉE : une régression DE LA
//     CLÉ (le compte d'incréments) ne produit pas un écart de valeur, elle fait DISPARAÎTRE le
//     joueur du calque, parce que son triplet ne désigne plus une ligne unique. Une régression
//     EN AVAL de la clé — grille de frames, cumul par manche, `scoreTicksOf` — déplace la série
//     publiée SANS déplacer la clé, et c'est justement ce que la comparaison de valeurs attrape
//     (cf. `assertCompteursJoueurs`, point 2).
//     La première version de cet en-tête annonçait « 15 compteurs sur 15 exactement égaux à
//     ceux de l'API » comme une confrontation : c'était une propriété que le pont IMPOSE.
//
// D'OÙ LE VRAI DÉTECTEUR DE RÉGRESSION DU PONT : la LISTE FIGÉE des 5 joueurs appariés. Les 3
// joueurs restants ne sont pas publiés du tout (le pont refuse plutôt que de deviner) ; un 4e
// refus, comme un 6e appariement, fait rougir. Ce que la comparaison de valeurs garde en plus
// est décrit sur `assertCompteursJoueurs` : elle est INTERNE à la chaîne du film.
//
// # CE QUI EST FIGÉ COMME MESURE, ET POURQUOI C'EST LÉGITIME
//
// L'origine de l'horloge, le coup d'envoi, la grille (781 frames à 100 ms), le nombre de vies et
// leur répartition par joueur n'ont AUCUN oracle extérieur : ce sont des mesures du film. Elles
// sont recopiées à la main ci-dessous, telles que mesurées le 2026-09-05 sur ce fixture. Leur
// rôle n'est pas de prouver qu'elles sont justes — c'est de faire ÉCHOUER tout changement qui
// les déplace sans que personne ne l'ait voulu. Un changement voulu se solde par une mise à jour
// de ces constantes DANS LE MÊME COMMIT que le changement de décodeur.
package wire

import (
	"sort"
	"testing"

	"levelup/go-api/internal/domain/replaydoc"
	"levelup/go-api/internal/port"
	"levelup/go-api/internal/replaybuild"
)

// oracleJoueur est une ligne de `facts.players[]` du fixture, RECOPIÉE À LA MAIN.
type oracleJoueur struct {
	XUID    string
	Kills   int
	Deaths  int
	Assists int
	TeamID  int
}

// oracleAPI : la feuille de match du SERVICE HALO, recopiée à la main de
// `testdata/film_e2e/c0a82e88/fixture.json` (`facts.players[]`).
//
// ELLE N'EST UN ORACLE INDÉPENDANT QUE POUR LE ROSTER ET LE SCORE DE CAMP. Les triplets
// frags/morts/assistances, eux, servent de CLÉ au pont d'identité (`slotidentity.go`) : un
// joueur publié les porte par construction — cf. l'en-tête et `assertCompteursJoueurs`.
//
// LA RECOPIE EST VOLONTAIREMENT REDONDANTE avec le fichier : `assertOracleFideleAuFixture`
// confronte les deux à chaque exécution, de sorte qu'une retouche du fixture ne puisse pas
// déplacer l'attendu en silence. Sans cette confrontation, lire l'oracle du fichier au moment du
// test rendrait l'assertion auto-validante côté oracle.
var oracleAPI = []oracleJoueur{
	{XUID: "2603225103667623", Kills: 2, Deaths: 3, Assists: 1, TeamID: 1},
	{XUID: "2630521749790773", Kills: 1, Deaths: 4, Assists: 2, TeamID: 1},
	{XUID: "2588623217004373", Kills: 1, Deaths: 3, Assists: 0, TeamID: 1},
	{XUID: "2639041738602226", Kills: 2, Deaths: 4, Assists: 0, TeamID: 1},
	{XUID: "2643148600905879", Kills: 5, Deaths: 0, Assists: 0, TeamID: 0},
	{XUID: "2569104772637498", Kills: 7, Deaths: 2, Assists: 1, TeamID: 0},
	{XUID: "2805158871119453", Kills: 0, Deaths: 1, Assists: 1, TeamID: 0},
	{XUID: "2715607967843624", Kills: 2, Deaths: 3, Assists: 1, TeamID: 0},
}

// oracleScoresCamps : `facts.teamScores` du fixture — 3 captures à 0.
var oracleScoresCamps = [2]int{3, 0}

// Mesures du film, relevées le 2026-09-05 sur ce fixture (cf. en-tête).
const (
	// valeurNbTracks : 22 -> 21 au schema 60 (lot 1.9.13, fusionne le 2026-09-17) : une vie finit a une
	// MORT ECRITE, une fin de manche ou la fin du film — plus a un trou de replication de 5 s. Sur ce
	// fixture, une des 22 pistes etait la seconde moitie d une vie coupee par un tel trou sans mort
	// entre les deux ; elle est recollee a la premiere, le trou devient une LACUNE comptee
	// (`coverage.tracks.gaps`). Le joueur concerne est `2630521749790773` (cf. valeurViesParXUID).
	//
	// Decodeur v1.7.x : la bande des slots de bipedes est prolongee jusqu a la derniere creation de corps
	// lue. Deux corps crees apres la derniere image-cle (slots 535 et 538, au-dela du slot 533 que la
	// bande des images-cles atteignait) ont leur vie : 21 -> 23 pistes.
	valeurNbTracks = 23
	// valeurNbAnonymes : les vies que MEME le nommage final ne resout pas.
	//
	// 2 -> 1 au schema 47 (2026-09-07). Depuis la decision produit « les vies anonymes
	// n existent pas », une piste sans identite est un DEFAUT de nommage : une passe finale la
	// nomme par l OCCUPATION DU SLOT DANS LE TEMPS (unnamed_lives.go). Sur ce fixture elle en
	// resout UNE des deux ; la seconde tombe sur un slot qu aucune vie nommee ne touche et que
	// le pont ne nomme pas — elle reste comptee (`coverage.bridge.unnamedLives`) et alarmee.
	//
	// 1 -> 0 au schema 50 (lot E2, fusionne le 2026-09-09) : le registre d'identite lit le
	// LIEN DIRECT corps -> joueur dans le record de creation du bipede (ti=35). La derniere vie
	// anonyme du fixture est celle de `2643148600905879`, le seul joueur a 0 mort a l'API — que
	// le fil des morts ne pouvait par construction jamais nommer. C'est exactement le gain
	// attendu d'E2 ; la mesure est refigee telle quelle (CI rouge du 2026-09-09, run 34374373099).
	valeurNbAnonymes = 0
	// valeurOriginMS : l'instant de la frame 0 sur l'horloge du fil des éliminations.
	// C'EST LA VALEUR QUE TOUT LE RECALAGE CLIENT SOUSTRAIT (`replayMs = event_time_ms +
	// t0_ms − originMs`) : la décaler d'une seule milliseconde décale tout le rejeu.
	valeurOriginMS int64 = 34870
)

// valeurViesParXUID : combien de VIES NOMMÉES le film attribue à chaque joueur.
//
// CE N'EST PAS LE NOMBRE DE MORTS DE L'API, et il ne faut pas l'y ramener : le fil des morts ne
// nomme une vie que par la mort qui la FERME (`lives.go`), donc une vie ouverte avant le début de
// la grille ou close par la fin de partie n'en reçoit pas d'identité par cette voie.
//
// `2630521749790773` PASSE DE 4 À 5 au schéma 47 (2026-09-07) : le nommage final
// (unnamed_lives.go) lui rend la vie que le fil des morts ne fermait pas, par l'occupation de son
// slot dans le temps. C'est le gain attendu de la décision « les vies anonymes n'existent pas »,
// et c'est le SEUL joueur du fixture qu'il concerne. La mesure reste figée telle quelle.
//
// `2643148600905879` ENTRE au schema 50 (lot E2, 2026-09-09) avec UNE vie : 0 mort a l'API, donc
// jamais nomme par le fil des morts ; nomme par le record de creation de son bipede.
var valeurViesParXUID = map[string]int{
	"2603225103667623": 3,
	"2643148600905879": 1,
	// 5 -> 4 au schema 60 (lot 1.9.13, 2026-09-17) : ce joueur a 4 morts a l API (oracle ci-dessus),
	// donc au plus 5 vies ; sa 5e « vie » etait le morceau d une vie coupee par un trou de
	// replication SANS mort ecrite — recollee, avec sa lacune, a la vie qui la precede.
	// Decodeur v1.7.x : 4 -> 5, la bande prolongee par les creations lues donne au joueur la vie de son
	// dernier corps (slot 538, images 2131 a 2369), creee apres la derniere image-cle.
	"2630521749790773": 5,
	"2588623217004373": 3,
	// Decodeur v1.7.x : 2 -> 3, vie du slot 535 (images 1978 a 2100), creee apres la derniere image-cle.
	"2639041738602226": 3,
	"2569104772637498": 3,
	"2805158871119453": 2,
	"2715607967843624": 3,
}

// valeurJoueursApparies : les xuids que le pont d'identité rattache à un slot d'entité, donc les
// seuls dont le document publie des compteurs vivants.
//
// 2026-09-11 (vague 6) : `2643148600905879` (5 frags, 0 mort, 0 assistance) entre dans la liste.
// Il occupait le slot 12, illisible jusque-là : 0 mort le mettait hors du pont par morts, et son
// compteur d'assistances DEROULE a 60 (deroulage aberrant) le mettait hors du triplet. Borne de
// deroulage a 16 (lot 6.7-B1 item 6) et domaine des compteurs au niveau de l'enregistrement
// (lot 6.11 item 3) : son triplet vaut (5, 0, 0), sa ligne de feuille, et le pont le nomme.
//
// Décodeur v1.3.9 (schéma 124) : les huit joueurs de l'oracle sont publiés. Le tableau des scores
// couvre toutes les places et nomme la ligne par le joueur qu'elle désigne (composant 57), au lieu
// de ne nommer que les triplets uniques ; `2603225103667623` et `2715607967843624` (2 / 3 / 1 tous
// les deux, donc indiscernables par le triplet) entrent. Leurs séries finissent sur les valeurs de
// l'API (boucle `oracleAPI` de [assertCompteursJoueurs]).
var valeurJoueursApparies = []string{
	"2603225103667623",
	"2630521749790773",
	"2588623217004373",
	"2639041738602226",
	"2643148600905879",
	"2569104772637498",
	"2805158871119453",
	"2715607967843624",
}

// valeursDeGrille : ce que la grille du document change sur ce film, mesuré à chaque pas de cuisson que LevelUp a
// pratiqué. FrameCount et DurationMS suivent le pas ; T0FilmMS est le coup d envoi mesuré dans le film : depuis le
// décodeur v1.5.0 il est lu à l horloge de la première manche, et il ne dépend pas du pas (34 819 ms aux deux pas ;
// la ligne de 100 ms portait 35 170 ms, mesuré avant la v1.5.0 : écart voulu, décision du corpus `t0FilmMs`) ;
// Courbe est la SEULE courbe d équipe publiée sur ce film, frame par frame — les
// trois captures, dont le dernier point vaut le score du vainqueur à l API (3). Un pas sans mesure fait échouer le
// test : la figer avant de changer la cadence.
//
// Le pas de 100 ms ne tourne dans aucun test : l ouvrier réel cuit au pas courant de LevelUp, et son processus ne
// reçoit pas de pas imposé. Sa ligne a été REMESURÉE le 2026-11-29 en construisant ce film dans le processus du
// test (`Builder.WithFrameInterval(100)`, mêmes morceaux, mêmes faits) : 781 images, 78 100 ms, coup d envoi 34 819 ms ;
// la même mesure au pas de 33 ms rend la ligne de 33 ms à l identique, ce qui valide la méthode.
type valeursDeGrille struct {
	FrameCount int
	DureeMS    int
	T0FilmMS   int64
	Courbe     []replaydoc.ScoreTick
}

// Decodeur v1.7.x : la bande des slots de bipedes est prolongee par les creations de corps lues, ce qui
// allonge la grille de 4 images au pas de 33 ms (2366 -> 2370, 78 078 -> 78 210 ms) ; le coup d envoi et la
// courbe de score ne bougent pas. La ligne de 100 ms n est pas rejouee par ce test : elle date d avant
// cette prolongation et est a remesurer avant de s en servir.
var valeursParPas = map[int]valeursDeGrille{
	100: {781, 78100, 34819, []replaydoc.ScoreTick{{T: 195, V: 1}, {T: 485, V: 2}, {T: 706, V: 3}}},
	33:  {2370, 78210, 34819, []replaydoc.ScoreTick{{T: 591, V: 1}, {T: 1470, V: 2}, {T: 2141, V: 3}}},
}

// valeursDeLaCuisson rend les valeurs figées du pas de cuisson courant.
func valeursDeLaCuisson(t *testing.T) (int, valeursDeGrille) {
	t.Helper()
	pas := replaybuild.CookFrameIntervalMS()
	v, ok := valeursParPas[pas]
	if !ok {
		t.Fatalf("aucune valeur figée pour le pas de cuisson %d ms : mesurer ce film à ce pas et l ajouter à valeursParPas", pas)
	}
	return pas, v
}

// valeurObjectifsParStat : le calque des actions d'objectif, par nom de statistique.
//
// HISTORIQUE DE CETTE MESURE. Au schéma 39 (2026-09-05), ce film CTF rendait 12 actions
// (8 `kills`, 4 `assists`) et AUCUNE de la famille drapeau : c'était une RÉGRESSION, pas un
// fait du film — le commit `d173b1a8c` (2026-08-28) avait remplacé le pont d'identité par
// triplet par le pont par morts (`deathInstantMin = 3`) au lieu de les combiner, et les joueurs
// à moins de trois morts (les porteurs) sortaient du pont. Le schéma 40 complète le pont par le
// triplet (`RoundIdentity.CompletedByLines`, instruction CTF du 2026-09-06, revue CTF-R2) : les
// 7 slots nommables sont pontés et chacun publie exactement sa ligne de la feuille de match —
// 15 frags, 6 assistances, 1 capture, 1 vol (oracle : `facts` du fixture, sommes des lignes des
// 7 pontés). Le 8e joueur restait non ponté (slot 12 agrégé, assistance lue 60 contre 0).
//
// 2026-09-11 (vague 6) : le 8e est ponté (cf. `valeurJoueursApparies`), et le film publie la
// feuille ENTIÈRE — 20 frags (somme des 8 lignes), 6 assistances, 3 captures (= `teamScores`
// 3 + 0) et 3 vols (chaque capture de ce film commence par un vol ; les deux actions du slot 12
// étaient parmi les `noBridge` du calque du drapeau, cf. `assertPortsDeDrapeau`). Les 60
// assistances fantômes du slot 12 ne sont plus dans le total : bornées puis rejetées, pas
// attribuées. Figé ici pour que le prochain déplacement se voie ; `assertCalquesDObjectif`
// (fichier voisin) porte la confrontation captures = score de la feuille de match.
var valeurObjectifsParStat = map[string]int{"kills": 20, "assists": 6, "flag_captures": 3, "flag_steals": 3}

// assertValeursDuDocument confronte le document cuit par l'ouvrier à l'oracle de l'API et aux
// mesures figées. Appelée par `assertArtefactLivreEtComplet` sur le document que le service de
// rejeu vient de relire — jamais sur une re-cuisson.
func assertValeursDuDocument(t *testing.T, doc replaydoc.ReplayDocument, fx filmFixture) {
	t.Helper()
	assertOracleFideleAuFixture(t, fx)
	assertHorlogeEtGrille(t, doc)
	assertRoster(t, doc)
	assertCompteursJoueurs(t, doc)
	assertScoreCamp(t, doc)
	assertObjectifs(t, doc)
}

// assertOracleFideleAuFixture prouve que la table recopiée ci-dessus EST celle du fichier : sans
// cela, une retouche du fixture déplacerait l'attendu sans qu'aucun test ne le dise.
func assertOracleFideleAuFixture(t *testing.T, fx filmFixture) {
	t.Helper()
	if len(fx.Facts.Players) != len(oracleAPI) {
		t.Fatalf("fixture.json porte %d joueurs, l'oracle recopié en porte %d — recopie périmée",
			len(fx.Facts.Players), len(oracleAPI))
	}
	duFichier := map[string]port.MatchPlayerFact{}
	for _, p := range fx.Facts.Players {
		duFichier[p.XUID] = p
	}
	for _, o := range oracleAPI {
		p, ok := duFichier[o.XUID]
		if !ok {
			t.Fatalf("xuid %s recopié dans l'oracle mais absent de fixture.json", o.XUID)
		}
		if p.Kills != o.Kills || p.Deaths != o.Deaths || p.Assists != o.Assists || p.TeamID != o.TeamID {
			t.Fatalf("oracle recopié périmé pour %s : fixture.json dit %d/%d/%d camp %d, la recopie dit %d/%d/%d camp %d",
				o.XUID, p.Kills, p.Deaths, p.Assists, p.TeamID, o.Kills, o.Deaths, o.Assists, o.TeamID)
		}
	}
	if fx.Facts.TeamScores == nil || *fx.Facts.TeamScores != oracleScoresCamps {
		t.Fatalf("scores de camp du fixture %v ≠ oracle recopié %v", fx.Facts.TeamScores, oracleScoresCamps)
	}
}

// assertHorlogeEtGrille fige l'axe de temps du document : c'est lui que tout le client soustrait.
func assertHorlogeEtGrille(t *testing.T, doc replaydoc.ReplayDocument) {
	t.Helper()
	if doc.MatchID != "c0a82e88-7b3b-419c-a984-13385af99259" {
		t.Errorf("matchId servi %q, attendu celui du fixture", doc.MatchID)
	}
	pas, v := valeursDeLaCuisson(t)
	if doc.FrameCount != v.FrameCount || doc.FrameIntervalMS != pas || doc.DurationMS != v.DureeMS {
		t.Errorf("grille : %d frames à %d ms pour %d ms, attendu %d/%d/%d",
			doc.FrameCount, doc.FrameIntervalMS, doc.DurationMS, v.FrameCount, pas, v.DureeMS)
	}
	if doc.OriginMs == nil {
		t.Errorf("originMs ABSENT : l'origine n'est plus établie sur ce film (attendu %d ms)", valeurOriginMS)
	} else if *doc.OriginMs != valeurOriginMS {
		t.Errorf("originMs = %d ms, attendu %d ms — TOUT le recalage du fil des éliminations est décalé d'autant",
			*doc.OriginMs, valeurOriginMS)
	}
	if doc.T0FilmMs == nil {
		t.Errorf("t0FilmMs ABSENT : le coup d'envoi n'est plus mesuré (attendu %d ms)", v.T0FilmMS)
	} else if *doc.T0FilmMs != v.T0FilmMS {
		t.Errorf("t0FilmMs = %d ms, attendu %d ms", *doc.T0FilmMs, v.T0FilmMS)
	}
}

// assertRoster fige les vies publiées ET les confronte à l'oracle : le film ne nomme QUE les
// joueurs que l'API donne morts au moins une fois — le seul joueur à 0 mort (2643148600905879)
// (Depuis E2, schema 50 — 2026-09-09 : ce joueur a 0 mort EST nomme, par le record de creation de son bipede.)
// est aussi le seul absent du roster nommé. C'est un fait des deux chaînes, pas une tautologie.
func assertRoster(t *testing.T, doc replaydoc.ReplayDocument) {
	t.Helper()
	if len(doc.Tracks) != valeurNbTracks {
		t.Errorf("%d trajectoires, attendu %d", len(doc.Tracks), valeurNbTracks)
	}
	vies := map[string]int{}
	anonymes := 0
	for _, tr := range doc.Tracks {
		if tr.XUID == "" {
			anonymes++
			continue
		}
		vies[tr.XUID]++
	}
	if anonymes != valeurNbAnonymes {
		t.Errorf("%d vies anonymes, attendu %d", anonymes, valeurNbAnonymes)
	}
	for xuid, attendu := range valeurViesParXUID {
		if vies[xuid] != attendu {
			t.Errorf("roster : %d vies nommées pour %s, attendu %d", vies[xuid], xuid, attendu)
		}
	}
	for xuid := range vies {
		if _, ok := valeurViesParXUID[xuid]; !ok {
			t.Errorf("roster : xuid %s nommé par le film mais absent des mesures figées", xuid)
		}
	}
	// Depuis E2 (schema 50), un joueur a 0 mort a l'API PEUT etre nomme par le film (record de
	// creation de son bipede) : l'implication n'a plus qu'un sens — tout joueur mort au moins une
	// fois DOIT etre nomme. L'ancienne equivalence (0 mort <=> absent) encodait la limite du seul
	// fil des morts, qui n'est plus la voie de nommage.
	for _, o := range oracleAPI {
		_, nomme := vies[o.XUID]
		if o.Deaths > 0 && !nomme {
			t.Errorf("roster ↔ oracle : %s a %d mort(s) à l'API et est absent du roster nommé du film",
				o.XUID, o.Deaths)
		}
	}
}

// assertCompteursJoueurs garde DEUX choses, et aucune des deux n'est un différentiel film ↔ API
// (cf. l'en-tête : le pont d'identité impose l'égalité des triplets).
//
//  1. LA LISTE DES JOUEURS APPARIÉS, figée. C'est le détecteur de régression du pont : un
//     décodage qui change les compteurs d'un joueur ne décale pas sa valeur, il le fait
//     DISPARAÎTRE du calque (son triplet ne désigne plus une ligne de match unique). Mesuré le
//     2026-09-06 : décaler d'un frag le film rend « 4 joueurs publiés, attendu 5 ».
//
//  2. LA COHÉRENCE INTERNE À LA CHAÎNE DU FILM entre les DEUX dérivations du même compteur :
//     la clé d'appariement est le NOMBRE D'INCRÉMENTS lus des enregistrements
//     (`objectives.countsOf` → `len(incrementTimes(...))`), tandis que la valeur publiée
//     est la DERNIÈRE de la série posée sur la grille de frames (`replay.scoreTicksOf`, qui
//     écarte les émissions hors fenêtre et aplatit les paliers). Rien n'oblige ces deux
//     dérivations à coïncider : un point de score perdu par la fenêtre, une origine décalée ou
//     un palier mal filtré les sépare. Le triplet de l'API sert ici de VALEUR ATTENDUE COMMUNE
//     — pas d'oracle indépendant, mais la seule écriture qui les confronte l'une à l'autre.
//     Mesuré le 2026-09-05 : les deux dérivations coïncident sur les 15 compteurs.
func assertCompteursJoueurs(t *testing.T, doc replaydoc.ReplayDocument) {
	t.Helper()
	if doc.ScoreTimeline == nil {
		t.Fatal("aucun calque de score : ni la liste des appariés ni les séries publiées n'existent")
	}
	publies := map[string]replaydoc.PlayerScore{}
	for _, p := range doc.ScoreTimeline.Players {
		publies[p.XUID] = p
	}
	if len(publies) != len(valeurJoueursApparies) {
		t.Errorf("%d joueurs publiés, attendu %d (%v)", len(publies), len(valeurJoueursApparies), triXUIDs(publies))
	}
	for _, xuid := range valeurJoueursApparies {
		if _, ok := publies[xuid]; !ok {
			t.Errorf("joueur %s apparié le 2026-09-05 mais plus publié : le pont d'identité a régressé", xuid)
		}
	}
	for _, o := range oracleAPI {
		p, ok := publies[o.XUID]
		if !ok {
			continue // refus du pont : couvert par la liste figée ci-dessus
		}
		k, d, a := valeurFinale(p.Kills), valeurFinale(p.Deaths), valeurFinale(p.Assists)
		if k != o.Kills || d != o.Deaths || a != o.Assists {
			t.Errorf("SÉRIE PUBLIÉE ≠ CLÉ D'APPARIEMENT pour %s : la série finit à %d frags / %d morts / "+
				"%d assistances, alors que le pont l'a apparié sur %d / %d / %d incréments — un point de "+
				"score est perdu par la grille de frames, ou un palier est mal filtré",
				o.XUID, k, d, a, o.Kills, o.Deaths, o.Assists)
		}
	}
}

// assertScoreCamp confronte la courbe d'équipe au score final de l'API : sur ce film, un SEUL
// slot d'équipe porte une série (le camp muet n'a jamais marqué), et sa courbe monte 1, 2, 3 —
// les trois captures que l'API donne au vainqueur.
//
// DEPUIS LE SCHEMA 69 (lot M5 des retours du rejeu, integration de la vague C du 2026-09-24),
// ce match a sens unique A UN CAMP : le registre dit 3-0 (`oracleScoresCamps`) et la seule série
// finit EXACTEMENT à 3, donc la preuve (a0) la rattache au camp 0 (`teamIdentity` = `a0`). Avant,
// l'identité restait `unresolved` et la courbe sans camp ; ce test l'exigeait. La règle et son
// garde-fou (égalité exacte) sont testés dans `score_team_identity_test.go`.
func assertScoreCamp(t *testing.T, doc replaydoc.ReplayDocument) {
	t.Helper()
	if doc.ScoreTimeline == nil {
		return // déjà signalé par assertCompteursJoueurs
	}
	if len(doc.ScoreTimeline.Teams) != 1 {
		t.Fatalf("%d courbes d'équipe, attendu 1 (le film ne rattache qu'un slot sur ce mode)",
			len(doc.ScoreTimeline.Teams))
	}
	camp := doc.ScoreTimeline.Teams[0]
	if doc.Coverage == nil || doc.Coverage.Score == nil || doc.Coverage.Score.TeamIdentity != "a0" {
		t.Errorf("identité des camps inattendue : attendu %q (registre 3-0, une seule série finissant à 3)", "a0")
	}
	if camp.TeamID == nil || *camp.TeamID != 0 {
		t.Errorf("la courbe du match à sens unique doit porter le camp 0 (vainqueur 3-0 au registre), obtenu %v",
			camp.TeamID)
	}
	_, vals := valeursDeLaCuisson(t)
	if len(camp.Total) != len(vals.Courbe) {
		t.Fatalf("courbe d'équipe : %d points, attendu %d (%v)", len(camp.Total), len(vals.Courbe), camp.Total)
	}
	for i, attendu := range vals.Courbe {
		if camp.Total[i] != attendu {
			t.Errorf("courbe d'équipe, point %d : frame %d valeur %d, attendu frame %d valeur %d",
				i, camp.Total[i].T, camp.Total[i].V, attendu.T, attendu.V)
		}
	}
	final := camp.Total[len(camp.Total)-1].V
	if vainqueur := max(oracleScoresCamps[0], oracleScoresCamps[1]); final != vainqueur {
		t.Errorf("SCORE FINAL film ↔ API : la courbe finit à %d, l'API donne %d au vainqueur", final, vainqueur)
	}
}

// assertObjectifs fige le calque des actions d'objectif (cf. valeurObjectifsParStat).
func assertObjectifs(t *testing.T, doc replaydoc.ReplayDocument) {
	t.Helper()
	parStat := map[string]int{}
	for _, o := range doc.Objectives {
		parStat[o.Stat]++
	}
	for stat, attendu := range valeurObjectifsParStat {
		if parStat[stat] != attendu {
			t.Errorf("actions d'objectif `%s` : %d, attendu %d", stat, parStat[stat], attendu)
		}
	}
	for stat, n := range parStat {
		if _, ok := valeurObjectifsParStat[stat]; !ok {
			t.Errorf("famille d'actions d'objectif `%s` (%d actions) apparue depuis la mesure du 2026-09-05", stat, n)
		}
	}
}

// valeurFinale rend le dernier total d'un compteur — ZÉRO quand la série est absente, ce qui est
// la façon dont le document représente un compteur resté à zéro.
func valeurFinale(s replaydoc.ScoreSeries) int {
	if len(s.Total) == 0 {
		return 0
	}
	return s.Total[len(s.Total)-1].V
}

// triXUIDs rend les xuids publiés, triés — pour un message d'échec lisible.
func triXUIDs(m map[string]replaydoc.PlayerScore) []string {
	out := make([]string, 0, len(m))
	for x := range m {
		out = append(out, x)
	}
	sort.Strings(out)
	return out
}
