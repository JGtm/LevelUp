//! La coquille face aux reglages du serveur (lot L21.c) : ce que `levelup_desktop::shell_settings::ShellState`
//! decide (la croix, l'icone de la zone de notification, le menu), execute sur la vraie fenetre. Les decisions
//! sont testees dans la bibliotheque ; ici ne reste que ce qui touche tauri.

use std::sync::Arc;
use std::sync::atomic::Ordering;

use levelup_desktop::autostart::{self, AutostartOutcome};
use levelup_desktop::launch::{self, InitialWindow};
use levelup_desktop::logfile::LogSink;
use levelup_desktop::screen::Screen;
use levelup_desktop::server_state::ServerState;
use levelup_desktop::shell_settings::{
    CloseAction, ExitDecision, ShellAction, ShellSettings, ShellState, TrayChange, TrayCommand, WindowChange,
};
use tauri::{AppHandle, Manager, WebviewWindow};
use tauri_plugin_window_state::{StateFlags, WindowExt};

use crate::autostart_tauri::PluginAutostart;
use crate::{MAIN_WINDOW, Shell, begin_close, focus_main, report, tray_tauri, window_tauri};

/// Ce que fait la croix : decharger la page, cacher le temps d'un rendu, ou quitter (`ShellState::on_close_requested`).
pub fn close_action(app: &AppHandle) -> CloseAction {
    app.try_state::<Shell>().map_or(CloseAction::Quit, |s| {
        s.shell.lock().unwrap_or_else(|p| p.into_inner()).on_close_requested()
    })
}

/// Ce que devient une sortie demandee sans code (`ShellState::on_exit_requested`).
pub fn exit_decision(app: &AppHandle) -> ExitDecision {
    app.try_state::<Shell>().map_or(ExitDecision::Close, |s| {
        s.shell.lock().unwrap_or_else(|p| p.into_inner()).on_exit_requested()
    })
}

/// Montre la fenetre principale si elle est cachee ou dechargee (zone de notification) ; une fenetre deja visible
/// n'est pas touchee (pas de vol de focus). Une visibilite illisible vaut « cachee » : mieux vaut montrer que rester
/// muet. Appelee par le superviseur quand le serveur meurt, AVANT l'ecran d'arret : une fenetre dechargee est recreee
/// ici, sur le fil du superviseur, pour que cet ecran s'y affiche.
pub fn reveal_if_hidden(app: &AppHandle) {
    match app.get_webview_window(MAIN_WINDOW) {
        Some(window) if matches!(window.is_visible(), Ok(true)) => {}
        Some(window) => window_tauri::bring_to_front(app, &window),
        None => {
            if let Some(window) = window_tauri::ensure_main(app, Some(Screen::Stopped)) {
                window_tauri::bring_to_front(app, &window);
            }
        }
    }
}

/// Le journal de la coquille, quand il est ouvert.
pub fn shell_log(app: &AppHandle) -> Option<Arc<LogSink>> {
    app.try_state::<Shell>()
        .and_then(|s| s.log.lock().unwrap_or_else(|p| p.into_inner()).clone())
}

/// Une entree du menu de l'icone : ce que decide `ShellState::on_tray_command`, execute ici.
pub fn on_tray_command(app: &AppHandle, command: TrayCommand) {
    let Some(shell) = app.try_state::<Shell>() else {
        return;
    };
    let action = shell
        .shell
        .lock()
        .unwrap_or_else(|p| p.into_inner())
        .on_tray_command(command);
    match action {
        ShellAction::ShowWindow => focus_main(app),
        ShellAction::RequestSync => {
            let closer = shell.closer.lock().unwrap_or_else(|p| p.into_inner()).clone();
            match closer {
                Some(closer) => closer.request_sync(),
                None => report(shell_log(app).as_deref(), "event=sync_skipped reason=no_server"),
            }
        }
        // La fermeture propre (stdin ferme, attente de `stopped`) : la fenetre revient pour montrer
        // « LevelUp se ferme » ; dechargee, elle est recreee sur cet ecran avant que la fermeture parte.
        ShellAction::Quit => window_tauri::open_main(app, Some(Screen::Stopping), begin_close),
    }
}

/// Execute sur la vraie fenetre ce que `ShellState` decide des reglages que le serveur annonce : l'icone de
/// la zone de notification et l'entree de demarrage avec Windows.
pub fn apply_shell_settings(app: &AppHandle, settings: &ShellSettings) {
    let Some(shell) = app.try_state::<Shell>() else {
        return;
    };
    let change = shell
        .shell
        .lock()
        .unwrap_or_else(|p| p.into_inner())
        .apply_settings(settings.clone());
    dispatch_tray_change(app, change);
    apply_autostart(app, settings.start_with_windows);
}

/// Garde l'etat que le serveur annonce (`ShellState::apply_server_state`) ; decharge la page que la croix avait
/// cachee le temps d'un rendu, quand le serveur la dit libre.
pub fn apply_server_state(app: &AppHandle, state: &ServerState) {
    let Some(shell) = app.try_state::<Shell>() else {
        return;
    };
    let change = shell
        .shell
        .lock()
        .unwrap_or_else(|p| p.into_inner())
        .apply_server_state(state.clone());
    if change == WindowChange::Unload {
        window_tauri::unload_main(app, "render_done");
    }
    dispatch_tray_view(app);
}

/// Ramene l'entree de demarrage avec Windows a l'etat voulu (`autostart::reconcile` : n'ecrit que pour changer).
fn apply_autostart(app: &AppHandle, wanted: bool) {
    let log = shell_log(app);
    let outcome = autostart::reconcile(wanted, &PluginAutostart { app: app.clone() });
    let text = match outcome {
        AutostartOutcome::Enabled => "event=autostart outcome=enabled".to_string(),
        AutostartOutcome::Disabled => "event=autostart outcome=disabled".to_string(),
        // L'etat voulu est deja l'etat reel : rien a dire a chaque annonce des reglages.
        AutostartOutcome::Unchanged => return,
        // Le choix de l'utilisateur (gestionnaire des taches) prime sur le reglage : rien n'est reecrit.
        AutostartOutcome::LeftDisabled => "event=autostart outcome=left_disabled reason=disabled_by_user".to_string(),
        AutostartOutcome::Failed(reason) => format!("event=autostart outcome=failed err={reason}"),
    };
    report(log.as_deref(), &text);
}

/// Demarrage reduit (`--minimized`) : la fenetre est cachee, l'icone est creee tout de suite.
pub fn start_minimized(app: &AppHandle) {
    let Some(shell) = app.try_state::<Shell>() else {
        return;
    };
    let change = shell.shell.lock().unwrap_or_else(|p| p.into_inner()).start_minimized();
    dispatch_tray_change(app, change);
}

/// La fenetre vient d'etre montree. Apres un demarrage reduit, l'icone se retire si `close_to_tray` est coupe ;
/// le retrait part sur le fil principal, apres le gestionnaire qui a montre la fenetre (un clic sur l'icone
/// elle-meme ne retire pas l'icone sous son propre gestionnaire).
pub fn window_shown(app: &AppHandle) {
    let Some(shell) = app.try_state::<Shell>() else {
        return;
    };
    let change = shell.shell.lock().unwrap_or_else(|p| p.into_inner()).on_window_shown();
    if change == TrayChange::Keep {
        return;
    }
    dispatch_tray_change(app, change);
}

/// Confie une decision sur l'icone au fil principal, SEUL fil qui peut la creer ou la detruire : la fenetre
/// cachee de `tray-icon` et son sous-classement appartiennent au fil createur, et leur destruction depuis un
/// autre fil echoue (fenetre qui fuit, icone fantome apres un redemarrage de l'Explorateur). L'appelant peut
/// etre n'importe quel fil (superviseur, gestionnaire de fenetre, `setup`) ; l'execution part apres lui,
/// ce qui retire aussi l'icone apres le gestionnaire qui vient de montrer la fenetre.
fn dispatch_tray_change(app: &AppHandle, change: TrayChange) {
    if change == TrayChange::Keep {
        return;
    }
    let deferred = app.clone();
    if let Err(e) = app.run_on_main_thread(move || execute_tray_change(&deferred, change)) {
        report(shell_log(app).as_deref(), &format!("event=tray_change_failed err={e}"));
    }
}

/// Execute une decision sur l'icone et rend compte a l'etat. FIL PRINCIPAL SEULEMENT (voir
/// [`dispatch_tray_change`]). La langue des libelles se lit ICI, a l'execution : c'est celle des reglages
/// les plus recents.
fn execute_tray_change(app: &AppHandle, change: TrayChange) {
    let Some(shell) = app.try_state::<Shell>() else {
        return;
    };
    let log = shell_log(app);
    let state = |f: &dyn Fn(&mut ShellState)| f(&mut shell.shell.lock().unwrap_or_else(|p| p.into_inner()));
    match change {
        TrayChange::Create | TrayChange::Recreate => {
            let locale = shell.shell.lock().unwrap_or_else(|p| p.into_inner()).tray_locale();
            tray_tauri::remove(app);
            match tray_tauri::create(app, locale) {
                Ok(()) => {
                    state(&|s| s.tray_created(locale));
                    report(log.as_deref(), &format!("event=tray_created locale={locale}"));
                    refresh_tray_view(app);
                }
                Err(e) => {
                    state(&ShellState::tray_failed);
                    report(log.as_deref(), &format!("event=tray_failed err={e}"));
                }
            }
        }
        TrayChange::Remove => {
            tray_tauri::remove(app);
            state(&ShellState::tray_removed);
            report(log.as_deref(), "event=tray_removed");
            // Sans icone, une fenetre cachee ou dechargee ne se rouvrirait plus : elle revient (recreee au besoin).
            focus_main(app);
        }
        TrayChange::Keep => {}
    }
}

/// Ce que la memoire de fenetre restaure : tout sauf la visibilite (decidee par la coquille) ; et, quand la
/// fenetre demarre cachee, sauf l'etat maximise, que `maximize()` afficherait (`launch::restores_maximized_at_start`).
pub fn window_state_flags(initial: InitialWindow) -> StateFlags {
    let flags = StateFlags::all() & !StateFlags::VISIBLE;
    if launch::restores_maximized_at_start(initial) {
        flags
    } else {
        flags & !StateFlags::MAXIMIZED
    }
}

/// Apres un demarrage cache, restaure l'etat maximise que la memoire de fenetre n'a pas restaure au lancement
/// (une seule fois, juste avant que la fenetre soit montree). Sans effet si la fenetre n'etait pas maximisee.
pub fn restore_maximized_if_pending(app: &AppHandle, window: &WebviewWindow) {
    let pending = app
        .try_state::<Shell>()
        .is_some_and(|s| s.restore_maximized_on_show.swap(false, Ordering::SeqCst));
    if pending && let Err(e) = window.restore_state(StateFlags::MAXIMIZED) {
        let log = shell_log(app);
        report(log.as_deref(), &format!("event=restore_maximized_failed err={e}"));
    }
}

/// Confie au fil principal la mise a jour de l'icone (menu, bulle, pastille) et de la pastille de la barre des taches
/// d'apres le dernier etat du serveur. Appelable depuis n'importe quel fil.
pub fn dispatch_tray_view(app: &AppHandle) {
    let deferred = app.clone();
    if let Err(e) = app.run_on_main_thread(move || {
        refresh_tray_view(&deferred);
        apply_taskbar_alert(&deferred);
    }) {
        report(shell_log(app).as_deref(), &format!("event=tray_view_failed err={e}"));
    }
}

/// Met l'icone au niveau de l'etat du serveur, si elle existe et si ce qu'elle montre change. FIL PRINCIPAL SEULEMENT.
fn refresh_tray_view(app: &AppHandle) {
    let Some(shell) = app.try_state::<Shell>() else {
        return;
    };
    let (view, locale) = {
        let mut state = shell.shell.lock().unwrap_or_else(|p| p.into_inner());
        let locale = state.tray_locale();
        (state.tray_view_to_show(), locale)
    };
    let Some(view) = view else {
        return;
    };
    if let Err(e) = tray_tauri::refresh(app, locale, &view) {
        report(shell_log(app).as_deref(), &format!("event=tray_view_failed err={e}"));
    }
}

/// Pose ou retire la pastille d'alerte sur l'icone de la fenetre dans la barre des taches (Windows : icone
/// superposee), d'apres l'alerte du serveur. Sans fenetre (page dechargee), rien : elle est reposee a la recreation.
/// FIL PRINCIPAL SEULEMENT.
pub fn apply_taskbar_alert(app: &AppHandle) {
    let Some(shell) = app.try_state::<Shell>() else {
        return;
    };
    let alert = shell
        .shell
        .lock()
        .unwrap_or_else(|p| p.into_inner())
        .server_state()
        .alert;
    let Some(window) = app.get_webview_window(MAIN_WINDOW) else {
        return;
    };
    let overlay = alert.then(|| {
        let size = levelup_desktop::tray_view::OVERLAY_SIZE;
        tauri::image::Image::new_owned(levelup_desktop::tray_view::alert_overlay(size), size, size)
    });
    if let Err(e) = window.set_overlay_icon(overlay) {
        report(
            shell_log(app).as_deref(),
            &format!("event=taskbar_alert_failed err={e}"),
        );
    }
}
