package domain

import "testing"

func TestMapThumbURLFunc_Ptr(t *testing.T) {
	fn := MapThumbURLFunc(func(id string) string { return "/t/" + id })
	if got := fn.Ptr("m1"); got == nil || *got != "/t/m1" {
		t.Errorf("Ptr(m1) = %v, want /t/m1", got)
	}
	if got := fn.Ptr(""); got != nil {
		t.Errorf("Ptr(\"\") = %v, want nil", *got)
	}
	var nilFn MapThumbURLFunc
	if got := nilFn.Ptr("m1"); got != nil {
		t.Errorf("fonction nil : Ptr = %v, want nil", *got)
	}
	empty := MapThumbURLFunc(func(string) string { return "" })
	if got := empty.Ptr("m1"); got != nil {
		t.Errorf("URL vide : Ptr = %v, want nil", *got)
	}
}
