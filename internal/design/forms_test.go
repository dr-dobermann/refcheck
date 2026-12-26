package design

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// withForms compiles forms that differ from the default ones.
func withForms(t *testing.T, id, section string) *Forms {
	t.Helper()

	f, err := NewForms(id, section)
	require.NoError(t, err)

	return f
}

func TestHeadings_SRD002_T1(t *testing.T) {
	for heading, want := range map[string]string{
		"2.13b":                "2.13b",
		"2a":                   "2a",
		"2a. Title":            "2a",
		"2.13b.1e Deep":        "2.13b.1e",
		"2.13b.1e. Deep":       "2.13b.1e",
		"2a.3 Deep":            "2a.3",
		"A.2b Manifest":        "Appendix A.2b",
		"A.2b.1c. Manifest":    "Appendix A.2b.1c",
		"Z.1":                  "Appendix Z.1",
		"Appendix B. Fields":   "Appendix B",
		"Appendix B":           "Appendix B",
		"3d Models":            "3d",
		"2.13bb Two letters":   "",
		"2.13B Capital letter": "",
		"2.13b1 Digit":         "",
		"2.13б Other alphabet": "",
		"2.13_ Underscore":     "",
		"2.13b.. Periods":      "",
		"2.b Letter alone":     "",
		"b.2 Small letter":     "",
		"A.b Letter alone":     "",
		"A. Title":             "",
		"A.":                   "",
		"Appendix":             "",
		"Appendix b":           "",
		"Appendix BB":          "",
		"Appendix A.2 Part":    "",
		"§2.13 Sign":           "",
		"Notes":                "",
		"":                     "",
	} {
		assert.Equal(t, want, forms.headingNumber(heading), heading)
	}
}

func TestLetters_SRD002_T1(t *testing.T) {
	const body = "### 2.13 A\n\n1. one\n\n### 2.13b B\n\n1. two\n\n#### 2.13b.1e C\n\n1. three\n\n### 2.14 D\n"

	doc := parse(t, body)

	for _, s := range []string{"2.13", "2.13b", "2.13b.1e", "2.14"} {
		assert.Equal(t, Unique, find(t, doc, sec(s)), s)
	}

	assert.Equal(t, Missing, find(t, doc, sec("2.13a")))
	assert.Equal(t, Missing, find(t, doc, sec("2.13b.1")))
	assert.Equal(t, Unique, find(t, doc, item("2.13b.1e", 1)))

	const before = "## 2 A\n\n### 2.13b B\n\nold\n\n#### 2.13b.1e C\n\ndeep\n"

	diff, places := compare(t, before, "## 2 A\n\n### 2.13b B\n\nnew\n\n#### 2.13b.1e C\n\ndeep\n")
	assert.Equal(t, []string{"§2.13b"}, places)
	assert.True(t, diff.Changes[0].Affects(sec("2")))
	assert.True(t, diff.Changes[0].Affects(sec("2.13b")))
	assert.False(t, diff.Changes[0].Affects(sec("2.13")))
	assert.False(t, diff.Changes[0].Affects(sec("2.13b.1e")))

	diff, places = compare(t, before, "## 2 A\n\n### 2.13b B\n\nold\n")
	assert.Equal(t, []string{"§2.13b", "§2.13b.1e removed"}, places)
	assert.True(t, diff.Changes[1].Affects(sec("2.13b")))

	// The level of the heading decides what is inside, not the number.
	flat := parse(t, "### 2.13 A\n\n### 2.13b B\n\nold\n")
	flatNew := parse(t, "### 2.13 A\n\n### 2.13b B\n\nnew\n")

	diff, err := Compare(flat, flatNew)
	require.NoError(t, err)
	require.Len(t, diff.Changes, 1)
	assert.False(t, diff.Changes[0].Affects(sec("2.13")))
}

func TestForms_SRD002_T5(t *testing.T) {
	// Another prefix, with groups of its own, and sections without letters.
	f := withForms(t, `(RFC|(DR))/[0-9]+`, `[0-9]+(\.([0-9]+))*`)

	doc, err := Parse([]byte("# DR/7: T\n\n## 1.2 A\n\nsee RFC/9 v.1\n\n## 1.3b B\n\n## A.2 C\n"), f)
	require.NoError(t, err)
	assert.Equal(t, "DR/7", doc.ID())
	assert.Equal(t, Unique, find(t, doc, sec("1.2")))
	assert.Equal(t, Unique, find(t, doc, sec("Appendix A.2")))
	assert.Equal(t, Missing, find(t, doc, sec("1.3")))
	assert.Equal(t, Missing, find(t, doc, sec("1.3b")))

	// The version of another document is no change, whatever the form is.
	other, err := Parse([]byte("# DR/7: T\n\n## 1.2 A\n\nsee RFC/9 v.2\n\n## 1.3b B\n\n## A.2 C\n"), f)
	require.NoError(t, err)

	diff, err := Compare(doc, other)
	require.NoError(t, err)
	assert.Empty(t, diff.Changes)

	_, err = Parse([]byte("# ADR-1: T"), f)
	require.ErrorIs(t, err, ErrNotDocument)

	// A section number that starts with a letter has the sign too.
	f = withForms(t, DefaultID, `R[0-9]+`)
	doc, err = Parse([]byte("# ADR-1: T\n\n## R1. A\n"), f)
	require.NoError(t, err)
	assert.Equal(t, Unique, find(t, doc, sec("R1")))
	assert.Equal(t, "§R1", sec("R1").String())
	assert.Equal(t, "Appendix A.2b", sec("Appendix A.2b").String())

	// The first alternative that fits is taken.
	assert.Equal(t, 1, withForms(t, DefaultID, `[0-9]|[0-9]+`).SectionLength([]byte("12")))
	assert.Equal(t, 3, forms.SectionLength([]byte("12a")))
	assert.Equal(t, 0, forms.SectionLength([]byte(" 12a")))
}

func TestNextID_SRD002_T5(t *testing.T) {
	src := []byte("ADR-1 я ADR-2.3x")

	start, end, ok := forms.NextID(src, 0)
	assert.True(t, ok)
	assert.Equal(t, "ADR-1", string(src[start:end]))

	start, end, ok = forms.NextID(src, end)
	assert.True(t, ok)
	assert.Equal(t, "ADR-2.3", string(src[start:end]))

	_, _, ok = forms.NextID(src, end)
	assert.False(t, ok)

	// An empty place that the form fits hides no identifier after it.
	src = []byte("a x1")
	start, end, ok = withForms(t, `\b(?:x[0-9])?`, DefaultSection).NextID(src, 0)
	assert.True(t, ok)
	assert.Equal(t, "x1", string(src[start:end]))
}

func TestTitle_SRD002_T5(t *testing.T) {
	assert.Equal(t, "ADR-1", forms.titleID("ADR-1: T"))

	for _, heading := range []string{"ADR-1", "ADR-1 : T", "ADR-1x: T", "xADR-1: T", ": T", ""} {
		assert.Empty(t, forms.titleID(heading), heading)
	}
}

func TestInvalidForms_SRD002_T5(t *testing.T) {
	for _, c := range []struct{ id, section, want string }{
		{"(", DefaultSection, "NewForms: invalid id: error parsing regexp"},
		{DefaultID, "[0-9", "NewForms: invalid section: error parsing regexp"},
		{`\QADR-1`, DefaultSection, "NewForms: invalid id: error parsing regexp"},
		{DefaultID, `\Q1`, "NewForms: invalid section: error parsing regexp"},
		{"a)(b", DefaultSection, "NewForms: invalid id: error parsing regexp"},
		{"", DefaultSection, `NewForms: invalid id: "" fits an empty text`},
		{DefaultID, "", `NewForms: invalid section: "" fits an empty text`},
		{"[A-Z]*", DefaultSection, `NewForms: invalid id: "[A-Z]*" fits an empty text`},
		{DefaultID, "[0-9]+|", `NewForms: invalid section: "[0-9]+|" fits an empty text`},
	} {
		f, err := NewForms(c.id, c.section)
		assert.ErrorContains(t, err, c.want)
		assert.Nil(t, f)
	}

	// A form that fits an empty place only inside a text finds nothing.
	f := withForms(t, `\b`, `\b`)
	_, _, ok := f.NextID([]byte("ADR-1, §2"), 0)
	assert.False(t, ok)
	assert.Equal(t, 0, f.SectionLength([]byte("2")))
}

func TestInvalidParameters_SRD002_T7(t *testing.T) {
	_, err := Parse([]byte("# ADR-1: T"), nil)
	require.EqualError(t, err, "Parse: nil forms")

	var none *Forms

	_, _, ok := none.NextID([]byte("ADR-1"), 0)
	assert.False(t, ok)

	for _, from := range []int{-1, 5, 6} {
		_, _, ok = forms.NextID([]byte("ADR-1"), from)
		assert.False(t, ok, from)
	}

	assert.Equal(t, 0, none.SectionLength([]byte("1")))

	other, err := Parse([]byte("# ADR-01: T"), withForms(t, DefaultID, DefaultSection))
	require.NoError(t, err)

	_, err = Compare(parse(t, ""), other)
	assert.EqualError(t, err, "Compare: the versions were read with different forms")
}
