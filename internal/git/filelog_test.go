package git

import (
	"context"
	"slices"
	"strings"
	"testing"
)

func TestFileHistory(t *testing.T) {
	ctx := context.Background()
	r, write, git := newTestRepo(t)
	write("docs/a.txt", "one\ntwo\nthree\nfour\nfive\n")
	write("b.txt", "b\n")
	git("add", ".")
	git("commit", "-q", "-m", "add a")
	write("b.txt", "b2\n")
	git("commit", "-qam", "touch b only")
	write("docs/a.txt", "one\ntwo\nthree\nfour\nFIVE\n")
	git("commit", "-qam", "edit a", "-m", "with a body")
	write("src/.keep", "")
	git("mv", "docs/a.txt", "src/c.txt")
	git("commit", "-qm", "move a")

	tree, err := r.Tree(ctx, "main")
	must(t, err)
	if !slices.Equal(tree, []string{"b.txt", "src/c.txt"}) {
		t.Errorf("tree = %q", tree)
	}

	log, err := r.FileLog(ctx, "main", "src/c.txt")
	must(t, err)
	var got []string
	for _, c := range log {
		got = append(got, c.Subject+"|"+c.Status+"|"+c.OldPath+">"+c.Path)
	}
	want := []string{
		"move a|R|docs/a.txt>src/c.txt",
		"edit a|M|>docs/a.txt",
		"add a|A|>docs/a.txt",
	}
	if !slices.Equal(got, want) {
		t.Errorf("file log =\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if log[1].Body != "with a body" {
		t.Errorf("body = %q", log[1].Body)
	}

	// The per-commit diff and contents use the path the file had then.
	diff, err := r.Diff(ctx, log[1].Hash, log[1].Path, log[1].OldPath)
	must(t, err)
	if !strings.Contains(diff, "-five") || !strings.Contains(diff, "+FIVE") {
		t.Errorf("diff = %q", diff)
	}
	blob, err := r.Blob(ctx, log[2].Hash, log[2].Path)
	must(t, err)
	if !strings.HasSuffix(string(blob), "five\n") {
		t.Errorf("blob = %q", blob)
	}
}
