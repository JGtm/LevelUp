//! Ce que l'icone de la zone de notification et la barre des taches montrent de l'etat du serveur (ADR 0045).
//!
//! Le serveur compose les textes dans la langue du joueur et decide s'il y a une alerte ; ici ne reste que la mise en
//! forme : quelles lignes vont dans le menu, ce que dit la bulle d'aide (elle a une longueur maximale sous Windows),
//! et le dessin de la pastille d'alerte sur les pixels de l'icone. Rien n'est calcule sur la synchronisation.

use crate::server_state::ServerState;

/// Le nom du produit, pas un libelle de langue.
pub const PRODUCT_NAME: &str = "LevelUp";
/// Lignes de travail en cours gardees dans le menu : il reste court (les autres restent dans l'application).
pub const MAX_WORK_LINES: usize = 3;
/// Longueur maximale de la bulle d'aide de la zone de notification (127 caracteres plus le terminateur, Windows).
pub const MAX_TOOLTIP_CHARS: usize = 127;
/// Cote (pixels) de l icone superposee de la barre des taches.
pub const OVERLAY_SIZE: u32 = 16;

/// Ce que l'icone montre : deux etats egaux ne redessinent rien.
#[derive(Debug, Clone, PartialEq, Eq, Default)]
pub struct TrayView {
    /// La ligne d'etat grisee en tete du menu ; vide tant que le serveur n'a rien annonce (aucune ligne).
    pub status: String,
    /// Les lignes du travail en cours, grisees sous la ligne d'etat ; vide quand rien ne tourne.
    pub work: Vec<String>,
    /// La bulle d'aide : le nom du produit, puis la ligne d'etat.
    pub tooltip: String,
    /// Une action du joueur est attendue : pastille sur l'icone et sur la barre des taches.
    pub alert: bool,
}

/// La vue de l'icone pour l'etat que le serveur a annonce.
pub fn tray_view(state: &ServerState) -> TrayView {
    let status = state.status.trim().to_string();
    let work: Vec<String> = state
        .work
        .iter()
        .map(|line| line.trim())
        .filter(|line| !line.is_empty())
        .take(MAX_WORK_LINES)
        .map(str::to_string)
        .collect();
    let tooltip = if status.is_empty() {
        PRODUCT_NAME.to_string()
    } else {
        truncate_chars(&format!("{PRODUCT_NAME} - {status}"), MAX_TOOLTIP_CHARS)
    };
    TrayView {
        status,
        work,
        tooltip,
        alert: state.alert,
    }
}

/// Coupe a `max` caracteres (jamais au milieu d'un caractere), `…` en dernier quand le texte est coupe.
fn truncate_chars(text: &str, max: usize) -> String {
    if text.chars().count() <= max {
        return text.to_string();
    }
    let mut cut: String = text.chars().take(max.saturating_sub(1)).collect();
    cut.push('\u{2026}');
    cut
}

/// Rouge de la pastille d'alerte (RGBA).
const ALERT_RED: [u8; 4] = [0xdc, 0x26, 0x26, 0xff];
/// Cerne clair qui detache la pastille d'un fond rouge ou sombre (RGBA).
const ALERT_RING: [u8; 4] = [0xff, 0xff, 0xff, 0xff];

/// Pose la pastille d'alerte (rouge, cernee de blanc) dans l'angle bas droit d'une image RGBA de `width` x `height`.
/// Rend une copie ; une image dont la taille ne correspond pas aux pixels est rendue telle quelle.
pub fn with_alert_dot(rgba: &[u8], width: u32, height: u32) -> Vec<u8> {
    let mut out = rgba.to_vec();
    if width == 0 || height == 0 || out.len() != (width as usize) * (height as usize) * 4 {
        return out;
    }
    let outer = f64::from(width.min(height)) * 0.34;
    let inner = outer - (f64::from(width.min(height)) / 16.0).max(1.0);
    let (cx, cy) = (f64::from(width) - outer, f64::from(height) - outer);
    for y in 0..height {
        for x in 0..width {
            let distance = (f64::from(x) + 0.5 - cx).hypot(f64::from(y) + 0.5 - cy);
            let color = if distance <= inner {
                ALERT_RED
            } else if distance <= outer {
                ALERT_RING
            } else {
                continue;
            };
            let at = ((y * width + x) as usize) * 4;
            out[at..at + 4].copy_from_slice(&color);
        }
    }
    out
}

/// La pastille seule (fond transparent), pour l'icone superposee de la barre des taches.
pub fn alert_overlay(size: u32) -> Vec<u8> {
    with_alert_dot(&vec![0; (size as usize) * (size as usize) * 4], size, size)
}

#[cfg(test)]
mod tests {
    use super::*;

    fn state(status: &str, work: &[&str], alert: bool) -> ServerState {
        ServerState {
            status: status.into(),
            work: work.iter().map(|s| s.to_string()).collect(),
            alert,
            page_busy: false,
        }
    }

    #[test]
    fn sans_etat_annonce_la_bulle_ne_porte_que_le_nom_et_le_menu_n_a_aucune_ligne() {
        let view = tray_view(&ServerState::default());
        assert_eq!(view.tooltip, "LevelUp");
        assert!(view.status.is_empty() && view.work.is_empty() && !view.alert);
    }

    #[test]
    fn la_bulle_reprend_la_ligne_d_etat_du_serveur_telle_quelle() {
        let view = tray_view(&state("Derniere synchro il y a 12 min", &[], false));
        assert_eq!(view.status, "Derniere synchro il y a 12 min");
        assert_eq!(view.tooltip, "LevelUp - Derniere synchro il y a 12 min");
    }

    #[test]
    fn la_bulle_est_bornee_sans_couper_un_caractere() {
        let long = "e\u{301}".repeat(200);
        let view = tray_view(&state(&long, &[], false));
        assert_eq!(view.tooltip.chars().count(), MAX_TOOLTIP_CHARS);
        assert!(view.tooltip.ends_with('\u{2026}'));
    }

    #[test]
    fn le_travail_en_cours_ecarte_les_lignes_vides_et_reste_court() {
        let view = tray_view(&state("x", &["a", "  ", "b", "c", "d"], false));
        assert_eq!(view.work, vec!["a", "b", "c"]);
    }

    #[test]
    fn l_alerte_est_celle_du_serveur() {
        assert!(tray_view(&state("x", &[], true)).alert);
        assert!(!tray_view(&state("x", &[], false)).alert);
    }

    #[test]
    fn la_pastille_se_pose_en_bas_a_droite_sans_toucher_le_reste() {
        let (w, h) = (32u32, 32u32);
        let base = vec![10u8; (w * h * 4) as usize];
        let out = with_alert_dot(&base, w, h);
        let px = |x: u32, y: u32| {
            let at = ((y * w + x) * 4) as usize;
            [out[at], out[at + 1], out[at + 2], out[at + 3]]
        };
        assert_eq!(px(25, 25), ALERT_RED, "centre de la pastille");
        assert_eq!(px(0, 0), [10; 4], "angle haut gauche intact");
        assert_eq!(px(0, 31), [10; 4], "angle bas gauche intact");
        assert!(out.as_chunks::<4>().0.contains(&ALERT_RING), "cerne present");
    }

    #[test]
    fn une_image_de_taille_incoherente_est_rendue_telle_quelle() {
        let base = vec![7u8; 10];
        assert_eq!(with_alert_dot(&base, 32, 32), base);
        assert_eq!(with_alert_dot(&[], 0, 0), Vec::<u8>::new());
    }

    #[test]
    fn la_pastille_seule_est_transparente_hors_du_disque() {
        let overlay = alert_overlay(16);
        assert_eq!(overlay.len(), 16 * 16 * 4);
        assert_eq!(&overlay[0..4], &[0, 0, 0, 0]);
        assert!(overlay.as_chunks::<4>().0.contains(&ALERT_RED));
    }
}
