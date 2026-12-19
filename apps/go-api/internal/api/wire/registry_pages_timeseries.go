package wire

// registry_pages_timeseries.go — LE CABLAGE DE L'ONGLET « USAGES » DES SERIES TEMPORELLES (Emprise
// solo), appele par la factory
// `Timeseries` (registry_pages.go, qui depasse deja le seuil de taille du depot). Le resume d'usage,
// lui, reste cable par la factory sous film.usage_summary : il sert aussi d'autres blocs.

import (
	"levelup/go-api/internal/games"
	"levelup/go-api/internal/platform/duckdb"
	"levelup/go-api/internal/service"
)

// cablerUsagesTimeseries pose les dependances propres a l'Emprise solo.
func (r *ServiceRegistry) cablerUsagesTimeseries(svc *service.TimeseriesService, pdb *duckdb.PlayerDB) *service.TimeseriesService {
	// La feuille de match (frags aux armes speciales) est ecrite par tous les titres : cablage
	// INCONDITIONNEL, comme l'Escouade. Jamais slug==.
	svc = svc.WithEmprise(duckdb.NewSquadEmpriseRepo(pdb, r.killSourceClassifierFor(pdb))).
		// Emblème de la fiche « Ma part à l'objectif » : le MEME chargeur que les fiches de
		// medailles de l'Escouade ; degradation silencieuse (initiale) par contrat du chargeur.
		WithEmblemLoader(duckdb.NewSquadV2LoaderAdapter(r.resolveByGT)).
		// « Mes vies : près d'un coéquipier ou seul » : la portée COURANTE du radar de chaque
		// match, MÊME table que l'onglet Tactique et l'Escouade (radarRangeFor).
		WithRadarRange(r.radarRangeFor(pdb))
	// Les vies du joueur : MÊME porte que les vies et le contexte des morts au sync,
	// film.kill_positions (absente pour Halo 5 -> carte absente). Jamais slug==.
	if r.capabilitiesForPDB(pdb).Has(games.CapFilmKillPositions) {
		svc = svc.WithLivesNearTeammate(duckdb.NewSoloLivesRepo(pdb))
	}
	// Ressource vehicules : la capability fine film.vehicle_usage, comme l'Escouade (absente pour
	// Halo 5 -> ressource absente). Jamais slug==.
	if r.capabilitiesForPDB(pdb).Has(games.CapFilmVehicleUsage) {
		svc = svc.WithVehicleUsage(duckdb.NewSquadVehicleRepo(pdb, r.killSourceClassifierFor(pdb)))
	}
	// Mainmise (part du temps en tete du score, par match, par mois et par carte) : la capability fine
	// film.lead_share (absente pour Halo 5 -> mesure absente). Jamais slug==.
	if r.capabilitiesForPDB(pdb).Has(games.CapFilmLeadShare) {
		svc = svc.WithLeadShare(duckdb.NewLeadShareRepo(pdb))
	}
	// Roles MVP et LVP dans le temps, par periode : la capability fine film.role_timeline. Jamais slug==.
	if r.capabilitiesForPDB(pdb).Has(games.CapFilmRoleTimeline) {
		svc = svc.WithRoleTimeline(duckdb.NewRoleTimelineRepo(pdb))
	}
	return svc
}
