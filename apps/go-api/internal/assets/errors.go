package assets

import "errors"

// ErrNotFound est retourné quand un asset n'existe pas (ni en local ni en upstream).
var ErrNotFound = errors.New("assets: not found")

// ErrUpstreamUnavailable est retourné quand la source distante est injoignable
// ou retourne une erreur non-404.
var ErrUpstreamUnavailable = errors.New("assets: upstream unavailable")

// ErrUnsupportedKind est retourné quand le Kind est inconnu ou non configuré.
var ErrUnsupportedKind = errors.New("assets: unsupported kind")

// ErrPersistFailed est retourné quand l'écriture FS échoue (espace disque…).
// C'est une erreur bloquante : l'asset ne peut pas être mis en cache.
var ErrPersistFailed = errors.New("assets: persist failed")

// ErrInvalidRef est retourné quand un composant d'une Ref (titre, identifiant, variante)
// ne peut pas désigner un fichier sous la racine du stock (Ref.Validate). Aucune lecture,
// écriture ni source distante n'est sollicitée pour elle.
var ErrInvalidRef = errors.New("assets: invalid reference")

// ErrMapImageTooLarge est retourné par une source d'image de carte quand l'image dépasse
// [MapImageMaxBytes] : le fetcher la refuse (ErrNotFound, refus mémorisé), ce n'est pas une panne.
var ErrMapImageTooLarge = errors.New("assets: map image too large")
