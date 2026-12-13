# ADR 0038 — Token pooling is opt-in, per player

Status: accepted (2026-10-16)

## Context

The sync runs on a pool of Microsoft tokens (`internal/platform/auth/pool`). Every endpoint the
sync client uses is acquired in `PolicyAnyPublic`, a round-robin over all tokens, so the per-account
rate limit Microsoft applies is multiplied by the pool size. Until now every player who connected
an account joined the pool, and the privacy policy said the token was used "solely to query the
official Halo API on your behalf" — which the pool contradicted: a sync request for one player
could run on another player's token.

## Decision

1. **A token enters the public round-robin only on a recorded consent.** The decision lives in the
   player's own token file (`auth.UserTokens.PoolSharing`: granted, decided_at, basis), next to the
   credential it governs. No decision means no pooling. `Discovery` is the only production
   producer of `CredentialSource` and sets `PoolExcluded` unless `SharesWithPool()`.
2. **A withheld token still serves its owner.** The slot exists; `PolicyAnyPublic` skips it
   (`slot.sharedLeaseData`), `PolicyPinnedPlayer` still reaches it. `Pool.IsWithheld` tells
   callers; `Pool.SetShared` applies a change at once, the 15-minute rescan being the safety net.
3. **Reciprocity.** A sync run for a player who withholds their token uses only that token
   (`PooledHaloClient.WithOwner`, `acquire`), at that token's own rate; the Halo 5 live sync does
   not fall back to the pool for them. Refusing costs speed, never access. Not covered, by
   design: the live-presence match poller and CLI operations, which have no owning player.
4. **The choice is asked, not defaulted.** `bootstrap.pool_sharing` is `undecided` until the
   connected user decides; the shell banner offers two equal buttons, none preselected
   (`PoolSharingBanner`). Withdrawal is in Settings, Sync tab (`PUT /me/pool-sharing`).
5. **Pre-existing players are grandfathered, explicitly.** `levelup pool-sharing grandfather`
   records `basis = grandfathered_explicit` for the players the operator names (`--players`, or
   `--all` deliberately) who have a token and no decision, only for
   agreements collected outside the application, and never overwrites a decision.
6. **The texts follow the behaviour.** Privacy policy section "Token pooling", the new terms page
   (`/terms`) and the consent texts (`features/settings/poolSharingText.ts`) say the same thing;
   a test pins the shared section and its key claims.

## Consequences

- `Upsert` merge-preserves `PoolSharing` like the refresh token: a partial write must not erase a
  consent. Only `SetPoolSharing` changes it, including to withdraw.
- If every token is withheld, `PolicyAnyPublic` returns `ErrNoHealthySlot`; owners' own syncs keep
  working through their pinned token, but profiles followed without a connected account are no
  longer synced at all, and neither are the live reads of pages. This is accepted: refusing to
  share limits what the instance can do. The terms say so.
- For a withheld owner, an unavailable own token (429 cooldown, refresh) surfaces as
  `ErrNoHealthySlot`: that token is their whole pool, so `historyretry` waits and replays instead
  of ending the pass.
- Consent changes from the application reach the pool by xuid (`Pool.SetShared`), the only
  identity key (ADR 0035): the account's gamertag may differ from the profile's.
- Withdrawing from the pool does not delete the token: it is still the player's own credential.
- Microsoft sees pool requests as coming from the owning account. The terms say so.

## Amendment (2026-12-06): the presence-tracking account needs the same consent

The account whose token the presence tracker uses (it queries the presence of every followed player with that token) is chosen only if its recorded consent is granted, and that consent is read again at every server start (and, since the 2026-12-08 amendment below, at every token refresh), so a withdrawal takes effect at the next check and the stored tracker state of a non-consenting account is erased. The account is found by its xuid, never by gamertag. The Device Code Flow of the watcher (`POST /watcher/auth/start`) follows the same rule: once the account is known, it becomes the tracker only if its consent is recorded and not withdrawn; otherwise nothing is written, the daemon is not updated, the attempt fails with `pool_consent_required` and a message that says where to give the consent (Settings, Synchronization tab).

## Amendment (2026-12-08): the tracker's consent is read again at every token refresh

The 2026-12-06 amendment read the tracker account's consent only at server start, so a withdrawal took effect at the next start and the token kept serving until then. This amendment replaces that limit:

- **At every check of the tracker refresh loop** (before any use of the token, so before both the OAuth refresh and the XSTS acquisition) the consent is read again from the account's own token file (`MultiUserTokenStore.PoolConsent`, by xuid). Withdrawn or never decided: the token is not used, the loop stops by itself, the owner of the loop is told once (`RefreshLoop.WithConsentLost`; the server stops the presence daemon) and the log says that the consent was withdrawn or is missing. The stored tracker state (`watcher_tokens.json`) is erased at once, when the withdrawal is proven (never on an unreadable file); the account's own token file is untouched. A start erases it too if the loop never ran.
- **A read failure is not a refusal.** A token file that cannot be read (I/O error, corrupt JSON, sealed file) means the consent is neither proven nor withdrawn: the token is not used for that check, the error is logged with its cause, the loop keeps running and the next check reads again. At server start, an unreadable store disables the tracker for that start and leaves the stored tracker state untouched; only a proven refusal (file absent, no decision, or decision withdrawn) erases it.
- **`EnsureWatcherAccessToken` checks the consent itself** and returns `ErrPoolConsentMissing` without using any token, including the still-valid access token of the tracker state, when the account has no granted consent. Callers no longer have to assume it.
- **Distinct log causes** at start: a connected account without consent ("pooling consent missing") is no longer reported as expired tokens, and no connected account at all is a third message.

- **Effect of a new consent.** A consent given again after a withdrawal does not restart the tracking: the loop and the daemon stay stopped until the next server start. A token the daemon already holds keeps serving until the next check (at most the loop interval); when the file is unreadable the token is no longer refreshed, but the XSTS in memory serves until it expires.

Unchanged: the account is always found by xuid, never by gamertag; no decision still means refusal; the Device Code Flow rule of the 2026-12-06 amendment stands.
