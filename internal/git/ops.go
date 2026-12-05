package git

import (
	"context"
	"strings"

	"hiedra/internal/i18n"
)

// --- stash ---------------------------------------------------------------

// StashPushCmd saves uncommitted changes (and optionally untracked files)
// and cleans the working tree.
func StashPushCmd(message string, untracked bool) Cmd {
	args := []string{"stash", "push"}
	if untracked {
		args = append(args, "--include-untracked")
	}
	if message = strings.TrimSpace(message); message != "" {
		args = append(args, "-m", message)
	}
	return Cmd{Args: args}
}

// StashApplyCmd restores a stash, keeping it in the list.
func StashApplyCmd(ref string) Cmd { return Cmd{Args: []string{"stash", "apply", ref}} }

// StashPopCmd restores a stash and removes it if it applied cleanly.
func StashPopCmd(ref string) Cmd { return Cmd{Args: []string{"stash", "pop", ref}} }

// StashDropCmd deletes a stash.
func StashDropCmd(ref string) Cmd { return Cmd{Args: []string{"stash", "drop", ref}} }

// StashRef finds the current stash@{n} name of a stash commit. Positions
// shift as stashes are added or dropped, so the UI identifies stashes by
// hash and this resolves them right before running a command.
func (r *Repo) StashRef(ctx context.Context, hash string) (string, error) {
	stashes, err := r.Stashes(ctx)
	if err != nil {
		return "", err
	}
	for _, s := range stashes {
		if s.Hash == hash {
			return s.Ref, nil
		}
	}
	return "", i18n.Errorf("stash %s no longer exists", shortHash(hash))
}

// StashUntracked lists the untracked files saved in a stash (they live in
// the stash commit's third parent), or nil when it has none.
func (r *Repo) StashUntracked(ctx context.Context, hash string) ([]FileChange, error) {
	if _, err := r.read(ctx, "rev-parse", "--verify", "-q", hash+"^3"); err != nil {
		return nil, nil
	}
	out, err := r.read(ctx, "show", "--format=", "--name-only", "-z", hash+"^3")
	if err != nil {
		return nil, err
	}
	var files []FileChange
	for _, p := range strings.Split(string(out), "\x00") {
		if p != "" {
			files = append(files, FileChange{Status: "A", Path: p})
		}
	}
	return files, nil
}

// StashUntrackedDiff shows an untracked file saved in a stash as added.
func (r *Repo) StashUntrackedDiff(ctx context.Context, hash, path string) (string, error) {
	out, err := r.read(ctx, "show", "--format=", "--no-color", hash+"^3", "--", path)
	return string(out), err
}

// --- commits ---------------------------------------------------------------

// CherryPickCmd applies a commit's changes as a new commit on HEAD. Merge
// commits are picked relative to their first parent.
func CherryPickCmd(hash string, merge bool) Cmd {
	if merge {
		return Cmd{Args: []string{"cherry-pick", "-m", "1", hash}}
	}
	return Cmd{Args: []string{"cherry-pick", hash}}
}

// RevertCmd creates a commit undoing hash.
func RevertCmd(hash string, merge bool) Cmd {
	args := []string{"revert", "--no-edit"}
	if merge {
		args = append(args, "-m", "1")
	}
	return Cmd{Args: append(args, hash)}
}

// ResetMode is soft, mixed or hard.
type ResetMode string

// ResetCmd moves the current branch to hash.
func ResetCmd(mode ResetMode, hash string) (Cmd, error) {
	switch mode {
	case "soft", "mixed", "hard":
		return Cmd{Args: []string{"reset", "--" + string(mode), hash}}, nil
	}
	return Cmd{}, i18n.Errorf("unknown reset mode %q", mode)
}

// --- tags --------------------------------------------------------------------

// TagCmd creates a tag at hash: annotated (a full object with message,
// tagger and date; the message defaults to the name) or lightweight (just
// a name pointing at the commit).
func TagCmd(name, hash, message string, annotated bool) Cmd {
	if annotated {
		if strings.TrimSpace(message) == "" {
			message = name
		}
		return Cmd{Args: []string{"tag", "-a", name, "-m", message, hash}}
	}
	return Cmd{Args: []string{"tag", name, hash}}
}

// DeleteTagCmd deletes a local tag.
func DeleteTagCmd(name string) Cmd { return Cmd{Args: []string{"tag", "-d", name}} }

// PushTagCmd uploads one tag; "tag <name>" avoids ambiguity with branches.
func PushTagCmd(remote, name string) Cmd { return Cmd{Args: []string{"push", remote, "tag", name}} }
