package git

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Branch is a local branch with its upstream tracking state.
type Branch struct {
	Name     string `json:"name"`
	Target   string `json:"target"`
	Current  bool   `json:"current"`
	Upstream string `json:"upstream,omitempty"` // e.g. "origin/main"
	Remote   string `json:"remote,omitempty"`   // upstream's remote, e.g. "origin"
	// RemoteBranch is the branch name on the remote (usually equal to Name).
	RemoteBranch string `json:"remoteBranch,omitempty"`
	Ahead        int    `json:"ahead"`
	Behind       int    `json:"behind"`
	Gone         bool   `json:"gone"` // upstream configured but deleted
}

// Branches lists local branches.
func (r *Repo) Branches(ctx context.Context) ([]Branch, error) {
	out, err := r.read(ctx, "for-each-ref",
		"--format=%(refname:short)%00%(objectname)%00%(HEAD)%00%(upstream:short)%00%(upstream:track,nobracket)%00%(upstream:remotename)%00%(upstream:remoteref)",
		"refs/heads")
	if err != nil {
		return nil, err
	}
	return parseBranches(out), nil
}

func parseBranches(out []byte) []Branch {
	branches := []Branch{}
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		f := strings.Split(line, "\x00")
		if len(f) != 7 {
			continue
		}
		b := Branch{Name: f[0], Target: f[1], Current: f[2] == "*", Upstream: f[3],
			Remote: f[5], RemoteBranch: strings.TrimPrefix(f[6], "refs/heads/")}
		// track is e.g. "ahead 2, behind 1", "behind 3" or "gone".
		for _, part := range strings.Split(f[4], ", ") {
			k, v, _ := strings.Cut(part, " ")
			n, _ := strconv.Atoi(v)
			switch k {
			case "ahead":
				b.Ahead = n
			case "behind":
				b.Behind = n
			case "gone":
				b.Gone = true
			}
		}
		branches = append(branches, b)
	}
	return branches
}

// Stash is one entry of the stash list.
type Stash struct {
	Ref     string `json:"ref"` // stash@{0}
	Hash    string `json:"hash"`
	Message string `json:"message"`
	Time    int64  `json:"time"`
}

// Stashes lists stash entries, newest first.
func (r *Repo) Stashes(ctx context.Context) ([]Stash, error) {
	out, err := r.read(ctx, "stash", "list", "--format=%gd"+fieldSep+"%H"+fieldSep+"%gs"+fieldSep+"%ct")
	if err != nil {
		return nil, err
	}
	stashes := []Stash{}
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		f := strings.Split(line, fieldSep)
		if len(f) != 4 {
			continue
		}
		t, _ := strconv.ParseInt(f[3], 10, 64)
		stashes = append(stashes, Stash{Ref: f[0], Hash: f[1], Message: f[2], Time: t})
	}
	return stashes, nil
}

// Operation describes a merge, rebase, cherry-pick or revert that stopped
// and is waiting for the user (usually because of conflicts).
type Operation struct {
	Kind   string `json:"kind"`   // merge, rebase, cherry-pick, revert; "" when none
	Ours   string `json:"ours"`   // label for the "ours" side
	Theirs string `json:"theirs"` // label for the "theirs" side
	Step   int    `json:"step"`   // rebase progress, 1-based
	Total  int    `json:"total"`
}

// Operation reports the operation in progress, read from .git state files.
func (r *Repo) Operation(ctx context.Context) Operation {
	exists := func(name string) bool {
		_, err := os.Stat(filepath.Join(r.GitDir, name))
		return err == nil
	}
	file := func(name string) string {
		b, _ := os.ReadFile(filepath.Join(r.GitDir, name))
		return strings.TrimSpace(string(b))
	}
	head := func() string {
		if out, err := r.read(ctx, "symbolic-ref", "-q", "--short", "HEAD"); err == nil {
			return strings.TrimSpace(string(out))
		}
		return "HEAD"
	}

	switch {
	case exists("rebase-merge") || exists("rebase-apply"):
		dir := "rebase-merge"
		step, total := file(dir+"/msgnum"), file(dir+"/end")
		if !exists(dir) {
			dir = "rebase-apply"
			step, total = file(dir+"/next"), file(dir+"/last")
		}
		op := Operation{Kind: "rebase"}
		op.Step, _ = strconv.Atoi(step)
		op.Total, _ = strconv.Atoi(total)
		// While rebasing, "ours" is the branch being rebased onto and
		// "theirs" the commit being replayed from the original branch.
		op.Ours = r.nameRev(ctx, file(dir+"/onto"))
		op.Theirs = strings.TrimPrefix(file(dir+"/head-name"), "refs/heads/")
		return op
	case exists("MERGE_HEAD"):
		return Operation{Kind: "merge", Ours: head(), Theirs: r.nameRev(ctx, file("MERGE_HEAD"))}
	case exists("CHERRY_PICK_HEAD"):
		return Operation{Kind: "cherry-pick", Ours: head(), Theirs: r.nameRev(ctx, file("CHERRY_PICK_HEAD"))}
	case exists("REVERT_HEAD"):
		return Operation{Kind: "revert", Ours: head(), Theirs: "revert " + r.nameRev(ctx, file("REVERT_HEAD"))}
	}
	return Operation{}
}

// nameRev gives a branch-ish name for a commit, falling back to its short hash.
func (r *Repo) nameRev(ctx context.Context, hash string) string {
	if hash == "" {
		return ""
	}
	out, err := r.read(ctx, "name-rev", "--name-only", "--no-undefined", "--exclude=refs/tags/*", hash)
	if name := strings.TrimSpace(string(out)); err == nil && name != "" {
		return name
	}
	return shortHash(hash)
}

func shortHash(h string) string {
	if len(h) > 7 {
		return h[:7]
	}
	return h
}

// --- command builders --------------------------------------------------------

// SwitchCmd checks out a local branch.
func SwitchCmd(branch string) Cmd { return Cmd{Args: []string{"switch", branch}} }

// SwitchDetachCmd checks out a commit without a branch.
func SwitchDetachCmd(rev string) Cmd { return Cmd{Args: []string{"switch", "--detach", rev}} }

// TrackCmd creates a local branch following a remote one and checks it out.
func TrackCmd(local, remoteRef string) Cmd {
	return Cmd{Args: []string{"switch", "-c", local, "--track", remoteRef}}
}

// CreateBranchCmd creates name at rev, optionally checking it out.
func CreateBranchCmd(name, rev string, checkout bool) Cmd {
	if checkout {
		return Cmd{Args: []string{"switch", "-c", name, rev}}
	}
	return Cmd{Args: []string{"branch", name, rev}}
}

// DeleteBranchCmd deletes a local branch; force drops unmerged commits.
func DeleteBranchCmd(name string, force bool) Cmd {
	flag := "-d"
	if force {
		flag = "-D"
	}
	return Cmd{Args: []string{"branch", flag, name}}
}

// RenameBranchCmd renames a local branch.
func RenameBranchCmd(from, to string) Cmd { return Cmd{Args: []string{"branch", "-m", from, to}} }

// MergeCmd merges rev into the current branch, fast-forwarding when possible.
func MergeCmd(rev string) Cmd { return Cmd{Args: []string{"merge", "--no-edit", rev}} }

// RebaseCmd replays the current branch on top of rev.
func RebaseCmd(rev string) Cmd { return Cmd{Args: []string{"rebase", rev}} }

// noEditor keeps git from opening an editor for messages it already has.
var noEditor = []string{"GIT_EDITOR=true"}

// ContinueCmd resumes a stopped operation once conflicts are resolved.
func ContinueCmd(kind string) Cmd {
	switch kind {
	case "merge":
		// --cleanup=strip drops git's "# Conflicts:" comment lines, which
		// --no-edit would otherwise keep in the message.
		return Cmd{Args: []string{"commit", "--no-edit", "--cleanup=strip"}, Env: noEditor}
	default: // rebase, cherry-pick, revert
		return Cmd{Args: []string{kind, "--continue"}, Env: noEditor}
	}
}

// AbortCmd cancels a stopped operation, restoring the state before it.
func AbortCmd(kind string) Cmd { return Cmd{Args: []string{kind, "--abort"}} }

// CheckoutSideCmds resolves conflicted paths wholesale with one side's
// version ("ours" or "theirs") and marks them resolved.
func CheckoutSideCmds(side string, paths ...string) []Cmd {
	return []Cmd{
		{Args: append([]string{"checkout", "--" + side, "--"}, paths...)},
		MarkResolvedCmd(paths...),
	}
}

// MarkResolvedCmd stages conflicted paths, telling git they're resolved.
func MarkResolvedCmd(paths ...string) Cmd { return StageCmd(paths...) }
