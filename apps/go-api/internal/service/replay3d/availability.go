package replay3d

// availability.go — la lecture de l'index pour les listes de matchs : quels matchs d'un titre ont leur rejeu 3D
// prêt. Une copie en mémoire de l'index, sous son verrou : jamais un accès disque, jamais une écriture, et rien du
// tout quand aucune scène n'est ouverte.

import (
	"log/slog"

	"levelup/go-api/internal/port"
)

// Opened dit si la scène est ouverte : bureau, « Rejeu 3D » actif, scène compilée et ouverte sans échec. C'est la
// seule condition qui fait exister le repère « rejeu 3D » dans les listes.
func (s *Service) Opened() bool { return s.current() != nil }

// Availability rend, pour un titre, les matchs que l'index tient pour prêts à la qualité Standard. Sans scène
// ouverte : le type zéro de [port.Replay3DAvailability] (aucun repère). Un match en file, en préparation, en échec,
// refusé faute de place ou annulé n'y est pas ; ni celui dont les fichiers ont été retirés, par le plafond du cache
// ou par une libération, qui remettent son état à « non prêt » (voir `removeMap` et `markUnregistered`).
//
// Un retrait fait par un AUTRE serveur sur un dossier 3D partagé (ou à la main) n'est pas vu ici sur le coup : l'index
// est corrigé au démarrage de la boucle de préparation (mesure du dossier) et à l'ouverture du match (scène « absente »),
// voir stale.go ; entre les deux, le repère reste. Cette lecture ne touche jamais le disque.
func (s *Service) Availability(titleSlug string) port.Replay3DAvailability {
	h := s.current()
	if h == nil {
		return port.Replay3DAvailability{}
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	ready := make([]string, 0, len(h.index))
	for id, m := range h.index {
		if m != nil && m.TitleSlug == titleSlug && m.Standard.State == indexReady {
			ready = append(ready, id)
		}
	}
	return port.NewReplay3DAvailability(ready)
}

// Enabled dit si le rejeu 3D est utilisable d'après la CONFIGURATION seule : le profil offre l'installation du jeu et le
// réglage « Rejeu 3D » est actif avec une installation désignée. La scène n'a pas à être ouverte : elle l'est quelques
// secondes après le démarrage du serveur, alors que l'application lit ses capacités dès son lancement. Le réglage est
// relu à chaque appel, il se change à chaud ; un réglage illisible vaut faux, journalisé.
func (s *Service) Enabled() bool {
	if !s.cfg.Capable {
		return false
	}
	st, err := s.cfg.Settings()
	if err != nil {
		slog.Warn("replay3d: réglage illisible, le rejeu 3D est tenu pour inactif", "err", err)
		return false
	}
	_, want := s.wanted(st)
	return want
}

// Starting dit que la scène voulue n'est pas encore ouverte parce que le démarrage du serveur ne l'a pas encore
// tentée : [Service.Enabled] est vrai, [Service.Start] n'a pas fini et aucune scène n'est tenue. Faux dès que
// l'ouverture a abouti, et aussi quand elle a échoué : une scène qui ne s'ouvre pas ne se prépare plus, ce qui dépend
// d'elle échoue au lieu d'attendre sans fin.
func (s *Service) Starting() bool {
	return !s.started.Load() && s.current() == nil && s.Enabled()
}
