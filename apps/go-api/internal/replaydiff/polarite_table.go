package replaydiff

// polarite_table.go — LA POLARITE DECLAREE DE CHAQUE MESURE DE COUVERTURE (lot R4, 2026-09-28).
//
// Une ligne par bloc de couverture ; chaque bloc range TOUTES ses feuilles numeriques dans
// l'une des quatre classes de `Polarite` (polarite.go). Les feuilles sont les cles JSON telles
// que `aplatir` les pose, sous le prefixe du bloc :
//
//	`x`            une feuille numerique ;
//	`x/n`          la longueur d'un tableau ;
//	`m.*`          toute cle d'une map (compte par famille, par cause...) ;
//	`m.cle`        une cle NOMMEE de cette map, qui l'emporte sur `m.*` ;
//	`m.*/suffixe`  les cles composees d'une map (`<famille>/<origine>`) qui finissent ainsi.
//
// LA TABLE EST TOTALE ET C'EST UN RATCHET QUI LE TIENT : `polarite_ratchet_test.go` derive
// l'inventaire des feuilles de la forme du document (`film/replay/testdata/document_shape.golden`)
// et rougit sur toute feuille sans polarite, comme sur toute entree qui ne designe plus rien.
// Ajouter un compteur a la couverture oblige donc a le classer ici, dans le commit qui l'ajoute.
//
// Les listes sont des chaines separees par des espaces (une par classe et par bloc) : une table
// de donnees repete par nature ses noms de feuille (`published` a vingt blocs), et une chaine par
// classe garde la ligne lisible sans cent litteraux repetes.
//
// CRITERE DE CLASSE, applique feuille par feuille sur le commentaire de son champ
// (`internal/games/halo_infinite/film/replay`) :
//
//	echec       ce que la cuisson N'A PAS su faire : rejet, trou, ambiguite, contradiction,
//	            abstention, repli qu'une lecture fait baisser. Plus = pire.
//	succes      ce qui a ete LU, publie, nomme, confirme, rattache. Plus = mieux.
//	neutre      population, total, denominateur, fait du jeu ou de l'oracle (captures, prises
//	            du statborg, catalogue), VENTILATION d'un total publie par nature ou par VOIE
//	            (`namedBy*`, `closedBy*`, `taken`/`spent`...). Ni gain ni perte : un changement.
//	telemetrie  un reglage ou une forme de l'outil, pas une mesure du match. Un changement que
//	            le verdict du gate de corpus affiche sans le compter.
//
// FEUILLE ABSENTE DE LA BASE ET PRESENTE EN HEAD (regle du 2026-11-29, montee du decodeur v1.7.0). Elle n est jugee que
// par HERITAGE : si elle REMPLACE une grandeur jugee, elle prend sa classe (`flagNotNamedByTeam` prend celle de
// `carrierTeamUnknown`) ; si elle VENTILE une grandeur deja jugee (un total par famille de socle), elle est neutre, le
// total reste le juge ; une mesure neuve sans grandeur jugee (`rules.options.unnamed`, `tracks.bodiesWithoutPosition`) est
// neutre tant qu une decision datee ne la classe pas. Sans cela, tout compteur ajoute par une version du decodeur sortirait
// en perte (« — -> N ») sans que rien n ait ete perdu. `TestPolarite_FeuillesNeuvesSansGrandeurJugee` fige les feuilles de
// la v1.7.0 et de la v1.9.0.

// blocPolarites classe les feuilles d'un ou plusieurs blocs de meme forme.
type blocPolarites struct {
	// Blocs : les prefixes auxquels la ligne s'applique, point final compris.
	Blocs []string
	// Une liste par classe, feuilles separees par des espaces.
	Echecs, Succes, Neutres, Telemetrie string
}

// Prefixes de bloc repetes (goconst) : la couverture de tete, et celle du calque d'Assaut.
const (
	racineCouverture = "coverage."
	racineAssaut     = "bombStats.coverage."
)

// tablePolarites — relevee sur pieces le 2026-09-28 (forme du document au schema 76).
var tablePolarites = []blocPolarites{
	// DECODEUR v1.11.1 (2026-12-10) : mesures neuves sans grandeur jugee, neutres par la regle du 2026-11-29 (en-tete) tant qu une
	// decision datee ne les classe pas.
	{Blocs: []string{"coverage.shots.", "coverage.grenades.", "coverage.objectives."},
		Neutres: "aim.lastKnown byHandle position.ambiguous position.held position.interp position.last position.nearest position.noTrack position.noUnit position.none position.notABody position.sample position.vehicle"},
	{Blocs: []string{"coverage.bridge."},
		Neutres: "livesCutContradicted"},
	{Blocs: []string{"coverage.gestures."},
		Neutres: "reassigned"},
	{Blocs: []string{"coverage.grapple."},
		Neutres: "itemAttaches itemFires itemNoPickup itemPulls itemUnresolved"},
	{Blocs: []string{"coverage.grenadeItems."},
		Neutres: "beforeOrigin detonated detonatedEndUnread endsRead open published read unlinked unpositioned"},
	{Blocs: []string{"coverage.hits."},
		Neutres: "damagesByEnded damagesByNoLife offUnitByEnded offUnitByNoLife"},
	{Blocs: []string{"coverage.knockbacks."},
		Neutres: "objects objectsBeforeOrigin"},
	{Blocs: []string{"coverage.pings."},
		Neutres: "beforeOrigin fromEvents published read withPosition withRef0 withRef1 withRef2"},
	{Blocs: []string{"coverage.reloads."},
		Neutres: "reassigned"},
	{Blocs: []string{"coverage.tracks."},
		Neutres: "endsBounded overlaps"},
	{Blocs: []string{racineCouverture},
		Echecs:  "fallbacks/n",
		Neutres: "filmMajorVersion"},
	{Blocs: []string{"coverage.shots.", "coverage.grenades.", "coverage.objectives."},
		Echecs:  "noSlot ambiguous outOfWindow unpublished refusedByRoster unitOtherIndex aim.record aim.none",
		Succes:  "attached byUnit aim.track aim.sameTick",
		Neutres: "available aim.sansPosition"},
	{Blocs: []string{"coverage.abilities."},
		Echecs: "scanNoise unpublished",
		Succes: "reads published"},
	{Blocs: []string{"coverage.abilityCharges."},
		Echecs:  "unpublished noIdentity noResolver",
		Succes:  "reads published",
		Neutres: "beforeOrigin otherFamily"},
	{Blocs: []string{"coverage.abilityImpulses."},
		Echecs:  "unpublished noIdentity noResolver scan.unread",
		Succes:  "reads published scan.records scan.read scan.tag1",
		Neutres: "episodes beforeOrigin otherFamily scan.withI57 scan.withI59"},
	{Blocs: []string{"coverage.birthLoadouts."},
		Echecs:  "desync overflow unconfirmed noWeaponComponent noLife noDisplayable",
		Succes:  "closed read published",
		Neutres: "creations snapped beforeOrigin nonWeapon unarmedGrants"},
	{Blocs: []string{"coverage.bombArmings."},
		Echecs:  "outOfWindow",
		Succes:  "reads rises armed published detonationsCovered",
		Neutres: "belowFull pairMerged detonations"},
	{Blocs: []string{"coverage.bombCarries."},
		Echecs:  "open noBridge outOfWindow carrierAbsent",
		Succes:  "events carries closed",
		Neutres: "periods byDeath"},
	{Blocs: []string{"coverage.bridge."},
		Echecs: "bridgeNamedLives closedContested closedRefused discordant indexDisagreements " +
			"slotCollisions unnamedLives unnamedLivesContested",
		Succes: "bodiesWithCreation concordant deathOffsetMatched directByCreation " +
			"directByCreationPropagated fromReading indexReadings livesNamed",
		Neutres: "closedByRespawn closedByShot deathOffsetMs deathOffsetRunnerUp livesTotal " +
			"namedByNextLife namedByPreviousLife namedBySlotBridge slots"},
	{Blocs: []string{"coverage.continuousFire."},
		Echecs: "holes holeRuns holesUnlocated holesOpenViewB holesOverflow holesKind holesBlockBC " +
			"holesCap holesNotClosing burstsWithHole innerHoles heldHoleMs noPlayer ambiguous " +
			"noTrack weaponUnknown",
		Succes: "reached closed entries withAction firing burstsRead published shots",
		Neutres: "packets onVehicle onFoot otherInput vehicleNoWeapon notContinuous empty byPlace " +
			"clippedToMount"},
	{Blocs: []string{"coverage.deathsPaths.walk.", "coverage.deathsPaths.directScan."},
		Succes:  "matched published",
		Neutres: "population"},
	{Blocs: []string{"coverage.decoder.registry."},
		Neutres: "blocks namedSlots"},
	{Blocs: []string{"coverage.equipment."},
		Succes:  "camoEpisodes camoLives overshieldEpisodes overshieldLives",
		Neutres: "tracksTotal"},
	{Blocs: []string{"coverage.equipmentChanges."},
		Echecs:  "counterJumps livesFirstOffSpec missedEstimate repeats",
		Succes:  "decoded lives published",
		Neutres: "beforeOrigin recovered spawned spent taken"},
	{Blocs: []string{"coverage.flagCarries."},
		Echecs: "ambiguousCarrierKills ambiguousHomecomings ambiguousReturns ambiguousSlot " +
			"carrierTeamUnknown closedOverlaps noBridge noTrack open outOfWindow overlaps " +
			"filmBaseContradict ownFlagRefused seatsBeyondBand unjudgedCarrierKills unresolved " +
			"gaugeReadsAmbiguous gaugeReadsUnpublished gaugeSlotsFewReads gaugeSlotsOffDrops gaugeSlotsTeamTaken " +
			"flagNotNamedByTeam",
		Succes: "carries closed dropsRepositioned filmBaseAgree gaugePaired gaugePoints gaugeReads gaugeSlots gaugeWalkReads " +
			"gaugeSpans markerConfirmed objectLives openConfirmed gaugeReadsPlaced namedByEntry namedByBotEntry",
		Neutres: "assignedByPlay bursts captures closedByHandoff closedByHome closedByObject gaugeWalkSpans " +
			"closedByReturn dropsWithheld homeByObject markerObserved neutralBirths openObserved " +
			"filmBases openings spawns spawnsFromFilm steals teamBirths gaugeReadsOffDrops"},
	{Blocs: []string{"coverage.grapple."},
		Echecs:  "brokenBodies",
		Succes:  "heavyReads lightReads pullLives pulls",
		Neutres: "unpairedFires"},
	{Blocs: []string{"coverage.grenadeReads."},
		Echecs: "unpublished",
		Succes: "fromDelta fromKeyframe"},
	{Blocs: []string{"coverage.groundWeaponItems."},
		Echecs:  "endOpen",
		Succes:  "ammoRead dropperNamed endPickup endSeen objects pickupLinked published",
		Neutres: "atRest takesTotal"},
	// `releves` est la VOIE du repli `repli_socle_hors_emprise_au_lieu_des_prises` parmi les
	// socles `horsEmprise` (comme `seats.apparies`) : neutre ; l'abstention (`plusieursLieux`) et
	// la pose non lue (`horsEmprise`, comme `tracks.horsEmprise`) sont des echecs.
	{Blocs: []string{"coverage.groundWeapons."},
		Echecs: "horsEmprise plusieursLieux unknown",
		Succes: "accepted cycles dated kept pads powerupAccepted powerupKept powerupPads",
		Neutres: "anchors atRest clusters dropped never objectives occupancies rejected releves " +
			"slots spawned candidates powerupCandidates"},
	// Le compte par famille de socle (decodeur v1.7.0) VENTILE un total deja juge : neutre (regle du 2026-11-29, en-tete).
	{Blocs: []string{"coverage.groundWeapons.families.weapons.", "coverage.groundWeapons.families.powerups.",
		"coverage.groundWeapons.families.equipment."},
		Succes:  "pads",
		Neutres: "unknown dated never occupancies"},
	{Blocs: []string{"coverage.inventory."},
		Echecs:  "unpublished",
		Succes:  "decoded published",
		Neutres: "droppedBeforeOrigin"},
	{Blocs: []string{"coverage.keyframes."},
		Echecs:  "contradictoryProofs framedAbsentBipeds refutations slides",
		Succes:  "bipeds records",
		Neutres: "elections jumps keyframes neighbors resyncs"},
	{Blocs: []string{"coverage.objectiveObjects."},
		Echecs:  "outOfAxis",
		Succes:  "lives points",
		Neutres: "declared motionless"},
	// `firstOfCycle` est la VOIE du repli `repli_prise_de_socle_premiere_du_cycle` parmi les
	// occupations `dated` (comme `groundWeapons.releves`) : neutre ; le gain se lit sur `dated`.
	{Blocs: []string{"coverage.padDating."},
		Echecs:  "ambiguous uncovered",
		Succes:  "dated named",
		Neutres: "firstOfCycle occupations powerupOccupations"},
	// Le compte par famille de socle (decodeur v1.7.0) VENTILE un total deja juge : neutre (regle du 2026-11-29, en-tete).
	{Blocs: []string{"coverage.padDating.families.weapons.", "coverage.padDating.families.powerups.",
		"coverage.padDating.families.equipment."},
		Neutres: "ambiguous uncovered dated named occupations"},
	{Blocs: []string{"coverage.pickups."},
		Echecs: "multiEvent originUnknown refused unknownFamilies spawnerByPointKind.unknown",
		Succes: "decoded named originGround originSpawner published",
		Neutres: "beforeOrigin items mapCatalogPoints unarmedGrants weapons " +
			"spawnerByPointKind.*"},
	{Blocs: []string{"coverage.placements."},
		Echecs: "endOpen lifeAmbiguous unknown byCause.both byCause.none byCause.no_owner byFamilyOrigin.*/unknown",
		Succes: "confirmed endSeen lifeEnds lifeLinked lives named placements spawnEvents spawnLists withHeading " +
			"withOwner byFamily.* byCause.spawn_event byCause.death_written byCause.taken_written",
		Neutres: "anchors deployed dropped other byCause.* byCause.manifest_piece byFamilyOrigin.*"},
	{Blocs: []string{"coverage.projectiles."},
		Echecs: "shotAmbiguous truncated attach.authorNoTrack attach.authorNone attach.desynced attach.noTracks " +
			"attach.outOfMatch attach.unreadFrames attach.unresolved attach.vehicleUnpublished",
		Succes: "published shotLinked tracks fullRateSamples attach.read attach.listed attach.authored",
		// Les creations de projectiles (decodeur v1.9.0) : calque neuf sans grandeur jugee avant lui, donc neutre en
		// entier (regle du 2026-11-29 de l en-tete) tant qu une decision datee ne classe pas ses feuilles.
		Neutres: "attach.created attach.onFlight attach.player attach.records attach.repeats attach.tagged " +
			"attach.vehicle attach.wideLocations creations.wideLocations creations.byCadence creations.tagged creations.ended " +
			"creations.desynced creations.unreadFrames creations.outOfMatch creations.noCreator creations.ambiguous " +
			"creations.authorNoTrack creations.read creations.published creations.authored " +
			// Le lien par le createur lu (decodeur v1.13.0) : comptes neufs, neutres par la meme regle.
			"shotByCreator shotRejectedByAim shotRejectedByCreator shotRejectedByType"},
	{Blocs: []string{"coverage.clocks."},
		Echecs: "framesUnread clockImpossible clockUnmeasuredState countdownImpossible countdownNoPlayer " +
			"countdownIsolated withheldUnknownIndex withheldReusedIndex withheldOutsidePresence startDeduced endDeduced",
		Succes: "clockPublished countdowns",
		// L horloge de prolongation (decodeur v1.13.0) : calque neuf, neutre en entier (regle du 2026-11-29 de l en-tete).
		Neutres: "frames clockReads countdownReads overtimeReads overtimePublished overtimeImpossible overtimeUnmeasuredState"},
	// Les commandes d arme tenues et les fins de lunette (decodeur v1.13.0) : calques neufs, neutres en entier.
	{Blocs: []string{"coverage.controlSpans."},
		Neutres: "recorded.* published.*"},
	{Blocs: []string{"coverage.scope."},
		Neutres: "published byExit byDeath byLifeEnd byNextScopeIn byHoldCap byHit byWeaponChange"},
	{Blocs: []string{"coverage.medals."},
		Echecs:  "noOrigin beforeOrigin afterEnd unknownName",
		Succes:  "published",
		Neutres: "decoded"},
	{Blocs: []string{"coverage.scoreActions."},
		Echecs: "stoppedFrames unconfirmedRank noRecipient notPresent noOrigin beforeOrigin afterEnd noTarget " +
			"scoreboardMissing",
		Succes: "published closedFrames",
		Neutres: "frames messages copies scoreMessages unrelated namedWithoutPoints outsideTree " +
			"scored scoreboardCompared scoreboardBehind treeShift botRecipient botTarget"},
	// Les rechargements (schema 126) : meme famille que les actions a points. La lecture arretee et les messages sans
	// joueur ou hors de l'axe sont ce que le calque n'a pas su poser ; `copies` est le double que le jeu ecrit.
	{Blocs: []string{"coverage.reloads."},
		Echecs:  "stoppedFrames withoutPlayer beforeOrigin afterEnd",
		Succes:  "read published closedFrames",
		Neutres: "frames copies"},
	// Les eliminations (schema 126) : les etats de `headshot` et de `perfect` sont des marques lues ; l'inconnu et ses
	// causes, les montees orphelines et les medailles sans pas sont des echecs. `perfectUnknown` est l'etat par defaut
	// (`perfect` n'est jamais faux) : un denominateur.
	{Blocs: []string{"coverage.eliminations."},
		Echecs: "headUnknown headNoCounter headAmbiguous headGuarded headOrphanRises " +
			"perfectAmbiguous perfectOrphans victimAmbiguous victimFeedAmbiguous",
		Succes:  "withVictim headYes headNo perfectYes victimFeed",
		Neutres: "eliminations perfectUnknown botEliminations victimPlaces"},
	// Les touches (schema 125) : une estimation. Les seuils de suffisance sont un reglage de l outil ; la lecture
	// arretee et les touches non posees sont ce que le calque n a pas su faire ; les unites sans piste et les touches
	// ou degats sur soi sont des faits du jeu, comptes a part.
	{Blocs: []string{"coverage.hits."},
		Echecs: "stoppedFrames vitalsUnread noShooter noVictim beforeOrigin afterEnd",
		Succes: "published sufficient damages damagesMeasured",
		// L arme de la touche et les touches hors des joueurs (decodeur v1.9.0) : mesures neuves sans grandeur jugee avant
		// elles, neutres (regle du 2026-11-29 de l en-tete) tant qu une decision datee ne les classe pas.
		Neutres: "frames messages weaponMessages hits damagesOffUnit selfHits selfDamages players damagesZero damagesZeroOffUnit damagesZeroOutOfAxis " +
			"weaponByEffect weaponByOwner weaponByLastShot botVictims offUnitVehicle offUnitObject " +
			"weaponNone weaponShotDisagrees offUnitOutOfAxis offUnitObjectNoCreation objectCreationsDesynced " +
			"offUnitPublished offUnitObjectKinded offUnitObjectTagged offUnitObjectNamed objectCreations",
		Telemetrie: "minCoverage maxDuplicates maxStoppedShare"},
	// Valeurs figees (schema 126) : `read` est ce qui est lu, `expected` le denominateur (manches retenues moins la
	// derniere), `playersWithout` et `discarded` ce que la lecture n'a pas su publier ; `statsGuarded.*` (une cle par
	// compteur nomme) compte les emissions impossibles que la garde ecarte, comme `statsWithheld`.
	{Blocs: []string{"coverage.score."},
		Echecs: "roundsContradicted/n roundsContradictedRecords statsWithheld statsGuarded.* " +
			"frozenRounds.playersWithout frozenRounds.discarded",
		Succes:  "points frozenRounds.read",
		Neutres: "rounds roundsWritten/n roundsUnplayed/n frozenRounds.expected roundsAdmittedByReset/n roundsAdmittedByShare/n"},
	{Blocs: []string{"coverage.seats."},
		Echecs: "bornesDifferees botsRelevesEnJeu chevauchements depassements entitesContestees entitesNonLiees " +
			"identitesHorsRoster imagesClesDouteuses placesEnTrop placesOuvertes " +
			"presencesParLesVies rameneesALaTaille sansEquipe sansPlace sansPresence tirsContestes trousDEntite",
		Succes: "botsSuccesseurs lus placesTirs presencesListees relaisBornes tirsParPlace",
		Neutres: "absencesTenuesParUnBot apparies arrivants botsRelevesALaTaille capacite entrees occupantsMax presencesCloses " +
			"reprisesEcrites sieges"},
	{Blocs: []string{"coverage.skullCarries."},
		Echecs:  "carrierAbsent noBridge open outOfWindow",
		Succes:  "carries closed",
		Neutres: "grabs trains"},
	{Blocs: []string{"coverage.stances."},
		Echecs: "desyncs dropped eventPacketsUnlocated forgottenBindings refusedNews " +
			"refusedNewFalseReads refusedNewLostCreations refusedNewUndecided " +
			"control.withHole control.innerHoles control.noTrack control.noPlayer " +
			"control.crouchCommand.afterHole control.crouchCommand.innerHoles control.crouchCommand.noPlayer " +
			"control.crouchCommand.noTrack control.crouchCommand.withHole control.jumpCommand.afterHole " +
			"control.jumpCommand.innerHoles control.jumpCommand.noPlayer control.jumpCommand.noTrack " +
			"control.jumpCommand.withHole",
		Succes: "intervals jumpsDerived lives reads records control.holds control.entries control.published control.intervals " +
			"control.crouchCommand.holds control.crouchCommand.intervals control.crouchCommand.published " +
			"control.jumpCommand.holds control.jumpCommand.intervals control.jumpCommand.published",
		Neutres: "byKind.* jumpEpisodes tracksTotal control.stepUs control.crouchCommand.gated control.crouchCommand.inVehicle " +
			"control.jumpCommand.gated control.jumpCommand.inVehicle",
		Telemetrie: "mapWidths/n"},
	{Blocs: []string{"coverage.t0Film."},
		Neutres: "burst marginMs moving tracks"},
	{Blocs: []string{"coverage.teams."},
		Echecs:  "contradiction divergences rejected tracksSlotAmbiguous unread",
		Succes:  "accord film tracksNamed",
		Neutres: "noTeam records silence tracks"},
	{Blocs: []string{"coverage.tracks."},
		Echecs: "gapMs gaps horsEmprise refusedMinPoints refusedPoints slotsDesarmes " +
			"lifeEnds.unread lifeEnds.open lifeEnds.deletionsUnproven noWorld aimOnlyBeforeOrigin aimOnlyNoLife " +
			"endCauses.unknown endCauses.deathsWithoutLife",
		Succes: "published publishedPoints lifeEnds.released lifeEnds.deleted fullRateSamples fullRateAimSamples " +
			"fullRateAimOnlySamples",
		Neutres: "avantCreation slotsArmes viesAvantPremiereCreation lifeEnds.retaken lifeEnds.filmEnd bodiesWithoutPosition " +
			"endCauses.killed endCauses.died endCauses.filmEnd endCauses.left endCauses.roundEnd endCauses.unknownNoCounter",
		Telemetrie: "minPoints"},
	// Les calques du schema 127 (decodeur v1.6.0), meme grille que les rechargements : la lecture arretee, l'instant hors de
	// l'axe, le joueur ou la piste absents sont ce que le calque n'a pas su poser ; `read`, `published` et les trames
	// fermees sont ce qui est lu ; `frames`, `copies` (le double que le jeu ecrit) et les fusions sont des populations.
	{Blocs: []string{"coverage.ammoReads."},
		Echecs:  "afterEnd beforeOrigin noTrack",
		Succes:  "read",
		Neutres: "empty unchanged fromDelta fromKeyframe"},
	{Blocs: []string{"coverage.announcements."},
		Echecs:  "afterEnd beforeOrigin stoppedFrames",
		Succes:  "published read closedFrames",
		Neutres: "frames merged"},
	// L'apparence : `raw` est un bloc dont la tete ne se lit pas (publie entier, opaque) et `unloaded` une apparence jamais
	// chargee ; `changed`, `distinct` et `packets` decrivent le film.
	{Blocs: []string{"coverage.appearance."},
		Echecs:  "noXUID raw refused unloaded unmatched",
		Succes:  "pairs",
		Neutres: "changed distinct packets"},
	// Les repliques : `unnamed` est une replique sans nom court prouve (builds hors HI_1_12_0 et HI_1_13_0), comme
	// `medals.unknownName`.
	{Blocs: []string{"coverage.chatter."},
		Echecs:  "afterEnd beforeOrigin stoppedFrames withoutPlayer unnamed",
		Succes:  "published read named closedFrames bySpeaker",
		Neutres: "frames bots"},
	// Les places de controle : un tir rendu par le siege du roster est le repli `repli_tireur_par_le_siege_de_la_place`, un
	// tir que personne ne tient garde l'index du record ; les liaisons contestees ou contredites sont des echecs.
	{Blocs: []string{"coverage.controlPlaces."},
		Echecs:  "unitContradicted contested shotsBySeat shotsUnheld burstsBySeat burstsUnheld",
		Succes:  "bindings players shotsByPlace burstsByPlace",
		Neutres: "multiPlace handovers returns"},
	{Blocs: []string{"coverage.drawnWeapons."},
		Echecs:  "afterEnd beforeOrigin noTrack slotUnbound",
		Succes:  "published read",
		Neutres: "duplicates"},
	{Blocs: []string{"coverage.gestures."},
		Echecs:  "afterEnd beforeOrigin stoppedFrames withoutPlayer",
		Succes:  "published read closedFrames",
		Neutres: "frames copies gated"},
	{Blocs: []string{"coverage.vitals."},
		Echecs:  "afterDeath afterEnd beforeOrigin noTrack",
		Succes:  "published read births",
		Neutres: "ramp unchanged deaths"},
	{Blocs: []string{"coverage.carriedEquipment."},
		Echecs:  "ambiguousCost conflicting noCatalog noGlobalId noIdentity riftEndsUnread teleportsWithoutPose trackedEffectsAmbiguous trackedEffectsUnlinked trackedUnpositioned unpositioned unresolved",
		Succes:  "attached energyReads positionedByCarrier positionedByObject published riftEndsRead riftPoses trackedEffectEnds trackedEffects trackedEnds trackedObjects trackedPositioned uses withCost",
		Neutres: "beforeOrigin created endedBeforeOrigin grenades readsBeforeOrigin"},
	{Blocs: []string{"coverage.knockbacks."},
		Echecs:  "noIdentity unpaired withoutAuthor withoutImpulse",
		Succes:  "paired published read104 read105",
		Neutres: "beforeOrigin"},
	{Blocs: []string{"coverage.translocations."},
		Echecs:  "unpublished",
		Succes:  "events positioned published",
		Neutres: "beforeOrigin"},
	{Blocs: []string{"coverage.vehicles."},
		Echecs: "ambiguous cycleMissing deathsTailDesync deathsUnmatched " +
			"echantillonsAuTraversDUnSilence echantillonsHorsEmprise endUnknown familyUnknown keyframesEmptiedAtOnce " +
			"noPosition samplesAfterEnd shotsAmbiguous shotsNoRide shotsUnplaced " +
			"silencesNonTranches spawnsHorsEmprise turretCarrierBirthMismatch " +
			"turretRidesAlreadyAboard turretRidesDropped " +
			"turretRidesOutOfWindow turretParentUnknown unknownChassis.*",
		Succes: "aimReads aimSamples cycleGaps cycles deathsMatched deathsRead endDestroyed " +
			"familyResolved lives published rides ridesNamed ridesRead ridesWithAim ridesWithSeat " +
			"samples shots shotsByUnit shotsVehicleWeapon turretRides turrets turretsOnCarrier turretsByRead " +
			"variants vehiclesRidden withChassis withHeading withSpawn",
		Neutres: "aimRideFrames cycleLocations endFilmEnd endsPastEmptiedKeyframe merged ridesProximity shotsByUnitNoRide " +
			"shotsOnCarrier"},
	// Les destructions de vehicule : un denominateur (`destroyed`) et deux partitions. Le
	// destructeur nomme (`byHuman`, `byBot`) et la cause lue (`cause`) sont des succes ; un destructeur
	// absent, hors roster ou ambigu, une cause inconnue ou absente et une victime sans joueur nommable sont des
	// echecs ; la population (`destroyed`, `pieces`), le total des occupants tues et les morts de nettoyage
	// ecartees sont neutres.
	{Blocs: []string{"coverage.vehicles.destructions."},
		Echecs:  "causeAbsent causeUnresolved killedNoIdentity killerAbsent killerAmbiguous killerOutOfRoster",
		Succes:  "byBot byHuman cause killed occupant published",
		Neutres: "destroyed killedCleanup killedOccupants pieces"},
	{Blocs: []string{"coverage.vipCrown."},
		Echecs:  "noBridge open outOfWindow",
		Succes:  "closed periods",
		Neutres: "closedByDeath closedBySelection selections"},
	{Blocs: []string{"coverage.weaponChanges."},
		Succes:  "decoded published",
		Neutres: "beforeOrigin dropped restated swapped taken unarmedGrants"},
	// Les options de la variante (decodeur v1.7.0) : un hachage lu et nomme est une lecture, un hachage sans nom ce que
	// la table des noms ne couvre pas.
	{Blocs: []string{"coverage.rules.options."},
		Succes:  "read named",
		Neutres: "unnamed"},
	{Blocs: []string{"coverage.zones."},
		Echecs: "ambiguousZone capturerElectionDisagreed noPosition ownerUnpaired ownerVoteDisagreed unknownOwner unpaired lettersUnmatched",
		Succes: "attributed capturerNamed gaugePoints letters ownerAgreed ownerNamed paired spans " +
			"markers lettersRead lettersAgreed",
		Neutres: "captures catalog hillPeriods outside ownerChecked slots"},
	{Blocs: []string{racineAssaut},
		Echecs: "armingsAmbiguous armingsNoBridge armingsNoCarrier armingsNoClock periodsNoBridge " +
			"periodsOpen",
		Succes: "armingsAttributed killsOnCarrier",
		Neutres: "armings armingsByActiveCarry armingsByDrop detonations kills periods " +
			"periodsByDeath players"},
}

// polaritesHeritees — LES FEUILLES QUE LA FORME COURANTE NE PORTE PLUS, et que portent encore les
// artefacts de REFERENCE d'un gate (cuits a un schema anterieur). Leur disparition est attendue :
// la classer evite qu'elle sorte en perte. Chaque entree dit quand et pourquoi elle est partie ;
// le ratchet refuse qu'une feuille heritee figure aussi dans la forme courante.
//
//   - `vehicles.ridesFromEvent` / `ridesMixed` / `ridesFromGap` : ventilation des episodes par
//     PRECISION, retiree au schema 67 (5.10.6, l'occupation est LUE, `ridesRead` /
//     `ridesProximity`). Mesure 2026-09-28 : 63 artefacts du parc local la portent.
//   - `vehicles.turretRidesNotRideable` : refus « porteur non pilotable », nul depuis le schema 69
//     (lot M7b, branche retiree), champ retire au schema 77 (2026-10-02, chantier Falcon de
//     Behemoth). Tout artefact 69 a 76 le porte, a 0.
var polaritesHeritees = []blocPolarites{
	{Blocs: []string{"coverage.vehicles."},
		Neutres: "ridesFromEvent ridesMixed ridesFromGap turretRidesNotRideable"},
}
