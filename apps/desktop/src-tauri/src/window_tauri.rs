//! La fenetre principale sur tauri : sa creation, son dechargement vers la zone de notification et sa recreation. Les
//! decisions (decharger, cacher le temps d'un rendu, garder l'application en vie sans fenetre) sont dans
//! `levelup_desktop::shell_settings::ShellState` ; la page ou rouvrir dans `levelup_desktop::navigation::reopen_url`.
//!
//! Fermer vers la zone de notification DETRUIT la fenetre : la page est dechargee (memoire de WebView2, scene 3D,
//! lecture du rejeu), le serveur continue. Le cookie de session vit dans le profil de WebView2, pas dans la fenetre :
//! la fenetre recreee revient sur la derniere page sans repasser par l'entree.

use std::sync::OnceLock;
use std::sync::atomic::Ordering;

use levelup_desktop::launch;
use levelup_desktop::navigation::{self, Navigation, NewWindowDecision};
use levelup_desktop::screen::Screen;
use levelup_desktop::webview_args;
use tauri::webview::NewWindowResponse;
use tauri::{AppHandle, Manager, WebviewUrl, WebviewWindow, WebviewWindowBuilder};
use url::Url;

use crate::shell_tauri::shell_log;
use crate::{MAIN_WINDOW, Shell, WINDOW_BACKGROUND, current_port, embedded_url, on_download, open_external, report};

/// Les arguments du moteur, calcules une fois par lancement, avant la premiere fenetre. WebView2 refuse d'ouvrir,
/// sur un profil deja tenu par son processus, une fenetre aux arguments differents : la fenetre recreee reprend les
/// memes, meme si le cache a change de taille.
fn browser_args(app: &AppHandle) -> &'static str {
    static ARGS: OnceLock<String> = OnceLock::new();
    ARGS.get_or_init(|| {
        // Le profil que tauri donne a WebView2 quand la fenetre n'en nomme pas.
        let stored = match app.path().app_local_data_dir() {
            Ok(dir) => webview_args::stored_shader_bytes(&dir),
            Err(e) => {
                report(
                    shell_log(app).as_deref(),
                    &format!("event=webview_profile_unknown err={e}"),
                );
                None
            }
        };
        let limit_kb = webview_args::store_limit_kb(stored);
        report(
            shell_log(app).as_deref(),
            &format!(
                "event=webview_shader_cache stored_mb={} limit_mb={}",
                stored.map_or(0, |bytes| bytes >> 20),
                limit_kb >> 10
            ),
        );
        webview_args::browser_args(limit_kb)
    })
}

/// Cree la fenetre principale sur `url`, visible ou cachee. Son filtre de navigation suit le port du serveur de ce
/// lancement, lu a chaque navigation.
pub fn create_window(app: &AppHandle, url: Url, visible: bool) -> tauri::Result<WebviewWindow> {
    let log = shell_log(app);
    let port = app.state::<Shell>().port.clone();
    let (nav_app, nav_log, nav_port) = (app.clone(), log.clone(), port.clone());
    let (new_window_app, new_window_log) = (app.clone(), log.clone());
    let download_log = log;
    WebviewWindowBuilder::new(app, MAIN_WINDOW, WebviewUrl::External(url))
        .title("LevelUp")
        .inner_size(1440.0, 900.0)
        .min_inner_size(1024.0, 640.0)
        .center()
        .background_color(WINDOW_BACKGROUND)
        .additional_browser_args(browser_args(app))
        .visible(visible)
        .on_navigation(move |url| match navigation::decide(url, current_port(&nav_port)) {
            Navigation::Allow => true,
            Navigation::OpenExternally => {
                open_external(&nav_app, url, nav_log.as_deref());
                false
            }
            Navigation::Deny => false,
        })
        // `target="_blank"` et `window.open` : l'application n'a qu'une fenetre. Sans ce filtre le
        // moteur en ouvrirait une seconde, hors de la politique de navigation.
        .on_new_window(move |url, _features| {
            let decision = navigation::decide_new_window(&url, current_port(&port));
            let verdict = match decision {
                NewWindowDecision::OpenExternally => "open",
                NewWindowDecision::Deny => "deny",
            };
            let origin = navigation::origin_for_log(&url);
            let log = new_window_log.as_deref();
            report(log, &format!("event=new_window url={origin} decision={verdict}"));
            if decision == NewWindowDecision::OpenExternally {
                open_external(&new_window_app, &url, log);
            }
            NewWindowResponse::Deny
        })
        .on_download(move |_webview, event| on_download(event, download_log.as_deref()))
        .build()
}

/// Decharge la page : retient la page courante, puis detruit la fenetre. L'etat est prevenu AVANT la destruction :
/// la sortie que tauri demande quand la derniere fenetre disparait doit trouver l'application voulue sans fenetre.
/// Une destruction refusee laisse la fenetre cachee (la page reste chargee, l'icone la rouvre).
pub fn unload_main(app: &AppHandle, reason: &str) {
    let Some(shell) = app.try_state::<Shell>() else {
        return;
    };
    let log = shell_log(app);
    let Some(window) = app.get_webview_window(MAIN_WINDOW) else {
        return;
    };
    match window.url() {
        Ok(url) => *shell.last_url.lock().unwrap_or_else(|p| p.into_inner()) = Some(url),
        Err(e) => report(log.as_deref(), &format!("event=window_url_unavailable err={e}")),
    }
    shell.shell.lock().unwrap_or_else(|p| p.into_inner()).window_unloaded();
    match window.destroy() {
        Ok(()) => report(log.as_deref(), &format!("event=window_unloaded reason={reason}")),
        Err(e) => {
            shell.shell.lock().unwrap_or_else(|p| p.into_inner()).unload_failed();
            report(
                log.as_deref(),
                &format!("event=window_unload_failed err={e} fallback=hide"),
            );
            hide_main(app, "unload_failed");
        }
    }
}

/// Cache la fenetre principale ; la page reste chargee.
pub fn hide_main(app: &AppHandle, reason: &str) {
    let log = shell_log(app);
    if let Some(window) = app.get_webview_window(MAIN_WINDOW) {
        match window.hide() {
            Ok(()) => report(log.as_deref(), &format!("event=window_hidden reason={reason}")),
            Err(e) => report(log.as_deref(), &format!("event=window_hide_failed err={e}")),
        }
    }
}

/// Montre la fenetre principale au premier plan, puis execute `then`. Sans fenetre (page dechargee), elle est recreee
/// sur la derniere page (ou sur `screen` quand l'appelant impose un ecran) depuis un fil a part : creer une fenetre
/// depuis le fil principal, dans un gestionnaire d'evenement (icone, menu, seconde ouverture), bloque WebView2.
pub fn open_main<F>(app: &AppHandle, screen: Option<Screen>, then: F)
where
    F: FnOnce(&AppHandle) + Send + 'static,
{
    if let Some(window) = app.get_webview_window(MAIN_WINDOW) {
        bring_to_front(app, &window);
        then(app);
        return;
    }
    let owned = app.clone();
    let spawned = std::thread::Builder::new()
        .name("levelup-window".into())
        .spawn(move || {
            if let Some(window) = ensure_main(&owned, screen) {
                bring_to_front(&owned, &window);
            }
            then(&owned);
        });
    if let Err(e) = spawned {
        report(
            shell_log(app).as_deref(),
            &format!("event=window_recreate_failed err={e}"),
        );
    }
}

/// Montre, restaure et met au premier plan une fenetre qui existe.
pub fn bring_to_front(app: &AppHandle, window: &WebviewWindow) {
    // Mettre au premier plan est un effort : une fenetre deja la ne signale rien.
    let _ = window.unminimize();
    crate::shell_tauri::restore_maximized_if_pending(app, window);
    let _ = window.show();
    let _ = window.set_focus();
    // Apres un demarrage reduit, montrer la fenetre peut retirer l'icone de la zone de notification.
    crate::shell_tauri::window_shown(app);
}

/// Rend la fenetre principale, recreee (cachee) si la page a ete dechargee : sur la derniere page du serveur, ou sur
/// l'accueil quand elle ne peut pas etre rouverte (`navigation::reopen_url`), ou sur `screen` quand l'appelant impose
/// un ecran (fermeture, serveur mort). JAMAIS depuis le fil principal (voir [`open_main`]).
pub fn ensure_main(app: &AppHandle, screen: Option<Screen>) -> Option<WebviewWindow> {
    let shell = app.try_state::<Shell>()?;
    // Deux demandes simultanees (clic sur l'icone et sur « Ouvrir ») ne creent qu'une fenetre.
    let _creating = shell.window_lock.lock().unwrap_or_else(|p| p.into_inner());
    if let Some(window) = app.get_webview_window(MAIN_WINDOW) {
        return Some(window);
    }
    let log = shell_log(app);
    let url = match screen {
        Some(screen) => embedded_url(screen),
        None => {
            let last = shell.last_url.lock().unwrap_or_else(|p| p.into_inner()).clone();
            let port = current_port(&shell.port);
            navigation::reopen_url(last.as_ref(), port).unwrap_or_else(|| embedded_url(Screen::Starting))
        }
    };
    match create_window(app, url, false) {
        Ok(window) => {
            shell.shell.lock().unwrap_or_else(|p| p.into_inner()).window_recreated();
            // La memoire de fenetre restaure taille et position a la creation. L'etat maximise, elle ne le restaure
            // pas quand le lancement etait cache : maximiser une fenetre cachee l'afficherait. Il le sera a la montre.
            let pending = launch::restores_maximized_when_first_shown(shell.initial);
            shell.restore_maximized_on_show.store(pending, Ordering::SeqCst);
            report(log.as_deref(), "event=window_recreated");
            // Une alerte deja annoncee se repose sur la fenetre neuve (fil principal).
            let deferred = app.clone();
            if let Err(e) = app.run_on_main_thread(move || crate::shell_tauri::apply_taskbar_alert(&deferred)) {
                report(log.as_deref(), &format!("event=taskbar_alert_failed err={e}"));
            }
            Some(window)
        }
        Err(e) => {
            report(log.as_deref(), &format!("event=window_recreate_failed err={e}"));
            None
        }
    }
}
