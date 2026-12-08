package main

import (
	"fmt"
	"strings"
)

// headCommit is the commit that HEAD of the Git checkout dir names, read with Git's replacement
// objects disabled, so that a ref cannot stand another commit in for it.
func headCommit(dir string) (string, error) {
	out, err := source{dir: dir}.git("rev-parse", "HEAD")
	if err != nil {
		return "", fmt.Errorf("git rev-parse HEAD in %s: %w", dir, err)
	}
	return strings.TrimSpace(string(out)), nil
}
