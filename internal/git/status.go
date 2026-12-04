package git

import (
	"context"
	"fmt"
	"strings"
)

// Change is one path with uncommitted changes, as seen by `git status`.
type Change struct {
	Path    string `json:"path"`
	OldPath string `json:"oldPath,omitempty"` // rename/copy source
	// Status letter for the relevant side: A, M, D, R, C, T, U (conflict) or
	// ? (untracked).
	Status string `json:"status"`
	// For conflicts, git's two-letter code: UU both modified, AA both added,
	// UD/DU deleted by them/us, AU/UA added by us/them, DD both deleted.
	Conflict string `json:"conflict,omitempty"`
}

// Status splits the working tree's changes into the index (staged) and the
// working tree (unstaged). A file can appear in both lists.
type Status struct {
	Staged     []Change `json:"staged"`
	Unstaged   []Change `json:"unstaged"`
	Conflicted []Change `json:"conflicted"`
}

// Empty reports whether there is nothing to commit or stage.
func (s *Status) Empty() bool {
	return len(s.Staged)+len(s.Unstaged)+len(s.Conflicted) == 0
}

// Status reads the working tree state.
func (r *Repo) Status(ctx context.Context) (*Status, error) {
	out, err := r.read(ctx, "status", "--porcelain=v2", "-z", "--untracked-files=all")
	if err != nil {
		return nil, err
	}
	return parseStatus(out)
}

// parseStatus parses `git status --porcelain=v2 -z`.
func parseStatus(out []byte) (*Status, error) {
	st := &Status{Staged: []Change{}, Unstaged: []Change{}, Conflicted: []Change{}}
	tok := strings.Split(strings.TrimSuffix(string(out), "\x00"), "\x00")
	for i := 0; i < len(tok); i++ {
		line := tok[i]
		if line == "" {
			continue
		}
		switch line[0] {
		case '1': // 1 XY sub mH mI mW hH hI path
			f := strings.SplitN(line, " ", 9)
			if len(f) != 9 {
				return nil, fmt.Errorf("malformed status entry %q", line)
			}
			addXY(st, f[1], f[8], "")
		case '2': // 2 XY sub mH mI mW hH hI Xscore path, then origPath token
			f := strings.SplitN(line, " ", 10)
			if len(f) != 10 || i+1 >= len(tok) {
				return nil, fmt.Errorf("malformed status entry %q", line)
			}
			i++
			addXY(st, f[1], f[9], tok[i])
		case 'u': // u XY sub m1 m2 m3 mW h1 h2 h3 path
			f := strings.SplitN(line, " ", 11)
			if len(f) != 11 {
				return nil, fmt.Errorf("malformed status entry %q", line)
			}
			st.Conflicted = append(st.Conflicted, Change{Path: f[10], Status: "U", Conflict: f[1]})
		case '?':
			st.Unstaged = append(st.Unstaged, Change{Path: line[2:], Status: "?"})
		}
	}
	return st, nil
}

func addXY(st *Status, xy, path, oldPath string) {
	if x := xy[0]; x != '.' {
		st.Staged = append(st.Staged, Change{Path: path, OldPath: oldPath, Status: string(x)})
	}
	if y := xy[1]; y != '.' {
		// Renames are an index concept; in the working tree it's just a change.
		st.Unstaged = append(st.Unstaged, Change{Path: path, Status: string(y)})
	}
}

// WorkingDiff returns the unified diff of one changed file: index vs HEAD
// when staged, otherwise working tree vs index. Untracked files are shown as
// entirely added.
func (r *Repo) WorkingDiff(ctx context.Context, c Change, staged bool) (string, error) {
	var cmd Cmd
	switch {
	case c.Status == "?":
		cmd = Cmd{Args: []string{"diff", "--no-ext-diff", "--no-color", "--no-index", "--", "/dev/null", c.Path}, OkExit: []int{1}}
	case staged:
		args := []string{"diff", "--no-ext-diff", "--no-color", "-M", "--cached", "--", c.Path}
		if c.OldPath != "" {
			args = append(args, c.OldPath)
		}
		cmd = Cmd{Args: args}
	default:
		cmd = Cmd{Args: []string{"diff", "--no-ext-diff", "--no-color", "--", c.Path}}
	}
	out, err := r.exec(ctx, false, cmd)
	return string(out), err
}

// HasHead reports whether the repository has at least one commit.
func (r *Repo) HasHead(ctx context.Context) bool {
	_, err := r.read(ctx, "rev-parse", "--verify", "-q", "HEAD")
	return err == nil
}

// LastMessage returns the full message of HEAD, for amending.
func (r *Repo) LastMessage(ctx context.Context) (string, error) {
	out, err := r.read(ctx, "log", "-1", "--format=%B")
	return strings.TrimRight(string(out), "\n"), err
}

// IsIgnored reports whether path (relative to the root) is ignored.
func (r *Repo) IsIgnored(ctx context.Context, path string) bool {
	// Exit 1 means "not ignored"; an ignored path is echoed back.
	out, err := r.exec(ctx, false, Cmd{Args: []string{"check-ignore", "--", path}, OkExit: []int{1}})
	return err == nil && len(out) > 0
}

// IgnoredDirs lists ignored directories at their top level (relative paths,
// trailing slash), so watchers can skip them without descending.
func (r *Repo) IgnoredDirs(ctx context.Context) ([]string, error) {
	out, err := r.read(ctx, "ls-files", "-z", "--others", "--ignored", "--exclude-standard", "--directory")
	if err != nil {
		return nil, err
	}
	var dirs []string
	for _, p := range strings.Split(string(out), "\x00") {
		if strings.HasSuffix(p, "/") {
			dirs = append(dirs, p)
		}
	}
	return dirs, nil
}
