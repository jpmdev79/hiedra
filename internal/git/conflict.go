package git

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// emptyBlob is git's well-known empty blob id, always available, used as the
// base when both sides added the same path.
const emptyBlob = "e69de29bb2d1d6434b8b29ae775ad8c2e48c5391"

// Segment is a run of the merged file: either text both sides agree on
// (after git's automatic merge) or a conflict with each side's version.
type Segment struct {
	Conflict bool   `json:"conflict"`
	Text     string `json:"text,omitempty"` // when !Conflict
	Ours     string `json:"ours,omitempty"`
	Base     string `json:"base,omitempty"`
	Theirs   string `json:"theirs,omitempty"`
}

// Conflict is everything needed to resolve one conflicted file.
type Conflict struct {
	Path     string    `json:"path"`
	Segments []Segment `json:"segments"`
	// A side is missing when it deleted the file (modify/delete conflict);
	// then only whole-file choices make sense.
	HasOurs   bool `json:"hasOurs"`
	HasTheirs bool `json:"hasTheirs"`
}

// ConflictFor merges the index stages of path again (base, ours, theirs) and
// splits the result into segments.
func (r *Repo) ConflictFor(ctx context.Context, path string) (*Conflict, error) {
	out, err := r.read(ctx, "ls-files", "-u", "-z", "--", path)
	if err != nil {
		return nil, err
	}
	stages := map[string]string{}
	for _, entry := range strings.Split(string(out), "\x00") {
		// "<mode> <object> <stage>\t<path>"
		meta, _, ok := strings.Cut(entry, "\t")
		if f := strings.Fields(meta); ok && len(f) == 3 {
			stages[f[2]] = f[1]
		}
	}
	if len(stages) == 0 {
		return nil, fmt.Errorf("%s no tiene conflictos", path)
	}
	c := &Conflict{Path: path, HasOurs: stages["2"] != "", HasTheirs: stages["3"] != ""}
	if !c.HasOurs || !c.HasTheirs {
		return c, nil
	}
	base := stages["1"]
	if base == "" {
		base = emptyBlob
	}
	// Exit status is the number of conflicts; anything below 128 is fine.
	ok := make([]int, 127)
	for i := range ok {
		ok[i] = i + 1
	}
	merged, err := r.exec(ctx, false, Cmd{
		Args: []string{"merge-file", "-p", "--diff3", "--object-id",
			"-L", "ours", "-L", "base", "-L", "theirs", stages["2"], base, stages["3"]},
		OkExit: ok,
	})
	if err != nil {
		return nil, err
	}
	c.Segments = parseConflictMarkers(string(merged))
	return c, nil
}

// parseConflictMarkers splits diff3-style merge output into segments.
func parseConflictMarkers(text string) []Segment {
	var segs []Segment
	var common strings.Builder
	var cur *Segment
	part := "" // which side of the current conflict we're reading
	flush := func() {
		if common.Len() > 0 {
			segs = append(segs, Segment{Text: common.String()})
			common.Reset()
		}
	}
	for _, line := range strings.SplitAfter(text, "\n") {
		if line == "" {
			continue
		}
		marker := strings.TrimRight(line, "\r\n")
		switch {
		case cur == nil && marker == "<<<<<<< ours":
			flush()
			cur, part = &Segment{Conflict: true}, "ours"
		case cur != nil && marker == "||||||| base":
			part = "base"
		case cur != nil && marker == "=======":
			part = "theirs"
		case cur != nil && marker == ">>>>>>> theirs":
			segs = append(segs, *cur)
			cur = nil
		case cur == nil:
			common.WriteString(line)
		case part == "ours":
			cur.Ours += line
		case part == "base":
			cur.Base += line
		default:
			cur.Theirs += line
		}
	}
	flush()
	return segs
}

// SaveResolution writes the resolved content of a conflicted file into the
// working tree. Staging it (MarkResolvedCmd) is left to the caller so the
// git command shows up in the console.
func (r *Repo) SaveResolution(path, content string) error {
	full := filepath.Join(r.Root, filepath.FromSlash(path))
	if rel, err := filepath.Rel(r.Root, full); err != nil || strings.HasPrefix(rel, "..") {
		return fmt.Errorf("ruta fuera del repositorio: %s", path)
	}
	info, err := os.Stat(full)
	mode := os.FileMode(0o644)
	if err == nil {
		mode = info.Mode().Perm()
	}
	return os.WriteFile(full, []byte(content), mode)
}
