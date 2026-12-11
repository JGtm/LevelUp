package diagportages

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
)

// ErrSansOrigine : le document ne publie pas l'origine de son axe de frames (`originMs` absent) ou
// son pas de temps ; ses frames ne se posent pas sur l'horloge du match.
var ErrSansOrigine = errors.New("document sans origine d'horloge (originMs ou frameIntervalMs absent)")

// documentPortages est la part du document de rejeu que la comparaison lit. Les champs sont ceux du
// document publié par le décodeur ; rien d'autre n'est désérialisé.
type documentPortages struct {
	FrameIntervalMS int    `json:"frameIntervalMs"`
	OriginMS        *int64 `json:"originMs"`
	FlagCarries     []struct {
		Spans []struct {
			State string  `json:"state"`
			XUID  *string `json:"xuid"`
			T0    int     `json:"t0"`
			T1    int     `json:"t1"`
		} `json:"spans"`
	} `json:"flagCarries"`
	SkullCarries []periodePortee `json:"skullCarries"`
	BombCarries  []periodePortee `json:"bombCarries"`
	VipCrown     []periodePortee `json:"vipCrown"`
}

type periodePortee struct {
	XUID string `json:"xuid"`
	T0   int    `json:"t0"`
	T1   int    `json:"t1"`
}

// PortagesDuDocument lit, dans le JSON d'un document de rejeu, les intervalles portés par xuid sur
// l'horloge du match : drapeau (état `carried` seul, comme le sync ; `carried_open` est une borne haute
// non retenue), crâne, bombe et couronne VIP.
//
// La frame f se pose à `originMs + f*frameIntervalMs`. `originMs` est l'origine publiée sur l'horloge
// du fil des morts : elle égale celle du sync à une centaine de ms près, ce que le seuil de [Comparer]
// absorbe. Le nombre d'intervalles de xuid illisible est rendu en second.
func PortagesDuDocument(js []byte) (map[uint64][]Intervalle, int, error) {
	var d documentPortages
	if err := json.Unmarshal(js, &d); err != nil {
		return nil, 0, fmt.Errorf("document de rejeu illisible : %w", err)
	}
	if d.OriginMS == nil || d.FrameIntervalMS <= 0 {
		return nil, 0, ErrSansOrigine
	}
	out := map[uint64][]Intervalle{}
	illisibles := 0
	poser := func(xuid string, t0, t1 int) {
		x, err := strconv.ParseUint(xuid, 10, 64)
		if err != nil {
			illisibles++
			return
		}
		pas := int64(d.FrameIntervalMS)
		out[x] = append(out[x], Intervalle{*d.OriginMS + int64(t0)*pas, *d.OriginMS + int64(t1)*pas})
	}
	for _, f := range d.FlagCarries {
		for _, s := range f.Spans {
			if s.State == "carried" && s.XUID != nil {
				poser(*s.XUID, s.T0, s.T1)
			}
		}
	}
	for _, liste := range [][]periodePortee{d.SkullCarries, d.BombCarries, d.VipCrown} {
		for _, p := range liste {
			poser(p.XUID, p.T0, p.T1)
		}
	}
	return out, illisibles, nil
}
