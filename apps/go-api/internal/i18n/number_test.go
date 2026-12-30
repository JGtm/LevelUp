package i18n

import "testing"

func TestFormatDecimal_SeparateurDeLaLangue(t *testing.T) {
	if got := FormatDecimal(Locale("fr"), 465.73, 2); got != "465,73" {
		t.Errorf("fr: %q", got)
	}
	if got := FormatDecimal(Locale("en"), 465.73, 2); got != "465.73" {
		t.Errorf("en: %q", got)
	}
	if got := FormatDecimal(Locale("en"), 4, 2); got != "4" {
		t.Errorf("zéros de fin omis: %q", got)
	}
	if got := FormatDecimal(Locale("fr"), 73.64, 1); got != "73,6" {
		t.Errorf("arrondi: %q", got)
	}
}

func TestFormatFixed_DecimalesFixesDansLaLangue(t *testing.T) {
	cas := []struct {
		langue   Locale
		valeur   float64
		decimals int
		attendu  string
	}{
		{"fr", 1.5, 2, "1,50"},
		{"en", 1.5, 2, "1.50"},
		{"fr", -0.666, 2, "-0,67"},
		{"fr", 11, 2, "11,00"},
	}
	for _, c := range cas {
		if got := FormatFixed(c.langue, c.valeur, c.decimals); got != c.attendu {
			t.Errorf("%s %v: %q, attendu %q", c.langue, c.valeur, got, c.attendu)
		}
	}
}
