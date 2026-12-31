// Vikunja is a to-do list application to facilitate your life.
// Copyright 2018-present Vikunja and contributors. All rights reserved.
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

// Package bootstrap implements `veans init`.
package bootstrap

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"code.vikunja.io/veans/internal/auth"
	"code.vikunja.io/veans/internal/client"
	"code.vikunja.io/veans/internal/config"
	"code.vikunja.io/veans/internal/credentials"
	"code.vikunja.io/veans/internal/output"
	"code.vikunja.io/veans/internal/picker"
	"code.vikunja.io/veans/internal/status"
	"code.vikunja.io/veans/internal/trust"
)

type Options struct {
	ConfigPath string

	Server string

	Login auth.LoginOptions

	// The "bot-" prefix is added if missing.
	BotUsername string

	ProjectID int64

	ViewID int64

	// SkipBucketBootstrap wins over AutoApproveBuckets.
	AutoApproveBuckets  bool
	SkipBucketBootstrap bool

	InstallClaudeCode bool
	ClaudeCodeFlagSet bool
	NoHooks           bool

	Out io.Writer

	Trust *trust.Gate

	Prompter auth.Prompter
}

type Result struct {
	Config      *config.Config
	BotUser     *client.BotUser
	InstallHook bool
}

func Init(ctx context.Context, opts *Options) (*Result, error) {
	prompter := opts.Prompter
	store := credentials.Default()

	// Opened before the overwrite check so it sees symlinks.
	repoRoot, root, err := openRepoRoot(ctx)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	dest, err := newConfigDest(root, repoRoot, opts.ConfigPath)
	if err != nil {
		return nil, err
	}

	if err := confirmOverwriteExistingConfig(opts, dest, prompter); err != nil {
		return nil, err
	}

	// Fail before init creates anything on the server.
	if opts.BotUsername != "" {
		if err := validateBotUsername(normalizeBotUsername(opts.BotUsername, "")); err != nil {
			return nil, err
		}
	}

	suggested := config.SuggestedBotUsername(repoRoot)
	botUsername := normalizeBotUsername(opts.BotUsername, suggested)
	progress(opts.Out, "Bot username will be %q", botUsername)

	if opts.Server == "" {
		v, err := prompter.ReadLine("Vikunja server URL: ")
		if err != nil {
			return nil, err
		}
		opts.Server = strings.TrimSpace(v)
	}

	canonical, info, err := client.DiscoverServer(ctx, opts.Server)
	if err != nil {
		return nil, err
	}
	if err := trustServer(opts.Trust, opts.Server, canonical); err != nil {
		return nil, err
	}
	opts.Server = canonical
	human := client.New(canonical, "")
	progress(opts.Out, "Connected to Vikunja %s at %s", info.Version, canonical)

	tok, err := auth.AcquireHumanToken(ctx, human, opts.Login, prompter, opts.Out)
	if err != nil {
		return nil, err
	}
	human.Token = tok

	project, err := pickProject(ctx, human, opts.ProjectID, prompter, opts.Out)
	if err != nil {
		return nil, err
	}
	progress(opts.Out, "Using project #%d %q (identifier=%q)", project.ID, project.Title, project.Identifier)

	view, err := pickKanbanView(ctx, human, project.ID, opts.ViewID, prompter, opts.Out)
	if err != nil {
		return nil, err
	}
	progress(opts.Out, "Using view #%d %q", view.ID, view.Title)

	buckets, err := bootstrapBuckets(ctx, human, project.ID, view.ID, opts, prompter)
	if err != nil {
		return nil, err
	}

	bot, err := resolveBotUser(ctx, human, botUsername, project.Title, prompter, opts.Out)
	if err != nil {
		return nil, err
	}

	// A conflict means a previous init already shared it.
	_, shareErr := human.ShareProjectWithUser(ctx, project.ID, &client.ProjectUser{
		Username:   bot.Username,
		Permission: client.PermissionReadWrite,
	})
	switch {
	case shareErr == nil:
		progress(opts.Out, "Shared project with %q (read+write)", bot.Username)
	case isConflictErr(shareErr):
		progress(opts.Out, "Project already shared with %q", bot.Username)
	default:
		return nil, output.Wrap(output.CodeUnknown, shareErr, "share project with bot: %v", shareErr)
	}

	botToken, err := human.MintBotToken(ctx, "veans for "+project.Title, bot.ID)
	if err != nil {
		return nil, err
	}

	if err := store.Set(opts.Server, bot.Username, botToken); err != nil {
		return nil, output.Wrap(output.CodeUnknown, err, "store bot token: %v", err)
	}
	human.Token = ""

	cfg := &config.Config{
		Server:            opts.Server,
		FrontendURL:       cmp.Or(info.FrontendURL, opts.Server),
		ProjectID:         project.ID,
		ProjectIdentifier: project.Identifier,
		ViewID:            view.ID,
		Buckets:           buckets,
		Bot: config.Bot{
			Username: bot.Username,
			UserID:   bot.ID,
		},
	}
	if err := dest.save(cfg); err != nil {
		return nil, output.Wrap(output.CodeUnknown, err, "write %s: %v", opts.ConfigPath, err)
	}
	progress(opts.Out, "Wrote %s", opts.ConfigPath)

	// The repo is configured by now, so a failed hook install is not fatal.
	installHook, err := offerClaudeCodeHook(prompter, opts)
	if err != nil {
		return nil, err
	}
	if installHook {
		path, action, err := installClaudeCodeHook(root)
		if err != nil {
			fmt.Fprintf(opts.Out, "  ! hook install failed: %v (you can paste the snippet manually)\n", err)
		} else {
			progress(opts.Out, "%s Claude Code hook in %s", action, path)
		}
	}

	return &Result{
		Config:      cfg,
		BotUser:     bot,
		InstallHook: installHook,
	}, nil
}

func openRepoRoot(ctx context.Context) (string, *os.Root, error) {
	repoRoot, err := config.RepoRoot(ctx)
	if err != nil {
		return "", nil, output.Wrap(output.CodeUnknown, err, "detect repo root: %v", err)
	}
	root, err := os.OpenRoot(repoRoot)
	if err != nil {
		return "", nil, output.Wrap(output.CodeUnknown, err, "open repo root: %v", err)
	}
	return repoRoot, root, nil
}

// Only an origin the user typed is trusted without asking.
func trustServer(gate *trust.Gate, typed, canonical string) error {
	typedScheme, _, explicit := strings.Cut(strings.TrimSpace(typed), "://")
	canonicalScheme, _, _ := strings.Cut(canonical, "://")
	if explicit && !strings.EqualFold(typedScheme, canonicalScheme) {
		return gate.Check(canonical)
	}
	return gate.Record(canonical)
}

// A blind re-init would swap the project and overwrite the stored bot token.
func confirmOverwriteExistingConfig(opts *Options, dest configDest, p auth.Prompter) error {
	if !dest.exists() {
		return nil
	}
	ok, err := promptYesNo(p, opts.ConfigPath+" already exists. Overwrite (token + project + view get replaced)?", false)
	if err != nil {
		return err
	}
	if !ok {
		return output.New(output.CodeConflict,
			"refusing to overwrite %s without confirmation (delete the file to re-init)",
			opts.ConfigPath)
	}
	return nil
}

// In-repo paths go through os.Root so a hostile checkout's symlink can't redirect the write.
type configDest struct {
	path string
	root *os.Root // nil outside the repo
	rel  string
}

func newConfigDest(root *os.Root, repoRoot, path string) (configDest, error) {
	rel, ok := repoRelative(repoRoot, path)
	if !ok {
		return configDest{path: path}, nil
	}
	// Fail before init creates the bot and its token.
	if _, err := root.Stat(rel); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return configDest{}, output.Wrap(output.CodeValidation, err, "refusing to write %s: %v", path, err)
	}
	return configDest{path: path, root: root, rel: rel}, nil
}

// Lstat so a dangling link still asks before being written.
func (d configDest) exists() bool {
	var err error
	if d.root != nil {
		_, err = d.root.Lstat(d.rel)
	} else {
		_, err = os.Stat(d.path)
	}
	return err == nil
}

func (d configDest) save(cfg *config.Config) error {
	if d.root == nil {
		return cfg.SaveAs(d.path)
	}
	return cfg.SaveInRoot(d.root, d.rel)
}

// SameFile so aliases above the repo (macOS /tmp vs /private/tmp) match; in-repo symlinks are os.Root's job.
func repoRelative(repoRoot, path string) (string, bool) {
	rootInfo, err := os.Stat(repoRoot)
	if err != nil {
		return "", false
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", false
	}
	for dir := filepath.Dir(abs); ; dir = filepath.Dir(dir) {
		if info, err := os.Stat(dir); err == nil && os.SameFile(info, rootInfo) {
			rel, err := filepath.Rel(dir, abs)
			return rel, err == nil
		}
		if dir == filepath.Dir(dir) {
			return "", false
		}
	}
}

func normalizeBotUsername(override, suggested string) string {
	if override == "" {
		return suggested
	}
	if !strings.HasPrefix(override, "bot-") {
		return "bot-" + override
	}
	return override
}

// veans' own rule, stricter than the server's: it rejects only spaces, link-share-N
// and a missing "bot-" prefix.
var botUsernamePattern = regexp.MustCompile(`^bot-[a-z0-9][a-z0-9._-]*$`)

func validateBotUsername(name string) error {
	if !botUsernamePattern.MatchString(name) {
		return output.New(output.CodeValidation,
			"invalid bot username %q: must start with `bot-` and contain only lowercase letters, digits, hyphens, underscores, and dots",
			name)
	}
	return nil
}

func pickProject(ctx context.Context, c *client.Client, id int64, p auth.Prompter, out io.Writer) (*client.Project, error) {
	if id != 0 {
		return c.GetProject(ctx, id)
	}
	projects, err := c.ListProjects(ctx)
	if err != nil {
		return nil, err
	}
	var active []*client.Project
	for _, pr := range projects {
		if pr.IsArchived {
			continue
		}
		active = append(active, pr)
	}

	if len(active) == 0 {
		fmt.Fprintln(out, "No projects yet — let's create one.")
		return createProject(ctx, c, p, out)
	}

	res, err := picker.Pick(active)
	switch {
	case errors.Is(err, picker.ErrCanceled):
		return nil, output.New(output.CodeValidation, "project selection canceled")
	case errors.Is(err, picker.ErrNotATerminal):
		return nil, output.New(output.CodeValidation, "not a terminal — pass --project <id>")
	case err != nil:
		return nil, err
	}
	if res.CreateNew {
		return createProject(ctx, c, p, out)
	}
	return res.Project, nil
}

func createProject(ctx context.Context, c *client.Client, p auth.Prompter, out io.Writer) (*client.Project, error) {
	title, err := p.ReadLine("New project title: ")
	if err != nil {
		return nil, err
	}
	title = strings.TrimSpace(title)
	if title == "" {
		return nil, output.New(output.CodeValidation, "project title is required")
	}
	ident, err := p.ReadLine("Identifier (optional, ≤10 letters/digits, used for task IDs like PROJ-NN): ")
	if err != nil {
		return nil, err
	}
	ident = strings.TrimSpace(ident)

	created, err := c.CreateProject(ctx, &client.Project{Title: title, Identifier: ident})
	if err != nil {
		return nil, output.Wrap(output.CodeUnknown, err, "create project %q: %v", title, err)
	}
	progress(out, "Created project #%d %q", created.ID, created.Title)
	return created, nil
}

func pickKanbanView(ctx context.Context, c *client.Client, projectID int64, viewID int64, p auth.Prompter, out io.Writer) (*client.ProjectView, error) {
	views, err := c.ListProjectViews(ctx, projectID)
	if err != nil {
		return nil, err
	}
	var kanban []*client.ProjectView
	for _, v := range views {
		if v.ViewKind == client.ViewKindKanban {
			kanban = append(kanban, v)
		}
	}
	if len(kanban) == 0 {
		return nil, output.New(output.CodeNotFound, "no Kanban views on this project — create one in the Vikunja UI first")
	}
	if viewID != 0 {
		for _, v := range kanban {
			if v.ID == viewID {
				return v, nil
			}
		}
		return nil, output.New(output.CodeNotFound, "view %d is not a Kanban view on this project", viewID)
	}
	if len(kanban) == 1 {
		return kanban[0], nil
	}
	fmt.Fprintln(out, "Available Kanban views:")
	for i, v := range kanban {
		fmt.Fprintf(out, "  [%d] #%d %s\n", i+1, v.ID, v.Title)
	}
	choice, err := p.ReadLine("Pick a view [1]: ")
	if err != nil {
		return nil, err
	}
	choice = strings.TrimSpace(choice)
	idx := 1
	if choice != "" {
		v, err := strconv.Atoi(choice)
		if err != nil || v < 1 || v > len(kanban) {
			return nil, output.New(output.CodeValidation, "invalid view choice %q", choice)
		}
		idx = v
	}
	return kanban[idx-1], nil
}

func bootstrapBuckets(ctx context.Context, c *client.Client, projectID, viewID int64, opts *Options, p auth.Prompter) (config.Buckets, error) {
	existing, err := c.ListBuckets(ctx, projectID, viewID)
	if err != nil {
		return config.Buckets{}, err
	}

	// Aliases match Vikunja's default buckets, so init creates no parallel set.
	matched := map[status.Status]*client.Bucket{}
	for _, s := range status.All() {
		for _, b := range existing {
			if status.MatchBucketTitle(s, b.Title) {
				matched[s] = b
				break
			}
		}
	}

	var missing []string
	for _, s := range status.All() {
		if _, ok := matched[s]; !ok {
			missing = append(missing, s.BucketTitle())
		}
	}

	if len(missing) > 0 {
		names := strings.Join(missing, ", ")
		create := false
		switch {
		case opts.SkipBucketBootstrap:
		case opts.AutoApproveBuckets:
			create = true
		default:
			fmt.Fprintf(opts.Out, "Missing canonical buckets: %s\n", names)
			create, err = promptYesNo(p, "Bootstrap missing buckets?", true)
			if err != nil {
				return config.Buckets{}, err
			}
		}
		if !create {
			return config.Buckets{}, output.New(output.CodeValidation,
				"canonical buckets missing — either re-run `veans init` and let veans bootstrap them, "+
					"or create the missing buckets (%s) manually in Vikunja's UI and re-run `veans init`",
				names)
		}
	}

	for _, s := range status.All() {
		if _, ok := matched[s]; ok {
			continue
		}
		title := s.BucketTitle()
		b, err := c.CreateBucket(ctx, projectID, viewID, &client.Bucket{Title: title})
		if err != nil {
			return config.Buckets{}, output.Wrap(output.CodeUnknown, err, "create bucket %q: %v", title, err)
		}
		matched[s] = b
		progress(opts.Out, "Created bucket %q (id=%d)", title, b.ID)
	}

	for _, s := range status.All() {
		if b := matched[s]; b.Title != s.BucketTitle() {
			progress(opts.Out, "Reusing existing bucket %q as %s (id=%d)", b.Title, s.BucketTitle(), b.ID)
		}
	}

	return config.Buckets{
		Todo:       matched[status.Todo].ID,
		InProgress: matched[status.InProgress].ID,
		InReview:   matched[status.InReview].ID,
		Done:       matched[status.Completed].ID,
		Scrapped:   matched[status.Scrapped].ID,
	}, nil
}

func progress(w io.Writer, format string, args ...any) {
	fmt.Fprintf(w, "  → "+format+"\n", args...)
}

func isConflictErr(err error) bool {
	var oe *output.Error
	return errors.As(err, &oe) && oe.Code == output.CodeConflict
}
