package unparam

import (
	"go/ast"
	"path/filepath"
	"strings"

	"golang.org/x/tools/go/analysis"
	"mvdan.cc/unparam/check"
)

var (
	flagTests    bool
	flagExported bool
	flagDebug    bool
)

var Analyzer = &analysis.Analyzer{
	Name: "unparam",
	Doc:  "reports unused function parameters",
	Run:  run,
}

func init() {
	Analyzer.Flags.BoolVar(
		&flagTests, "tests", flagTests, "load tests too",
	)
	Analyzer.Flags.BoolVar(
		&flagExported, "exported", flagExported,
		"inspect exported functions",
	)
	Analyzer.Flags.BoolVar(
		&flagDebug, "debug", flagDebug, "debug prints",
	)
}

func run(pass *analysis.Pass) (any, error) {
	// Get the package path to analyze
	pkgPath := pass.Pkg.Path()
	if pkgPath == "" {
		// For testdata packages, use the directory name
		for _, f := range pass.Files {
			pos := pass.Fset.Position(f.Pos())
			pkgPath = filepath.Dir(pos.Filename)
			break
		}
	}

	// Use the unparam checker directly
	lines, err := check.UnusedParams(
		flagTests, flagExported, flagDebug, pkgPath,
	)
	if err != nil {
		return nil, err
	}

	// Parse the output and report issues
	for _, line := range lines {
		// Parse the line format: "filename:line:col: message"
		parts := strings.SplitN(line, ": ", 2)
		if len(parts) != 2 {
			continue
		}

		posStr := parts[0]
		message := parts[1]

		// Parse position
		posParts := strings.Split(posStr, ":")
		if len(posParts) < 3 {
			continue
		}

		filename := posParts[0]

		// Check if this file is in our current analysis
		var targetFile *ast.File
		for _, f := range pass.Files {
			fpos := pass.Fset.Position(f.Pos())
			if strings.HasSuffix(fpos.Filename, filename) ||
				strings.HasSuffix(filename, filepath.Base(fpos.Filename)) {
				targetFile = f
				break
			}
		}

		if targetFile == nil {
			continue
		}

		// Report at the beginning of the file for now
		// In a more sophisticated implementation, we would parse
		// the line/column numbers and find the exact position
		pass.Reportf(targetFile.Pos(), "%s", message)
	}

	return nil, nil
}
