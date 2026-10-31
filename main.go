package main

import (
	"context"
	"embed"
	"flag"
	"fmt"
	"os"
	"path/filepath"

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
	path := "."
	if flag.NArg() > 0 {
		path = flag.Arg(0)
	}

	// Validate before detaching so a bad path is reported in the terminal.
	repo, err := git.Open(context.Background(), path)
	if err != nil {
		fmt.Fprintln(os.Stderr, "kraken:", err)
		os.Exit(1)
	}
	if !*foreground {
		detached, err := detach([]string{repo.Root})
		if err != nil {
			fmt.Fprintln(os.Stderr, "kraken: cannot run in background, staying attached:", err)
		} else if detached {
			return
		}
	}
	app := NewApp(repo)

	err = wails.Run(&options.App{
		Title:            "Kraken — " + filepath.Base(repo.Root),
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
