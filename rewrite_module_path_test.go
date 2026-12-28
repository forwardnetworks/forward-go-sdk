package forward_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// The yearly rename (scripts/rewrite-module-path.sh) must be safe to run twice and on a file that mixes the old
// and new paths, must not touch a longer path, and must leave history as it was written. The paths here are example.com ones so that the
// script, run on this repository, never rewrites its own test.
func TestRewriteModulePathIsIdempotentAndLeavesHistory(t *testing.T) {
	script, err := filepath.Abs("scripts/rewrite-module-path.sh")
	if err != nil {
		t.Fatal(err)
	}
	const old, v26, v27 = "example.com/m/sdk", "example.com/m/sdk/v26", "example.com/m/sdk/v27"
	dir := t.TempDir()
	write := func(name, content string) {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	read := func(name string) string {
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	git := func(args ...string) {
		c := exec.Command("git", append([]string{"-c", "user.email=a@b", "-c", "user.name=n"}, args...)...)
		c.Dir = dir
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	rewrite := func(from, to string) error {
		c := exec.Command("bash", script, from, to)
		c.Dir = dir
		out, err := c.CombinedOutput()
		t.Logf("%s", out)
		return err
	}
	history := "see " + old + " and " + v26 + "\n"
	write("go.mod", "module "+old+"\n")
	write("mixed.go", "\""+old+"/domain\"\n\""+v26+"/ports\"\n"+old+"-agent\n"+old+"\n")
	for _, h := range []string{"docs/a.md", "docs/deep/b.json", "docs/migrating-to-v0.9.md", "MIGRATION.md", "testdata/client_signatures.txt"} {
		write(h, history)
	}
	git("init", "-q")
	git("add", "-A")
	git("commit", "-qm", "i")

	if err := rewrite(old, v26); err != nil {
		t.Fatalf("first rewrite: %v", err)
	}
	want := "\"" + v26 + "/domain\"\n\"" + v26 + "/ports\"\n" + old + "-agent\n" + v26 + "\n"
	if got := read("mixed.go"); got != want {
		t.Errorf("after the first rewrite mixed.go = %q, want %q", got, want)
	}
	git("commit", "-qam", "r")
	if err := rewrite(old, v26); err == nil {
		t.Error("a second run changed something, or reported success with nothing to do")
	}
	if got := read("mixed.go"); got != want {
		t.Errorf("after a second run mixed.go = %q, want it unchanged", got)
	}
	if err := rewrite(v26, v27); err != nil {
		t.Fatalf("the yearly rewrite: %v", err)
	}
	if got, want := read("go.mod"), "module "+v27+"\n"; got != want {
		t.Errorf("go.mod = %q, want %q", got, want)
	}
	for _, h := range []string{"docs/a.md", "docs/deep/b.json", "docs/migrating-to-v0.9.md", "MIGRATION.md", "testdata/client_signatures.txt"} {
		if got := read(h); got != history {
			t.Errorf("history file %s was rewritten: %q", h, got)
		}
	}
}
