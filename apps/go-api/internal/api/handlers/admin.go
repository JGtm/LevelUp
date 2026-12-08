// Package handlers — admin.go : endpoints d'administration (utilisateurs + invitations).
//
// GET    /admin/users          → liste des utilisateurs
// DELETE /admin/users/{username} → suppression d'un utilisateur
// PATCH  /admin/users/{username}/role → changer le rôle
// PATCH  /admin/users/{username}/password → reset mot de passe
// GET    /admin/invites        → liste des invitations
// POST   /admin/invites        → générer une invitation
// DELETE /admin/invites/{code}  → révoquer une invitation
//
// MIGRÉ vers Huma (Phase 3b) : Mount crée humacore.NewAPI(r) sur le sous-routeur
// /admin (middleware RequireAuth/RequireAdmin hérités) et enregistre les 7 routes
// via huma.*. Logique métier inchangée (userstore.Store + InviteStore), seul le
// wrapping HTTP change. Les chemins relatifs sont identiques aux routes chi
// d'origine (montées sous /admin par server.go).
package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"

	"levelup/go-api/internal/api/humacore"
	"levelup/go-api/internal/api/middleware"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/platform/session"
	"levelup/go-api/internal/platform/userstore"
)

// Noms d'acteur de repli quand la session ne porte pas de nom d'utilisateur.
const (
	inviteCreatorFallback = "admin"
	unknownActor          = "unknown"
)

// AdminHandler gère les endpoints d'administration.
type AdminHandler struct {
	users    *userstore.Store
	invites  *userstore.InviteStore
	sessions *session.Store
}

// WithSessions branche le magasin de sessions : réinitialiser le mot de passe d'un compte
// ferme alors ses sessions ouvertes (revokeTargetSessions). Sans magasin, rien n'est fermé.
func (h *AdminHandler) WithSessions(store *session.Store) *AdminHandler {
	h.sessions = store
	return h
}

// NewAdminHandler crée un AdminHandler.
func NewAdminHandler(users *userstore.Store, invites *userstore.InviteStore) *AdminHandler {
	return &AdminHandler{users: users, invites: invites}
}

// Mount enregistre les 7 routes via Huma sur le sous-routeur chi (préfixe /admin
// + middleware RequireAuth/RequireAdmin hérités). Le body POST /invites est
// OPTIONNEL (MarkRequestBodyOptional) — corps absent → défaut 7 jours.
func (h *AdminHandler) Mount(r chi.Router, opts ...humacore.MountOption) {
	api := humacore.NewAPI(r, opts...)
	huma.Get(api, "/users", h.handleListUsers, humacore.Op("listAdminUsers", "Liste des utilisateurs (auth admin requis)", "admin"))
	huma.Delete(api, "/users/{username}", h.handleDeleteUser, humacore.Op("deleteAdminUser", "Supprime un compte utilisateur", "admin"))
	huma.Patch(api, "/users/{username}/role", h.handleChangeRole, humacore.Op("patchAdminUserRole", "Modifie le rôle d'un utilisateur (admin/user)", "admin"))
	huma.Patch(api, "/users/{username}/password", h.handleResetPassword, humacore.Op("patchAdminUserPassword", "Reset password d'un utilisateur", "admin"))
	huma.Get(api, "/invites", h.handleListInvites, humacore.Op("listAdminInvites", "Liste des invitations admin (auth admin requis)", "admin"))
	huma.Post(api, "/invites", h.handleGenerateInvite, humacore.Op("createAdminInvite", "Crée une invitation", "admin"),
		humacore.DefaultStatus(http.StatusCreated))
	humacore.MarkRequestBodyOptional(api, http.MethodPost, "/invites")
	huma.Delete(api, "/invites/{code}", h.handleRevokeInvite, humacore.Op("deleteAdminInvite", "Révoque une invitation", "admin"))
}

// ─── Inputs/Outputs Huma ─────────────────────────────────────────────────────

// adminUsernameInput : path param {username}.
type adminUsernameInput struct {
	Username string `path:"username"`
}

// adminUsernameBodyInput : {username} + body brut (décodage maison → 400
// invalid_body si JSON malformé, contrat préservé des PATCH role/password).
type adminUsernameBodyInput struct {
	Username string `path:"username"`
	RawBody  []byte
}

// adminCodeInput : path param {code}.
type adminCodeInput struct {
	Code string `path:"code"`
}

// adminGenerateInviteInput : body OPTIONNEL (RawBody + MarkRequestBodyOptional)
// — décodage best-effort, défaut 7 jours si absent ou malformé.
type adminGenerateInviteInput struct {
	RawBody []byte
}

type adminListUsersOutput struct {
	Body []domain.AdminUserSummary
}
type adminListInvitesOutput struct {
	Body []domain.AdminInviteSummary
}

// adminGenerateInviteOutput : 201 Created (statut posé par humacore.DefaultStatus
// au montage — source unique, runtime ET document).
type adminGenerateInviteOutput struct {
	Body *domain.InviteCode
}

// adminNoContent : réponse 204 sans corps.
type adminNoContent struct {
	Status int
}

// ─── Endpoints ───────────────────────────────────────────────────────────────

// handleListUsers retourne la liste des utilisateurs.
// GET /admin/users
func (h *AdminHandler) handleListUsers(ctx context.Context, _ *struct{}) (*adminListUsersOutput, error) {
	users, err := h.users.List()
	if err != nil {
		return nil, humacore.NewError(http.StatusInternalServerError, "list_error", "erreur de récupération")
	}
	return &adminListUsersOutput{Body: users}, nil
}

// handleDeleteUser supprime un utilisateur.
// DELETE /admin/users/{username}
func (h *AdminHandler) handleDeleteUser(ctx context.Context, in *adminUsernameInput) (*adminNoContent, error) {
	if err := h.users.Delete(in.Username); err != nil {
		if errors.Is(err, userstore.ErrLastAdmin) {
			return nil, errLastAdmin(ctx, in.Username)
		}
		if errors.Is(err, userstore.ErrUserNotFound) {
			return nil, humacore.NewError(http.StatusNotFound, "not_found", "utilisateur introuvable")
		}
		slog.ErrorContext(ctx, "admin: erreur delete user", "target", in.Username, "err", err)
		return nil, humacore.NewError(http.StatusInternalServerError, "delete_error", "erreur de suppression")
	}
	slog.Info("admin: utilisateur supprimé", "target", in.Username, "by", adminUsername(ctx))
	return &adminNoContent{Status: http.StatusNoContent}, nil
}

// handleChangeRole modifie le rôle d'un utilisateur.
// PATCH /admin/users/{username}/role
func (h *AdminHandler) handleChangeRole(ctx context.Context, in *adminUsernameBodyInput) (*adminNoContent, error) {
	var body struct {
		Role domain.UserRole `json:"role"`
	}
	if err := json.Unmarshal(in.RawBody, &body); err != nil {
		return nil, humacore.NewError(http.StatusBadRequest, "invalid_body", "corps de requête invalide")
	}
	if body.Role != domain.RoleAdmin && body.Role != domain.RoleUser {
		return nil, humacore.NewError(http.StatusBadRequest, "invalid_role", "rôle invalide (admin ou user)")
	}
	if err := h.users.SetRole(in.Username, body.Role); err != nil {
		if errors.Is(err, userstore.ErrLastAdmin) {
			return nil, errLastAdmin(ctx, in.Username)
		}
		if errors.Is(err, userstore.ErrUserNotFound) {
			return nil, humacore.NewError(http.StatusNotFound, "not_found", "utilisateur introuvable")
		}
		slog.ErrorContext(ctx, "admin: erreur change role", "target", in.Username, "role", body.Role, "err", err)
		return nil, humacore.NewError(http.StatusInternalServerError, "role_error", "erreur de modification")
	}
	slog.Info("admin: rôle modifié", "target", in.Username, "role", body.Role, "by", adminUsername(ctx))
	return &adminNoContent{Status: http.StatusNoContent}, nil
}

// handleResetPassword réinitialise le mot de passe d'un utilisateur.
// PATCH /admin/users/{username}/password
func (h *AdminHandler) handleResetPassword(ctx context.Context, in *adminUsernameBodyInput) (*adminNoContent, error) {
	var body struct {
		NewPassword string `json:"new_password"`
	}
	if err := json.Unmarshal(in.RawBody, &body); err != nil {
		return nil, humacore.NewError(http.StatusBadRequest, "invalid_body", "corps de requête invalide")
	}
	if err := h.users.ResetPassword(in.Username, body.NewPassword); err != nil {
		if errors.Is(err, userstore.ErrUserNotFound) {
			return nil, humacore.NewError(http.StatusNotFound, "not_found", "utilisateur introuvable")
		}
		if code, ok := credentialPolicyCode(err); ok {
			return nil, humacore.NewErrorFrom(ctx, http.StatusBadRequest, code, err)
		}
		slog.ErrorContext(ctx, "admin: erreur reset password", "target", in.Username, "err", err)
		return nil, humacore.NewError(http.StatusInternalServerError, "reset_error", "erreur de réinitialisation")
	}
	h.revokeTargetSessions(ctx, in.Username)
	slog.Info("admin: mot de passe réinitialisé", "target", in.Username, "by", adminUsername(ctx))
	return &adminNoContent{Status: http.StatusNoContent}, nil
}

// handleListInvites retourne la liste des invitations.
// GET /admin/invites
func (h *AdminHandler) handleListInvites(ctx context.Context, _ *struct{}) (*adminListInvitesOutput, error) {
	invites, err := h.invites.List()
	if err != nil {
		return nil, humacore.NewError(http.StatusInternalServerError, "list_error", "erreur de récupération")
	}
	return &adminListInvitesOutput{Body: invites}, nil
}

// handleGenerateInvite crée un nouveau code d'invitation.
// POST /admin/invites — body optionnel {expires_in_days?}.
func (h *AdminHandler) handleGenerateInvite(ctx context.Context, in *adminGenerateInviteInput) (*adminGenerateInviteOutput, error) {
	var body struct {
		ExpiresInDays int `json:"expires_in_days"`
	}
	if err := json.Unmarshal(in.RawBody, &body); err != nil {
		// Body optionnel — défaut 7 jours.
		body.ExpiresInDays = 7
	}
	if body.ExpiresInDays <= 0 {
		body.ExpiresInDays = 7
	}

	// Récupérer le username de l'admin depuis la session.
	sess := getSessionFromContext(ctx)
	createdBy := inviteCreatorFallback
	if sess != nil && sess.Username != nil {
		createdBy = *sess.Username
	}

	// Invitation SANS groupe : elle crée le compte de l'invité sur instance
	// verrouillée et lui donne le droit de créer SON profil joueur (D3). L'invité
	// ne rejoint aucun groupe et ne voit que lui-même.
	invite, err := h.invites.Generate(createdBy, body.ExpiresInDays, "")
	if err != nil {
		slog.ErrorContext(ctx, "admin: erreur generate invite", "by", createdBy, "err", err)
		return nil, humacore.NewError(http.StatusInternalServerError, "generate_error", "erreur de génération")
	}
	invite.JoinURL = domain.InviteJoinURL(invite.Code)
	slog.InfoContext(ctx, "admin: invitation générée", "by", createdBy, "expires_in_days", body.ExpiresInDays)
	return &adminGenerateInviteOutput{Body: invite}, nil
}

// handleRevokeInvite révoque un code d'invitation.
// DELETE /admin/invites/{code}
func (h *AdminHandler) handleRevokeInvite(ctx context.Context, in *adminCodeInput) (*adminNoContent, error) {
	if err := h.invites.Revoke(in.Code); err != nil {
		if errors.Is(err, userstore.ErrInviteNotFound) {
			return nil, humacore.NewError(http.StatusNotFound, "not_found", "invitation introuvable")
		}
		slog.ErrorContext(ctx, "admin: erreur revoke invite", "err", err)
		return nil, humacore.NewError(http.StatusInternalServerError, "revoke_error", "erreur de révocation")
	}
	slog.InfoContext(ctx, "admin: invitation révoquée", "by", adminUsername(ctx))
	return &adminNoContent{Status: http.StatusNoContent}, nil
}

// getSessionFromContext est un helper pour accéder à la session depuis le contexte.
func getSessionFromContext(ctx context.Context) *domain.SessionData {
	return middleware.GetSession(ctx)
}

// adminUsername extrait le username admin depuis la session du contexte.
func adminUsername(ctx context.Context) string {
	sess := getSessionFromContext(ctx)
	if sess != nil && sess.Username != nil {
		return *sess.Username
	}
	return unknownActor
}

// errLastAdmin : 409 last_admin, l'instance garde toujours un administrateur.
func errLastAdmin(ctx context.Context, target string) error {
	slog.WarnContext(ctx, "admin: refus, dernier administrateur", "target", target, "by", adminUsername(ctx))
	return humacore.NewError(http.StatusConflict, "last_admin", "the last administrator cannot be removed or demoted")
}
