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
