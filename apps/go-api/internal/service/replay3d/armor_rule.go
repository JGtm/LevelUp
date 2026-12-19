package replay3d

// armor_rule.go — qui porte sa vraie armure dans le rejeu 3D : les profils déclarés, leurs amis (la liste d'amis de
// LevelUp) et les membres d'escouade. Les autres reçoivent une armure basique, plus rapide à ouvrir. Les profils et
// les escouades se lisent à chaque demande ; le cercle d'amis se tient en mémoire et se reconstruit quand l'empreinte
// des fichiers change, ou, tant qu'un ami reste sans alias local, au plus une fois par [DelaiRepriseAmis].

import (
	"context"
	"log/slog"
	"strings"
	"sync"
	"time"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/domain/title"
)

// DelaiRepriseAmis est le délai minimal entre deux reconstructions du cercle d'amis que ne justifie aucun changement
// de fichier : après un échec de lecture, ou tant qu'un ami n'a pas d'alias local (il peut être croisé entre-temps).
const DelaiRepriseAmis = time.Minute

// ArmorSources est ce que [NewArmorRule] reçoit du câblage.
type ArmorSources struct {
	// Declared dit si un xuid est un profil déclaré.
	Declared func(xuid string) (bool, error)
	// Players rend les profils déclarés, tous titres confondus.
	Players func() ([]domain.PlayerSummary, error)
	// Friends rend les gamertags amis d'un xuid propriétaire.
	Friends func(ownerXUID string) ([]string, error)
	// Groups rend les groupes d'escouade ; nil : aucun groupe.
	Groups func() ([]domain.Group, error)
	// Resolve convertit des gamertags en xuid par une lecture locale du titre, indexée par gamertag en
	// minuscules ; un gamertag inconnu en est absent. Aucun appel réseau.
	Resolve func(ctx context.Context, titleSlug string, gamertags []string) (map[string]string, error)
	// Fingerprint rend l'empreinte (date et taille) des fichiers dont dépend le cercle d'amis : elle change quand
	// un de ces fichiers change.
	Fingerprint func() string
	// Now rend l'heure ; vide : l'heure du système.
	Now func() time.Time
}

// ArmorRule décide qui porte sa vraie armure.
type ArmorRule struct {
	src ArmorSources

	mu         sync.Mutex
	built      bool
	print      string
	builtAt    time.Time
	retryAfter bool // la dernière reconstruction a échoué ou laissé un ami sans alias
	friends    map[string]bool
}

// NewArmorRule assemble la règle sur ses sources.
func NewArmorRule(src ArmorSources) *ArmorRule {
	if src.Now == nil {
		src.Now = time.Now
	}
	return &ArmorRule{src: src}
}

// Dresses dit si xuid porte sa vraie armure : profil déclaré, ami d'un profil déclaré, ou membre d'un groupe. Un xuid
// vide n'est jamais habillé. Une lecture en échec est journalisée et ne donne pas l'armure : le joueur reçoit une
// basique, jamais un refus d'ouvrir le match.
func (r *ArmorRule) Dresses(xuid string) bool {
	if xuid == "" {
		return false
	}
	ok, err := r.src.Declared(xuid)
	if err != nil {
		slog.WarnContext(context.Background(), "rejeu 3D: profils illisibles, armure basique", "err", err)
	} else if ok {
		return true
	}
	return r.isFriend(xuid) || r.inSquad(xuid)
}

func (r *ArmorRule) inSquad(xuid string) bool {
	if r.src.Groups == nil {
		return false
	}
	list, err := r.src.Groups()
	if err != nil {
		slog.WarnContext(context.Background(), "rejeu 3D: escouades illisibles, armure basique", "err", err)
		return false
	}
	for i := range list {
		if list[i].HasMember(xuid) {
			return true
		}
	}
	return false
}

func (r *ArmorRule) isFriend(xuid string) bool {
	if r.src.Friends == nil || r.src.Resolve == nil || r.src.Players == nil {
		return false
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	print := ""
	if r.src.Fingerprint != nil {
		print = r.src.Fingerprint()
	}
	now := r.src.Now()
	changed := !r.built || print != r.print
	retry := r.retryAfter && now.Sub(r.builtAt) >= DelaiRepriseAmis
	if changed || retry {
		r.built, r.print, r.builtAt = true, print, now
		r.friends, r.retryAfter = r.rebuild()
	}
	return r.friends[xuid]
}

// rebuild relit les profils, leurs listes d'amis, puis convertit les gamertags en xuid, titre par titre. Chaque échec
// est journalisé une fois ici. Rend le cercle et si une reprise est utile : un échec, ou un gamertag sans alias.
func (r *ArmorRule) rebuild() (map[string]bool, bool) {
	ctx := context.Background()
	byTitle, retry := r.namesByTitle(ctx)
	set := map[string]bool{}
	for slug, names := range byTitle {
		gts := make([]string, 0, len(names))
		for n := range names {
			gts = append(gts, n)
		}
		xuids, err := r.src.Resolve(ctx, slug, gts)
		if err != nil {
			slog.WarnContext(ctx, "rejeu 3D: alias des amis illisibles, amis non habillés", "title_slug", slug, "err", err)
			retry = true
			continue
		}
		for _, x := range xuids {
			set[x] = true
		}
		for _, n := range gts {
			if xuids[n] == "" {
				retry = true
			}
		}
	}
	return set, retry
}

// namesByTitle rend les gamertags amis (minuscules) des profils déclarés, regroupés par titre du profil, et si une
// lecture a échoué.
func (r *ArmorRule) namesByTitle(ctx context.Context) (map[string]map[string]bool, bool) {
	players, err := r.src.Players()
	if err != nil {
		slog.WarnContext(ctx, "rejeu 3D: profils illisibles, aucun ami habillé", "err", err)
		return nil, true
	}
	failed := false
	byTitle := map[string]map[string]bool{}
	for _, p := range players {
		if p.XUID == "" {
			continue
		}
		slug := p.TitleSlug
		if slug == "" {
			slug = title.DefaultSlug
		}
		gts, err := r.src.Friends(p.XUID)
		if err != nil {
			slog.WarnContext(ctx, "rejeu 3D: liste d'amis illisible, amis non habillés", "title_slug", slug, "err", err)
			failed = true
			continue
		}
		if byTitle[slug] == nil {
			byTitle[slug] = map[string]bool{}
		}
		for _, g := range gts {
			if k := strings.ToLower(strings.TrimSpace(g)); k != "" {
				byTitle[slug][k] = true
			}
		}
	}
	return byTitle, failed
}
