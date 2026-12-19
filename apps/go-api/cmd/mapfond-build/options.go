package main

// options.go — LA LIGNE DE COMMANDE : six gestes, les options de chacun, et le SEUL endroit qui
// valide leurs combinaisons.
//
// Les six gestes de l'outil. Une option se rattache à l'un d'eux, sinon elle n'existe pas
// (`TestChaqueOptionSeRattacheAUnGeste`) :
//
//	cuire des cartes                  --maps --title --out-dir --natives --forge --style --mpp --avis --variantes-natives
//	refaire le plan sans recuire      --plan-seul, avec --maps --title --out-dir --natives --forge --avis --variantes-natives
//	ajouter le relief sans recuire    --relief-seul, avec --maps --title --out-dir --natives --forge --avis
//	ajouter les points d'apparition   --apparitions-seul, avec --maps --title --out-dir --natives --forge --avis --variantes-natives
//	verser les images « Vue 3D »      --vue3d-seul --vue3d-depuis, avec --maps --title --out-dir
//	produire le tableau avant / après --rapport-tsv [--avant-dir], avec une cuisson, un plan seul, un relief seul ou des apparitions seules

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"

	"levelup/go-api/internal/domain/title"

	"github.com/JGtm/halo-infinite-map-images/himap"
)

// geste groupe les options d'un des cinq gestes.
type geste struct {
	titre   string
	options []string
}

// gestes : la table qui range chaque option sous son geste. L'aide s'écrit depuis elle.
var gestes = []geste{
	{"Cuire des cartes (geste par défaut)",
		[]string{"maps", "title", "out-dir", "natives", "forge", "style", "mpp", "avis", "variantes-natives"}},
	{"Refaire le plan des murs et l'image plan sans recuire (s'ajoute à la sélection de la cuisson)",
		[]string{"plan-seul"}},
	{"Ajouter le relief aux fonds publiés sans les recuire (s'ajoute à la sélection de la cuisson ; exclut -plan-seul)",
		[]string{"relief-seul"}},
	{"Ajouter les points d'apparition des joueurs aux sidecars publiés sans rien recuire (s'ajoute à la sélection de la cuisson ; exclut -plan-seul et -relief-seul)",
		[]string{"apparitions-seul"}},
	{"Verser les images « Vue 3D » du poste dans le dossier des fonds publiés sans rien recuire (s'ajoute à la sélection --maps ; exclut les autres gestes « seul » ; ne lit ni le jeu ni le catalogue)",
		[]string{"vue3d-seul", "vue3d-depuis"}},
	{"Produire le tableau avant / après (s'ajoute à une cuisson, à un plan seul, à un relief seul ou à des apparitions seules)",
		[]string{"rapport-tsv", "avant-dir"}},
}

// rapportsDemandes : où écrire le rapport en TSV, et où lire les sidecars d'avant.
type rapportsDemandes struct {
	tsv, avantDir string
}

// options est tout ce que la ligne de commande décide.
type options struct {
	// Sélection et sortie, communes à la cuisson et au plan seul.
	titleSlug, maps, outDir string
	natives, forge          bool
	avis                    string
	// variantesNatives : dossier des variantes des cartes natives, pour le plan par mode (cuisson et plan seul).
	variantesNatives string
	// Cuisson seulement.
	style string
	mpp   float64
	// Plan seul, relief seul et apparitions seules : trois gestes qui ne recuisent pas le fond, et qui s'excluent.
	planSeul, reliefSeul, apparitionsSeul bool
	// vue3dSeul et vue3dDepuis : le versement des images « Vue 3D » du dossier `vue3dDepuis` du poste (quatrième geste
	// « seul », qui exclut les trois autres).
	vue3dSeul   bool
	vue3dDepuis string
	// Tableau avant / après.
	rapports rapportsDemandes
	// poses : les options écrites sur la ligne de commande, pour refuser celles qu'un geste ignore.
	poses map[string]bool
}

// declareOptions déclare toutes les options de l'outil sur `fs`, liées à `o`.
func declareOptions(fs *flag.FlagSet, o *options) {
	fs.StringVar(&o.titleSlug, "title", title.DefaultSlug, "slug du titre")
	fs.StringVar(&o.maps, "maps", "", "clés de carte séparées par des virgules — dossier installé (native) "+
		"ou map_id UGC (Forge) ; vide = tout ce qui est installé")
	fs.StringVar(&o.outDir, "out-dir", "", "répertoire de sortie (défaut : PathResolver.MapBackgroundDir) ; "+
		"avec -plan-seul, le dossier des sidecars à compléter")
	fs.BoolVar(&o.natives, "natives", true, "traiter les cartes natives (cuites dans un module)")
	fs.BoolVar(&o.forge, "forge", true, "traiter les cartes Forge (posées depuis leur .mvar)")
	fs.StringVar(&o.style, "style", string(himap.StyleFondParDefaut), "habillage : "+stylesConnus())
	fs.Float64Var(&o.mpp, "mpp", 0, "cote du pixel en metres (0 = "+fmt.Sprintf("%.4f", himap.EchelleFondCarte)+", celle de production)")
	fs.StringVar(&o.avis, "avis", "", "fichier(s) d'avis du user, separes par des virgules : le premier donne la regle "+
		"(forme du rognage au maillage par carte), les suivants ignorer / reprendre ; vide = comportement d'avant")
	fs.StringVar(&o.variantesNatives, "variantes-natives", "", "dossier des variantes des cartes natives (<map_id>.mvar, rapatriees par mapnav-fetch -fichier map.mvar), "+
		"pour le plan par mode et pour les points d'apparition (-apparitions-seul) ; vide = le depot de variantes, dont les fichiers des cartes natives sont vides. Ne sert pas -relief-seul")
	fs.BoolVar(&o.planSeul, "plan-seul", false, "refait le plan des murs et l'image plan des sidecars publies, depuis leur maillage de navigation, sans recuire")
	fs.BoolVar(&o.reliefSeul, "relief-seul", false, "ajoute le relief (image, donnees, deux champs du sidecar) aux fonds publies : la carte est cuite en memoire, "+
		"le relief se projette dans le calage du sidecar publie, l'image du fond, le plan et le calage ne bougent pas")
	fs.BoolVar(&o.apparitionsSeul, "apparitions-seul", false, "ajoute aux sidecars publies les points d'apparition de joueur de la variante de chaque carte (champ spawns ; une carte native les lit dans les variantes de -variantes-natives) : "+
		"ni image, ni calage, ni plan, ni relief ne bougent ; une carte sans variante lisible est laissee intacte")
	fs.BoolVar(&o.vue3dSeul, "vue3d-seul", false, "verse dans le dossier des fonds publies les images « Vue 3D » rendues sur le poste (-vue3d-depuis) : "+
		"une image n'est versee que si son fond est publie, si elle est en WebP aux dimensions du calage et si la copie de calage qui l'accompagne est celle du sidecar ; "+
		"les autres sont ecartees avec leur motif. Le dossier du poste n'est jamais modifie")
	fs.StringVar(&o.vue3dDepuis, "vue3d-depuis", "", "dossier du poste qui porte les fichiers <cle>.calage.json et leurs images ; exige -vue3d-seul")
	fs.StringVar(&o.rapports.tsv, "rapport-tsv", "", "ecrit le rapport en TSV a ce chemin, une ligne par carte traitee")
	fs.StringVar(&o.rapports.avantDir, "avant-dir", "", "dossier des sidecars d'avant (colonne « ancres avant » du rapport TSV) ; exige -rapport-tsv")
}

// litOptions lit la ligne de commande. Une erreur de syntaxe est écrite sur `sortie` par le paquet
// flag ; la cohérence des options entre elles se vérifie dans `valide`.
func litOptions(args []string, sortie io.Writer) (options, error) {
	var o options
	fs := flag.NewFlagSet("mapfond-build", flag.ContinueOnError)
	fs.SetOutput(sortie)
	declareOptions(fs, &o)
	fs.Usage = func() { ecritAide(fs, sortie) }
	if err := fs.Parse(args); err != nil {
		return options{}, err
	}
	o.poses = map[string]bool{}
	fs.Visit(func(f *flag.Flag) { o.poses[f.Name] = true })
	return o, nil
}

// ecritAide écrit l'aide, les options rangées par geste.
func ecritAide(fs *flag.FlagSet, sortie io.Writer) {
	fmt.Fprintln(sortie, "Usage : mapfond-build [options]")
	for _, g := range gestes {
		fmt.Fprintf(sortie, "\n%s\n", g.titre)
		for _, nom := range g.options {
			f := fs.Lookup(nom)
			if f == nil {
				continue
			}
			fmt.Fprintf(sortie, "  -%s (défaut %q)\n      %s\n", f.Name, f.DefValue, f.Usage)
		}
	}
}

// valide est le SEUL endroit qui refuse une combinaison d'options : une option qu'un geste ignorerait
// en silence est une erreur, pas un réglage perdu.
func (o options) valide() error {
	if !himap.StyleFondValide(himap.StyleFond(o.style)) {
		return fmt.Errorf("habillage inconnu %q (connus : %s)", o.style, stylesConnus())
	}
	if o.nombreDeGestesSeuls() > 1 {
		return errors.New("-plan-seul, -relief-seul, -apparitions-seul et -vue3d-seul s'excluent : un geste à la fois")
	}
	if err := o.valideVue3DSeul(); err != nil {
		return err
	}
	if geste := o.gesteSeul(); geste != "" {
		var ignorees []string
		for _, nom := range []string{"style", "mpp"} {
			if o.poses[nom] {
				ignorees = append(ignorees, "-"+nom)
			}
		}
		if len(ignorees) > 0 {
			return fmt.Errorf("%s ne s'applique qu'à la cuisson, pas à %s", strings.Join(ignorees, " ni "), geste)
		}
	}
	if o.poses["variantes-natives"] && o.reliefSeul {
		return fmt.Errorf("-variantes-natives ne s'applique qu'à la cuisson, à -plan-seul et à -apparitions-seul, pas à %s", o.gesteSeul())
	}
	if !o.natives && !o.forge {
		return errors.New("-natives=false et -forge=false : aucune carte à traiter")
	}
	if o.rapports.avantDir != "" && o.rapports.tsv == "" {
		return errors.New("-avant-dir exige -rapport-tsv")
	}
	return nil
}

// optionsSansSensPourVue3D : les options qui décrivent une cuisson ou le jeu, que le versement des images « Vue 3D »
// ignorerait en silence.
var optionsSansSensPourVue3D = []string{"natives", "forge", "avis", "variantes-natives", "rapport-tsv", "avant-dir"}

// valideVue3DSeul refuse `-vue3d-depuis` sans `-vue3d-seul` (et l'inverse), et toute option que le versement ignorerait.
func (o options) valideVue3DSeul() error {
	if o.poses["vue3d-depuis"] && !o.vue3dSeul {
		return errors.New("-vue3d-depuis exige -vue3d-seul")
	}
	if !o.vue3dSeul {
		return nil
	}
	if o.vue3dDepuis == "" {
		return errors.New("-vue3d-seul exige -vue3d-depuis : le dossier du poste qui porte les images")
	}
	for _, nom := range optionsSansSensPourVue3D {
		if o.poses[nom] {
			return fmt.Errorf("-%s ne s'applique pas à -vue3d-seul : il verse des images, il ne cuit ni ne lit le jeu", nom)
		}
	}
	return nil
}

// gesteSeul nomme le geste qui ne recuit pas le fond (`-plan-seul`, `-relief-seul`, `-apparitions-seul`, `-vue3d-seul`),
// vide pour la cuisson.
func (o options) gesteSeul() string {
	switch {
	case o.planSeul:
		return "-plan-seul"
	case o.reliefSeul:
		return "-relief-seul"
	case o.apparitionsSeul:
		return "-apparitions-seul"
	case o.vue3dSeul:
		return "-vue3d-seul"
	}
	return ""
}

// nombreDeGestesSeuls compte les gestes « seul » demandés : plus d'un est refusé.
func (o options) nombreDeGestesSeuls() int {
	n := 0
	for _, pose := range []bool{o.planSeul, o.reliefSeul, o.apparitionsSeul, o.vue3dSeul} {
		if pose {
			n++
		}
	}
	return n
}
