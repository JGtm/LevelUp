package wire

// replay3d_armures.go — qui porte sa vraie armure dans le rejeu 3D : les profils déclarés dans db_profiles.json, leurs
// amis (la liste d'amis de LevelUp) et les membres d'escouade (groups.json). Les autres reçoivent une armure
// basique, plus rapide à ouvrir. Les profils et les escouades se relisent à chaque demande de la scène ; le
// cercle d'amis se reconstruit quand db_profiles.json ou player_friends.json change : un ami ajouté est habillé à
// la prochaine ouverture d'un match, sans redémarrage.

import (
	"context"
	"log/slog"
	"os"
	"strings"
	"sync"
	"time"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/domain/title"
	"levelup/go-api/internal/platform/duckdb"
	"levelup/go-api/internal/platform/friendstore"
	"levelup/go-api/internal/platform/groupstore"
)

// habilleVraiment rend la décision de la scène pour un xuid : vrai s'il est un profil déclaré (`declared`), un ami d'un
// profil déclaré (`amis`, nil : aucun) ou membre d'un groupe (`groups`, nil : aucun groupe). Un xuid vide n'est jamais
// habillé. Une lecture en échec est journalisée et ne donne pas l'armure : le joueur reçoit une basique, jamais un
// refus d'ouvrir le match.
func habilleVraiment(declared func(xuid string) (bool, error), groups func() ([]domain.Group, error), amis func(xuid string) bool) func(string) bool {
	return func(xuid string) bool {
		if xuid == "" {
			return false
		}
		ok, err := declared(xuid)
		if err != nil {
			slog.WarnContext(context.Background(), "rejeu 3D: profils illisibles, armure basique", "err", err)
		} else if ok {
			return true
		}
		if amis != nil && amis(xuid) {
			return true
		}
		return membreDEscouade(groups, xuid)
	}
}

// membreDEscouade dit si xuid est membre d'un groupe lu par `groups` (nil : aucun groupe) ; une lecture en échec est
// journalisée et rend faux.
func membreDEscouade(groups func() ([]domain.Group, error), xuid string) bool {
	if groups == nil {
		return false
	}
	list, err := groups()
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

// groupsOf rend la lecture des groupes du magasin, nil sans magasin.
func groupsOf(g *groupstore.GroupStore) func() ([]domain.Group, error) {
	if g == nil {
		return nil
	}
	return g.List
}

// delaiRepriseAmis est le délai après lequel un cercle d'amis dont la reconstruction a échoué est reconstruit de
// nouveau sans que les fichiers aient changé (une base occupée se libère).
const delaiRepriseAmis = time.Minute

// cercleAmis est l'ensemble des xuid amis d'un profil déclaré, tenu en mémoire. Les amis sont des gamertags rangés par
// xuid propriétaire ; ils se convertissent en xuid par les alias locaux déjà connus du titre du profil (aucun appel
// réseau). L'ensemble se reconstruit quand la date ou la taille d'un des `files` change.
type cercleAmis struct {
	files   []string
	players func() ([]domain.PlayerSummary, error)
	friends func(ownerXUID string) ([]string, error)
	resolve func(ctx context.Context, titleSlug string, gamertags []string) (map[string]string, error)
	now     func() time.Time

	mu     sync.Mutex
	stamps []fileStamp
	built  bool
	failed time.Time // dernière reconstruction en échec, zéro si elle a réussi
	set    map[string]bool
}

type fileStamp struct {
	mod  time.Time
	size int64
}

// newCercleAmis assemble le cercle sur les fichiers db_profiles.json et player_friends.json.
func newCercleAmis(
	profilesPath, friendsPath string,
	players func() ([]domain.PlayerSummary, error),
	friends *friendstore.FriendStore,
	resolve func(ctx context.Context, titleSlug string, gamertags []string) (map[string]string, error),
) *cercleAmis {
	c := &cercleAmis{files: []string{profilesPath, friendsPath}, players: players, resolve: resolve, now: time.Now}
	if friends != nil {
		c.friends = friends.Get
	}
	return c
}

// estAmi dit si xuid est l'ami d'un profil déclaré.
func (c *cercleAmis) estAmi(xuid string) bool {
	if c == nil || c.friends == nil || c.resolve == nil {
		return false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	stamps := c.currentStamps()
	changed := !c.built || !sameStamps(stamps, c.stamps)
	retry := !c.failed.IsZero() && c.now().Sub(c.failed) >= delaiRepriseAmis
	if changed || retry {
		c.stamps, c.built = stamps, true
		c.set = c.rebuild()
	}
	return c.set[xuid]
}

func (c *cercleAmis) currentStamps() []fileStamp {
	out := make([]fileStamp, len(c.files))
	for i, f := range c.files {
		if info, err := os.Stat(f); err == nil {
			out[i] = fileStamp{mod: info.ModTime(), size: info.Size()}
		}
	}
	return out
}

func sameStamps(a, b []fileStamp) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if !a[i].mod.Equal(b[i].mod) || a[i].size != b[i].size {
			return false
		}
	}
	return true
}

// rebuild relit les profils, leurs listes d'amis, puis convertit les gamertags en xuid, titre par titre. Chaque échec
// est journalisé une fois ici ; le cercle garde alors ce qui a pu être lu et c.failed porte l'instant de l'échec.
func (c *cercleAmis) rebuild() map[string]bool {
	ctx := context.Background()
	c.failed = time.Time{}
	byTitle := c.namesByTitle(ctx)
	set := map[string]bool{}
	for slug, names := range byTitle {
		gts := make([]string, 0, len(names))
		for n := range names {
			gts = append(gts, n)
		}
		xuids, err := c.resolve(ctx, slug, gts)
		if err != nil {
			slog.WarnContext(ctx, "rejeu 3D: alias des amis illisibles, amis non habillés", "title_slug", slug, "err", err)
			c.failed = c.now()
			continue
		}
		for _, x := range xuids {
			set[x] = true
		}
	}
	return set
}

// namesByTitle rend les gamertags amis (minuscules) des profils déclarés, regroupés par titre du profil.
func (c *cercleAmis) namesByTitle(ctx context.Context) map[string]map[string]bool {
	players, err := c.players()
	if err != nil {
		slog.WarnContext(ctx, "rejeu 3D: profils illisibles, aucun ami habillé", "err", err)
		c.failed = c.now()
		return nil
	}
	byTitle := map[string]map[string]bool{}
	for _, p := range players {
		if p.XUID == "" {
			continue
		}
		slug := p.TitleSlug
		if slug == "" {
			slug = title.DefaultSlug
		}
		gts, err := c.friends(p.XUID)
		if err != nil {
			slog.WarnContext(ctx, "rejeu 3D: liste d'amis illisible, amis non habillés", "title_slug", slug, "err", err)
			c.failed = c.now()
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
	return byTitle
}

// XUIDsByGamertags rend les xuid connus localement (alias de la base partagée du titre) des gamertags donnés, indexés
// par le gamertag en minuscules. Aucun appel réseau : un gamertag jamais croisé est absent du résultat.
func (r *ServiceRegistry) XUIDsByGamertags(ctx context.Context, titleSlug string, gamertags []string) (map[string]string, error) {
	h, err := r.dataQualityHandles(ctx, titleSlug)
	if err != nil {
		return nil, err
	}
	defer h.Close()
	return duckdb.NewXuidAliasRepo(h.Shared).XUIDsByGamertags(ctx, gamertags)
}
