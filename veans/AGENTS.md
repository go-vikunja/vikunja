# AGENT Instructions for veans

Things to know before touching this submodule that aren't obvious from
reading the code. The parent repo's `CLAUDE.md` covers the rest of Vikunja;
this file is veans-specific.

## Module layout

- `veans/` is its own Go module (`code.vikunja.io/veans`), separate from
  the parent. Don't try to import `code.vikunja.io/api/...` — that pulls
  XORM into the CLI binary. Wire types live in `internal/client/types.go`
  as plain JSON-tagged structs that mirror the parent models.
- License headers are enforced by `goheader` in `veans/.golangci.yml`.
  Every new `.go` file needs the AGPLv3 banner from
  `veans/code-header-template.txt` (a copy of the parent's, kept local
  so the linter resolves the path relative to this module).

## Building and testing

Mage targets:

```
mage build              # go build -o ./veans ./cmd/veans
mage test               # unit tests (go test -short ./...)
mage test:filter EXPR   # go test -short -run EXPR ./...
mage test:e2e           # e2e suite, builds first
mage lint / lint:fix    # golangci-lint
mage fmt                # go fmt ./...
mage clean              # remove the built binary
```

- The `Aliases` map in `magefile.go` routes bare names like `mage test` to
  `Test.All`. Without it, mage fails with "Unknown target specified".
- The e2e package's `TestMain` skips the suite under `-short`, like
  `pkg/webtests` in the parent repo. Without `-short` and without
  `VEANS_E2E_API_URL`, the e2e tests fail.
- E2e tests need a running Vikunja at `VEANS_E2E_API_URL`. The suite never
  starts one. Choose how it gets an admin:
  - `VEANS_E2E_TESTING_TOKEN`: the suite seeds its own user through
    `PUT /api/v2/test/users`, which **removes all other users**. Start the API
    with the same value in `VIKUNJA_SERVICE_TESTINGTOKEN`.
  - `VEANS_E2E_ADMIN_TOKEN=<jwt>`: skips the seed and uses this token. Use it
    against a Vikunja whose users must not change.
- To run them locally: build the API in the parent repo root
  (`mage build:build`), start it with an in-memory sqlite database
  (`VIKUNJA_DATABASE_TYPE=sqlite`, `VIKUNJA_DATABASE_PATH=memory`), a fixed JWT
  secret and the testing token, then run `mage test:e2e` in `veans/`.
- `mage test:e2e` hands its binary to the tests in `VEANS_BINARY`. Plain
  `go test ./e2e/` builds one per run. `VEANS_E2E_SKIP_BUILD=true` makes mage
  reuse `./veans`.
- CI: the `test-veans-e2e` job in `.github/workflows/test.yml` uses the
  `vikunja_bin` artifact of `api-build`; don't compile the API in a second
  workflow. The `veans-test` job runs the unit tests without waiting for it.

## Vikunja wire-format gotchas

veans targets the Huma-backed **`/api/v2`** exclusively (`apiBasePath` in
`internal/client/client.go`). v1 is frozen, and the kanban-bucket CRUD veans
relies on only exists on v2. Most failures surface when crossing the JSON
boundary. The list below is what's bitten me; if a new endpoint behaves
oddly, suspect one of these:

- **Lists come wrapped in the standard envelope.** Every v2 list returns
  `{"items":[...],"total":N,"page":N,"per_page":N,"total_pages":N}`, not a
  bare array, and there is no `x-pagination-total-pages` header anymore.
  Decode with the generic `Paginated[T]` helper. **Most lists are
  server-paginated** — their model's `ReadAll` applies a 50-item page limit:
  tasks, projects, labels, comments and bots. Page through those with
  `doListAll` until `page >= total_pages`; returning only page 1 silently
  truncates (>50 comments on a task is realistic). **Buckets and project
  views are the exception**: their `ReadAll` takes `_ int, _ int` and returns
  every row in one page, so fetch them with a single `doList` and unwrap
  `.items` — paging those would re-fetch the full set and duplicate it.
  Single-object responses (create/update/read of one entity) stay UNWRAPPED.
- **v2 flips the create/update verbs.** Creates are **POST** (v1 used PUT):
  projects, labels, tokens, bot users, project shares, task create,
  comments, relations, assignees, label-attach, bucket create. Task update
  is **PATCH** (see below). The bucket-task move is **PUT**.
- **Task update is `PATCH /tasks/{id}` with `application/merge-patch+json`**
  (`client.DoMerge` → `UpdateTask(*TaskPatch)`). Only the fields present in
  the body are written; absent fields are left intact. Build the body from
  `TaskPatch` (pointer fields, omitempty) — never a whole `client.Task`,
  whose no-omitempty `done`/`title` would clobber those columns on every
  call (this was issue #2962).
- **List search is `q`**, not v1's `s` (`ListParams.Q`). Task-list
  `filter`/`expand`/`page`/`per_page` keep their names.
- **`ProjectView.view_kind` and `bucket_configuration_mode` are
  strings**, not ints. The parent enums (`ProjectViewKind`,
  `BucketConfigurationModeKind`) have custom `MarshalJSON` that emits
  `"kanban"` / `"manual"` etc. Use the string constants in
  `internal/client/types.go`.
- **`Task.BucketID` is always 0** in `GET /tasks/:id`. The model has
  `xorm:"-"` on it — the actual bucket lives in a separate
  `task_buckets` table. Fetch with `?expand=buckets` and use
  `task.CurrentBucketID(viewID)` to read it.
- **Task updates do NOT move tasks between buckets.** The task↔bucket
  relation is row-shaped; use `client.MoveTaskToBucket()` which hits
  **`PUT /projects/{p}/views/{v}/buckets/{b}/tasks`** with a `{"task_id":N}`
  body (project/view/bucket all come from the URL). The Update path on the
  server only auto-moves on `done` flips.
- **`done` is tied to the view's done bucket.** Setting done=true moves the
  task into it, and moving a done task out un-marks it. So `scrapped` is
  done=false in the Scrapped bucket; `list --ready` treats a scrapped
  blocker as resolved. Create honors `bucket_id` on current servers.
- **Attachment upload answers 201 even when the file is rejected.** `POST
  /tasks/{id}/attachments` (multipart, field `files`) reports per-file
  failures in `errors`; `UploadTaskAttachment` turns those into an error.
- **Bot user creation is `POST /user/bots`**, not `/bots` — the routes
  are registered under the `/user` subgroup. Same prefix for
  `GET /user/bots`.
- **`APIToken.expires_at` is required.** The struct field has
  `valid:"required"` upstream; sending it omitted or zero fails
  validation. `MintBotToken` sends year 9999 for "no expiry".
- **Task descriptions and comments are HTML, not markdown.** The
  Vikunja web UI uses TipTap, which calls `getHTML()` on save. The
  stored field is therefore HTML. The agent prompt template
  (`internal/commands/prompt.tmpl`) teaches agents the canonical
  TipTap shapes — most importantly `<ul data-type="taskList">` +
  `<li data-type="taskItem" data-checked="false"><p>…</p></li>` for
  interactive checkboxes. We deliberately do **not** convert
  markdown↔HTML in the CLI; the agent writes HTML directly, which
  avoids lossy roundtrips on `--description-replace-old/new`. `veans
  show` displays the raw HTML; humans skim it fine.

## API token permissions

- Vikunja validates token `permissions` against `apiTokenRoutes`, a map
  built dynamically from registered routes. Group names are derived
  from the URL path (params stripped, joined by `_`). Examples:
  - `/projects/:project/views/:view/buckets/:bucket/tasks` →
    group `projects`, action `views_buckets_tasks`
  - `/tasks/:task/comments` → group `tasks_comments`, action `create`
- v1 and v2 deliberately share `(group, permission)` keys:
  `pkg/models/api_routes.go` normalizes the inverted verbs (v2 POST-create
  and v1 PUT-create both → `create`; v2 PUT/PATCH-update and v1 POST-update
  both → `update`), and `CanDoAPIRoute` consults both route tables, treating
  PATCH as an alias for the stored PUT. So `PermissionsForBot`'s scope map
  authorizes the v2 calls unchanged, including the PATCH task update.
- The bucket-task MOVE is `views_buckets_tasks_update` and the
  buckets-with-tasks LIST is bare `views_buckets_tasks`; bucket CRUD is
  `views_buckets_{create,update,delete}`. Older servers used `_put`/`_post`
  suffixes (and an order-dependent bare/`_put` collision), so the bot requests
  both naming schemes. A token minted by a veans build that predates the
  rename only holds the bare key, which the renamed server maps to the LIST:
  every bucket move then 401s (code 11) while reads work. `veans login`
  re-mints with the current scopes.
- `client.MintBotToken()` calls `GET /routes` and `PermissionsForBot()`
  grants only the intersection of what we want and what the server
  exposes. **Don't hard-code permission group names** — they drift
  across Vikunja versions, and discovery keeps the bot's grant valid
  across upgrades.

## Bot ownership and token minting

- Creating a bot via `POST /user/bots` automatically sets the bot's
  `bot_owner_id` to the calling user. Only the owner can mint tokens
  for the bot via `POST /tokens` with `owner_id=<bot_id>`. The init
  flow does these as a single human-JWT-authenticated batch.
- Bots have no password and **cannot** authenticate via `POST /login`.
  After init, `veans login` re-authenticates as the human (not the
  bot) and mints a fresh bot token.

## OAuth flow

- Vikunja's authorization server requires PKCE/S256 and accepts either
  `vikunja-…://` custom schemes or RFC 8252 loopback URIs
  (`http://127.0.0.1:NNN/`, `http://localhost:NNN/`, `http://[::1]:NNN/`).
  No client registration needed — `client_id` can be any consistent
  string (we use `veans-cli`).
- `internal/auth/oauth.go` binds a free port on 127.0.0.1, opens the
  browser, and captures the callback, while also accepting the redirect
  URL pasted on stdin (browser on another machine). The paste read goes
  through `ReadLineContext`, which polls stdin via `cancelreader` without
  consuming it: a plain blocked read left behind after the loopback wins
  would swallow init's next prompt and the bubbletea picker's keystrokes.
- The `Shutdown` defer uses `context.WithoutCancel(ctx)` so cancellation
  at the outer scope still drains the loopback server cleanly.
- Token exchange goes out as **JSON**. v2's `/oauth/token` accepts both JSON
  and form-encoded bodies (Huma picks the decoder off the `Content-Type`
  header), but the standard `golang.org/x/oauth2` client hard-codes form
  encoding and its own response shape, so we keep the hand-rolled
  `client.ExchangeOAuthCode` that speaks JSON.

## Credential store

- Lookup chain: keychain → env (`VEANS_TOKEN`) → file
  (`~/.config/veans/credentials.yml`, mode 0600, atomic-write + flock
  serialization). `XDG_CONFIG_HOME` is deliberately not honored —
  agent-only audience runs in a known environment, and the env var
  was a path-traversal seam for no real benefit.
- `Chain.Set` falls through to the next backend on error so a missing
  dbus on a CI runner doesn't block writes — the file backend is the
  reliable last-resort.
- File writes go through a tmp file + `Rename`, with `Chmod 0o600`
  re-asserted on the destination inode so a pre-existing wider mode
  is narrowed. Concurrent writers (e.g. two `veans login` runs) are
  serialized via `flock` on `<path>.lock` (Unix only; Windows is a
  no-op stub since the audience is Linux/macOS).
- E2e tests override `HOME` per test, set `VEANS_NO_KEYRING=1` (a keychain
  lookup under a fake HOME makes macOS prompt to reset the login keychain),
  and `filterEnv(..., "VEANS_")` strips any inherited `VEANS_TOKEN`. Don't bypass the credentials package in tests —
  leaks between tests will surface as the wrong bot token.

## Trust gate

- `.veans.yml` is repo-controlled, so `internal/trust` gates `cfg.Server`
  before any credential or request goes out (`newRuntime`, `runLogin`).
  Trusted origins live in `~/.config/veans/trusted.json` (no XDG override),
  keyed by `trust.Origin` (scheme + host + port; userinfo rejected).
- No terminal → no prompt, fail closed. `VEANS_SERVER` with the same origin
  counts as trusted (CI). `init` records the server the user typed.
- Tests build a `trust.Gate` on a temp store; never let one write to the
  real `~/.config/veans`.

## Project identifiers and bot usernames

- Project `Identifier` is `runelength(0|10)`, can be empty. When empty,
  `Config.FormatTaskID` renders `#NN`; otherwise `PROJ-NN`. Both are
  accepted by `runtime.resolveTaskID` along with bare integers, which are
  the project **index**, never the numeric task id. Commands that take a
  task use `addTaskIDFlag` / `runtime.taskID` so `--id <task id>` works too.
- Bot usernames must start with `bot-`; the server enforces that and rejects
  spaces and `link-share-N`. `validateBotUsername` is stricter: lowercase
  letters, digits, `.`, `_`, `-`. `config.SuggestedBotUsername` folds repo
  names into that shape.
- E2e tests deriving identifiers from a unique suffix should use the
  trailing chars of `strconv.FormatInt(time.Now().UnixNano(), 36)`.
  The leading chars barely change between consecutive runs and will
  collide if you take `[:N]`.

## Audience split

The CLI is agent-only at runtime; humans never use it for day-to-day
work (they use Vikunja's web UI). Two commands serve a human running
one-off setup:

- **`init`** — bootstrap a repo: pick project + view, create bot,
  share, mint token, write `.veans.yml`, install the hook.
- **`login`** — rotate the bot's token.

Everything else (`list`, `show`, `create`, `update`, `claim`, `reference`,
`api`, `prime`, `version`) is **agent-only**:

- **No `--json` flag, no human-formatted variant.** `list` prints a raw array;
  `show` / `create` / `update` / `claim` print a single task object;
  `reference` prints the reference; `api` prints the response body as is.
  `prime` and `version` print text.
- **Errors are JSON on stderr** with non-zero exit — same envelope
  everywhere (`{"code": "...", "error": "..."}`), regardless of which
  command ran. Stable codes in `internal/output/errors.go`:
  `NOT_FOUND`, `CONFLICT`, `VALIDATION_ERROR`, `AUTH_ERROR`,
  `RATE_LIMITED`, `BOT_USERS_UNAVAILABLE`, `NOT_CONFIGURED`,
  `UNKNOWN`. Don't add ad-hoc strings — wrap with `output.New` /
  `output.Wrap`.
- **Multi-step mutations report partial progress.** `create`/`update`
  track steps with `steps` (`internal/commands/steps.go`); a failure after
  the task changed adds `task`, `completed` and `failed` to the envelope
  and keeps the inner code.
- **No `globals.JSON`, no dual rendering paths.** If you find yourself
  reaching for "if interactive, do X" on an agent-facing command,
  stop — it's not interactive, an agent is on the other end.

## Cobra surface conventions

- `RunE` handlers that don't use `args []string` should rename it to
  `_` to satisfy revive's `unused-parameter` rule.
- On `update`, `MoveTaskToBucket` runs **after** the field update, so the
  chosen bucket wins over the server's own move on a `done` flip. The
  `--status scrapped` reason posts **before** the move so the task's history
  reads in order.
- Agent-facing commands print through `runtime.printTask` / `printTasks`
  (`render.go`): it fills URLs, drops nested related-task descriptions and
  applies `--fields`, which is parsed before any request. Adding new
  top-level keys to `client.Task` is an implicit API change (they also
  become valid `--fields` names) — bump `prime`'s "Key fields" note
  alongside.

## Things to *not* do

- **Don't add an `os/exec.Command`** without ctx — `noctx` is enabled.
  Use `exec.CommandContext(ctx, …)` and thread the context through.
- **Don't commit the built binary.** `veans/.gitignore` covers
  `./veans` and `./veans.exe`.
- **Don't write to stdout from `prime` when no `.veans.yml` is found.**
  The hook contract is silent + exit 0 so the snippet is safe to install
  globally in `~/.claude/settings.json`.
- **Don't rename canonical bucket titles** without updating
  `BucketTitleAliases[s][0]` in `internal/status/status.go`, the
  prompt template (`internal/commands/prompt.tmpl`), and the e2e
  assertions in lockstep — agents and humans both treat them as
  fixed strings.
