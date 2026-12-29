// Package scripts tests the script on temporary repositories.
package scripts

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// tools is the directory with the built utility.
var tools string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "refcheck")
	if err != nil {
		panic(err)
	}

	tools = dir
	// The variables of git can name another repository: the build must not ask it.
	build := exec.Command("go", "build", "-buildvcs=false", "-o", filepath.Join(dir, "refcheck"), "../cmd/refcheck")
	build.Stderr = os.Stderr

	code := 1
	if err := build.Run(); err == nil {
		code = m.Run()
	}

	_ = os.RemoveAll(dir)

	os.Exit(code)
}

// temporary names the directory for the temporary files of the script.
const temporary = "TMPDIR="

// repo is a temporary repository. Git sees no settings from outside.
type repo struct {
	t   *testing.T
	dir string
	env []string
	// path is an adapted copy of the script, or empty for the script itself.
	path string
}

func newRepo(t *testing.T) *repo {
	t.Helper()

	r := &repo{t: t, dir: t.TempDir(), env: []string{
		"HOME=" + t.TempDir(), "PATH=" + tools + ":" + os.Getenv("PATH"),
		temporary + t.TempDir(), "LC_ALL=C",
		"GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1",
		"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com",
		"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com",
	}}
	r.git("init", "-q", "-b", "master")

	return r
}

func (r *repo) git(args ...string) string {
	r.t.Helper()

	cmd := exec.Command("git", args...)
	cmd.Dir, cmd.Env = r.dir, r.env
	out, err := cmd.CombinedOutput()
	require.NoError(r.t, err, "%s", out)

	return string(out)
}

// write writes files, given as path and content in turn.
func (r *repo) write(files ...string) {
	r.t.Helper()

	for i := 0; i < len(files); i += 2 {
		path := filepath.Join(r.dir, files[i])
		require.NoError(r.t, os.MkdirAll(filepath.Dir(path), 0o700))
		require.NoError(r.t, os.WriteFile(path, []byte(files[i+1]), 0o600))
	}
}

func (r *repo) commit() {
	r.t.Helper()
	r.git("add", "-A")
	r.git("commit", "-q", "--allow-empty", "-m", "change")
}

// script runs the script in a directory of the repository. The script must not
// change the repository.
func (r *repo) script(dir string, args ...string) (code int, stdout, stderr string) {
	r.t.Helper()

	path := r.path
	if path == "" {
		var err error

		path, err = filepath.Abs("refcheck.sh")
		require.NoError(r.t, err)
	}

	before := r.git("status", "--porcelain", "--ignored")

	var out, errs bytes.Buffer

	cmd := exec.Command(path, args...)
	cmd.Dir, cmd.Env, cmd.Stdout, cmd.Stderr = filepath.Join(r.dir, dir), r.env, &out, &errs
	_ = cmd.Run()

	assert.Equal(r.t, before, r.git("status", "--porcelain", "--ignored"))

	for _, v := range r.env {
		if dir, ok := strings.CutPrefix(v, temporary); ok {
			left, err := os.ReadDir(dir)
			require.NoError(r.t, err)
			assert.Empty(r.t, left)
		}
	}

	return cmd.ProcessState.ExitCode(), out.String(), errs.String()
}

// passes runs the script and checks the code and the whole output.
func (r *repo) passes(code int, stdout string) {
	r.t.Helper()

	got, out, errs := r.script(".")
	assert.Equal(r.t, code, got)
	assert.Equal(r.t, stdout, out)
	assert.Empty(r.t, errs)
}

const (
	one     = "# ADR-1: One\n\n## 1. A\n\nold\n\n## 2. B\n\nsame\n"
	oneNew  = "# ADR-1: One\n\n## 1. A\n\nnew\n\n## 2. B\n\nsame\n"
	two     = "# ADR-2: Two\n\n## 1. A\n\nold\n"
	changed = "ADR-1, §1: changed\n- ## 1. A\n-\n- old\n+ ## 1. A\n+\n+ new\n"
	removed = "ADR-1, §1: removed\n- ## 1. A\n-\n- old\n"
)

func TestChanged_SRD001_T2(t *testing.T) {
	t.Parallel()

	r := newRepo(t)
	r.write("docs/design/one.md", one, "docs/design/two.md", two,
		"docs/design/ru/one.md", one, "a.go", "package a\n\n// F follows ADR-1, §1.\nfunc F() {}\n",
		"b b.yaml", "x: ADR-1, §1\n", "имя.sql", "-- ADR-1, §1\n", "sub/c.txt", "ADR-1, §2 ADR-2, §1\n",
		"README.md", "ADR-1 v.1\n", "a_test.go", "// ADR-9\n")
	r.commit()
	r.passes(0, "")

	want := changed + "  a.go:3  func F\n\n" + changed + "  b b.yaml:1\n\n" + changed + "  имя.sql:1\n\n"

	// Not committed, in the index, committed on a branch.
	r.write("docs/design/one.md", oneNew)
	r.passes(0, want)
	r.git("add", "-A")
	r.passes(0, want)
	r.git("checkout", "-q", "-b", "change")
	r.commit()
	r.passes(0, want)

	// Paths are relative to the root wherever the script starts.
	code, out, _ := r.script("sub")
	assert.Equal(t, 0, code)
	assert.Equal(t, want, out)

	// Another main branch.
	code, out, _ = r.script(".", "change")
	assert.Equal(t, 0, code)
	assert.Empty(t, out)

	// What the main branch gets later is no change of this one.
	r.git("checkout", "-q", "master")
	r.write("docs/design/two.md", strings.Replace(two, "old", "later", 1))
	r.commit()
	r.git("checkout", "-q", "change")
	r.passes(0, want)
}

func TestDocuments_SRD001_T2(t *testing.T) {
	t.Parallel()

	const code = "// ADR-1, §1.\n"

	for name, c := range map[string]struct {
		change func(r *repo)
		code   int
		want   string
	}{
		"removed": {func(r *repo) { r.git("rm", "-q", "docs/design/one.md") }, 1, "a.go:1: ADR-1: no such document\n\n"},
		"deleted without git": {
			func(r *repo) { require.NoError(r.t, os.Remove(filepath.Join(r.dir, "docs/design/one.md"))) },
			1, "a.go:1: ADR-1: no such document\n\n",
		},
		"renamed": {func(r *repo) {
			r.git("mv", "docs/design/one.md", "docs/design/sub.md")
			r.write("docs/design/sub.md", oneNew)
		}, 0, changed + "  a.go:1\n\n"},
		"point removed": {
			func(r *repo) { r.write("docs/design/one.md", "# ADR-1: One\n\n## 2. B\n\nsame\n") },
			1, "a.go:1: ADR-1, §1: no such section\n\n" + removed + "  a.go:1\n\n",
		},
		"new and untracked":  {func(r *repo) { r.write("docs/design/two.md", two, "b.go", "// ADR-2, §1\n") }, 0, ""},
		"new and ignored":    {func(r *repo) { r.write(".gitignore", "two.md\n", "docs/design/two.md", two, "b.go", "// ADR-2\n") }, 1, "b.go:1: ADR-2: no such document\n"},
		"translation":        {func(r *repo) { r.write("docs/design/ru/one.md", oneNew) }, 0, ""},
		"only a translation": {func(r *repo) { r.write("docs/design/ru/two.md", two, "b.go", "// ADR-2\n") }, 1, "b.go:1: ADR-2: no such document\n"},
		"no identifier": {func(r *repo) {
			r.write("docs/design/x.md", "text\n\n# Notes\n\n# ADR-2: No\n", "docs/design/x.txt", one, "b.go", "// ADR-2\n")
		}, 1, "b.go:1: ADR-2: no such document\n"},
		"documents directory":  {func(r *repo) { r.write("docs/design/data.yaml", "ADR-1, §9 ADR-8\n") }, 0, ""},
		"no heading":           {func(r *repo) { r.write("docs/design/x.md", "Notes\n=====\n", "docs/design/y.md", "") }, 0, ""},
		"identifier with dots": {func(r *repo) { r.write("docs/design/x.md", "## SAD-2.10.3: T\n", "b.go", "// SAD-2.10.3\n") }, 0, ""},
		"nothing to check":     {func(r *repo) { r.git("rm", "-q", "a.go") }, 0, ""},
		"text before a title":  {func(r *repo) { r.write("docs/design/two.md", "text\n\n"+two, "b.go", "// ADR-2\n") }, 0, ""},
		"space in the path":    {func(r *repo) { r.write("docs/design/a b/два.md", two, "b.go", "// ADR-2\n") }, 0, ""},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			r := newRepo(t)
			r.write("docs/design/one.md", one, "a.go", code)
			r.commit()
			c.change(r)
			r.passes(c.code, c.want)
		})
	}
}

func TestNewDirectory_SRD001_T2(t *testing.T) {
	t.Parallel()

	r := newRepo(t)
	r.write("a.go", "// ADR-1, §1\n")
	r.commit()
	r.passes(1, "a.go:1: ADR-1: no such document\n")
	r.write("docs/design/one.md", one)
	r.passes(0, "")
}

// The main branch had one identifier twice and the working copy has it once.
func TestTwiceBefore_SRD001_T2(t *testing.T) {
	t.Parallel()

	r := newRepo(t)
	r.write("docs/design/one.md", one, "docs/design/b.md", oneNew, "a.go", "// ADR-1, §1\n")
	r.commit()
	r.git("rm", "-q", "docs/design/b.md")

	code, out, errs := r.script(".")
	assert.Equal(t, 0, code)
	assert.Empty(t, out)
	assert.Equal(t, "refcheck.sh: ADR-1: no comparison, several old documents have the identifier\n", errs)

	r.git("rm", "-q", "docs/design/one.md")
	r.passes(1, "a.go:1: ADR-1: no such document\n\n")
}

// Two documents with one identifier are not checked, the others are.
func TestTwice_SRD001_T2(t *testing.T) {
	t.Parallel()

	r := newRepo(t)
	r.write("docs/design/one.md", one, "docs/design/two.md", two, "docs/design/zero.md", "# ADR-0: Z\n",
		"a.go", "// ADR-0, §1 ADR-1, §9\n// ADR-2, §9\n// ADR-7\n")
	r.commit()
	r.write("docs/design/b.md", one)

	const message = "refcheck.sh: ADR-1: not checked, several documents have the identifier: docs/design/b.md, docs/design/one.md\n"

	code, out, errs := r.script(".")
	assert.Equal(t, 2, code)
	assert.Equal(t, "a.go:1: ADR-0, §1: no such section\n\na.go:2: ADR-2, §9: no such section\n\na.go:3: ADR-7: no such document\n", out)
	assert.Equal(t, message, errs)

	// Also without references to them.
	r.write("a.go", "")
	code, out, errs = r.script(".")
	assert.Equal(t, 2, code)
	assert.Empty(t, out)
	assert.Equal(t, message, errs)
}

func TestFiles_SRD001_T2(t *testing.T) {
	t.Parallel()

	r := newRepo(t)
	r.write("docs/design/one.md", one, ".gitignore", "ignored.go\nforced.go\n",
		"forced.go", "// ADR-1, §8\n// ADR-8\n")
	r.git("add", "-f", "forced.go")
	r.commit()
	r.write("untracked.go", "// ADR-1, §9\n", "ignored.go", "// ADR-1, §9 ADR-9\n",
		"binary.dat", "\x00ADR-1, §9 ADR-9\n", "a_test.go", "// ADR-1, §9 ADR-9\n",
		"-dash.go", "// ADR-1, §9\n",
		"no.txt", "xADR-9 яADR-9 ADR-9я ADR-9.1x ADR-9-1 file_ADR-9\n",
		"half.txt", "ADR-7½\n",
		"words.txt", "(ADR-9), ADR-9.1. ADR-9\nSAD-3 ADR-1\n\n\n\n\n\n\n\nADR-9\n")
	r.passes(1, "-dash.go:1: ADR-1, §9: no such section\n\nforced.go:1: ADR-1, §8: no such section\n\n"+
		"untracked.go:1: ADR-1, §9: no such section\n\n"+
		"forced.go:2: ADR-8: no such document\nhalf.txt:1: ADR-7: no such document\n"+
		"no.txt:1: ADR-9.1x: a letter is attached to the identifier\n"+
		"no.txt:1: ADR-9я: a letter is attached to the identifier\n"+
		"words.txt:1: ADR-9.1: no such document\nwords.txt:1: ADR-9: no such document\n"+
		"words.txt:2: SAD-3: no such document\n"+
		"words.txt:10: ADR-9: no such document\n")
}

// During a merge git lists a file with a conflict several times.
func TestConflict_SRD001_T2(t *testing.T) {
	t.Parallel()

	r := newRepo(t)
	r.write("docs/design/one.md", one, "a.go", "// ADR-1, §2\n")
	r.commit()
	r.git("checkout", "-q", "-b", "change")
	r.write("docs/design/one.md", oneNew)
	r.commit()
	r.git("checkout", "-q", "master")
	r.write("docs/design/one.md", strings.Replace(one, "old", "other", 1))
	r.commit()

	merge := exec.Command("git", "merge", "change")
	merge.Dir, merge.Env = r.dir, r.env
	require.Error(t, merge.Run())
	r.passes(0, "")
}

// Several results come in the order of the
// identifiers; one wrong document does not stop the others.
func TestSeveral_SRD001_T2(t *testing.T) {
	t.Parallel()

	r := newRepo(t)
	r.write("docs/design/one.md", one, "docs/design/two.md", two, "docs/design/three.md", "# ADR-3: T\n",
		"a.go", "// ADR-1, §1\n// ADR-3\n// ADR-2, §1\n// ADR-1, §5\n")
	r.commit()
	r.write("docs/design/one.md", oneNew, "docs/design/two.md", strings.Replace(two, "old", "new", 1))
	r.passes(1, "a.go:4: ADR-1, §5: no such section\n\n"+changed+"  a.go:1\n\n"+
		strings.Replace(changed, "ADR-1", "ADR-2", 1)+"  a.go:3\n\n")
}

func TestFailures_SRD001_T2(t *testing.T) {
	t.Parallel()

	r := newRepo(t)
	r.write("docs/design/one.md", one, "a.go", "// ADR-1, §1\n")

	fails := func(want int, message string, args ...string) {
		t.Helper()

		code, out, errs := r.script(".", args...)
		assert.Equal(t, want, code)
		assert.Empty(t, out)
		assert.Contains(t, errs, message)
	}

	fails(2, "no common ancestor with master")
	r.commit()
	fails(2, "no common ancestor with nothing", "nothing")

	// Utilities that fail, and git that fails in one of its commands.
	tool := func(name, text string) {
		t.Helper()

		dir := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"+text), 0o700)) //nolint:gosec // a program
		r.env[1] = "PATH=" + dir + ":" + tools + ":" + os.Getenv("PATH")
	}

	// The first run gives the forms only (SRD-002, §3.4, item 2).
	tool("refcheck", "echo broken >&2; exit 2")
	fails(2, "broken")
	tool("refcheck", "[ $# = 4 ] || exit 2")
	fails(2, "the check of ADR-1 failed")
	tool("refcheck", "[ $# = 4 ] || exit 7")
	fails(7, "the check of ADR-1 failed")

	git, err := exec.LookPath("git")
	require.NoError(t, err)

	for _, command := range []string{"ls-tree", "archive", "ls-files", "grep"} {
		tool("git", `[ "$1" = `+command+` ] && exit 3; exec `+git+` "$@"`)
		fails(2, "git "+command+" failed")
		tool("git", `[ "$1" = `+command+` ] && echo incomplete >&2; exec `+git+` "$@"`)
		fails(2, "git "+command+" failed")
	}

	// A failure hides neither the other results nor the highest code.
	r.write("docs/design/two.md", two, "docs/design/three.md", "# ADR-3: T\n",
		"b.go", "// ADR-2, §7\n// ADR-3\n// ADR-8\n")
	tool("refcheck", `case "$*" in *one.md*) echo half; exit 5;; *three.md*) exit 3;; esac; exec `+filepath.Join(tools, "refcheck")+` "$@"`)

	code, out, errs := r.script(".")
	assert.Equal(t, 5, code)
	assert.Equal(t, "half\nb.go:1: ADR-2, §7: no such section\n\nb.go:3: ADR-8: no such document\n", out)
	assert.Equal(t, "refcheck.sh: the check of ADR-1 failed\nrefcheck.sh: the check of ADR-3 failed\n", errs)
	require.NoError(t, os.Remove(filepath.Join(r.dir, "docs/design/three.md")))

	if os.Geteuid() != 0 { // nothing is unreadable for root
		r.write("b.go", "")
		require.NoError(t, os.Chmod(filepath.Join(r.dir, "docs/design/two.md"), 0))
		r.env[1] = "PATH=" + tools + ":" + os.Getenv("PATH")
		fails(2, "docs/design/two.md cannot be read")
		require.NoError(t, os.Remove(filepath.Join(r.dir, "docs/design/two.md")))
	}

	// A document that the utility refuses is a failure, not an empty result.
	r.env[1] = "PATH=" + tools + ":" + os.Getenv("PATH")
	r.write("docs/design/two.md", "---\na: b\n---\n"+two, "b.go", "// ADR-2\n")
	fails(2, "docs/design/two.md: not a design document")
	require.NoError(t, os.Remove(filepath.Join(r.dir, "docs/design/two.md")))
	require.NoError(t, os.Remove(filepath.Join(r.dir, "b.go")))

	tool("tar", "exit 1")
	fails(2, "failed")
}

// Outside a repository, wherever the directory for temporary files is.
func TestNoRepository_SRD001_T2(t *testing.T) {
	t.Parallel()

	r := newRepo(t)

	base, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)

	path, err := filepath.Abs("refcheck.sh")
	require.NoError(t, err)

	var out, errs bytes.Buffer

	cmd := exec.Command(path)
	cmd.Dir = filepath.Join(base, "sub")
	require.NoError(t, os.Mkdir(cmd.Dir, 0o700))
	cmd.Env, cmd.Stdout, cmd.Stderr = append(r.env, "GIT_CEILING_DIRECTORIES="+base), &out, &errs
	_ = cmd.Run()

	assert.Equal(t, 2, cmd.ProcessState.ExitCode())
	assert.Empty(t, out.String())
	assert.Contains(t, errs.String(), "not a git repository")
}

// A name of a document may have a tab.
func TestTabInName_SRD001_T2(t *testing.T) {
	t.Parallel()

	r := newRepo(t)
	r.write("docs/design/a\tb\tc.md", one, "a.go", "// ADR-1, §1\n")
	r.commit()
	r.passes(0, "")
	r.write("docs/design/a\tb\tc.md", oneNew)
	r.passes(0, changed+"  a.go:1\n\n")
}
