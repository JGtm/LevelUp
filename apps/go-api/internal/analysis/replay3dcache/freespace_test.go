package replay3dcache

import (
	"math"
	"testing"
)

func TestCheckFreeSpace(t *testing.T) {
	const gib = bytesPerGiB
	cases := []struct {
		name                 string
		free, estimated, min int64
		want                 SpaceDecision
	}{
		{"autorise avec marge", 50 * gib, 5 * gib, DefaultMinFreeBytes, SpaceDecision{Allowed: true}},
		{"refus avec le manque exact", 12 * gib, 5 * gib, DefaultMinFreeBytes, SpaceDecision{MissingBytes: 3 * gib}},
		{"limite exacte autorisee", 15 * gib, 5 * gib, DefaultMinFreeBytes, SpaceDecision{Allowed: true}},
		{"un octet de moins refuse", 15*gib - 1, 5 * gib, DefaultMinFreeBytes, SpaceDecision{MissingBytes: 1}},
		{"un octet de plus autorise", 15*gib + 1, 5 * gib, DefaultMinFreeBytes, SpaceDecision{Allowed: true}},
		{"disque plein", 0, 5 * gib, DefaultMinFreeBytes, SpaceDecision{MissingBytes: 15 * gib}},
		{"estimation nulle sous le minimum", 4 * gib, 0, 10 * gib, SpaceDecision{MissingBytes: 6 * gib}},
		{"estimation nulle au dessus du minimum", 10 * gib, 0, 10 * gib, SpaceDecision{Allowed: true}},
		{"minimum nul", 100, 100, 0, SpaceDecision{Allowed: true}},
		{"minimum nul refus", 99, 100, 0, SpaceDecision{MissingBytes: 1}},
		{"tout nul", 0, 0, 0, SpaceDecision{Allowed: true}},
		{"valeurs negatives comptent pour zero", -5, -7, -9, SpaceDecision{Allowed: true}},
		{"libre negatif refuse", -5, 10, 0, SpaceDecision{MissingBytes: 10}},
		{"somme au dela de int64 plafonnee", 0, math.MaxInt64, 10, SpaceDecision{MissingBytes: math.MaxInt64}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := CheckFreeSpace(tc.free, tc.estimated, tc.min)
			if got != tc.want {
				t.Errorf("CheckFreeSpace(%d, %d, %d) = %+v, attendu %+v",
					tc.free, tc.estimated, tc.min, got, tc.want)
			}
		})
	}
}

func TestEstimatedSize(t *testing.T) {
	if got := EstimatedSize(false); got != 1<<30 {
		t.Errorf("standard = %d", got)
	}
	if got := EstimatedSize(true); got != 3<<29 {
		t.Errorf("haute définition = %d", got)
	}
}
