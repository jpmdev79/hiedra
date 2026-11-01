package main

import (
	"strings"

	"kraken/internal/git"
)

// Checkout switches to a local branch.
func (a *App) Checkout(branch string) error {
	return a.repo.Run(a.ctx, git.SwitchCmd(branch))
}

// CheckoutDetached checks out a commit without a branch.
func (a *App) CheckoutDetached(rev string) error {
	return a.repo.Run(a.ctx, git.SwitchDetachCmd(rev))
}

// TrackRemote creates and checks out a local branch following remoteRef
// ("origin/feature" -> "feature").
func (a *App) TrackRemote(remoteRef string) error {
	_, local, _ := strings.Cut(remoteRef, "/")
	return a.repo.Run(a.ctx, git.TrackCmd(local, remoteRef))
}

// CreateBranch creates name at rev, optionally checking it out.
func (a *App) CreateBranch(name, rev string, checkout bool) error {
	return a.repo.Run(a.ctx, git.CreateBranchCmd(strings.TrimSpace(name), rev, checkout))
}

// RenameBranch renames a local branch.
func (a *App) RenameBranch(from, to string) error {
	return a.repo.Run(a.ctx, git.RenameBranchCmd(from, strings.TrimSpace(to)))
}

// DeleteBranchPlan returns the command DeleteBranch would run.
func (a *App) DeleteBranchPlan(name string, force bool) string {
	return git.DeleteBranchCmd(name, force).String()
}

// DeleteBranch deletes a local branch; without force git refuses when it has
// unmerged commits.
func (a *App) DeleteBranch(name string, force bool) error {
	return a.repo.Run(a.ctx, git.DeleteBranchCmd(name, force))
}

// Merge merges rev into the current branch.
func (a *App) Merge(rev string) error {
	return a.repo.Run(a.ctx, git.MergeCmd(rev))
}

// RebasePlan returns the command Rebase would run.
func (a *App) RebasePlan(rev string) string {
	return git.RebaseCmd(rev).String()
}

// Rebase replays the current branch on top of rev.
func (a *App) Rebase(rev string) error {
	return a.repo.Run(a.ctx, git.RebaseCmd(rev))
}

// AbortPlan returns the command Abort would run for the current operation.
func (a *App) AbortPlan() string {
	return git.AbortCmd(a.repo.Operation(a.ctx).Kind).String()
}

// Abort cancels the merge/rebase/cherry-pick/revert in progress.
func (a *App) Abort() error {
	return a.repo.Run(a.ctx, git.AbortCmd(a.repo.Operation(a.ctx).Kind))
}

// Continue resumes the operation in progress after resolving conflicts.
func (a *App) Continue() error {
	return a.repo.Run(a.ctx, git.ContinueCmd(a.repo.Operation(a.ctx).Kind))
}

// ConflictFor returns the segments of a conflicted file for the merge editor.
func (a *App) ConflictFor(path string) (*git.Conflict, error) {
	return a.repo.ConflictFor(a.ctx, path)
}

// ResolveWith resolves conflicted files with one side ("ours"/"theirs").
func (a *App) ResolveWith(side string, paths []string) error {
	return a.repo.Run(a.ctx, git.CheckoutSideCmds(side, paths...)...)
}

// MarkResolved stages conflicted files edited elsewhere.
func (a *App) MarkResolved(paths []string) error {
	return a.repo.Run(a.ctx, git.MarkResolvedCmd(paths...))
}

// SaveResolution writes the merge editor's result and marks it resolved.
func (a *App) SaveResolution(path, content string) error {
	if err := a.repo.SaveResolution(path, content); err != nil {
		return err
	}
	return a.repo.Run(a.ctx, git.MarkResolvedCmd(path))
}
