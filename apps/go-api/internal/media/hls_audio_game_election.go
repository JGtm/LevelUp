package media

// hls_audio_game_election.go — élection de la composante « jeu » d'un layout full-mix.
// Pur : aucune IO, testable sans ffmpeg (hls_audio_game_election_test.go).
//
// Pourquoi pas « la composante la plus continue » seule : le taux de silence
// (silenceRatio) est mesuré par rapport au niveau fort de SA propre piste. Une piste
// presque muette mais constante (souffle, plancher de bruit) est donc « parfaitement
// continue » et gagnait contre le vrai jeu, plus vivant. La continuité ne départage donc que les composantes qui pèsent réellement dans le
// mix complet, mesure déjà faite par decideFullMix (part et activité).

// gameMinMixShare : part minimale de la puissance du mix complet (attribuée par la
// régression NNLS) pour qu'une composante soit candidate au rôle de jeu. Reprend le
// seuil « source matérielle du mix » de la couverture (multiSourceMinShare). Sur les
// sources multipistes mesurées, le jeu pèse de 0,11 à 1,0 du mix ; les composantes hors
// mix (voix décorrélée du mix, micro brut) pèsent au plus 0,02.
const gameMinMixShare = multiSourceMinShare

// electGameComponent retourne l'index audio (0:a:N, N ≥ 1) de la composante « jeu ».
//
//  1. le TITRE de piste OBS (« game » / « jeu ») fait foi quand il désigne une
//     composante ; titles[j] est le titre de la composante 0:a:(j+1), éventuellement
//     plus court que les composantes ;
//  2. sinon sont candidates les composantes actives dont la part du mix atteint
//     gameMinMixShare ; parmi elles la plus continue (taux de silence le plus bas) ;
//  3. si les deux plus continues sont à égalité (écart < gameClassifyMarginRatio),
//     convention positionnelle : la première candidate (en pratique 0:a:1, la
//     composante jeu des exports OBS) ;
//  4. sans candidate, 0:a:1.
//
// dec porte Shares et Active (indexés par composante) ; silence[j] est le taux de
// silence de la composante j. Hypothèse : au moins une composante.
func electGameComponent(titles []string, dec fullMixDecision, silence []float64) int {
	for j, title := range titles {
		if titleIsGame(title) {
			return j + 1
		}
	}
	first, best, second := -1, -1, -1
	for j := range silence {
		if j >= len(dec.Shares) || j >= len(dec.Active) || !dec.Active[j] || dec.Shares[j] < gameMinMixShare {
			continue
		}
		if first < 0 {
			first = j
		}
		switch {
		case best < 0 || silence[j] < silence[best]:
			second, best = best, j
		case second < 0 || silence[j] < silence[second]:
			second = j
		}
	}
	switch {
	case best < 0:
		return 1
	case second >= 0 && silence[second]-silence[best] < gameClassifyMarginRatio:
		return first + 1
	default:
		return best + 1
	}
}
