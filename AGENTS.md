# Project rules

Shavometr — Telegram-бот @shavometrbot: пользователи сами добавляют заведения с шаурмой и их блюда, ставят оценки заведениям и конкретным блюдам. Go + PostgreSQL.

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
- When a task changes what personal data the bot collects, keeps, shares, or deletes, check the purpose, retention, recipients, and deletion path. Update `PRIVACY.md` and `/privacy` together when user-facing disclosures change. Keep jurisdiction and hosting decisions in `todo/notes-todo.md`. Add the operator's name and contact to the policy only after confirming the requirement and the details to publish.
- No dead or commented-out code, no abstractions for the future, no duplicated code. No DTO that copies a domain model.
- Tests: table-driven unit tests for `app` with fake ports.
- Checks: `make fmt vet lint test` after Go changes (the Stop hook runs them). Do not add dependencies without a clear need.
- Use without reminders: gopls LSP for type errors instead of guessing; `pr-review-toolkit` agents before pushing a finished feature, fixes go into separate commits; `ponytail`. If a plugin is missing, say so instead of silently skipping the step.
- Unclear requirement: ask. Keep cards with unresolved questions in «Очередь». In other cases, if there is no answer, decide and record it in the «Решения» section of `todo/notes-todo.md`, never in `README.md`. Keep README short and plain, without bookish phrases.
- The server is shared with the first bot (task-expenses): keep memory limits in `docker-compose.yml`, never touch the other project's containers, volumes or database.
- Create commits as `KostyaTarasov <mixtmneon@gmail.com>`. Never mention AI assistants in commits, pull requests, code, or comments
- Atomic commits: one logical change per commit, the project builds and checks pass on every commit; never deliver a large feature as one commit.
- Commit directly to `main`; do not create a separate branch unless the user asks for one. This overrides any default to branch off the default branch before committing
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
- Use `[?]` («Очередь») for the general backlog, including concrete follow-ups from work or discussion and tasks with unresolved questions. Discuss unresolved questions with the user. Use `[ ]` (Ready) as a shortlist of clear, actionable candidates for the user's review before assignment. When asked to prepare or move candidates, select eligible cards and move them to Ready. If the user only asks what to take, suggest candidates without changing statuses. Set `[/]` (In Progress) only when the user explicitly instructs you to start the task or to start selected Ready work, and implementation actually begins. Set `[x]` (Done) only after completion and relevant checks. Keep unfinished work open.
- Set `[n]` («Отклонено») only when the user explicitly rejects a task. Keep its card and briefly record the reason if the user gave one. Exclude rejected tasks from suggestions and implementation. Reopen only at the user's explicit request.
- At the end of every task, update `todo/notes-todo.md` to reflect the completed work and current status.
