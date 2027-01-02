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
//! recompile tout. Le disque (`--gpu-disk-cache-size-kb`) et la memoire du processus de la carte
//! graphique (`--gpu-program-cache-size-kb`) montent tous deux a 512 Mio.
//!
//! LES DEUX TAILLES SONT EGALES EXPRES. A son demarrage, le processus de la carte graphique lit tout le
//! cache du disque en memoire ; le premier programme compile ensuite ramene la memoire a sa limite en
//! jetant les entrees les plus recentes. Avec une memoire plus petite que le disque, un seul programme
//! neuf fait recompiler presque tous ceux de la version en cours, a chaque lancement.
//!
//! DESCENTE PAR PALIERS. Chromium jette le cache ENTIER s'il depasse sa limite de plus de 80 Mo ; un
//! depassement plus petit est seulement rogne, les entrees les plus anciennes d'abord. Les
//! installations qui ont eu 1 Gio sur le disque peuvent tenir plus de 512 Mio : la limite demandee est
//! alors la taille lue moins 64 Mio (entre 512 Mio et 1 Gio), et descend d'un lancement a l'autre a
//! mesure que Chromium rogne. La coquille lit la taille dans l'en-tete de l'index du cache, avant la
//! premiere fenetre ; elle n'ecrit et n'efface rien dans le profil.

use std::fs::File;
use std::io::Read;
use std::path::Path;

/// La taille visee des deux caches, en Kio.
const STORE_KB: u64 = 512 * 1024;
/// La marge sous la taille lue, a chaque palier : moins que les 80 Mo qui font tout jeter.
const STEP_KB: u64 = 64 * 1024;
/// Le debut de l'en-tete d'un index `blockfile` de Chromium (`disk_format.h`, `IndexHeader`) : le
/// nombre magique au debut, la taille des entrees en octets (`num_bytes`) a l'octet 48.
const INDEX_MAGIC: u32 = 0xC103_CAC3;
const INDEX_BYTES_AT: usize = 48;
const INDEX_HEAD_LEN: usize = INDEX_BYTES_AT + 8;

/// La limite a demander pour un cache qui tient `stored_bytes` octets (`None` : taille inconnue).
pub fn store_limit_kb(stored_bytes: Option<u64>) -> u64 {
    let stepped = stored_bytes.map_or(0, |bytes| (bytes >> 10).saturating_sub(STEP_KB));
    stepped.clamp(STORE_KB, 2 * STORE_KB)
}

/// La taille du cache annoncee par le debut de son index ; `None` si ce n'en est pas un.
fn index_stored_bytes(head: &[u8]) -> Option<u64> {
    if head.get(..4)? != INDEX_MAGIC.to_le_bytes() {
        return None;
    }
    let bytes = head.get(INDEX_BYTES_AT..INDEX_HEAD_LEN)?;
    Some(u64::from_le_bytes(bytes.try_into().ok()?))
}

/// Les arguments de la fenetre principale, separes par des espaces, pour des caches de `store_kb` Kio.
pub fn browser_args(store_kb: u64) -> String {
    format!(
        "--disable-features=msWebOOUI,msPdfOOUI,msSmartScreenProtection \
         --autoplay-policy=no-user-gesture-required \
         --gpu-disk-cache-size-kb={store_kb} --gpu-program-cache-size-kb={store_kb}"
    )
}

/// La taille tenue par le cache des programmes du profil WebView2 range sous `data_directory`.
/// Lecture seule ; `None` sans cache, ou avec un index illisible.
pub fn stored_shader_bytes(data_directory: &Path) -> Option<u64> {
    let index = data_directory
        .join("EBWebView")
        .join("Default")
        .join("GPUCache")
        .join("index");
    let mut head = [0; INDEX_HEAD_LEN];
    File::open(index).ok()?.read_exact(&mut head).ok()?;
    index_stored_bytes(&head)
}

#[cfg(test)]
mod tests {
    use super::*;

    const MIB: u64 = 1 << 20;

    fn args() -> Vec<String> {
        browser_args(STORE_KB).split_whitespace().map(String::from).collect()
    }

    fn head(magic: u32, bytes: u64) -> Vec<u8> {
        let mut head = vec![0; INDEX_HEAD_LEN];
        head[..4].copy_from_slice(&magic.to_le_bytes());
        head[INDEX_BYTES_AT..].copy_from_slice(&bytes.to_le_bytes());
        head
    }

    #[test]
    fn garde_les_arguments_par_defaut_de_wry() {
        let args = args();
        assert!(args.contains(&"--disable-features=msWebOOUI,msPdfOOUI,msSmartScreenProtection".into()));
        assert!(args.contains(&"--autoplay-policy=no-user-gesture-required".into()));
    }

    #[test]
    fn donne_la_meme_taille_aux_deux_caches() {
        assert!(args().contains(&"--gpu-disk-cache-size-kb=524288".into()));
        assert!(args().contains(&"--gpu-program-cache-size-kb=524288".into()));
    }

    #[test]
    fn descend_un_gros_cache_par_paliers() {
        for (stored_mib, limit_mib) in [(0, 512), (300, 512), (560, 512), (700, 636), (1024, 960), (9000, 1024)] {
            assert_eq!(
                store_limit_kb(Some(stored_mib * MIB)),
                limit_mib * 1024,
                "cache de {stored_mib} Mio"
            );
        }
        assert_eq!(store_limit_kb(None), STORE_KB);
    }

    #[test]
    fn lit_la_taille_dans_l_en_tete_de_l_index() {
        assert_eq!(index_stored_bytes(&head(INDEX_MAGIC, 700 * MIB)), Some(700 * MIB));
        assert_eq!(index_stored_bytes(&head(0, 700 * MIB)), None);
        assert_eq!(index_stored_bytes(&head(INDEX_MAGIC, 1)[..INDEX_BYTES_AT]), None);
    }

    #[test]
    fn lit_le_cache_du_profil_sans_le_modifier() {
        let profile = std::env::temp_dir().join(format!("levelup-webview-args-{}", std::process::id()));
        assert_eq!(stored_shader_bytes(&profile), None);
        let store = profile.join("EBWebView").join("Default").join("GPUCache");
        std::fs::create_dir_all(&store).unwrap();
        let written = head(INDEX_MAGIC, 700 * MIB);
        std::fs::write(store.join("index"), &written).unwrap();
        let read = stored_shader_bytes(&profile);
        let kept = std::fs::read(store.join("index")).unwrap();
        std::fs::remove_dir_all(&profile).unwrap();
        assert_eq!(read, Some(700 * MIB));
        assert_eq!(kept, written);
    }
}
