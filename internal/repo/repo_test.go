package repo

import (
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newRepo creates an empty repository. The configuration and the environment
// of the user do not apply to it: in a git hook the commands of the tests would
// otherwise change the repository of the hook.
func newRepo(t *testing.T) string {
	t.Helper()

	for _, v := range os.Environ() {
		if name, _, _ := strings.Cut(v, "="); strings.HasPrefix(name, "GIT_") {
			t.Setenv(name, "")
			require.NoError(t, os.Unsetenv(name))
		}
	}

	t.Setenv("LC_ALL", "C")

	settings := filepath.Join(t.TempDir(), "config")
	require.NoError(t, os.WriteFile(settings, []byte(
		"[user]\nname = t\nemail = t@example.com\n[protocol \"file\"]\nallow = always\n"), 0o600))
	t.Setenv("GIT_CONFIG_GLOBAL", settings)
	t.Setenv("GIT_CONFIG_SYSTEM", os.DevNull)

	dir := t.TempDir()
	run(t, dir, "init", "-q", "-b", "main")

	return dir
}

// run runs git in the directory.
func run(t *testing.T, dir string, args ...string) {
	t.Helper()

	out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput()
	require.NoError(t, err, "git %v: %s", args, out)
}

// write writes files whose content is their name.
func write(t *testing.T, dir string, names ...string) {
	t.Helper()

	for _, name := range names {
		writeContent(t, dir, name, name)
	}
}

func writeContent(t *testing.T, dir, name, content string) {
	t.Helper()

	full := filepath.Join(dir, name)
	require.NoError(t, os.MkdirAll(filepath.Dir(full), 0o755))
	require.NoError(t, os.WriteFile(full, []byte(content), 0o600))
}

// load returns the paths of the documents and of the code files. The content
// of every file has to be its name.
func load(t *testing.T, dir string) (documents, code []string) {
	t.Helper()

	files, err := Load(dir)
	require.NoError(t, err)

	names := func(files []File) []string {
		found := []string{}

		for _, f := range files {
			assert.Equal(t, f.Path, string(f.Content))
			found = append(found, f.Path)
		}

		return found
	}

	return names(files.Documents), names(files.Code)
}

func TestFiles_SRD001_T2(t *testing.T) {
	dir := newRepo(t)
	writeContent(t, dir, ".gitignore", "build/\n.gitignore\n.refcheck.json\n")
	writeContent(t, dir, ".refcheck.json",
		`{"documents": "adr", "exclude": ["adr/ru", "**/testdata/**", "**/*_test.go"]}`)
	write(t, dir, "z.go", "a/b.go", "adr/x.md", "adr/sub/y.md", "adr/ru/x.md",
		"a_test.go", "a/b_test.go", "a/testdata/c.txt", "build/out.go",
		"gone.go", "removed.go", "untracked.go", "was/file.go")
	run(t, dir, "add", ".")
	run(t, dir, "commit", "-q", "-m", "1")

	require.NoError(t, os.Remove(filepath.Join(dir, "gone.go")))
	run(t, dir, "rm", "-q", "removed.go")
	run(t, dir, "rm", "-q", "--cached", "untracked.go")
	require.NoError(t, os.RemoveAll(filepath.Join(dir, "was")))
	write(t, dir, "was", "b.go")

	documents, code := load(t, dir)
	assert.Equal(t, []string{"adr/sub/y.md", "adr/x.md"}, documents)
	assert.Equal(t, []string{"a/b.go", "b.go", "untracked.go", "was", "z.go"}, code)
}

func TestKinds_SRD001_T2(t *testing.T) {
	dir := newRepo(t)
	write(t, dir, "README.md", "A.MD", "docs/design/a.md", "docs/design/b.go",
		"docs/design/C.MD", "docs/design2/d.md", "docs/design2/e.go")

	documents, code := load(t, dir)
	assert.Equal(t, []string{"docs/design/a.md"}, documents)
	assert.Equal(t, []string{"A.MD", "docs/design2/e.go"}, code)
}

func TestBinary_SRD001_T2(t *testing.T) {
	dir := newRepo(t)
	text := strings.Repeat("a", 7999)
	late := text + "a\x00" + text

	writeContent(t, dir, "in.bin", text+"\x00"+text)
	writeContent(t, dir, "late.txt", late)
	writeContent(t, dir, "empty.txt", "")
	writeContent(t, dir, "docs/design/a.md", "\x00"+late)

	files, err := Load(dir)
	require.NoError(t, err)
	assert.Equal(t, &Files{
		Documents: []File{{Path: "docs/design/a.md", Content: []byte("\x00" + late)}},
		Code: []File{
			{Path: "empty.txt", Content: []byte{}},
			{Path: "late.txt", Content: []byte(late)},
		},
	}, files)
}

func TestReadText_SRD001_T2(t *testing.T) {
	failure := errors.New("read too far")
	failing := iotest.ErrReader(failure)
	text := strings.Repeat("a", 7999)

	content, ok, err := readText(io.MultiReader(strings.NewReader(text+"\x00"), failing))
	require.NoError(t, err)
	assert.False(t, ok)
	assert.Nil(t, content)

	for _, src := range []string{"", text + "a"} {
		_, ok, err = readText(io.MultiReader(strings.NewReader(src), failing))
		require.ErrorIs(t, err, failure)
		assert.False(t, ok)
	}
}

func TestLinkedDirectory_SRD001_T2(t *testing.T) {
	outside := t.TempDir()
	write(t, outside, "a.go", "x/b.go")

	for name, target := range map[string]string{"inside": "other", "outside": outside} {
		t.Run(name, func(t *testing.T) {
			dir := newRepo(t)
			write(t, dir, "d/a.go", "d/x/b.go", "p/q/d/a.go", "other/a.go", "other/x/b.go")
			run(t, dir, "add", ".")

			for link, to := range map[string]string{
				"d": target, "p/q/d": strings.Replace(target, "other", "../../other", 1),
			} {
				require.NoError(t, os.RemoveAll(filepath.Join(dir, link)))
				require.NoError(t, os.Symlink(to, filepath.Join(dir, link)))
			}

			_, code := load(t, dir)
			assert.Equal(t, []string{"other/a.go", "other/x/b.go"}, code)
		})
	}
}

func TestNotFiles_SRD001_T2(t *testing.T) {
	dir, other := newRepo(t), newRepo(t)
	write(t, other, "s.go")
	run(t, other, "add", ".")
	run(t, other, "commit", "-q", "-m", "1")

	write(t, dir, "a.go", "d/b.go", "c.go")
	run(t, dir, "submodule", "--quiet", "add", other, "module")

	for link, target := range map[string]string{
		"file.go": "a.go", "dir": "d", "none.go": "missing", "out.go": filepath.Join(other, "s.go"),
		"docs/design/l.md": "../../a.go",
	} {
		full := filepath.Join(dir, link)
		require.NoError(t, os.MkdirAll(filepath.Dir(full), 0o755))
		require.NoError(t, os.Symlink(target, full))
	}

	run(t, dir, "add", ".")
	run(t, dir, "rm", "-q", "-f", "--cached", ".gitmodules")
	require.NoError(t, os.Remove(filepath.Join(dir, ".gitmodules")))
	require.NoError(t, os.Remove(filepath.Join(dir, "c.go")))
	write(t, dir, "c.go/in.go")
	run(t, dir, "init", "-q", "nested")
	write(t, dir, "nested/n.go")

	documents, code := load(t, dir)
	assert.Empty(t, documents)
	assert.Equal(t, []string{"a.go", "c.go/in.go", "d/b.go"}, code)
}

func TestNames_SRD001_T2(t *testing.T) {
	dir := newRepo(t)
	names := []string{" a b.go", "new\nline.go", "папка/файл.go"}
	write(t, dir, names...)

	_, code := load(t, dir)
	assert.Equal(t, names, code)
}

func TestConflict_SRD001_T2(t *testing.T) {
	dir := newRepo(t)

	commit := func(content string) {
		writeContent(t, dir, "a.go", content)
		run(t, dir, "add", ".")
		run(t, dir, "commit", "-q", "-m", content)
	}

	commit("base")
	run(t, dir, "checkout", "-q", "-b", "side")
	commit("side")
	run(t, dir, "checkout", "-q", "main")
	commit("main")
	require.Error(t, exec.Command("git", "-C", dir, "merge", "side").Run())

	files, err := Load(dir)
	require.NoError(t, err)
	require.Len(t, files.Code, 1)
	assert.Contains(t, string(files.Code[0].Content), "<<<<<<<")
}

func TestRoot_SRD001_T2(t *testing.T) {
	dir, other := newRepo(t), newRepo(t)
	write(t, dir, "a.go", "sub/b.go", "docs/design/a.md", "tracked.log")
	run(t, dir, "add", ".")
	writeContent(t, dir, ".gitignore", ".*\n*.log\n")
	write(t, dir, "new.go")
	write(t, other, "other.go")

	want, err := Load(dir)
	require.NoError(t, err)
	require.Len(t, want.Code, 4)

	fromSub, err := Load(filepath.Join(dir, "sub"))
	require.NoError(t, err)
	assert.Equal(t, want, fromSub)

	empty, err := Load(newRepo(t))
	require.NoError(t, err)
	assert.Equal(t, &Files{}, empty)

	t.Chdir(filepath.Join(dir, "sub"))

	fromHere, err := Load(".")
	require.NoError(t, err)
	assert.Equal(t, want, fromHere)

	// As in a hook of another repository. That repository ignores every file.
	run(t, other, "add", ".")
	writeContent(t, other, ".git/info/exclude", "*\n")

	for name, value := range map[string]string{
		"GIT_DIR": ".git", "GIT_COMMON_DIR": ".git", "GIT_WORK_TREE": "",
		"GIT_INDEX_FILE": ".git/index",
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv(name, filepath.Join(other, value))

			got, err := Load(dir)
			require.NoError(t, err)
			assert.Equal(t, want, got)
		})
	}
}

func TestPatternsInEnvironment_SRD001_T2(t *testing.T) {
	dir := newRepo(t)
	write(t, dir, "a.go", "A.go", "x/a.go")
	writeContent(t, dir, ".gitignore", ".*\n")
	writeContent(t, dir, ".refcheck.json", `{"exclude": ["*a.go"]}`)

	for _, name := range []string{"GIT_LITERAL_PATHSPECS", "GIT_ICASE_PATHSPECS"} {
		t.Run(name, func(t *testing.T) {
			t.Setenv(name, "1")

			_, code := load(t, dir)
			assert.Equal(t, []string{"A.go", "x/a.go"}, code)
		})
	}
}

func TestFailures_SRD001_T2(t *testing.T) {
	dir := newRepo(t)
	outside := t.TempDir()
	t.Setenv("GIT_CEILING_DIRECTORIES", filepath.Dir(outside))

	_, err := Load(outside)
	assert.ErrorContains(t, err, "git rev-parse: fatal: not a git repository")

	_, err = Load(filepath.Join(outside, "missing"))
	assert.ErrorContains(t, err, "git rev-parse: fatal: cannot change to")

	run(t, outside, "init", "-q", "--bare")

	_, err = Load(outside)
	assert.ErrorContains(t, err, "git rev-parse: fatal: this operation must be run in a work tree")

	// The configuration must fail as such and not as one of the code files.
	writeContent(t, dir, ".gitignore", ".*\n")

	for _, name := range []string{"a.go", "docs/design/a.md", ".refcheck.json"} {
		writeContent(t, dir, name, "{}")
		require.NoError(t, os.Chmod(filepath.Join(dir, name), 0))

		if _, err = os.ReadFile(filepath.Join(dir, name)); err == nil {
			t.Log("this user reads every file, the case is skipped:", name)
			require.NoError(t, os.Remove(filepath.Join(dir, name)))

			continue
		}

		_, err = Load(dir)
		require.ErrorIs(t, err, os.ErrPermission, name)
		assert.ErrorContains(t, err, name)
		require.NoError(t, os.Remove(filepath.Join(dir, name)))
	}

	writeContent(t, dir, ".refcheck.json", "[]")

	_, err = Load(dir)
	assert.ErrorContains(t, err, ".refcheck.json: ")

	require.NoError(t, os.Remove(filepath.Join(dir, ".refcheck.json")))
	writeContent(t, dir, ".git/index", "broken")

	_, err = Load(dir)
	assert.ErrorContains(t, err, "git ls-files: ")

	t.Setenv("PATH", "")

	_, err = Load(dir)
	assert.ErrorIs(t, err, exec.ErrNotFound)
}

func TestClosedDirectory_SRD001_T2(t *testing.T) {
	warning := "git ls-files: warning: could not open directory 'closed/'"

	// Git does not open an ignored directory, so it gives no warning.
	for name, want := range map[string]string{
		"new": warning, "tracked": warning, "tracked and ignored": "closed/a.go: permission denied",
	} {
		t.Run(name, func(t *testing.T) {
			dir := newRepo(t)
			write(t, dir, "a.go", "closed/a.go")

			if name != "new" {
				run(t, dir, "add", ".")
			}

			if name == "tracked and ignored" {
				writeContent(t, dir, ".gitignore", "closed/\n")
			}

			closed := filepath.Join(dir, "closed")
			require.NoError(t, os.Chmod(closed, 0))
			t.Cleanup(func() { _ = os.Chmod(closed, 0o700) })

			if _, err := os.ReadDir(closed); err == nil {
				t.Skip("this user reads every directory")
			}

			_, err := Load(dir)
			assert.ErrorContains(t, err, want)
		})
	}
}

func TestTrackedInNewRepository_SRD001_T2(t *testing.T) {
	dir := newRepo(t)
	write(t, dir, "d/a.go")
	run(t, dir, "add", ".")
	run(t, dir, "init", "-q", "d")

	_, code := load(t, dir)
	assert.Equal(t, []string{"d/a.go"}, code)
}

func TestInvalidParameters_SRD001_T9(t *testing.T) {
	_, err := Load("")
	assert.EqualError(t, err, "Load: empty dir")
}
