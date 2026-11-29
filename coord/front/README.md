# Front COORD — parcours client

Interface web client de COORD (mission M-COORD-FRONT-01, issue #84) :
5 écrans (accueil tableau, création, dialogue de cadrage, ordre + devis,
suivi), 5 langues (fr, en, de, es, zh-Hans), responsive mobile-first,
données de démonstration clairement identifiées.

- Aucun framework, aucun outil de construction : HTML/CSS/JS purs.
- Tests : `python3 test-ui.py` (i18n, clés, états, scripts) et
  `go test ./cmd/coord-front/` côté gateway.
- Installation de recette, configuration, bascule démo→réel et feuille
  de route Google/Drive : voir `../docs/front.md`.

La maquette historique du pilote (mission #25) reste dans
`../pilot/ui/`, intacte, source d'inspiration de ce front.

## Écran GitHub (M-COORD-FGH-01)

`js/ecrans/github.js` (route `/github`) : onboarding du repo GitHub du
client (token fine-grained collé, guide 3 étapes, carte d'état avec
badges d'expiration, lancement de mission GitHub par pull request).
Fail-closed : sans `activer:true` côté serveur, aucun formulaire. Le
jeton ne survit pas à la requête POST (ni localStorage ni affichage).
Documentation d'intégration (routes, codes, curl) : `../docs/front-github.md`.
Recette dédiée : `node test-ui-github.js` (16 scénarios spec §4.1 +
missions GitHub), en plus de `test-ui.py` et `test-ui-exec.js`.
