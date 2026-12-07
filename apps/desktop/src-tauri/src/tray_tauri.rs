//! L'icone de la zone de notification (lot L21.c) : sa creation et son menu sur tauri. Les decisions (quand
//! elle existe, ce que fait chaque entree) sont dans `levelup_desktop::shell_settings` ; ici ne reste que ce
//! qui touche tauri.
//!
//! L'icone n'existe que tant que le reglage `close_to_tray` est actif : pas d'icone surprise. Les libelles du
//! menu viennent du catalogue compile (le fichier meme que le serveur sert a `/desktop/strings`), dans la langue
//! que le serveur annonce.

use levelup_desktop::shell_settings::{
    MENU_OPEN, MENU_QUIT, MENU_SYNC, RegisterOnce, command_for_menu_id, tray_labels,
};
use levelup_desktop::tray_view::{PRODUCT_NAME, TrayView, with_alert_dot};
use tauri::AppHandle;
use tauri::image::Image;
use tauri::menu::{Menu, MenuItem, PredefinedMenuItem};
use tauri::tray::{MouseButton, MouseButtonState, TrayIconBuilder, TrayIconEvent};

use crate::focus_main;
use crate::shell_tauri::on_tray_command;

/// Identifiant de l'icone : une seule dans l'application.
const TRAY_ID: &str = "levelup-tray";
/// L'icone de l'application (le meme fichier que `bundle.icon`).
const TRAY_ICON_PNG: &[u8] = include_bytes!("../icons/32x32.png");

/// La garde du gestionnaire des clics du menu. Il est GLOBAL a l'application (tauri ajoute celui que porte
/// chaque `TrayIconBuilder::on_menu_event` a une liste qu'aucun retrait d'icone ne vide) : l'enregistrer a
/// chaque creation d'icone ferait executer chaque clic autant de fois qu'il y a eu de creations.
static MENU_LISTENER: RegisterOnce = RegisterOnce::new();

/// Cree l'icone et son menu (Ouvrir, Synchroniser maintenant, Quitter) dans `locale`. FIL PRINCIPAL SEULEMENT
/// (voir `shell_tauri::dispatch_tray_change`).
pub fn create(app: &AppHandle, locale: &str) -> Result<(), String> {
    if MENU_LISTENER.claim() {
        app.on_menu_event(|app, event| {
            if let Some(command) = command_for_menu_id(event.id.as_ref()) {
                on_tray_command(app, command);
            }
        });
    }
    let view = TrayView::default();
    let menu = build_menu(app, locale, &view)?;
    let icon = icon_for(&view)?;
    TrayIconBuilder::with_id(TRAY_ID)
        .icon(icon)
        .tooltip(PRODUCT_NAME)
        .menu(&menu)
        // Le clic gauche rouvre la fenetre ; le menu s'ouvre au clic droit.
        .show_menu_on_left_click(false)
        .on_tray_icon_event(|tray, event| {
            if let TrayIconEvent::Click {
                button: MouseButton::Left,
                button_state: MouseButtonState::Up,
                ..
            } = event
            {
                focus_main(tray.app_handle());
            }
        })
        .build(app)
        .map(|_| ())
        .map_err(|e| e.to_string())
}

/// Retire l'icone ; rend vrai si elle existait. FIL PRINCIPAL SEULEMENT : la destruction de l'icone (sa
/// fenetre cachee et son sous-classement) echoue depuis un autre fil que celui qui l'a creee.
pub fn remove(app: &AppHandle) -> bool {
    app.remove_tray_by_id(TRAY_ID).is_some()
}

/// Le menu : la ligne d'etat et le travail en cours (grises, non cliquables, venus du serveur), puis les trois
/// entrees (Ouvrir, Synchroniser maintenant, Quitter) dans `locale`.
fn build_menu(app: &AppHandle, locale: &str, view: &TrayView) -> Result<Menu<tauri::Wry>, String> {
    let labels = tray_labels(locale);
    let err = |e: tauri::Error| e.to_string();
    let open = MenuItem::with_id(app, MENU_OPEN, labels.open, true, None::<&str>).map_err(err)?;
    let sync = MenuItem::with_id(app, MENU_SYNC, labels.sync, true, None::<&str>).map_err(err)?;
    let quit = MenuItem::with_id(app, MENU_QUIT, labels.quit, true, None::<&str>).map_err(err)?;
    let mut info = Vec::new();
    if !view.status.is_empty() {
        info.push(MenuItem::with_id(app, "tray_status", &view.status, false, None::<&str>).map_err(err)?);
    }
    for (index, line) in view.work.iter().enumerate() {
        info.push(MenuItem::with_id(app, format!("tray_work_{index}"), line, false, None::<&str>).map_err(err)?);
    }
    let separator = PredefinedMenuItem::separator(app).map_err(err)?;
    let mut items: Vec<&dyn tauri::menu::IsMenuItem<tauri::Wry>> = info.iter().map(|i| i as _).collect();
    if !info.is_empty() {
        items.push(&separator);
    }
    items.push(&open);
    items.push(&sync);
    items.push(&quit);
    Menu::with_items(app, &items).map_err(err)
}

/// L'icone de la zone de notification : celle de l'application, avec la pastille d'alerte quand elle est demandee.
fn icon_for(view: &TrayView) -> Result<Image<'static>, String> {
    let base = Image::from_bytes(TRAY_ICON_PNG).map_err(|e| e.to_string())?;
    if !view.alert {
        return Ok(base.to_owned());
    }
    let rgba = with_alert_dot(base.rgba(), base.width(), base.height());
    Ok(Image::new_owned(rgba, base.width(), base.height()))
}

/// Met l'icone existante au niveau de `view` : menu, bulle d'aide et pastille. FIL PRINCIPAL SEULEMENT. Sans icone,
/// rien a faire.
pub fn refresh(app: &AppHandle, locale: &str, view: &TrayView) -> Result<(), String> {
    let Some(tray) = app.tray_by_id(TRAY_ID) else {
        return Ok(());
    };
    let err = |e: tauri::Error| e.to_string();
    tray.set_menu(Some(build_menu(app, locale, view)?)).map_err(err)?;
    tray.set_tooltip(Some(view.tooltip.as_str())).map_err(err)?;
    tray.set_icon(Some(icon_for(view)?)).map_err(err)
}
