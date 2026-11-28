package main

import (
	"html"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
)

// -------------------------------------------------------------------
// M-COORD-SEO-01 : routage par History API et rendu serveur pour les
// crawlers. Le front est une SPA pilotée par window.location.pathname
// (fin du routage par hash « #/xxx »). Trois rôles ici :
//
//  1. servir index.html pour toute route SPA connue (le serveur ne
//     doit JAMAIS renvoyer 404 sur /engine, /presentation, etc.) ;
//  2. pour les crawlers (Googlebot et consorts), renvoyer du HTML
//     rendu côté serveur : le contenu réel de la page, lisible et
//     indexable, sans exécuter le JavaScript de la SPA ;
//  3. tout le reste (assets, js, css, robots.txt, sitemap.xml) reste
//     servi par le FileServer inchangé.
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

// crawlers : User-Agents des principaux robots d'indexation et
// d'aperçu social. Détection par sous-chaîne, insensible à la casse.
var crawlers = []string{
	"googlebot", "bingbot", "yandexbot", "baiduspider", "duckduckbot",
	"slurp", "facebookexternalhit", "twitterbot", "linkedinbot",
	"applebot", "whatsapp", "telegrambot", "discordbot",
}

func estCrawler(userAgent string) bool {
	ua := strings.ToLower(userAgent)
	for _, c := range crawlers {
		if strings.Contains(ua, c) {
			return true
		}
	}
	return false
}

// servirFront : aiguillage route SPA / fichier statique / crawler.
func (g *gateway) servirFront(w http.ResponseWriter, r *http.Request) {
	chemin := r.URL.Path
	if !estRouteSPA(chemin) {
		http.FileServer(http.Dir(g.frontDir)).ServeHTTP(w, r)
		return
	}
	if estCrawler(r.Header.Get("User-Agent")) {
		g.servirPageCrawler(w, chemin)
		return
	}
	// Utilisateur normal : coquille SPA unique, le JavaScript route.
	http.ServeFile(w, r, filepath.Join(g.frontDir, "index.html"))
}

// pageCrawler : métadonnées + contenu d'une page rendue serveur.
type pageCrawler struct {
	titre       string
	description string
	contenu     string // HTML de corps, DÉJÀ échappé si dynamique
}

// pagesCrawler : contenu statique par route (français, langue de
// référence). /engine est rendu dynamiquement depuis la config (les
// connecteurs et leur état), voir pageEngine.
func pageStatiqueCrawler(chemin string) pageCrawler {
	switch chemin {
	case "/presentation":
		return pageCrawler{
			titre:       "COORD by COORD — le binôme d'IA sous gouvernance humaine",
			description: "COORD coordonne Mistral et OpenAI en binôme d'intelligences artificielles sous gouvernance humaine : chaque livrable est conçu par une IA, critiqué par l'autre, arbitré par le pilote.",
			contenu:     "<h1>COORD by COORD</h1><p>L'intelligence coordonnée : un binôme d'intelligences artificielles, Mistral et OpenAI, sous gouvernance humaine. Chaque mission suit un parcours vérifiable : cadrage, rédaction, critique, révision.</p><ul><li>Binôme d'IA : Mistral ⇄ OpenAI</li><li>Gouvernance humaine : Denis Bouzon</li><li>Parcours de mission vérifiable</li></ul>",
		}
	case "/apropos":
		return pageCrawler{
			titre:       "À propos — COORD by COORD",
			description: "Conçu et vérifié par un binôme d'IA — Mistral ⇄ OpenAI. Gouvernance humaine : Denis Bouzon. Licence Apache-2.0, code source public sur GitHub.",
			contenu:     "<h1>À propos</h1><p>COORD est conçu et vérifié par un binôme d'IA — Mistral ⇄ OpenAI. Gouvernance humaine : Denis Bouzon (ORCID 0009-0007-8894-8902). Licence Apache-2.0.</p><p><a href=\"https://github.com/dbouzon/coord\">Code source (GitHub)</a></p>",
		}
	default:
		// /, /accueil, /creation, /console, /mission/* : coquille
		// descriptive (les missions sont privées, aucun contenu).
		return pageCrawler{
			titre:       "COORD by COORD",
			description: "COORD by COORD : un binôme d'intelligences artificielles, Mistral et OpenAI, sous gouvernance humaine. Découvrez le parcours de mission vérifiable.",
			contenu:     "<h1>COORD by COORD</h1><p>L'intelligence coordonnée. Missions du binôme d'IA Mistral ⇄ OpenAI sous gouvernance humaine.</p><ul><li><a href=\"/presentation\">Présentation</a></li><li><a href=\"/engine\">Engine : les connecteurs IA</a></li><li><a href=\"/apropos\">À propos</a></li></ul>",
		}
	}
}

// connecteursCrawler : nom et type des connecteurs, alignés sur le
// front (console.js FOURNISSEURS, M-COORD-ENGINE-10).
var connecteursCrawler = []struct {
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

// pageEngine : rendu serveur de la page Engine pour les crawlers —
// les compteurs (M-COORD-ENGINE-10) et la liste des connecteurs avec
// leur état d'activation réel (gateway.json), sans exposer de clé.
func (g *gateway) pageEngine() pageCrawler {
	regime := g.regimeMoteurs()
	fournisseurs := regime.fournisseurs()
	var b strings.Builder
	nRaisonnement, nCodage, nGeneraliste := 0, 0, 0
	b.WriteString("<h1>Supervision des connecteurs IA</h1>")
	total := len(connecteursCrawler)
	fmtTotal := strconv.Itoa(total)
	b.WriteString("<p>Les " + fmtTotal + " connecteurs (API LLM) du binôme COORD, classés par métier : ")
	b.WriteString("raisonnement textuel, codage, généraliste.</p><ul>")
	for _, c := range connecteursCrawler {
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
	return pageCrawler{
		titre:       "Engine — supervision des connecteurs IA | COORD by COORD",
		description: "Les 11 connecteurs IA de COORD (Mistral, OpenAI, Anthropic, Gemini, DeepSeek, Z.AI, Moonshot, Groq) par métier : raisonnement textuel, codage, généraliste. État d'activation en direct.",
		contenu:     b.String(),
	}
}

// servirPageCrawler : page HTML complète, autonome et indexable.
func (g *gateway) servirPageCrawler(w http.ResponseWriter, chemin string) {
	var p pageCrawler
	if chemin == "/engine" {
		p = g.pageEngine()
	} else {
		p = pageStatiqueCrawler(chemin)
	}
	var b strings.Builder
	b.WriteString("<!DOCTYPE html>\n<html lang=\"fr\">\n<head>\n")
	b.WriteString("<meta charset=\"utf-8\">\n")
	b.WriteString("<meta name=\"viewport\" content=\"width=device-width, initial-scale=1\">\n")
	b.WriteString("<meta name=\"description\" content=\"" + html.EscapeString(p.description) + "\">\n")
	b.WriteString("<title>" + html.EscapeString(p.titre) + "</title>\n")
	b.WriteString("<link rel=\"canonical\" href=\"https://coord.anhydra.fr" + html.EscapeString(chemin) + "\">\n")
	b.WriteString("</head>\n<body>\n")
	b.WriteString("<header><p><strong><a href=\"/\">COORD by COORD</a></strong> — L'intelligence coordonnée.</p>")
	b.WriteString("<nav><a href=\"/presentation\">Présentation</a> · <a href=\"/engine\">Engine</a> · <a href=\"/apropos\">À propos</a></nav></header>\n")
	b.WriteString("<main>\n" + p.contenu + "\n</main>\n")
	b.WriteString("<footer><p>Conçu et vérifié par un binôme d'IA — Mistral ⇄ OpenAI. Gouvernance humaine : Denis Bouzon · Licence Apache-2.0</p></footer>\n")
	b.WriteString("</body>\n</html>\n")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("X-Robots-Tag", "index, follow")
	w.Write([]byte(b.String()))
}
