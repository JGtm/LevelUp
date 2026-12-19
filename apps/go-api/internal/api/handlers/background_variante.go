package handlers

import (
	"context"
	"net/http"
	"net/url"
	"slices"
	"strings"
)

// parametreVariante nomme le paramètre de requête qui choisit l'image servie par une route
// d'image de fond ; absent, la route sert le fond lui-même.
const parametreVariante = "variante"

// Les valeurs de `?variante=` qu'une route d'image de fond accepte, en plus de son absence.
const (
	// variantePlan demande l'image plan du fond : le plan des composantes du maillage de
	// navigation, dans le cadre et au calage de l'image du fond.
	variantePlan = "plan"
	// varianteRelief demande l'image du relief : hauteurs et drapeaux, dans le même cadre et au
	// même calage. Ses données vont par la route sœur `background.relief.json`.
	varianteRelief = "relief"
	// varianteVue3D demande l'image « Vue 3D » : la carte vue de dessus par la scène 3D, au même calage. Elle se lit
	// sur les deux routes d'image de fond, par toute instance qui porte une image publiée ; seul le dépôt de l'image
	// (replay_vue3d.go) est réservé au bureau.
	varianteVue3D = "vue3d"
)

// cacheFondDeCarte est le Cache-Control de tout ce qu'une route de fond sert en octets (image du
// fond, plan, relief et ses données) : donnée de RÉFÉRENCE versionnée, qui ne change qu'à une
// re-cuisson, jamais en cours de session. `private` parce que les routes sont derrière l'ownership
// joueur.
const cacheFondDeCarte = "private, max-age=3600"

// cacheVue3D est le Cache-Control de l'image « Vue 3D » : contrairement au reste du fond, elle se refait pendant une
// session (à la première ouverture 3D, ou quand le fond a été recuit) sous la MÊME adresse : le navigateur la
// revalide à chaque lecture (ETag, 304 si inchangée) au lieu de la garder une heure.
const cacheVue3D = "private, no-cache"

// contentTypeJSON est le type MIME JSON des réponses écrites à la main : données du relief, erreurs du middleware
// des tâches, catalogues de capacités.
const contentTypeJSON = "application/json"

// varianteFond lit `?variante=` d'une route d'image de fond (par match ou par carte) : plan, relief ou Vue 3D.
func varianteFond(ctx context.Context, w http.ResponseWriter, r *http.Request) (variante string, ok bool) {
	return variantesAcceptees(ctx, w, r, variantePlan, varianteRelief, varianteVue3D)
}

// cacheDeVariante rend le Cache-Control de l'image d'une variante : le cache d'une heure du fond de référence, sauf
// l'image « Vue 3D », revalidée à chaque lecture.
func cacheDeVariante(variante string) string {
	if variante == varianteVue3D {
		return cacheVue3D
	}
	return cacheFondDeCarte
}

// variantesAcceptees lit `?variante=` d'une route d'image de fond et rend la variante demandée : "" pour
// le fond lui-même, sinon l'une des valeurs `acceptees`. Seule l'absence du paramètre sert le fond.
// Toute autre forme est refusée (400) : une valeur inconnue, une valeur vide, ou le paramètre écrit
// avec une autre casse (`?Variante=plan`). Un client qui se trompe doit le voir, pas recevoir le fond
// à la place de l'image demandée. Rend ok=false quand la réponse est déjà écrite.
func variantesAcceptees(ctx context.Context, w http.ResponseWriter, r *http.Request, acceptees ...string) (variante string, ok bool) {
	q := r.URL.Query()
	if !q.Has(parametreVariante) && !casseFausse(q) {
		return "", true
	}
	if v := q.Get(parametreVariante); slices.Contains(acceptees, v) && !casseFausse(q) {
		return v, true
	}
	writeError(ctx, w, http.StatusBadRequest, "invalid_request",
		"variante inconnue : attendu « "+strings.Join(acceptees, " », « ")+" » ou rien")
	return "", false
}

// casseFausse dit si la requête porte le paramètre de variante écrit avec une autre casse.
func casseFausse(q url.Values) bool {
	for cle := range q {
		if cle != parametreVariante && strings.EqualFold(cle, parametreVariante) {
			return true
		}
	}
	return false
}

// imageDeFond sert l'image du fond ou, selon `variante`, son image plan, son relief ou son image « Vue 3D », par la
// méthode du service qui lui répond : `fond`, `plan`, `relief` ou `vue3d`.
func imageDeFond(variante string, fond, plan, relief, vue3d func() ([]byte, string, error)) ([]byte, string, error) {
	switch variante {
	case variantePlan:
		return plan()
	case varianteRelief:
		return relief()
	case varianteVue3D:
		return vue3d()
	}
	return fond()
}
