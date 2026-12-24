package repo

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConfig_SRD001_T1(t *testing.T) {
	defaults := config{Documents: "docs/design", Exclude: []string{}}

	for src, want := range map[string]config{
		`{}`:                    defaults,
		`{"exclude": []}`:       defaults,
		`{"documents": "adr"}`:  {Documents: "adr", Exclude: []string{}},
		`{"exclude": ["a/**"]}`: {Documents: "docs/design", Exclude: []string{"a/**"}},
		`{"exclude": ["a", "b"], "documents": "x/y"}`: {
			Documents: "x/y", Exclude: []string{"a", "b"},
		},
	} {
		got, err := parseConfig([]byte(src))
		require.NoError(t, err, src)
		assert.Equal(t, want, got, src)
	}

	root, err := os.OpenRoot(t.TempDir())
	require.NoError(t, err)

	t.Cleanup(func() { _ = root.Close() })

	got, err := readConfig(root)
	require.NoError(t, err)
	assert.Equal(t, defaults, got, "no file")
}

func TestConfigErrors_SRD001_T1(t *testing.T) {
	for src, want := range map[string]string{
		`{"docs": "a"}`:                        ".refcheck.json: docs: ",
		`{"Documents": "a"}`:                   ".refcheck.json: Documents: ",
		`{"documents": "a", "documents": "b"}`: ".refcheck.json: documents: ",
		`{"exclude": [], "exclude": []}`:       ".refcheck.json: exclude: ",
		`{"documents": 1}`:                     ".refcheck.json: documents: ",
		`{"documents": ["a"]}`:                 ".refcheck.json: documents: ",
		`{"exclude": "a"}`:                     ".refcheck.json: exclude: ",
		`{"exclude": ["a", 1]}`:                ".refcheck.json: exclude: ",
		`{"documents": null}`:                  ".refcheck.json: documents: ",
		`{"exclude": null}`:                    ".refcheck.json: exclude: ",
		`{"exclude": [null]}`:                  ".refcheck.json: exclude: ",
		`null`:                                 ".refcheck.json: ",
		`[]`:                                   ".refcheck.json: ",
		``:                                     ".refcheck.json: ",
		`{} {}`:                                ".refcheck.json: ",
		`{"documents": "a",}`:                  ".refcheck.json: ",
	} {
		_, err := parseConfig([]byte(src))
		require.Error(t, err, src)
		assert.Regexp(t, "^"+want, err.Error(), src)
	}
}

func TestConfigPaths_SRD001_T1(t *testing.T) {
	for _, bad := range []string{
		"", ".", "./a", "../a", "a/../b", "a/./b", "a//b", "/a", "a/", "..",
	} {
		_, err := parseConfig([]byte(`{"documents": "` + bad + `"}`))
		assert.ErrorContains(t, err, ".refcheck.json: documents: ", bad)

		_, err = parseConfig([]byte(`{"exclude": ["a", "` + bad + `"]}`))
		assert.ErrorContains(t, err, ".refcheck.json: exclude: ", bad)
	}

	for _, good := range []string{
		"docs/ru/**", "**/*_test.go", "с пробелом", ".github", "a..b", "**",
	} {
		c, err := parseConfig([]byte(`{"documents": "` + good + `", "exclude": ["` + good + `"]}`))
		require.NoError(t, err, good)
		assert.Equal(t, config{Documents: good, Exclude: []string{good}}, c)
	}
}
