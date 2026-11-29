package graph

import (
	"context"
	"os"
	"reflect"
	"testing"

	"hiedra/internal/git"
)

func c(hash string, parents ...string) git.Commit {
	return git.Commit{Hash: hash, Parents: parents}
}

func cols(rows []Row) []int {
	out := make([]int, len(rows))
	for i, r := range rows {
		out[i] = r.Col
	}
	return out
}

func TestLinear(t *testing.T) {
	rows := Layout([]git.Commit{c("c", "b"), c("b", "a"), c("a")})
	if got := cols(rows); !reflect.DeepEqual(got, []int{0, 0, 0}) {
		t.Fatalf("cols = %v", got)
	}
	if len(rows[0].Up) != 0 {
		t.Errorf("tip should have no incoming edge, got %v", rows[0].Up)
	}
	if len(rows[2].Down) != 0 {
		t.Errorf("root should have no outgoing edge, got %v", rows[2].Down)
	}
	for _, r := range rows {
		if r.Color != rows[0].Color {
			t.Errorf("linear history should keep one colour")
		}
	}
}

// m merges feature (f) into main:
//
//	m      (main)
//	|\
//	| f
//	b |
//	|/
//	a
func TestMerge(t *testing.T) {
	rows := Layout([]git.Commit{c("m", "b", "f"), c("f", "a"), c("b", "a"), c("a")})
	if got := cols(rows); !reflect.DeepEqual(got, []int{0, 1, 0, 0}) {
		t.Fatalf("cols = %v", got)
	}
	m := rows[0]
	if !reflect.DeepEqual(m.Down, []Segment{{0, 0, m.Color}, {0, 1, rows[1].Color}}) {
		t.Errorf("merge down = %v", m.Down)
	}
	if rows[1].Color == m.Color {
		t.Errorf("merged branch should get its own colour")
	}
	// Both lanes converge on a.
	a := rows[3]
	if len(a.Up) != 2 || a.Up[0].To != 0 || a.Up[1].From != 1 || a.Up[1].To != 0 {
		t.Errorf("a up = %v", a.Up)
	}
	if a.Width != 2 {
		t.Errorf("a width = %d, want 2", a.Width)
	}
}

// Two branch tips sharing a parent, nobody merged.
func TestTwoTips(t *testing.T) {
	rows := Layout([]git.Commit{c("x", "a"), c("y", "a"), c("a")})
	if got := cols(rows); !reflect.DeepEqual(got, []int{0, 1, 0}) {
		t.Fatalf("cols = %v", got)
	}
	if len(rows[1].Up) != 1 || rows[1].Up[0] != (Segment{0, 0, rows[0].Color}) {
		t.Errorf("x's lane should pass through y's row, got %v", rows[1].Up)
	}
}

// Rows must join seamlessly: what leaves row i at the bottom enters row i+1.
func TestRowsConnect(t *testing.T) {
	history := []git.Commit{
		c("m2", "m1", "g"),
		c("g", "f2"),
		c("m1", "b", "f2"),
		c("f2", "f1"),
		c("b", "a"),
		c("f1", "a"),
		c("a"),
	}
	rows := Layout(history)
	for i := 0; i+1 < len(rows); i++ {
		bottom := map[int]int{}
		for _, s := range rows[i].Down {
			bottom[s.To]++
		}
		top := map[int]int{}
		for _, s := range rows[i+1].Up {
			top[s.From]++
		}
		if !reflect.DeepEqual(keys(bottom), keys(top)) {
			t.Errorf("row %d bottom %v != row %d top %v", i, bottom, i+1, top)
		}
	}
}

func keys(m map[int]int) map[int]bool {
	out := map[int]bool{}
	for k := range m {
		out[k] = true
	}
	return out
}

func TestUnknownParentIgnored(t *testing.T) {
	rows := Layout([]git.Commit{c("b", "a"), c("a", "missing")})
	if len(rows[1].Down) != 0 {
		t.Errorf("edge to commit outside history: %v", rows[1].Down)
	}
}

// TestRealRepo checks the row-joining invariant on an actual history:
//
//	HIEDRA_TEST_REPO=~/projects/foo go test ./internal/graph -run RealRepo -v
func TestRealRepo(t *testing.T) {
	dir := os.Getenv("HIEDRA_TEST_REPO")
	if dir == "" {
		t.Skip("HIEDRA_TEST_REPO not set")
	}
	ctx := context.Background()
	repo, err := git.Open(ctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	commits, err := repo.Log(ctx, false)
	if err != nil {
		t.Fatal(err)
	}
	rows := Layout(commits)
	maxWidth := 0
	for i := range rows {
		maxWidth = max(maxWidth, rows[i].Width)
		if i+1 == len(rows) {
			break
		}
		bottom, top := map[int]int{}, map[int]int{}
		for _, s := range rows[i].Down {
			bottom[s.To]++
		}
		for _, s := range rows[i+1].Up {
			top[s.From]++
		}
		if !reflect.DeepEqual(keys(bottom), keys(top)) {
			t.Fatalf("row %d (%s): bottom %v != top %v", i, commits[i].Hash[:7], bottom, top)
		}
	}
	t.Logf("%d commits, max width %d lanes", len(rows), maxWidth)
}
