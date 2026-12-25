# refcheck

[![check](https://github.com/dr-dobermann/refcheck/actions/workflows/check.yml/badge.svg?branch=master)](https://github.com/dr-dobermann/refcheck/actions/workflows/check.yml)
[![Go version](https://img.shields.io/github/go-mod/go-version/dr-dobermann/refcheck)](go.mod)
[![Go Reference](https://pkg.go.dev/badge/github.com/dr-dobermann/refcheck.svg)](https://pkg.go.dev/github.com/dr-dobermann/refcheck)
[![License](https://img.shields.io/github/license/dr-dobermann/refcheck)](LICENSE)

Code often says why it is written so: `// ADR-07.02, §3.1, item 4`. The document
changes, the code does not, and nobody notices.

`refcheck` finds the references to a design document (SAD or ADR) in any text
file: code, configuration, data. It reports

* wrong references: to a section, an item or a row that does not exist;
* every changed or removed point of the document, its old and new text, and the
  places that refer to it.

What to do with these places is up to you: the utility changes nothing.

## Installation

```sh
go install github.com/dr-dobermann/refcheck/cmd/refcheck@latest
```

Then copy [scripts/refcheck.sh](scripts/refcheck.sh) into your repository. The
utility knows nothing of git: it compares two files. The script finds the
documents and the code and starts the utility for every document. It needs bash
4.4 or newer and git 2.31 or newer, built with PCRE.

## Check of a repository

```sh
scripts/refcheck.sh                # compares with the branch master
scripts/refcheck.sh origin/main    # compares with another branch
```

The old version of a document is the one of the common ancestor with the main
branch, the new one is in the working copy, committed or not. In CI fetch the
whole history (`fetch-depth: 0` for `actions/checkout`).

Adapt the variables at the start of the script. They are
[pathspecs](https://git-scm.com/docs/gitglossary#Documentation/gitglossary.txt-pathspec)
of git:

| Variable | Default | Meaning |
| :--- | :--- | :--- |
| `docs` | `docs/design` | The directory with the documents |
| `not_docs` | `:!docs/design/ru` | Files in it that are no documents, such as translations |
| `code` | everything except `docs` and Markdown | Files that are searched for references |

In this repository `code` also leaves out `*_test.go`: they are full of invented
identifiers. Remove this exclusion if your tests refer to real documents.
Exclude other files only for a reason, for example generated code that repeats
the comments of its source:

```sh
# Generated from api/*.proto, which is checked.
code=(. ":!$docs" ':!*.md' ':!*.pb.go')
```

## Check of one document

```text
refcheck [-v] [-old <file>] [-new <file>] [--] [<file>...]
```

At least one version is required. With `-new` only, the references are checked.
With `-old` only, the document is removed and every reference to it is wrong.
With both, the changed and removed points are printed too:

```text
retry.go:7: ADR-01: a reference must not contain a version
retry.go:7: ADR-01, §2: no such section

ADR-01, §1, item 2: changed
- Retry at most 3 times.
+ Retry at most 5 times.
  retry.go:3  const Limit
  retry.go:7  func Pause

ADR-01, §2: removed
- ## 2. Log
-
- Every retry is logged.
  retry.go:7  func Pause
```

For Go files the name of the declaration follows the line number.

Every file with findings has its own report, which ends with an empty line and
is enough to correct that file. A file without findings is not mentioned; with
`-v` it is, and the last line counts the files:

```text
config.yaml: nothing to report
Files: 3 processed, 1 with findings (1 with wrong references), 1 failed
```

A file that cannot be read is named on stderr and does not stop the others.

| Exit code | Meaning |
| :--- | :--- |
| 0 | No wrong references. Changed points do not count as an error. |
| 1 | There are wrong references. |
| 2 | Something could not be checked, whatever else is found: a wrong argument, a file that cannot be read. |

## References

| Reference | Names |
| :--- | :--- |
| `ADR-07.02` | The whole document |
| `ADR-07.02, §3.1` | A section, with everything inside |
| `ADR-07.02, Appendix A.2` | A section of an appendix |
| `ADR-07.02, §3.1, item 4` | An item of a numbered list |
| `ADR-07.02, §3.1, items 1, 2 and 4` | Several items |
| `ADR-07.02, §3.2, row Gate G0` | A row of a table, by the text of its first cell |
| `ADR-07.02, §3.1, item 4; §3.3 and §5` | Several points of one document |

* A reference has no version: the code follows the document as it is now.
* A range such as `§3.1-3.4` is not allowed: name every point.
* A reference may continue on the next line of a comment.
* Text after a reference is an explanation and is ignored.

## Documents

A document is a Markdown file whose first heading starts with an identifier and
a colon: `# ADR-07.02: Rules`. Its points are headings with a number
(`### 3.1. Registry`, `## Appendix A. Fields`), items of numbered lists and rows
of tables. Give such a file no metadata block (`---`) at the start.

The exact rules and the known limits are in
[SRD-001](docs/design/SRD-001-documents-and-references.md).

## Development

```sh
make tools    # installs the linter and the coverage check
make check    # everything that CI runs
```
