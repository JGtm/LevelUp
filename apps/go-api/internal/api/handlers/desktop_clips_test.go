package handlers_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"levelup/go-api/internal/api/handlers"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/games"
	"levelup/go-api/internal/port"
)

// fakeClipQueue : la file des clips, réduite à ce que les routes lui demandent.
type fakeClipQueue struct {
	state     domain.ClipQueueState
	next      domain.ClipNextResponse
	progress  domain.ClipProgressResponse
	received  []byte
	recvJob   string
	recvClaim string
	cancelled string
	warn      int64
	failed    domain.ClipFailRequest
	failedJob string
	request   port.ClipRequestCall
	results   []domain.ClipRequestResult
	err       error
	recvErr   error
}

func (f *fakeClipQueue) Request(_ context.Context, c port.ClipRequestCall) ([]domain.ClipRequestResult, error) {
	f.request = c
	return f.results, f.err
}
func (f *fakeClipQueue) State(context.Context) (domain.ClipQueueState, error) { return f.state, f.err }
func (f *fakeClipQueue) Cancel(_ context.Context, id string) (domain.ClipQueueState, error) {
	f.cancelled = id
	return f.state, f.err
}
func (f *fakeClipQueue) SetWarnBytes(_ context.Context, n int64) (domain.ClipQueueState, error) {
	f.warn = n
	return f.state, f.err
}
func (f *fakeClipQueue) NextTask(context.Context) (domain.ClipNextResponse, error) {
	return f.next, f.err
}
func (f *fakeClipQueue) Progress(context.Context, string, string, float64) (domain.ClipProgressResponse, error) {
	return f.progress, f.err
}
func (f *fakeClipQueue) Fail(_ context.Context, id, claim, code, detail string) error {
	f.failedJob = id
	f.failed = domain.ClipFailRequest{Claim: claim, Code: code, Detail: detail}
	return f.err
}
func (f *fakeClipQueue) Receive(_ context.Context, id, claim string, body io.Reader) (domain.ClipReceivedResponse, error) {
	f.recvJob, f.recvClaim = id, claim
	if f.recvErr != nil {
		return domain.ClipReceivedResponse{}, f.recvErr
	}
	f.received, _ = io.ReadAll(body)
	return domain.ClipReceivedResponse{JobID: id, MediaPath: "JoueurA/LevelUp clips/x.mp4", SizeBytes: int64(len(f.received)), Created: true}, nil
}

func clipsRouter(q port.ClipQueue) http.Handler {
	r := chi.NewRouter()
	h := handlers.NewDesktopClipsHandler(q)
	h.Mount(r)
	h.MountVideo(r)
	return r
}

func clipsDo(h http.Handler, method, path, contentType string, body io.Reader) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, body)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w
}

// L'état de la file est servi en lecture seule : un GET, sans effet.
func TestDesktopClips_EtatEnLectureSeule(t *testing.T) {
	q := &fakeClipQueue{state: domain.ClipQueueState{
		Jobs:      []domain.ClipJobView{{ID: "abc", State: domain.ClipStatePaused, PauseReason: domain.ClipWaitGame}},
		Block:     domain.ClipQueueBlock{Reason: domain.ClipWaitGame, Message: "En attente"},
		UsedBytes: 5 << 30, WarnBytes: 10 << 30,
	}}
	w := clipsDo(clipsRouter(q), http.MethodGet, "/desktop/clips", "", nil)
	var st domain.ClipQueueState
	if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &st) != nil || len(st.Jobs) != 1 || st.Jobs[0].State != domain.ClipStatePaused || st.Block.Reason != "game" {
		t.Fatalf("GET = %d %s", w.Code, w.Body.String())
	}
	if w := clipsDo(clipsRouter(q), http.MethodPost, "/desktop/clips", "application/json", strings.NewReader("{}")); w.Code == http.StatusOK {
		t.Errorf("l'état ne se lit que par GET : POST = %d", w.Code)
	}
}

// La page de rendu prend sa tâche, note son avancement et apprend la perte de sa prise.
func TestDesktopClips_BoucleDeLaPageDeRendu(t *testing.T) {
	q := &fakeClipQueue{
		next:     domain.ClipNextResponse{Task: &domain.ClipTask{JobID: "abc", Claim: "tok", MatchID: "m", XUID: "x", StartReplayMs: 1000, EndReplayMs: 13000, FPS: 30, Quality: "high"}},
		progress: domain.ClipProgressResponse{Abort: true},
	}
	h := clipsRouter(q)

	w := clipsDo(h, http.MethodPost, "/desktop/clips/render/next", "", nil)
	var next domain.ClipNextResponse
	if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &next) != nil || next.Task == nil || next.Task.Claim != "tok" || next.Task.FPS != 30 {
		t.Fatalf("next = %d %s", w.Code, w.Body.String())
	}
	w = clipsDo(h, http.MethodPost, "/desktop/clips/render/abc/progress", "application/json", strings.NewReader(`{"claim":"tok","progress":0.4}`))
	var ack domain.ClipProgressResponse
	if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &ack) != nil || !ack.Abort {
		t.Fatalf("progress = %d %s", w.Code, w.Body.String())
	}
	w = clipsDo(h, http.MethodPost, "/desktop/clips/render/abc/fail", "application/json", strings.NewReader(`{"claim":"tok","code":"encode","detail":"boom"}`))
	if w.Code != http.StatusNoContent || q.failedJob != "abc" || q.failed.Claim != "tok" || q.failed.Detail != "boom" {
		t.Fatalf("fail = %d, reçu %+v pour %s", w.Code, q.failed, q.failedJob)
	}
}

func TestDesktopClips_AnnulationEtSeuil(t *testing.T) {
	q := &fakeClipQueue{}
	h := clipsRouter(q)
	if w := clipsDo(h, http.MethodPost, "/desktop/clips/cancel", "application/json", strings.NewReader(`{"job_id":"abc"}`)); w.Code != http.StatusOK || q.cancelled != "abc" {
		t.Errorf("cancel = %d, clip annulé %q", w.Code, q.cancelled)
	}
	if w := clipsDo(h, http.MethodPost, "/desktop/clips/settings", "application/json", strings.NewReader(`{"warn_bytes":3221225472}`)); w.Code != http.StatusOK || q.warn != 3<<30 {
		t.Errorf("settings = %d, seuil %d", w.Code, q.warn)
	}
	if w := clipsDo(h, http.MethodPost, "/desktop/clips/settings", "application/json", strings.NewReader(`{"warn_bytes":0}`)); w.Code == http.StatusOK {
		t.Errorf("un seuil nul doit être refusé : %d", w.Code)
	}
}

// Les refus de la file deviennent des codes d'API, sans texte d'erreur.
func TestDesktopClips_RefusTraduits(t *testing.T) {
	cas := []struct {
		err    error
		status int
		code   string
	}{
		{domain.ErrClipUnavailable, http.StatusServiceUnavailable, "clips_unavailable"},
		{domain.ErrClipNotFound, http.StatusNotFound, "clip_not_found"},
		{domain.ErrClipNotCancellable, http.StatusConflict, "clip_not_cancellable"},
		{domain.ErrClipClaimLost, http.StatusConflict, "clip_claim_lost"},
		{domain.ErrClipInvalid, http.StatusBadRequest, "clip_invalid"},
		{errors.New("disque plein C:\\secret"), http.StatusInternalServerError, "clips_error"},
	}
	for _, c := range cas {
		t.Run(c.code, func(t *testing.T) {
			w := clipsDo(clipsRouter(&fakeClipQueue{err: c.err}), http.MethodPost, "/desktop/clips/cancel", "application/json", strings.NewReader(`{"job_id":"abc"}`))
			if w.Code != c.status || !strings.Contains(w.Body.String(), c.code) {
				t.Errorf("refus = %d %s, attendu %d %s", w.Code, w.Body.String(), c.status, c.code)
			}
			if strings.Contains(w.Body.String(), "secret") {
				t.Errorf("le texte de l'erreur ne doit pas sortir : %s", w.Body.String())
			}
		})
	}
}

// Dépôt du MP4 : le corps passe en flux à la file avec l'identifiant du clip et le jeton de la prise.
func TestDesktopClips_PutVideo(t *testing.T) {
	q := &fakeClipQueue{}
	mp4 := append([]byte{0, 0, 0, 0x18, 'f', 't', 'y', 'p', 'i', 's', 'o', 'm'}, "contenu"...)
	w := clipsDo(clipsRouter(q), http.MethodPut, "/desktop/clips/render/abc/video?claim=tok", "video/mp4", bytes.NewReader(mp4))
	var res domain.ClipReceivedResponse
	if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &res) != nil || !res.Created || res.MediaPath == "" {
		t.Fatalf("PUT = %d %s", w.Code, w.Body.String())
	}
	if q.recvJob != "abc" || q.recvClaim != "tok" || !bytes.Equal(q.received, mp4) {
		t.Errorf("la file a reçu job=%q claim=%q, %d octets", q.recvJob, q.recvClaim, len(q.received))
	}
	// Le type est celui du fichier, paramètres admis.
	w = clipsDo(clipsRouter(q), http.MethodPut, "/desktop/clips/render/abc/video?claim=tok", "video/mp4; codecs=avc1", bytes.NewReader(mp4))
	if w.Code != http.StatusOK {
		t.Errorf("PUT avec paramètre = %d", w.Code)
	}
}

// Type refusé : tout autre type annoncé reçoit 415 et la file n'est pas appelée.
func TestDesktopClips_PutVideoTypeRefuse(t *testing.T) {
	for _, ct := range []string{"", "text/html", "application/octet-stream", "image/png", "video/webm", "multipart/form-data; boundary=x"} {
		q := &fakeClipQueue{}
		w := clipsDo(clipsRouter(q), http.MethodPut, "/desktop/clips/render/abc/video?claim=tok", ct, strings.NewReader("x"))
		if w.Code != http.StatusUnsupportedMediaType || !strings.Contains(w.Body.String(), "clip_bad_type") {
			t.Errorf("type %q : %d %s", ct, w.Code, w.Body.String())
		}
		if q.recvJob != "" {
			t.Errorf("type %q : la file ne doit pas être appelée", ct)
		}
	}
}

// Taille plafonnée : un corps qui annonce plus que le plafond est refusé avant lecture ; un corps qui dépasse en route est
// coupé par le lecteur plafonné et traduit en 413.
func TestDesktopClips_PutVideoTaillePlafonnee(t *testing.T) {
	q := &fakeClipQueue{}
	req := httptest.NewRequest(http.MethodPut, "/desktop/clips/render/abc/video?claim=tok", strings.NewReader("x"))
	req.Header.Set("Content-Type", "video/mp4")
	req.ContentLength = domain.ClipMaxBytes + 1
	w := httptest.NewRecorder()
	clipsRouter(q).ServeHTTP(w, req)
	if w.Code != http.StatusRequestEntityTooLarge || !strings.Contains(w.Body.String(), "clip_too_large") || q.recvJob != "" {
		t.Errorf("taille annoncée trop grande : %d %s", w.Code, w.Body.String())
	}
	q = &fakeClipQueue{recvErr: domain.ErrClipTooLarge}
	w = clipsDo(clipsRouter(q), http.MethodPut, "/desktop/clips/render/abc/video?claim=tok", "video/mp4", strings.NewReader("x"))
	if w.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("refus de la file : %d", w.Code)
	}
}

func TestDesktopClips_PutVideoRefusDeLaFile(t *testing.T) {
	cas := map[error]struct {
		status int
		code   string
	}{
		domain.ErrClipBadType:       {http.StatusUnsupportedMediaType, "clip_bad_type"},
		domain.ErrClipNotFound:      {http.StatusNotFound, "clip_not_found"},
		domain.ErrClipClaimLost:     {http.StatusConflict, "clip_claim_lost"},
		domain.ErrClipUnavailable:   {http.StatusServiceUnavailable, "clips_unavailable"},
		errors.New("shared_social"): {http.StatusInternalServerError, "clip_store_error"},
	}
	for err, want := range cas {
		w := clipsDo(clipsRouter(&fakeClipQueue{recvErr: err}), http.MethodPut, "/desktop/clips/render/abc/video?claim=tok", "video/mp4", strings.NewReader("x"))
		if w.Code != want.status || !strings.Contains(w.Body.String(), want.code) || strings.Contains(w.Body.String(), "shared_social") {
			t.Errorf("%v : %d %s, attendu %d %s", err, w.Code, w.Body.String(), want.status, want.code)
		}
	}
}

// Demande de clips : une liste de moments, un résultat par moment, sur le titre courant et le joueur du chemin.
func TestClipsRequest_ListeDeMoments(t *testing.T) {
	q := &fakeClipQueue{results: []domain.ClipRequestResult{
		{MatchID: "m1", MomentID: "aa", Created: true, Job: &domain.ClipJobView{ID: "j1", State: domain.ClipStateQueued, Position: 1}},
		{MatchID: "m1", MomentID: "bb", Error: domain.ClipErrorMomentNotFound},
	}}
	r := chi.NewRouter()
	r.Route("/players/{player_slug}", func(r chi.Router) { handlers.NewClipsRequestHandler(q).Mount(r) })
	body := `{"items":[{"match_id":"m1","moment_id":"aa"},{"match_id":"m1","moment_id":"bb"}]}`
	w := clipsDo(r, http.MethodPost, "/players/JoueurA/clips", "application/json", strings.NewReader(body))
	var resp domain.ClipRequestResponse
	if w.Code != http.StatusAccepted || json.Unmarshal(w.Body.Bytes(), &resp) != nil || len(resp.Items) != 2 || !resp.Items[0].Created || resp.Items[1].Error != "moment_not_found" {
		t.Fatalf("POST = %d %s", w.Code, w.Body.String())
	}
	if q.request.PlayerSlug != "JoueurA" || len(q.request.Items) != 2 || q.request.TitleSlug == "" {
		t.Errorf("appel de la file = %+v", q.request)
	}
}

// Un titre sans temps forts : 503 capability_not_supported (dégradation propre, jamais de panique).
func TestClipsRequest_TitreSansTempsForts(t *testing.T) {
	q := &fakeClipQueue{err: games.ErrCapabilityNotSupported}
	r := chi.NewRouter()
	r.Route("/players/{player_slug}", func(r chi.Router) { handlers.NewClipsRequestHandler(q).Mount(r) })
	w := clipsDo(r, http.MethodPost, "/players/JoueurA/clips", "application/json", strings.NewReader(`{"items":[{"match_id":"m1","moment_id":"aa"}]}`))
	if w.Code != http.StatusServiceUnavailable || !strings.Contains(w.Body.String(), "capability_not_supported") {
		t.Errorf("POST = %d %s", w.Code, w.Body.String())
	}
}
