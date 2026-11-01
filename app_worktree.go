package main

import (
	"fmt"
	"log"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"kraken/internal/git"
	"kraken/internal/watch"
)

// watchWorktree emits "worktree:changed" when files change outside .git, so
// the WIP view follows edits made in an editor.
func (a *App) watchWorktree() {
	ignored, err := a.repo.IgnoredDirs(a.ctx)
	if err != nil {
		log.Printf("working tree watch disabled: %v", err)
		return
	}
	skip := func(rel string, created bool) bool {
		if rel == ".git" || strings.HasPrefix(rel, ".git/") {
			return true
		}
		if slices.Contains(ignored, rel+"/") {
			return true
		}
		return created && a.repo.IsIgnored(a.ctx, rel)
	}
	w, err := watch.StartTree(a.repo.Root, skip, func() {
		runtime.EventsEmit(a.ctx, "worktree:changed")
	})
	if err != nil {
		log.Printf("working tree watch disabled: %v", err)
		return
	}
	a.treeWatcher = w
}

// Status returns staged, unstaged and conflicted changes.
func (a *App) Status() (*git.Status, error) {
	return a.repo.Status(a.ctx)
}

// WorkingDiff returns the diff of one uncommitted change.
func (a *App) WorkingDiff(c git.Change, staged bool) (string, error) {
	return a.repo.WorkingDiff(a.ctx, c, staged)
}

// Stage adds files to the index.
func (a *App) Stage(paths []string) error {
	return a.repo.Run(a.ctx, git.StageCmd(paths...))
}

// StageAll stages every change, including untracked files.
func (a *App) StageAll() error {
	return a.repo.Run(a.ctx, git.StageAllCmd())
}

// Unstage removes files from the index.
func (a *App) Unstage(paths []string) error {
	return a.repo.Run(a.ctx, git.UnstageCmd(a.repo.HasHead(a.ctx), paths...))
}

// UnstageAll empties the index back to HEAD.
func (a *App) UnstageAll() error {
	return a.repo.Run(a.ctx, git.UnstageCmd(a.repo.HasHead(a.ctx), "."))
}

// discardCmds plans discarding the unstaged changes of paths.
func (a *App) discardCmds(paths []string) ([]git.Cmd, error) {
	st, err := a.repo.Status(a.ctx)
	if err != nil {
		return nil, err
	}
	var changes []git.Change
	for _, c := range st.Unstaged {
		if slices.Contains(paths, c.Path) {
			changes = append(changes, c)
		}
	}
	if len(changes) == 0 {
		return nil, fmt.Errorf("no hay cambios sin stage que descartar en %s", strings.Join(paths, ", "))
	}
	return git.DiscardCmds(changes), nil
}

// DiscardPlan returns the commands Discard would run, for confirmation.
func (a *App) DiscardPlan(paths []string) ([]string, error) {
	cmds, err := a.discardCmds(paths)
	return render(cmds), err
}

// Discard throws away the unstaged changes of paths.
func (a *App) Discard(paths []string) error {
	cmds, err := a.discardCmds(paths)
	if err != nil {
		return err
	}
	return a.repo.Run(a.ctx, cmds...)
}

// HunkPlan returns the command ApplyHunk would run, for confirmation.
func (a *App) HunkPlan(diff string, hunk int, op string) (string, error) {
	cmd, err := git.HunkCmd(diff, hunk, git.HunkOp(op))
	return cmd.String(), err
}

// ApplyHunk stages, unstages or discards one hunk of a working diff.
func (a *App) ApplyHunk(diff string, hunk int, op string) error {
	cmd, err := git.HunkCmd(diff, hunk, git.HunkOp(op))
	if err != nil {
		return err
	}
	return a.repo.Run(a.ctx, cmd)
}

// Commit records the index. With stageAll every change is staged first.
func (a *App) Commit(summary, body string, amend, stageAll bool) error {
	if strings.TrimSpace(summary) == "" {
		return fmt.Errorf("el resumen del commit no puede estar vacío")
	}
	var cmds []git.Cmd
	if stageAll {
		cmds = append(cmds, git.StageAllCmd())
	}
	cmds = append(cmds, git.CommitCmd(summary, body, amend))
	return a.repo.Run(a.ctx, cmds...)
}

// LastCommitMessage returns HEAD's message, to prefill an amend.
func (a *App) LastCommitMessage() (string, error) {
	return a.repo.LastMessage(a.ctx)
}

func render(cmds []git.Cmd) []string {
	out := make([]string, len(cmds))
	for i, c := range cmds {
		out[i] = c.String()
	}
	return out
}
