package main

import (
	"log"
	"slices"
	"strings"

	"hiedra/internal/git"
	"hiedra/internal/i18n"
	"hiedra/internal/watch"
)

// watchWorktree emits "worktree:changed" when files change outside .git, so
// the WIP view follows edits made in an editor.
func (s *Session) watchWorktree() {
	ignored, err := s.repo.IgnoredDirs(s.ctx)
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
		return created && s.repo.IsIgnored(s.ctx, rel)
	}
	w, err := watch.StartTree(s.repo.Root, skip, func() { s.emit("worktree:changed") })
	if err != nil {
		log.Printf("working tree watch disabled: %v", err)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed { // tab closed while we were walking the tree
		w.Close()
		return
	}
	s.treeWatcher = w
}

// Status returns staged, unstaged and conflicted changes.
func (s *Session) Status() (*git.Status, error) {
	return s.repo.Status(s.ctx)
}

// WorkingDiff returns the diff of one uncommitted change.
func (s *Session) WorkingDiff(c git.Change, staged bool) (string, error) {
	return s.repo.WorkingDiff(s.ctx, c, staged)
}

// Stage adds files to the index.
func (s *Session) Stage(paths []string) error {
	return s.repo.Run(s.ctx, git.StageCmd(paths...))
}

// StageAll stages every change, including untracked files.
func (s *Session) StageAll() error {
	return s.repo.Run(s.ctx, git.StageAllCmd())
}

// Unstage removes files from the index.
func (s *Session) Unstage(paths []string) error {
	return s.repo.Run(s.ctx, git.UnstageCmd(s.repo.HasHead(s.ctx), paths...))
}

// UnstageAll empties the index back to HEAD.
func (s *Session) UnstageAll() error {
	return s.repo.Run(s.ctx, git.UnstageCmd(s.repo.HasHead(s.ctx), "."))
}

// discardCmds plans discarding the unstaged changes of paths.
func (s *Session) discardCmds(paths []string) ([]git.Cmd, error) {
	st, err := s.repo.Status(s.ctx)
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
		return nil, i18n.Errorf("no unstaged changes to discard in %s", strings.Join(paths, ", "))
	}
	return git.DiscardCmds(changes), nil
}

// DiscardPlan returns the commands Discard would run, for confirmation.
func (s *Session) DiscardPlan(paths []string) ([]string, error) {
	cmds, err := s.discardCmds(paths)
	return render(cmds), err
}

// Discard throws away the unstaged changes of paths.
func (s *Session) Discard(paths []string) error {
	cmds, err := s.discardCmds(paths)
	if err != nil {
		return err
	}
	return s.repo.Run(s.ctx, cmds...)
}

// HunkPlan returns the command ApplyHunk would run, for confirmation.
func (s *Session) HunkPlan(diff string, hunk int, op string) (string, error) {
	cmd, err := git.HunkCmd(diff, hunk, git.HunkOp(op))
	return cmd.String(), err
}

// ApplyHunk stages, unstages or discards one hunk of a working diff.
func (s *Session) ApplyHunk(diff string, hunk int, op string) error {
	cmd, err := git.HunkCmd(diff, hunk, git.HunkOp(op))
	if err != nil {
		return err
	}
	return s.repo.Run(s.ctx, cmd)
}

// Commit records the index. With stageAll every change is staged first.
func (s *Session) Commit(summary, body string, amend, stageAll bool) error {
	if strings.TrimSpace(summary) == "" {
		return i18n.Error("the commit summary cannot be empty")
	}
	var cmds []git.Cmd
	if stageAll {
		cmds = append(cmds, git.StageAllCmd())
	}
	cmds = append(cmds, git.CommitCmd(summary, body, amend))
	return s.repo.Run(s.ctx, cmds...)
}

// LastCommitMessage returns HEAD's message, to prefill an amend.
func (s *Session) LastCommitMessage() (string, error) {
	return s.repo.LastMessage(s.ctx)
}

func render(cmds []git.Cmd) []string {
	out := make([]string, len(cmds))
	for i, c := range cmds {
		out[i] = c.String()
	}
	return out
}
