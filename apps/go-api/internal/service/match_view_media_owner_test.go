package service

import (
	"testing"

	"levelup/go-api/internal/domain"
)

// L'onglet Médias porte le propriétaire de chaque média (le front n'offre la réassociation
// que sur les siens) ; un propriétaire inconnu reste absent.
func TestBuildMediaTab_CarriesTheOwner(t *testing.T) {
	tab := buildMediaTab([]domain.MediaAssocRaw{
		{FileID: "a", OwnerSlug: "Moi"},
		{FileID: "b"},
	})
	if got := tab.MediaItems[0].OwnerGamertag; got == nil || *got != "Moi" {
		t.Fatalf("propriétaire = %v, attendu Moi", got)
	}
	if got := tab.MediaItems[1].OwnerGamertag; got != nil {
		t.Fatalf("propriétaire inconnu = %q, attendu absent", *got)
	}
}

// L'onglet Médias porte l'origine d'un clip généré depuis le rejeu 3D (le web y pose la pellicule) ; un
// fichier déposé reste sans origine.
func TestBuildMediaTab_CarriesTheOrigin(t *testing.T) {
	origin := domain.MediaOriginReplay3DClip
	tab := buildMediaTab([]domain.MediaAssocRaw{
		{FileID: "a", Origin: &origin},
		{FileID: "b"},
	})
	if got := tab.MediaItems[0].Origin; got == nil || *got != domain.MediaOriginReplay3DClip {
		t.Fatalf("origine = %v, attendu %q", got, domain.MediaOriginReplay3DClip)
	}
	if got := tab.MediaItems[1].Origin; got != nil {
		t.Fatalf("origine d'un fichier déposé = %q, attendu absente", *got)
	}
}
