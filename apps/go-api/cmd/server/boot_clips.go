// boot_clips.go — relie la file des clips des temps forts (service/clips) au contexte et au groupe d'attente du serveur,
// et reprend à l'ouverture les clips en file et le rendu qu'un arrêt a interrompu. La tâche est déclarée au SEUL profil
// desktop (taskClipRender, ADR 0044 D-5) : un clip se rend avec la carte graphique, le jeu installé et la scène 3D de
// l'utilisateur, jamais sur un serveur hébergé, en démo ni en développement.
//
// ORDRE : après `launchGameWatch` et `bindReplayRegen` (main.go). La porte du mode jeu doit être armée (premier relevé du
// jeu fait) avant que la file donne un clip : une file reprise avant elle rendrait pendant une partie déjà lancée.
package main

import "log/slog"

// bindClips relie la file des clips et reprend ce qui était en vol. Sans la capacité RenderClips, sans registre ou sous un
// profil qui coupe la tâche, rien n'est relié : la file reste non reliée et aucune route n'est montée.
func bindClips(st *bootState) {
	if !st.cfg.Capabilities.RenderClips || st.reg == nil || st.boot == nil || st.boot.isCut(taskClipRender) {
		return
	}
	var syncRunning func() bool // sans suivi, aucun cycle de synchronisation à qui céder la place
	if st.watcherDaemon != nil {
		syncRunning = st.watcherDaemon.SyncRunning
	}
	st.reg.BindClips(st.schedulerCtx, &st.schedulerWG, syncRunning)
	slog.InfoContext(st.ctx, "clips: file des clips reliée")
}
