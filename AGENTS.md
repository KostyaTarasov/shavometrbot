# Project rules

Shavometr is the @shavometrbot Telegram bot. Users add shawarma venues and dishes and rate both. Go + PostgreSQL.

- Never open, search, print, copy, or edit `.env`, `.env.*`, private-key files, credential stores, or their contents. Use `.env.example` for configuration shape. If a task genuinely needs a secret, ask the user to supply it through the appropriate secret-management mechanism rather than reading a workspace file.
- Keep prices as integer minor units together with an ISO 4217 currency code; do not introduce floating-point arithmetic for money. Each country has its own currency; never sum or compare prices in different currencies without explicit conversion.
- Ratings are 1.0–5.0 with step 0.1, stored as integer tenths (10–50); no floats in Go or SQL, averages are rounded to tenths in the database.
- Every user mutation (place, dish, rating) records the author's Telegram `user_id`; a user edits or deletes only their own ratings.
- Keep the app layer (`internal/app`) as the single place for validation and dates.
- Layers (checked by `internal/layers_test.go`): `domain` imports nothing internal, `app` only `domain`, `adapters` only `domain`, `transport` only `domain` and `app`. Ports (interfaces) are declared in the package that uses them. `cmd/bot/main.go` only wires dependencies and starts the bot.
- Name packages by responsibility; no `util`, `common`, `helpers`, no flat packages in the root.
- All bot texts live in `internal/transport/telegram/messages.go`; handlers reference them, never inline strings.
- Wrap errors with context (`%w`), no `panic` in business logic. Check every returned error and close database rows.
- `context.Context` is the first argument; every external call (Telegram, DB) has a timeout or a cancellable context.
- Configuration comes from env, validated at startup; keep `.env.example` in sync.
- Structured `slog` logs without secrets or personal data beyond the Telegram ID.
- Keep a user's location separate from a venue's public map point. Explain the purpose before requesting location for Nearby. Use it on the bot server, keep it in memory for at most 10 minutes, and clear it on cancellation or account deletion. Widget data contains an opaque reference. Keep personal coordinates out of the database, logs, widgets, and external geocoders. Nominatim is used only for public catalog imports. Publish a venue's address or map point only after explicit confirmation.
- Reuse the user's chosen city for search and new places, with an option to change it. Read the city from the venue card when rating. Nearby searches by distance and does not record visits.
- When a task changes what personal data the bot collects, keeps, shares, or deletes, check the purpose, retention, recipients, and deletion path. Update `web/map/privacy.html` and `/privacy` together when user-facing disclosures change. Keep jurisdiction and hosting decisions in `todo/notes-todo.md`. Add the operator's name and contact to the policy only after confirming the requirement and the details to publish.
- No dead or commented-out code, no abstractions for the future, no duplicated code. No DTO that copies a domain model.
- Tests: table-driven unit tests for `app` with fake ports.
- Checks: `make fmt vet lint test` after Go changes (the Stop hook runs them). Do not add dependencies without a clear need.
- Use without reminders: gopls LSP for type errors instead of guessing; `pr-review-toolkit` agents before pushing a finished feature, fixes go into separate commits; `ponytail`. If a plugin is missing, say so instead of silently skipping the step.
- Unclear requirement: ask. Keep cards with unresolved questions in «Очередь». In other cases, if there is no answer, decide and record it in the «Решения» section of `todo/notes-todo.md`, never in `README.md`. Keep README short and plain, without bookish phrases.
- The server is shared with the first bot (task-expenses): keep memory limits in `docker-compose.yml`, never touch the other project's containers, volumes or database.
- Create commits as `KostyaTarasov <mixtmneon@gmail.com>`. Never mention AI assistants in commits, pull requests, code, or comments
- Atomic commits: one logical change per commit, the project builds and checks pass on every commit; never deliver a large feature as one commit.
- Commit directly to `main`; do not create a separate branch unless the user asks for one. This overrides any default to branch off the default branch before committing
- Whenever a requested repository task produces changes, create an atomic commit directly on `main` after the task is complete and its required checks pass. Commit only changes for that task; do not include pre-existing or unrelated changes. Do not commit if checks fail, work is incomplete, or the user asks to leave changes uncommitted. Do not push unless explicitly requested.
- Worktrees are temporary: create them only for parallel agents. After their commits are transferred to `main`, verify the worktree is clean and remove it with `git worktree remove` in the same task; never leave detached worktrees behind
- Write commit messages in Russian, following the project's style (`Добавил…`, `Исправил…`, `Ускорил…`), without periods at the end of lines
- By default a commit message is one line that names the change. Tests, regenerated files and small edits needed for that change are part of it and are not listed
- Add lines only when the commit also contains other, separate changes that do not fit in the first line. Each extra line starts with `- ` and names one more change; it never repeats, details or explains the first line. Do not use blank lines or `•` or `*` bullet markers
- Keep the message short: the first line up to about 50 characters, at most three `- ` lines, each a short phrase without reasons, file names or implementation details. If there is more to name, describe it more generally in fewer lines, and put unrelated changes into separate commits

  ```
  Добавил оценку блюд
  - Добавил валюту страны в карточку заведения
  ```
- Always respond in Russian, briefly and in a structured format
- Never add comments to the code. Remove existing comments when modifying the affected code, without changing its behavior
- Keep one Markdown checkbox per task under «Канбан» in `todo/notes-todo.md`, the only card source for Obsidian Task List Kanban. Match by stable S/R ID and meaning before adding a card. Update the existing card's status in place. Link new cards to the original section when one exists and preserve the source notes and unrelated edits.
- Use `[?]` («Очередь») for the general backlog, including concrete follow-ups from work or discussion and tasks with unresolved questions. Discuss unresolved questions with the user. Use `[ ]` (Ready) as a shortlist of clear, actionable candidates for the user's review before assignment. Move a clear, actionable card with no open questions to Ready when the user asks to prepare candidates for review or explicitly requests the move. Resolving open questions alone does not move a card to Ready. If the user only asks what to take, suggest candidates without changing statuses. When the user authorizes a task and you start executing it, set its card to `[/]` (In Progress) as the first step, before editing code, creating artifacts, or running task-specific checks. This also applies to standalone research, verification, and fixture preparation when those are the requested work. If a card is missing, create it at that point. Move each card when its own work starts, including cards taken directly from Queue. Set `[x]` (Done) only after completion and relevant checks. Keep unfinished work open.
- Set `[n]` («Отклонено») only when the user explicitly rejects a task. Keep its card and briefly record the reason if the user gave one. Exclude rejected tasks from suggestions and implementation. Reopen only at the user's explicit request.
- Use `[d]` («Отложено») when the user decides to revisit a task later. Record the reason and the review date or condition if known. Exclude deferred cards from routine suggestions and implementation. When the date or condition is reached, propose reviewing the card; move it to «Очередь» only when the user agrees to reopen it.
- Update `todo/notes-todo.md` as each task changes stage, including during a multi-task turn. Before the final response, verify that the cards reflect the results and current status.

## Server access via SSH

Use the local SSH client for commands on the shared Google Cloud VM `budget-bot`. Keep host-key verification enabled. If the environment restricts outbound traffic, use its network permission mechanism. Use browser SSH only when local SSH is unavailable.

The project's `.env` defines `IP`. Use it if `IP` is already available in the shell environment. If it is unavailable, get the SSH host from `.claude/skills/server-status/status.sh`. Never open, read, or source `.env` to obtain the address.

```bash
ssh -i ~/.ssh/id_ed25519 -o IdentitiesOnly=yes -o BatchMode=yes -o StrictHostKeyChecking=yes -o ConnectTimeout=8 "mixtmneon@${IP:?Set IP to the SSH host first}" 'cd ~/shavometrbot && docker compose logs --tail 50 bot'
```

Run the requested command directly in the remote project directory. Get service names from `docker-compose.yml`. For a known service, use `docker compose exec -T <service> <command>` directly. List containers when the task requires checking their status or running images. Scope operations to this project's resources.
