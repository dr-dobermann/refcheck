package scripts

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dr-dobermann/refcheck/internal/design"
)

// adapt gives the repository a copy of the script with other forms.
func (r *repo) adapt(id, section string) {
	r.t.Helper()

	text, err := os.ReadFile("refcheck.sh")
	require.NoError(r.t, err)

	for name, form := range map[string]string{"id_form": id, "section_form": section} {
		line := regexp.MustCompile(`(?m)^` + name + `='.*'$`)
		require.Len(r.t, line.FindAll(text, -1), 1)
		text = line.ReplaceAllLiteral(text, []byte(name+"='"+form+"'"))
	}

	r.path = filepath.Join(r.t.TempDir(), "refcheck.sh")
	require.NoError(r.t, os.WriteFile(r.path, text, 0o700)) //nolint:gosec // a program
}

// The script and the utility have the same defaults.
func TestDefaults_SRD002_T6(t *testing.T) {
	t.Parallel()

	text, err := os.ReadFile("refcheck.sh")
	require.NoError(t, err)
	assert.Contains(t, string(text), "\nid_form='"+design.DefaultID+"'\n")
	assert.Contains(t, string(text), "\nsection_form='"+design.DefaultSection+"'\n")
}

func TestLetters_SRD002_T6(t *testing.T) {
	t.Parallel()

	const before = "# ADR-1: One\n\n## 2.13 A\n\n### 2.13b.1e B\n\nold\n"

	r := newRepo(t)
	r.write("docs/design/one.md", before, "a.go", "// ADR-1, §2.13b.1e\n// ADR-1, §2.13b\n")
	r.commit()
	r.passes(1, "a.go:2: ADR-1, §2.13b: no such section\n\n")
	r.write("docs/design/one.md", before+"new\n", "a.go", "// ADR-1, §2.13b.1e\n")
	r.passes(0, "ADR-1, §2.13b.1e: changed\n- ### 2.13b.1e B\n-\n- old\n+ ### 2.13b.1e B\n+\n+ old\n+ new\n  a.go:1\n\n")
}

func TestOtherForms_SRD002_T6(t *testing.T) {
	t.Parallel()

	r := newRepo(t)
	r.adapt(`(RFC|DR)/[0-9]+(?:\.[0-9]+)*|[0-9]+\.[0-9]+`, `[0-9]+(?:\.[0-9]+)*`)
	r.write("docs/design/a.md", "# RFC/1.0: A\n\n## 1 A\n", "docs/design/b.md", "# DR/2: B\n\n## 1b B\n",
		"docs/design/c.md", "# 1.0: C\n\n## 1 A\n", "docs/design/d.md", "# 1.00: D\n\n## 2 A\n",
		"docs/design/e.md", "# ADR-1: No document here\n",
		"a.go", "// RFC/1.0, §1; DR/2, §1b\n// 1.0, §1; 1.00, §2\n// ADR-1\n// DR/3\n// DR/2x\n// 1.00, §1\n")
	r.commit()
	r.passes(1, "a.go:6: 1.00, §1: no such section\n\n"+
		"a.go:1: DR/2, §1: a letter, a digit or \"_\" is attached to the number\n\n"+
		"a.go:4: DR/3: no such document\na.go:5: DR/2x: a letter is attached to the identifier\n")
}

func TestInvalidForms_SRD002_T6(t *testing.T) {
	t.Parallel()

	for name, c := range map[string]struct{ id, section, want string }{
		"invalid identifier": {"(", design.DefaultSection, "git grep failed"},
		"invalid section":    {design.DefaultID, "(", "git grep failed"},
		"empty identifier":   {"", design.DefaultSection, "id_form fits an empty text"},
		"empty section":      {design.DefaultID, "[0-9]*", "section_form fits an empty text: [0-9]*"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			// No file refers to a document: the forms are checked in any case.
			r := newRepo(t)
			r.write("docs/design/one.md", one, "a.go", "package a\n")
			r.commit()
			r.adapt(c.id, c.section)

			code, out, errs := r.script(".")
			assert.Equal(t, 2, code)
			assert.Empty(t, out)
			assert.Contains(t, errs, c.want)
			assert.NotContains(t, errs, "the command in line")
		})
	}

	// Only the utility knows that RE2 has no possessive repetitions, and it tells
	// so also when the code has no references
	// or it fits no document.
	for _, c := range []struct{ form, src string }{
		{`ADR-[0-9]++`, "// ADR-1\n"}, {`ADR-[0-9]++`, "// nothing\n"}, {`RFC-[0-9]++`, "// ADR-1, §99\n"},
	} {
		r := newRepo(t)
		r.write("docs/design/one.md", one, "a.go", c.src)
		r.commit()
		r.adapt(c.form, design.DefaultSection)

		code, _, errs := r.script(".")
		assert.Equal(t, 2, code, c)
		assert.Contains(t, errs, "NewForms: invalid id", c)
	}
}

func TestAttached_SRD002_T6(t *testing.T) {
	t.Parallel()

	const message = ": a letter is attached to the identifier\n"

	r := newRepo(t)
	r.write("docs/design/one.md", one, ".gitignore", "ignored.go\n",
		"a.go", "// ADR-1x, §1 ADR-1\n// see ADR-1-one.md, ADR-1_one.md, ADR-1.0x\n// ADR-9ab_1-c\n// SRD-1x ADR-1.x\n// xADR-1x я-ADR-1x _ADR-1x\n")
	r.commit()
	r.write("b.go", "// ADR-1x\n", "ignored.go", "// ADR-1x\n", "docs/design/two.md", two+"ADR-1x\n", "README.md", "ADR-1x\n")
	r.passes(1, "a.go:1: ADR-1x"+message+"a.go:2: ADR-1.0x"+message+"a.go:3: ADR-9ab_1"+message+"b.go:1: ADR-1x"+message)
}

// The title needs a colon right after the preferred text.
func TestTitles_SRD002_T6(t *testing.T) {
	t.Parallel()

	r := newRepo(t)
	r.write("docs/design/one.md", "# ADR-1 — One\n", "docs/design/two.md", "# ADR-2x: Two\n", "a.go", "// ADR-1\n// ADR-2\n")
	r.commit()
	r.passes(1, "a.go:1: ADR-1: no such document\na.go:2: ADR-2: no such document\n")

	r = newRepo(t)
	r.adapt(`ADR-[0-9]|ADR-[0-9]+`, design.DefaultSection)
	// The preferred text is ADR-1, so these two are no documents, and no twins.
	r.write("docs/design/one.md", "# ADR-12: One\n", "docs/design/more.md", "# ADR-12: More\n",
		"docs/design/two.md", "# ADR-3: Two\n", "a.go", "// ADR-3\n")
	r.commit()
	r.passes(0, "")

	// The text before an identifier may fit the form too and be no identifier.
	r = newRepo(t)
	r.adapt(`(?:[a-z]+/)?ADR-[0-9]+`, design.DefaultSection)
	r.write("docs/design/one.md", one, "a.go", "// see my-doc/ADR-1, §9\n")
	r.commit()
	r.passes(1, "a.go:1: ADR-1, §9: no such section\n\n")
}

// A file whose title stands in a code block is no document for the utility. As
// long as nothing refers to it, that is no failure.
func TestExample_SRD002_T6(t *testing.T) {
	t.Parallel()

	r := newRepo(t)
	r.write("docs/design/example.md", "```\n# ADR-1: Example\n```\n", "a.go", "// nothing\n")
	r.commit()
	r.passes(0, "")
}
