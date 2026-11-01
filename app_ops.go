package main

import (
	"kraken/internal/git"
)

// --- stash -------------------------------------------------------------------

// StashPlan returns the command Stash would run.
func (a *App) StashPlan(message string, untracked bool) string {
	return git.StashPushCmd(message, untracked).String()
}

// Stash saves uncommitted changes and cleans the working tree.
func (a *App) Stash(message string, untracked bool) error {
	return a.repo.Run(a.ctx, git.StashPushCmd(message, untracked))
}

// stashCmd resolves a stash hash to its current stash@{n} and builds a command.
func (a *App) stashCmd(hash string, build func(string) git.Cmd) (git.Cmd, error) {
	ref, err := a.repo.StashRef(a.ctx, hash)
	if err != nil {
		return git.Cmd{}, err
	}
	return build(ref), nil
}

// StashApply restores a stash and keeps it.
func (a *App) StashApply(hash string) error {
	c, err := a.stashCmd(hash, git.StashApplyCmd)
	if err != nil {
		return err
	}
	return a.repo.Run(a.ctx, c)
}

// StashPop restores a stash and removes it.
func (a *App) StashPop(hash string) error {
	c, err := a.stashCmd(hash, git.StashPopCmd)
	if err != nil {
		return err
	}
	return a.repo.Run(a.ctx, c)
}

// StashDropPlan returns the command StashDrop would run.
func (a *App) StashDropPlan(hash string) (string, error) {
	c, err := a.stashCmd(hash, git.StashDropCmd)
	return c.String(), err
}

// StashDrop deletes a stash.
func (a *App) StashDrop(hash string) error {
	c, err := a.stashCmd(hash, git.StashDropCmd)
	if err != nil {
		return err
	}
	return a.repo.Run(a.ctx, c)
}

// isStash reports whether hash is one of the stash entries.
func (a *App) isStash(hash string) bool {
	_, err := a.repo.StashRef(a.ctx, hash)
	return err == nil
}

// --- commits -------------------------------------------------------------------

func (a *App) isMerge(hash string) bool {
	d, err := a.repo.Show(a.ctx, hash)
	return err == nil && len(d.Parents) > 1
}

// CherryPick applies hash on top of the current branch.
func (a *App) CherryPick(hash string) error {
	return a.repo.Run(a.ctx, git.CherryPickCmd(hash, a.isMerge(hash)))
}

// Revert creates a commit undoing hash.
func (a *App) Revert(hash string) error {
	return a.repo.Run(a.ctx, git.RevertCmd(hash, a.isMerge(hash)))
}

// ResetPlan returns the command Reset would run.
func (a *App) ResetPlan(mode, hash string) (string, error) {
	c, err := git.ResetCmd(git.ResetMode(mode), hash)
	return c.String(), err
}

// Reset moves the current branch to hash (soft, mixed or hard).
func (a *App) Reset(mode, hash string) error {
	c, err := git.ResetCmd(git.ResetMode(mode), hash)
	if err != nil {
		return err
	}
	return a.repo.Run(a.ctx, c)
}

// --- tags --------------------------------------------------------------------

// TagPlan returns the command CreateTag would run.
func (a *App) TagPlan(name, hash, message string, annotated bool) string {
	return git.TagCmd(name, hash, message, annotated).String()
}

// CreateTag creates a lightweight or annotated tag at hash.
func (a *App) CreateTag(name, hash, message string, annotated bool) error {
	return a.repo.Run(a.ctx, git.TagCmd(name, hash, message, annotated))
}

// DeleteTagPlan returns the command DeleteTag would run.
func (a *App) DeleteTagPlan(name string) string { return git.DeleteTagCmd(name).String() }

// DeleteTag deletes a local tag.
func (a *App) DeleteTag(name string) error {
	return a.repo.Run(a.ctx, git.DeleteTagCmd(name))
}

// PushTagPlan returns the command PushTag would run.
func (a *App) PushTagPlan(remote, name string) string { return git.PushTagCmd(remote, name).String() }

// PushTag uploads a tag to remote.
func (a *App) PushTag(remote, name string) error {
	ctx, cancel := a.remoteCtx()
	defer cancel()
	return a.repo.Run(ctx, git.PushTagCmd(remote, name))
}
