package service

// replay_ability_labels.go — le NOM de chaque capacité d'armure du document, relu à la requête.
//
// Le document cuit porte le libellé des capacités (`AbilityLabels`) tel que le manifeste du titre
// le donnait au moment de la génération. Un nom corrigé dans le manifeste (casse, accents) doit se
// voir sur tous les rejeux, pas seulement sur ceux générés après la correction : le service
// remplace donc le texte de chaque entrée par celui du catalogue courant, joint par la FAMILLE
// (`Label.Family`), l'identité stable d'une capacité. Le rang n'est pas une identité (le propulseur
// vaut 5 dans une palette et 21 dans l'autre), il ne sert jamais de clé ici.
//
// Seul le texte change : vignette, teinte et famille restent celles du document. Une entrée sans
// famille, ou dont la famille n'est nommée par aucune palette, garde son texte cuit.

import (
	"context"

	"github.com/JGtm/halo-infinite-film-decoder/replay"
)

// resolveAbilityLabels relit le texte des capacités du document dans le catalogue du titre.
// Best-effort : sans catalogue, le document garde ses libellés cuits (le journal le dit dans
// `labelCatalogue`).
func (s *replayService) resolveAbilityLabels(ctx context.Context, doc *replay.ReplayDocument) {
	if doc == nil || len(doc.AbilityLabels) == 0 {
		return
	}
	cat, ok := s.labelCatalogue(ctx, "rejeu 2D : manifeste du titre illisible — noms des capacites"+
		" laisses tels que generes")
	if !ok {
		return
	}
	retexteCapacites(doc.AbilityLabels, cat.Abilities)
}

// retexteCapacites remplace le texte de chaque libellé dont la famille est nommée par une palette.
// Les palettes d'un titre nomment une famille du même texte : la première rencontrée fait foi.
func retexteCapacites(labels map[string]replay.Label, palettes []replay.AbilityPalette) {
	parFamille := map[string]replay.Text{}
	for _, p := range palettes {
		for rank, family := range p.Families {
			lbl, ok := p.Ranks[rank]
			if family == "" || !ok || len(lbl.Text) == 0 {
				continue
			}
			if _, deja := parFamille[family]; !deja {
				parFamille[family] = lbl.Text
			}
		}
	}
	for key, lbl := range labels {
		text, ok := parFamille[lbl.Family]
		if lbl.Family == "" || !ok {
			continue
		}
		lbl.Text = cloneText(text)
		labels[key] = lbl
	}
}

// cloneText copie un texte du catalogue : le document servi ne partage pas la carte du catalogue.
func cloneText(t replay.Text) replay.Text {
	out := make(replay.Text, len(t))
	for k, v := range t {
		out[k] = v
	}
	return out
}
