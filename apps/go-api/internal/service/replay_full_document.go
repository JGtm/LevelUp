package service

// replay_full_document.go — LE DOCUMENT COMPLET DU REJEU, POUR LA SCÈNE 3D DU BUREAU.
//
// Le document servi à la page est une projection du document stocké : il ne porte pas les champs que seule la
// scène lit (tirs, gestes, rechargements, armes tirées, lectures de munitions, dégâts par emplacement). La scène
// reçoit donc le document stocké lui-même, tous les champs du décodeur, avec ce que le titre résout à la requête
// (`resolveStored`, les mêmes résolutions que le document 2D : calques de carte, clés et rôles des armes, libellés)
// et les causes des frags sous la clé `killCauses`. Seules les clés qu'une résolution change sont réécrites ; les
// autres, champs que le type du décodeur ne connaît pas compris, restent celles de l'artefact. Les causes des frags
// ne se servent QUE par cette route, jamais avec le document 2D de la page.
//
// La cuisson du rejeu range la cause de chaque frag dans un fichier à côté de l'artefact (`replaybuild`,
// kill_causes.go) ; elle n'écrit rien dans l'artefact. Le service lit ce petit fichier à la requête, sans décodage.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"

	"levelup/go-api/internal/domain/replaydoc"
	"levelup/go-api/internal/domain/title"
	"levelup/go-api/internal/port"
	"levelup/go-api/internal/replayartifact"

	"github.com/JGtm/halo-infinite-film-decoder/replay"
)

// NewReplayFullDocumentService construit le service du document complet d'un titre. Il ne sert que le bureau
// (le câblage ne le pose que là) et ne passe jamais par la démo.
func NewReplayFullDocumentService(titleSlug, repoRoot string, maps port.ReplayMapNameRepo, labels port.ReplayLabelSource,
	opts ...ReplayOption) port.ReplayFullDocument {
	return applyReplayOptions(&replayService{titleSlug: titleSlug, repoRoot: repoRoot,
		artifactsDir: title.NewPathResolver(repoRoot).ReplayArtifactsDir(titleSlug), maps: maps, labels: labels}, opts)
}

// GetFullReplay rend le document stocké du match avec les résolutions du titre, et ses causes des frags quand le
// fichier existe. Sans cause ni clé changée par une résolution, les octets rendus sont ceux de l'artefact.
func (s *replayService) GetFullReplay(ctx context.Context, matchID string) ([]byte, error) {
	if s.modeNonGere(ctx, matchID) {
		return nil, port.ErrReplayNotAvailable
	}
	raw, err := replayartifact.ReadBytes(s.artifactPath(matchID))
	if errors.Is(err, os.ErrNotExist) {
		return nil, port.ErrReplayNotAvailable
	}
	if err != nil {
		return nil, fmt.Errorf("lecture artefact rejeu %s: %w", matchID, err)
	}
	raw, err = s.withStoredResolutions(ctx, matchID, raw)
	if err != nil {
		return nil, err
	}
	causes := s.killCausesOf(ctx, matchID)
	if len(causes) == 0 {
		return raw, nil
	}
	enc, err := json.Marshal(causes)
	if err != nil {
		return nil, fmt.Errorf("sérialisation des causes des frags %s: %w", matchID, err)
	}
	return withKillCausesKey(raw, enc)
}

// withStoredResolutions applique `resolveStored` au document `raw` et n'en réécrit que les clés de premier niveau
// dont la valeur change : une clé que le type du décodeur ne connaît pas, ou qu'aucune résolution ne touche, garde
// ses octets. Sans changement, `raw` est rendu tel quel.
func (s *replayService) withStoredResolutions(ctx context.Context, matchID string, raw []byte) ([]byte, error) {
	var doc replay.ReplayDocument
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("désérialisation artefact rejeu %s: %w", matchID, err)
	}
	before, err := json.Marshal(&doc)
	if err != nil {
		return nil, fmt.Errorf("sérialisation du document stocké %s: %w", matchID, err)
	}
	s.resolveStored(ctx, matchID, &doc)
	after, err := json.Marshal(&doc)
	if err != nil {
		return nil, fmt.Errorf("sérialisation du document résolu %s: %w", matchID, err)
	}
	return overlayChangedKeys(raw, before, after)
}

// overlayChangedKeys réécrit dans l'objet JSON `raw` les clés de premier niveau dont la valeur diffère entre `before`
// et `after` (deux sérialisations du même type), et retire celles que `after` n'a plus. Aucune clé changée : `raw`.
func overlayChangedKeys(raw, before, after []byte) ([]byte, error) {
	var b, a map[string]json.RawMessage
	if err := json.Unmarshal(before, &b); err != nil {
		return nil, fmt.Errorf("document de rejeu avant résolution: %w", err)
	}
	if err := json.Unmarshal(after, &a); err != nil {
		return nil, fmt.Errorf("document de rejeu résolu: %w", err)
	}
	changed := map[string]json.RawMessage{}
	var removed []string
	for k, v := range a {
		if !bytes.Equal(b[k], v) {
			changed[k] = v
		}
	}
	for k := range b {
		if _, ok := a[k]; !ok {
			removed = append(removed, k)
		}
	}
	if len(changed) == 0 && len(removed) == 0 {
		return raw, nil
	}
	var out map[string]json.RawMessage
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("document de rejeu: objet JSON attendu: %w", err)
	}
	for k, v := range changed {
		out[k] = v
	}
	for _, k := range removed {
		delete(out, k)
	}
	return json.Marshal(out)
}

// killCausesOf rend les causes des frags rangées pour ce match, nil sans fichier. Un fichier illisible est journalisé
// (et compté par la porte) puis ignoré : le rejeu se sert sans ses causes.
func (s *replayService) killCausesOf(ctx context.Context, matchID string) []replaydoc.KillCause {
	path := title.KillCausesFileIn(s.artifactsDir, title.FilmShortMatchID(matchID))
	causes, err := replayartifact.ReadKillCauses(path)
	if err != nil {
		slog.WarnContext(ctx, "rejeu : causes des frags illisibles — document servi sans elles",
			"match_id", matchID, "path", path, "err", err)
		return nil
	}
	return causes
}

// withKillCausesKey ajoute `"killCauses":<causes>` à la fin d'un document JSON objet, sans le relire ni le
// réordonner : un artefact ne porte jamais cette clé (les causes se rangent à part).
func withKillCausesKey(doc, causes []byte) ([]byte, error) {
	body := bytes.TrimRight(doc, " \t\r\n")
	if len(body) < 2 || body[0] != '{' || body[len(body)-1] != '}' {
		return nil, errors.New("document de rejeu: objet JSON attendu")
	}
	inner := bytes.TrimSpace(body[1 : len(body)-1])
	out := make([]byte, 0, len(body)+len(causes)+16)
	if len(inner) == 0 {
		out = append(out, '{')
	} else {
		out = append(out, body[:len(body)-1]...)
		out = append(out, ',')
	}
	out = append(out, `"killCauses":`...)
	out = append(out, causes...)
	return append(out, '}'), nil
}
