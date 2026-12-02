package domain

// MapThumbURLFunc résout l'URL de la vignette d'une carte à partir de son identifiant (UUID du
// registre). Elle est injectée par le câblage quand le titre déclare la capability
// `map.derived_images` ; une fonction nil rend « pas de vignette » (titre sans la capability, démo
// sans câblage, test).
type MapThumbURLFunc func(mapID string) string

// Ptr rend l'URL de la vignette de la carte, ou nil si la fonction est nil, si mapID est vide ou si
// l'URL résolue est vide. Sert les champs `map_thumb_url` des lignes de tableaux (omis quand nil).
func (f MapThumbURLFunc) Ptr(mapID string) *string {
	if f == nil || mapID == "" {
		return nil
	}
	u := f(mapID)
	if u == "" {
		return nil
	}
	return &u
}
