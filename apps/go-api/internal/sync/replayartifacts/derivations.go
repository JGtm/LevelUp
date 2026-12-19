package replayartifacts

// derivations.go — LE POINT D'ENTREE UNIQUE DES DERIVATIONS POST-RANGEMENT.
//
// # Le defaut que ce fichier ferme (constat A1 du registre v2)
//
// Les trois derivations d'un artefact — coup d'envoi (coupdenvoi.go), resume d'usage
// (usage.go), statistiques d'Assaut (bombstats.go) — etaient cablees a la CUISSON LOCALE, et
// a elle seule : `Run` faisait `if d.Placement == PlacementWorker { enqueueAll(...); return }`
// AVANT de les appeler. Or le placement `worker` est le DEFAUT en production, et `local` y est
// meme REFUSE par construction (`replaybuild.DecidePlacement`). Le jour de l'activation de
// l'ouvrier distant, `match_usage_*`, `match_bomb_stats` et `real_start_time` seraient donc
// restes vides, sans qu'aucun compteur ne le dise.
//
// # La regle, et elle tient en une phrase
//
// LES DERIVATIONS SE DECLENCHENT SUR « UN ARTEFACT VIENT D'ETRE RANGE », JAMAIS SUR « JE VIENS
// DE CUIRE ». Les deux rangeurs appellent le MEME [Deriver] :
//
//	cuisson locale     `buildAll` (cuisson.go) -> `Run` (artifacts.go)
//	depot d'un ouvrier `ServiceRegistry.StoreBuildArtifact` (api/wire/registry_build_queue.go)
//
// Le rattrapage (derivations_backlog.go) est un TROISIEME appelant du meme point d'entree : il
// ne cuit rien, il rejoue les derivations sur des artefacts deja ranges.
//
// # UNE SEULE LECTURE DU DOCUMENT, ET C'EST LE SECOND GAIN
//
// Avant, chaque derivation ouvrait l'artefact pour son compte : `lireT0FilmArtefact`,
// `projeterResumeUsage` et `projeterStatsBombe` faisaient TROIS `os.ReadFile` + deux
// deserialisations d'un document de ~10 Mio par match. Ce fichier lit et deserialise UNE fois,
// puis passe le document aux projections. Meme doctrine que `replaybuild.ArtifactDigest`
// (item 5.3 de PLAN_CUISSON_PERF), pour la meme raison.
//
// # SUR DISQUE, PAS LE BLOB CANDIDAT
//
// La lecture porte sur l'artefact TEL QU'IL EST RANGE : `StoreArtifact` peut REFUSER les octets
// candidats (garde anti-regression) et conserver l'artefact precedent. Projeter le candidat
// ecrirait en base ce que le disque ne porte pas.
//
// # BEST-EFFORT DE BOUT EN BOUT
//
// Aucune erreur ne remonte : ni un cycle de sync ni un depot d'ouvrier ne doit echouer parce
// qu'une projection a rate. Aucune ne se tait non plus — chaque degradation a son journal et
// son compteur.

import (
	"context"
	"database/sql"
	"log/slog"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/observability"
	"levelup/go-api/internal/replaybuild"

	"github.com/JGtm/halo-infinite-film-decoder/replay"
)

// ArtefactRange : UN artefact qui vient d'etre range sur disque. C'est le seul fait qui
// declenche les derivations, et il ne dit rien de QUI l'a range.
type ArtefactRange struct {
	// MatchID est l'identite CANONIQUE du match (celle du registre cote post-sync, celle du
	// job cote ouvrier), jamais celle que le document revendique — meme regle que
	// `replaybuild.ArtifactStored.MatchID`.
	MatchID string
	// Path est le chemin du fichier RANGE.
	Path string
}

// DerivationsDeps : ce dont les derivations ont besoin, INDEPENDAMMENT du rangeur.
//
// C'est un sous-ensemble strict de [Deps] : le chemin ouvrier n'a ni client film ni placement —
// lui demander un [Deps] complet l'obligerait a inventer des champs qu'il ne possede pas.
type DerivationsDeps struct {
	// RepoRoot, TitleSlug : resolution des chemins et lecture des capabilities du titre.
	RepoRoot  string
	TitleSlug string
	// Gamertag : identite journalisee (aucun role fonctionnel). Vide sur le chemin ouvrier,
	// qui ne travaille pour aucun joueur en particulier.
	Gamertag string
	// WithRead ouvre un segment de LECTURE shared court. Les niveaux d'armes y lisent l'identite
	// des matchs (carte, mode) AVANT la premiere ecriture de la passe (padtiers_preparation.go).
	// NIL = ces matchs ne sont ni projetes ni marques, et c'est journalise en erreur : son
	// absence sur les trois chemins a vide la table du 2026-09-14 au 2026-09-27 (lot L4.1).
	WithRead func(ctx context.Context, step string, fn func(sharedDB *sql.DB))
	// AcquireWriter ouvre un segment d'ECRITURE shared COURT. NIL = les derivations LISENT et
	// ne persistent rien, ce qui est journalise par chaque projection. Jamais un panic.
	AcquireWriter func(ctx context.Context) (*sql.DB, func(), error)
}

// deps rend la vue [Deps] que les projections consomment. Les autres champs restent a leur
// zero : aucune projection ne les lit (garde-rail `derivations_test.go`).
func (dd DerivationsDeps) deps() Deps {
	return Deps{
		RepoRoot:      dd.RepoRoot,
		TitleSlug:     dd.TitleSlug,
		Gamertag:      dd.Gamertag,
		WithRead:      dd.WithRead,
		AcquireWriter: dd.AcquireWriter,
	}
}

// artefactLu : un artefact range, LU ET DESERIALISE UNE FOIS.
type artefactLu struct {
	matchID string
	path    string
	doc     *replay.ReplayDocument
	// octets : la taille du fichier lu. Le rattrapage des derives s'en sert pour dire si la
	// marque de derivation colle encore au CONTENU (cf. derivations_backlog.go).
	octets int
	// frags : le fil des morts du match, lu AVANT tout segment d'ecriture (usage_frags.go) pour
	// les frags sans bouclier du resume d'usage. Read faux = non lu.
	frags replay.ShieldlessKillsInput
	// equipes : l'equipe de chaque participant du match (`match_participants.team_id`), lue avec le
	// fil des morts pour les vengeances du resume d'usage. Vide = non lue.
	equipes map[string]int
	// rayonM : la portée du radar du match en mètres (variante de jeu), lue avec le fil des morts pour la part des
	// frags isolés du résumé d'usage. Zéro = inconnue.
	rayonM float64
	// rayonLu : la lecture des portées a abouti pour ce match.
	rayonLu bool
}

// Deriver applique TOUTES les derivations post-rangement a un lot d'artefacts.
//
// LES DERIVATIONS S'ECRIVENT EN BURSTS GROUPES, comme avant : les documents sont lus et
// projetes d'abord, puis chaque famille acquiert le writer a son tour et le relache aussitot.
// Un lot vide ne fait rien du tout — pas meme une lecture de capabilities.
func Deriver(ctx context.Context, dd DerivationsDeps, ranges []ArtefactRange) {
	if len(ranges) == 0 {
		return
	}
	d := dd.deps()
	lus := lireArtefacts(ctx, d, ranges)
	if len(lus) == 0 {
		return
	}
	b := &bilanDerivations{}
	// LES LECTURES EN BASE AVANT TOUT SEGMENT D'ECRITURE (lot L4.1) : le segment ci-dessous est
	// tenu jusqu'a la fin de la passe, et une lecture ouverte pendant qu'il l'est attendrait en
	// B-swap un retour en lecture seule qu'il empeche. Seuls les niveaux d'armes lisent la base.
	niveaux := preparerNiveauxDArmes(ctx, d, b, lus)
	// LA RESSOURCE VEHICULES lit aussi la base (frags de mort) : meme regle, meme place.
	vehicules := preparerPrisesDeVehicules(ctx, d, b, lus)
	// LA MAINMISE lit aussi la base (mode et duree du match) : meme regle, meme place.
	mainmise := preparerMainmise(ctx, d, b, lus)
	// LES RÔLES DANS LE TEMPS lisent aussi la base (fenêtre et tableau final) : même règle, même place.
	roles := preparerRoles(ctx, d, b, lus)
	// LE FIL DES MORTS DU RESUME D USAGE (frags sans bouclier) : meme regle, meme place.
	preparerFragsDuResume(ctx, d, lus)
	// LE COUP D'ENVOI lit l'etat range des matchs (registre, participants) : meme regle, meme place.
	coupsDEnvoi := preparerCoupsDEnvoi(ctx, d, b, lus)
	// UN SEUL SEGMENT D'ECRITURE POUR LES QUATRE FAMILLES (constat C7 de la revue A-R1) : la
	// source d'acquisition est memoisee ici, et relachee ici. Le nil reste nil — un chemin sans
	// writer cable doit continuer de degrader famille par famille, avec ses journaux.
	if dd.AcquireWriter != nil {
		w := &writerUnique{source: dd.AcquireWriter}
		defer w.fermer()
		d.AcquireWriter = w.acquerir
	}
	// LE COUP D'ENVOI EN PREMIER, puis les projections : il ecrit `match_registry` et
	// `match_participants`, des tables match-of-record, et il vaut mieux qu'il passe avant les
	// tables derivees si le writer devient indisponible en cours de route.
	ecrireCoupsDEnvoi(ctx, d, b, coupsDEnvoi)
	persisterResumesUsage(ctx, d, b, lus)
	persisterStatsBombe(ctx, d, b, lus)
	// LES PRISES NETTES DE DRAPEAU, juste apres sa soeur d'Assaut : meme forme, meme segment
	// d'ecriture, meme cout (une lecture de calque deja deserialise). Les deux ecrivent des
	// tables append-only distinctes et ne se croisent jamais — un film est du CTF ou de
	// l'Assaut, pas les deux.
	persisterPrisesNettes(ctx, d, b, lus)
	// LA PRECISION PAR ARME lue du bilan du document : meme forme, meme segment d'ecriture, une passe
	// par match (weaponaccuracy.go).
	persisterPrecisionParArme(ctx, d, b, lus)

	// LES NIVEAUX D ARMES, meme motif et meme raison : une projection de LECTURE sur
	// l artefact deja range, qui rend lisible aux pages d agregat ce que la vue match resout
	// deja a la requete (cf. padtiers.go). Projetes plus haut, ecrits ici.
	ecrireNiveauxDArmes(ctx, d, b, niveaux)
	// LES VEHICULES DE L EMPRISE juste apres : meme forme, meme segment d ecriture, une passe par match.
	ecrirePrisesDeVehicules(ctx, d, b, vehicules)
	// LA MAINMISE juste apres : meme forme, meme segment d ecriture, une passe par match.
	ecrireMainmise(ctx, d, b, mainmise)
	// LES RÔLES DANS LE TEMPS juste après : même forme, même segment d écriture, une passe par match.
	ecrireRoles(ctx, d, b, roles)
	// LES RASTERS TACTIQUES, QUATRIEME PROJECTION — memes artefacts lus, meme place (apres
	// toute cuisson). La seule qui n'ecrit AUCUNE base : son resultat est un fichier pose a
	// cote de son artefact (cf. raster.go), donc hors du segment d'ecriture shared partage
	// par les familles ci-dessus et ci-dessous. Elle est gouvernee par la porte de l'etape
	// elle-meme, `film.replay_artifact`, deja franchie en tete de Run.
	projeterRastersTactiques(ctx, d, lus)
	// LES POSITIONS EN DERNIER (decision utilisateur 1) : c'est la projection la plus VOLUMINEUSE
	// du lot (~215 lignes par match apres decimation, cf. positions.go). La passer apres les
	// trois autres garantit que si le writer devient indisponible en cours de route, ce sont les
	// donnees les moins couteuses a rejouer qui manquent.
	persisterPositions(ctx, d, b, lus)
	// LES TEMPS FORTS, dernière projection : un fichier posé à côté de l'artefact, sans base (temps_forts.go).
	projeterTempsForts(ctx, dd.TitleSlug, lus)
	marquerDerivations(ctx, dd.TitleSlug, b, lus)
}

// writerUnique memoise l'acquisition du segment d'ecriture pour UNE passe de derivations.
//
// # LE DEFAUT QU'IL FERME (constat C7 de la revue A-R1, 2026-09-06)
//
// Chacune des quatre familles acquerait le writer POUR SON COMPTE : quatre acquisitions
// successives, chacune bornee a 60 s cote wire (`acquireWriterTimeout`). Sur le chemin du DEPOT
// D'OUVRIER, ces acquisitions vivent dans un handler HTTP dont le serveur ferme l'ecriture a
// 30 s (`cmd/server/main.go`, `WriteTimeout`) : un depot pendant qu'un cycle de sync tient le
// lease pouvait tourner jusqu'a 4 x 60 s, voir sa connexion coupee, et faire enregistrer a
// l'ouvrier un ECHEC DE DEPOT pour un artefact pourtant range. Rejoue, ce depot rejouait les
// quatre derivations et ecrivait une passe de plus dans chaque table append-only. Le commentaire
// du site d'appel justifiait le choix synchrone par « un segment writer COURT, relache
// aussitot » — ce qui decrit UNE acquisition, pas quatre en file derriere un lease.
//
// # PARESSEUX, ET C'EST LA PROPRIETE A NE PAS PERDRE
//
// La source n'est appelee qu'a la PREMIERE famille qui a quelque chose a ecrire. Une passe sans
// rien a ecrire — titre sans capability film, match dont le coup d'envoi est deja range, sans trajectoire —
// n'ouvre donc aucun segment, exactement comme avant le regroupement.
//
// # L'ERREUR EST MEMOISEE ELLE AUSSI
//
// Une acquisition en echec n'est pas reessayee par les trois familles suivantes : elles
// journalisent leur degradation sur la MEME erreur, et le bilan (cf. [bilanDerivations]) retient
// que rien n'a pu etre ecrit.
type writerUnique struct {
	// source : l'acquisition reelle (`DerivationsDeps.AcquireWriter`). Jamais nil ici.
	source func(ctx context.Context) (*sql.DB, func(), error)
	// fait : la source a deja ete appelee (succes ou echec).
	fait    bool
	db      *sql.DB
	relache func()
	err     error
}

// acquerir rend le segment PARTAGE de la passe.
//
// LA FONCTION DE RETRAIT RENDUE A LA FAMILLE EST UN NO-OP, et c'est le coeur du regroupement :
// le segment appartient a la passe, pas a la famille. Le vrai retrait est [writerUnique.fermer],
// pose en `defer` par [Deriver] — sans quoi la premiere famille a rendre la main relacherait le
// lease sous les pieds des trois suivantes.
func (w *writerUnique) acquerir(ctx context.Context) (*sql.DB, func(), error) {
	if !w.fait {
		w.fait = true
		w.db, w.relache, w.err = w.source(ctx)
	}
	return w.db, func() {}, w.err
}

// fermer relache le segment s'il a ete acquis. Idempotent par construction : [Deriver] ne
// l'appelle qu'une fois, en `defer`.
func (w *writerUnique) fermer() {
	if w.relache != nil {
		w.relache()
	}
}

// bilanDerivations enregistre, PAR MATCH, ce que les familles n'ont PAS pu ecrire.
//
// # LE DEFAUT QU'IL FERME (constat C1 de la revue A-R1, 2026-09-06)
//
// La marque se posait EN FIN DE PASSE, sans condition. Un writer indisponible — aucun writer
// cable sur le chemin, ou acquisition en echec (lease shared tenu, B-swap en cours) — faisait
// journaliser les quatre familles, ecrire ZERO ligne, et poser la marque quand meme.
// `DerivationsUpToDate` rendait alors `true` A JAMAIS et `candidatsDerivations` excluait ce
// match DEFINITIVEMENT : `real_start_time`, `match_usage_*`, `match_bomb_stats` et
// `match_player_positions` restaient vides, sans autre reprise que la suppression manuelle du
// fichier de marque — l'inverse exact de ce que le rattrapage promet.
//
// # CE QU'IL DISTINGUE, ET POURQUOI CE N'EST PAS LA MEME CHOSE
//
//	WRITER INDISPONIBLE  aucune famille n'a pu ouvrir de segment d'ecriture : AUCUNE marque
//	                     n'est posee sur tout le lot. C'est le cas de panne, il est global.
//	ECHEC D'UN MATCH     une famille a refuse ou rate CE match (capabilities illisibles, INSERT
//	                     en erreur, etat du T0 illisible) : ce match seul n'est pas marque, et
//	                     le rattrapage rejouera ses quatre familles au prochain cycle.
//	RIEN A ECRIRE        un titre sans capability film, un match dont le coup d'envoi est deja range, sans
//	                     trajectoire, un match hors Assaut : ce sont des derivations JOUEES.
//	                     Elles se marquent — les rejouer a chaque cycle serait du travail
//	                     pur perte.
//
// LE REJEU EST TOUJOURS SUR — les quatre familles se rejouent au complet pour un match non
// marque : trois d'entre elles sont append-only (une passe neuve supersede), et le report du T0
// ne reecrit rien quand la base porte deja ce que la resolution decide.
type bilanDerivations struct {
	// sansWriter : le segment d'ecriture n'a pas pu etre ouvert. Etat GLOBAL a la passe.
	sansWriter bool
	// echecs : les matchs qu'au moins une famille n'a pas pu ecrire.
	echecs map[string]bool
}

// writerIndisponible enregistre qu'aucun segment d'ecriture n'a pu etre ouvert.
func (b *bilanDerivations) writerIndisponible() {
	b.sansWriter = true
}

// echec enregistre qu'une famille n'a pas pu ecrire CE match.
func (b *bilanDerivations) echec(matchID string) {
	if b.echecs == nil {
		b.echecs = make(map[string]bool, 4)
	}
	b.echecs[matchID] = true
}

// echecLot enregistre l'echec de TOUS les artefacts du lot — le cas d'une famille ecartee en
// bloc (capabilities illisibles) ou d'un writer indisponible.
func (b *bilanDerivations) echecLot(lus []artefactLu) {
	for _, a := range lus {
		b.echec(a.matchID)
	}
}

// aEchoue dit si ce match doit etre rejoue au prochain cycle.
func (b *bilanDerivations) aEchoue(matchID string) bool { return b.echecs[matchID] }

// marquerDerivations inscrit, dans l'index des artefacts, que CE contenu a ete derive a la
// revision courante. C'est ce qui permet au rattrapage de distinguer « artefact present » de
// « artefact derive », et c'est ce qui le fait CONVERGER (cf. derivations_backlog.go et
// replaybuild.DerivationsMark).
//
// ON NE MARQUE QUE CE QU'ON A PU ECRIRE (cf. [bilanDerivations]) : writer indisponible = aucune
// marque du lot ; sinon, une marque par match dont aucune famille n'a echoue.
//
// UNE MARQUE QUI ECHOUE NE FAIT RIEN ECHOUER : les derives sont deja ecrits, la seule
// consequence est que le rattrapage les rejouera. C'est journalise, jamais avale.
func marquerDerivations(ctx context.Context, titleSlug string, b *bilanDerivations, lus []artefactLu) {
	if b.sansWriter {
		slog.WarnContext(ctx, "post-sync: derivations NON marquees — aucun segment d'ecriture "+
			"shared n'a pu etre ouvert, le rattrapage rejouera tout le lot",
			"artefacts", len(lus), "echecs", len(b.echecs))
		return
	}
	ecrits := make([]string, 0, len(lus))
	for _, a := range lus {
		if b.aEchoue(a.matchID) {
			slog.WarnContext(ctx, "post-sync: derivation NON marquee — au moins une famille n'a "+
				"pas pu ecrire ce match, le rattrapage la rejouera",
				"match_id", a.matchID, "path", a.path)
			continue
		}
		// Les dérivations de ce match SONT écrites : le délai du débrief le note avant la marque, dont
		// l'échec ne retire rien à ce qui est en base.
		observability.ReportMatchStep(titleSlug, a.matchID, domain.MatchStepDerivationsWritten, "")
		ecrits = append(ecrits, a.matchID)
		if err := replaybuild.WriteDerivationsMark(a.path, a.doc.SchemaVersion, a.octets); err != nil {
			slog.WarnContext(ctx, "post-sync: marque de derivation non ecrite — le rattrapage "+
				"rejouera ces derivations au prochain cycle",
				"match_id", a.matchID, "path", a.path, "err", err)
		}
	}
	// Ce qui lit ces dérivations (citations du film) est prévenu pour les seuls matchs écrits
	// (cf. notifieur.go).
	notifierDerivations(ctx, titleSlug, ecrits)
}

// lireArtefacts lit et deserialise chaque artefact UNE fois. Un artefact illisible est un echec
// de CE match, jamais du lot : il est journalise et ecarte.
func lireArtefacts(ctx context.Context, d Deps, ranges []ArtefactRange) []artefactLu {
	out := make([]artefactLu, 0, len(ranges))
	for _, r := range ranges {
		doc, octets, err := lireDocumentRange(r.Path)
		if err != nil {
			slog.WarnContext(ctx, "post-sync: artefact range mais illisible — aucune derivation",
				"gamertag", d.Gamertag, "match_id", r.MatchID, "path", r.Path, "err", err)
			continue
		}
		out = append(out, artefactLu{matchID: r.MatchID, path: r.Path, doc: doc, octets: octets})
	}
	return out
}
