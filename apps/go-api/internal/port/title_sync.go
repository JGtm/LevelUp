package port

import "levelup/go-api/internal/domain"

// TitleSyncProfiles active, met en pause, purge un titre d'un joueur dans ses profils ou règle sa limite d'historique
// (db_profiles.json) ; implémenté par service.ProfileService.
//
// Les deux opérations propagent les erreurs sentinelles du magasin de profils
// (dbprofiles.ErrEntryNotFound : couple inexistant ; dbprofiles.ErrLastActiveTitle : refus de
// retirer ou de mettre en pause le dernier titre actif du joueur).
type TitleSyncProfiles interface {
	// SetTitleSyncEnabled bascule l'état de synchronisation (actif ou pause) du couple
	// (titleSlug, gamertag).
	SetTitleSyncEnabled(titleSlug, gamertag string, enabled bool) error
	// SetTitleHistoryLimit range la profondeur d'historique que le joueur veut suivre sur ce titre. La
	// limite se valide (domain.ErrInvalidHistoryLimit) ; rien d'autre de la fiche ne change.
	SetTitleHistoryLimit(titleSlug, gamertag string, limit domain.HistoryLimit) error
	// PurgeTitleData retire le couple du profil puis supprime les fichiers du joueur pour ce titre.
	// dataRemoved=false (sans erreur) : le profil est retiré mais les fichiers n'ont pas pu l'être
	// (verrou disque résiduel).
	PurgeTitleData(titleSlug, gamertag string) (dataRemoved bool, err error)
}
