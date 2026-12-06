package main

import (
	"compress/gzip"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"levelup/go-api/internal/i18n"
)

// replayDoc est le sous-ensemble du document de rejeu lu par l'outil.
type replayDoc struct {
	MatchID  string `json:"matchId"`
	Coverage struct {
		Decoder struct {
			Build string `json:"build"`
		} `json:"decoder"`
	} `json:"coverage"`
	Tracks []struct {
		Slot int    `json:"slot"`
		Xuid string `json:"xuid"`
	} `json:"tracks"`
	Shots []struct {
		T    int    `json:"t"`
		Slot int    `json:"slot"`
		W    string `json:"w"`
	} `json:"shots"`
	Hits []struct {
		Shooter string `json:"shooter"`
		Effect  string `json:"effect"`
		W       string `json:"w"`
	} `json:"hits"`
	ShotStats []struct {
		Xuid       string  `json:"xuid"`
		Shots      int     `json:"shots"`
		ShotEvents int     `json:"shotEvents"`
		Messages   int     `json:"messages"`
		Hits       int     `json:"hits"`
		Coverage   float64 `json:"coverage"`
		Duplicates float64 `json:"duplicates"`
		Sufficient bool    `json:"sufficient"`
		Bot        bool    `json:"bot"`
		Weapons    []struct {
			W           string  `json:"w"`
			Shots       int     `json:"shots"`
			Hits        float64 `json:"hits"`
			ShotsApprox int     `json:"shotsApprox"`
			HitsApprox  float64 `json:"hitsApprox"`
		} `json:"weapons"`
	} `json:"shotStats"`
	RoundClock   []clockPoint              `json:"roundClock"`
	WeaponLabels map[string]map[string]any `json:"weaponLabels"`
}

// playerRec agrège un joueur d'un match.
type playerRec struct {
	matchID, xuid, build string
	shots, shotEvents    int
	messages, hits       int
	coverage, duplicates float64
	sufficient           bool
	bot                  bool
	// Bilan par arme du film : tirs et touches (coefficients compris) = sommes de weapons[], dont la part
	// approximative. hasWeapons dit que le document porte le bilan (sinon shots/hits entiers font foi).
	filmShots, shotsApprox int
	filmHits, hitsApprox   float64
	hasWeapons             bool
	totalShots             int            // longueur de shots[] du joueur
	weaponShots            map[string]int // tirs écrits par arme
	weaponHits             map[string]int // touches par arme (champ w)
	effectHits             map[string]int // touches par effet
	shotTimes              []int
	afterEnd               int
	roundEndKnown          bool
}

// parc regroupe ce que la lecture des documents produit.
type parc struct {
	players    []*playerRec
	votes      map[string]map[string]int // effet -> arme -> touches
	labels     map[string]string         // arme tronquée -> libellé fr
	buildOf    map[string]string         // match -> version
	docEffects map[string]map[string]int // match -> effet -> touches (sans w ou avec)
}

func loadParc(dir string) (*parc, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.json.gz"))
	if err != nil {
		return nil, err
	}
	sort.Strings(files)
	p := &parc{votes: map[string]map[string]int{}, labels: map[string]string{},
		buildOf: map[string]string{}, docEffects: map[string]map[string]int{}}
	for _, f := range files {
		doc, err := readDoc(f)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", f, err)
		}
		p.addDoc(doc)
	}
	return p, nil
}

func readDoc(path string) (*replayDoc, error) {
	fh, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer fh.Close()
	zr, err := gzip.NewReader(fh)
	if err != nil {
		return nil, err
	}
	defer zr.Close()
	var d replayDoc
	if err := json.NewDecoder(zr).Decode(&d); err != nil {
		return nil, err
	}
	return &d, nil
}

func (p *parc) addDoc(d *replayDoc) {
	p.buildOf[d.MatchID] = d.Coverage.Decoder.Build
	for k, v := range d.WeaponLabels {
		if fr, ok := v[string(i18n.Default)].(string); ok {
			if _, seen := p.labels[weaponKey(k)]; !seen {
				p.labels[weaponKey(k)] = fr
			}
		}
	}
	slotXuid := map[int]string{}
	for _, t := range d.Tracks {
		slotXuid[t.Slot] = t.Xuid
	}
	recs := map[string]*playerRec{}
	for _, s := range d.ShotStats {
		r := &playerRec{matchID: d.MatchID, xuid: s.Xuid, build: d.Coverage.Decoder.Build,
			shots: s.Shots, shotEvents: s.ShotEvents, messages: s.Messages, hits: s.Hits,
			coverage: s.Coverage, duplicates: s.Duplicates, sufficient: s.Sufficient,
			weaponShots: map[string]int{}, weaponHits: map[string]int{}, effectHits: map[string]int{}}
		r.bot = s.Bot
		// Source des totaux : la somme de weapons[] (le décodeur publie shots = somme des tirs des
		// armes, hits = cette somme arrondie ; la somme brute garde les centièmes des coefficients).
		r.filmShots, r.filmHits = s.Shots, float64(s.Hits)
		if len(s.Weapons) > 0 {
			r.hasWeapons = true
			r.filmShots, r.filmHits = 0, 0
			for _, w := range s.Weapons {
				r.filmShots += w.Shots
				r.filmHits += w.Hits
				r.shotsApprox += w.ShotsApprox
				r.hitsApprox += w.HitsApprox
			}
		}
		recs[s.Xuid] = r
		p.players = append(p.players, r)
	}
	for _, s := range d.Shots {
		if r := recs[slotXuid[s.Slot]]; r != nil {
			r.totalShots++
			r.weaponShots[weaponKey(s.W)]++
			r.shotTimes = append(r.shotTimes, s.T)
		}
	}
	eff := map[string]int{}
	for _, h := range d.Hits {
		w := weaponKey(h.W)
		if w != "" && h.Effect != "" {
			if p.votes[h.Effect] == nil {
				p.votes[h.Effect] = map[string]int{}
			}
			p.votes[h.Effect][w]++
		}
		eff[h.Effect+"|"+w]++
		if r := recs[h.Shooter]; r != nil {
			r.weaponHits[w]++
			r.effectHits[h.Effect]++
		}
	}
	p.docEffects[d.MatchID] = eff
	end, ok := roundEnd(d.RoundClock)
	for _, r := range recs {
		r.roundEndKnown = ok
		if ok {
			r.afterEnd = countAfter(r.shotTimes, end)
		}
		r.shotTimes = nil
	}
}

// splitEffectKey sépare la clé "effet|arme" de docEffects.
func splitEffectKey(k string) (effect, weapon string) {
	i := strings.LastIndex(k, "|")
	return k[:i], k[i+1:]
}
