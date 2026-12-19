package wire

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	detector "levelup/go-api/internal/analysis/highlights"
	"levelup/go-api/internal/config"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/domain/title"
	"levelup/go-api/internal/games"
	"levelup/go-api/internal/i18n"
	"levelup/go-api/internal/platform/duckdb"
	"levelup/go-api/internal/platform/friendstore"
	"levelup/go-api/internal/port"
	"levelup/go-api/internal/replayartifact"
	"levelup/go-api/internal/service/clips"
	"levelup/go-api/internal/service/highlights"
	"levelup/go-api/internal/service/replay3d"
)

const (
	clipsTestTitle  = "halo_infinite"
	clipsTestMatch  = "aaaa1111-0000-0000-0000-000000000001"
	clipsTestMoment = "aabbccdd00112233"
)

// clipsRegistry : un registre sur un dépôt temporaire, dont le titre produit des temps forts ; le fichier de temps forts
// du match contient un moment du joueur 111.
func clipsRegistry(t *testing.T) *ServiceRegistry {
	t.Helper()
	root := t.TempDir()
	reg := &ServiceRegistry{
		cfg: &config.AppConfig{RepoRoot: root},
		resolve: func(context.Context, string) (*duckdb.PlayerDB, error) {
			return &duckdb.PlayerDB{XUID: "111", Gamertag: "JoueurA"}, nil
		},
	}
	paths := reg.cfg.PathResolver()
	set := highlights.NewSet(map[string]*highlights.Service{
		clipsTestTitle: highlights.New(clipsTestTitle, paths, games.CapabilityMap{games.CapHighlights: games.CapSupported}, nil),
	})
	reg.highlightsOnce.Do(func() { reg.highlightsSet = set })
	file := port.MatchHighlights{
		SchemaVersion: highlights.FileSchemaVersion, DetectorRevision: detector.Revision, MatchID: clipsTestMatch, FrameIntervalMs: 100,
		Players: []detector.PlayerMoments{{XUID: "111", Moments: []detector.Moment{{ID: clipsTestMoment, StartFrame: 200, EndFrame: 320, Acts: []detector.MomentAct{{Frame: 230}, {Frame: 300}}}}}},
	}
	raw, err := json.Marshal(file)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := replayartifact.Write(context.Background(), paths.HighlightsPath(clipsTestTitle, clipsTestMatch), raw); err != nil {
		t.Fatal(err)
	}
	return reg
}

// Le moment d'un clip se retrouve par son identité dans les temps forts du match : le joueur qu'il montre et ses bornes.
func TestClipMoment_RetrouveLeMoment(t *testing.T) {
	reg := clipsRegistry(t)
	m, err := reg.clipMoment(context.Background(), clipsTestTitle, "JoueurA", clipsTestMatch, clipsTestMoment)
	if err != nil {
		t.Fatalf("clipMoment : %v", err)
	}
	step := int64(detector.FrameStepMs(100))
	if m.XUID != "111" || m.StartReplayMs != 200*step || m.EndReplayMs != 320*step {
		t.Errorf("moment = %+v", m)
	}
	if len(m.ActsMs) != 2 || m.ActsMs[0] != 230*step || m.ActsMs[1] != 300*step {
		t.Errorf("actes = %v", m.ActsMs)
	}
}

// Un moment inconnu, ou un match sans fichier de temps forts, se rend « moment introuvable » : jamais une panne.
func TestClipMoment_Introuvable(t *testing.T) {
	reg := clipsRegistry(t)
	if _, err := reg.clipMoment(context.Background(), clipsTestTitle, "JoueurA", clipsTestMatch, "ffff"); !errors.Is(err, domain.ErrClipMomentNotFound) {
		t.Errorf("moment inconnu : err = %v", err)
	}
	if _, err := reg.clipMoment(context.Background(), clipsTestTitle, "JoueurA", "bbbb2222-0000-0000-0000-000000000002", clipsTestMoment); !errors.Is(err, domain.ErrClipMomentNotFound) {
		t.Errorf("match sans fichier : err = %v", err)
	}
}

// Halo 5 : un titre qui ne produit pas de temps forts rend games.ErrCapabilityNotSupported (dégradation propre).
func TestClipMoment_TitreSansTempsForts(t *testing.T) {
	reg := clipsRegistry(t)
	_, err := reg.clipMoment(context.Background(), "halo_5", "JoueurA", clipsTestMatch, clipsTestMoment)
	if !errors.Is(err, games.ErrCapabilityNotSupported) {
		t.Errorf("err = %v, attendu ErrCapabilityNotSupported", err)
	}
}

// Sans scène 3D (aucun service, ou scène non ouverte), la haute définition ne se prépare pas : le clip échoue avec sa
// raison au lieu d'attendre sans fin.
func TestClipHighState_SceneFermee(t *testing.T) {
	reg := clipsRegistry(t)
	cj := domain.ClipJob{ID: "j", TitleSlug: clipsTestTitle, MatchID: clipsTestMatch, PlayerSlug: "JoueurA"}
	if st, err := reg.clipHighState(context.Background(), cj); err != nil || st != clips.HighFailed {
		t.Errorf("sans service 3D : %v, %v ; attendu HighFailed", st, err)
	}
	if reg.preparation3DBusy() {
		t.Error("sans scène, aucune préparation 3D n'occupe la machine")
	}
}

// L'espace libre se lit sur le disque qui porte le dossier, même s'il n'existe pas encore (plus proche ancêtre).
func TestFreeBytesAt(t *testing.T) {
	dir := t.TempDir()
	free, err := freeBytesAt(filepath.Join(dir, "pas", "encore", "cree"))
	if err != nil || free <= 0 {
		t.Fatalf("freeBytesAt = %d, %v", free, err)
	}
}

// La file se relie au registre, reprend sa file persistée et reste utilisable ; le total des clips d'un dépôt vide est nul.
func TestBindClips_RelieEtReprend(t *testing.T) {
	reg := clipsRegistry(t)
	if _, err := reg.ClipQueue().State(context.Background()); !errors.Is(err, domain.ErrClipUnavailable) {
		t.Fatalf("avant la liaison : err = %v, attendu ErrClipUnavailable", err)
	}
	// Un fichier de file laissé par un arrêt précédent : un clip en cours.
	paths := reg.cfg.PathResolver()
	if err := os.MkdirAll(filepath.Dir(paths.ClipQueuePath()), 0o755); err != nil {
		t.Fatal(err)
	}
	persisted := `{"version":1,"jobs":[{"id":"abc","title_slug":"halo_infinite","match_id":"` + clipsTestMatch +
		`","player_slug":"JoueurA","moment_id":"` + clipsTestMoment + `","xuid":"111","start_replay_ms":1,"end_replay_ms":9000,"fps":30,"state":"running","attempts":0,"requested_at":"2026-12-02T10:00:00Z"}]}`
	if err := os.WriteFile(paths.ClipQueuePath(), []byte(persisted), 0o644); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	var wg sync.WaitGroup
	reg.BindClips(ctx, &wg, nil)
	defer func() { cancel(); wg.Wait() }()
	st, err := reg.ClipQueue().State(ctx)
	if err != nil {
		t.Fatalf("après la liaison : %v", err)
	}
	if len(st.Jobs) != 1 || st.Jobs[0].ID != "abc" || st.Jobs[0].State == domain.ClipStateRunning {
		t.Errorf("un rendu interrompu par l'arrêt repart en file : %+v", st.Jobs)
	}
	if st.ClipCount != 0 || st.UsedBytes != 0 || st.WarnBytes != domain.ClipDefaultWarnBytes {
		t.Errorf("dépôt vide : %+v", st)
	}
}

// L'offre de rendu de clips se décide sur la configuration : le rejeu 3D est actif dans les réglages et le titre produit
// des temps forts. La scène n'est pas ouverte : l'application lit le bootstrap dès son lancement, des secondes avant
// qu'elle le soit, et ne le relit pas.
func TestClipsOffered_SurLaConfigurationAvantLOuvertureDeLaScene(t *testing.T) {
	titreAvecTempsForts := &title.TitleDescriptor{Slug: clipsTestTitle, Capabilities: []title.Capability{title.CapHighlights}}
	titreSans := &title.TitleDescriptor{Slug: "autre"}
	reglage := domain.Replay3DSettings{State: domain.Replay3DStateActive, Deploy: "/jeu"}
	svc := replay3d.New(replay3d.Config{
		Capable:  true,
		Settings: func() (domain.Replay3DSettings, error) { return reglage, nil },
		DataDir:  func() string { return "/3d" },
	})
	reg := &ServiceRegistry{replay3D: svc}

	if svc.Opened() {
		t.Fatal("pré-requis : la scène n'est pas ouverte")
	}
	if !reg.ClipsOffered(titreAvecTempsForts) {
		t.Error("rejeu 3D actif et titre à temps forts : le rendu est offert, scène ouverte ou non")
	}
	if reg.ClipsOffered(titreSans) || reg.ClipsOffered(nil) {
		t.Error("un titre sans temps forts n'offre pas de clips")
	}
	reglage = domain.Replay3DSettings{State: domain.Replay3DStateRefused}
	if reg.ClipsOffered(titreAvecTempsForts) {
		t.Error("le rejeu 3D coupé dans les réglages retire l'offre, comme can_view_replay_3d")
	}
	if (&ServiceRegistry{}).ClipsOffered(titreAvecTempsForts) {
		t.Error("sans service de scène, rien n'est offert")
	}
}

// Le rejeu 3D est offert d'après la configuration, scène ouverte ou non : l'application lit le bootstrap avant l'ouverture de
// la scène et ne le relit pas. Il suit le réglage à chaud.
func TestReplay3DOffered_SurLaConfigurationAvantLOuvertureDeLaScene(t *testing.T) {
	reglage := domain.Replay3DSettings{State: domain.Replay3DStateActive, Deploy: "/jeu"}
	svc := replay3d.New(replay3d.Config{
		Capable:  true,
		Settings: func() (domain.Replay3DSettings, error) { return reglage, nil },
		DataDir:  func() string { return "/3d" },
	})
	reg := &ServiceRegistry{replay3D: svc}
	if svc.Opened() {
		t.Fatal("pré-requis : la scène n'est pas ouverte")
	}
	if !reg.Replay3DOffered() {
		t.Error("rejeu 3D actif avec un jeu désigné : offert avant l'ouverture de la scène")
	}
	reglage = domain.Replay3DSettings{State: domain.Replay3DStateRefused}
	if reg.Replay3DOffered() {
		t.Error("rejeu 3D coupé dans les réglages : plus offert")
	}
	if (&ServiceRegistry{}).Replay3DOffered() {
		t.Error("sans service de scène, rien n'est offert")
	}
}

// Seuls les moments du joueur et de ses amis se filment : celui d'un inconnu du film est refusé comme un moment introuvable.
func TestClipMoment_RefuseLeMomentDUnInconnu(t *testing.T) {
	reg := clipsRegistry(t)
	paths := reg.cfg.PathResolver()
	file := port.MatchHighlights{
		SchemaVersion: highlights.FileSchemaVersion, DetectorRevision: detector.Revision, MatchID: clipsTestMatch, FrameIntervalMs: 100,
		Players: []detector.PlayerMoments{
			{XUID: "111", Moments: []detector.Moment{{ID: "aaaa0000aaaa0001", StartFrame: 200, EndFrame: 320}}},
			{XUID: "222", Moments: []detector.Moment{{ID: "aaaa0000aaaa0002", StartFrame: 400, EndFrame: 520}}},
			{XUID: "333", Moments: []detector.Moment{{ID: "aaaa0000aaaa0003", StartFrame: 600, EndFrame: 720}}},
		},
	}
	raw, err := json.Marshal(file)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := replayartifact.Write(context.Background(), paths.HighlightsPath(clipsTestTitle, clipsTestMatch), raw); err != nil {
		t.Fatal(err)
	}
	profiles := `{"version":"3.0","profiles":{"` + clipsTestTitle + `":{` +
		`"JoueurA":{"db_path":"a.duckdb","xuid":"111"},"Ami":{"db_path":"b.duckdb","xuid":"222"},"Inconnu":{"db_path":"c.duckdb","xuid":"333"}}}}`
	reg.cfg.DBProfilesPath = filepath.Join(reg.cfg.RepoRoot, "db_profiles.json")
	if err := os.WriteFile(reg.cfg.DBProfilesPath, []byte(profiles), 0o600); err != nil {
		t.Fatal(err)
	}
	store := friendstore.NewFriendStore(filepath.Join(t.TempDir(), "player_friends.json"))
	if _, err := store.Set("111", "JoueurA", []string{"Ami"}); err != nil {
		t.Fatal(err)
	}
	reg.WithFriendStore(store)

	for _, c := range []struct {
		moment string
		want   error
	}{{"aaaa0000aaaa0001", nil}, {"aaaa0000aaaa0002", nil}, {"aaaa0000aaaa0003", domain.ErrClipMomentNotFound}} {
		_, err := reg.clipMoment(context.Background(), clipsTestTitle, "JoueurA", clipsTestMatch, c.moment)
		if !errors.Is(err, c.want) {
			t.Errorf("moment %s : err = %v, attendu %v", c.moment, err, c.want)
		}
	}
}

// L'instant d'un moment sur l'horloge du match est servi tel que les temps forts le donnent : il manque quand le coup
// d'envoi n'est pas lu dans le film.
func TestClipMoment_InstantSurLHorlogeDuMatch(t *testing.T) {
	reg := clipsRegistry(t)
	m, err := reg.clipMoment(context.Background(), clipsTestTitle, "JoueurA", clipsTestMatch, clipsTestMoment)
	if err != nil || m.StartMatchMs != nil {
		t.Fatalf("coup d'envoi non lu : %+v, %v", m, err)
	}
	paths := reg.cfg.PathResolver()
	file := port.MatchHighlights{
		SchemaVersion: highlights.FileSchemaVersion, DetectorRevision: detector.Revision, MatchID: clipsTestMatch, FrameIntervalMs: 100, ClockKnown: true,
		Players: []detector.PlayerMoments{{XUID: "111", Moments: []detector.Moment{{ID: clipsTestMoment, StartFrame: 200, EndFrame: 320, StartMs: 359_000}}}},
	}
	raw, _ := json.Marshal(file)
	if _, _, err := replayartifact.Write(context.Background(), paths.HighlightsPath(clipsTestTitle, clipsTestMatch), raw); err != nil {
		t.Fatal(err)
	}
	m, err = reg.clipMoment(context.Background(), clipsTestTitle, "JoueurA", clipsTestMatch, clipsTestMoment)
	if err != nil || m.StartMatchMs == nil || *m.StartMatchMs != 359_000 {
		t.Errorf("coup d'envoi lu : %+v, %v", m, err)
	}
}

// Le match d'un clip se nomme comme celui de la file du rejeu 3D : les libellés par langue et la date de fin du registre ;
// un match absent du registre est refusé, jamais nommé par un identifiant.
func TestClipMatchOf(t *testing.T) {
	end := time.Date(2026, 12, 2, 20, 30, 0, 0, time.UTC)
	got, err := clipMatchOf(port.Replay3DMatchInfo{
		Known: true, MapLabels: i18n.Text{"fr": "Détachement"}, ModeLabels: i18n.Text{"fr": "Assassin en équipe"}, EndedAt: end,
	})
	if err != nil || got.MapNames.Pick("fr") != "Détachement" || got.ModeNames.Pick("fr") != "Assassin en équipe" || !got.PlayedAt.Equal(end) {
		t.Errorf("match connu = %+v, %v", got, err)
	}
	if _, err := clipMatchOf(port.Replay3DMatchInfo{}); err == nil {
		t.Errorf("un match absent du registre doit être refusé")
	}
}
