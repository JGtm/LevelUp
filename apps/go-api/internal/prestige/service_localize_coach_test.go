package prestige

import (
	"context"
	"errors"
	"testing"

	"levelup/go-api/internal/i18n"
)

// Titre d'un arc proposé par le coach : composé par le serveur dans toutes les langues à la
// proposition, rangé dans une seule (la langue par défaut) à l'acceptation. À la lecture, la
// source des textes de la proposition rend le titre dans la langue de la requête tant que le
// titre rangé en est la copie exacte.

type stubArcTexts struct {
	titles, descs i18n.Text
	found         bool
	err           error
	calls         int
}

func (s *stubArcTexts) ArcTexts(_ context.Context, _ string) (i18n.Text, i18n.Text, bool, error) {
	s.calls++
	return s.titles, s.descs, s.found, s.err
}

func serviceArcCoach(src ArcTextSource, arc Arc) *service {
	svc, _, arcRepo, _ := buildPresetService(&stubPresetArcRepo{byID: map[string]PresetArc{}})
	svc.deps.ArcTexts = src
	arcRepo.getResp = arc
	return svc
}

func TestService_GetArc_TitreDArcDuCoach(t *testing.T) {
	titles := i18n.FromColumns("Combat Mastery", "Maîtrise du combat")
	descs := i18n.FromColumns("A 3-step arc", "Un arc en 3 étapes")
	stockee := Arc{ID: "a1", Title: titles.Pick(i18n.Default), Description: descs.Pick(i18n.Default)}

	cases := []struct {
		nom          string
		loc          i18n.Locale
		src          *stubArcTexts
		arc          Arc
		wantT, wantD string
	}{
		{"copie servie en anglais", i18n.LocaleEN, &stubArcTexts{titles: titles, descs: descs, found: true}, stockee, "Combat Mastery", "A 3-step arc"},
		{"copie servie en français", i18n.LocaleFR, &stubArcTexts{titles: titles, descs: descs, found: true}, stockee, "Maîtrise du combat", "Un arc en 3 étapes"},
		{"titre modifié : jamais remplacé", i18n.LocaleEN, &stubArcTexts{titles: titles, descs: descs, found: true}, Arc{ID: "a1", Title: "Mon arc", Description: descs.Pick(i18n.Default)}, "Mon arc", "A 3-step arc"},
		{"aucune proposition : texte rangé", i18n.LocaleEN, &stubArcTexts{}, stockee, stockee.Title, stockee.Description},
		{"lecture en échec : texte rangé", i18n.LocaleEN, &stubArcTexts{err: errors.New("panne")}, stockee, stockee.Title, stockee.Description},
	}
	for _, c := range cases {
		t.Run(c.nom, func(t *testing.T) {
			svc := serviceArcCoach(c.src, c.arc)
			got, err := svc.GetArc(ctxLangue(c.loc), "a1")
			if err != nil {
				t.Fatal(err)
			}
			if got.Title != c.wantT || got.Description != c.wantD {
				t.Errorf("title=%q description=%q, attendu %q / %q", got.Title, got.Description, c.wantT, c.wantD)
			}
		})
	}
}

func TestService_GetArc_ArcPresetNInterrogePasLaSourceDuCoach(t *testing.T) {
	src := &stubArcTexts{titles: i18n.FromColumns("X", "Y"), found: true}
	svc := serviceArcCoach(src, Arc{ID: "a1", IsPreset: true, PresetID: "p1", Title: "t"})
	if _, err := svc.GetArc(ctxLangue(i18n.LocaleEN), "a1"); err != nil {
		t.Fatal(err)
	}
	if src.calls != 0 {
		t.Errorf("un arc adopté depuis un preset a interrogé la source du coach %d fois", src.calls)
	}
}
