package app

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"readme-finder-go/internal/config"
	"readme-finder-go/internal/crawler"
	"readme-finder-go/internal/domain"
	"readme-finder-go/internal/parser"
	"readme-finder-go/internal/ui"
)

func Run(args []string, stdin io.Reader, stdout io.Writer, stderr io.Writer) int {
	fs := flag.NewFlagSet("readme-finder", flag.ContinueOnError)
	fs.SetOutput(stderr)

	setup := fs.Bool("setup", false, "print bash/zsh shell setup")
	setupPwsh := fs.Bool("setup-pwsh", false, "print PowerShell setup")
	printOnly := fs.Bool("print", false, "print cd command only")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}

	if *setup {
		writeSetup(stdout)
		return 0
	}

	if *setupPwsh {
		writePwshSetup(stdout)
		return 0
	}

	cfg := config.Default()
	items, err := loadItems(cfg)
	if err != nil {
		fmt.Fprintf(stderr, "Fatal error: %v\n", err)
		return 1
	}

	if len(items) == 0 {
		if !*printOnly {
			fmt.Fprintln(stderr, "No Overview sections found.")
		}
		return 0
	}

	selectedDir, cancelled, err := ui.RunSearch(cfg, items, stdin, stderr)
	if err != nil {
		fmt.Fprintf(stderr, "Fatal error: %v\n", err)
		return 1
	}
	if cancelled || selectedDir == "" {
		return 0
	}

	if *printOnly {
		fmt.Fprintf(stdout, "cd %q", selectedDir)
		return 0
	}

	fmt.Fprintf(stdout, "cd %q\n", selectedDir)
	return 0
}

func writeSetup(stdout io.Writer) {
	fmt.Fprint(stdout, `
rfd() {
  local output=$(readme-finder --print </dev/tty)
  if [[ -n "$output" ]]; then
    eval "$output"
  fi
}
`)
}

func writePwshSetup(stdout io.Writer) {
	fmt.Fprint(stdout, `function rfd {
    $output = readme-finder --print
    if ($output) {
        Invoke-Expression $output
    }
}
`)
}

func loadItems(cfg config.App) ([]domain.SearchItem, error) {
	root, err := os.Getwd()
	if err != nil {
		return nil, err
	}

	paths, err := crawler.FindReadmeFiles(root, cfg)
	if err != nil {
		return nil, err
	}

	items := make([]domain.SearchItem, 0)
	for _, path := range paths {
		parsed, err := parser.ParseReadme(path, root, cfg)
		if err != nil {
			return nil, err
		}
		items = append(items, parsed...)
	}
	return items, nil
}
