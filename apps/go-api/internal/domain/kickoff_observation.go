package domain

// KickoffObservation est ce qu'un lot d'insertion de match porte du coup d'envoi résolu pour le COMPTER
// quand le registre du match est réellement inséré : la source retenue et le diagnostic de l'estimation, qui
// ne sont pas rangés ailleurs. Il voyage avec le lot (journal d'écriture compris), pour qu'un lot rejoué après
// un arrêt compte comme les autres.
type KickoffObservation struct {
	// Source : `film`, `api`, ou vide (coup d'envoi inconnu).
	Source string `json:"source,omitempty"`
	// Estimate : l'issue de l'estimation quand elle a été jouée ; vide quand le rejeu a décidé.
	Estimate string `json:"estimate,omitempty"`
	// FilmOutOfBounds : le rejeu publiait un coup d'envoi hors de la fenêtre du match, refusé.
	FilmOutOfBounds bool `json:"film_out_of_bounds,omitempty"`
}
