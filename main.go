package main

import (
	"context"
	"embed"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"runtime"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"

	"kraken/internal/git"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	foreground := flag.Bool("f", false, "stay attached to the terminal (show logs)")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: kraken [-f] [path-to-repo]")
		flag.PrintDefaults()
	}
	flag.Parse()
	// An explicit path must be a repository; without one, the current
	// directory is opened if it is one, otherwise the saved tabs or the
	// recent list are shown.
	initial, startupErr := "", ""
	if _, err := exec.LookPath("git"); err != nil {
		startupErr = "No se encuentra git. Instálalo (en Windows, Git for Windows: https://git-scm.com/download/win) y vuelve a abrir Kraken."
	} else if flag.NArg() > 0 {
		repo, err := git.Open(context.Background(), flag.Arg(0))
		if err != nil {
			// On Windows a GUI binary has no console to print to, so the
			// error is also shown in the window.
			fmt.Fprintln(os.Stderr, "kraken:", err)
			if runtime.GOOS != "windows" {
				os.Exit(1)
			}
			startupErr = err.Error()
		} else {
			initial = repo.Root
		}
	} else if repo, err := git.Open(context.Background(), "."); err == nil {
		initial = repo.Root
	}
	if !*foreground {
		var args []string
		if initial != "" {
			args = []string{initial}
		}
		detached, err := detach(args)
		if err != nil {
			fmt.Fprintln(os.Stderr, "kraken: cannot run in background, staying attached:", err)
		} else if detached {
			return
		}
	}
	app := NewApp(initial, startupErr)

	err := wails.Run(&options.App{
		Title:            "Kraken",
		Width:            1400,
		Height:           900,
		MinWidth:         800,
		MinHeight:        500,
		AssetServer:      &assetserver.Options{Assets: assets},
		BackgroundColour: &options.RGBA{R: 30, G: 33, B: 41, A: 255},
		OnStartup:        app.startup,
		OnShutdown:       app.shutdown,
		Bind:             []interface{}{app},
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "kraken:", err)
		os.Exit(1)
	}
}
