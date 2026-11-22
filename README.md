# Soulèu · Le forum provençal

Forum de Quentin Fuentes et Lisa Payan, réalisé en Go, HTML, CSS et MySQL. Les discussions portent sur la pétanque, la cuisine du Sud et les balades en Provence. Cette version adapte le [projet d’origine](https://github.com/LisaPayan/projet_forum/tree/c082812b1f4476188e58c041fdc8c9f13ba71c86) au [sujet Forum de la séance 1](https://moodle.learn.ynov.com/mod/resource/view.php?id=528852).

**[Ouvrir le forum](https://forum-souleu-fuentes.osc-fr1.scalingo.io/) · [Lire la discussion de démonstration](https://forum-souleu-fuentes.osc-fr1.scalingo.io/fil/1/messages) · [Vérifier la santé de l’application et de MySQL](https://forum-souleu-fuentes.osc-fr1.scalingo.io/health)**

## Architecture

Le navigateur se connecte en HTTPS au routeur Scalingo, qui transmet la requête à un seul conteneur S. Le binaire `souleu` sert les pages et les fichiers statiques embarqués. Les paquets `client/` traitent les formulaires et rendent le HTML. Les paquets `server/` exécutent la logique métier et les requêtes SQL. Les deux parties communiquent en mémoire dans le même processus. Le seul port en écoute est `PORT` et les routes internes `/api/*` sont inaccessibles depuis Internet.

La base MySQL Starter 512 conserve les utilisateurs, catégories, fils, messages et réactions. Le processus `postdeploy` applique les migrations versionnées et prépare les trois catégories. Un verrou MySQL sérialise les migrations concurrentes et une empreinte détecte toute modification d’un script déjà appliqué. [Schéma initial](server/migrations/001_initial.sql) · [Procfile](Procfile)

## Lancer en local

Avec Go 1.25 et MySQL 8.4, exécuter les commandes à la racine du dépôt. Docker Compose peut fournir la base locale.

1. Copier `.env.example` vers `.env`. Choisir des valeurs distinctes pour `DB_PASSWORD`, `MYSQL_ROOT_PASSWORD` et `JWT_SECRET` (au moins 32 caractères pour ce dernier).
2. Exécuter `docker compose up -d --wait mysql`, ou renseigner les paramètres d’une base MySQL locale déjà disponible.
3. Lancer `go run . seed` puis `go run .`. Ouvrir `http://localhost:8080`.

Le fichier `.env` est facultatif. Définir les variables dans le terminal permet de lancer les mêmes commandes. Pour exécuter les tests d’intégration, réserver une base distincte et affecter son URL à `TEST_MYSQL_URL`.

Le 22 novembre 2026, sur Windows, `go run .` a démarré avec les variables du terminal, une base MySQL locale et aucun fichier `.env`. L’accueil et `/health` ont tous les deux répondu HTTP 200.

```sh
gofmt -l .
go vet ./...
go build ./...
go test -count=1 ./...
```

## Configuration

| Variable | Utilisation |
| --- | --- |
| `PORT` | Port du serveur web, fourni par Scalingo. En local, 8080 par défaut. Les commandes de migration et d’initialisation n’en dépendent pas. |
| `JWT_SECRET` | Clé de signature des sessions. Son absence empêche le démarrage du serveur. |
| `SCALINGO_MYSQL_URL`, `DATABASE_URL` | URL de connexion. Celle de l’addon a priorité. |
| `DB_HOST`, `DB_PORT`, `DB_NAME`, `DB_USER`, `DB_PASSWORD` | Paramètres locaux utilisés en l’absence d’URL. `DB_PWD` est accepté pour les anciennes configurations. |
| `DB_TLS`, `MYSQL_CA_CERT` | Configuration TLS de la base. Le certificat d’autorité de Scalingo est pris en charge. |
| `COOKIE_SECURE`, `SCALINGO_APP_NAME` | Le cookie de session est `HttpOnly`, `SameSite=Lax` et `Secure` sur Scalingo. La session expire après quinze minutes. |
| `MYSQL_ROOT_PASSWORD` | Mot de passe d’administration pour le conteneur MySQL de développement. |
| `TEST_MYSQL_URL` | Base réservée aux tests d’intégration. |

## Reproduire le déploiement

La révision [`2653516`](https://github.com/Cromca/forum-souleu-scalingo/commit/26535162ae30c1c2c9e23938bb70e61e0e6180f3) a validé le déploiement automatique en production. Le TP utilise la région Paris standard `osc-fr1`, le buildpack Go, un conteneur S et un addon MySQL Starter 512. Pour le reproduire dans un nouvel environnement, choisir un nom disponible et vérifier le budget avant de provisionner les ressources.

```sh
APP=nom-disponible
scalingo --region osc-fr1 create "$APP"
scalingo --app "$APP" addons-add mysql mysql-starter-512
scalingo --app "$APP" scale web:1:S
scalingo --app "$APP" force-https --enable
```

Dans **Environment**, définir `JWT_SECRET` avec une valeur aléatoire et `COOKIE_SECURE=true`. L’addon fournit l’URL MySQL. Attendre que `scalingo --app "$APP" addons` affiche `running`. Pour les déploiements depuis GitHub, configurer l’Auto Deploy décrit ci-dessous. Pour reproduire une publication par archive, se placer sur la révision à déployer et exécuter les commandes suivantes.

```sh
git archive --format=tar.gz --prefix=forum/ -o forum.tar.gz HEAD
scalingo --app "$APP" deploy forum.tar.gz "$(git rev-parse HEAD)"
scalingo --app "$APP" deployments
```

Après le build, `web: souleu` démarre le serveur. `postdeploy: souleu seed` applique le schéma et initialise les catégories. Vérifier la page d’accueil et `/health`. Une réponse `503` de cette route signale que la base ne répond pas dans le délai de deux secondes. [Go sur Scalingo](https://doc.scalingo.com/languages/go/start) · [Déploiement par archive](https://doc.scalingo.com/platform/deployment/deploy-from-archive)

## CI et déploiement continu

La [GitHub Action](.github/workflows/ci.yml) contrôle le formatage, exécute `go vet`, compile le projet et lance les tests sur MySQL 8.4. Les changements exclusivement Markdown sont ignorés. Les tests couvrent notamment les sessions, la migration des anciens mots de passe, les droits auteur/tiers et le parcours web complet.

**Contrôle rouge / vert.** La [PR de vérification](https://github.com/Cromca/forum-souleu-scalingo/pull/1) a proposé un test de régression pour le processus `postdeploy`. Une erreur de compilation a [fait échouer le contrôle](https://github.com/Cromca/forum-souleu-scalingo/actions/runs/45017488340). La correction a [passé le même contrôle](https://github.com/Cromca/forum-souleu-scalingo/actions/runs/45017582650) avant la fusion.

**Auto Deploy sur `main`.** La configuration de Soulèu lie le dépôt GitHub privé `Cromca/forum-souleu-scalingo` à cette application. Un push de code ou une fusion sur `main` lance GitHub Actions. Scalingo attend la réussite des contrôles avant de construire la révision et d’exécuter `postdeploy`. Le compte qui a établi la liaison est collaborateur du seul forum. Les Review Apps automatiques sont désactivées. [Intégration GitHub](https://doc.scalingo.com/platform/deployment/deploy-with-github) · [Attente des contrôles CI](https://doc.scalingo.com/platform/app/scm-integration)

Pour reproduire cette configuration, utiliser un compte Scalingo autorisé sur l’application et associé au propriétaire du dépôt dans **Account → SCM Integrations**. Dans **Deploy → Configuration → GitHub**, choisir **Link repo**, le dépôt, la branche `main` et **Enable automatic deploys**. Pour vérifier la configuration, exécuter `scalingo --region osc-fr1 --app "$APP" integration-link`, puis comparer le SHA du dernier déploiement avec le commit de fusion sur GitHub.

**Vérification du 22 novembre 2026.** La [PR nº 3](https://github.com/Cromca/forum-souleu-scalingo/pull/3) teste la route publique `/health` avec MySQL disponible (200), puis avec le pool de test fermé (503). Une constante Go inconnue a [fait échouer la CI](https://github.com/Cromca/forum-souleu-scalingo/actions/runs/45020536991). Cette révision est restée hors de production. Après correction, la [CI de la PR](https://github.com/Cromca/forum-souleu-scalingo/actions/runs/45020729649) puis la [CI de la fusion sur main](https://github.com/Cromca/forum-souleu-scalingo/actions/runs/45021173128) ont réussi. À 13 h 14 min 38 s (Paris), Scalingo a lancé le déploiement `24cab65a` avec l’identité `scalingo-platform-scm`, sur le SHA de fusion `2653516`. Il a réussi en **32 secondes**. La route de santé et le fil de démonstration ont renvoyé HTTP 200.

Pendant la mise au point, le [script PowerShell](scripts/publier.ps1) a servi à publier la [correction de la recherche et des tris](https://github.com/Cromca/forum-souleu-scalingo/pull/2) après la [CI de la révision fusionnée](https://github.com/Cromca/forum-souleu-scalingo/actions/runs/45019765018). Les publications courantes passent désormais par l’intégration native.

## En cas de panne

```sh
APP=forum-souleu-fuentes
scalingo --app "$APP" logs --lines 200
scalingo --app "$APP" --addon mysql logs --lines 200
scalingo --app "$APP" deployments
scalingo --app "$APP" stats
```

**Incident observé.** Le premier build a réussi et le serveur a démarré, mais le déploiement `1560acd` a fini en `hook-error`. Dans les logs du processus `postdeploy`, `souleu seed` rejetait `PORT`. Ce processus ponctuel n’ouvre aucun port. La validation de `PORT` a été déplacée dans la branche de démarrage web. Le déploiement `0165503` a ensuite réussi et `/health` a confirmé la connexion à MySQL.

**Erreur provoquée en production.** Le 22 novembre à 12 h 37 min 32 s (Paris), une requête `GET /page-inconnue-controle-tp` a affiché la page 404 du forum. Le journal web a enregistré le chemin, le code 404 et une durée de 25,886 µs. À 12 h 38 min 40 s, la requête corrigée `GET /fil/1/messages` a renvoyé 200 en 3,797 ms. Le journal permet ici de remonter à une mauvaise URL, sans redémarrer l’application.

**Retour à une version saine.** Identifier le SHA d’une version réussie dans `deployments`, puis redéployer l’archive de cette révision. Pour un rollback de code, vérifier d’abord que la version choisie sait lire le schéma en place. [Rollback Scalingo](https://doc.scalingo.com/platform/app/rollback)

```sh
git archive --format=tar.gz --prefix=forum/ -o rollback.tar.gz "$SHA_SAIN"
scalingo --app "$APP" deploy rollback.tar.gz "$SHA_SAIN"
```

Le 22 novembre, un rollback réel a ramené la production de `ad11bc0` à `0165503` (déploiement `8047c8b8`). Le redéploiement de `ad11bc0` a ensuite réussi (`66f0230a`). Après chacune de ces opérations, `/health` a renvoyé 200 et le fil nº 1 contenait toujours sa réponse. Ces révisions de préparation ont le même code applicatif et se distinguent par un test de régression. [Historique des révisions testées](https://github.com/Cromca/tp-scalingo-souleu/compare/0165503...ad11bc0)

**Sauvegarde et restauration.** Créer une sauvegarde manuelle, lister les sauvegardes terminées et télécharger l’archive dans un dossier privé. Extraire le fichier SQL et le restaurer dans une base de récupération. Pour une base cible hébergée, ouvrir un tunnel vers l’application de récupération et utiliser le port local affiché. Contrôler ensuite les tables et relire un fil avec sa réponse. [Sauvegarder MySQL](https://doc.scalingo.com/databases/mysql/shared-resources/guides/backing-up) · [Restaurer MySQL](https://doc.scalingo.com/databases/mysql/shared-resources/guides/restoring)

```sh
scalingo --app "$APP" --addon mysql backups-create
scalingo --app "$APP" --addon mysql backups
scalingo --app "$APP" --addon mysql backups-download --backup "$ID_SAUVEGARDE"
# Pour une cible distante, dans un autre terminal
scalingo --app "$APP_RECUPERATION" db-tunnel -p 10000 SCALINGO_MYSQL_URL
mysql --host=127.0.0.1 --port=10000 --user="$UTILISATEUR_CIBLE" --password "$BASE_CIBLE" < "$FICHIER_SQL"
```

Le 22 novembre à 12 h 07 (Paris), la sauvegarde manuelle Scalingo `6b02ccfc99c3cd754c46c89a` est passée à `done`. Son archive de 2 159 octets a été téléchargée et restaurée dans une base MySQL locale vide. Les six tables ont passé `CHECK TABLE`. Le comptage en production puis sur la copie a donné un compte, un fil, une réponse, trois catégories, une migration et zéro réaction. La comparaison de l’auteur, du fil et du texte de la réponse a produit la même empreinte SHA-256 dans les deux bases.

## Recette et coût

Le 22 novembre 2026, la recette publique a confirmé la redirection HTTP **301** vers HTTPS, l’accueil et sa feuille de style, la page **404** et `/health` **200** avec `database=ok`. Un compte de recette s’est inscrit puis connecté, a ouvert un sujet, y a répondu et s’est déconnecté. Le cookie renvoyé par le serveur avait bien `Secure`, `HttpOnly`, `SameSite=Lax` et une durée de 900 secondes. Après déconnexion, le sujet restait lisible et le formulaire de création renvoyait vers la connexion. [Discussion de recette](https://forum-souleu-fuentes.osc-fr1.scalingo.io/fil/1/messages)

Depuis la console MySQL de l’addon, un `SELECT COUNT(*) FROM users WHERE pseudo = …` sur le pseudo du compte inscrit en ligne a renvoyé **1**. Le fil de démonstration et son message ont aussi été relus après le rollback et après la restauration de la sauvegarde.

La dernière recette de la version `602c2e3` a validé **23 contrôles en production**. Sur onze sujets temporaires, la recherche a retrouvé un titre sans tenir compte de la casse ni des accents, un auteur et une catégorie. Une recherche sans correspondance a affiché une liste vide. La première page contenait dix résultats et la seconde le onzième, sans doublon. Les liens de pagination et le formulaire de choix du nombre de résultats ont conservé le terme recherché. Les listes Pétanque, Cuisine et Nature ont reflété les changements de catégorie.

Avec onze réponses, le tri récent a inversé exactement l’ordre chronologique, y compris sur deux pages. Un vote positif a placé la réponse en tête du tri par popularité, un vote négatif l’a placée en dernière position, puis un second clic a annulé ce vote. Les compteurs ont successivement affiché `0/0 → 1/0 → 0/1 → 0/0`. Après suppression des onze sujets et de leurs réponses, leurs URL ont toutes renvoyé 404. Le fil de démonstration et son message restaient accessibles.

| Ressource en région standard | Quantité | Estimation pour 30 jours HT |
| --- | ---: | ---: |
| Conteneur S, 256 Mio | 1 | 7,20 € |
| MySQL Starter 512 | 1 | 7,20 € |
| **Total avant voucher** | | **14,40 €** |

Le relevé `scalingo stats` du 22 novembre indiquait **14 Mio sur 256 Mio**, un maximum de **18 Mio** et **1 % de CPU** après la recette. Ces mesures correspondent à une faible charge.

**Coût réel relevé le 22 novembre 2026 à 12 h 40 (Paris).** Pour les 41 premières minutes de fonctionnement, le service de facturation Scalingo attribue **0,01 € HT** au conteneur web et **0,01 € HT** à MySQL. Les processus ponctuels (7 minutes de `postdeploy` en taille M et 2 minutes en taille S) figurent à 0,00 € après arrondi sur leurs lignes. Le total provisoire du forum est donc de **0,02 € HT avant voucher**, sans surcoût disque.

À durée comparable, l’estimation de 14,40 € pour 30 jours représente 0,02 € par heure, soit environ 0,014 € pour 41 minutes de web et de base. Les processus ponctuels et l’arrondi par ligne expliquent le passage à 0,02 € sur le relevé. Le montant du mois complet dépendra de la durée d’utilisation. Le titulaire du compte a confirmé l’activation du voucher Ynov. [Tarifs Scalingo](https://scalingo.com/pricing) · [Tarifs MySQL](https://scalingo.com/databases/mysql) · [Suivi de consommation](https://doc.scalingo.com/platform/billing/consumption-reports)

Le [support de cours Ynov](https://moodle.learn.ynov.com/mod/folder/view.php?id=412508) traite de la terminaison HTTPS (p. 19), des tests en CI (p. 27), des métriques, de `/health` et du rollback (p. 30–32). Les [références Scalingo fournies en séance](https://moodle.learn.ynov.com/mod/resource/view.php?id=528840) complètent le sujet spécifique au forum.
