package git

import (
	"context"
	"fmt"
	"strings"
)

// CommitDetail is the full information shown for a selected commit.
type CommitDetail struct {
	Commit
	CommitterName string       `json:"committerName"`
	CommitTime    int64        `json:"commitTime"`
	Body          string       `json:"body"`
	Files         []FileChange `json:"files"`
}

// FileChange is one entry of a commit's file list.
type FileChange struct {
	Status  string `json:"status"` // A, M, D, R, C, T
	Path    string `json:"path"`
	OldPath string `json:"oldPath,omitempty"` // set for renames and copies
}

// Show returns the commit's metadata and the files it changed relative to its
// first parent.
func (r *Repo) Show(ctx context.Context, hash string) (*CommitDetail, error) {
	format := strings.Join([]string{"%H", "%P", "%an", "%ae", "%at", "%s", "%cn", "%ct", "%b"}, fieldSep)
	out, err := r.read(ctx, "show", "-s", "--format="+format, hash)
	if err != nil {
		return nil, err
	}
	f := strings.SplitN(string(out), fieldSep, 9)
	if len(f) != 9 {
		return nil, fmt.Errorf("malformed show output for %s", hash)
	}
	commits, err := parseLog([]byte(strings.Join(f[:6], fieldSep)))
	if err != nil {
		return nil, err
	}
	d := &CommitDetail{
		Commit:        commits[0],
		CommitterName: f[6],
		Body:          strings.TrimSpace(f[8]),
	}
	fmt.Sscan(f[7], &d.CommitTime)

	args := []string{"diff-tree", "-r", "-z", "-M", "--name-status", "--no-commit-id", "--root", hash}
	if len(d.Parents) > 0 {
		args = []string{"diff", "-z", "-M", "--name-status", d.Parents[0], hash}
	}
	out, err = r.read(ctx, args...)
	if err != nil {
		return nil, err
	}
	d.Files = parseNameStatus(out)
	return d, nil
}

// parseNameStatus parses NUL-separated `--name-status -z` output.
func parseNameStatus(out []byte) []FileChange {
	tok := strings.Split(strings.TrimSuffix(string(out), "\x00"), "\x00")
	var files []FileChange
	for i := 0; i < len(tok); {
		status := tok[i]
		if status == "" {
			i++
			continue
		}
		code := status[:1] // drop rename/copy similarity score, e.g. "R087"
		if (code == "R" || code == "C") && i+2 < len(tok) {
			files = append(files, FileChange{Status: code, OldPath: tok[i+1], Path: tok[i+2]})
			i += 3
			continue
		}
		if i+1 < len(tok) {
			files = append(files, FileChange{Status: code, Path: tok[i+1]})
		}
		i += 2
	}
	return files
}

// Diff returns the unified diff of one file in a commit against its first
// parent. oldPath is the pre-rename path, or empty.
func (r *Repo) Diff(ctx context.Context, hash, path, oldPath string) (string, error) {
	paths := []string{"--", path}
	if oldPath != "" {
		paths = append(paths, oldPath) // both sides are needed for rename detection
	}
	parents, err := r.read(ctx, "rev-parse", hash+"^@")
	if err != nil {
		return "", err
	}
	var args []string
	if p := strings.Fields(string(parents)); len(p) > 0 {
		args = append([]string{"diff", "-M", "--no-color", p[0], hash}, paths...)
	} else {
		args = append([]string{"show", "--format=", "--no-color", hash}, paths...)
	}
	out, err := r.read(ctx, args...)
	if err != nil {
		return "", err
	}
	return string(out), nil
}
