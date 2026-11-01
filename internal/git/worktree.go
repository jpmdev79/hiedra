package git

import (
	"fmt"
	"strings"
)

// Builders for commands that change the index or working tree. They only
// describe the commands, so the UI can show them for confirmation before
// running them with Repo.Run.

// StageCmd adds paths (including deletions) to the index.
func StageCmd(paths ...string) Cmd {
	return Cmd{Args: append([]string{"add", "--"}, paths...)}
}

// StageAllCmd stages every change, including untracked files.
func StageAllCmd() Cmd {
	return Cmd{Args: []string{"add", "--all"}}
}

// UnstageCmd removes paths from the index, back to HEAD. Without commits
// there is no HEAD to restore from, so the paths are simply dropped.
func UnstageCmd(hasHead bool, paths ...string) Cmd {
	if !hasHead {
		return Cmd{Args: append([]string{"rm", "--cached", "-r", "-q", "--"}, paths...)}
	}
	return Cmd{Args: append([]string{"restore", "--staged", "--"}, paths...)}
}

// DiscardCmds throws away unstaged changes: tracked files are restored from
// the index and untracked ones deleted.
func DiscardCmds(changes []Change) []Cmd {
	var tracked, untracked []string
	for _, c := range changes {
		if c.Status == "?" {
			untracked = append(untracked, c.Path)
		} else {
			tracked = append(tracked, c.Path)
		}
	}
	var cmds []Cmd
	if len(tracked) > 0 {
		cmds = append(cmds, Cmd{Args: append([]string{"restore", "--worktree", "--"}, tracked...)})
	}
	if len(untracked) > 0 {
		cmds = append(cmds, Cmd{Args: append([]string{"clean", "-f", "--"}, untracked...)})
	}
	return cmds
}

// HunkOp says what to do with one hunk of a diff.
type HunkOp string

const (
	HunkStage   HunkOp = "stage"   // from an unstaged diff into the index
	HunkUnstage HunkOp = "unstage" // from a staged diff back out of the index
	HunkDiscard HunkOp = "discard" // remove from the working tree
)

// HunkCmd builds the `git apply` that performs op on hunk i of a single-file
// unified diff.
func HunkCmd(diff string, i int, op HunkOp) (Cmd, error) {
	patch, err := ExtractHunk(diff, i)
	if err != nil {
		return Cmd{}, err
	}
	args := []string{"apply", "--whitespace=nowarn"}
	switch op {
	case HunkStage:
		args = append(args, "--cached")
	case HunkUnstage:
		args = append(args, "--cached", "--reverse")
	case HunkDiscard:
		args = append(args, "--reverse")
	default:
		return Cmd{}, fmt.Errorf("unknown hunk operation %q", op)
	}
	return Cmd{Args: args, Stdin: patch}, nil
}

// ExtractHunk returns a patch with the file header of diff and only its i-th
// hunk (0-based).
func ExtractHunk(diff string, i int) (string, error) {
	lines := strings.SplitAfter(diff, "\n")
	var header []string
	var hunks [][]string
	for _, l := range lines {
		if l == "" {
			continue
		}
		switch {
		case strings.HasPrefix(l, "@@"):
			hunks = append(hunks, []string{l})
		case len(hunks) == 0:
			header = append(header, l)
		default:
			hunks[len(hunks)-1] = append(hunks[len(hunks)-1], l)
		}
	}
	if i < 0 || i >= len(hunks) {
		return "", fmt.Errorf("hunk %d out of range (diff has %d)", i, len(hunks))
	}
	if len(header) == 0 {
		return "", fmt.Errorf("diff has no file header")
	}
	patch := strings.Join(header, "") + strings.Join(hunks[i], "")
	if !strings.HasSuffix(patch, "\n") {
		patch += "\n"
	}
	return patch, nil
}

// CommitCmd records the index as a new commit (or replaces HEAD with amend).
func CommitCmd(summary, body string, amend bool) Cmd {
	args := []string{"commit", "-m", summary}
	if body = strings.TrimSpace(body); body != "" {
		args = append(args, "-m", body)
	}
	if amend {
		args = append(args, "--amend")
	}
	return Cmd{Args: args}
}
