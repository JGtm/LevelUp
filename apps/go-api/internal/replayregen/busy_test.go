package replayregen

import "testing"

// Busy dit si la file travaille, pour que les clips des temps forts passent après elle : un lot actif ou une demande
// explicite en vol comptent ; un lot mis en pause par l'utilisateur ne retient personne.
func TestBusy(t *testing.T) {
	s := New()
	if s.Busy() {
		t.Fatal("une file au repos n'est pas occupée")
	}
	s.running = true
	if !s.Busy() {
		t.Error("un lot actif est occupé")
	}
	s.userPaused = true
	if s.Busy() {
		t.Error("un lot en pause ne retient pas les clips")
	}
	s.running, s.userPaused = false, false
	s.demands = append(s.demands, &demandEntry{})
	if !s.Busy() {
		t.Error("une demande de génération en vol est occupée")
	}
	s.demands = nil
	if s.Busy() {
		t.Error("demande terminée : plus occupée")
	}
}
