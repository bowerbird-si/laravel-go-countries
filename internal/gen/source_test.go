package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// gitIn runs Git in dir and returns what it printed; the test fails when Git does.
func gitIn(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@example.invalid", "-c", "commit.gpgsign=false", "-C", dir}, args...)...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v: %s", strings.Join(args, " "), err, out)
	}
	return strings.TrimSpace(string(out))
}

// newRepo is an empty Git repository in a fresh directory, with a resources directory.
func newRepo(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	dir := t.TempDir()
	gitIn(t, dir, "init", "-q")
	if err := os.Mkdir(filepath.Join(dir, "resources"), 0o755); err != nil {
		t.Fatal(err)
	}
	return dir
}

// writeFile puts content in resources/name of the repository dir.
func writeFile(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, "resources", name), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// pinnedRepo is a Git repository of two commits. The first holds resources/file with "pinned"; the
// second holds it with "replaced" and adds resources/added. A replacement ref then stands the
// second commit in for the first, which plain Git follows, and the working tree is back at the
// first commit with the file changed in it and another one untracked.
func pinnedRepo(t *testing.T) (dir, pinned, other string) {
	t.Helper()
	dir = newRepo(t)
	writeFile(t, dir, "file", "pinned\n")
	gitIn(t, dir, "add", "-A")
	gitIn(t, dir, "commit", "-q", "-m", "pinned")
	pinned = gitIn(t, dir, "rev-parse", "HEAD")
	writeFile(t, dir, "file", "replaced\n")
	writeFile(t, dir, "added", "added\n")
	gitIn(t, dir, "add", "-A")
	gitIn(t, dir, "commit", "-q", "-m", "replaced")
	other = gitIn(t, dir, "rev-parse", "HEAD")
	gitIn(t, dir, "replace", "-f", pinned, other)
	gitIn(t, dir, "checkout", "-q", "--detach", pinned)
	writeFile(t, dir, "file", "working tree\n")
	writeFile(t, dir, "untracked", "untracked\n")
	return dir, pinned, other
}

// plainGitShow is what Git reads for a path when replacement objects are enabled.
func plainGitShow(t *testing.T, dir, commit, path string) string {
	t.Helper()
	out, err := exec.Command("git", "-C", dir, "show", commit+":"+path).Output()
	if err != nil {
		t.Fatalf("git show %s:%s: %v", commit, path, err)
	}
	return string(out)
}

// The generator reads the verified commit's objects and nothing else: not a working-tree change,
// not an untracked file, and not the object a replacement ref stands in for the commit.
func TestSourceReadsTheVerifiedObjects(t *testing.T) {
	dir, pinned, other := pinnedRepo(t)
	file := filepath.Join(dir, "resources", "file")
	if plain := plainGitShow(t, dir, pinned, "resources/file"); plain != "replaced\n" {
		t.Fatalf("the replacement is not in effect: plain Git reads %q, want the other commit's file", plain)
	}
	s := source{dir: dir, commit: pinned}
	if got, err := s.readFile(file); err != nil || string(got) != "pinned\n" {
		t.Errorf("readFile of the verified commit gave %q, %v; want the commit's own object", got, err)
	}
	if names, err := s.list(filepath.Join(dir, "resources")); err != nil || strings.Join(names, ",") != "file" {
		t.Errorf("list of the verified commit gave %q, %v; want the file alone", names, err)
	}
	// The same source reads another commit's objects when it is given that commit, so the check
	// above is on the commit, not on a path Git cannot resolve.
	if got, err := (source{dir: dir, commit: other}).readFile(file); err != nil || string(got) != "replaced\n" {
		t.Errorf("readFile of the other commit gave %q, %v; want its own object", got, err)
	}
}

// Git's variables in the environment name no other repository: with GIT_DIR and GIT_WORK_TREE
// pointing at a second checkout, the generator still reads the directory it was given, and Git's
// configuration from outside the checkout takes no part.
func TestSourceIgnoresTheGitEnvironment(t *testing.T) {
	dir, pinned, _ := pinnedRepo(t)
	second := newRepo(t)
	writeFile(t, second, "file", "second\n")
	gitIn(t, second, "add", "-A")
	gitIn(t, second, "commit", "-q", "-m", "second")
	t.Setenv("GIT_DIR", filepath.Join(second, ".git"))
	t.Setenv("GIT_WORK_TREE", second)
	t.Setenv("GIT_INDEX_FILE", filepath.Join(second, "other-index"))
	t.Setenv("GIT_CONFIG_COUNT", "1")
	t.Setenv("GIT_CONFIG_KEY_0", "core.bare")
	t.Setenv("GIT_CONFIG_VALUE_0", "true")
	if commit, err := headCommit(dir); err != nil || commit != pinned {
		t.Errorf("headCommit with GIT_DIR set elsewhere gave %q, %v; want %s", commit, err, pinned)
	}
	s := source{dir: dir, commit: pinned}
	if got, err := s.readFile(filepath.Join(dir, "resources", "file")); err != nil || string(got) != "pinned\n" {
		t.Errorf("readFile with GIT_DIR set elsewhere gave %q, %v; want the given checkout's object", got, err)
	}
	// The environment the test set is the one Git would have followed.
	if out, err := exec.Command("git", "-C", dir, "rev-parse", "--absolute-git-dir").Output(); err != nil || !strings.HasPrefix(strings.TrimSpace(string(out)), second) {
		t.Errorf("plain Git in the first checkout uses %q, %v; want the second checkout's, so the check is not vacuous", out, err)
	}
	env := gitEnv()
	safe := []string{"GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null", "GIT_ATTR_NOSYSTEM=1"}
	for _, v := range env {
		if strings.HasPrefix(v, "GIT_") && !slices.Contains(safe, v) {
			name, _, _ := strings.Cut(v, "=")
			t.Errorf("gitEnv keeps unexpected variable %q", name)
		}
	}
	for _, v := range safe {
		if !slices.Contains(env, v) {
			name, _, _ := strings.Cut(v, "=")
			t.Errorf("gitEnv does not set %s as required", name)
		}
	}
}

// The commit a checkout is verified by is the one its HEAD names, whatever a replacement ref
// stands in for it, and anything but a Git checkout at the pinned commit is refused.
func TestVerifyUpstream(t *testing.T) {
	dir, pinned, _ := pinnedRepo(t)
	if commit, err := headCommit(dir); err != nil || commit != pinned {
		t.Errorf("headCommit gave %q, %v; want %s", commit, err, pinned)
	}
	if _, err := verifyUpstream(dir); err == nil || !strings.Contains(err.Error(), "pinned release") {
		t.Errorf("verifyUpstream of a repository at another commit gave %v, want the pinned release named", err)
	}
	plain := t.TempDir()
	if err := os.WriteFile(filepath.Join(plain, "CHANGELOG.md"), []byte("## v9.1.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := verifyUpstream(plain); err == nil || !strings.Contains(err.Error(), "not a Git checkout") {
		t.Errorf("verifyUpstream of a directory with the release's changelog and no Git gave %v, want it refused", err)
	}
}
