package repo

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"
)

// foreign are the environment variables that point git to another repository or
// change the meaning of a pattern. Git itself sets some of them for its hooks.
var foreign = []string{
	"GIT_DIR", "GIT_WORK_TREE", "GIT_COMMON_DIR", "GIT_INDEX_FILE",
	"GIT_LITERAL_PATHSPECS", "GIT_ICASE_PATHSPECS",
}

// git runs git in the directory and returns its output. A warning is an error:
// git succeeds without the files of a directory that it cannot open.
func git(dir string, args ...string) ([]byte, error) {
	//nolint:gosec // No shell is involved, and the command only reads.
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = slices.DeleteFunc(os.Environ(), func(v string) bool {
		name, _, _ := strings.Cut(v, "=")

		return slices.Contains(foreign, name)
	})

	var out, messages bytes.Buffer

	cmd.Stdout, cmd.Stderr = &out, &messages
	err := cmd.Run()

	if messages.Len() > 0 {
		return nil, fmt.Errorf("git %s: %s", args[0], bytes.TrimSpace(messages.Bytes()))
	}

	if err != nil {
		return nil, fmt.Errorf("git %s: %w", args[0], err)
	}

	return out.Bytes(), nil
}

// gitRoot returns the root of the repository that contains the directory.
func gitRoot(dir string) (string, error) {
	out, err := git(dir, "rev-parse", "--show-toplevel")

	return strings.TrimSuffix(string(out), "\n"), err
}

// gitFiles returns the tracked and the new files of the repository that no
// pattern excludes, in the order of paths. Some of them may be deleted.
func gitFiles(root string, exclude []string) ([]string, error) {
	args := slices.Grow([]string{
		"ls-files", "-z", "--cached", "--others", "--exclude-standard", "--",
	}, len(exclude))
	for _, pattern := range exclude {
		args = append(args, ":(top,exclude,glob)"+pattern)
	}

	out, err := git(root, args...)
	if err != nil {
		return nil, err
	}

	paths := strings.FieldsFunc(string(out), func(r rune) bool { return r == 0 })
	slices.Sort(paths)

	// Git names a file in a merge conflict once for every version of it.
	return slices.Compact(paths), nil
}
