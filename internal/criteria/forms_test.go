package criteria

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMessages_SRD002_T4(t *testing.T) {
	const doc = "# ADR-1: A\n\n## 2.13 B\n\n1. One.\n\n## 2.13b C\n\n#### 2.13b.1e D\n"

	for code, want := range map[string]string{
		"ADR-1, §2.13zz":               `ADR-1, §2.13z: a letter, a digit or "_" is attached to the number`,
		"ADR-1, §2.13, item 1b":        `ADR-1, §2.13, item 1: a letter, a digit or "_" is attached to the number`,
		"ADR-1, §2.13, item 1.6":       "ADR-1, §2.13, item 1: a nested item cannot be named, refer to this one",
		"ADR-1, §2.13/§9.9":            `ADR-1, §2.13: a slash is not allowed, name every point with a comma or "and"`,
		"ADR-1, §abc":                  `ADR-1: a section number is required right after "§"`,
		"ADR-1, item 1":                "ADR-1: a section is required right before an item or a row",
		"ADR-1, §2.13, item 1; item 2": "ADR-1, §2.13, item 1: a section is required right before an item or a row",
		"ADR-1, §2.13b-§2.13d":         "ADR-1, §2.13b: a range is not allowed, name every point",
		"ADR-1, §2.13b.1f":             "ADR-1, §2.13b.1f: no such section",
	} {
		assert.Equal(t, []string{want}, messages(t, code, "", doc), code)
	}

	assert.Empty(t, messages(t, "ADR-1, §2.13b.1e and §2.13b; §2.13, item 1", "", doc))
}
