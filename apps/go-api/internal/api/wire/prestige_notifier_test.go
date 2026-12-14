package wire

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/i18n"
	"levelup/go-api/internal/notifications"
	duckdb "levelup/go-api/internal/platform/duckdb"
	"levelup/go-api/internal/prestige"
)

type captureEmitter struct{ got []notifications.EmitInput }

func (c *captureEmitter) Emit(_ context.Context, in notifications.EmitInput) error {
	c.got = append(c.got, in)
	return nil
}

func (c *captureEmitter) EmitCoalesced(ctx context.Context, in notifications.EmitInput, _ time.Duration) error {
	return c.Emit(ctx, in)
}

type fixedLister struct{ items []notifications.Notification }

func (f fixedLister) List(_ context.Context, _ notifications.ListFilter) (notifications.ListResult, error) {
	return notifications.ListResult{Items: f.items}, nil
}

func newTestPrestigeNotifier(em notifications.Emitter, recent notificationLister) *prestigeNotifier {
	return &prestigeNotifier{
		emitter: em, recent: recent, tuning: prestige.DefaultTuning(),
		playerSlug: "JGtm", titleSlug: "halo_infinite",
	}
}

// Les trois événements mènent à la page Parcours du joueur, ouverte sur l'événement.
func TestPrestigeNotifier_RouteEtRechercheParGenre(t *testing.T) {
	em := &captureEmitter{}
	n := newTestPrestigeNotifier(em, nil)
	ctx := context.Background()
	n.ObjectiveSucceeded(ctx, prestige.ObjectiveEvent{ChallengeID: "c1", Label: "Tête haute", PP: 40})
	n.ArcCompleted(ctx, prestige.ArcEvent{ArcID: "a1", Title: "Le Consistant", PP: 25})
	n.LevelGained(ctx, prestige.LevelEvent{From: 1, To: 2, TotalPP: 600})

	want := []struct {
		cat    notifications.Category
		search string
	}{
		{notifications.CategoryLevelUpObjectiveSucceeded, "objectif:c1"},
		{notifications.CategoryArcCompleted, "arc:a1"},
		{notifications.CategoryPrestigeLevelGained, "niveau:2"},
	}
	if len(em.got) != len(want) {
		t.Fatalf("%d notifications émises, attendu %d", len(em.got), len(want))
	}
	for i, w := range want {
		in := em.got[i]
		if in.Category != w.cat {
			t.Errorf("[%d] catégorie %q, attendu %q", i, in.Category, w.cat)
		}
		if in.TargetRoute != "/t/halo_infinite/players/JGtm/ascension/parcours" {
			t.Errorf("[%d] route %q", i, in.TargetRoute)
		}
		if in.TargetSearch["evenement"] != w.search {
			t.Errorf("[%d] recherche %v, attendu evenement=%s", i, in.TargetSearch, w.search)
		}
		if in.Params["dedup_key"] != w.search {
			t.Errorf("[%d] dedup_key %v, attendu %s", i, in.Params["dedup_key"], w.search)
		}
		if in.TitleKey != "notif."+string(w.cat)+".title" || in.BodyKey != "notif."+string(w.cat)+".body" {
			t.Errorf("[%d] clés de texte %q / %q, attendu notif.%s.title/body", i, in.TitleKey, in.BodyKey, w.cat)
		}
	}
	// Le nom du niveau est écrit une fois par langue.
	for _, l := range i18n.Locales() {
		if _, ok := em.got[2].Params[i18n.ParamKey(notifications.ParamLevelName, l)]; !ok {
			t.Errorf("nom de niveau absent pour la langue %s", l)
		}
	}
}

// Un événement déjà notifié (même catégorie, même dedup_key) n'est pas réémis.
func TestPrestigeNotifier_Dedoublonnage(t *testing.T) {
	prior, _ := json.Marshal(map[string]any{"dedup_key": "objectif:c1"})
	em := &captureEmitter{}
	n := newTestPrestigeNotifier(em, fixedLister{items: []notifications.Notification{
		{Category: notifications.CategoryLevelUpObjectiveSucceeded, Params: prior},
	}})
	ctx := context.Background()
	n.ObjectiveSucceeded(ctx, prestige.ObjectiveEvent{ChallengeID: "c1"})
	n.ObjectiveSucceeded(ctx, prestige.ObjectiveEvent{ChallengeID: "c2"})
	if len(em.got) != 1 || em.got[0].TargetSearch["evenement"] != "objectif:c2" {
		t.Errorf("émissions = %+v, attendu seulement objectif:c2", em.got)
	}
}

// Le notifieur différé n'émet rien avant flush, puis émet dans l'ordre.
func TestDeferredNotifier_EmetApresFlush(t *testing.T) {
	em := &captureEmitter{}
	d := &deferredNotifier{inner: newTestPrestigeNotifier(em, nil)}
	ctx := context.Background()
	d.ObjectiveSucceeded(ctx, prestige.ObjectiveEvent{ChallengeID: "c1"})
	d.ArcCompleted(ctx, prestige.ArcEvent{ArcID: "a1"})
	if len(em.got) != 0 {
		t.Fatalf("%d émission(s) avant flush", len(em.got))
	}
	d.flush(ctx)
	if len(em.got) != 2 || em.got[0].Category != notifications.CategoryLevelUpObjectiveSucceeded || em.got[1].Category != notifications.CategoryArcCompleted {
		t.Errorf("émissions après flush = %+v", em.got)
	}
	d.flush(ctx)
	if len(em.got) != 2 {
		t.Errorf("un second flush ne réémet pas : %d", len(em.got))
	}
}

// Le niveau gagné par un autre membre crédité part sur le notifieur de CE membre, après flush, et la route
// pointe sa page Parcours.
func TestDeferredNotifier_NiveauDUnAutreMembre(t *testing.T) {
	own, other := &captureEmitter{}, &captureEmitter{}
	d := &deferredNotifier{
		inner: newTestPrestigeNotifier(own, nil),
		forMember: func(userID, xuid string) *prestigeNotifier {
			if userID != "Ami" {
				return nil
			}
			n := newTestPrestigeNotifier(other, nil)
			n.playerSlug = userID
			return n
		},
	}
	ctx := context.Background()
	d.MemberLevelGained(ctx, "Ami", "x1", prestige.LevelEvent{From: 1, To: 2, TotalPP: 600})
	d.MemberLevelGained(ctx, "Inconnu", "x2", prestige.LevelEvent{From: 1, To: 2, TotalPP: 600})
	if len(other.got) != 0 {
		t.Fatalf("%d émission(s) avant flush", len(other.got))
	}
	d.flush(ctx)
	if len(own.got) != 0 || len(other.got) != 1 {
		t.Fatalf("émissions : joueur synchronisé %d, membre %d ; attendu 0 et 1", len(own.got), len(other.got))
	}
	if other.got[0].Category != notifications.CategoryPrestigeLevelGained {
		t.Errorf("catégorie = %v", other.got[0].Category)
	}
}

// Le notifieur d'un autre membre se retrouve par son xuid dans l'annuaire des profils : l'identifiant de
// compte de l'escouade (ici « compte-bob ») n'est pas le slug du joueur (« Bob_slug »). Un xuid vide ou
// inconnu n'annonce rien et ne construit aucun émetteur.
func TestPrestigeBundle_MemberNotifierResoutParXuid(t *testing.T) {
	var asked []string
	b := &PrestigeBundle{
		tuning:  prestige.DefaultTuning(),
		resolve: func(context.Context, string) (*duckdb.PlayerDB, error) { return nil, errors.New("sans base") },
		notifyFactory: func(_ context.Context, slug string) (notifications.Emitter, error) {
			asked = append(asked, slug)
			return &captureEmitter{}, nil
		},
		players: func() ([]domain.PlayerSummary, error) {
			return []domain.PlayerSummary{{PlayerSlug: "Alice_slug", XUID: "xa"}, {PlayerSlug: "Bob_slug", XUID: "xb"}}, nil
		},
	}
	ctx := context.Background()
	n := b.memberNotifier(ctx, "halo_infinite", "compte-bob", "xb")
	if n == nil || n.playerSlug != "Bob_slug" || len(asked) != 1 || asked[0] != "Bob_slug" {
		t.Fatalf("notifieur = %+v, émetteurs demandés = %v ; attendu Bob_slug", n, asked)
	}
	for _, xuid := range []string{"", "x-inconnu"} {
		if got := b.memberNotifier(ctx, "halo_infinite", "compte-bob", xuid); got != nil {
			t.Errorf("xuid %q : notifieur %+v, attendu aucun", xuid, got)
		}
	}
	if len(asked) != 1 {
		t.Errorf("émetteurs demandés = %v, aucun pour un membre introuvable", asked)
	}
}
