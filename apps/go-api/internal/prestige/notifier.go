package prestige

import "context"

// notifier.go — port des notifications de Prestige. Le module dit ce qui s'est produit à
// l'évaluation d'après-sync ; l'émission (catégorie, route, textes, dédoublonnage) vit chez
// l'appelant, derrière ce port.

// ObjectiveEvent : un objectif LevelUp vient d'être réussi.
type ObjectiveEvent struct {
	ChallengeID string
	Label       string // libellé stocké de l'objectif
	PP          int    // points de prestige crédités
}

// ArcEvent : le dernier objectif d'un arc vient d'être réussi, l'arc est terminé.
type ArcEvent struct {
	ArcID string
	Title string // titre stocké de l'arc
	PP    int    // bonus crédité pour l'arc
}

// LevelEvent : le niveau de prestige du joueur a monté pendant l'évaluation.
type LevelEvent struct {
	From    int // indice du niveau avant l'évaluation
	To      int // indice du niveau après
	TotalPP int // total de points après
}

// SquadCredit : les points d'un objectif d'escouade réussi viennent d'être versés à un membre. LevelFrom et
// LevelTo sont les indices de niveau du membre avant et après le versement (-1 : niveau non lu).
type SquadCredit struct {
	UserID string
	// Xuid est le xuid du membre tel que l'escouade le range (vide : membre sans xuid connu) ; c'est la clé qui
	// retrouve son profil, UserID n'est pas un nom de dossier joueur.
	Xuid             string
	SquadChallengeID string
	PP               int // points versés : base plus bonus de série écrit
	LevelFrom        int
	LevelTo          int
	TotalPP          int // total de points du membre après le versement
}

// MemberNotifier est la part optionnelle d'un Notifier qui annonce le niveau gagné par un AUTRE membre que le
// joueur synchronisé, crédité par l'évaluation d'escouade.
type MemberNotifier interface {
	MemberLevelGained(ctx context.Context, userID, xuid string, e LevelEvent)
}

// Notifier reçoit les événements de l'évaluation d'après-sync. Les implémentations sont
// best-effort : elles journalisent leurs échecs et ne les remontent pas.
type Notifier interface {
	ObjectiveSucceeded(ctx context.Context, e ObjectiveEvent)
	ArcCompleted(ctx context.Context, e ArcEvent)
	LevelGained(ctx context.Context, e LevelEvent)
}
