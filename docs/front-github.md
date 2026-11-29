# Front COORD — intégration GitHub (M-COORD-FGH-01)

Référence technique de l'écran `js/ecrans/github.js` (route `/github`) :
routes consommées, corps de requête, codes d'erreur et invariants de
sécurité. Sert aussi de base au guide client. Backend : M-COORD-AUTH-02
(spec v0.2, PR #171), inchangé par cette mission.

## Routes consommées

| Route | Méthode | Corps | Réponse 200 | Rôle |
| --- | --- | --- | --- | --- |
| `/api/github/partage` | GET | — | `{activer, partage}` avec `partage = {repo, login, masque, expiration, jours_restants, alerte, branche, pr}` ou `null` | état (fail-closed si `activer:false`) |
| `/api/github/partage` | POST | `{token, expiration}` (YYYY-MM-DD) | `{repo, login, expiration}` | saisie du jeton (validation serveur avant stockage chiffré) |
| `/api/github/partage` | DELETE | — | `{supprime: true}` | purge immédiate |
| `/api/github/mission` | POST | `{mission}` | `{branche, pr, url_pr, repo}` | branche `coord/missions/<m>` + fichiers + pull request |
| `/api/github/pousser` | POST | `{mission, chemin, contenu, message}` | `{branche, statut, chemin}` | écriture sur la branche (statut `POUSSE` ou `REPRISE` en cas de divergence) |

## Codes d'erreur → clés i18n

Le front mappe chaque code vers `github.erreur.<code>` (table
complète dans `js/langues/*.js`, 5 langues) ; code inconnu → message
générique `github.erreur.inattendue` (le front ne casse jamais sur un
code nouveau). Codes couverts : `TOKEN_ABSENT`, `TOKEN_INVALIDE`,
`EXPIRATION_REQUISE`, `EXPIRATION_INVALIDE`, `EXPIRATION_TROP_LONGUE`,
`AUCUN_REPO`, `PERIMETRE_TROP_LARGE`, `PERMISSIONS_INSUFFISANTES`,
`RYTME_DEPASSE`, `GITHUB_INJOIGNABLE`, `GITHUB_REFUS`,
`PARTAGE_DESACTIVE`, `GITHUB_NON_PARTAGE`, `TOKEN_EXPIRE`,
`NOM_INVALIDE`, `CHEMIN_HORS_COORD`, `CHEMIN_HORS_MISSION`,
`MISSION_INEXISTANTE`, `CORPS_INVALIDE`, `AUTH_REFUSEE`,
`SECRET_ILLISIBLE`, `INTERNE`.

## Invariants de sécurité (spec §3.1)

- Le jeton voyage UNIQUEMENT dans le corps d'un POST same-origin ;
  jamais dans une URL, jamais en query string.
- Rendu par `textContent` uniquement (`Coord.el`) : jamais
  `innerHTML`, XSS impossible par construction.
- `input type=password` + `autocomplete="off"` ; le jeton est vidé du
  champ avant même la réponse et n'est jamais réaffiché (même en
  erreur), jamais en localStorage, jamais en console.
- La carte d'état ne montre que le masque `••••xxxx` calculé par le
  serveur.
- Anti double-clic : le bouton est désactivé pendant l'appel (le
  serveur limite aussi à 10 req/s).

## Curl de recette

```sh
# état (session requise)
curl -s https://coord.anhydra.fr/api/github/partage
# saisie du jeton (remplacer TOKE et la date)
curl -s -X POST https://coord.anhydra.fr/api/github/partage \
  -H 'Content-Type: application/json' \
  -d '{"token":"github_pat_...","expiration":"2027-01-01"}'
# mission GitHub
curl -s -X POST https://coord.anhydra.fr/api/github/mission \
  -H 'Content-Type: application/json' -d '{"mission":"M-CLIENT-01"}'
# publication d'un fichier de mission
curl -s -X POST https://coord.anhydra.fr/api/github/pousser \
  -H 'Content-Type: application/json' \
  -d '{"mission":"M-CLIENT-01","chemin":"coord/missions/M-CLIENT-01/mission.md","contenu":"# Mission","message":"COORD : M-CLIENT-01"}'
# purge
curl -s -X DELETE https://coord.anhydra.fr/api/github/partage
```

## Recette automatisée

- `node test-ui-github.js` : 16 scénarios spec §4.1 + missions GitHub
  (fail-closed, erreurs correctives, anti double-clic, jeton absent de
  localStorage, badges/alertes, déconnexion, remplacement, REPRISE,
  code inconnu).
- `python3 test-ui.py` : parité i18n 5/5, clés utilisées, scripts,
  exécution JS.
- `node test-ui-exec.js` : démarrage complet sans exception.
