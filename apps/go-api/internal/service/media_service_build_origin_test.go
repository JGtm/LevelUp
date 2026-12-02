package service

import (
	"testing"

	"levelup/go-api/internal/domain"
)

// L'origine d'un clip généré depuis le rejeu 3D arrive jusqu'à l'élément de galerie ; un fichier déposé n'en a pas.
func TestBuildMediaItems_Origine(t *testing.T) {
	clip := domain.MediaOriginReplay3DClip
	items := buildMediaItems([]domain.MediaFileRow{
		{FilePath: "J/LevelUp clips/clip.mp4", FileName: "clip.mp4", Kind: "video", Origin: &clip},
		{FilePath: "J/capture.mp4", FileName: "capture.mp4", Kind: "video"},
	}, "J")
	if items[0].Origin == nil || *items[0].Origin != domain.MediaOriginReplay3DClip {
		t.Errorf("origine du clip = %v", items[0].Origin)
	}
	if items[1].Origin != nil {
		t.Errorf("un fichier déposé n'a pas d'origine : %v", *items[1].Origin)
	}
}
