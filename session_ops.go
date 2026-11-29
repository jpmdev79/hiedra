package main

import (
	"hiedra/internal/git"
)

// --- stash -------------------------------------------------------------------

// StashPlan returns the command Stash would run.
func (s *Session) StashPlan(message string, untracked bool) string {
	return git.StashPushCmd(message, untracked).String()
}

// Stash saves uncommitted changes and cleans the working tree.
func (s *Session) Stash(message string, untracked bool) error {
	return s.repo.Run(s.ctx, git.StashPushCmd(message, untracked))
}

// stashCmd resolves a stash hash to its current stash@{n} and builds a command.
func (s *Session) stashCmd(hash string, build func(string) git.Cmd) (git.Cmd, error) {
	ref, err := s.repo.StashRef(s.ctx, hash)
	if err != nil {
		return git.Cmd{}, err
	}
	return build(ref), nil
}

// StashApply restores a stash and keeps it.
func (s *Session) StashApply(hash string) error {
	c, err := s.stashCmd(hash, git.StashApplyCmd)
	if err != nil {
		return err
	}
	return s.repo.Run(s.ctx, c)
}

// StashPop restores a stash and removes it.
func (s *Session) StashPop(hash string) error {
	c, err := s.stashCmd(hash, git.StashPopCmd)
	if err != nil {
		return err
	}
	return s.repo.Run(s.ctx, c)
}

// StashDropPlan returns the command StashDrop would run.
func (s *Session) StashDropPlan(hash string) (string, error) {
	c, err := s.stashCmd(hash, git.StashDropCmd)
	return c.String(), err
}

// StashDrop deletes a stash.
func (s *Session) StashDrop(hash string) error {
	c, err := s.stashCmd(hash, git.StashDropCmd)
	if err != nil {
		return err
	}
	return s.repo.Run(s.ctx, c)
}

// isStash reports whether hash is one of the stash entries.
func (s *Session) isStash(hash string) bool {
	_, err := s.repo.StashRef(s.ctx, hash)
	return err == nil
}

// --- commits -------------------------------------------------------------------

func (s *Session) isMerge(hash string) bool {
	d, err := s.repo.Show(s.ctx, hash)
	return err == nil && len(d.Parents) > 1
}

// CherryPick applies hash on top of the current branch.
func (s *Session) CherryPick(hash string) error {
	return s.repo.Run(s.ctx, git.CherryPickCmd(hash, s.isMerge(hash)))
}

// Revert creates a commit undoing hash.
func (s *Session) Revert(hash string) error {
	return s.repo.Run(s.ctx, git.RevertCmd(hash, s.isMerge(hash)))
}

// ResetPlan returns the command Reset would run.
func (s *Session) ResetPlan(mode, hash string) (string, error) {
	c, err := git.ResetCmd(git.ResetMode(mode), hash)
	return c.String(), err
}

// Reset moves the current branch to hash (soft, mixed or hard).
func (s *Session) Reset(mode, hash string) error {
	c, err := git.ResetCmd(git.ResetMode(mode), hash)
	if err != nil {
		return err
	}
	return s.repo.Run(s.ctx, c)
}

// --- tags --------------------------------------------------------------------

// TagPlan returns the command CreateTag would run.
func (s *Session) TagPlan(name, hash, message string, annotated bool) string {
	return git.TagCmd(name, hash, message, annotated).String()
}

// CreateTag creates a lightweight or annotated tag at hash.
func (s *Session) CreateTag(name, hash, message string, annotated bool) error {
	return s.repo.Run(s.ctx, git.TagCmd(name, hash, message, annotated))
}

// DeleteTagPlan returns the command DeleteTag would run.
func (s *Session) DeleteTagPlan(name string) string { return git.DeleteTagCmd(name).String() }

// DeleteTag deletes a local tag.
func (s *Session) DeleteTag(name string) error {
	return s.repo.Run(s.ctx, git.DeleteTagCmd(name))
}

// PushTagPlan returns the command PushTag would run.
func (s *Session) PushTagPlan(remote, name string) string {
	return git.PushTagCmd(remote, name).String()
}

// PushTag uploads a tag to remote.
func (s *Session) PushTag(remote, name string) error {
	ctx, cancel := s.remoteCtx()
	defer cancel()
	return s.repo.Run(ctx, git.PushTagCmd(remote, name))
}
