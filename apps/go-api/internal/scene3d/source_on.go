//go:build scene3d

package scene3d

import "github.com/llampwall/infinite-theater-3d/theater"

// La source de la scène est celle que la scène attend de son hôte : une divergence de signature
// casse la compilation, pas la première lecture.
var _ theater.Source = (*HaloSource)(nil)
