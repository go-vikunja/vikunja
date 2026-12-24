# veans

A beans-shaped CLI for Vikunja. Run `veans init` in a repository and your
coding agent tracks its work in Vikunja instead of in `TodoWrite` or `.beans/`.

veans wraps the Vikunja REST API with a small, agent-friendly set of commands.
`veans prime` prints a system prompt that teaches the agent the workflow
(claim, work, in review, a human closes).

You need Vikunja 2.4.0 or later.

## Quick start

Vikunja releases include veans as a binary and as deb, rpm, apk and Arch
packages. To build it from source instead:

```sh
cd veans && mage build && sudo install ./veans /usr/local/bin/
```

Then, in your repository:

```sh
veans init --server https://vikunja.example.com
```

`init` offers to add this hook to the repository's `.claude/settings.json`. If
you decline, or pass `--no-hooks`, it prints the snippet for you to paste:

```json
{
  "hooks": {
    "SessionStart": [
      { "hooks": [{ "type": "command", "command": "veans prime" }] }
    ]
  }
}
```

`SessionStart` also fires after a compaction, so the agent keeps the prompt.
`veans prime` prints nothing and exits with status 0 when there is no
`.veans.yml` in the current directory or above, so the hook is also safe in your
global `~/.claude/` settings.

## What `veans init` does

1. Signs you in. The default is OAuth 2.0 Authorization Code + PKCE: veans opens
   your browser and receives the redirect on a local port. You do not need to
   register a client.

   If the browser runs on another machine (for example over SSH), open the
   printed URL there and sign in. The browser ends up on a
   `http://127.0.0.1:NNN/callback?code=...` page that fails to load. Paste that
   URL from the address bar into the terminal.

   Other ways to sign in:
   - `--token <token>`: a JWT or personal API token, for example with SSO/OIDC
   - `--use-password`: username and password, local accounts only. Asks for
     whatever `--username` and `--password` do not give.
   - `--username` with `--password`: the same without prompts
   - `--totp <code>`: if your account uses two-factor authentication
2. Asks you to pick a project and a Kanban view.
3. Creates the buckets `Todo`, `In Progress`, `In Review`, `Done` and `Scrapped`
   where they are missing. Vikunja's default buckets are reused.
4. Creates a bot user named `bot-<repo-name>`. It cannot sign in.
5. Shares the project with the bot (read and write).
6. Creates an API token for the bot, limited to what veans needs.
7. Stores the token in your OS keychain, or in
   `~/.config/veans/credentials.yml` if there is no keychain.
8. Writes `.veans.yml` to the repository root.
9. Offers to install the Claude Code hook.

veans stores the bot's token, never yours. You can revoke or rotate it without
touching your own session.

To skip prompts, use `--project <id>`, `--view <id>`, `--bot-username <name>`,
`--yes-buckets` (create missing buckets), `--skip-buckets` (never create them),
`--install-claude` (or `--install-claude=false`) and `--config <path>` (where to
write `.veans.yml`).

## Commands

```
veans init                sign in, create the bot and its token, write .veans.yml
veans prime               print the system prompt for agents
veans list                --ready, --mine, --branch[=name], --status, --filter
veans show <id>           show a task
veans create "title"      -d/--description, -s/--status, --priority, --label,
                          --parent, --blocked-by, --attach
veans update <id>         -s/--status, -t/--title, --priority,
                          --label-add, --label-remove,
                          --description, --description-append,
                          --description-replace-old, --description-replace-new,
                          --parent, --no-parent,
                          --blocked-by-add, --blocked-by-remove,
                          -c/--comment, --reason, --attach, --if-unchanged-since
veans claim <id>          assign the bot, move to In Progress, label the branch
veans reference <id>      --url URL --title TITLE [--provider, --kind,
                          --mime-type, --status, --tone]
veans api METHOD PATH     raw request to /api/v2: --data, --data-file, --query
veans login               create a new token for the bot
veans version             print the version
```

`list`, `show`, `create`, `update` and `claim` print JSON. `--fields` limits the
output to the keys you name.

A task `<id>` is `PROJ-NN` (the project has an identifier), `#NN` (it does not)
or `NN`, all using the number within the project. `show`, `update`, `claim` and
`reference` also take `--id <task id>`.

`veans prime` tells agents to link each pull or merge request to its tasks when
the bot's token has the `tasks_references.update` permission. Run `veans login`
to get a token with it. Running `veans reference` again with the same URL
replaces the reference and clears the fields you leave out.

`veans login` does not revoke the old token. Do that in Vikunja.

## `.veans.yml`

Commit this file. veans uses the numeric IDs; the project identifier and the bot
username make the output readable.

```yaml
server: https://vikunja.example.com
frontend_url: https://vikunja.example.com/  # web UI, added if missing
project_id: 42
project_identifier: PROJ        # if empty, task IDs look like #NN
view_id: 7
buckets:
  todo: 11
  in_progress: 12
  in_review: 13
  done: 14
  scrapped: 15
bot:
  username: bot-myrepo
  user_id: 99
```

You can add `http_timeout` (for example `60s`) to change the 30 second request
timeout of the task commands.

## Credentials

veans looks for the bot's token in this order:

1. The OS keychain (macOS Keychain, Windows Credential Manager,
   libsecret/gnome-keyring on Linux).
2. The `VEANS_TOKEN` environment variable, for CI and containers.
3. `~/.config/veans/credentials.yml` (mode 0600).

`init` and `login` write to the keychain, or to the file if that fails.
Set `VEANS_NO_KEYRING=1` to skip the keychain.

## Trusted servers

`.veans.yml` is part of the repository, so veans only talks to its `server` once
you trust it. `veans init` trusts the server you typed. Any other command run in
a terminal shows the server's origin and asks once. The answer is stored in
`~/.config/veans/trusted.json`.

Without a terminal (agent hooks, CI), veans never asks and sends no credentials.
`veans prime` then prints the prompt without project data. In CI, set
`VEANS_SERVER` to the server URL to trust it.

## Statuses

| Status        | Bucket      | Done  | Who moves a task there                  |
| ------------- | ----------- | ----- | --------------------------------------- |
| `todo`        | Todo        | false | new tasks start here                    |
| `in-progress` | In Progress | false | `veans claim` or `update -s in-progress` |
| `in-review`   | In Review   | false | the agent, when the work is finished    |
| `completed`   | Done        | true  | humans or a merge hook only             |
| `scrapped`    | Scrapped    | false | the agent, with `--reason`              |

The agent never moves a task to `completed` itself. It leaves it in `In Review`,
and a human (or the future merge hook) closes it once the PR lands.

## Not yet supported

- OAuth 2.0 device flow (RFC 8628). It would replace pasting the URL; Vikunja
  does not offer it yet.
- Project-scoped API tokens. Vikunja does not offer them yet.
- A merge hook (GitHub Action) that closes tasks when a PR is merged. It will
  live in its own repository.

## Development

See [AGENTS.md](AGENTS.md) for building and testing veans.
