package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// M-COORD-SEO-02 : routes SPA connues et page rendue pour TOUS les
// visiteurs (crawlers, agents d'IA LLM, navigateurs) — plus aucune
// détection d'User-Agent.

func frontDirTest(t *testing.T) string {
	t.Helper()
	_, fichier, _, _ := runtime.Caller(0)
	dir := filepath.Join(filepath.Dir(fichier), "..", "..", "..", "front")
	if _, err := os.Stat(filepath.Join(dir, "index.html")); err != nil {
		t.Skip("index.html absent du bac à sable de test Go")
	}
	return dir
}

func TestEstRouteSPA(t *testing.T) {
	for _, c := range []string{"/", "/accueil", "/presentation", "/apropos", "/engine", "/creation", "/console", "/mission/xyz"} {
		if !estRouteSPA(c) {
			t.Fatalf("%s devrait être une route SPA", c)
		}
	}
	for _, c := range []string{"/style.css", "/js/app.js", "/robots.txt", "/sitemap.xml", "/api/console/etat"} {
		if estRouteSPA(c) {
			t.Fatalf("%s ne devrait pas être une route SPA", c)
		}
	}
}

// TestServirPageRendue : toute route SPA, quel que soit le
// User-Agent, doit renvoyer la coquille AVEC le contenu réel
// injecté, le titre et la description de la route.
func TestServirPageRendue(t *testing.T) {
	g := &gateway{frontDir: frontDirTest(t)}

	req := httptest.NewRequest("GET", "/engine", nil)
	req.Header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64) Chrome/120.0")
	rec := httptest.NewRecorder()
	g.servirFront(rec, req)
	corps := rec.Body.String()
	if rec.Code != http.StatusOK {
		t.Fatalf("statut %d attendu 200", rec.Code)
	}
	for _, attendu := range []string{
		"<title>Engine — supervision des connecteurs IA | COORD by COORD</title>",
		"Supervision des connecteurs IA",
		"Total connecteurs : 16",
		"contenu-statique",
		"COORD by COORD", // coquille (chrome, scripts, i18n)
	} {
		if !strings.Contains(corps, attendu) {
			t.Fatalf("la page rendue /engine doit contenir : %q", attendu)
		}
	}
	if !strings.Contains(corps, `<link rel="canonical" href="https://coord.anhydra.fr/engine">`) {
		t.Fatal("la page rendue doit porter son canonical")
	}
	if strings.Contains(corps, "cleMoteurNonRenseignee") {
		t.Fatal("aucune clé ne doit apparaître dans le HTML rendu")
	}

	// Même page SANS JavaScript exécuté (lecteur type ChatGPT) : le
	// contenu injecté suffit, et le placeholder de chargement a
	// disparu (l'attribut data-i18n, pas le mot isolé qui figure
	// aussi dans un commentaire d'incident du index.html).
	req2 := httptest.NewRequest("GET", "/presentation", nil)
	rec2 := httptest.NewRecorder()
	g.servirFront(rec2, req2)
	corps2 := rec2.Body.String()
	if !strings.Contains(corps2, "binôme d'intelligences artificielles") ||
		strings.Contains(corps2, `data-i18n="app.chargement"`) {
		t.Fatal("la page rendue /presentation doit contenir le texte réel, plus le placeholder de chargement")
	}
}

// TestServirFrontStatiques : les fichiers hors routes SPA restent
// servis par le FileServer inchangé (assets, robots, sitemap).
func TestServirFrontStatiques(t *testing.T) {
	g := &gateway{frontDir: frontDirTest(t)}
	req := httptest.NewRequest("GET", "/robots.txt", nil)
	rec := httptest.NewRecorder()
	g.servirFront(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Sitemap:") {
		t.Fatalf("robots.txt doit rester servi tel quel (statut %d)", rec.Code)
	}
}
