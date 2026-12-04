package main

import (
	"strings"

	"hiedra/internal/git"
)

// Checkout switches to a local branch.
func (s *Session) Checkout(branch string) error {
	return s.repo.Run(s.ctx, git.SwitchCmd(branch))
}

// CheckoutDetached checks out a commit without a branch.
func (s *Session) CheckoutDetached(rev string) error {
	return s.repo.Run(s.ctx, git.SwitchDetachCmd(rev))
}

// TrackRemote creates and checks out a local branch following remoteRef
// ("origin/feature" -> "feature").
func (s *Session) TrackRemote(remoteRef string) error {
	_, local, _ := strings.Cut(remoteRef, "/")
	return s.repo.Run(s.ctx, git.TrackCmd(local, remoteRef))
}

// CreateBranch creates name at rev, optionally checking it out.
func (s *Session) CreateBranch(name, rev string, checkout bool) error {
	return s.repo.Run(s.ctx, git.CreateBranchCmd(strings.TrimSpace(name), rev, checkout))
}

// RenameBranch renames a local branch.
func (s *Session) RenameBranch(from, to string) error {
	return s.repo.Run(s.ctx, git.RenameBranchCmd(from, strings.TrimSpace(to)))
}

// DeleteBranchPlan returns the command DeleteBranch would run.
func (s *Session) DeleteBranchPlan(name string, force bool) string {
	return git.DeleteBranchCmd(name, force).String()
}

// DeleteBranch deletes a local branch; without force git refuses when it has
// unmerged commits.
func (s *Session) DeleteBranch(name string, force bool) error {
	return s.repo.Run(s.ctx, git.DeleteBranchCmd(name, force))
}

// Merge merges rev into the current branch.
func (s *Session) Merge(rev string) error {
	return s.repo.Run(s.ctx, git.MergeCmd(rev))
}

// RebasePlan returns the command Rebase would run.
func (s *Session) RebasePlan(rev string) string {
	return git.RebaseCmd(rev).String()
}

// Rebase replays the current branch on top of rev.
func (s *Session) Rebase(rev string) error {
	return s.repo.Run(s.ctx, git.RebaseCmd(rev))
}

// AbortPlan returns the command Abort would run for the current operation.
func (s *Session) AbortPlan() string {
	return git.AbortCmd(s.repo.Operation(s.ctx).Kind).String()
}

// Abort cancels the merge/rebase/cherry-pick/revert in progress.
func (s *Session) Abort() error {
	return s.repo.Run(s.ctx, git.AbortCmd(s.repo.Operation(s.ctx).Kind))
}

// Continue resumes the operation in progress after resolving conflicts.
func (s *Session) Continue() error {
	return s.repo.Run(s.ctx, git.ContinueCmd(s.repo.Operation(s.ctx).Kind))
}

// ConflictFor returns the segments of a conflicted file for the merge editor.
func (s *Session) ConflictFor(path string) (*git.Conflict, error) {
	return s.repo.ConflictFor(s.ctx, path)
}

// ResolveWith resolves conflicted files with one side ("ours"/"theirs");
// files that side deleted are deleted.
func (s *Session) ResolveWith(side string, paths []string) error {
	cmds, err := s.repo.ResolveSideCmds(s.ctx, side, paths...)
	if err != nil {
		return err
	}
	return s.repo.Run(s.ctx, cmds...)
}

// MarkResolved stages conflicted files edited elsewhere.
func (s *Session) MarkResolved(paths []string) error {
	return s.repo.Run(s.ctx, git.MarkResolvedCmd(paths...))
}

// SaveResolution writes the merge editor's result and marks it resolved.
func (s *Session) SaveResolution(path, content string) error {
	if err := s.repo.SaveResolution(path, content); err != nil {
		return err
	}
	return s.repo.Run(s.ctx, git.MarkResolvedCmd(path))
}
