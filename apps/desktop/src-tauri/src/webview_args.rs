//! Arguments passes au moteur WebView2 de la fenetre principale.
//!
//! Les donner a la fenetre remplace TOUS ceux que wry pose par defaut : la liste reprend donc les deux
//! siens, puis agrandit les caches des programmes de la carte graphique.
//!
//! - `--disable-features=msWebOOUI,msPdfOOUI,msSmartScreenProtection` : ni mini-menu de selection, ni
//!   SmartScreen ;
//! - `--autoplay-policy=no-user-gesture-required` : la lecture automatique des sons et des videos sans
//!   geste de l'utilisateur (l'attribut autoplay de wry, vrai par defaut).
//!
//! Caches des programmes : Chromium les limite a 6 Mo par defaut, ce qui borne aussi le cache sur le
//! disque (`GPUCache` du profil). Un match du rejeu 3D lie quelques centaines de programmes, plus de
//! 20 Mo : a 6 Mo le cache est plein, chaque carte ouverte evince la precedente et une carte rouverte
//! recompile tout. Le cache sur le disque monte a 1 Gio (`--gpu-disk-cache-size-kb`), celui de la
//! memoire du processus de la carte graphique a 256 Mio (`--gpu-program-cache-size-kb`).

/// Les arguments de la fenetre principale, separes par des espaces.
pub const WEBVIEW_BROWSER_ARGS: &str = "--disable-features=msWebOOUI,msPdfOOUI,msSmartScreenProtection \
     --autoplay-policy=no-user-gesture-required \
     --gpu-disk-cache-size-kb=1048576 --gpu-program-cache-size-kb=262144";

#[cfg(test)]
mod tests {
    use super::WEBVIEW_BROWSER_ARGS;

    fn args() -> Vec<&'static str> {
        WEBVIEW_BROWSER_ARGS.split_whitespace().collect()
    }

    #[test]
    fn garde_les_arguments_par_defaut_de_wry() {
        assert!(args().contains(&"--disable-features=msWebOOUI,msPdfOOUI,msSmartScreenProtection"));
        assert!(args().contains(&"--autoplay-policy=no-user-gesture-required"));
    }

    #[test]
    fn agrandit_les_caches_des_programmes() {
        assert!(args().contains(&"--gpu-disk-cache-size-kb=1048576"));
        assert!(args().contains(&"--gpu-program-cache-size-kb=262144"));
    }
}
