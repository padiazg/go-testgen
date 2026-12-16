package analyzer

import (
	"errors"
	"fmt"
	"go/token"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/tools/go/packages"
)

// tooNewVersionHint augments go/types errors raised when the target package
// requires a newer Go version than the one this binary was built with.
// go/types hard-fails in that case, so the only fix is rebuilding go-testgen.
// shortcut: matches on message substring, upgrade if go/types changes the wording
func tooNewVersionHint(err error) error {
	if !strings.Contains(err.Error(), "requires newer Go version") {
		return err
	}
	return fmt.Errorf("%w\nhint: this go-testgen binary was built with an older Go toolchain than the target package requires; rebuild it with a newer Go: go install github.com/padiazg/go-testgen@latest", err)
}

func getPackages(pkgPattern string) ([]*packages.Package, error) {
	cfg := &packages.Config{
		Mode: packages.NeedSyntax |
			packages.NeedTypes |
			packages.NeedTypesInfo |
			packages.NeedImports |
			packages.NeedDeps |
			packages.NeedFiles |
			packages.NeedName,
		Fset: token.NewFileSet(),
	}

	pkgs, err := packages.Load(cfg, pkgPattern)
	if err != nil {
		return nil, fmt.Errorf("load package: %w", err)
	}

	if len(pkgs) == 0 {
		return nil, fmt.Errorf("no package found for: %s", pkgPattern)
	}

	return pkgs, nil
}

func checkListError(pkgs []*packages.Package) bool {
	var pkgErr packages.Error
	for _, pkg := range pkgs {
		for _, err := range pkg.Errors {
			if errors.As(err, &pkgErr) && err.Kind == packages.ListError {
				return true
			}
		}
	}

	return false
}

// isGoModPresent checks whether a go.mod file exists in the given directory.
func isGoModPresent(dir string) bool {
	_, err := os.Stat(filepath.Join(dir, "go.mod"))
	return err == nil
}
