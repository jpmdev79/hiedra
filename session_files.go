package main

import (
	"bytes"

	"hiedra/internal/git"
)

// FileContent is a file as of some commit, for display.
type FileContent struct {
	Text      string `json:"text"`
	Binary    bool   `json:"binary"`
	Truncated bool   `json:"truncated"` // only the first maxFileView bytes are in Text
	Size      int    `json:"size"`
}

// maxFileView bounds the file contents sent to the UI.
const maxFileView = 2 << 20

// FileTree lists every file in rev (a branch, tag or commit).
func (s *Session) FileTree(rev string) ([]string, error) {
	return s.repo.Tree(s.ctx, rev)
}

// FileLog returns the commits reachable from rev that changed path, newest
// first, following renames.
func (s *Session) FileLog(rev, path string) ([]git.FileCommit, error) {
	return s.repo.FileLog(s.ctx, rev, path)
}

// FileAt returns the contents of path as of commit hash.
func (s *Session) FileAt(hash, path string) (*FileContent, error) {
	b, err := s.repo.Blob(s.ctx, hash, path)
	if err != nil {
		return nil, err
	}
	fc := &FileContent{Size: len(b)}
	if bytes.IndexByte(b[:min(len(b), 8000)], 0) >= 0 {
		fc.Binary = true
		return fc, nil
	}
	if len(b) > maxFileView {
		b = b[:maxFileView]
		if i := bytes.LastIndexByte(b, '\n'); i > 0 {
			b = b[:i+1] // don't end on half a line (or half a rune)
		}
		fc.Truncated = true
	}
	fc.Text = string(b)
	return fc, nil
}
