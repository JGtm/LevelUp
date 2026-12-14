package coachadvisor

import "testing"

// Une distance du film se sert en unités du jeu ; le texte du coach l'écrit en mètres.
func TestFormatMeasureValue_UnitesDuJeuEnMetres(t *testing.T) {
	if got := formatMeasureValue("game_units", 10, "en"); got != "30 m" {
		t.Errorf("10 unités du jeu = %q, attendu 30 m", got)
	}
	if got := formatMeasureValue("meters", 10, "en"); got != "10 m" {
		t.Errorf("10 mètres = %q, attendu 10 m", got)
	}
}

// Un rapport (2,5 utilisations par équipement pris) ne s'écrit jamais en pourcentage.
func TestFormatMeasureValue_RapportSansPourcentage(t *testing.T) {
	if got := formatMeasureValue("ratio", 2.5, "en"); got != "2.5 per equipment taken" {
		t.Errorf("rapport 2,5 = %q", got)
	}
	if got := formatMeasureValue("ratio", 2.5, "fr"); got != "2,5 par équipement pris" {
		t.Errorf("rapport 2,5 fr = %q", got)
	}
}
