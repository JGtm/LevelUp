package replaybuild

import (
	"context"
	"levelup/go-api/internal/port"

	"github.com/JGtm/halo-infinite-film-decoder/decfilm"
	"github.com/JGtm/halo-infinite-film-decoder/replay"
)

// buildReplayOptions assemble replay.Options a partir de ce que BuildBytes a deja resolu
// (catalogue d'entrees, faits du match, entrees de catalogue, statistiques du film) — extrait
// de BuildBytes (lot restes R0, deplacement pur des champs, aucun changement de sortie).
func (b *Builder) buildReplayOptions(ctx context.Context,
	entry decfilm.MapQuantEntry, facts port.MatchFacts, cat entreesCatalogue, stats *filmStats,
) replay.Options {
	return replay.Options{
		FrameIntervalMS: b.frameInterval(),
		Geometry:        b.geometryFor(ctx, entry.Module),
		Structure:       b.structureFor(ctx, entry.Module),
		Labels:          b.labels,
		NeutralDeaths:   cat.neutral,
		Kills:           cat.kills,
		MatchKills:      cat.matchKills,
		RosterXUIDs:     rosterXUIDs(facts),
		Participants:    participantsDuTableau(facts),
		// LA FEUILLE DE MATCH CONTROLE LES EQUIPES (lot 1.7, decision utilisateur V4) : l'equipe
		// publiee vient du FILM, et cette table alimente `coverage.teams.{accord, contradiction,
		// silence}` — une contradiction se compte, elle ne se corrige pas en silence. Elle ne pose
		// qu'une equipe : celle d'un bot dont l'entite et la declaration BOT_METADATA se
		// contredisent (`replay/occupants_equipe_arbitree.go`, decision utilisateur du 2026-10-07).
		ScoreboardTeams: teamByXUID(facts),
		// LA TAILLE D EQUIPE DE LA PLAYLIST (regulation.toml [team_size]) : le film ne l ecrit pas ; la pose
		// des places en tient le nombre de fiches de chaque equipe (`repli_taille_d_equipe_du_mode`).
		TeamSize: b.tailleDEquipe(facts.GameVariantName),
		// LE MODE A ARMES ALEATOIRES (Fiesta) : le decodeur ne connait pas le mode, il applique ses coefficients
		// de touches quand l appelant le dit. Regle canonique de la reglementation, lue dans le pair_name entier.
		RandomStarts: b.regulation.HasRandomStarts(facts.PairName),
		Bots:         cat.bots,
		Successions:  cat.successions,
		Objectives:   stats.objectives,
		// LE COMPTE DES ECARTES VOYAGE AVEC LES ACTIONS, ET IL EST LE DENOMINATEUR (constat C1
		// de la revue VIES-R1). Sans lui, `coverage.objectives.available` compte les seuls
		// RESCAPES du pont d'identite et `noSlot` reste structurellement a zero — le defaut
		// meme que le lot declare corriger. Mesure : `c0a82e88`, 17 actions nommees par le
		// film, 12 identifiees par le pont par manche.
		ObjectivesUnnamed: stats.objectivesUnnamed,
		// LE REFUS D EFFECTIF VOYAGE AUSSI, et il est un DENOMINATEUR de meme nature : le
		// calque se tait, et `coverage.objectives.refusedByRoster` dit combien d actions ce
		// silence coute (129 sur les trois films BTB du parc).
		ObjectivesRefused: stats.objectivesRefused,
		// LE PONT DU STATBORG VOYAGE POUR ETRE PUBLIE, PAS POUR ETRE REFAIT : le registre
		// d'identite en tire `identity.statborgSlots` avec la provenance de chaque couple.
		StatborgIdentity: stats.statborgIdentity,
		Score:            stats.score,
		Flag:             stats.flag,
		Vip:              stats.vip,
		Skull:            stats.skull,
		Bomb:             stats.bomb,
		Zone: replay.ZoneInput{Zones: cat.zones, Roles: cat.zoneRoles, TeamByXUID: teamByXUID(facts),
			Hill: isHillVariant(facts.GameVariantName)},
		// LE PROFIL DE BALAYAGE QUE `killsource` A RETENU SUR CE FILM (lot 2.3, condition D1 du
		// lot 2.2.a) : il voyage par les options au lieu de fuir par l'etat du processus.
		ProfilDeBalayage: profilDeBalayageDeLaCuisson(cat.killsource),
		// LE CONTEXTE DE FILM DE CE DÉCODAGE, quand il a abouti : la cuisson y relit la marche des
		// trames faite pour les deux au lieu de remarcher le film.
		Contexte: cat.contexte,
		// LES COMPTES DE REPLIS QUE LA CUISSON APPORTE (lot J8.7, decisions 1 et 2) : ceux du kill-feed
		// (son resultat, decode ou RELU dans les faits), ceux des objectifs (section statborg et pont),
		// et le rapport de la construction. Ils sont recalcules a chaque cuisson et l ASSEMBLAGE les
		// verse une fois — jamais le compteur des options, que les faits persistes capturent.
		ReplisHorsBalayage: replay.ReplisHorsBalayage{KillSource: cat.killsource, Objectifs: stats.replisObjectifs,
			Construction: cat.replis.Rapport(), Consultations: stats.consultations},
		MapQuant:         &entry,
		EquipmentEnergy:  b.energieCatalog(ctx),
		Observe:          b.observe,
		Vitesse:          replay.OptionsVitesse{Fils: b.fils},
		SpawnPoints:      cat.spawnPts,
		SpawnPointsState: cat.spawnPointsState,
		// LA VITESSE DES CORPS (`tracks[].fullRate.velT/vx/vy/vz`) : le décodeur ne la publie que sur demande, la scène 3D
		// la lit dans le document stocké. Toute cuisson de LevelUp passe par cette fonction.
		VitessesDesCorps: true,
	}
}
