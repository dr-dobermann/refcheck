// Package repo reads the files of a git repository that are to be checked
// (SRD-001, FR-1 and FR-2).
package repo

import (
	"bytes"
	"errors"
	"io"
	"io/fs"
	"os"
	"path"
	"strings"
)

// headSize is the size of the beginning of a file in which a NUL byte makes
// the file binary.
const headSize = 8000

// File is a file of the repository.
type File struct {
	// Path is the path from the root of the repository, with slashes.
	Path string
	// Content is the whole content.
	Content []byte
}

// Files are the files to check, each list in the order of paths.
type Files struct {
	// Documents are the Markdown files under the documents directory. Not
	// every one of them has to be a design document.
	Documents []File
	// Code are the files outside the documents directory, without Markdown and
	// binary files.
	Code []File
}

// Load reads the configuration and the files of the repository that contains
// the directory.
func Load(dir string) (*Files, error) {
	if dir == "" {
		return nil, errors.New("Load: empty dir")
	}

	top, err := gitRoot(dir)
	if err != nil {
		return nil, err
	}

	root, err := os.OpenRoot(top)
	if err != nil {
		return nil, err
	}

	defer func() { _ = root.Close() }()

	c, err := readConfig(root)
	if err != nil {
		return nil, err
	}

	paths, err := gitFiles(top, c.Exclude)
	if err != nil {
		return nil, err
	}

	files := &Files{}

	for _, p := range paths {
		if err := files.add(root, c.Documents, p); err != nil {
			return nil, err
		}
	}

	return files, nil
}

// add reads the file and adds it to the list it belongs to, if any.
func (f *Files) add(root *os.Root, documents, name string) error {
	inDocuments := strings.HasPrefix(name, documents+"/")
	if inDocuments != (path.Ext(name) == ".md") {
		return nil
	}

	if regular, err := isRegular(root, name); err != nil || !regular {
		return err
	}

	if inDocuments {
		content, err := root.ReadFile(name)
		f.Documents = append(f.Documents, File{Path: name, Content: content})

		return err
	}

	file, err := root.Open(name)
	if err != nil {
		return err
	}

	defer func() { _ = file.Close() }()

	content, ok, err := readText(file)
	if ok {
		f.Code = append(f.Code, File{Path: name, Content: content})
	}

	return err
}

// isRegular tells whether the path names a file of the working copy. Git also
// lists deleted files, symbolic links, the directories of other repositories
// and the tracked files of a directory that has become a link.
func isRegular(root *os.Root, name string) (bool, error) {
	for i, c := range name {
		if c != '/' {
			continue
		}

		info, err := root.Lstat(name[:i])
		if err != nil || !info.IsDir() {
			return false, unlessMissing(err)
		}
	}

	info, err := root.Lstat(name)
	if err != nil {
		return false, unlessMissing(err)
	}

	return info.Mode().IsRegular(), nil
}

// unlessMissing returns the error unless it says that there is no such file.
func unlessMissing(err error) error {
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}

	return err
}

// readText reads the content of a file. It returns false for a binary file, of
// which it reads the beginning only.
func readText(r io.Reader) ([]byte, bool, error) {
	head, err := io.ReadAll(io.LimitReader(r, headSize))
	if err != nil {
		return nil, false, err
	}

	if bytes.IndexByte(head, 0) >= 0 {
		return nil, false, nil
	}

	rest, err := io.ReadAll(r)
	if err != nil {
		return nil, false, err
	}

	return append(head, rest...), true, nil
}
