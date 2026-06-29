# bb-toolkit Knowledge Pack

## PLAYBOOKS.md

# Playbooks rentables

## IDOR / BOLA

1. Creer deux comptes ou deux roles autorises par le programme.
2. Capturer les requetes CRUD dans Burp.
3. Identifier IDs: numeric, UUID, slugs, account IDs, org IDs.
4. Rejouer la requete du compte A avec l'ID du compte B.
5. Prouver lecture/modification/suppression d'une ressource non autorisee.

Outils: Burp Repeater, Autorize, Logger++, `scan/linkfinder.sh`, `scan/params.sh`.

## Secrets

1. Scanner repos/assets autorises avec `scan/secrets.sh`.
2. Ne jamais copier un secret en clair dans le rapport.
3. Prouver le type et la portee sans abus.
4. Verifier les regles du programme sur les secrets.

Outils: TruffleHog, Gitleaks.

## API / GraphQL

1. Extraire endpoints JS.
2. Detecter `/graphql`, `/api/graphql`, `/v1/graphql`.
3. Tester introspection seulement si autorise.
4. Chercher BOLA par champ/objet/mutation.

Outils: `scan/graphql.sh`, Clairvoyance, GraphQLmap, GraphQL Raider.

## CORS

1. Chercher uniquement les endpoints qui retournent des donnees sensibles.
2. Verifier `Access-Control-Allow-Origin` avec une origine controlee.
3. Verifier `Access-Control-Allow-Credentials: true`.
4. Prouver que le navigateur peut lire la reponse authentifiee.

Outil: `scan/cors.sh`.

## Race condition

1. Chercher actions a etat: coupon, checkout, invitation, reset, withdraw, redeem.
2. Reproduire lentement.
3. Utiliser Turbo Intruder seulement si autorise.
4. Prouver l'impact financier ou privilege.

Outil: Turbo Intruder.


## QUALITY_GATES.md

# Quality gates

Objectif: reduire les faux signaux et ne remonter que ce qui peut etre reproduit.

## Regles

1. Toujours passer `--scope scope/program.scope` pour les programmes reels.
2. Garder `BB_RATE_PROFILE=safe` tant que les regles du programme ne disent pas autrement.
3. Ne jamais soumettre un `lead` tel quel.
4. Ne soumettre qu'un `finding_candidate` reproduit manuellement.
5. Toujours ajouter une preuve: URL, requete curl, screenshot ou HAR, impact, conditions de reproduction.
6. Filtrer les doublons connus avant de rediger.

## Niveaux de sortie

- `raw/`: sortie brute d'outil. Bruit attendu.
- `evidence/*.jsonl`: sortie normalisee et dedupliquee.
- `report/report.md` et `report/report.html`: rapport lisible construit depuis `evidence`.

## Lecture des statuts

- `lead`: piste interessante, pas une vulnerabilite.
- `finding_candidate`: signal assez solide pour verification manuelle.
- `confidence=high`: bonne preuve outil, mais pas garantie de payout.
- `confidence=medium`: a reproduire avant tout rapport.
- `confidence=low`: conserve pour tri, pas pour soumission.

## Bounty Decision Engine

Le workflow decisionnel vit dans `./bde.sh`:

```text
RAW_SIGNAL -> HYPOTHESIS -> TEST_PLANNED -> TESTED -> CONFIRMED -> REPORT_READY -> SUBMITTED -> PAID
```

Regles dures:

- `scope_confidence < 0.8`: pas de test actif.
- `reproducibility < 0.6`: pas de rapport.
- access control: au moins deux comptes ou contextes d'identite.
- state change: preuve avant/apres obligatoire.
- warning scanner seul: jamais `REPORT_READY`.
- `confidence < 0.75`: pas de `REPORT_READY`.
- CVE: preuve d'exposition et impact reel obligatoires.
- state-changing: preuve before/after obligatoire.
- `evidence_score < 80`: pas de `REPORT_READY`.
- replay actif: `policy check` obligatoire.
- `unknown_risk`: pas d'execution automatique.
- `replay execute`: seulement apres `replay plan` puis `replay dry-run`.
- test actif risqué: approbation locale via `approve test`.
- rapport final: approbation locale via `approve report`.
- soumission bug bounty: jamais automatisee par le toolkit.
- secrets: vault chiffre recommande avec `age` ou `gpg`.
- dashboard/export: aucun secret ni PII brute.
- OpenAPI/GraphQL/mobile/cloud-light: imports passifs uniquement.

Commandes utiles:

```bash
./bde.sh program audit acme
./bde.sh signal import acme out/run/evidence/findings.jsonl
./bde.sh hypothesis compile acme
./bde.sh finding score acme
./bde.sh finding gate acme hypothesis-id
./bde.sh evidence verify acme hypothesis-id
./bde.sh evidence score hypothesis-id
./bde.sh evidence complete hypothesis-id
./bde.sh policy check acme req.txt
./bde.sh request classify req.txt
./bde.sh replay plan acme --request req.txt --from userA --as userB
./bde.sh replay dry-run acme replay-plan-id
./bde.sh triage simulate hypothesis-id
./bde.sh next acme --explain
```

## Payout

Un rapport propre ne compense pas un faible impact. Les meilleurs retours viennent souvent de:

- auth bypass;
- IDOR/BOLA;
- SSRF exploitable;
- secrets verifies;
- account takeover;
- bugs API avec impact donnees;
- business logic.

## Priorisation argent

Utilise `report/queue.sh` sur les fichiers `evidence/*.jsonl`.

Score eleve a prioriser:

- `high/critical` avec `confidence=high`;
- secrets verifies;
- endpoints `billing`, `invoice`, `payment`, `account`, `admin`, `oauth`, `sso`;
- GraphQL/API avec auth et donnees utilisateur;
- CORS uniquement si une reponse sensible est lisible avec credentials;
- IDOR/BOLA reproduit entre deux comptes.

Score faible a repousser:

- headers manquants sans impact;
- version disclosure seul;
- CORS wildcard sans credentials ni donnees sensibles;
- content discovery sans controle d'acces;
- XSS reflection sans execution;
- GraphQL introspection seule si le programme la classe informative.


## README.md

# bb-toolkit

Toolkit local pour bug bounty et pentest web autorise.

BDE v1.0 is a decision, evidence, readiness and reporting engine. It is not an exploitation framework.

BDE cannot guarantee a CVE. It helps prepare responsible, evidence-based disclosures for potentially eligible vulnerabilities.

Mode v1.3 Field Intelligence:

- `./bde.sh field pack init|start|checkpoint|finish|review|export --sanitized`: pack terrain 2h safe-active avec hypotheses, evidence targets et stop-loss.
- `./bde.sh code import --path repo|summarize|entrypoints|auth-boundaries|dangerous-sinks|generate-hypotheses`: audit de code local autorise, statique/passif.
- `./bde.sh sast import-sarif|import-semgrep|import-codeql|import-slither|triage|promote`: import de resultats SAST, jamais report-ready seuls.
- `./bde.sh api import-openapi|auth-matrix|object-id-map|mass-assignment-candidates|test-plan`: intelligence API/OpenAPI.
- `./bde.sh graphql import-schema|import-introspection|mutations|object-map|generate-hypotheses`: intelligence GraphQL passive.
- `./bde.sh rbac init|add-role|add-account|add-object|matrix|hypothesis|evidence-plan`: matrice RBAC/IDOR avec comptes de test.
- `./bde.sh flow init|add-step|add-state|invariants|generate-hypotheses`: workflows business logic et invariants.
- `./bde.sh diff import-changelog|import-commits|import-git-diff|candidate-vulns|cve-hypotheses`: patch diff intelligence sans exploit.
- `./bde.sh oss add|score|lanes|cve-potential|plan`: selection OSS/CVE candidate safe et manuelle.
- `./bde.sh report score|improve|triager-objections|minimal-repro|platform-ready|cve-ready`: qualite rapport v2.
- `./bde.sh calibration status|from-outcomes|suggest|apply --dry-run|export`: calibration transparente depuis outcomes manuels.
- `./bde.sh playbook list|show|add-note|from-outcome|suggest`: playbooks personnels.
- `./bde.sh hunt today|start|choose-program|choose-lane|next|checkpoint|review`: mode chasse quotidien.
- `./bde.sh benchmark run --suite v2|explain|report --sanitized`: benchmark fake fixtures et bruit.
- `./bde.sh self-audit imports|dashboard|markdown|paths|shell|pii`: self-audit v2.

Mode v1.2 Bug Bounty OS:

- `./bde.sh policy import|show|check --asset --action|allowed-actions|denied-actions`: Policy Engine 2.0 scope/action safety.
- `./bde.sh program add|profile|score|compare|shortlist|roi-plan|risks`: selection de programmes et plan ROI.
- `./bde.sh graph init|import|show|high-value|stale|export`: graphe d'assets et surfaces prioritaires.
- `./bde.sh recon plan|import|run-safe|summary`: recon safe import-only/dry-run par defaut.
- `./bde.sh traffic import-har|import-burp|summarize|object-ids|suggest-hypotheses`: intelligence passive sur trafic manuel.
- `./bde.sh hypothesis generate|rank|explain|test-plan|kill`: moteur d'hypotheses high-ROI.
- `./bde.sh validate plan|checklist|evidence-needed|safety|promote`: validation safe, pas generation d'exploit.
- `./bde.sh evidence studio|timeline|manifest-record|verify-record|export-record`: studio de preuves local.
- `./bde.sh duplicate risk|explain` et `./bde.sh acceptance score|improve|objection-sim`: risque duplicate et acceptation triage.
- `./bde.sh outcome record|analyze|lessons|update-scoring`: boucle d'apprentissage depuis resultats manuels.
- `./bde.sh session start|checkpoint|next|log|stop|summary`: session de chasse controlee.
- `./bde.sh platform template|export-report|checklist`: adapters manuels, sans login ni soumission automatique.
- `./bde.sh tools health|plan|install-plan|verify`: outils optionnels et mode degrade sans installation auto.
- `./bde.sh self-audit`: audit interne BDE pour secrets, exports, commandes et fichiers sensibles.

Mode v1.0 terrain:

- `./bde.sh dev git-status|git-root|gitignore-check|git-init-safe|snapshot`: hygiene Git locale et protection contre les fichiers sensibles suivis.
- `./bde.sh dev precommit`: check v1.0 complet avant snapshot/commit local.
- `./bde.sh today|focus|review|inbox|blockers|status`: UX operateur pour savoir quoi faire maintenant.
- `./bde.sh trial checkpoint <program>` et `./bde.sh trial export-summary --sanitized`: protocole terrain safe-active et export propre.
- `./bde.sh metrics time|blockers|abandoned|almost-ready|export --sanitized`: metriques terrain et ROI sans fuite.
- `./bde.sh dashboard build --sanitized`: dashboard local sans secrets ni evidence brute.
- `./bde.sh portfolio build|export-public|architecture|safety-model|benchmark-summary`: portfolio sanitise.
- `docs/V1_SCOPE.md`, `docs/QUICKSTART.md`, `docs/FIELD_TRIAL.md`, `docs/PORTFOLIO.md`, `docs/READINESS_GATES.md`: documentation v1.0.

Structure principale:

- `~/tools/recon`: subdomaines, crawl, URLs, helpers de pipeline.
- `~/tools/web`: scanners et outils web.
- `~/tools/wordlists`: payloads et wordlists.
- `~/tools/templates`: templates Nuclei.
- `~/tools/learning`: docs OWASP.

Scripts utiles:

- `bde.sh doctor`: verifie le noyau Bounty Decision Engine.
- `bde.sh db validate|migrate|status|backup|doctor`: schema stable, migrations et sauvegarde des JSONL.
- `bde.sh storage init --backend sqlite|import-jsonl|query`: backend SQLite optionnel pour stats/dashboard.
- `bde.sh workspace [slug|--global]`: vue analyste locale pour savoir quoi tester maintenant.
- `bde.sh dashboard build|export`: dashboard HTML/JSON local, sans secrets bruts.
- `bde.sh lab list|seed|run-benchmark|expected-findings|score`: benchmark local golden dataset.
- `bde.sh metrics funnel [program|--global]|modules|module|conversion|noise|roi`: funnel et reputation module.
- `bde.sh score calibrate|explain|weights|reset`: calibration locale des poids ROI.
- `bde.sh program audit <slug>`: score ROI du programme et decision d'investissement.
- `bde.sh asset import <slug> assets.txt`: inventaire assets + score de fraicheur.
- `bde.sh signal import <slug> findings.jsonl`: convertit les sorties evidence en signaux decisionnels.
- `bde.sh hypothesis compile <slug>`: fusionne les signaux en hypotheses dedupliquees.
- `bde.sh finding score <slug>`: priorise les hypotheses par ROI potentiel.
- `bde.sh evidence add <slug> --type request|response|screenshot|state_change|diff`: stocke une preuve redactee.
- `bde.sh evidence graph <slug> <id>`: affiche le graphe preuve/signaux/comptes/tenants.
- `bde.sh evidence pack <slug> <id>`: genere un evidence pack local.
- `bde.sh evidence score|missing|complete <id>`: score de completude de preuve.
- `bde.sh account add <slug> <name> --tenant <tenant> --role <role> --cookie-file file`: ajoute un profil multi-compte dans `vault/`.
- `bde.sh replay plan|dry-run|execute <slug>`: workflow replay controle avec policy, risque et approbation.
- `bde.sh replay compare <slug> --request req.txt --from userA --as userB`: replay read-only par defaut.
- `bde.sh dedup run <slug>`: groupe les signaux par fingerprint stable.
- `bde.sh watch snapshot|diff|score|high-value <slug>`: freshness watcher.
- `bde.sh roi log-time|set-result|dashboard|programs|bugclasses`: suivi rendement.
- `bde.sh audit init|coverage|report`: mode audit/pentest client.
- `bde.sh import request|har|burp|zap <slug> <file>`: import manuel/Burp/HAR/ZAP vers signaux.
- `bde.sh import openapi openapi.json --program <slug>`: import passif OpenAPI.
- `bde.sh import graphql schema.json --program <slug>`: import passif GraphQL.
- `bde.sh mobile import analysis.json --program <slug>`: import passif mobile.
- `bde.sh cloud import|passive|signals <slug>`: mapping cloud-light passif.
- `bde.sh security doctor`: controles locaux de securite du toolkit.
- `bde.sh vault init|encrypt|decrypt|status|rotate`: chiffrement optionnel du vault via `age` ou `gpg`.
- `bde.sh policy init|lint|check|explain <slug>`: moteur de politique avant replay.
- `bde.sh request classify|explain-risk req.txt`: classification du risque de requete.
- `bde.sh session add|check|list|rotate|test <slug>`: session store par compte.
- `bde.sh diff semantic respA respB`: diff semantique de reponses.
- `bde.sh next [slug|id|--global] [--json|--explain]`: prochaine action recommandee.
- `bde.sh kb list|show|suggest|checklist`: playbooks bug-class locaux.
- `bde.sh crypto taxonomy|checklist|signal`: blocs crypto/Web3 passifs pour wallet, CEX, DeFi, bridge et smart contracts.
- `bde.sh zeroday status|checklist|guardrails|lab-plan|fuzz-plan|disclosure-template`: workflow 0-day responsable, lab-only/scope autorise.
- `bde.sh zerosay status|checklist|guardrails`: alias deprecated; utilise `zeroday`.
- `bde.sh idea capture|backlog|triage|promote|abandon`: backlog d'idees de recherche et conversion en RAW_SIGNAL.
- `bde.sh cve checklist|eligibility|route|pack|draft|tracker`: pipeline CVE/GHSA/advisory prudent, sans surclaim ni soumission automatique.
- `bde.sh candidate promote|status|transition|next|close`: workflow "candidate unknown vulnerability".
- `bde.sh disclosure route|vendor|bug-bounty|github-advisory|cert|mitre|timeline|next`: planification de disclosure responsable.
- `bde.sh credit profile|set-name|attach|statement|export`: credit chercheur seulement si la politique l'autorise.
- `bde.sh prior-art search|cve|ghsa|advisories|add-reference`: recherche passive/manuelle d'anteriorite.
- `bde.sh notebook add|show|timeline|export`: carnet de recherche local sanitise.
- `bde.sh radar snapshot|diff|high-value|explain`: radar passif de changement et priorisation.
- `bde.sh almost-ready [explain finding-id]`: liste les pistes proches d'un rapport propre.
- `bde.sh kill-list list|add|explain|review`: abandon intelligent des pistes a mauvais ROI ou trop risquees.
- `bde.sh scenario init|run|evidence|promote`: DSL business logic en dry-run.
- `bde.sh triage simulate|explain|score`: simulation de triage severe.
- `bde.sh report benchmark|improve|missing <id>`: benchmark qualite rapport lie a un finding/hypothesis.
- `bde.sh approve test|report|export`: approbations humaines locales; pas de soumission auto.
- `bde.sh auditlog show|finding|export`: audit trail local.
- `bde.sh token inspect|compare|claims`: analyse JWT passive et redactee.
- `bde.sh queue list|next|start|done|skip`: file de next actions tracable.
- `bde.sh dev test-all|lint|regression|no-secrets`: checks de regression.
- `bde.sh provenance scan|report|licenses|sbom`: attribution outils tiers, licences et SBOM minimal.
- `bde.sh env doctor|export|check-tools|install-missing|versions`: reproductibilite locale et mode degrade si un outil manque.
- `bde.sh tools versions`: versions detectees des outils tiers.
- `bde.sh lab run-benchmark --full|expected-nonfindings|negative-controls|assert-blocked|score --precision-recall|report`: benchmark v0.5 avec controles negatifs et precision/recall.
- `bde.sh lab run-benchmark --adversarial --noise|adversarial-cases|noise-dataset|explain-failures`: benchmark v0.6 avec cas ambigus, faux positifs realistes et bruit scanner.
- `bde.sh benchmark baseline|compare|report --program <slug>`: comparaison hunt brut vs BDE scoring/next/evidence gates.
- `bde.sh confidence|uncertainty <id>`: reportability, incertitude, preuves manquantes et risque duplicate.
- `bde.sh evidence pack <slug> <id> --professional|export --sanitized|summary`: proof pack professionnel et export sanitise.
- `bde.sh report build <slug> <id> --style triager-first|pentest|executive|standard`: rapports adaptes au triage, pentest ou executive.
- `bde.sh triage objections|defend|weakness <id>`: objections probables et corrections avant soumission.
- `bde.sh memory show|add|learn|warn <program>`: memoire locale par programme.
- `bde.sh stoploss evaluate|explain|set|lift <program>`: stop-loss avance et mode priority/normal/opportunistic/paused/archived.
- `bde.sh chain build|candidates|score|evidence|report`: chain candidates a partir de signaux existants, sans test actif.
- `bde.sh retention status|set`, `cleanup expired-sessions|pii`, `archive encrypted`, `purge`: hygiene locale des donnees.
- `bde.sh portfolio build|case-study|metrics|methodology`: export carriere sanitise.
- `bde.sh export public-skeleton|private-backup` et `bde.sh security public-check|private-check`: separation public/prive.
- `bde.sh metrics precision-recall|false-positives|false-negatives|funnel --quality`: metriques qualite du funnel.
- `bde.sh metrics noise --by-module|--by-bugclass`: bruit par module ou bug class.
- `bde.sh score history|rollback`: historique et rollback des poids de calibration ROI.
- `bde.sh trial init|start|stop|review|export-summary`: protocole terrain controle pour programmes autorises.
- `bde.sh release check --strict|notes|package --internal|self-test --full` et `bde.sh version`: discipline release interne.
- `bde.sh readiness score --strict|field-trial|submission|portfolio|zeroday|crypto|cve|disclosure|credit|research|matrix`: gate go/no-go pour operation terrain, finding, recherche, portfolio et readiness globale.
- `bde.sh upstream list|shuvonsec status|audit|summarize|import --dry-run|map|assert-denylist`: integration passive/auditee de `shuvonsec/claude-bug-bounty`.
- `bde.sh readiness upstream shuvonsec`: verifie audit, denylist, licence, provenance, no-autopilot et no-credential-attack.
- `bde.sh explain next|score|gate|stop-loss|module`: explication des decisions BDE.
- `bde.sh dev property-tests|safety-tests|gate-tests|fuzz-parsers|fuzz-report`: tests de garde-fous et fuzzing interne local.
- `.github/workflows/bde-ci.yml`: CI privee possible avec compile, tests, bash syntax, report lint, security doctor et no-secrets.
- `bde.sh classify|cvss|cwe|owasp`: suggestions de mapping reporting.
- `bde.sh report lint <report.md|report-dir>`: linter anti-slop Python du moteur de decision.
- `recon/subs.sh <domain>`: enumere les sous-domaines puis probe HTTP.
- `recon/urls.sh <domain|hosts.txt>`: collecte URLs via `gau`, `waybackurls` et `katana`.
- `scan/nuclei.sh <urls.txt> [severity]`: scan Nuclei rate-limite.
- `scan/xss.sh <urls.txt>`: extrait URLs avec parametres puis lance Dalfox si disponible.
- `scan/dirscan.sh <urls.txt> [wordlist]`: fuzz de repertoires avec ffuf.
- `recon/ports.sh <hosts.txt>`: ports ouverts puis services HTTP.
- `recon/takeover.sh <hosts.txt>`: leads subdomain takeover via subjack.
- `recon/cloud.sh <keyword>`: enumeration cloud legere avec garde-fous.
- `scan/js.sh <urls.txt>`: fichiers JS, endpoints et indices de secrets.
- `scan/tech.sh <urls.txt>`: fingerprinting technique via httpx + WhatWeb.
- `scan/screens.sh <urls.txt>`: screenshots des surfaces vivantes via gowitness si installe.
- `scan/linkfinder.sh <urls.txt>`: extraction endpoints/params/secrets JS via xnLinkFinder + LinkFinder.
- `scan/crlf.sh <urls.txt>`: CRLF leads via crlfuzz.
- `scan/cors.sh <urls.txt>`: CORS evidence-gated.
- `scan/graphql.sh <urls.txt> [--probe]`: endpoints GraphQL et introspection legere.
- `scan/ferox.sh <urls.txt> [wordlist]`: discovery recursive feroxbuster.
- `scan/secrets.sh <repo-or-directory>`: TruffleHog + Gitleaks avec rapport redige.
- `scan/api.sh <urls.txt> <routes.kite>`: discovery API avec Kiterunner.
- `scan/params.sh <urls.txt>`: parametres caches via Arjun si installe.
- `hunt.sh <domain> --scope scope.txt [--program slug]`: pipeline recon -> URLs -> Nuclei -> XSS -> rapport fusionne; avec `--program`, les signaux alimentent BDE.
- `report/merge.sh <findings.jsonl...>`: rapport Markdown/HTML fusionne.
- `report/queue.sh <findings.jsonl...>`: file priorisee par potentiel bug bounty.
- `report/notify.sh <findings.jsonl...>`: envoi optionnel des meilleurs signaux via `notify` si configure.
- `report/lint.sh <report.md|report-dir>`: audit anti-slop des rapports Markdown.
- `programs/new-program.sh <slug> <domain> [platform]`: cree un dossier programme.
- `programs/run-program.sh <slug>`: lance le workflow complet sur un programme autorise.
- `programs/audit.sh <slug>`: audite le dossier programme et ses artefacts de qualite.
- `programs/triage.sh <slug> [run-dir]`: genere une synthese de triage.
- `programs/top-programs.sh [high|medium|all]`: affiche les programmes/payouts a prioriser.
- `programs/paying-targets.sh [all|web|web3|crypto|payments|cloud|identity|ai|mobile|unknown]`: liste avancee des cibles et plateformes qui payent.
- `programs/target-rank.py --profile money|web|crypto|cloud|identity|ai|mobile|all --region [europe|asia|americas|global] --top 25`: classe les cibles par potentiel.
- `programs/target-watch.sh [all|paid|likely_paid|unknown|vdp|no_bounty] [search]`: watchlist large, incluant VDP et cibles sans prime garantie.
- `programs/target-watch.sh --region [europe|asia|americas|global] [all|paid|likely_paid|unknown|vdp|no_bounty] [search]`: watchlist filtrable par region.
- `programs/target-scout.sh --region [europe|asia|americas|global] --status [paid|likely_paid|unknown|vdp|no_bounty|all] --top 30 [--niche] [search]`: shortlist de cibles peu saturées pour la prospection.
- `setup-gf-patterns.sh`: installe les patterns `gf` dans `~/.gf`.
- `install-go-tools.sh`: installe/met a jour les binaires Go dans `~/go/bin`.
- `install-seclists.sh`: clone `SecLists` en sparse checkout si le clone complet est trop lourd.
- `update-repos.sh`: met a jour les depots Git sous `~/tools`.

Par defaut les sorties sont dans `~/tools/scripts/bb-toolkit/out`.

Mode complet:

```bash
BB_EXTENDED=1 ./hunt.sh example.com --scope scope/program.scope
```

Le mode etendu ajoute LinkFinder/xnLinkFinder, CORS, GraphQL, feroxbuster, fingerprinting technique et screenshots. Il fait plus de requetes; garde-le pour les scopes qui autorisent clairement ce niveau de test.

Note Parrot OS: le paquet `seclists` est deja disponible dans `/usr/share/seclists`. Le script `scan/dirscan.sh` l'utilise automatiquement si le clone Git local `~/tools/wordlists/SecLists` n'est pas present.

Anti-faux signaux:

- Socle: ce projet n'est pas un fork d'un repo GitHub externe. Le BDE est un outil maison construit dans ce toolkit local, autour de tes scripts `hunt.sh`, `programs/`, `scan/` et `report/`.
- Lis `docs/origin-investigation.md` pour le detail de recherche locale sur l'origine du toolkit.
- Lis `docs/readiness-gates.md` pour les go/no-go avant terrain, portfolio et soumission manuelle.
- Lis `THIRD_PARTY_TOOLS.md` et `LICENSE_NOTES.md` apres `bde.sh provenance report` pour l'attribution des outils open source.
- ShuvonSec: le repo fiable identifie est `shuvonsec/claude-bug-bounty` (`https://github.com/shuvonsec/claude-bug-bounty.git`). Il est traite comme upstream optionnel, non fiable par defaut, pas comme base du BDE et pas comme fork. Aucun script upstream n'est execute automatiquement.
- Crypto/Web3: les blocs `crypto`, `crypto_wallet`, `crypto_cex`, `smart_contract` et `defi` sont passifs-first. Ils ne lancent pas de transaction, ne manipulent pas de fonds et ne stockent jamais de seed/private key.
- 0-day: le bloc s'appelle maintenant `zeroday`. L'ancien `zerosay` reste seulement un alias deprecated. BDE aide a structurer la recherche responsable, les hypotheses, la preuve et la disclosure; il ne cherche pas des 0-day sur Internet et ne genere pas d'exploit weaponized.
- Lis `docs/bounty-decision-engine.md` pour le workflow `RAW_SIGNAL -> REPORT_READY -> PAID`.
- Lis `QUALITY_GATES.md` avant d'utiliser le toolkit sur un programme reel.
- Lis `PLAYBOOKS.md` pour savoir quoi verifier manuellement selon le bug class.
- Burp: voir `burp/extensions.md`.
- Mets le scope dans `scope/*.scope`, puis passe `--scope`.
- Les resultats bruts restent dans `raw/`.
- Les resultats exploitables passent par `evidence/*.jsonl`.
- Les rapports sont generes depuis `evidence/*.jsonl`, pas depuis stdout brut.
- Les `leads` ne sont pas des vulnerabilites: il faut une reproduction manuelle avant soumission.

Rappel: n'utilise ces scripts que sur des scopes autorises: labs, CTF, machines qui t'appartiennent, ou programmes bug bounty dont les regles autorisent ces tests.


