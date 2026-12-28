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

	list, err := r.List(scope)
	require.NoError(t, err)

	var out, failures strings.Builder

	_, err = Run(r, []string{"absent.go"}, Options{Reports: &out, Failures: log.New(&failures, "", 0), List: list})
	require.NoError(t, err)
	require.Empty(t, out.String())
	require.Contains(t, failures.String(), "are not listed: 1 of 1 files could not be checked\n")

	_, err = Run(r, nil, Options{Reports: &failingWriter{}, Failures: log.New(io.Discard, "", 0), List: list})
	require.Error(t, err)
}
