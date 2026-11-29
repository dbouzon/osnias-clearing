"use strict";
/* Écran CONNEXION (M-COORD-SRC-01, règle du pilote) : le moyen de
 * connexion désigne la source de travail —
 *   - « Se connecter avec Google » : compte Gmail, missions dans le
 *     Google Drive de la personne (analyse documentaire) ;
 *   - « Se connecter avec GitHub » : compte GitHub, missions dans un
 *     repo GitHub.
 * Chaque bouton n'apparaît que si sa source est configurée côté
 * serveur (fail-closed).
 *
 * M-COORD-FGH-02 : sous les boutons de connexion, un GUIDE PÉDAGOGIQUE
 * (ordre du pilote) présente le parcours au nouveau venu qui « comprend
 * rien » : ce qu'est COORD, les 3 étapes, les liens utiles. Visible
 * dans TOUS les cas (sources actives OU repli fail-closed). */
(function () {
  function boutonSource(cle, href, aide) {
    const b = document.createElement("a");
    b.className = "bouton principal";
    b.href = href;
    b.textContent = Coord.t(cle);
    const bloc = Coord.el("div");
    bloc.appendChild(b);
    if (aide) { bloc.appendChild(Coord.el("div", "aide", aide)); }
    return bloc;
  }

  function lienExterne(url, cle) {
    const a = document.createElement("a");
    a.href = url;
    a.target = "_blank";
    a.rel = "noopener noreferrer";
    a.className = "bouton discret";
    a.textContent = Coord.t(cle);
    return a;
  }

  function lienInterne(url, cle) {
    const a = document.createElement("a");
    a.href = url;
    a.className = "bouton discret";
    a.textContent = Coord.t(cle);
    return a;
  }

  /* Guide pédagogique du nouveau venu (M-COORD-FGH-02). */
  function carteGuide() {
    const carte = Coord.el("div", "carte guide-connexion");
    carte.appendChild(Coord.el("h2", null, "connexion.guide.titre"));
    const intro = document.createElement("p");
    intro.textContent = Coord.t("connexion.guide.intro");
    carte.appendChild(intro);
    const ol = document.createElement("ol");
    ["connexion.guide.etape1", "connexion.guide.etape2",
     "connexion.guide.etape3"].forEach(function (c) {
      const li = document.createElement("li");
      li.textContent = Coord.t(c);
      ol.appendChild(li);
    });
    carte.appendChild(ol);
    const liens = Coord.el("div", "github-actions");
    liens.appendChild(lienExterne("https://github.com/settings/tokens?type=beta",
      "connexion.guide.lienTokens"));
    liens.appendChild(lienInterne("/presentation", "connexion.guide.lienPresentation"));
    carte.appendChild(liens);
    const securite = document.createElement("p");
    securite.className = "aide";
    securite.textContent = Coord.t("connexion.guide.securite");
    carte.appendChild(securite);
    return carte;
  }

  async function afficher(contenu) {
    var googleActif = false;
    var githubActif = false;
    try {
      const e1 = await Coord.requete("GET", "/api/auth/google/etat");
      googleActif = e1.statut === 200 && e1.donnees && e1.donnees.activer === true;
    } catch (e) { /* fail-closed */ }
    try {
      const e2 = await Coord.requete("GET", "/api/auth/github/etat");
      githubActif = e2.statut === 200 && e2.donnees && e2.donnees.activer === true;
    } catch (e) { /* fail-closed */ }

    if (googleActif || githubActif) {
      const carte = Coord.el("div", "carte");
      if (googleActif) {
        carte.appendChild(boutonSource("app.googleConnexion", "/api/auth/google/login", "app.googleAide"));
      }
      if (githubActif) {
        carte.appendChild(boutonSource("app.githubConnexion", "/api/auth/github/login", "app.githubAide"));
      }
      contenu.appendChild(carte);
      contenu.appendChild(carteGuide());
      return;
    }

    /* Aucune source configurée : plus de repli de comptes démo
     * (ordre du pilote, M-COORD-ENGINE-03). Message sobre, puis le
     * guide pédagogique pour que le nouveau venu comprenne le
     * parcours avant même l'ouverture de la connexion. */
    const carte = Coord.el("div", "carte");
    const msg = document.createElement("p");
    msg.className = "aide";
    msg.textContent = Coord.t("app.connexionIndisponible");
    carte.appendChild(msg);
    contenu.appendChild(carte);
    contenu.appendChild(carteGuide());
  }
  Coord.ecrans.connexion = afficher;
})();
