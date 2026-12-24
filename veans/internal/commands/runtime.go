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

package commands

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"code.vikunja.io/veans/internal/auth"
	"code.vikunja.io/veans/internal/client"
	"code.vikunja.io/veans/internal/config"
	"code.vikunja.io/veans/internal/credentials"
	"code.vikunja.io/veans/internal/output"
	"code.vikunja.io/veans/internal/trust"
)

// runtime bundles the artifacts every non-init command needs: parsed config
// and an authed HTTP client. Loaded lazily by loadRuntime
// at command start.
type runtime struct {
	cfg    *config.Config
	client *client.Client
}

func loadConfig() (*config.Config, error) {
	path, err := config.Find("")
	if err != nil {
		if errors.Is(err, config.ErrNotFound) {
			return nil, output.Wrap(output.CodeNotConfigured, err,
				"no .veans.yml found — run `veans init` in your repo first")
		}
		return nil, err
	}
	return config.Load(path)
}

func loadRuntime(ctx context.Context) (*runtime, error) {
	cfg, err := loadConfig()
	if err != nil {
		return nil, err
	}
	return newRuntime(ctx, cfg, defaultGate(auth.NewStdPrompter()), credentials.Default())
}

func newRuntime(ctx context.Context, cfg *config.Config, gate *trust.Gate, store credentials.Store) (*runtime, error) {
	// Before store.Get: VEANS_TOKEN matches any server.
	if err := gate.Check(cfg.Server); err != nil {
		return nil, err
	}
	tok, err := store.Get(cfg.Server, cfg.Bot.Username)
	if err != nil {
		return nil, output.Wrap(output.CodeAuth, err,
			"no token for %s on %s — run `veans login` to mint a fresh one",
			cfg.Bot.Username, cfg.Server)
	}
	c := client.New(cfg.Server, tok)
	if cfg.HTTPTimeout > 0 {
		c.HTTPClient.Timeout = cfg.HTTPTimeout
	}
	rt := &runtime{
		cfg:    cfg,
		client: c,
	}
	if cfg.FrontendURL == "" {
		rt.backfillFrontendURL(ctx)
	}
	return rt, nil
}

// nil without a terminal, so the trust gate fails closed for hooks, agents and CI.
func interactive(p *auth.StdPrompter) trust.Prompter {
	if term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stderr.Fd())) {
		return p
	}
	return nil
}

func defaultGate(p *auth.StdPrompter) *trust.Gate {
	return trust.Default(interactive(p))
}

// backfillFrontendURL migrates configs written before frontend_url existed.
// Best-effort: on failure TaskURL falls back to Server and the next run retries.
func (r *runtime) backfillFrontendURL(ctx context.Context) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	info, err := r.client.Info(ctx)
	if err != nil {
		return
	}
	r.cfg.FrontendURL = cmp.Or(info.FrontendURL, r.cfg.Server)
	_ = r.cfg.Save()
}

// taskCommand makes cmd resolve one task, call run with its id and print the
// task that run returns.
func taskCommand(cmd *cobra.Command, run func(ctx context.Context, rt *runtime, id int64) (*client.Task, error)) *cobra.Command {
	var (
		fieldsRaw string
		taskIDArg int64
	)
	cmd.Args = addTaskIDFlag(cmd, &taskIDArg)
	addFieldsFlag(cmd, &fieldsRaw)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		fields, err := parseFields(fieldsRaw)
		if err != nil {
			return err
		}
		rt, err := loadRuntime(cmd.Context())
		if err != nil {
			return err
		}
		id, err := rt.taskID(cmd.Context(), args, taskIDArg)
		if err != nil {
			return err
		}
		task, err := run(cmd.Context(), rt, id)
		if err != nil {
			return err
		}
		return rt.printTask(cmd.OutOrStdout(), fields, task)
	}
	return cmd
}

// addTaskIDFlag registers --id and returns the Args validator that requires
// exactly one of the positional ref and --id.
func addTaskIDFlag(cmd *cobra.Command, id *int64) cobra.PositionalArgs {
	cmd.Flags().Int64Var(id, "id", 0,
		"numeric task id (as in veans api paths and relations) instead of PROJ-NN / #NN / NN")
	return func(cmd *cobra.Command, args []string) error {
		hasID := cmd.Flags().Changed("id")
		switch {
		case hasID && len(args) > 0:
			return output.New(output.CodeValidation, "pass a task reference or --id, not both")
		case !hasID && len(args) != 1:
			return output.New(output.CodeValidation, "expected one task reference (PROJ-NN, #NN, NN) or --id <task id>")
		case hasID && *id <= 0:
			return output.New(output.CodeValidation, "--id must be a positive task id")
		}
		return nil
	}
}

// taskID resolves the command's task from its positional ref or --id. A task
// from another project is rejected, like a PROJ-NN with the wrong prefix.
func (r *runtime) taskID(ctx context.Context, args []string, id int64) (int64, error) {
	if len(args) > 0 {
		return r.resolveTaskID(ctx, args[0])
	}
	t, err := r.client.GetTask(ctx, id)
	if err != nil {
		return 0, err
	}
	if t.ProjectID != r.cfg.ProjectID {
		return 0, output.New(output.CodeValidation,
			"task %d belongs to project %d, but this repo's .veans.yml uses project %d",
			id, t.ProjectID, r.cfg.ProjectID)
	}
	return id, nil
}

// resolveTaskID accepts PROJ-NN, #NN, or a bare integer and returns the
// numeric task ID. The project identifier from .veans.yml is used to verify
// the prefix matches; mismatches error out so an agent can't accidentally
// poke a task in the wrong project.
func (r *runtime) resolveTaskID(ctx context.Context, raw string) (int64, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, output.New(output.CodeValidation, "empty task ID")
	}

	// #NN form
	if strings.HasPrefix(raw, "#") {
		n, err := strconv.ParseInt(raw[1:], 10, 64)
		if err != nil {
			return 0, output.Wrap(output.CodeValidation, err, "invalid task ID %q", raw)
		}
		return r.lookupByIndex(ctx, n)
	}

	// Bare integer — treat as task index in the configured project.
	if n, err := strconv.ParseInt(raw, 10, 64); err == nil {
		id, err := r.lookupByIndex(ctx, n)
		var oe *output.Error
		if errors.As(err, &oe) && oe.Code == output.CodeNotFound {
			return 0, output.Wrap(output.CodeNotFound, err,
				"%s (a bare number is read as the project index, not the numeric task id; show, update, claim and reference take the task id via --id %d)",
				oe.Message, n)
		}
		return id, err
	}

	// PROJ-NN form
	idx := strings.LastIndex(raw, "-")
	if idx > 0 && idx < len(raw)-1 {
		prefix := raw[:idx]
		num := raw[idx+1:]
		if r.cfg.ProjectIdentifier != "" && !strings.EqualFold(prefix, r.cfg.ProjectIdentifier) {
			return 0, output.New(output.CodeValidation,
				"task %q has identifier %q, but this repo's .veans.yml uses %q",
				raw, prefix, r.cfg.ProjectIdentifier)
		}
		n, err := strconv.ParseInt(num, 10, 64)
		if err != nil {
			return 0, output.Wrap(output.CodeValidation, err, "invalid task ID %q", raw)
		}
		return r.lookupByIndex(ctx, n)
	}

	return 0, output.New(output.CodeValidation, "invalid task ID %q (expected PROJ-NN, #NN, or NN)", raw)
}

// lookupByIndex resolves a 1-based per-project task index (the NN in
// PROJ-NN / #NN) to a numeric task ID by listing the project's tasks and
// matching on Index. Not the by-index endpoint: existing bot tokens lack its
// scope.
func (r *runtime) lookupByIndex(ctx context.Context, index int64) (int64, error) {
	tasks, err := r.client.ListProjectTasks(ctx, r.cfg.ProjectID, client.TaskListOptions{
		Filter: fmt.Sprintf("index = %d", index),
	})
	if err != nil {
		return 0, err
	}
	for _, t := range tasks {
		if t.Index == index {
			return t.ID, nil
		}
	}
	return 0, output.New(output.CodeNotFound, "task %s not found in project %d",
		r.cfg.FormatTaskID(index), r.cfg.ProjectID)
}
