// Package graph lays out a commit history as lanes for drawing.
//
// Each commit occupies one row. Lanes are fixed columns that carry an edge
// downwards towards the parent commit they are waiting for. A row is drawn in
// two halves around its node: Up segments connect the row's top edge to the
// node's centre line and Down segments connect the centre line to the bottom
// edge. Because a segment ending at column j on a row's bottom edge always
// continues from column j on the next row's top edge, each row can be drawn
// independently, which keeps virtualised rendering trivial.
package graph

import "kraken/internal/git"

// Segment is a line within one half of a row, between two lane columns.
type Segment struct {
	From  int `json:"from"`
	To    int `json:"to"`
	Color int `json:"color"`
}

// Row is the drawing information for one commit.
type Row struct {
	Col   int       `json:"col"`   // lane of the commit's node
	Color int       `json:"color"` // colour index of the node
	Up    []Segment `json:"up"`    // top edge -> centre line
	Down  []Segment `json:"down"`  // centre line -> bottom edge
	Width int       `json:"width"` // number of lanes touched by this row
}

type lane struct {
	hash  string // parent hash this lane is heading to; "" when free
	color int
}

// Layout computes rows for commits, which must be in topological order
// (children before parents), as produced by `git log --topo-order`.
func Layout(commits []git.Commit) []Row {
	known := make(map[string]bool, len(commits))
	for _, c := range commits {
		known[c.Hash] = true
	}

	var lanes []lane
	nextColor := 0
	newColor := func() int { nextColor++; return nextColor - 1 }

	// alloc puts hash in the first free lane, or a new one at the right.
	alloc := func(hash string, color int) int {
		for i := range lanes {
			if lanes[i].hash == "" {
				lanes[i] = lane{hash, color}
				return i
			}
		}
		lanes = append(lanes, lane{hash, color})
		return len(lanes) - 1
	}

	rows := make([]Row, len(commits))
	for i, c := range commits {
		row := &rows[i]

		// Find the lane this commit arrives on: the leftmost one waiting for it.
		col := -1
		for j, l := range lanes {
			if l.hash == c.Hash {
				col = j
				break
			}
		}

		// Upper half: every lane coming from above either converges into
		// this node or passes straight through.
		for j, l := range lanes {
			switch {
			case l.hash == c.Hash:
				row.Up = append(row.Up, Segment{j, col, l.color})
				if j != col {
					lanes[j].hash = "" // merged into col
				}
			case l.hash != "":
				row.Up = append(row.Up, Segment{j, j, l.color})
			}
		}

		// A branch tip nobody was waiting for starts a fresh lane.
		if col == -1 {
			col = alloc(c.Hash, newColor())
		}
		row.Col = col
		row.Color = lanes[col].color

		// Lanes that existed before this commit's parents are placed keep
		// running straight down.
		passing := make([]bool, len(lanes))
		for j, l := range lanes {
			passing[j] = l.hash != "" && j != col
		}

		// First parent continues the commit's own lane and colour.
		lanes[col].hash = ""
		parents := knownParents(c.Parents, known)
		if len(parents) > 0 {
			lanes[col].hash = parents[0]
			row.Down = append(row.Down, Segment{col, col, lanes[col].color})
		}

		// Further parents (merges) join an existing lane heading to the same
		// commit, or open a new one.
		for k, p := range parents {
			if k == 0 {
				continue
			}
			target := -1
			for j, l := range lanes {
				if l.hash == p {
					target = j
					break
				}
			}
			if target == -1 {
				target = alloc(p, newColor())
			}
			row.Down = append(row.Down, Segment{col, target, lanes[target].color})
		}

		for j := range lanes {
			if j < len(passing) && passing[j] {
				row.Down = append(row.Down, Segment{j, j, lanes[j].color})
			}
		}

		// Release trailing free lanes so the graph doesn't grow wider forever.
		for len(lanes) > 0 && lanes[len(lanes)-1].hash == "" {
			lanes = lanes[:len(lanes)-1]
		}

		row.Width = col + 1
		for _, s := range append(row.Up, row.Down...) {
			row.Width = max(row.Width, s.From+1, s.To+1)
		}
	}
	return rows
}

// knownParents drops parents outside the loaded history (e.g. shallow clones),
// which would otherwise leave lanes dangling to the bottom of the graph.
func knownParents(parents []string, known map[string]bool) []string {
	out := make([]string, 0, len(parents))
	for _, p := range parents {
		if known[p] {
			out = append(out, p)
		}
	}
	return out
}
