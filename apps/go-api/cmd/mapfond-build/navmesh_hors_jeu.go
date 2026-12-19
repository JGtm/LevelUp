package main

// navmesh_hors_jeu.go — LES ZONES HORS JEU D'UNE CARTE : des faces du maillage de navigation que le
// fond ne doit pas dessiner.
//
// POURQUOI. Un maillage Forge peut porter des faces qu'aucun joueur ne peut atteindre, rattachées au
// terrain joué par un seul sommet partagé : sur Critical Dewpoint, un éventail de polygones qui part du
// coin du canevas (20 ; -21) et couvre un triangle au-delà du mur diagonal. Le maillage ne dit pas qu'il
// est hors jeu, et la composante qui le porte contient aussi du terrain joué : on ne peut donc pas
// l'écarter par composante. Le retirer du maillage, avant tout usage, l'enlève d'un coup du rognage, du
// comblement, du plan des murs et du relief.
//
// LA RÈGLE. Une zone est un polygone monde (x, y) du réglage de la carte (`zonesHorsJeu`). Une face est
// retirée quand le centroïde de son contour tombe dans une zone. C'est un levier MANUEL : la zone se
// trace avec les positions réellement jouées et le catalogue d'objectifs sous les yeux, et la raison du
// réglage dit ce qui la justifie. Aucune face portant des positions jouées ne doit y tomber.

import (
	"log/slog"

	"github.com/JGtm/halo-infinite-files-reader/hinavmesh"
)

// zonesHorsJeuDe rend les polygones hors jeu déclarés pour cette carte, ou nil.
func (e *environnement) zonesHorsJeuDe(cle string) [][][2]float64 {
	c, ok := e.entreeDe(cle)
	if !ok {
		return nil
	}
	return c.ZonesHorsJeu
}

// sansZonesHorsJeu rend le maillage privé des faces des zones hors jeu de la carte. Sans zone déclarée,
// ou sans maillage, il rend `m` tel quel. Journalisé : cette voie SUPPRIME du terrain du dessin.
func (e *environnement) sansZonesHorsJeu(cle string, m *hinavmesh.Maillage) *hinavmesh.Maillage {
	zones := e.zonesHorsJeuDe(cle)
	if m == nil || len(zones) == 0 {
		return m
	}
	filtre, retirees, aire := retireFacesHorsJeu(m, zones)
	slog.Info("mapfond: faces du maillage retirees (zones hors jeu)", "carte", cle,
		"zones", len(zones), "faces", retirees, "aireM2", aire)
	return filtre
}

// retireFacesHorsJeu rend une copie de `m` sans les faces dont le centroïde tombe dans une des zones,
// avec le nombre de faces retirées et leur aire au sol (m2). Les sommets sont gardés tels quels ;
// l'emprise est recalculée sur les faces restantes.
func retireFacesHorsJeu(m *hinavmesh.Maillage, zones [][][2]float64) (*hinavmesh.Maillage, int, float64) {
	out := *m
	out.Faces = make([]hinavmesh.Face, 0, len(m.Faces))
	retirees, aire := 0, 0.0
	for _, f := range m.Faces {
		contour := m.Contour(f)
		if len(contour) == 0 {
			out.Faces = append(out.Faces, f)
			continue
		}
		cx, cy := centroideXY(contour)
		if !dansUneZone(zones, cx, cy) {
			out.Faces = append(out.Faces, f)
			continue
		}
		retirees++
		aire += aireAuSol(contour)
	}
	if retirees == 0 {
		return m, 0, 0
	}
	out.Min, out.Max = empriseDesFaces(&out)
	return &out, retirees, aire
}

// centroideXY rend la moyenne des sommets d'un contour, dans le plan du sol.
func centroideXY(contour []hinavmesh.Point) (x, y float64) {
	for _, p := range contour {
		x += p.X
		y += p.Y
	}
	n := float64(len(contour))
	return x / n, y / n
}

// aireAuSol rend l'aire d'un contour projeté dans le plan du sol (lacet), en m2.
func aireAuSol(contour []hinavmesh.Point) float64 {
	s := 0.0
	for i := range contour {
		j := (i + 1) % len(contour)
		s += contour[i].X*contour[j].Y - contour[j].X*contour[i].Y
	}
	if s < 0 {
		s = -s
	}
	return s / 2
}

// dansUneZone dit si (x, y) tombe dans au moins un des polygones.
func dansUneZone(zones [][][2]float64, x, y float64) bool {
	for _, z := range zones {
		if dansPolygone(z, x, y) {
			return true
		}
	}
	return false
}

// dansPolygone : règle pair-impair, un rayon vers +x.
func dansPolygone(poly [][2]float64, x, y float64) bool {
	dedans := false
	for i, j := 0, len(poly)-1; i < len(poly); j, i = i, i+1 {
		xi, yi, xj, yj := poly[i][0], poly[i][1], poly[j][0], poly[j][1]
		if (yi > y) != (yj > y) && x < (xj-xi)*(y-yi)/(yj-yi)+xi {
			dedans = !dedans
		}
	}
	return dedans
}

// empriseDesFaces rend l'emprise (x, y, z) des sommets que les faces du maillage utilisent.
func empriseDesFaces(m *hinavmesh.Maillage) (lo, hi hinavmesh.Point) {
	premier := true
	for _, f := range m.Faces {
		for _, s := range f.Sommets {
			p := m.Sommets[s]
			if premier {
				lo, hi, premier = p, p, false
				continue
			}
			lo.X, lo.Y, lo.Z = min(lo.X, p.X), min(lo.Y, p.Y), min(lo.Z, p.Z)
			hi.X, hi.Y, hi.Z = max(hi.X, p.X), max(hi.Y, p.Y), max(hi.Z, p.Z)
		}
	}
	return lo, hi
}
