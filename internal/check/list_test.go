package check

import (
	"io"
	"log"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/dr-dobermann/refcheck/internal/design"
)

func TestListOutputFailure_SRD003_T8(t *testing.T) {
	r := rules(t, "", doc)

	forms, err := design.NewForms(design.DefaultID, design.DefaultSection)
	require.NoError(t, err)

	scope, err := design.ParseScope("sections", forms)
	require.NoError(t, err)

	var out, failures strings.Builder

	_, err = Run(r, []string{"absent.go"}, Options{Reports: &out, Failures: log.New(&failures, "", 0), Scope: &scope})
	require.NoError(t, err)
	require.Empty(t, out.String())
	require.Contains(t, failures.String(), "are not listed: 1 of 1 files could not be checked\n")

	_, err = Run(r, nil, Options{Reports: &failingWriter{}, Failures: log.New(io.Discard, "", 0), Scope: &scope})
	require.Error(t, err)
}

// The list belongs to one run: the references of an earlier one do not count.
func TestListOfOneRun_SRD003_T7(t *testing.T) {
	r := rules(t, "", doc)
	write(t, "a.go", "// ADR-1, §1")

	forms, err := design.NewForms(design.DefaultID, design.DefaultSection)
	require.NoError(t, err)

	scope, err := design.ParseScope("sections", forms)
	require.NoError(t, err)

	for _, c := range []struct {
		want  string
		files []string
	}{{"", []string{"a.go"}}, {"ADR-1, §1: no reference\n\n", nil}} {
		var out strings.Builder

		_, err := Run(r, c.files, Options{Reports: &out, Failures: log.Default(), Scope: &scope})
		require.NoError(t, err)
		require.Equal(t, c.want, out.String())
	}

	_, err = Run(r, []string{"a.go"}, Options{Reports: io.Discard, Failures: log.Default(), Scope: &design.Scope{}})
	require.EqualError(t, err, "Criteria.List: Document.List: empty scope")
}
