// Package highlights range et sert les TEMPS FORTS d'un match : le détecteur (analysis/highlights) lit le
// rejeu rangé et le service écrit un fichier par match, à côté de l'artefact, dans un sous-dossier que les
// listages d'artefacts sautent (`PathResolver.HighlightsPath`).
//
// AUCUNE ÉCRITURE EN BASE. Le fichier est un dérivé de l'artefact, recalculable sans relire le film : la
// révision du détecteur ([detector.Revision]) est la seule chose qui dit qu'il est périmé, et elle vit dans
// le fichier lui-même. Il n'y a donc aucune exposition au bug de l'index ART, ni lease, ni marque en base.
//
// DEUX CHEMINS DE CALCUL, UN SEUL CALCUL. [Service.ComputeFromDocument] sert l'artefact qui vient d'être
// rangé (le document est déjà en main) ; [Service.Backfill] liste le dossier des rejeux et rattrape, UN
// artefact à la fois, ce qui manque ou date d'une autre révision. Les deux passent par la même fonction.
package highlights

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"time"

	detector "levelup/go-api/internal/analysis/highlights"
	"levelup/go-api/internal/domain/title"
	"levelup/go-api/internal/games"
	"levelup/go-api/internal/port"
	"levelup/go-api/internal/replayartifact"

	"github.com/JGtm/halo-infinite-film-decoder/replay"
)

// FileSchemaVersion est la version de la FORME du fichier de temps forts. Elle ne change qu'avec la forme ;
// la révision du détecteur, elle, change avec ses règles.
const FileSchemaVersion = 3

// Service produit et sert les temps forts des matchs d'UN titre.
type Service struct {
	titleSlug string
	paths     *title.PathResolver
	caps      games.CapabilityMap
	labels    port.ReplayLabelSource
	// heavyAllowed : faux tant qu'un travail lourd est déconseillé (partie en cours). Nil : toujours permis.
	heavyAllowed func() bool
	// pollEvery : le délai entre deux lectures de heavyAllowed pendant l'attente du rattrapage.
	pollEvery time.Duration
}

var (
	_ port.HighlightsReader   = (*Service)(nil)
	_ port.HighlightsProducer = (*Service)(nil)
)

// New construit le service d'un titre. `caps` porte les capabilities du titre : sans `highlights`, chaque
// appel rend games.ErrCapabilityNotSupported et ne touche à aucun fichier. `labels` donne le catalogue
// d'armes du titre (le rôle de précision se lit dessus) : il est obligatoire, un fichier calculé sans lui
// serait pris pour courant alors qu'il ignore les armes de précision.
func New(titleSlug string, paths *title.PathResolver, caps games.CapabilityMap, labels port.ReplayLabelSource) *Service {
	return &Service{titleSlug: titleSlug, paths: paths, caps: caps, labels: labels, pollEvery: 30 * time.Second}
}

// WithHeavyGate demande au rattrapage d'attendre que `allowed` rende vrai avant chaque artefact (une partie
// en cours prend la machine). Rend le service, pour le chaînage.
func (s *Service) WithHeavyGate(allowed func() bool) *Service {
	s.heavyAllowed = allowed
	return s
}

// supported refuse un titre qui ne produit pas de temps forts.
func (s *Service) supported() error {
	if !s.caps.Has(games.CapHighlights) {
		return fmt.Errorf("temps forts du titre %q : %w", s.titleSlug, games.ErrCapabilityNotSupported)
	}
	return nil
}

// Compute lit l'artefact rangé d'un match et écrit son fichier de temps forts.
func (s *Service) Compute(ctx context.Context, matchID string) error {
	if err := s.supported(); err != nil {
		return err
	}
	doc, err := s.readArtifact(s.paths.ReplayArtifactPath(s.titleSlug, matchID))
	if err != nil {
		return err
	}
	return s.ComputeFromDocument(ctx, matchID, doc)
}

// readArtifact lit et désérialise un artefact de rejeu. Absent : port.ErrReplayNotAvailable.
func (s *Service) readArtifact(path string) (*replay.ReplayDocument, error) {
	raw, err := replayartifact.ReadBytes(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, port.ErrReplayNotAvailable
	}
	if err != nil {
		return nil, fmt.Errorf("lecture de l'artefact : %w", err)
	}
	var doc replay.ReplayDocument
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("désérialisation de l'artefact %s : %w", path, err)
	}
	return &doc, nil
}

// ComputeFromDocument détecte les temps forts d'un document DÉJÀ lu et écrit le fichier du match. C'est le
// calcul unique : l'artefact qui vient d'être rangé et le rattrapage y passent tous les deux.
func (s *Service) ComputeFromDocument(ctx context.Context, matchID string, doc *replay.ReplayDocument) error {
	if err := s.supported(); err != nil {
		return err
	}
	start := time.Now()
	roles, err := s.weaponRoles()
	if err != nil {
		return err
	}
	matchID = firstNonEmpty(doc.MatchID, matchID)
	in := inputFromDocument(doc, roles)
	in.MatchID = matchID
	players := detector.Detect(in, detector.DefaultParams())
	file := port.MatchHighlights{
		SchemaVersion:         FileSchemaVersion,
		DetectorRevision:      detector.Revision,
		MatchID:               matchID,
		ArtifactSchemaVersion: doc.SchemaVersion,
		FrameIntervalMs:       in.FrameMs,
		ClockKnown:            doc.OriginMs != nil && doc.T0FilmMs != nil,
		Players:               players,
	}
	raw, err := json.Marshal(file)
	if err != nil {
		return fmt.Errorf("sérialisation des temps forts de %s : %w", matchID, err)
	}
	path := s.paths.HighlightsPath(s.titleSlug, matchID)
	if _, _, err := replayartifact.Write(ctx, path, raw); err != nil {
		return fmt.Errorf("écriture des temps forts de %s : %w", matchID, err)
	}
	slog.InfoContext(ctx, "temps forts : fichier écrit",
		"title_slug", s.titleSlug, "match_id", matchID, "joueurs", len(players), "moments", countMoments(players),
		"revision", detector.Revision, "duree_ms", time.Since(start).Milliseconds())
	return nil
}

// weaponRoles rend la lecture « identifiant d'arme du film -> rôle de combat » du catalogue du titre.
func (s *Service) weaponRoles() (func(string) string, error) {
	cat, err := s.labels.LabelCatalogue(s.titleSlug)
	if err != nil {
		return nil, fmt.Errorf("catalogue d'armes du titre %q : %w", s.titleSlug, err)
	}
	return func(id string) string {
		family, ok := replay.FamilyOfWeaponID(id)
		if !ok {
			return ""
		}
		return cat.Roles[cat.Keys[family]]
	}, nil
}

// Get lit le fichier de temps forts d'un match, tel qu'il a été écrit.
func (s *Service) Get(ctx context.Context, matchID string) (port.MatchHighlights, error) {
	if err := s.supported(); err != nil {
		return port.MatchHighlights{}, err
	}
	raw, err := replayartifact.ReadBytes(s.paths.HighlightsPath(s.titleSlug, matchID))
	if errors.Is(err, os.ErrNotExist) {
		return port.MatchHighlights{}, port.ErrHighlightsNotAvailable
	}
	if err != nil {
		return port.MatchHighlights{}, fmt.Errorf("lecture des temps forts de %s : %w", matchID, err)
	}
	var out port.MatchHighlights
	if err := json.Unmarshal(raw, &out); err != nil {
		slog.ErrorContext(ctx, "temps forts : fichier illisible", "title_slug", s.titleSlug, "match_id", matchID, "err", err)
		return port.MatchHighlights{}, fmt.Errorf("désérialisation des temps forts de %s : %w", matchID, err)
	}
	return out, nil
}

func countMoments(players []detector.PlayerMoments) int {
	n := 0
	for _, p := range players {
		n += len(p.Moments)
	}
	return n
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}
