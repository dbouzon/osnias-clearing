"use strict";
/* Écran GITHUB (M-COORD-FGH-01, spec v0.2) : onboarding fluide du
 * repo GitHub du client.
 *
 *   - pas de partage  : guide 3 étapes (libellés exacts des écrans
 *     GitHub) + 2 champs (jeton fine-grained, expiration), un clic ;
 *   - partage actif   : carte d'état (repo, identité COORD = login,
 *     masque ••••xxxx, badges d'expiration, branche, PR) + actions
 *     « Remplacer le jeton » / « Déconnecter le repo » ;
 *   - lancement d'une mission GitHub (branche coord/missions/<m>,
 *     pull request, fusion toujours humaine).
 *
 * Fail-closed : sans activer:true côté serveur, aucun formulaire,
 * aucun message trompeur. Le jeton ne survit pas à la requête POST
 * (spec §3.1) : jamais en localStorage, jamais affiché, vidé dès
 * la fin de l'appel. */
(function () {
  function dateDansJours(n) {
    const d = new Date(Date.now() + n * 86400000);
    const m = String(d.getMonth() + 1);
    const j = String(d.getDate());
    return d.getFullYear() + "-" + (m.length < 2 ? "0" : "") + m +
      "-" + (j.length < 2 ? "0" : "") + j;
  }

  /* Message d'erreur par code serveur (spec §2.2 C) : clé i18n
   * github.erreur.<code> si elle existe, motif serveur sinon,
   * repli générique sinon. */
  function messageCode(rep) {
    const code = rep && rep.donnees && rep.donnees.code ? rep.donnees.code : "";
    if (code) {
      const cle = "github.erreur." + code;
      const texte = Coord.t(cle);
      if (texte !== cle) { return texte; }
    }
    if (rep && rep.donnees && rep.donnees.motif) { return rep.donnees.motif; }
    return Coord.t("github.erreur.inattendue");
  }

  function lien(url, classe, cle) {
    const a = document.createElement("a");
    a.href = url;
    a.target = "_blank";
    a.rel = "noopener noreferrer";
    a.className = classe;
    a.textContent = Coord.t(cle);
    return a;
  }

  function ligne(carte, cleLabel, valeur) {
    const l = Coord.el("div", "github-ligne");
    l.appendChild(Coord.el("span", "github-etiquette", cleLabel));
    const v = Coord.el("span", "github-valeur");
    v.textContent = valeur;
    l.appendChild(v);
    return l;
  }

  /* --- Guide 3 étapes + formulaire (spec §2.2) -------------------- */

  function blocGuide(cible) {
    const guide = Coord.el("div", "github-guide");
    guide.appendChild(Coord.el("h2", null, "github.guideTitre"));
    const ol = document.createElement("ol");
    ["github.guide1", "github.guide2", "github.guide3"].forEach(function (c) {
      const li = document.createElement("li");
      li.textContent = Coord.t(c);
      ol.appendChild(li);
    });
    guide.appendChild(ol);
    guide.appendChild(lien("https://github.com/settings/tokens?type=beta",
      "bouton discret", "github.docAide"));
    cible.appendChild(guide);
  }

  function blocFormulaire(contenu, erreur) {
    const carte = Coord.el("div", "carte");
    blocGuide(carte);

    carte.appendChild(Coord.el("label", null, "github.jeton"));
    const jeton = document.createElement("input");
    jeton.type = "password";
    jeton.id = "github-jeton";
    jeton.autocomplete = "off";
    carte.appendChild(jeton);
    carte.appendChild(Coord.el("div", "aide", "github.jetonAide"));

    carte.appendChild(Coord.el("label", null, "github.expiration"));
    const expiration = document.createElement("input");
    expiration.type = "date";
    expiration.id = "github-expiration";
    expiration.value = dateDansJours(60);
    carte.appendChild(expiration);
    carte.appendChild(Coord.el("div", "aide", "github.expirationAide"));

    const bConnecter = Coord.bouton("github.connecter", async function () {
      erreur.textContent = "";
      const token = jeton.value.trim();
      jeton.value = ""; /* le jeton ne survit pas à la requête (§3.1) */
      if (!token) {
        Coord.messageErreur(erreur, "github.erreur.TOKEN_ABSENT");
        if (jeton.focus) { jeton.focus(); }
        return;
      }
      bConnecter.disabled = true; /* anti double-clic (§3) */
      const rep = await Coord.requete("POST", "/api/github/partage", {
        token: token,
        expiration: expiration.value.trim()
      });
      bConnecter.disabled = false;
      if (rep.statut === 200 && rep.donnees && rep.donnees.repo) {
        const confirme = Coord.el("div", "confirme");
        confirme.appendChild(Coord.el("p", null, "github.succesTitre"));
        const p = Coord.el("p");
        p.textContent = Coord.t("github.succesTexte", {
          repo: rep.donnees.repo, login: rep.donnees.login
        });
        confirme.appendChild(p);
        contenu.textContent = "";
        contenu.appendChild(confirme);
        contenu.appendChild(Coord.bouton("github.voirRepo", function () {
          Coord.naviguer("/github");
        }, "principal"));
        return;
      }
      if (rep.statut === 401) {
        Coord.messageErreur(erreur, "github.erreur.AUTH_REFUSEE");
        return;
      }
      Coord.messageErreur(erreur, messageCode(rep));
    }, "principal");
    carte.appendChild(bConnecter);

    contenu.appendChild(carte);
    contenu.appendChild(erreur);
  }

  /* --- Carte d'état du partage (spec §2.3) ------------------------- */

  function blocEtat(contenu, partage, erreur) {
    const carte = Coord.el("div", "carte");
    carte.appendChild(Coord.el("h2", null, "github.carteTitre"));

    /* Repo (lien direct). */
    const lRepo = Coord.el("div", "github-ligne");
    lRepo.appendChild(Coord.el("span", "github-etiquette", "github.repoLabel"));
    const a = document.createElement("a");
    a.href = "https://github.com/" + partage.repo;
    a.target = "_blank";
    a.rel = "noopener noreferrer";
    a.textContent = partage.repo;
    lRepo.appendChild(a);
    carte.appendChild(lRepo);

    /* Identité COORD = login GitHub (badge). */
    const lId = ligne(carte, "github.identiteBadge", partage.login || "");
    lId.classList.add("github-identite");
    carte.appendChild(lId);

    /* Jeton masqué (jamais le token réel, §3.1). */
    carte.appendChild(ligne(carte, "github.jetonLabel", partage.masque || "••••"));

    /* Expiration + badge couleur (vert > 7 j, orange J-7, rouge J-1). */
    const lExp = ligne(carte, "github.expirationLabel",
      partage.expiration + " (" + Coord.t("github.jours", { n: partage.jours_restants }) + ")");
    const badge = Coord.el("span", "badge-etat");
    if (partage.alerte === "EXPIRE") {
      badge.classList.add("rouge");
      badge.textContent = Coord.t("github.expireBadge");
    } else if (partage.alerte === "J-1") {
      badge.classList.add("rouge");
      badge.textContent = "J-1";
    } else if (partage.alerte === "J-7") {
      badge.classList.add("orange");
      badge.textContent = "J-7";
    } else {
      badge.classList.add("vert");
      badge.textContent = "✔";
    }
    lExp.appendChild(badge);
    carte.appendChild(lExp);

    if (partage.alerte === "EXPIRE" || partage.alerte === "J-1" || partage.alerte === "J-7") {
      const bandeau = Coord.el("div", "bandeau-alerte");
      bandeau.textContent = Coord.t(partage.alerte === "EXPIRE" ?
        "github.expireBandeau" : "github.alerteBandeau");
      carte.appendChild(bandeau);
    }

    /* Branche et pull request de la mission courante. */
    carte.appendChild(ligne(carte, "github.brancheLabel", partage.branche || "—"));
    const lPr = ligne(carte, "github.prLabel", "");
    if (partage.pr && partage.pr > 0) {
      const aPr = document.createElement("a");
      aPr.href = "https://github.com/" + partage.repo + "/pull/" + partage.pr;
      aPr.target = "_blank";
      aPr.rel = "noopener noreferrer";
      aPr.textContent = "#" + partage.pr;
      lPr.appendChild(aPr);
    } else {
      const v = Coord.el("span", "github-valeur");
      v.textContent = Coord.t("github.prAbsente");
      lPr.appendChild(v);
    }
    carte.appendChild(lPr);

    /* Actions. */
    const actions = Coord.el("div", "github-actions");
    actions.appendChild(Coord.bouton("github.remplacer", function () {
      contenu.textContent = "";
      const erreurN = Coord.el("div");
      blocFormulaire(contenu, erreurN);
    }));
    actions.appendChild(Coord.bouton("github.deconnecter", async function () {
      if (!window.confirm(Coord.t("github.deconnecterConfirm"))) { return; }
      const rep = await Coord.requete("DELETE", "/api/github/partage");
      if (rep.statut === 200) {
        Coord.naviguer("/github");
        return;
      }
      Coord.messageErreur(erreur, messageCode(rep));
    }));
    carte.appendChild(actions);
    contenu.appendChild(carte);
    contenu.appendChild(erreur);

    blocMission(contenu, partage, erreur);
  }

  /* --- Lancement d'une mission GitHub (spec §2.5) ----------------- */

  function blocMission(contenu, partage, erreur) {
    const carte = Coord.el("div", "carte");
    carte.appendChild(Coord.el("h2", null, "github.missionTitre"));

    carte.appendChild(Coord.el("label", null, "github.missionNom"));
    const nom = document.createElement("input");
    nom.type = "text";
    nom.id = "github-mission";
    carte.appendChild(nom);
    carte.appendChild(Coord.el("div", "aide", "github.missionNomAide"));

    const resultats = Coord.el("div");

    const bCreer = Coord.bouton("github.missionCreer", async function () {
      erreur.textContent = "";
      resultats.textContent = "";
      const mission = nom.value.trim();
      if (!mission || mission.length > 120 || !/^[A-Za-z0-9.-]+$/.test(mission)) {
        Coord.messageErreur(erreur, "github.erreur.NOM_INVALIDE");
        return;
      }
      bCreer.disabled = true;
      const rep = await Coord.requete("POST", "/api/github/mission", { mission: mission });
      bCreer.disabled = false;
      if (rep.statut !== 200 || !rep.donnees) {
        Coord.messageErreur(erreur, messageCode(rep));
        return;
      }
      const p = Coord.el("p", "confirme");
      p.textContent = Coord.t("github.missionCreee", {
        branche: rep.donnees.branche, pr: rep.donnees.pr
      });
      resultats.appendChild(p);
      if (rep.donnees.url_pr) {
        resultats.appendChild(lien(rep.donnees.url_pr, "bouton discret", "github.voirPr"));
      }
    });
    carte.appendChild(bCreer);

    const bPublier = Coord.bouton("github.missionPublier", async function () {
      erreur.textContent = "";
      resultats.textContent = "";
      const mission = nom.value.trim();
      if (!mission || mission.length > 120 || !/^[A-Za-z0-9.-]+$/.test(mission)) {
        Coord.messageErreur(erreur, "github.erreur.NOM_INVALIDE");
        return;
      }
      bPublier.disabled = true;
      const rep = await Coord.requete("POST", "/api/github/pousser", {
        mission: mission,
        chemin: "coord/missions/" + mission + "/mission.md",
        contenu: "# " + mission + "\n\nOrdre de mission COORD.\n",
        message: "COORD : " + mission
      });
      bPublier.disabled = false;
      if (rep.statut !== 200 || !rep.donnees) {
        Coord.messageErreur(erreur, messageCode(rep));
        return;
      }
      const p = Coord.el("p", "confirme");
      const cle = rep.donnees.statut === "REPRISE" ?
        "github.missionReprise" : "github.missionPubliee";
      p.textContent = Coord.t(cle, {
        chemin: rep.donnees.chemin, branche: rep.donnees.branche
      });
      resultats.appendChild(p);
    });
    carte.appendChild(bPublier);

    carte.appendChild(resultats);
    contenu.appendChild(carte);
    contenu.appendChild(erreur);
  }

  /* --- Écran ------------------------------------------------------ */

  async function afficher(contenu) {
    contenu.appendChild(Coord.el("h1", null, "github.titre"));
    const erreur = Coord.el("div");

    const etat = await Coord.requete("GET", "/api/github/partage");
    /* Session perdue : message explicite, formulaire jamais affiché. */
    if (etat.statut === 401) {
      Coord.messageErreur(contenu, "github.erreur.AUTH_REFUSEE");
      return;
    }
    /* Fail-closed (§2.1) : sans activer:true, aucun formulaire. */
    if (!etat.donnees || etat.donnees.activer !== true) {
      const carte = Coord.el("div", "carte");
      const msg = document.createElement("p");
      msg.className = "aide";
      msg.textContent = Coord.t("github.desactive");
      carte.appendChild(msg);
      contenu.appendChild(carte);
      return;
    }
    if (etat.donnees.partage) {
      blocEtat(contenu, etat.donnees.partage, erreur);
      return;
    }
    blocFormulaire(contenu, erreur);
  }
  Coord.ecrans.github = afficher;
})();
