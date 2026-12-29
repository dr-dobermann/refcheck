package scripts

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// set makes a copy of the script with other lines instead of the given ones.
func (r *repo) set(lines ...string) {
	r.t.Helper()

	content, err := os.ReadFile("refcheck.sh")
	require.NoError(r.t, err)

	text := string(content)
	for i := 0; i < len(lines); i += 2 {
		require.Equal(r.t, 1, strings.Count(text, "\n"+lines[i]+"\n"), lines[i])
		text = strings.Replace(text, "\n"+lines[i]+"\n", "\n"+lines[i+1]+"\n", 1)
	}

	r.path = filepath.Join(r.t.TempDir(), "refcheck.sh")
	require.NoError(r.t, os.WriteFile(r.path, []byte(text), 0o700)) //nolint:gosec // a program
}

const noLiving = "living=()"

func TestLiving_SRD003_T6(t *testing.T) {
	t.Parallel()

	const (
		three = "# ADR-3: Three\n\n## 1. A\n\nADR-1, §1\nADR-1, §9\n**ADR-2** v.1, §1\nADR-7\nADR-1x\nADR-3\n"
		srd   = "# SRD-1: S\n\nADR-1 v.1, §9 ADR-8 ADR-8x\n"
	)

	r := newRepo(t)
	r.write("docs/design/ADR-1.md", one, "docs/design/ADR-2.md", two, "docs/design/ADR-3.md", three,
		"docs/design/SRD-1.md", srd, "docs/design/ru/ADR-3.md", three, "a.go", "// ADR-1, §1\n")
	r.commit()
	r.write("docs/design/ADR-1.md", oneNew)

	// By default no document is searched.
	r.passes(0, changed+"  a.go:1\n\n")

	const file = "docs/design/ADR-3.md"

	want := changed + "  a.go:1\n\n" +
		file + ":6: ADR-1, §9: no such section\n\n" + changed + "  " + file + ":5\n\n" +
		file + ":7: ADR-2: a reference must not contain a version\n\n" +
		file + ":8: ADR-7: no such document\n" + file + ":9: ADR-1x: a letter is attached to the identifier\n"

	r.set(noLiving, "living=('docs/design/ADR-*.md')")
	r.passes(1, want)

	// A file of both arrays is checked once.
	r.set(noLiving, "living=('docs/design/ADR-*.md' a.go)")
	r.passes(1, want)

	// A document that git does not track yet, and one that .gitignore names.
	r.write("docs/design/ADR-4.md", "# ADR-4: Four\n\nADR-1, §8\n")
	r.set(noLiving, "living=(docs/design/ADR-4.md)")

	four := "docs/design/ADR-4.md:3: ADR-1, §8: no such section\n\n"
	r.passes(1, changed+"  a.go:1\n\n"+four)
	r.git("add", "-A")
	r.write(".gitignore", "ADR-4.md\n")
	r.passes(1, changed+"  a.go:1\n\n"+four)
}

// Every pathspec of the array counts.
func TestLivingPathspecs_SRD003_T6(t *testing.T) {
	t.Parallel()

	r := newRepo(t)
	r.write("docs/design/one.md", one, "docs/design/a.md", "ADR-1, §8\n", "docs/design/b.md", "ADR-1, §9\n")
	r.commit()
	r.set(noLiving, "living=(docs/design/a.md docs/design/b.md)")
	r.passes(1, "docs/design/a.md:1: ADR-1, §8: no such section\n\ndocs/design/b.md:1: ADR-1, §9: no such section\n\n")
}

// For git an empty list means every file. Here it means none.
func TestEmptyCode_SRD003_T6(t *testing.T) {
	t.Parallel()

	const code = `code=(. ":!$docs" ':!*.md' ':!*_test.go')`

	r := newRepo(t)
	r.write("docs/design/one.md", one, "archive.md", "ADR-1, §9 ADR-7 ADR-1x\n", "docs/design/a.md", "ADR-1, §8\n")
	r.commit()
	r.set(code, "code=()")
	r.passes(0, "")
	r.set(code, "code=()", noLiving, "living=(docs/design/a.md)")
	r.passes(1, "docs/design/a.md:1: ADR-1, §8: no such section\n\n")
}

// A changed document does not report its own title.
func TestLivingItself_SRD003_T6(t *testing.T) {
	t.Parallel()

	r := newRepo(t)
	r.write("docs/design/one.md", one)
	r.commit()
	r.write("docs/design/one.md", oneNew)
	r.set(noLiving, "living=(docs/design)")
	r.passes(0, "")
}

func TestLivingFailure_SRD003_T6(t *testing.T) {
	t.Parallel()

	r := newRepo(t)
	r.write("docs/design/one.md", one)
	r.commit()
	r.set(noLiving, "living=(':(nonsense)x')")

	code, out, errs := r.script(".")
	assert.Equal(t, 2, code)
	assert.Empty(t, out)
	assert.Contains(t, errs, "git grep failed")
}
