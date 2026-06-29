# `aizen` — Command & Orchestration Guide

A local, offline-first toolkit. One static Go binary. Writes only under `~/aizen/`.

> **Setup once:** `aizen engine setup` (pulls the OSS model ladder via ollama). Everything else runs offline.
> **Sanity check anytime:** `aizen doctor` (ollama, models, swap, sandbox — read-only).
> **Global flags on any command:** `--no-model` (deterministic core, never calls a model) · `--json` (machine-readable) · `--deep` (route model calls to the big batch model; set it with `aizen engine use-deep <tag>`).

---

## TL;DR — the things you actually run

```bash
aizen doctor                          # is my setup healthy?
aizen ask --project alpha "..."       # ask, grounded in a project's knowledge
aizen scan ./repo                     # zero-tolerance secret/PII scan
aizen run "<cmd>" "<cmd>" ...         # several subcommands CONCURRENTLY
aizen loop --until-ok "<cmd>"         # repeat until it passes
aizen chat --project alpha            # interactive REPL, editable history
```

---

## 1. Core

| Command | What it does |
|---|---|
| `aizen ask "<q>"` | Ask the local model directly (no retrieval). |
| `aizen ask --project <name> "<q>"` | Hybrid RAG (BM25 → cosine) over that project; cites sources. `--no-model` prints ranked snippets only. Project names come from the built-ins (`general`, `science`, `profile`) plus any you register in `projects.conf`. |
| `aizen scan [path]` | FAIL on any secret/PII/clear token (zero-tolerance). `--git-only` scans only git-tracked files (what gets pushed). Usable as a pre-push hook. |
| `aizen doctor` | Health check: ollama, models, default model, swap, sandbox, workspace. Read-only. |
| `aizen backup <out.tar.gz> [--gpg <recipient>]` | Bundle learned state (packs, indices, config). `--gpg` encrypts. |
| `aizen restore <archive> <dest-dir>` | Restore a backup (path-traversal-guarded). |

## 2. Engine — the model layer (swap the brain)

| Command | What it does |
|---|---|
| `aizen engine setup [--minimal]` | Install ollama + pull the OSS ladder (idempotent). `--minimal` = 7b + embeddings only. |
| `aizen engine list` | Curated OSS catalog: pulled vs available. |
| `aizen engine pull <tag>` | Pull any ollama model (`gemma3`, `qwen2.5-coder:14b`, `deepseek-r1`…). |
| `aizen engine use <tag>` | Set the default model (writes `~/.config/aizen/env`). |
| `aizen engine use-deep <tag>` | Set the model used by `--deep` (e.g. `qwen2.5:32b`). |

> Swap the brain with one env var: `LLM_MODEL` / `LLM_BASE_URL` (ollama today, any OpenAI-compatible endpoint tomorrow). No workflow knows the difference.

## 3. Knowledge — RAG, packs, corpus

| Command | What it does |
|---|---|
| `aizen pack build <project>` | (Re)generate `packs/<project>.md` from repo + git log + MEMORY.md (+ model summary). |
| `aizen corpus ingest --source pdfs --project <p> <dir>` | Index research PDFs (pdftotext → scrub → chunk → embed). |
| `aizen corpus distill --source transcripts <jsonl>...` | Distill conversations → redacted, scope-tagged cards (raw chat discarded). Needs a model. |

### Registering your own projects

Built-in project scopes are `general`, `science`, and `profile`. To add your own
project (with its source repo), create `~/aizen/projects.conf`:

```
# name = path-to-repo
alpha = /home/you/code/alpha
beta  = /home/you/code/beta
```

Each project gets its own isolated index DB under `~/aizen/index/<name>.db`.

### Scope tagging for distilled cards

`corpus distill` only stores a card if it can be tagged to exactly one scope
(cards mixing scopes are dropped). Scopes are defined in `~/aizen/scopes.conf`:

```
alpha: alpha, widget
beta: beta, gadget
```

With no `scopes.conf`, nothing is auto-tagged (a safe default).

## 4. Model-assisted writing (deterministic core + optional model)

| Command | What it does |
|---|---|
| `aizen model humanize <file>` | Flag AI-writing tells; with a model, rewrite shorter/plainer (you edit by hand). |
| `aizen model commit-msg` | Commit message from the staged diff. |
| `aizen model changelog [--since <ref>]` | Human changelog from git log. |
| `aizen model memory-sync` | Report MEMORY.md pointers to files that no longer exist. |

## 5. Bug-bounty driver — drives an external toolkit, never modifies it

| Command | What it does |
|---|---|
| `aizen bb safe-check` | Verify the toolkit's safety invariants are intact (tripwire). Run this first. |
| `aizen bb learn` | Ingest your playbooks + quality gates → bb knowledge pack (read-only). |
| `aizen bb plan "<objective>" [--program <slug>]` | Propose exact toolkit commands; **executes nothing**. |
| `aizen bb run <module> --scope <f> [--authorize]` | Passive auto; **active needs `--authorize`** + scope + sandbox (snapshot + bwrap + netns lock). |
| `aizen bb explain <out-dir>` | Triage `evidence/*.jsonl` into leads vs finding_candidates. |

---

## 6. Orchestration

> aizen orchestrates **tasks** (its own subcommands), not LLM agents.
> The primitives are: **macros** (short words), **run** (parallel), **loop** (repeat).

### 6a. Keyword macros — `aizen <keyword>`
Short words that fire an action chain. List them with `aizen keyword list`. Built-ins:

| Keyword | Expands to |
|---|---|
| `scan` | `scan` |
| `save` | `backup aizen-backup.tar.gz` |
| `status` | `engine list` |

**Extend it yourself** — `~/.config/aizen/keywords.toml`:
```toml
[keywords]
audit  = "bb safe-check && scan"
brief  = "ask --project alpha 'what changed recently?'"
```
Unknown keyword → aizen suggests the closest match; never silent.

### 6b. `aizen run` — several subcommands CONCURRENTLY
Bounded goroutine pool, labeled output. Each action is scoped/read-only or snapshot-isolated, so parallel is safe.
```bash
aizen run "scan ./repo" "ask --project alpha 'status?'"
aizen run --fail-fast "scan ./repo" "bb safe-check"   # stop launching after first failure
```

### 6c. `aizen loop` — repeat on interval or until success
```bash
aizen loop --every 30s "scan ./repo"            # repeat on interval (Ctrl-C exits cleanly)
aizen loop --until-ok "scan ./repo"             # repeat until it passes, then stop
aizen loop --max 20 --every 1m "bb safe-check"  # bounded
```
A mutating/active command in a loop requires `--authorize`. (Fork-bomb guarded via `AIZEN_DEPTH`.)

### 6d. Compose them
```bash
# Wait until a scan passes, then snapshot your state:
aizen loop --until-ok "scan ./repo" && aizen save
```

---

## 7. Interactive session — `aizen chat`
REPL with **editable history** (not a TUI — plain REPL).
```bash
aizen chat                       # plain session
aizen chat --project alpha       # retrieve from alpha's index on every message
aizen chat --id review           # named session, persisted under ~/aizen/sessions/
```
In-session: `/edit <n>` rewrites message *n* and **replays everything after it** (deterministic re-run of the branch). `--no-model` works here too.

## 8. Extensibility — skills & plugins (declarative)

| Command | What it does |
|---|---|
| `aizen skill list` / `aizen skill show <name>` | Local skills from `~/aizen/skills/<name>/SKILL.md` (front-matter parsed). |
| `aizen plugin list` | Discovered plugins + the keywords they register. |
| `aizen plugin enable <name>` / `disable <name>` | Toggle a plugin (marker file). |

> The machinery is wired but `~/aizen/skills/` and `~/aizen/plugins/` start empty — drop a `SKILL.md` or a plugin manifest in to extend aizen without touching the binary.

---

## Independence cheat-sheet
- **No network? No proprietary API?** Everything above still runs — model calls fall back to local ollama; `scan` / `--no-model` need no model at all.
- **New machine?** `aizen restore <backup>` + `aizen engine setup` = your knowledge + models, rebuilt.
- **Swap the brain?** One env var (`LLM_MODEL` / `LLM_BASE_URL`). No workflow knows the difference.
- **Non-destructive:** aizen writes only under `~/aizen/`. It does not touch your project repos or system files, and operations are idempotent.
