package design

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// scoped has repeated sections, items and rows inside and outside of §1.
const scoped = `1. before every section

## 1. A

| N |
|---|
| r |
| twice |
|  |
| twice |

1. a
2. b

### 1.1. B

5. c

text

5. d

* e

#### 1.1.1. C

| N |
|---|
| deep |

### 9. Repeated

1. hidden

#### 9.1. Inside

1. f

### Without a number

7. g

## 2. D

1. h

### 9. Repeated

| N |
|---|
| hidden |

## Appendix A. E

### A.1. F

3. i
`

func defaultForms(t *testing.T) *Forms {
	t.Helper()

	forms, err := NewForms(DefaultID, DefaultSection)
	require.NoError(t, err)

	return forms
}

// listed returns the notation of every point of the scope, with "?" after one
// that cannot be named.
func listed(t *testing.T, doc *Document, text string) []string {
	t.Helper()

	scope, err := ParseScope(text, defaultForms(t))
	require.NoError(t, err)
	assert.Equal(t, text, scope.String())

	points, err := doc.List(scope)
	require.NoError(t, err)

	var names []string

	for _, p := range points {
		name := p.Place.String()
		if p.Ambiguous {
			name += "?"
		}

		names = append(names, name)
	}

	return names
}

func TestScope_SRD003_T7(t *testing.T) {
	doc := parse(t, scoped)

	for scope, want := range map[string][]string{
		"sections": {"§1", "§1.1", "§1.1.1", "§9?", "§9.1", "§2", "Appendix A", "Appendix A.1"},
		"items": {
			"§1, item 1", "§1, item 2", "§1.1, item 5?", "§9?", "§9.1, item 1", "§1, item 7", "§2, item 1", "Appendix A.1, item 3",
		},
		"rows": {"§1, row r", "§1, row twice?", "§1.1.1, row deep", "§9?"},
		"points": {
			"§1", "§1, row r", "§1, row twice?", "§1, item 1", "§1, item 2", "§1.1", "§1.1, item 5?", "§1.1.1", "§1.1.1, row deep",
			"§9?", "§9.1", "§9.1, item 1", "§1, item 7", "§2", "§2, item 1", "Appendix A", "Appendix A.1", "Appendix A.1, item 3",
		},
		"§1, sections":         {"§1.1", "§1.1.1", "§9?", "§9.1"},
		"§1,items":             {"§1, item 1", "§1, item 2", "§1.1, item 5?", "§9?", "§9.1, item 1", "§1, item 7"},
		"§1.1  ,  rows":        {"§1.1.1, row deep"},
		"§2, points":           {"§2, item 1", "§9?"},
		"§2, rows":             {"§9?"},
		"Appendix A, items":    {"Appendix A.1, item 3"},
		"Appendix A.1, points": {"Appendix A.1, item 3"},
		"§1.1.1, items":        nil,
		"§7, points":           nil,
	} {
		assert.Equal(t, want, listed(t, doc, scope), scope)
	}
}

func TestScopeForm_SRD003_T8(t *testing.T) {
	forms := defaultForms(t)

	for _, text := range []string{"", "row", "Rows", " rows", "rows ", "§1", "§1 rows", "§1, rows ", "§1,\trows", "§1, rows, items"} {
		_, err := ParseScope(text, forms)
		require.Error(t, err, text)
	}

	_, err := ParseScope("row", forms)
	require.EqualError(t, err, `ParseScope: invalid scope "row": the kind is not sections, items, rows or points`)

	for _, section := range []string{
		"", "1", "§", "§x", "§ 1", " §1", "§1.", "§1x2", "§1, §2", "§A.1", "§Appendix A", "A.1",
		"Appendix", "Appendix ", "Appendix 1", "Appendix a", "Appendix AB", "Appendix A.", "Appendix A.x", "Appendix A1", "Appendix  A",
	} {
		_, err := ParseScope(section+", rows", forms)
		require.EqualError(t, err, `ParseScope: invalid scope "`+section+`, rows": no section before the comma`)
	}

	own, err := NewForms(DefaultID, `[0-9]+(?:,[0-9]+)*`)
	require.NoError(t, err)

	scope, err := ParseScope("§1,2, rows", own)
	require.NoError(t, err)
	assert.Equal(t, &Place{Kind: KindSection, Section: "1,2"}, scope.Section())

	scope, err = ParseScope("rows", own)
	require.NoError(t, err)
	assert.Nil(t, scope.Section())
}

func TestScopeParameters_SRD003_T9(t *testing.T) {
	_, err := ParseScope("rows", nil)
	require.EqualError(t, err, "ParseScope: nil forms")

	_, err = parse(t, "").List(Scope{})
	require.EqualError(t, err, "Document.List: empty scope")

	scope, err := ParseScope("rows", defaultForms(t))
	require.NoError(t, err)

	var doc *Document
	_, err = doc.List(scope)
	require.EqualError(t, err, "Document.List: nil document")
}
