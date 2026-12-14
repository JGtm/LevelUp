package notifications

import (
	"sort"
	"time"
)

// budget.go — le plafond de notifications par synchronisation d'un joueur : la décision (qui passe, qui
// est rangé sans bruit) vit ici, en fonctions pures ; syncscope.go l'applique à la fin de chaque
// synchronisation.
//
// Règle : au plus MaxNotificationsPerSync notifications par synchronisation, choisies par ordre
// d'importance (syncPriorityOrder). Les autres sont rangées dans la liste du joueur comme déjà lues (ni
// pastille, ni toast, ni envoi natif ou externe) et une seule ligne de synthèse « N autres nouveautés »
// ouvre le journal du Parcours. Une catégorie du plafond est soit classée, soit exemptée : le test
// TestChaqueCategorieAUneRegleDePlafond refuse une catégorie sans règle.

// MaxNotificationsPerSync est le nombre de notifications de nouveauté qu'une synchronisation d'un joueur
// peut afficher. Constante, ni réglage ni interrupteur.
const MaxNotificationsPerSync = 3

// syncPriorityOrder range les catégories soumises au plafond, de la plus importante à la moins
// importante : niveau de prestige, arc, objectif LevelUp, rang de carrière, palier de classement,
// record personnel, puis le reste (jalons et citations, séries, défis, médailles, rivaux, conseils du
// coach), la fin de synchronisation en dernier. Les trois dernières ne sont plus émises : elles restent
// classées pour que les notifications déjà stockées aient un rang.
var syncPriorityOrder = []Category{
	CategoryPrestigeLevelGained,
	CategoryArcCompleted,
	CategoryLevelUpObjectiveSucceeded,
	CategoryCareerRank,
	CategorySkillTier,
	CategoryPersonalRecord,
	CategoryMilestoneUnlocked,
	CategoryCitationMastery,
	CategoryBattlepassCompleted,
	CategoryCitationTier,
	CategoryStreakMilestone,
	CategoryThresholdCrossed,
	CategoryChallengeCompleted,
	CategoryMedalFirstEarned,
	CategoryRivalEncounter,
	CategoryChallengeAdded,
	CategoryTitleReady,
	CategoryRecordNearMiss,
	CategoryMilestoneNearMiss,
	CategoryLUSRTierApproach,
	CategoryComebackWelcome,
	CategoryTrendConsolidate,
	CategoryCombatPattern,
	CategoryMatchSynced,
	CategoryObjectiveCompleted,
	CategoryObjectiveAssigned,
	CategorySeasonPassLevel,
}

// syncExemptCategories : catégories qui ne comptent PAS dans le plafond et partent toujours tout de
// suite. Ce ne sont pas des nouveautés de fin de match : le joueur les a lui-même déclenchées, un tiers
// les a provoquées, ou elles exigent une action de sa part.
//   - sync_error, data_health_warning : une panne à traiter ; la retenir cacherait l'urgence.
//   - app_release : une nouvelle version de l'application, sans rapport avec les matchs.
//   - friend_added, friend_sync_completed : conséquences d'un geste du joueur (ajouter un ami, lancer
//     la synchronisation d'un ami).
//   - media_added, media_liked : l'action d'un autre joueur sur un média, hors de toute synchronisation.
//   - sync_digest : la ligne de synthèse elle-même.
var syncExemptCategories = []Category{
	CategorySyncError,
	CategoryDataHealthWarning,
	CategoryAppRelease,
	CategoryFriendAdded,
	CategoryFriendSyncCompleted,
	CategoryMediaAdded,
	CategoryMediaLiked,
	CategorySyncDigest,
}

var (
	syncPriorityRank = indexCategories(syncPriorityOrder)
	syncExemptSet    = indexCategories(syncExemptCategories)
)

func indexCategories(cs []Category) map[Category]int {
	m := make(map[Category]int, len(cs))
	for i, c := range cs {
		m[c] = i
	}
	return m
}

// SyncPriority rend le rang d'importance d'une catégorie (0 = la plus importante) ; faux si elle est
// exemptée du plafond ou sans règle.
func SyncPriority(c Category) (int, bool) {
	r, ok := syncPriorityRank[c]
	return r, ok
}

// IsSyncExempt dit si la catégorie échappe au plafond (liste nommée : syncExemptCategories).
func IsSyncExempt(c Category) bool {
	_, ok := syncExemptSet[c]
	return ok
}

// StagedEmit est une émission retenue pendant une synchronisation. Window > 0 : émission coalescée.
type StagedEmit struct {
	Input  EmitInput
	Window time.Duration
	At     time.Time // instant de la mise en file (âge d'un lot retenu)
}

// SelectForSync départage les émissions d'une synchronisation : les max plus importantes sont affichées,
// les autres rangées. Les deux listes sont dans l'ordre d'importance ; à importance égale, l'ordre
// d'arrivée est conservé. Une catégorie sans rang passe en dernier. items n'est pas modifié.
func SelectForSync(items []StagedEmit, max int) (shown, absorbed []StagedEmit) {
	ordered := append([]StagedEmit(nil), items...)
	rank := func(s StagedEmit) int {
		if r, ok := syncPriorityRank[s.Input.Category]; ok {
			return r
		}
		return len(syncPriorityOrder)
	}
	sort.SliceStable(ordered, func(i, j int) bool { return rank(ordered[i]) < rank(ordered[j]) })
	if max < 0 {
		max = 0
	}
	if len(ordered) <= max {
		return ordered, nil
	}
	return ordered[:max], ordered[max:]
}
