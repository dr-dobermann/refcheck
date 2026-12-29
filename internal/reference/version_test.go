package reference

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestVersion_SRD003_T4(t *testing.T) {
	want := []string{"ADR-1 [version]"}
	editions := []string{"v2", "v.2", "V2", "V.2", "v. 2", "v 2", "V.\t 2", "v.2.10", "v.2x", "**v**.2", "v.**2**", "`v.` `2`", "_v.2_", "[v.2](x.md)"}

	for _, gap := range []string{
		" ", ", ", ",", " (", ", (", ": ", ":", "; ", " and ", " - ", " – ", " — ", "—", "/", " / ", "** ", "](x.md) ", "` (**", "\n// ", ",\n// (",
	} {
		for _, edition := range editions {
			for _, rest := range []string{"", ", §9", " (§9)", ") and v.3"} {
				src := "ADR-1" + gap + edition + rest
				assert.Equal(t, want, find(t, src), src)
			}
		}
	}

	checkAll(t, map[string][]string{
		"ADR-1 [version]": {"ADR-1 (v.2, §1)", "ADR-1 (v.2 §1)", "**ADR-1** V.2"},
		"ADR-1": {
			"ADR-1 value", "ADR-1 v.x", "ADR-1 v", "ADR-1 v.", "ADR-1 v..2", "ADR-1 version 2, §9", "ADR-1 is v.2", "ADR-1) v.2", "ADR-1. v.2",
			"ADR-1\nv2 := 3", "ADR-1,\nv.2", "ADR-1 (\nv.2", "// ADR-1 v.\n// 2", "// ADR-1\n// - v.2", "/* ADR-1 */ v2 := 3", "ADR-1 // v2",
		},
		"ADR-1, §3":                   {"ADR-1, §3 v.2", "ADR-1, §3, v.2", "ADR-1, §3 (v.2)"},
		"ADR-1 | ADR-2 [version]":     {"ADR-1, ADR-2 v.2"},
		"ADR-1 [missing comma]":       {"ADR-1 (§1, v.2)"},
		"ADR-1 [version] | ADR-2, §1": {"ADR-1 v.2; ADR-2, §1"},
	})
}
