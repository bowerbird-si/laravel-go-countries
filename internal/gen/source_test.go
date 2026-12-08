package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// pinnedRepo is a Git repository of two commits. The first holds resources/file with "pinned"; the
// second holds it with "replaced" and adds resources/added. A replacement ref then stands the
// second commit in for the first, which plain Git follows, and the working tree is back at the
// first commit with the file changed in it and another one untracked.
func pinnedRepo(t *testing.T) (dir, pinned, other string) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	dir = t.TempDir()
	git := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@example.invalid", "-c", "commit.gpgsign=false", "-C", dir}, args...)...)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %s: %v: %s", strings.Join(args, " "), err, out)
		}
		return strings.TrimSpace(string(out))
	}
	write := func(name, content string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, "resources", name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	git("init", "-q")
	if err := os.Mkdir(filepath.Join(dir, "resources"), 0o755); err != nil {
		t.Fatal(err)
	}
	write("file", "pinned\n")
	git("add", "-A")
	git("commit", "-q", "-m", "pinned")
	pinned = git("rev-parse", "HEAD")
	write("file", "replaced\n")
	write("added", "added\n")
	git("add", "-A")
	git("commit", "-q", "-m", "replaced")
	other = git("rev-parse", "HEAD")
	git("replace", "-f", pinned, other)
	git("checkout", "-q", "--detach", pinned)
	write("file", "working tree\n")
	write("untracked", "untracked\n")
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
