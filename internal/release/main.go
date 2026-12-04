// Command release publishes a new Hiedra version on GitLab, so that the
// app's update check (internal/update) finds it:
//
//	GITLAB_TOKEN=glpat-… go run ./internal/release 2.1.0
//
// It bumps the version in wails.json, commits and tags "Release vX.Y.Z",
// builds Linux and Windows (macOS needs a Mac: pass its zip with -mac),
// writes SHA256SUMS, shows a summary and, once confirmed, uploads the files
// to the project's generic package registry, pushes main and the tag and
// creates the release with the files linked. If it stops before
// publishing, the commit and tag are undone.
//
// The token needs the "api" scope. Run it from the repository root.
package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"hiedra/internal/update"
)

func main() {
	notesFile := flag.String("notes", "", "release notes (Markdown); default: commit subjects since the last tag")
	macZip := flag.String("mac", "", "hiedra-macos-universal.zip built on a Mac, to include")
	dryRun := flag.Bool("dry-run", false, "build and show the summary, then undo; publish nothing")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: GITLAB_TOKEN=… go run ./internal/release [-notes file] [-mac zip] [-dry-run] X.Y.Z")
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NArg() != 1 {
		flag.Usage()
		os.Exit(2)
	}
	if err := run(strings.TrimPrefix(flag.Arg(0), "v"), *notesFile, *macZip, *dryRun); err != nil {
		fmt.Fprintln(os.Stderr, "\nrelease:", err)
		os.Exit(1)
	}
}

var versionRe = regexp.MustCompile(`"productVersion":\s*"([^"]*)"`)

func run(version, notesFile, macZip string, dryRun bool) error {
	tag := "v" + version
	token := os.Getenv("GITLAB_TOKEN")
	if token == "" && !dryRun {
		return errors.New("falta GITLAB_TOKEN (token personal de GitLab con permiso «api»)")
	}

	// --- checks -----------------------------------------------------------
	cfg, err := os.ReadFile("wails.json")
	if err != nil {
		return fmt.Errorf("ejecútalo desde la raíz del repositorio: %w", err)
	}
	m := versionRe.FindSubmatch(cfg)
	if m == nil {
		return errors.New("wails.json no tiene productVersion")
	}
	current := string(m[1])
	if !update.Newer(version, current) {
		return fmt.Errorf("%s no es mayor que la versión actual (%s)", version, current)
	}
	if b := out("git", "branch", "--show-current"); b != "main" {
		return fmt.Errorf("hay que estar en main (estás en %q)", b)
	}
	if s := out("git", "status", "--porcelain"); s != "" {
		return fmt.Errorf("hay cambios sin commitear:\n%s", s)
	}
	if err := sh("git", "fetch", "-q", "origin", "main", "--tags"); err != nil {
		return err
	}
	if n := out("git", "rev-list", "--count", "HEAD..origin/main"); n != "0" {
		return fmt.Errorf("main va %s commits por detrás de origin/main: haz pull primero", n)
	}
	if out("git", "tag", "-l", tag) != "" {
		return fmt.Errorf("el tag %s ya existe", tag)
	}
	if macZip != "" {
		if _, err := os.Stat(macZip); err != nil {
			return err
		}
	}

	notes, err := releaseNotes(notesFile)
	if err != nil {
		return err
	}

	// --- prepare: version commit, tag, builds -------------------------------
	fmt.Printf("Preparando Hiedra %s (ahora %s)…\n", version, current)
	cfg = versionRe.ReplaceAll(cfg, []byte(`"productVersion": "`+version+`"`))
	if err := os.WriteFile("wails.json", cfg, 0o644); err != nil {
		return err
	}
	prepared := false
	undo := func() {
		fmt.Println("Deshaciendo el commit y el tag de la versión…")
		if prepared {
			sh("git", "tag", "-d", tag)
			sh("git", "reset", "-q", "--keep", "HEAD~1")
		} else {
			sh("git", "checkout", "--", "wails.json")
		}
	}
	if err := sh("git", "commit", "-q", "-m", "Release "+tag, "--", "wails.json"); err != nil {
		undo()
		return err
	}
	if err := sh("git", "tag", "-a", tag, "-m", "Hiedra "+version); err != nil {
		sh("git", "reset", "-q", "--keep", "HEAD~1")
		return err
	}
	prepared = true

	dir := filepath.Join("dist", tag)
	files, err := build(dir, macZip)
	if err != nil {
		undo()
		return err
	}

	// --- summary and confirmation -------------------------------------------
	fmt.Printf("\n── Hiedra %s ──────────────────────────────\n", version)
	for _, f := range files {
		info, _ := os.Stat(filepath.Join(dir, f))
		fmt.Printf("  %-28s %6.1f MB\n", f, float64(info.Size())/(1<<20))
	}
	if macZip == "" {
		fmt.Println("  (sin macOS: los Mac verán el aviso con enlace a la página)")
	}
	fmt.Printf("\nNotas:\n%s\n\n", indent(notes))
	fmt.Println("Se va a:")
	fmt.Printf("  1. subir %d ficheros al registro de paquetes (hiedra/%s)\n", len(files), version)
	fmt.Printf("  2. git push origin main %s\n", tag)
	fmt.Printf("  3. crear la release %s en GitLab\n", tag)
	if dryRun {
		fmt.Printf("\n-dry-run: no se publica nada. Los ficheros quedan en %s.\n", dir)
		undo()
		return nil
	}
	fmt.Print("\n¿Publicar? [s/N] ")
	answer, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	if a := strings.ToLower(strings.TrimSpace(answer)); a != "s" && a != "si" && a != "sí" && a != "y" {
		undo()
		return errors.New("cancelado")
	}

	// --- publish ------------------------------------------------------------
	pkg := fmt.Sprintf("%s/packages/generic/hiedra/%s", update.API, version)
	type link struct {
		Name      string `json:"name"`
		URL       string `json:"url"`
		DirectURL string `json:"direct_asset_path"`
		Type      string `json:"link_type"`
	}
	var links []link
	for _, f := range files {
		fmt.Println("Subiendo", f, "…")
		b, err := os.ReadFile(filepath.Join(dir, f))
		if err != nil {
			return err
		}
		if _, err := api(token, http.MethodPut, pkg+"/"+f, b); err != nil {
			undo()
			return fmt.Errorf("subiendo %s (no se ha publicado nada aún): %w", f, err)
		}
		links = append(links, link{Name: f, URL: pkg + "/" + f, DirectURL: "/" + f, Type: "package"})
	}
	if err := sh("git", "push", "-q", "origin", "main", tag); err != nil {
		return fmt.Errorf("los ficheros están subidos pero el push falló; repite `git push origin main %s` y crea la release a mano: %w", tag, err)
	}
	body, _ := json.Marshal(map[string]any{
		"name":        "Hiedra " + version,
		"tag_name":    tag,
		"description": notes,
		"assets":      map[string]any{"links": links},
	})
	resp, err := api(token, http.MethodPost, update.API+"/releases", body)
	if err != nil {
		return fmt.Errorf("tag publicado, pero no se pudo crear la release: %w", err)
	}
	var rel struct {
		Links struct {
			Self string `json:"self"`
		} `json:"_links"`
	}
	json.Unmarshal(resp, &rel)
	fmt.Printf("\nPublicada: %s\n", rel.Links.Self)
	return nil
}

// build compiles the release binaries into dir and returns the file names
// (SHA256SUMS last). Both builds run from the tagged commit with a clean
// tree, so About shows the release commit without "cambios locales".
func build(dir, macZip string) ([]string, error) {
	os.RemoveAll(dir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	steps := []struct {
		args []string
		out  string // in build/bin
		name string
	}{
		{[]string{"build", "-clean", "-tags", "webkit2_41", "-platform", "linux/amd64", "-trimpath", "-ldflags", "-s -w"}, "hiedra", update.AssetName("linux", "amd64")},
		{[]string{"build", "-platform", "windows/amd64", "-trimpath", "-ldflags", "-s -w", "-o", "hiedra.exe"}, "hiedra.exe", update.AssetName("windows", "amd64")},
	}
	var names []string
	for _, s := range steps {
		fmt.Println("Compilando", s.name, "…")
		cmd := exec.Command("wails", s.args...)
		var log bytes.Buffer
		cmd.Stdout, cmd.Stderr = &log, &log
		if err := cmd.Run(); err != nil {
			return nil, fmt.Errorf("wails %s: %w\n%s", strings.Join(s.args, " "), err, log.String())
		}
		if err := copyFile(filepath.Join("build", "bin", s.out), filepath.Join(dir, s.name)); err != nil {
			return nil, err
		}
		names = append(names, s.name)
	}
	if macZip != "" {
		name := update.AssetName("darwin", "")
		if err := copyFile(macZip, filepath.Join(dir, name)); err != nil {
			return nil, err
		}
		names = append(names, name)
	}
	// Same format as `sha256sum`, so it can be checked by hand too.
	var sums strings.Builder
	for _, n := range names {
		b, err := os.ReadFile(filepath.Join(dir, n))
		if err != nil {
			return nil, err
		}
		h := sha256.Sum256(b)
		fmt.Fprintf(&sums, "%s  %s\n", hex.EncodeToString(h[:]), n)
	}
	if err := os.WriteFile(filepath.Join(dir, update.SumsName), []byte(sums.String()), 0o644); err != nil {
		return nil, err
	}
	return append(names, update.SumsName), nil
}

// releaseNotes reads the given file or lists the commits since the last
// tag (skipping earlier release commits).
func releaseNotes(file string) (string, error) {
	if file != "" {
		b, err := os.ReadFile(file)
		return strings.TrimSpace(string(b)), err
	}
	rng := "HEAD"
	if last := out("git", "describe", "--tags", "--abbrev=0"); last != "" {
		rng = last + "..HEAD"
	}
	var lines []string
	for _, s := range strings.Split(out("git", "log", "--no-merges", "--format=%s", rng), "\n") {
		if s != "" && !strings.HasPrefix(s, "Release v") {
			lines = append(lines, "- "+s)
		}
	}
	if len(lines) == 0 {
		return "", errors.New("no hay commits nuevos desde la última versión")
	}
	return strings.Join(lines, "\n"), nil
}

func api(token, method, url string, body []byte) ([]byte, error) {
	req, err := http.NewRequest(method, url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("PRIVATE-TOKEN", token)
	if method == http.MethodPost {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	if resp.StatusCode/100 != 2 {
		return nil, fmt.Errorf("%s %s: %s %s", method, url, resp.Status, bytes.TrimSpace(b))
	}
	return b, nil
}

func copyFile(src, dst string) error {
	b, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, b, 0o755)
}

func sh(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s %s: %w", name, strings.Join(args, " "), err)
	}
	return nil
}

// out runs a query and returns its trimmed stdout ("" on error).
func out(name string, args ...string) string {
	b, _ := exec.Command(name, args...).Output()
	return strings.TrimSpace(string(b))
}

func indent(s string) string {
	return "  " + strings.ReplaceAll(s, "\n", "\n  ")
}
