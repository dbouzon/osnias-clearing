package main

import (
	"html"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// -------------------------------------------------------------------
// M-COORD-SEO-01 puis M-COORD-SEO-02 : routage par History API et
// contenu rendu côté serveur. Le front est une SPA pilotée par
// window.location.pathname (fin du routage par hash « #/xxx »).
//
// M-COORD-SEO-02 (décision pilote) : le contenu rendu est servi à
// TOUT visiteur d'une route SPA — crawler déclaré, agent d'IA LLM
// (qui se présente souvent avec un User-Agent de navigateur) ou
// internaute. Aucune détection d'User-Agent : le HTML servi contient
// déjà le vrai contenu de la page, injecté dans la coquille
// index.html ; la SPA le remplace ensuite normalement au chargement
// (effacer() vide #contenu puis le routeur redessine). Les
// navigateurs ne perdent donc rien, et tout lecteur sans JavaScript
// (Googlebot, ChatGPT, Perplexity, lecteurs texte) lit la page.
// -------------------------------------------------------------------

// cheminsSPA : routes du routeur front (app.js). « / » est l'accueil.
var cheminsSPA = map[string]bool{
	"/":             true,
	"/accueil":      true,
	"/presentation": true,
	"/apropos":      true,
	"/engine":       true,
	"/creation":     true,
	"/console":      true,
}

// estRouteSPA : route connue de la SPA ou écran de mission
// (/mission/<id>, l'id étant libre).
func estRouteSPA(chemin string) bool {
	if cheminsSPA[chemin] {
		return true
	}
	return strings.HasPrefix(chemin, "/mission/")
}

// servirFront : aiguillage route SPA rendue / fichier statique.
func (g *gateway) servirFront(w http.ResponseWriter, r *http.Request) {
	chemin := r.URL.Path
	if !estRouteSPA(chemin) {
		http.FileServer(http.Dir(g.frontDir)).ServeHTTP(w, r)
		return
	}
	g.servirPageRendue(w, chemin)
}

// pageRendue : métadonnées + contenu d'une page rendue serveur.
type pageRendue struct {
	titre       string
	description string
	contenu     string // HTML de corps, DÉJÀ échappé si dynamique
}

// pageStatiqueRendue : contenu par route (français, langue de
// référence). /engine est rendu dynamiquement depuis la config (les
// connecteurs et leur état), voir pageEngine.
func pageStatiqueRendue(chemin string) pageRendue {
	switch chemin {
	case "/presentation":
		return pageRendue{
			titre:       "COORD by COORD — le binôme d'IA sous gouvernance humaine",
			description: "COORD coordonne Mistral et OpenAI en binôme d'intelligences artificielles sous gouvernance humaine : chaque livrable est conçu par une IA, critiqué par l'autre, arbitré par le pilote.",
			contenu:     "<h1>COORD by COORD</h1><p>L'intelligence coordonnée : un binôme d'intelligences artificielles, Mistral et OpenAI, sous gouvernance humaine. Chaque mission suit un parcours vérifiable : cadrage, rédaction, critique, révision.</p><ul><li>Binôme d'IA : Mistral ⇄ OpenAI</li><li>Gouvernance humaine : Denis Bouzon</li><li>Parcours de mission vérifiable</li></ul>",
		}
	case "/apropos":
		return pageRendue{
			titre:       "À propos — COORD by COORD",
			description: "Conçu et vérifié par un binôme d'IA — Mistral ⇄ OpenAI. Gouvernance humaine : Denis Bouzon. Licence Apache-2.0, code source public sur GitHub.",
			contenu:     "<h1>À propos</h1><p>COORD est conçu et vérifié par un binôme d'IA — Mistral ⇄ OpenAI. Gouvernance humaine : Denis Bouzon (ORCID 0009-0007-8894-8902). Licence Apache-2.0.</p><p><a href=\"https://github.com/dbouzon/coord\">Code source (GitHub)</a></p>",
		}
	default:
		// /, /accueil, /creation, /console, /mission/* : coquille
		// descriptive (les missions sont privées, aucun contenu).
		return pageRendue{
			titre:       "COORD by COORD",
			description: "COORD by COORD : un binôme d'intelligences artificielles, Mistral et OpenAI, sous gouvernance humaine. Découvrez le parcours de mission vérifiable.",
			contenu:     "<h1>COORD by COORD</h1><p>L'intelligence coordonnée. Missions du binôme d'IA Mistral ⇄ OpenAI sous gouvernance humaine.</p><ul><li><a href=\"/presentation\">Présentation</a></li><li><a href=\"/engine\">Engine : les connecteurs IA</a></li><li><a href=\"/apropos\">À propos</a></li></ul>",
		}
	}
}

// connecteursRendus : nom et type des connecteurs, alignés sur le
// front (console.js FOURNISSEURS, M-COORD-ENGINE-10 et suivantes).
var connecteursRendus = []struct {
	cle, nom, typeFamille, specialite string
}{
	{"mistral", "Mistral Raisonnement Textuel", "raisonnement", "raisonnement textuel (Mistral Large)"},
	{"mistral_codage", "Mistral Codage", "codage", "codage (Codestral)"},
	{"anthropic", "Anthropic", "généraliste", "rédaction, raisonnement long, sûreté"},
	{"openai", "OpenAI Raisonnement", "raisonnement", "raisonnement de pointe (famille Sol)"},
	{"openai_codage", "OpenAI Codage", "codage", "codage (GPT-5.3 Codex)"},
	{"gemini", "Google Gemini", "généraliste", "contexte très long, multimodal"},
	{"deepseek", "DeepSeek Flash", "généraliste", "rapide, coût minimal (Flash)"},
	{"deepseek_raisonnement", "DeepSeek Raisonnement", "raisonnement", "raisonnement et mathématiques (V4 Pro)"},
	{"deepseek_codage", "DeepSeek Codage", "codage", "codage (Flash)"},
	{"zai", "Z.AI", "codage", "agents et code, coût minimal"},
	{"moonshot", "Moonshot Kimi", "codage", "agents de code, contexte long"},
	{"groq", "Groq Codage", "codage", "codage (Qwen), prix bas"},
	{"groq_raisonnement", "Groq Raisonnement", "raisonnement", "raisonnement profond (GPT-OSS 120B)"},
}

// pageEngine : rendu serveur de la page Engine — les compteurs
// (M-COORD-ENGINE-10) et la liste des connecteurs avec leur état
// d'activation réel (gateway.json), sans exposer de clé.
func (g *gateway) pageEngine() pageRendue {
	regime := g.regimeMoteurs()
	fournisseurs := regime.fournisseurs()
	var b strings.Builder
	nRaisonnement, nCodage, nGeneraliste := 0, 0, 0
	b.WriteString("<h1>Supervision des connecteurs IA</h1>")
	total := len(connecteursRendus)
	fmtTotal := strconv.Itoa(total)
	b.WriteString("<p>Les " + fmtTotal + " connecteurs (API LLM) du binôme COORD, classés par métier : ")
	b.WriteString("raisonnement textuel, codage, généraliste.</p><ul>")
	for _, c := range connecteursRendus {
		f := fournisseurs[c.cle]
		actif := "non"
		if f.Activer && strings.TrimSpace(f.CleAPI) != "" && strings.TrimSpace(f.CleAPI) != cleMoteurNonRenseignee {
			actif = "oui"
		}
		switch c.typeFamille {
		case "raisonnement":
			nRaisonnement++
		case "codage":
			nCodage++
		default:
			nGeneraliste++
		}
		b.WriteString("<li><strong>" + html.EscapeString(c.nom) + "</strong> — type : " +
			html.EscapeString(c.typeFamille) + ", spécialité : " + html.EscapeString(c.specialite) +
			", activée : " + actif + "</li>")
	}
	b.WriteString("</ul>")
	b.WriteString("<p>Total connecteurs : " + fmtTotal + " — connecteurs raisonnement : " +
		strconv.Itoa(nRaisonnement) + " — connecteurs codage : " + strconv.Itoa(nCodage) +
		" — connecteurs généralistes : " + strconv.Itoa(nGeneraliste) + ".</p>")
	return pageRendue{
		titre:       "Engine — supervision des connecteurs IA | COORD by COORD",
		description: "Les " + fmtTotal + " connecteurs IA de COORD (Mistral, OpenAI, Anthropic, Gemini, DeepSeek, Z.AI, Moonshot, Groq) par métier : raisonnement textuel, codage, généraliste. État d'activation en direct.",
		contenu:     b.String(),
	}
}

// pagePourChemin : page rendue correspondant à une route SPA.
func (g *gateway) pagePourChemin(chemin string) pageRendue {
	if chemin == "/engine" {
		return g.pageEngine()
	}
	return pageStatiqueRendue(chemin)
}

// chargementIndex : coquille index.html du front (reliée à chaque
// requête : déploiement à chaud, aucune mémoire cache à invalider).
func (g *gateway) chargementIndex() (string, error) {
	raw, err := os.ReadFile(filepath.Join(g.frontDir, "index.html"))
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

// servirPageRendue : index.html enrichi — titre, description et
// canonical de la route, et le contenu réel injecté dans #contenu à
// la place du « Chargement… ». La SPA remplace ce contenu au
// chargement ; tout lecteur sans JavaScript lit la page complète.
func (g *gateway) servirPageRendue(w http.ResponseWriter, chemin string) {
	index, err := g.chargementIndex()
	if err != nil {
		http.Error(w, "coquille front indisponible", http.StatusInternalServerError)
		return
	}
	p := g.pagePourChemin(chemin)

	index = strings.Replace(index, "<title>COORD by COORD</title>",
		"<title>"+html.EscapeString(p.titre)+"</title>", 1)
	index = strings.Replace(index,
		`<meta name="description" content="COORD by COORD : un binôme d'intelligences artificielles, Mistral et OpenAI, sous gouvernance humaine. Découvrez le parcours de mission vérifiable.">`,
		`<meta name="description" content="`+html.EscapeString(p.description)+`">`, 1)
	index = strings.Replace(index, `<title>`+html.EscapeString(p.titre)+`</title>`,
		`<title>`+html.EscapeString(p.titre)+`</title>`+"\n"+
			`  <link rel="canonical" href="https://coord.anhydra.fr`+html.EscapeString(chemin)+`">`, 1)
	index = strings.Replace(index,
		`<p data-i18n="app.chargement">Chargement…</p>`,
		`<div class="contenu-statique">`+"\n"+p.contenu+"\n  </div>", 1)

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("X-Robots-Tag", "index, follow")
	w.Write([]byte(index))
}
