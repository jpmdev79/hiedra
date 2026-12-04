package git

import (
	"bytes"
	"context"
	"fmt"
	"strings"
)

// FileCommit is one commit in the history of a single file, with how that
// file changed in it.
type FileCommit struct {
	Commit
	Body    string `json:"body"`
	Status  string `json:"status"`            // A, M, D, R, C, T
	Path    string `json:"path"`              // the file's path in this commit
	OldPath string `json:"oldPath,omitempty"` // previous path, for renames and copies
}

// Tree lists every file path in rev, relative to the repository root.
func (r *Repo) Tree(ctx context.Context, rev string) ([]string, error) {
	out, err := r.read(ctx, "ls-tree", "-r", "-z", "--name-only", "--full-tree", rev)
	if err != nil {
		return nil, err
	}
	s := strings.TrimSuffix(string(out), "\x00")
	if s == "" {
		return nil, nil
	}
	return strings.Split(s, "\x00"), nil
}

// headerEnd closes the commit header in FileLog's format, so the body can
// contain anything and the name-status part is easy to split off.
const headerEnd = "\x1d"

// FileLog returns the commits reachable from rev that touched path, newest
// first, following renames like `git log --follow`.
func (r *Repo) FileLog(ctx context.Context, rev, path string) ([]FileCommit, error) {
	format := recordSep + strings.Join([]string{"%H", "%P", "%an", "%ae", "%at", "%s", "%b"}, fieldSep) + headerEnd
	out, err := r.read(ctx, "log", "--follow", "-M", "--name-status", "-z", "--format="+format, rev, "--", path)
	if err != nil {
		return nil, err
	}
	return parseFileLog(out)
}

func parseFileLog(out []byte) ([]FileCommit, error) {
	var commits []FileCommit
	for rec := range bytes.SplitSeq(out, []byte(recordSep)) {
		header, changes, ok := strings.Cut(string(rec), headerEnd)
		if !ok {
			continue
		}
		f := strings.SplitN(header, fieldSep, 7)
		if len(f) != 7 {
			return nil, fmt.Errorf("malformed file log record: %q", header)
		}
		c, err := parseLog([]byte(strings.Join(f[:6], fieldSep)))
		if err != nil {
			return nil, err
		}
		fc := FileCommit{Commit: c[0], Body: strings.TrimSpace(f[6])}
		// With --follow only the followed file is listed; it is the last one.
		if files := parseNameStatus([]byte(strings.TrimLeft(changes, "\x00\n"))); len(files) > 0 {
			f := files[len(files)-1]
			fc.Status, fc.Path, fc.OldPath = f.Status, f.Path, f.OldPath
		}
		commits = append(commits, fc)
	}
	return commits, nil
}

// Blob returns the contents of path as of rev.
func (r *Repo) Blob(ctx context.Context, rev, path string) ([]byte, error) {
	return r.read(ctx, "show", "--no-color", rev+":"+path)
}
