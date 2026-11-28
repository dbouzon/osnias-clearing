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

// M-COORD-SEO-01 : routes SPA connues, détection de crawler, rendu
// serveur et service d'index.html pour les navigateurs.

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

func TestEstCrawler(t *testing.T) {
	for _, ua := range []string{
		"Mozilla/5.0 (compatible; Googlebot/2.1; +http://www.google.com/bot.html)",
		"Mozilla/5.0 AppleWebKit/537.36 (KHTML, like Gecko; compatible; bingbot/2.0)",
		"facebookexternalhit/1.1",
	} {
		if !estCrawler(ua) {
			t.Fatalf("UA crawler non détecté : %s", ua)
		}
	}
	if estCrawler("Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 Chrome/120.0 Safari/537.36") {
		t.Fatal("un navigateur normal ne doit pas être traité comme crawler")
	}
}

// TestServirFrontCrawler : une route SPA vue par un crawler doit
// renvoyer du HTML rendu serveur (contenu indexable), pas la coquille.
func TestServirFrontCrawler(t *testing.T) {
	g := &gateway{frontDir: "."}
	req := httptest.NewRequest("GET", "/engine", nil)
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; Googlebot/2.1)")
	rec := httptest.NewRecorder()
	g.servirFront(rec, req)
	corps := rec.Body.String()
	if rec.Code != http.StatusOK {
		t.Fatalf("statut %d attendu 200", rec.Code)
	}
	if !strings.Contains(corps, "Supervision des connecteurs IA") {
		t.Fatal("la page crawler Engine doit porter le titre de la section")
	}
	if !strings.Contains(corps, "Total connecteurs : 11") {
		t.Fatal("la page crawler Engine doit lister les 11 connecteurs")
	}
	if strings.Contains(corps, "cleMoteurNonRenseignee") {
		t.Fatal("aucune clé ne doit apparaître dans le HTML crawler")
	}
}

// TestServirFrontNavigateur : même route, navigateur normal : la
// coquille SPA (index.html) doit être servie, 404 interdit.
func TestServirFrontNavigateur(t *testing.T) {
	_, fichier, _, _ := runtime.Caller(0)
	frontDir := filepath.Join(filepath.Dir(fichier), "..", "..", "..", "front")
	if _, err := os.Stat(filepath.Join(frontDir, "index.html")); err != nil {
		t.Skip("index.html absent du bac à sable de test Go")
	}
	g := &gateway{frontDir: frontDir}
	req := httptest.NewRequest("GET", "/engine", nil)
	req.Header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64) Chrome/120.0")
	rec := httptest.NewRecorder()
	g.servirFront(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("statut %d attendu 200 sur route SPA", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "COORD by COORD") {
		t.Fatal("la coquille index.html doit être servie au navigateur")
	}
}
