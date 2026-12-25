package godecl

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Every line ends with the expected name after "//=" or stands before a line
// that does. Other lines have no declaration; empty lines are not checked.
const source = `// Package store keeps things. //=package store
//=package store
package store //=package store

import "fmt" // import

import (
	// in a group
	"os"
)

// floating

// Retry tries. //=func Retry
// More. //=func Retry
func Retry() { //=func Retry
	const inner = 1 //=func Retry
	fmt.Println(os.Args) //=func Retry
} //=func Retry
// right after a function

func (s *Store[K, V]) Keep() {} //=func (Store) Keep
func (Store2[K]) Keep() {} //=func (Store2) Keep
func ((*Plain)) Keep() {} //=func (Plain) Keep
func (Plain) Lose() {} //=func (Plain) Lose

// Entry is one. //=type Entry
type Entry struct { //=type Entry
	field int //=type Entry
} //=type Entry

const Limit = 3 //=const Limit
var a, b = 1, 2 //=var a, b

// The group. //=const First, …
const ( //=const First, …
	// First is one. //=const First
	First = iota //=const First
	//=const First, …

	Second, Third = 1, //=const Second, Third
		2 //=const Second, Third

	// loose //=const First, …
) //=const First, …

type ( //=type One, …
	One int //=type One
	// Two is two. //=type Two
	Two struct { //=type Two
		x int //=type Two
	} //=type Two
) //=type One, …

var () // empty

// the end
`

func TestName_SRD001_T10(t *testing.T) {
	for _, src := range []string{source, strings.ReplaceAll(source, "\n", "\r\n"), "//line other.go:500\n" + source} {
		file := Parse([]byte(src))
		found := 0

		for i, line := range strings.Split(src, "\n") {
			_, want, marked := strings.Cut(strings.TrimSpace(line), "//=")
			if marked {
				found++
			}

			// The directive is a part of the doc comment of the package.
			if strings.HasPrefix(line, "//line") {
				want = "package store"
			}

			if strings.TrimSpace(line) == "" {
				continue
			}

			name, err := file.Name(i + 1)
			require.NoError(t, err)
			assert.Equal(t, want, name, "%d: %s", i+1, line)
		}

		assert.Equal(t, 35, found)
	}
}

func TestNoNames_SRD001_T10(t *testing.T) {
	for _, src := range []string{"", "not Go", "package store\n\nfunc Retry() {\n"} {
		name, err := Parse([]byte(src)).Name(1)
		require.NoError(t, err)
		assert.Empty(t, name, src)
	}
}

func TestInvalidParameters_SRD001_T9(t *testing.T) {
	var none *File

	_, err := none.Name(1)
	assert.EqualError(t, err, "File.Name: nil file")
	_, err = Parse(nil).Name(0)
	assert.EqualError(t, err, "File.Name: invalid line 0")
}
