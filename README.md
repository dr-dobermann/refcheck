# refcheck

[![check](https://github.com/dr-dobermann/refcheck/actions/workflows/check.yml/badge.svg?branch=master)](https://github.com/dr-dobermann/refcheck/actions/workflows/check.yml)
[![Go version](https://img.shields.io/github/go-mod/go-version/dr-dobermann/refcheck)](go.mod)
[![Go Reference](https://pkg.go.dev/badge/github.com/dr-dobermann/refcheck.svg)](https://pkg.go.dev/github.com/dr-dobermann/refcheck)
[![License](https://img.shields.io/github/license/dr-dobermann/refcheck)](LICENSE)

Code often says why it is written so: `// ADR-07.02, §3.1, item 4`. The document
changes, the code does not, and nobody notices.

`refcheck` finds the references to a design document (SAD or ADR) in any text
file: code, configuration, data, other documents. It reports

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

Adapt the variables at the start of the script. The last four are
[pathspecs](https://git-scm.com/docs/gitglossary#Documentation/gitglossary.txt-pathspec)
of git:

| Variable | Default | Meaning |
| :--- | :--- | :--- |
| `id_form` | `(?:SAD\|ADR)-[0-9]+(?:\.[0-9]+)*` | The [form](#forms-of-numbers) of a document identifier |
| `section_form` | `[0-9]+[a-z]?(?:\.[0-9]+[a-z]?)*` | The form of a section number |
| `docs` | `docs/design` | The directory with the documents |
| `not_docs` | `:!docs/design/ru` | Files in it that are no documents, such as translations |
| `code` | everything except `docs` and Markdown | Files that are searched for references |
| `living` | nothing | Documents whose references are checked together with the code |

Put the documents that are still edited into `living`, for example
`living=("$docs/ADR-*.md")`, and leave out those that are written for one change,
such as an SRD. A changed document does not report its own title.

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
refcheck [-v] [-id <form>] [-section <form>] [-old <file>] [-new <file>]
         [-unreferenced <scope>] [--] [<file>...]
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

### Points without a reference

`-unreferenced` prints, after the reports, the points of the new version that no
file refers to. So you see which rules have no test, for example:

```sh
refcheck -unreferenced '§1, rows' -new docs/ADR-01.md tests/*.go
```

```text
ADR-01, §1, row R-2: no reference
```

The scope is `sections`, `items`, `rows` or `points`, which means all three. A
section before it limits the list to the points inside: `§1, rows`,
`Appendix A.2, items`. A reference to a section does not count for the points
inside it. Points with a repeated number or name are listed too: no reference can name
them. The list does not change the exit code. If a file could not be checked,
there is no list. A scope without a single such point, such as `§1, items` for a
section without items, is an error with the exit code 2, and no file is checked.

## References

| Reference | Names |
| :--- | :--- |
| `ADR-07.02` | The whole document |
| `ADR-07.02, §3.1` | A section, with everything inside |
| `ADR-07.02, §2.13b.1e` | A section whose number has letters |
| `ADR-07.02, Appendix A.2` | A section of an appendix |
| `ADR-07.02, §3.1, item 4` | An item of a numbered list |
| `ADR-07.02, §3.1, items 1, 2 and 4` | Several items |
| `ADR-07.02, §3.2, row Gate G0` | A row of a table, by the text of its first cell |
| `ADR-07.02, §3.1, item 4; §3.3 and §5` | Several points of one document |

* A reference has no version, in code and between documents alike: it follows
  the document as it is now. `ADR-07.02 v.3`, `ADR-07.02 (v3)` and
  `ADR-07.02: V. 3` are errors.
* A range such as `§3.1-3.4` is not allowed: name every point.
* Only a comma, `;` or `and` joins a point to the text before it. A space alone,
  a parenthesis, a colon, a dash or a slash is an error: `ADR-07.02 §3.1`,
  `ADR-07.02 (§3.1)`, `§3.1 (item 4)`.
* Marks of Markdown are ignored: `` **ADR-07.02**, §3.2, row `Gate G0` ``. An
  identifier between `_` is not found.
* A slash is not allowed either: write `§2.2 and §2.3`, not `§2.2/§2.3`.
* An appendix has a letter: `Appendix A`, not `Appendix 1`.
* An item or a row needs its section right before it: `§3.1, item 4`, not
  `item 4`. An item inside another item cannot be named.
* What is attached to a number is an error, not an explanation: `§2.13zz`,
  `item 1b`. So is `§` without a number. The script also reports a letter
  attached to an identifier: `ADR-07.02x`.
* A reference may continue on the next line of a comment.
* Text after a reference is an explanation and is ignored.

## Requirements for documents

refcheck reads documents of one format. A document that does not follow it cannot
be referred to correctly.

| Part | Required | Not recognised |
| :--- | :--- | :--- |
| Title, the first heading | `# ADR-07.02: Rules`: an identifier without marks or HTML before it, and a colon right after it | `# ADR-07.02 Rules`, `# ADR-07.02 - Rules`, `# Design ADR-07.02: Rules`, `# **ADR-07.02**: Rules` and `# <a name="rules"></a>ADR-07.02: Rules` (the script does not find them) |
| Section | `## 3. Rules`, `### 3.1. Registry`, `### 3.1a. Marks`: a number, a period, a space and a name | `## 3) Rules`, `## §3 Rules`, `## 3: Rules`, `## Section 3`, `**3. Rules**` |
| Appendix | `## Appendix A. Fields`, `### A.1. Types` | `## Appendix 1. Fields` |
| Item | An item of a numbered list right in the section | An item of a bulleted or a nested list |
| Table row | A row under the header of a table right in the section, with a text in its first cell | The header, a row with an empty first cell, a table inside a list or a quote |

* A section number is used once in a document. `§3.1` and `§3.1a` are two
  different sections.
* A section has one numbered list, so that its numbers do not repeat.
* The names of rows do not repeat within a section.
* A heading without a number is allowed, but it cannot be named.
* A heading that starts with a number is always a section, also without the
  period: `## 3 steps` is section 3. Start such a heading with a word.
* The number of an item is the one that a reader sees: a list written as `1.`,
  `1.` has the items 1 and 2.
* The level of a heading (`##`, `###`) decides which section contains it.
* The file has no metadata block (`---`) before the title.

The exact rules and the known limits are in
[SRD-001](docs/design/SRD-001-documents-and-references.md),
[SRD-002](docs/design/SRD-002-forms-of-numbers.md), which adds letters and forms,
and [SRD-003](docs/design/SRD-003-references-between-documents.md), which adds
marks of Markdown and references between documents.

### Forms of numbers

If your documents have other identifiers or numbers, set their forms in the
script (`id_form`, `section_form`) or with the options `-id` and `-section`. A
form is a regular expression that holds for documents and references alike:

```sh
id_form='RFC-[0-9]+'                      # RFC-12
section_form='[0-9]+(?:\.[0-9]+)*'        # no letters
```

It describes the whole text, without `^`, `$` and spaces, in the syntax that Go
and PCRE share; write a digit as `[0-9]`. A form that is invalid or fits an empty
text is refused with the exit code 2. `refcheck -id <form> -section <form>` without
a document checks only the forms.

An identifier should start with a letter or a digit: a character such as `*` or
`#` at its start can be read as a mark of Markdown.

## Development

```sh
make tools    # installs the linter and the coverage check
make check    # everything that CI runs
```
