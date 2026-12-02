package wire

// clips_prep3d_test.go — ce que la file des clips lit de la préparation 3D : une construction qui tourne vraiment, pas
// une demande qui attend dans la file. Le service de préparation est le vrai, sur une scène simulée.

import (
	"context"
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/port"
	"levelup/go-api/internal/service/replay3d"
)

const (
	prep3dTitle = "halo_infinite"
	prep3dXUID  = "2533274800000001"
	prep3dMatch = "m00"
)

// prepScene : une scène simulée dont la construction reste « en cours » tant que `build` est vrai.
type prepScene struct{ build *atomic.Bool }

func (prepScene) Handler() http.Handler                                        { return http.NotFoundHandler() }
func (prepScene) PrepareLibraries()                                            {}
func (prepScene) Register(context.Context, string, domain.Replay3DMatch) error { return nil }
func (s prepScene) StartBuild(string, string) domain.Replay3DBuildStatus {
	return s.Status("", "")
}
func (s prepScene) Status(string, string) domain.Replay3DBuildStatus {
	if s.build.Load() {
		return domain.Replay3DBuildStatus{State: domain.Replay3DBuildBuilding}
	}
	return domain.Replay3DBuildStatus{State: domain.Replay3DBuildReady, Progress: 1}
}
func (prepScene) Cancel(string, string) domain.Replay3DBuildStatus {
	return domain.Replay3DBuildStatus{State: domain.Replay3DBuildAbsent}
}
func (prepScene) LibrariesStatus() domain.Replay3DBuildStatus {
	return domain.Replay3DBuildStatus{State: domain.Replay3DBuildReady, Progress: 1}
}
func (prepScene) Usage() (domain.Replay3DUsage, error) { return domain.Replay3DUsage{}, nil }
func (prepScene) RemoveMatch(string) (int64, error)    { return 0, nil }
func (prepScene) RemoveMap(string) (int64, error)      { return 0, nil }
func (prepScene) PresenceFile() string                 { return "" }
func (prepScene) Close(time.Duration)                  {}

// prep3dRegistry : un registre dont le service de préparation 3D est ouvert sur la scène simulée. filmPresent dit si
// le film du match est à l'archive.
func prep3dRegistry(t *testing.T, filmPresent, build *atomic.Bool) *ServiceRegistry {
	t.Helper()
	svc := replay3d.New(replay3d.Config{
		Capable: true,
		Open: func(context.Context, port.Scene3DPlacement) (port.Scene3D, error) {
			return prepScene{build: build}, nil
		},
		Settings: func() (domain.Replay3DSettings, error) {
			return domain.Replay3DSettings{State: domain.Replay3DStateActive, Deploy: "/jeu"}, nil
		},
		DataDir: func() string { return t.TempDir() },
		Grace:   50 * time.Millisecond,
		Folder:  replay3d.FolderConfig{StateDir: func() string { return t.TempDir() }},
		Prep: replay3d.PrepConfig{
			TitleSupports: func(string) bool { return true },
			MatchInfo: func(context.Context, string, string) (port.Replay3DMatchInfo, error) {
				return port.Replay3DMatchInfo{Known: true, FullID: prep3dMatch, MapName: "Recharge", ArtifactPresent: true}, nil
			},
			ReadChunk0: func(string, string) ([]byte, error) {
				if !filmPresent.Load() {
					return nil, domain.ErrReplay3DFilmMissing
				}
				return []byte("chunk0"), nil
			},
			PollEvery:      5 * time.Millisecond,
			FilmRetryEvery: time.Hour,
			FilmMaxRetries: 50,
		},
	})
	svc.Start(context.Background())
	t.Cleanup(func() { svc.Close(context.Background()) })
	return (&ServiceRegistry{}).WithReplay3D(svc)
}

func waitFor(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(2 * time.Millisecond)
	}
	t.Fatalf("délai dépassé : %s", what)
}

// Une préparation qui attend son film absent reste dans la file de la préparation 3D, mais rien ne se construit : les
// clips ne sont pas retenus. Quand le film arrive et que la construction tourne, ils le sont.
func TestPreparation3DBusy_SeulementPendantUneConstruction(t *testing.T) {
	var film, build atomic.Bool
	build.Store(true)
	reg := prep3dRegistry(t, &film, &build)
	reg.replay3D.EnqueueAuto(context.Background(), prep3dTitle, prep3dXUID, []string{prep3dMatch})

	waitFor(t, "demande en file, film attendu", func() bool {
		st, err := reg.replay3D.DesktopState(context.Background())
		return err == nil && st.QueueLength > 0
	})
	for range 20 {
		if reg.preparation3DBusy() {
			t.Fatal("une demande qui attend son film ne construit rien : les clips ne doivent pas attendre")
		}
		time.Sleep(time.Millisecond)
	}

	film.Store(true)
	ref := port.Replay3DRef{TitleSlug: prep3dTitle, MatchID: prep3dMatch, XUID: prep3dXUID}
	if _, err := reg.replay3D.Prepare(context.Background(), ref, domain.Replay3DQualityStandard); err != nil { // « Réessayer » : sans attendre le délai de reprise
		t.Fatal(err)
	}
	waitFor(t, "construction vue par la file des clips", reg.preparation3DBusy)

	build.Store(false)
	waitFor(t, "construction terminée", func() bool { return !reg.preparation3DBusy() })
}
