package port

import "testing"

func TestReplay3DAvailability_OpensIn3D(t *testing.T) {
	const full = "0a1b2c3d-1111-2222-3333-444455556666"
	scene := NewReplay3DAvailability([]string{full})
	if !scene.Active() {
		t.Fatal("une scène ouverte est active")
	}
	if !scene.OpensIn3D(full, true) {
		t.Error("match prêt avec rejeu 2D : repère attendu")
	}
	if scene.OpensIn3D(full, false) {
		t.Error("sans rejeu 2D : pas de repère")
	}
	if scene.OpensIn3D("00000000-1111-2222-3333-444455556666", true) {
		t.Error("match absent de la liste des prêts : pas de repère")
	}
	if scene.OpensIn3D("", true) {
		t.Error("identifiant vide : pas de repère")
	}
}

func TestReplay3DAvailability_ZeroValueIsInactive(t *testing.T) {
	var none Replay3DAvailability
	if none.Active() || none.OpensIn3D("0a1b2c3d-1111-2222-3333-444455556666", true) {
		t.Error("le type zéro (hébergé, 3D inactive) ne porte jamais de repère")
	}
}
