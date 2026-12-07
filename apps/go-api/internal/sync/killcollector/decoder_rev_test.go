package killcollector

import (
	"strings"
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/decfilm"
)

// La revision stockee d'un film decode porte les trois revisions de la facade : un changement de
// grammaire ou de profil peut alterer les faits sans que la revision du journal des morts bouge.
func TestKillSourceDecoderRev_PorteLesTroisRevisions(t *testing.T) {
	for nom, rev := range map[string]string{
		"journal des morts": decfilm.Rev,
		"grammaire":         decfilm.GrammarRev,
		"profil":            decfilm.ProfileRev,
	} {
		if !strings.Contains(KillSourceDecoderRev, rev) {
			t.Errorf("la revision stockee %q ne porte pas la revision de %s (%q)", KillSourceDecoderRev, nom, rev)
		}
	}
}

// La partie « journal des morts » se lit avant le premier separateur : c'est ce que compare le
// backlog automatique du post-sync, qui ne relance rien sur un changement de grammaire ou de profil.
func TestKillSourceDecoderRev_LaTeteEstLaRevisionDuJournal(t *testing.T) {
	if tete, _, _ := strings.Cut(KillSourceDecoderRev, DecoderRevSeparateur); tete != decfilm.Rev {
		t.Errorf("tete = %q, attendu %q", tete, decfilm.Rev)
	}
}
