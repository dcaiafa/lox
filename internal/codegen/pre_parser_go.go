package codegen

import (
	goparser "go/parser"
	gotoken "go/token"
	"os"
	"path/filepath"
	"strings"
)

func (c *context) PreParseGo() bool {
	dirEntries, err := os.ReadDir(c.Dir)
	if err != nil {
		c.Errs.GeneralError(err)
		return false
	}

	// Find any non-generated, non-test Go source to determine the package name.
	// Test files are ignored because they may belong to an external test
	// package (e.g. "foo_test").
	var oneSourceName string
	for _, dirEntry := range dirEntries {
		if !dirEntry.IsDir() &&
			filepath.Ext(dirEntry.Name()) == ".go" &&
			!strings.HasSuffix(dirEntry.Name(), "_test.go") &&
			dirEntry.Name() != lexerGenGo &&
			dirEntry.Name() != parserGenGo {
			oneSourceName = filepath.Join(c.Dir, dirEntry.Name())
		}
	}
	if oneSourceName == "" {
		c.Errs.GeneralErrorf("package contains no Go sources")
		return false
	}

	oneSource, err := goparser.ParseFile(
		gotoken.NewFileSet(), oneSourceName, nil, 0)
	if err != nil {
		c.Errs.GeneralError(err)
		return false
	}

	c.GoPackageName = oneSource.Name.Name
	return true
}
