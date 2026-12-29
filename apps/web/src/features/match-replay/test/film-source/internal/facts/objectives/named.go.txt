package objectives

import (
	"cmp"
	"slices"

	"github.com/JGtm/halo-infinite-film-decoder/internal/source"
	"github.com/JGtm/halo-infinite-film-decoder/types"
)

// named.go — les EVENEMENTS DE JOUEUR NOMMES, lus par le COMPOSANT et non par la valeur.
//
// # Ce que ce fichier remplace
//
// [LabelPersonalScore] (awards.go) etiquette un increment de score par sa VALEUR, croisee
// au quota `personal_score_awards` du joueur. C'est exact mais souvent ambigu : six
// recompenses valent 25 points, donc un +25 rend « l'un de : flag_returned, flag_stolen,
// runner_stopped » — un label ambigu est inexploitable.
//
// L'identifiant unique existe et le film le porte : c'est **l'emplacement de statistique**.
// L'archetype 6 (statborg) declare 28 `statborg-current-round-value-stat-component` ; le
// nom ne les distingue pas, **c'est l'INDEX qui est l'identite de la statistique**. Chaque
// recompense a son emplacement, donc **une emission d'un emplacement EST un evenement**,
// date a la ms et attribuable au joueur par son slot d'entite. On ne lit plus la valeur du
// score, on lit QUEL emplacement a bouge.
//
// # Le sens d'un emplacement DEPEND DU MODE — et ce n'est pas une precaution de style
//
// `comp 21 A` vaut `zone_secures` en zones et `flag_captures` en CTF. Un balayage tous
// modes confondus rend des noms contradictoires avec des chiffres d'apparence solide : il a
// ete fait, il etait faux, et c'est lui qui a appris la regle. D'ou le parametre de mode,
// obligatoire, et l'absence de table « tous modes ».
//
// # D'ou vient la table, et ce qui la limite
//
// Balayage `cmd/tmp_statnames` (outil jetable de 2026-08-05, disparu du depot — reecrit
// en CLI durable `cmd/statnames-sweep` le 2026-08-27, meme methode, execution bornee par
// la sentinelle memoire) : la valeur finale de chaque emplacement, pour un slot dont
// l'identite est connue, est confrontee au compte de chaque recompense de
// `personal_score_awards`, puis les candidates sont intersectees sur les films.
// **Controle** : la table est ajustee separement sur les films de rang pair et de rang
// impair (aucun film partage) et ne garde que les cles sur lesquelles les deux moities sont
// d'accord — le controle a rejete 8 des 19 cles CTF que le balayage donnait pour resolues.
// Table figee : `TABLE_STATS_STATBORG.tsv`.
//
// ATTENTION a ce que cette table figee EST, et a ce qu'elle n'est pas (arbitrage du
// 2026-08-05) : elle recense TOUS les emplacements decodes du statborg, tous consommateurs
// confondus — le nommage ci-dessous, mais aussi le pont d'identite (`slotidentity.go`, qui
// lit `2 B = deaths`, absent d'ici a bon droit) et la courbe de score (`score.go`). Sa
// colonne `lecteur` dit qui lit quoi. On n'attend donc PAS une egalite ligne a ligne avec
// `namedStatSlots` : la concordance porte sur les seules lignes de lecteur `named.go`, et
// elle est verifiee dans les deux sens par TestTableStatborgConcordeAvecNamedStatSlots.
//
// Limite assumee, ecrite ici pour qu'on ne l'oublie pas : l'ancre d'identite du balayage
// est `comp 2 A = nombre de frags`, donc le nommage de `comp 2 A` est CIRCULAIRE pour
// lui-meme. Il est etabli par ailleurs, nominativement (§17.2) ; les autres cles, elles, ne
// doivent rien a cette circularite.

// statSlotKey designe une valeur lisible d'un enregistrement d'entite : l'index du
// composant et le cote (A ou B) de sa paire.
type statSlotKey struct {
	Comp int
	Side string
}

// Cotes d'une paire de valeurs de composant.
const (
	sideA = "A"
	sideB = "B"
)

// statSlot decrit ce qu'un emplacement porte pour un mode donne.
type statSlot struct {
	// Stat est le nom canonique de la statistique (cf. les constantes Stat*).
	Stat string
	// Redundant marque un emplacement qui REPRODUIT un autre du meme mode. Le statborg
	// duplique certaines statistiques : `comp 12 A` reproduit `comp 2 A` (frags) et
	// `comp 12 B` reproduit `comp 3 A` (assistances). Un emplacement redondant n'emet
	// pas d'evenement — sinon chaque frag serait compte deux fois — mais il reste dans
	// la table parce qu'il sert de CONTROLE CROISE (cf. CrossCheckNamedEvents).
	Redundant bool
}

// namedStatSlots : par famille d'objectif, ce que porte chaque emplacement. Seules les
// cles confirmees par le controle sur moities disjointes y figurent.
//
// Ce qui est TOMBE au controle et n'est donc pas ici : `5 B`, `6 A`, `8 A`, `8 B`, `9 A` en CTF
// et `5 B` en zones — les cles a faible observation, nommees par coincidence de comptes et non
// par une correspondance reelle. `22 B` et `25 A` en CTF y etaient : ils sont revenus, nommes
// cette fois comme STATISTIQUES (`flag_returners_killed`, `flag_kills_as_returner`) et confrontes
// aux colonnes de l'API, pas aux recompenses de score (cf. leurs entrees).
//
// `23 B` ETAIT DE CETTE LISTE ET N'Y EST PLUS (2026-09-11) : il y etait tombe comme candidat a
// la RECOMPENSE `runner_stopped`, pas comme candidat a une STATISTIQUE. Confronte a
// `flag_secures` — une colonne que l'oracle de l'epoque ne portait pas — il est exact joueur par
// joueur sur 11 films. Le detail de la mesure est a son entree ci-dessous.
var namedStatSlots = map[string]map[statSlotKey]statSlot{
	ObjectiveTypeFlag: {
		{0, sideA}:  {Stat: StatFlagCaptures, Redundant: true},
		{21, sideA}: {Stat: StatFlagCaptures},
		{20, sideB}: {Stat: StatFlagCaptureAssists},
		{21, sideB}: {Stat: StatFlagCarriersKilled},
		{22, sideA}: {Stat: StatFlagGrabs},
		{23, sideA}: {Stat: StatFlagReturns},
		// `23 B` = `flag_secures`, NOMME LE 2026-09-11 (lot 6.7 phase B2, item 4 ; audit L8).
		//
		// IL AVAIT DEJA ETE ESSAYE, ET IL ETAIT TOMBE — mais sur une AUTRE cible : le controle
		// sur moities disjointes (§17.6 de l'etat de l'art) le co-nommait `runner_stopped` avec
		// `21 B`, et c'est `21 B` qui avait survecu. La confusion s'explique : `runner_stopped`
		// est une RECOMPENSE de score, et elle couvre indistinctement les deux statistiques
		// voisines que sont « tuer le porteur adverse » (`flag_carriers_killed`, `21 B`) et
		// « securiser » (`flag_secures`). L'oracle de l'epoque ne portait aucune colonne
		// `flag_secures` : la bonne cible n'etait pas dans le jeu d'essai.
		//
		// LA MESURE QUI LE NOMME (2026-09-11, `flag_secures_sweep_test.go`) : balayage des 260
		// emplacements (comps 0 a 64 x cote x strict) sur les 13 CTF d'arene du parc, valeur par
		// valeur apres pont slot -> xuid. `23 B` est le SEUL emplacement exact, et il l'est sur
		// **11 films sur 11 exploitables, 79 slots apparies, 0 desaccord**, pour 169
		// securisations non nulles. Les deux films ecartes ne temoignent ni pour ni contre :
		// `7fce3219` ne rend AUCUN pont d'identite, et `fb1a1a72` fait tomber le TEMOIN POSITIF
		// (`comp 22 A` y publie 10 prises pour 0 a l'oracle sur un joueur).
		{23, sideB}: {Stat: StatFlagSecures},
		// `22 B` et `25 A` : les eliminations d'un joueur qui RAMENE le drapeau (`flag_returners_killed`,
		// la victime) et celles qu'un joueur fait EN le ramenant (`flag_kills_as_returner`, l'auteur).
		// Chaque unite se date a une elimination (100 % des montees co-datees avec un frag). Noms lus
		// dans la definition d'emplacement des films recents, confrontes aux colonnes de l'API :
		// exacts joueur par joueur sur les moities de films de rang pair et impair (9 et 7 joueurs
		// a valeur non nulle pour `22 B`, 8 et 6 pour `25 A`, 0 desaccord en CTF).
		{22, sideB}: {Stat: StatFlagReturnersKilled},
		{25, sideA}: {Stat: StatFlagKillsAsReturner},
		// `24 B` = `flag_kills_as_carrier` (`KillsAsFlagCarrier`) : eliminations faites PENDANT que le joueur porte le
		// drapeau. Preuve d'une autre nature que ses voisins : le nom vient de la definition que la variante de
		// jeu donne a l'emplacement ; un seul joueur du parc mesure porte une valeur non nulle, donc le controle
		// sur deux moities de films ne s'applique pas.
		{24, sideB}: {Stat: StatFlagKillsAsCarrier},
		{24, sideA}: {Stat: StatFlagSteals},
		{2, sideA}:  {Stat: StatKills},
		{12, sideA}: {Stat: StatKills, Redundant: true},
		{3, sideA}:  {Stat: StatAssists},
		{12, sideB}: {Stat: StatAssists, Redundant: true},
	},
	ObjectiveTypeZone: {
		{20, sideB}: {Stat: StatZoneCaptures},
		{21, sideA}: {Stat: StatZoneSecures},
		// `21 B` et `22 A` : les eliminations offensives (le joueur tue pres d'une base que son equipe
		// ne tient pas) et defensives (pres d'une base tenue), comptes d'eliminations, une unite par
		// elimination. Exacts contre `zone_offensive_kills` et `zone_defensive_kills` de l'API sur les
		// deux moities de films (Bases et Controle total : 28 et 47 joueurs non nuls pour `21 B`, 28
		// et 33 pour `22 A`), sauf un joueur par emplacement ou le film depasse l'API. Les deux
		// valeurs ensemble ne depassent jamais les eliminations du joueur.
		{21, sideB}: {Stat: StatZoneOffensiveKills},
		{22, sideA}: {Stat: StatZoneDefensiveKills},
		{2, sideA}:  {Stat: StatKills},
		{12, sideA}: {Stat: StatKills, Redundant: true},
		{3, sideA}:  {Stat: StatAssists},
		{12, sideB}: {Stat: StatAssists, Redundant: true},
	},
	// VIP : `comp 22 A` reproduit `TimesSelectedAsVip` EXACTEMENT par joueur (100 % x3 films,
	// somme-film decale = 0, gate corrige `VIP_temoin_corrige.log`) — le MEME emplacement que
	// `flag_grabs` en CTF, le sens change avec le mode. Chaque increment DATE une selection VIP,
	// donc l'ouverture d'une periode de port de couronne (patron `flag_carries`).
	ObjectiveTypeVip: {
		{22, sideA}: {Stat: StatVipSelected},
		// Eliminations et assistances de mode : `20 B` (`vip_kills`, les eliminations du VIP adverse),
		// `21 A` (`vip_assists`, ses assistances) et `21 B` (`vip_kills_as_vip`, celles que le VIP
		// fait lui-meme). Chaque unite est un evenement du joueur. Noms lus dans la definition
		// d'emplacement du film et exacts contre les colonnes de l'API (6 a 8 joueurs non nuls par
		// moitie de films, 0 desaccord ; deux films seulement). Les compteurs de DUREE
		// (`TimeAsVip`, `LongestTimeAsVip`) et la meilleure serie (`BestKillingSpreeAsVip`) ne sont
		// pas des evenements : ils ne se nomment pas ici.
		{20, sideB}: {Stat: StatVipKills},
		{21, sideA}: {Stat: StatVipAssists},
		{21, sideB}: {Stat: StatVipKillsAsVip},
	},
	// ASSAUT : `comp 0 A` des slots de JOUEUR porte le point de mode, et en Assaut un point de
	// mode vaut UNE EXPLOSION DE BOMBE — rien d'autre ne fait bouger le score (releve A0.3 du
	// lot A, 9 films : « l'EXPLOSION se date, l'ARMEMENT n'a aucun increment propre »). La
	// confrontation A4 le tient sur MOITIES DISJOINTES : la somme des slots joueurs vaut
	// exactement les explosions du film, 4/4 en recherche et 4/4 en verification, controle de
	// lecture 37/37 sur les morts.
	//
	// C'est le MEME emplacement que `flag_captures` en CTF, ou il est marque redondant parce
	// que `21 A` le redit ; en Assaut il est la SEULE source, donc il n'est pas redondant.
	//
	// Les emplacements de la bande de mode (comps 20 a 27) sont VIDES en Assaut : les huit
	// autres statistiques de la famille `Bomb` du binaire (`BombPlants`, `BombDefusals`,
	// `BombPickUps`...) ne sont repliquees nulle part dans le film, et l'API n'en publie
	// aucune non plus (payload GetMatchStats des 3 variantes, 2026-08-31 : le bundle `Stats`
	// ne porte que `CoreStats` et `PvpStats`, et la chaine « bomb » n'apparait nulle part).
	ObjectiveTypeBomb: {
		{0, sideA}: {Stat: StatBombDetonations},
	},
}

// Noms canoniques des STATISTIQUES, tels que `match_objective_stats` les nomme et que le
// binaire les declare (`CtfStats_FlagGrabs`, `StrongholdsStats_StrongholdCaptures`...).
//
// # Pourquoi des noms de STATS et non de RECOMPENSES — et ce que ca a coute de l'ignorer
//
// Une premiere version portait les noms de `personal_score_awards` (`flag_taken`,
// `killed_player`...). C'etait une confusion de nature : le statborg replique des
// COMPTEURS DE STATISTIQUE, pas les recompenses de score que le serveur en derive. Pour la
// plupart les deux coincident numeriquement, ce qui masquait l'erreur.
//
// **`comp 22 A` l'a demasquee.** Nomme `flag_taken`, il comptait systematiquement plus que
// la recompense — jamais moins. L'oracle a 8 joueurs (`match_objective_stats_latest`) donne
// la reponse : ses valeurs sont EXACTEMENT `flag_grabs`, slot par slot (16 pour Joueur90002
// la ou la recompense `flag_taken` dit 4). Le binaire disait la meme chose depuis le debut
// avec `CtfStats_FlagGrabs`. Ramasser le drapeau au sol se COMPTE a chaque fois, mais ne se
// RECOMPENSE pas a chaque fois.
//
// Trois sources concordantes, un seul nom juste : `flag_grabs`.
const (
	StatFlagCaptures       = "flag_captures"
	StatFlagCaptureAssists = "flag_capture_assists"
	StatFlagGrabs          = "flag_grabs"
	StatFlagSecures        = "flag_secures"
	StatFlagReturns        = "flag_returns"
	StatFlagSteals         = "flag_steals"
	StatFlagCarriersKilled = "flag_carriers_killed"
	StatZoneCaptures       = "zone_captures"
	StatZoneSecures        = "zone_secures"
	StatVipSelected        = "vip_selected"
	StatBombDetonations    = "bomb_detonations"
	StatKills              = "kills"
	StatAssists            = "assists"

	StatFlagReturnersKilled = "flag_returners_killed"
	StatFlagKillsAsReturner = "flag_kills_as_returner"
	StatFlagKillsAsCarrier  = "flag_kills_as_carrier"
	StatZoneOffensiveKills  = "zone_offensive_kills"
	StatZoneDefensiveKills  = "zone_defensive_kills"
	StatVipKills            = "vip_kills"
	StatVipAssists          = "vip_assists"
	StatVipKillsAsVip       = "vip_kills_as_vip"
)

// NamedEvent est une action de joueur nommee, datee a la milliseconde sur l'horloge du
// film — la meme que celle des objectiveevent.Event et des positions du rejeu, superposable sans
// recalage.
type NamedEvent struct {
	// TimeMS est l'instant de l'emission qui porte cette action.
	TimeMS int
	// Slot identifie l'entite de joueur (10 jusqu'au dernier siege, pairs ; cf. IsTeamSlot).
	Slot int
	// Stat est le nom canonique de la statistique repliquee (cf. les constantes Stat*).
	Stat string
	// Comp et Side disent quel emplacement de statistique a porte l'evenement : c'est la
	// provenance, et elle se verifie.
	Comp int
	Side string
}

// NamedEvents rend les evenements de joueur nommes d'un film, tries par instant puis par
// slot. objectiveType est la famille d'objectif du match ([ObjectiveTypeOf] la donne a
// partir du `game_variant_name`) : sans elle, aucun nommage n'est possible.
//
// Un mode sans table (KOTH, Oddball) rend nil — pas d'erreur, pas de nom invente. Les
// emplacements de `hill` et `ball` n'ont pas encore ete nommes : le balayage est le meme,
// c'est le corpus qui manque.
func NamedEvents(film *source.Film, objectiveType string) []NamedEvent {
	return NamedEventsFrom(StatRecords(film), objectiveType, nil) // outil hors production : aucun document
}

// NamedEventsFrom est le coeur pur : il travaille sur des enregistrements deja decodes, ce
// qui le rend testable sans film.
//
// EXPORTE POUR LA PRODUCTION, et pas seulement pour les tests : le constructeur d'artefact
// decode le film UNE fois (`StatRecordsCtx`) puis en tire la courbe de score, l'identite des
// slots ET les evenements nommes. Passer par [NamedEvents] rejouerait le decodage complet a
// chaque appel — trois fois le cout sur une machine qui paie deja le decodage des positions.
//
// `cons` : l enregistreur des replis a la consultation du document ([ReplisALaConsultation], lot
// J8.7-bis) ; nil hors production.
func NamedEventsFrom(recs []types.StatRecord, objectiveType string, cons *ReplisALaConsultation) []NamedEvent {
	table, ok := namedStatSlots[objectiveType]
	if !ok {
		return nil
	}
	return namedEventsOfTable(recs, objectiveType, table, table, cons)
}

// NamedEventsFromAutreFamille est [NamedEventsFrom] pour un film dont la famille n'est PAS celle de `objectiveType`, et
// qui ne lit que les emplacements des statistiques `stats` : la lecture du verdict de mode, qui applique la table du
// Drapeau a tout film pour y compter les captures, les vols et les prises. La table lue ne juge alors aucune
// emission (seules les valeurs negatives sont jetees, comme une lecture hors de toute famille) et rien ne se verse au
// compte des emissions jetees de `cons` : une emission saine d'un autre mode, que la table du Drapeau ne comprend pas,
// n'est pas un repli du film. Les diagnostics de la lecture, eux, tombent dans `cons`.
//
// Les emplacements que le verdict ne compte pas ne se lisent pas : sur un film d'un autre mode ils portent des durees
// et des compteurs sans rapport (`22 B` d'un film de zones), dont le deroulage n'a pas de sens et se journaliserait.
func NamedEventsFromAutreFamille(recs []types.StatRecord, objectiveType string, stats []string,
	cons *ReplisALaConsultation) []NamedEvent {
	lue := map[statSlotKey]statSlot{}
	for key, slot := range namedStatSlots[objectiveType] {
		if slices.Contains(stats, slot.Stat) {
			lue[key] = slot
		}
	}
	essai := cons.Essai()
	out := namedEventsOfTable(recs, objectiveType, lue, nil, essai)
	cons.AdopterLesDiagnostics(essai)
	return out
}

// namedEventsOfTable est le coeur de [NamedEventsFrom] et de [NamedEventsFromAutreFamille] : il lit les emplacements
// de `table`, et `juge` est la table qui juge les emissions (celle de la famille du film, ou nil : voir
// [rawSeriesJugees]).
func namedEventsOfTable(recs []types.StatRecord, objectiveType string, table, juge map[statSlotKey]statSlot,
	cons *ReplisALaConsultation) []NamedEvent {
	// LE COMPTEUR DE DRAPEAU D UN JOUEUR NE SE LIT QU AVEC CELUI DE SON EQUIPE ([withTeamFlagCounters]),
	// avant toute serie : une fausse valeur ecartee ne masque pas la vraie qui la suit. Seule la
	// lecture du film que la table reconnait (`juge`) l applique.
	if objectiveType == ObjectiveTypeFlag && juge != nil {
		recs = withTeamFlagCounters(recs, cons)
	}
	// UN SEUL balayage de `recs` pour TOUS les emplacements, et UN SEUL calcul des manches
	// reelles. La version d'avant appelait `seriesBySlot` par emplacement, donc
	// `rawSeriesByRound` ET `RealRounds` une fois chacun par emplacement : sur la table CTF
	// (huit emplacements non redondants) cela faisait seize marches completes de la liste
	// d'enregistrements pour en tirer huit series.
	real := RealRounds(recs)
	byKey := rawSeriesJugees(recs, table, juge, cons)
	// UNE SUITE PAR OCCUPANT D'UN SIEGE ([seatCuts]) : ces evenements sont nommes par leur instant, donc un
	// siege qui change de joueur doit rendre les actions des deux.
	cuts := seatCutsOf(recs)
	// LE BUDGET EST OUVERT ICI, ET LE PARCOURS EST TRIE POUR LUI. Le plafond total appartient
	// a cette fonction (D13) ; le solde, lui, descend jusqu'a [incrementTimes] pour qu'aucun
	// appel isole ne le depasse. Des qu'un budget peut s'epuiser, l'ORDRE de parcours devient
	// observable : deux parcours de map donneraient deux sorties differentes sur un film
	// tronque. D'ou [sortedSlotKeys] et [sortedIntKeys] — sans effet sur un film sain, ou tout
	// est emis puis retrie par [sortNamedEvents].
	b := newEventBudget("named_events:"+objectiveType, cons.Diagnostics())
	var out []NamedEvent
	for _, key := range sortedSlotKeys(table) {
		slot := table[key]
		if slot.Redundant {
			continue
		}
		series := cumulateRounds(byKey[key], real, cuts, nil, cons.Diagnostics())
		for _, entity := range sortedIntKeys(series) {
			for _, t := range incrementTimes(series[entity], key, b) {
				out = append(out, NamedEvent{
					TimeMS: t, Slot: entity, Stat: slot.Stat, Comp: key.Comp, Side: key.Side,
				})
			}
		}
	}
	b.resume()
	sortNamedEvents(out)
	return out
}

// sortNamedEvents ordonne par instant, puis par slot, puis par nom, PUIS PAR PROVENANCE
// (composant et cote) : un ordre TOTAL sur ce qui distingue deux evenements.
//
// Les trois premieres cles suffisaient tant que, dans une famille d'objectif, un nom de
// statistique ne venait que d'UN emplacement — ce qui est vrai aujourd'hui de toutes les
// tables non redondantes, mais par coincidence, pas par construction. Le jour ou un second
// emplacement non redondant porterait le meme nom, l'ordre de sortie serait devenu celui du
// parcours de map, donc different a chaque execution, et TOUS les digests d'equivalence
// auraient bouge sans qu'aucun test le dise. Comp et Side ferment ce trou sans rien changer
// aujourd'hui : sur les tables actuelles, deux evenements egaux sur les trois premieres cles
// viennent forcement du meme emplacement.
func sortNamedEvents(evs []NamedEvent) {
	slices.SortStableFunc(evs, func(a, b NamedEvent) int {
		return cmp.Or(cmp.Compare(a.TimeMS, b.TimeMS), cmp.Compare(a.Slot, b.Slot), cmp.Compare(a.Stat, b.Stat),
			cmp.Compare(a.Comp, b.Comp), cmp.Compare(a.Side, b.Side))
	})
}

// KnownStats rend les statistiques qu'une famille d'objectif sait nommer. C'est
// l'inventaire de ce que la lecture par composant couvre pour ce mode — et donc, en
// creux, ce qu'elle ne couvre pas.
func KnownStats(objectiveType string) map[string]bool {
	out := map[string]bool{}
	for _, slot := range namedStatSlots[objectiveType] {
		out[slot.Stat] = true
	}
	return out
}

// CountsBySlot compte les evenements nommes par slot puis par recompense. C'est la forme
// qui se confronte directement a `personal_score_awards` (l'oracle de l'API) : meme
// granularite, memes noms.
func CountsBySlot(evs []NamedEvent) map[int]map[string]int {
	out := map[int]map[string]int{}
	for _, e := range evs {
		if out[e.Slot] == nil {
			out[e.Slot] = map[string]int{}
		}
		out[e.Slot][e.Stat]++
	}
	return out
}

// CrossCheckNamedEvents confronte chaque emplacement REDONDANT a l'emplacement canonique
// qui porte le meme nom, et rend les slots ou les deux comptes different.
//
// Ce n'est pas une verification de forme : le statborg duplique certaines statistiques,
// donc la redondance est une source de controle GRATUITE et interne au film — si `comp 12 A`
// et `comp 2 A` divergent sur un slot, l'un des deux decodages a derape sur ce slot, et on
// le sait sans oracle externe.
func CrossCheckNamedEvents(film *source.Film, objectiveType string) map[int]map[string][2]int {
	return crossCheckFrom(StatRecords(film), objectiveType)
}

// crossCheckFrom est le coeur pur de [CrossCheckNamedEvents].
func crossCheckFrom(recs []types.StatRecord, objectiveType string) map[int]map[string][2]int {
	table, ok := namedStatSlots[objectiveType]
	if !ok {
		return nil
	}
	canonical := map[string]statSlotKey{}
	for key, slot := range table {
		if !slot.Redundant {
			canonical[slot.Stat] = key
		}
	}
	// Un budget pour la passe entiere, et un parcours trie pour qu'il se consomme toujours
	// dans le meme ordre (meme raison qu'a [NamedEventsFrom]).
	b := newEventBudget("cross_check:"+objectiveType, nil) // outil hors production : aucun document
	defer b.resume()
	out := map[int]map[string][2]int{}
	for _, key := range sortedSlotKeys(table) {
		slot := table[key]
		ref, hasRef := canonical[slot.Stat]
		if !slot.Redundant || !hasRef {
			continue
		}
		dupCounts, refCounts := countsOf(recs, key, b, nil), countsOf(recs, ref, b, nil) // outil hors production
		for entity, got := range dupCounts {
			want := refCounts[entity]
			if got == want {
				continue
			}
			if out[entity] == nil {
				out[entity] = map[string][2]int{}
			}
			out[entity][slot.Stat] = [2]int{want, got}
		}
	}
	return out
}

// countsOf rend, par slot, le nombre d'unites gagnees par un emplacement.
//
// IL DEROULE, DONC IL PAIE LE BUDGET (note N-AV du plan) : c'est le SECOND consommateur de
// [incrementTimes], et le laisser hors budget aurait laisse une porte ouverte a l'explosion
// memoire que les bornes ferment chez [NamedEventsFrom]. Le budget vient de l'appelant :
// le pont d'identite en ouvre un pour ses trois compteurs, le controle croise un pour sa passe.
func countsOf(recs []types.StatRecord, key statSlotKey, b *eventBudget, cons *ReplisALaConsultation) map[int]int {
	out := map[int]int{}
	series := seriesBySlot(recs, key, cons)
	for _, slot := range sortedIntKeys(series) {
		out[slot] = len(incrementTimes(series[slot], key, b))
	}
	return out
}
