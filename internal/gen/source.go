package main

import (
	"fmt"
	"os"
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

// gitEnv is the environment the generator runs Git in: the process's own without any of Git's
// variables, GIT_DIR and GIT_WORK_TREE included, which would name another repository than the one
// given, and without Git's system and global configuration, so Git reads the checkout's own
// configuration and any files it includes.
func gitEnv() []string {
	env := make([]string, 0, len(os.Environ())+3)
	for _, v := range os.Environ() {
		if !strings.HasPrefix(v, "GIT_") {
			env = append(env, v)
		}
	}
	return append(env, "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null", "GIT_ATTR_NOSYSTEM=1")
}
