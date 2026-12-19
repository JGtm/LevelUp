// Package persist — weapon_accuracy_persister.go : ecriture INSERT-ONLY de la PRECISION PAR ARME
// lue du film (document de rejeu, `shotStats[].weapons[]`).
//
// Une destination, une transaction :
//
//	shared.match_weapon_accuracy   tirs, touches et part approximative par (joueur, arme), avec le
//	                               verdict de suffisance du joueur (append-only, vue
//	                               match_weapon_accuracy_latest — ADR 0026)
//
// POURQUOI UN PERSISTER DEDIE : meme raison que `FlagGrabsNetPersister` — `SharedPersister.Persist`
// est un no-op sans `batch.Shared.Match` et un skip si le match existe deja ; or une passe de lecture
// d artefact arrive TOUJOURS sur un match deja insere.
//
// ANTI-ART (ADR 0019/0026/0030) : INSERT purs, aucun DELETE, aucun UPDATE, aucun ON CONFLICT.
// « Remplacer » une passe consiste a en ecrire une nouvelle ; la vue ne rend que la derniere.
//
// UNE PASSE VIDE N EST PAS UNE PASSE A ZERO : un document sans bilan par arme (schema anterieur a
// 130, film sans tir lu) n ecrit rien, et la vue continue de servir la passe precedente. La passe vide
// est ignoree et loguee.
//
// PRE-REQUIS : le caller doit tenir le lease RW sur shared_matches_v2.duckdb.

package persist

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"strconv"
	"time"
)

// WeaponAccuracyWeapon : le bilan d UNE arme d un joueur.
type WeaponAccuracyWeapon struct {
	// WeaponID : identifiant filmshell 64 bits (cle de `metadata.weapon_labels.weapon_id`). Ni nul ni
	// sentinelle : les touches sans arme ne se rangent pas ici.
	WeaponID uint64
	// Shots : tirs de l arme ; Hits : touches, au centieme (coefficients compris), jamais plus de
	// touches que ne le permet la regle du document (verifie seulement positif et fini ici).
	Shots int
	Hits  float64
	// ShotsApprox / HitsApprox : la part des tirs et des touches qui vient d une regle ajustee ou d un
	// repli. Zero : le compte de l arme n en depend pas. Chacune est bornee par son compte.
	ShotsApprox int
	HitsApprox  float64
	// Zones : touches de l arme par zone du corps. Nil = zones INCONNUES (les huit colonnes NULL) ; une valeur,
	// zeros compris, est une mesure.
	Zones *WeaponZones
}

// WeaponZonesTolerance : l ecart admis entre la somme des zones et les touches d une ligne (arrondi au centieme
// de chaque terme du bilan du decodeur).
const WeaponZonesTolerance = 0.05

// WeaponZones : les touches d une arme rangees par zone du corps de la cible (gauche et droite sont celles de la
// cible), valeurs brutes du bilan du decodeur, non plafonnees comme `Hits`. Unknown : touches dont le film ne
// donne pas la zone.
type WeaponZones struct {
	Head, Chest, Pelvis, LeftArm, RightArm, LeftLeg, RightLeg, Unknown float64
}

// Sum rend la somme des huit termes.
func (z *WeaponZones) Sum() float64 {
	return z.Head + z.Chest + z.Pelvis + z.LeftArm + z.RightArm + z.LeftLeg + z.RightLeg + z.Unknown
}

func (z *WeaponZones) terms() [8]float64 {
	return [8]float64{z.Head, z.Chest, z.Pelvis, z.LeftArm, z.RightArm, z.LeftLeg, z.RightLeg, z.Unknown}
}

// WeaponAccuracyPlayer : les armes d un joueur humain et le verdict de suffisance de ses donnees.
type WeaponAccuracyPlayer struct {
	// XUID : decimal, obligatoire (les bots n ont pas de ligne).
	XUID string
	// Sufficient : le decodeur juge les donnees du joueur suffisantes. Faux, la ligne est ecrite
	// mais le lecteur ne l affiche pas.
	Sufficient bool
	Weapons    []WeaponAccuracyWeapon
}

// WeaponAccuracyBatch : le resultat d UNE passe de lecture d un artefact, cote precision par arme.
// L unite de production est le MATCH ENTIER.
type WeaponAccuracyBatch struct {
	MatchID string `json:"match_id"`
	// DocSchema : version de schema du document lu. Obligatoire et positive.
	DocSchema int `json:"doc_schema"`
	// ProjectionRev : revision de la projection qui a produit la passe (`weaponprecision.ProjectionRev`), rangee
	// sur chaque ligne ; vide = NULL (passe d un producteur sans revision). Le rattrapage s en sert pour reprendre.
	ProjectionRev string `json:"projection_rev,omitempty"`
	// Players : les humains ayant au moins une arme.
	Players []WeaponAccuracyPlayer `json:"players,omitempty"`
}

// WeaponAccuracyPersister ecrit une passe de precision par arme dans shared_matches_v2.duckdb.
type WeaponAccuracyPersister struct {
	db txBeginner
}

// NewWeaponAccuracyPersister construit un persister. `db` doit tenir le lease RW sur shared.
func NewWeaponAccuracyPersister(db txBeginner) *WeaponAccuracyPersister {
	return &WeaponAccuracyPersister{db: db}
}

// Persist ecrit le sous-batch `batch.Shared.FilmWeaponAccuracy` s il existe. No-op sinon.
func (p *WeaponAccuracyPersister) Persist(ctx context.Context, batch *MatchBatch) error {
	if batch == nil {
		return errors.New("persist: WeaponAccuracyPersister.Persist: batch nil")
	}
	if batch.Shared.FilmWeaponAccuracy == nil {
		return nil
	}
	return p.PersistPass(ctx, *batch.Shared.FilmWeaponAccuracy)
}

const insertWeaponAccuracySQL = `
	INSERT INTO match_weapon_accuracy (
		match_id, decode_pass, written_at, xuid, weapon_id,
		shots, hits, shots_approx, hits_approx, sufficient, doc_schema, projection_rev,
		zone_head, zone_chest, zone_pelvis, zone_left_arm, zone_right_arm, zone_left_leg, zone_right_leg, zone_unknown
	) VALUES (?, ?, ?, ?, CAST(? AS UBIGINT), CAST(? AS INTEGER), ?, CAST(? AS INTEGER), ?, ?, CAST(? AS INTEGER), ?,
		?, ?, ?, ?, ?, ?, ?, ?)`

// PersistPass ecrit UNE passe en 1 transaction, en INSERT purs. Toutes les lignes portent le MEME
// `decode_pass` et le MEME `written_at`, ce qui rend la vue `_latest` capable de retenir une
// generation entiere.
func (p *WeaponAccuracyPersister) PersistPass(ctx context.Context, in WeaponAccuracyBatch) error {
	if err := validateWeaponAccuracyBatch(in); err != nil {
		return err
	}
	if countWeaponAccuracyRows(in) == 0 {
		slog.WarnContext(ctx, "persist: passe weapon_accuracy vide, aucune ligne ecrite", "match_id", in.MatchID)
		return nil
	}
	pass, err := newDecodePassID()
	if err != nil {
		return err
	}
	tx, err := p.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("persist: BeginTx match_weapon_accuracy %s: %w", in.MatchID, err)
	}
	defer func() { _ = tx.Rollback() }() // no-op apres Commit
	if err := insertWeaponAccuracyRows(ctx, tx, in, pass, time.Now().UTC()); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("persist: Commit match_weapon_accuracy %s: %w", in.MatchID, err)
	}
	return nil
}

func insertWeaponAccuracyRows(ctx context.Context, tx *sql.Tx, in WeaponAccuracyBatch, pass string, now time.Time) error {
	stmt, err := tx.PrepareContext(ctx, insertWeaponAccuracySQL)
	if err != nil {
		return fmt.Errorf("persist: prepare match_weapon_accuracy %s: %w", in.MatchID, err)
	}
	defer func() { _ = stmt.Close() }()
	var rev any // NULL sans revision
	if in.ProjectionRev != "" {
		rev = in.ProjectionRev
	}
	for i := range in.Players {
		pl := &in.Players[i]
		for _, w := range pl.Weapons {
			args := append([]any{in.MatchID, pass, now, pl.XUID,
				strconv.FormatUint(w.WeaponID, 10), int64(w.Shots), w.Hits, int64(w.ShotsApprox), w.HitsApprox,
				pl.Sufficient, int64(in.DocSchema), rev}, zoneArgs(w.Zones)...)
			// L identifiant passe en chaine decimale : plus de la moitie du catalogue a son bit de poids
			// fort a 1, un int64 le rendrait negatif et le CAST AS UBIGINT echouerait (cf. `ubigintArg`).
			if _, err := stmt.ExecContext(ctx, args...); err != nil {
				return fmt.Errorf("persist: INSERT match_weapon_accuracy %s/%s/%d: %w", in.MatchID, pl.XUID, w.WeaponID, err)
			}
		}
	}
	return nil
}

// zoneArgs : les huit arguments des colonnes de zone ; huit NULL quand les zones sont inconnues.
func zoneArgs(z *WeaponZones) []any {
	out := make([]any, 8)
	if z == nil {
		return out
	}
	for i, v := range z.terms() {
		out[i] = v
	}
	return out
}

func countWeaponAccuracyRows(in WeaponAccuracyBatch) int {
	n := 0
	for i := range in.Players {
		n += len(in.Players[i].Weapons)
	}
	return n
}

// validateWeaponAccuracyBatch : ce que le persister REFUSE, avant toute transaction.
//
//	(1) un match sans identifiant, ou un schema de document nul ;
//	(2) un XUID vide (la ligne n aurait pas de proprietaire) ou en double dans la passe ;
//	(3) une arme nulle ou sentinelle (0 grenade, 1 melee, 2 vehicule : pas des identifiants
//	    filmshell), ou en double pour un joueur (un SUM la compterait deux fois) ;
//	(4) un compte negatif ou non fini, une arme a zero tir ET zero touche (pas une mesure), ou une
//	    part approximative superieure a son compte ;
//	(5) des zones negatives ou non finies, ou dont la somme depasse les touches de plus de WeaponZonesTolerance.
func validateWeaponAccuracyBatch(in WeaponAccuracyBatch) error {
	if in.MatchID == "" {
		return errors.New("persist: WeaponAccuracyBatch.MatchID vide")
	}
	if in.DocSchema <= 0 {
		return fmt.Errorf("persist: %s: doc_schema = %d — une passe dit de quel schema elle vient", in.MatchID, in.DocSchema)
	}
	vus := make(map[string]bool, len(in.Players))
	for i := range in.Players {
		pl := &in.Players[i]
		if pl.XUID == "" {
			return fmt.Errorf("persist: %s joueur #%d: XUID vide", in.MatchID, i)
		}
		if vus[pl.XUID] {
			return fmt.Errorf("persist: %s: doublon de xuid %q dans la meme passe", in.MatchID, pl.XUID)
		}
		vus[pl.XUID] = true
		if err := validateWeaponAccuracyWeapons(pl); err != nil {
			return fmt.Errorf("persist: %s joueur %q: %w", in.MatchID, pl.XUID, err)
		}
	}
	return nil
}

func validateWeaponAccuracyWeapons(pl *WeaponAccuracyPlayer) error {
	seen := make(map[uint64]bool, len(pl.Weapons))
	for _, w := range pl.Weapons {
		if w.WeaponID <= weaponSentinelMax {
			return fmt.Errorf("WeaponID sentinelle ou nul (%d)", w.WeaponID)
		}
		if seen[w.WeaponID] {
			return fmt.Errorf("doublon de l arme %d", w.WeaponID)
		}
		seen[w.WeaponID] = true
		if err := validateWeaponAccuracyCounts(w); err != nil {
			return err
		}
	}
	return nil
}

// finiteNonNegative : vrai pour un compte fini et positif ou nul (ni NaN, ni infini).
func finiteNonNegative(x float64) bool {
	return x >= 0 && !math.IsNaN(x) && !math.IsInf(x, 0)
}

// validateWeaponAccuracyCounts : la regle (4) de validateWeaponAccuracyBatch, pour une arme.
func validateWeaponAccuracyCounts(w WeaponAccuracyWeapon) error {
	if w.Shots < 0 || w.ShotsApprox < 0 || !finiteNonNegative(w.Hits) || !finiteNonNegative(w.HitsApprox) {
		return fmt.Errorf("compte negatif ou non fini pour l arme %d", w.WeaponID)
	}
	if w.Shots == 0 && w.Hits == 0 {
		return fmt.Errorf("arme %d sans tir ni touche : pas une mesure", w.WeaponID)
	}
	if w.ShotsApprox > w.Shots || w.HitsApprox > w.Hits+1e-9 {
		return fmt.Errorf("part approximative superieure au compte pour l arme %d", w.WeaponID)
	}
	return validateWeaponZones(w)
}

// validateWeaponZones : la regle (5) de validateWeaponAccuracyBatch, pour une arme.
func validateWeaponZones(w WeaponAccuracyWeapon) error {
	if w.Zones == nil {
		return nil
	}
	for _, v := range w.Zones.terms() {
		if !finiteNonNegative(v) {
			return fmt.Errorf("zone negative ou non finie pour l arme %d", w.WeaponID)
		}
	}
	if sum := w.Zones.Sum(); sum > w.Hits+WeaponZonesTolerance {
		return fmt.Errorf("zones incoherentes (somme %.2f) pour l arme %d (%.2f touches)", sum, w.WeaponID, w.Hits)
	}
	return nil
}
