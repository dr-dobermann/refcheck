package repo

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io/fs"
	"os"
)

// configFile is the name of the configuration in the root of the repository.
const configFile = ".refcheck.json"

// config is the configuration (SRD-001, §3.1).
type config struct {
	Documents string   `json:"documents"`
	Exclude   []string `json:"exclude"`
}

// readConfig reads the configuration of the repository. Without the file the
// defaults apply.
func readConfig(root *os.Root) (config, error) {
	src, err := root.ReadFile(configFile)
	if errors.Is(err, fs.ErrNotExist) {
		src, err = []byte("{}"), nil
	}

	if err != nil {
		return config{}, err
	}

	return parseConfig(src)
}

// parseConfig parses the configuration and checks its values.
func parseConfig(src []byte) (config, error) {
	c := config{Documents: "docs/design", Exclude: []string{}}

	err := json.Unmarshal(src, &c, json.RejectUnknownMembers(true))
	if err != nil {
		return config{}, fmt.Errorf("%s: %s%w", configFile, key(err), err)
	}

	if !isPath(c.Documents) {
		return config{}, pathError("documents", c.Documents)
	}

	// The parser turns null into nil, which is not an array.
	if c.Exclude == nil {
		return config{}, fmt.Errorf("%s: exclude: null is not an array", configFile)
	}

	for _, pattern := range c.Exclude {
		if !isPath(pattern) {
			return config{}, pathError("exclude", pattern)
		}
	}

	return c, nil
}

// key returns the key at which the parser has failed, with a colon, or nothing
// if the problem is not in the value of a key.
func key(err error) string {
	var pointer jsontext.Pointer

	if e, ok := errors.AsType[*json.SemanticError](err); ok {
		pointer = e.JSONPointer
	} else if e, ok := errors.AsType[*jsontext.SyntacticError](err); ok {
		pointer = e.JSONPointer
	}

	for token := range pointer.Tokens() {
		return token + ": "
	}

	return ""
}

// isPath tells whether git reads the path or the pattern as it is written. It
// takes "./docs" and "/docs" without an error, and they match nothing.
func isPath(s string) bool {
	return s != "." && fs.ValidPath(s)
}

func pathError(name, value string) error {
	return fmt.Errorf(
		"%s: %s: %q is not a path from the root of the repository, such as docs/design",
		configFile, name, value)
}
