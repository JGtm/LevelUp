package handlers

// settings_io.go — les types d'entrée et de sortie Huma partagés par les routes des réglages.

import "levelup/go-api/internal/domain"

// settingsBodyInput : corps brut décodé maison (400 invalid_body sur JSON
// malformé ou corps absent — body marqué optionnel pour que le décodage maison
// reproduise le contrat EOF→400 de l'ancien json.NewDecoder).
type settingsBodyInput struct {
	RawBody []byte
}

// settingsJSONOutput : 200 avec un corps JSON quelconque (settings response,
// backup status/run). Reproduit writeJSON(w, 200, ...).
type settingsJSONOutput struct {
	Body any
}

// asyncJobOutput : 202 Accepted avec un AsyncJobStatus (les 3 routes async de
// settings partagent ce contrat ; le 202 est posé par humacore.DefaultStatus au
// montage — source unique du statut, runtime ET document).
type asyncJobOutput struct {
	Body *domain.AsyncJobStatus
}
