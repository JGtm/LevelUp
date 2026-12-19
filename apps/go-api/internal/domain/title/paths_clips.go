package title

import "path/filepath"

// ClipQueuePath retourne le fichier de la file des clips des temps forts (`service/clips`) : les clips demandés, en
// file, en cours ou terminés, et le seuil d'avertissement du total occupé. Il ne porte aucun secret : titre, match,
// moment, joueur, dates. Un seul writer : le process serveur. Repris à l'ouverture.
//
// Ex: data/global/admin_state/clip_queue.json
func (p *PathResolver) ClipQueuePath() string {
	return filepath.Join(p.AdminStateDir(), "clip_queue.json")
}
