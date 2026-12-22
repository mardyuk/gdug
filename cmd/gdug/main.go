package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"gdug/internal/fsys"
	"gdug/internal/ui"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	path, err := os.Getwd()
	if err != nil {
		return err
	}
	chain := fsys.NewSharedExtents(fsys.NewDiskBlocks(fsys.FileLength{}))
	root, err := fsys.Scan(path, fsys.NewHardlinkOnce(chain))
	if err != nil {
		return err
	}
	_, err = tea.NewProgram(ui.New(root), tea.WithAltScreen()).Run()
	return err
}
