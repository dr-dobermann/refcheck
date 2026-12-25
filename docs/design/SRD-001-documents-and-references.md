# SRD-001: The Utility refcheck and Its Script

| Field | Value |
|---|---|
| Document ID | SRD-001 |
| Status | Accepted |
| Version | v.2.0 |
| Date | 2026-12-25 |
| Owner | Ruslan Gabitov |
| Implements | SAD-001 v.2.0 |

---

## 1. Context

This document lands SAD-001 v.2.0 as a whole: the model of a document, the grammar of a reference, the comparison of two versions, the command and the script.

The first consumer is the repository `idp`. Its 51 files in the documents directory without translations, parsed with the library of §4.1, contain:

| Fact | Count | Consequence |
| :--- | :--- | :--- |
| Sections with a number, appendices included | 454 | The heading forms of §3.2, item 2 cover every heading except one, `Trust Boundary Matrix`, which has no number. |
| Items of top-level numbered lists | 492 | |
| Table rows | 1607 | |
| Row names with a space, comma or semicolon | 421 | The end of a row name cannot be found by punctuation (FR-6). |
| Repeated item numbers / row names within a section | 7 / 38 | The ambiguity rule is needed in practice. |
| Rows with an empty first cell | 20 | Such rows have no name. |

The Go code of its branch `feat/srd-003-approvals` has 172 mentions of `SAD` and `ADR` identifiers, all of them with a version. Under SAD-001 v.2.0, §3.1, item 4 those are errors, and an erroneous reference is not resolved (§3.3, item 4), so `idp` has to rewrite them before the utility can show what a change affects.

---

## 2. Requirements

### 2.1. Functional

* **FR-1. Input.** `refcheck [-v] [-old <file>] [-new <file>] [--] [<code file>...]`: the old and the new version of one document and the code files. Both versions: wrong references and affected places are reported. `-new` only: wrong references. `-old` only: the document is removed, every reference to it is wrong, and no points are reported. No code files is valid input without output, but the versions are still read. Errors: neither version, a version given twice, an empty path, a version that cannot be read or is not a document (§3.2, item 1), versions with different identifiers. After such an error no code file is checked, since there is nothing to check it against. The options stand before the files: what follows the first file or `--` is a file, whatever it starts with.
* **FR-2. Code files.** Every given file is read as text, whatever its name, in the order of the arguments; a file given twice is checked twice. A path is printed as it was given. The files are checked independently (SAD-001 v.2.0, §3.4): one that cannot be read, a directory included, is reported and does not stop the others. The content and the report of only one file are held in memory at a time.
* **FR-3. Points.** A document is parsed into points by the rules of §3.2.
* **FR-4. Grammar.** References are found in code files by the grammar of §3.3. The problems of form are listed in §3.3, item 3. References to other documents than the given one are ignored, with their problems.
* **FR-5. Continuation.** A line break inside a reference, together with the indentation of the next line and the longest comment marker it starts with, if any, counts as one space. If the next line starts with no marker, it may be code, so text after such a break that looks like a problem of form (§3.3, item 3) is none: the reference ends before it and is resolved as usual. A line that is empty, or has nothing but spaces and one comment marker, ends the reference. The markers are `///`, `//!`, `//`, `/**`, `/*`, `*`, `#`, `--`, `;`, `%` and `<!--`.
* **FR-6. Resolution.** Every well-formed reference is resolved in the new version: the document exists, the section exists and its number is unique in the document, and the item or row exists and is unique in the section. The conditions are checked in this order, and only the first one that fails is reported: for an item of a section that is missing or repeated, that is the section. A row name is the longest name of the section's rows, in the old and the new version together, that the text after `row` starts with, not followed by a letter or a digit: `row Gate G0` keeps naming the row `Gate G0` after its removal and does not become `row Gate`.
* **FR-7. Changes.** The versions are compared by §3.4. Every changed or removed point that affects at least one reference (SAD-001 v.2.0, §3.2, item 5) is reported with its old and new own text and the affected references, for every file on its own. A reference to the whole document is reported once in its file, not at every point. A reference with a problem of form is not affected by anything (SAD-001 v.2.0, §3.2, item 6); a reference to a removed point is both wrong and affected.
* **FR-8. Declaration.** For a file with the ending `.go` the place of a reference includes the declaration of §3.5. A file that Go cannot parse gets no declarations and is not an error.
* **FR-9. Output.** The output has the form of §5 and follows SAD-001 v.2.0, §3.4. The report of a file is written as a whole, right after the check of the file. A file without wrong and without affected references is not mentioned; with `-v` it gets a line of its own, and the last line of the output counts the files. The exit code is 2 if the utility could not do all its work (an error of FR-1, a code file that cannot be read, output that cannot be written), otherwise 1 with wrong references and 0 without them. Affected places have no influence on the exit code. The reasons for the code 2 go to stderr, everything else to stdout. If the output cannot be written, the utility stops. Wrong arguments are explained together with the help. `-h` prints the help to stdout with the code 0, and the arguments after it are not looked at. If the reader of the output closes the pipe, the signal SIGPIPE ends the utility, as it ends other programs.
* **FR-10. Script.** `scripts/refcheck.sh [<main branch>]`, by default `master`, follows §3.6.

### 2.2. Non-functional

* **NFR-1.** The utility and the script write nothing to the repository and do not use the network. The utility starts no program.
* **NFR-2.** Two runs over the same files print the same bytes.
* **NFR-3.** A run of the script over `idp` takes less than 2 seconds on a developer's computer.
* **NFR-4.** Every exported function checks all its parameters and rejects a value that its contract forbids, such as a nil function or an empty path, with an error that names the function and the parameter. Empty file content is a valid value.
* **NFR-5.** The coverage of every function added by this work is at least 80 %.

---

## 3. Models

### 3.1. Terms

A **version** of a document is a file given with `-old` or `-new`. A **place** is a point named in a reference. A reference without a place names the whole document.

### 3.2. Points of a Document

1. The first heading of the file gives the identifier: an `id` of §3.3 followed by a colon. It is not a section. The prefixes are those of SAD-001 v.2.0, §3.1, item 1: a file that starts with `SRD-001:` is not a document, and a mention of `SRD-001` in code is not a reference.
2. A heading is a section if its text starts with one of these forms, followed by an optional period and by a space or the end of the text:

   | Form | Example of a heading | Notation |
   | :--- | :--- | :--- |
   | Digits separated by periods | `### 3.1. Rule Registry` | `§3.1` |
   | `Appendix` and a letter | `## Appendix A. Fields` | `Appendix A` |
   | A letter and digits separated by periods | `### A.2. Manifest` | `Appendix A.2` |

3. A section ends before the next heading of the same or a higher level, with or without a number. The fewer `#` a heading has, the higher is its level. A heading without a number starts no section: its content belongs to the innermost section that this heading does not end, or to no section if there is none: after `## 1. A` and `## Notes`, the items under `Notes` are not points.
4. An item is an element of a numbered list that stands directly in the document, not inside a list, a quote or any other block. Its number is the one a reader sees in the rendered document: the number of the first element plus the offset, whatever numbers the source has.
5. A row is a row of the body of a table that stands directly in the document in the same sense; the header is not a row. Its name is the text of the first cell as rendered: the text of a link, the content of a code span, nothing for an HTML tag. Every run of spaces becomes one U+0020, and the spaces at both ends are removed. A row with an empty name has no name.
6. An item or a row belongs to the innermost section around it. Items and rows outside every section are not points.
7. Repeated section numbers, item numbers and row names are kept and marked as ambiguous.

### 3.3. Grammar of a Reference

The text is taken after the replacement of line breaks by FR-5. A space is U+0020 or a tab, here and in §3.2. `ws` is one or more spaces, `sp` is any number of spaces, `letter` is one of `A`–`Z`. Words are matched in the case written here: `adr-01` is not an identifier. `\u00a7`, the JSON escape of `§`, is read as `§`.

```ebnf
reference = id , [ "," , sp , place , { separator , place } ] ;
id        = ( "SAD" | "ADR" ) , "-" , number ;
place     = section , [ "," , sp , ( items | row ) ] ;
section   = "§" , number | "Appendix" , ws , letter , { "." , digits } ;
items     = "item" , ws , digits
          | "items" , ws , digits , { "," , sp , digits } , [ [ "," ] , ws , "and" , ws , digits ] ;
row       = "row" , ws , name ;  (* a name of the section's rows, FR-6 *)
separator = "," , sp | ";" , sp | [ "," ] , ws , "and" , ws ;
number    = digits , { "." , digits } ;
```

1. An identifier is not a reference if a letter, a digit, `-` or `_` stands right before or right after it: `SAD-001-references.md` is a file name.
2. A period that no digit follows is punctuation, not a part of a number.
3. Parsing takes the longest reference. The rest of the text is an explanation, with these exceptions, which are problems of form:

   | Text | Problem |
   | :--- | :--- |
   | Right after the identifier: an optional comma, spaces, an optional `(`, then `v`, an optional period and a digit, whatever follows it, as in `v.2`, `v.1.1`, `(v2` | Version |
   | `-` or `–`, then an optional `§` and a digit, after a section or an item number. Spaces may stand on both sides of the dash, but then only with `§`: in `§3 - 4 attempts` the text after the dash is an explanation | Range |
   | A comma or `and`, then a digit, after `item` with a number, as in `item 1, 2` and `item 1 and 2`, or after the last number of a list with `and`, as in `items 1 and 2, 3` | Item list |
   | `§` or `Appendix` and a letter after the identifier and spaces, without a comma | Missing comma |

4. A reference with problems of form gives the one that stands first in the text and is not resolved.
5. A place with several items gives one reference per item. A reference keeps the line of its identifier.

### 3.4. Own Text and Comparison

1. The document is divided into blocks: the elements that stand directly in it (headings, paragraphs, lists, tables, code). A block is the source text from its start to the start of the next block. A list that has points is divided into its items in the same way, and a table that has points into its header and its rows.
2. The own text of an item or a row is its source text; for an item, without the number at its start.
3. The own text of a section is made of its heading and the blocks up to its end (§3.2, item 3), in the order of the source, where each point is replaced by a line with its notation inside the section: `[§3.1]`, `[item 4]`, `[row STRUCT-KIND]`.
4. Two own texts are equal if they are equal after these steps, in this order:
   1. The line under the header of a table (`| :--- | ---: |`) is removed.
   2. A version after an identifier (§3.3, item 3) is removed with all its digits and the periods between them, and with the comma and the spaces before it. A `(` right before its `v` is removed too, together with the `)` right after the version.
   3. Every run of spaces, tabs and line breaks becomes one space, and those at both ends are removed.
5. A place that is a point in one version and ambiguous in the other is not compared. If it is ambiguous in the new version, a reference to it is wrong by FR-6.
6. The whole document is changed if any of its points is changed or removed, or if the new version has a section that the old one does not have.

### 3.5. Declaration of a Go Reference

The line of the identifier decides. The declaration is the top-level one whose lines, its doc comment included, contain that line:

| Where the line is | Notation |
| :--- | :--- |
| Function | `func Retry` |
| Method | `func (Store) Retry`: the name of the receiver type without `*` and type parameters |
| `type`, `const` or `var` | `type Entry`, `const Limit`; several names of one line are separated by a comma: `var a, b` |
| Inside a group in parentheses, at one of its declarations or at the doc comment of that declaration | That declaration, as above |
| The doc comment of a group, or a line of the group at none of its declarations | The word and the first name with an ellipsis: `const Limit, …` |
| Doc comment of the package or the line `package` | `package store` |
| Anywhere else, such as a comment between two declarations | None |

### 3.6. Script

The script works in the root of the repository, wherever it is started, so every printed path is relative to the root.

1. The variables at the start of the script are what a repository adapts, as pathspecs of git:

   | Variable | Default | Meaning |
   | :--- | :--- | :--- |
   | `docs` | `docs/design` | The documents directory. |
   | `not_docs` | `:!docs/design/ru` | Files in it that are no documents, such as translations. |
   | `code` | `.`, `:!docs/design`, `:!*.md` | Files that are searched for references: everything except Markdown, where references carry versions (SAD-001 v.2.0, §3.1, item 4). |

   A repository adds an exclusion with its reason in a comment: files with invented identifiers (in the repository of the utility `*_test.go`), generated files. The default has no list of formats: of the 223 references in `idp`, 46 stand outside Go files, and a list would lose such places without a word.
2. The old versions are taken from the common ancestor of `HEAD` and the main branch, the new ones from the working copy: files that git tracks and files that it neither tracks nor ignores. If the ancestor has no documents directory, there are no old versions.
3. The identifier of a document is taken from its first line that starts with `#`; a `.md` file without an `id` of §3.3 and a colon there is not a document and is skipped. Versions are matched by the identifier. Two new documents with one identifier are reported to stderr, the references to it are not checked, the other documents are, and the code is at least 2 (SAD-001 v.2.0, §3.4, item 6). Two old documents with one identifier give no old version, and stderr says so: which of them a reference meant is unknown. The code does not change then: the references are checked against the new version, and otherwise the branch that repairs the documents could not pass.
4. For every identifier the files of `code` that contain it are found by `git grep`, among the files that git tracks and those that it neither tracks nor ignores, without binary ones, and the utility is started with the versions that exist and these files. Without such files it is not started.
5. The same files are searched for identifiers by the rule of §3.3, item 1. One that neither version of any document has is reported as `path:line: identifier: no such document`, in the form of §5, and gives the code 1.
6. The exit code is the highest one of all runs and of items 3 and 5. A failed run of the utility is reported to stderr and does not stop the others; what it has printed about the files that it could check is printed. A failure of git or of the utility never counts as an empty result: the code is then at least 2.

### 3.7. Packages

| Package | Responsibility | Depends on |
| :--- | :--- | :--- |
| `internal/design` | Parses a document into points, finds a point by its place, compares two versions | goldmark |
| `internal/reference` | Finds references in the text of a file, reports problems of form | `internal/design`, for the notation of a place |
| `internal/godecl` | Finds the declaration of a line in a Go file | the standard library |
| `internal/criteria` | Reads the versions of the document and derives the criteria from them: whether a reference is wrong and which changes affect it. Knows nothing of the files that are checked | `internal/design`, `internal/reference` |
| `internal/check` | Applies the criteria to a list of files: opens every file, prints its report, counts the results. Knows nothing of the document | `internal/criteria`, `internal/reference`, `internal/godecl` |
| `cmd/refcheck` | Coordinates: arguments, the start of the two steps, the line with the numbers of files, exit code | `internal/criteria`, `internal/check` |

The flow of the data:

```mermaid
flowchart TD
    A["arguments"] --> P["cmd/refcheck: parse the arguments"]
    P -->|"paths of the versions"| C["internal/criteria: what to look for"]
    P -->|"list of files, -v"| R["internal/check: go through the files"]
    C -->|"criteria, only read"| R
    R --> F1["check of file 1"]
    R --> F2["check of file 2"]
    R --> FN["check of file N"]
    F1 -->|"result"| T["numbers of files"]
    F2 -->|"result"| T
    FN -->|"result"| T
    T --> M["cmd/refcheck: exit code, with -v the numbers"]
```

The check of one file:

```mermaid
flowchart TD
    O["open the file"] -->|"read"| S["find the references to the document"]
    O -->|"failure"| E["stderr: file and reason"]
    S --> Q["ask the criteria about every reference"]
    Q -->|"wrong or affected"| W["stdout: report of the file, one write"]
    Q -->|"nothing"| N["silence, with -v one line"]
    E --> RF["result: failed"]
    W --> RW["result: findings, wrong or only affected"]
    N --> RN["result: nothing"]
```

The checks of the files share only the criteria, which they do not change. They run one after another. A parallel run would need no other design, but it has to keep the order of the reports (NFR-2).

The end of a row name is known only with the document at hand (FR-6), so `internal/reference` receives a function that takes an identifier and a section and returns the row names of that section in both versions together. A version where the section is missing or ambiguous adds none, and another identifier has none. If no name matches, the reference ends at `row` and carries the text after it, up to the end of the line where `row` stands, for the message.

---

## 4. Analysis

### 4.1. Markdown Parser

| Alternative | Reason for the decision |
| :--- | :--- |
| Regular expressions over lines | Rejected. Code blocks, nested lists and list numbering would have to be reimplemented. |
| `github.com/yuin/goldmark/v2` v2.2.1 | Rejected for now. Its changed API of node sources gives this design nothing, and the counts of §1 were not taken with it. |
| **`github.com/yuin/goldmark` v1.8.8 with the table extension (Chosen)** | Parses all documents of `idp`, has no dependencies of its own. Only `internal/design` imports it, so a later move to v2 stays in one package. |

### 4.2. Passing the Code Files

| Alternative | Reason for the decision |
| :--- | :--- |
| A list on the standard input | Rejected. A failed command in front of the pipe looks like an empty list. |
| `xargs` in the script | Rejected. It turns the codes 1 and 2 into 123. |
| **Arguments from an array of the script (Chosen)** | The script needs `bash`. The system allows 2 MB of arguments; all code files of `idp` together are 530. |

### 4.3. Form of the Output

| Alternative | Reason for the decision |
| :--- | :--- |
| JSON | Rejected for now. The readers are a person and an agent, and both read text. |
| A diff of the own texts | Rejected. The reviewer needs the whole rule, and the lines of a diff move with every line break. |
| **Text with both own texts (Chosen)** | One form for all readers. |

### 4.4. Known Limits

* A place after an explanation is not seen: in `ADR-07.05, §3.2, policy rule 7; §3.3` the reference is `§3.2` only. The same holds for a number without `§`: `§3.1 and 3.2`. Each place then needs its own identifier or `§`.
* A reference split between two string literals is not joined: FR-5 joins lines of comments, not expressions.
* Code that needs an invented identifier, such as a test fixture, is excluded in the script as a whole file.
* A line break in the name of a file is printed as it is, so the message takes two lines.
* A change of the text outside every section, such as the table with the status of the document, is not reported. The same holds for sections of the highest level with a repeated number: no other section contains them.
* The declaration of a reference is named for Go only. Another language would get a package next to `internal/godecl`.
* A change of the header of a table is a change of the section, not of its rows.
* A change of line breaks or indentation inside a block of code is not seen.
* References in Markdown outside the documents directory, such as those of a README, are not checked and not shown.
* The script finds the identifier only in the first line that starts with `#`, and only without markup. A document with an underlined title, with such a line in a block of code before the title or with `# **ADR-01**: …` is accepted by the utility and unknown to the script, which then reports every reference to it.
* A document that starts with a block of metadata between lines `---` is refused by the utility: Markdown reads the last line of the metadata as a heading. The script then ends with a failure.

### 4.5. Language of the Utility

| Alternative | Reason for the decision |
| :--- | :--- |
| Python | Rejected. The code would be shorter, but every computer and CI would need the interpreter and packages, and the declarations of Go (§3.5) a third-party library. |
| **Go (Chosen)** | One executable file, a parser of Go in the standard library, the stack of the first consumer. |

---

## 5. Output

Every file with wrong or affected references has a report that ends with an empty line. The reports stand in the order of the files.

In a report the wrong references come first, one line each: `path:line: message`. Then come the changed and removed points that affect a reference of the file, each as a group; an empty line stands before every group except one that starts the report. Points stand in the order of the new version; a removed point stands after the point that preceded it in the old version, or first if there was none. The group of the whole document is the last. References stand in the order of the text; a place that several equal references share is printed once per group.

| Problem | Message |
| :--- | :--- |
| Version | `ADR-07.02: a reference must not contain a version` |
| Range | `ADR-07.02, §3.1: a range is not allowed, name every point` |
| Item list | `ADR-07.02, §3.1, item 1: write several items as "items 1 and 2"` |
| Missing comma | `ADR-07.02: a comma is required before the place` |
| No document (`-old` only) | `ADR-07.02: no such document` |
| No section | `ADR-07.02, §3.9: no such section` |
| No item | `ADR-07.02, §3.1, item 9: no such item` |
| No row | `ADR-07.02, §3.2, row: no row of the section matches "polciy). The"` (the first 40 characters of the text, with `…` if it is longer; if the line ends after `row`, `… matches the text on the next line`) |
| Row of the old version only | `ADR-07.02, §3.2, row Gate G0: no such row` |
| Ambiguous place | `ADR-05.03, §3.1, item 1: the place is ambiguous, refer to the section` (for a section: `…, refer to the document`); a row is written as `row` and its name |

A group has these lines:

| Line | Form |
| :--- | :--- |
| Point | `ADR-01, §1, item 2: changed` or `…: removed`; for the whole document `ADR-01: changed` |
| Own texts, not for the whole document | Every line of the old one after `- `, then, if the point is changed, every line of the new one after `+ `. An empty line gives the sign alone; empty lines at both ends are left out. |
| Affected reference | Two spaces, `path:line`, and for Go two spaces and the declaration, if there is one (§3.5) |

Example. The old version is:

```markdown
# ADR-01: Retries

## 1. Policy

1. Wait one second.
2. Retry at most 3 times.

## 2. Log

Every retry is logged.
```

The new version has no section 2, and item 2 of section 1 is `Retry at most 5 times.` The file `retry.go` contains:

```go
package retry

// Limit is the number of attempts (ADR-01, §1,
// item 2).
const Limit = 3

// Pause follows ADR-01 v.2, §1 and Log follows ADR-01, §1 and §2.
func Pause() {}
```

`refcheck -old old.md -new new.md retry.go` prints the following with an empty line at the end and exits with 1:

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

With `-v` a file without wrong and without affected references has a line instead of a report, `path: nothing to report`, also if it has correct references. The last line of the output is `Files: 3 processed, 1 with findings (1 with wrong references), 1 failed`: all the given files, those with a report, those among them with wrong references, on which the exit code depends, and those that could not be read. After an error of FR-1 there is no such line.

The line of a file that cannot be read goes to stderr: `refcheck: open client.go: no such file or directory`.

---

## 6. Tests

| ID | Covers | What is asserted |
| :--- | :--- | :--- |
| T-1 | FR-1 | Each combination of versions, with and without code files; every error of FR-1, with the argument or the file in it, after which no code file is checked. |
| T-2 | FR-10 | In temporary git repositories: a document that is new, changed, removed, renamed, untracked, excluded, and one whose documents directory is new; two new documents with one identifier, with a third one that is still checked; two old ones; an identifier without a document; files of code, tests, configuration and data; files that are untracked, ignored, binary, excluded by `code`, with spaces and letters outside ASCII in the name; a run from a subdirectory; a failure of git and of the utility gives at least 2, and the reports of the files that could be checked are printed; `git status` does not change. |
| T-3 | FR-7 | For every kind of point: changed, removed, added, moved, ambiguous in one of the versions. Every step of §3.4, item 4, and the order of the steps. Affected references: to the point, to each section around it, to the document; not affected: to a neighbour and to a point inside. |
| T-4 | FR-3 | Every heading form of §3.2, a section closed by a heading without a number, list numbering by position, a list and a table nested in another block, a name with markup, an empty name, repeated numbers and names, a heading inside a code block. |
| T-5 | FR-4 | Every production of the grammar, every problem of form, identifiers inside file names, `\u00a7`, punctuation after a number. |
| T-6 | FR-5 | A break at every position of a reference where a space is allowed, for every comment marker; an empty comment line ends the reference; the line number is that of the identifier. |
| T-7 | FR-6 | Every message of §5; the longest of two row names with a common start, also when only the old version has it; a row name split between lines; references to another document give nothing. |
| T-8 | FR-2, FR-9, NFR-1, NFR-2 | The example of §5 byte for byte; exit codes 0, 1 and 2 and the streams; the order of files, points and references; equal output of two runs. A file that cannot be read as the first, a middle and the last one: the others are reported and the code is 2, also with wrong references. A report is one write. `-v`: the line of a file without findings, the numbers of files, also without files; without `-v` neither. Output that cannot be written stops the run. |
| T-9 | NFR-4 | Every exported function rejects invalid parameters with an error that names the function and the parameter. |
| T-10 | FR-8 | Every row of §3.5; the first and the last line of a declaration and the lines next to them; a file that Go cannot parse. |

---

## 7. Open Questions

None.

---

## 8. References

* **SAD-001 v.2.0** (`docs/design/SAD-001-references-from-code.md`): the rules of documents, points and references, the comparison of versions, the division of work and the course of a check.

---

## 9. Definition of Done

1. T-1 to T-10 pass with the race detector; the linter reports nothing.
2. NFR-5 holds.
3. The script passes on its own repository, and CI runs it.
4. A run of the script over a copy of `idp` ends without a failure of the utility within the time of NFR-3. A sample of the reported references is checked by hand, and each one is really wrong. In a second copy, where the versions are removed from the references, a changed and a removed point give exactly the places that a manual search finds.
5. The README describes installation, the script and what a repository adapts in it, the grammar, the output and the exit codes.

---

## 10. Implementation Summary

| Commit | Content |
| :--- | :--- |
| `ac2fe98` | `internal/design`: the points of a document |
| `c61355f` | `internal/reference`: the grammar |
| `a7b6f46` | `internal/repo`: the configuration and the walk over a repository, for version 1 of this document; removed by the next one |
| `d48f3d8` | `internal/check`, `cmd/refcheck`: wrong references to one document |
| `19a3e18` | `internal/design`: the comparison of two versions |
| `6eaed46` | `internal/godecl`; changed and removed points in the output |
| `dc91435` | The script with its tests, CI, the README |
| `06bc8ac` | Repairs after the independent review: ranges with spaces (§3.3, item 3), the message about a skipped comparison (§3.6, item 3) |
| `4b26eaf` | Repair after the second pass: one meaning of a digit in the script, the parser and the comparison (§3.3, item 1) |
| `ab08660` | `main` reads from top to bottom |
| `07056a4` | `internal/criteria`; every file is checked and reported on its own, the option `-v` (§3.7, §5) |
| `d9e2aa6` | Repairs after the review of the new structure: one form of the line about an unknown document, the number of files with wrong references |

Results against §9:

1. All tests pass with the race detector, the linter and the scan for vulnerabilities report nothing. Before every review each rule of the milestone was broken once; every such change makes a test fail.
2. The lowest coverage of a function is 81.8 %; of the changed lines 98.2 % are covered. The script is tested as a whole, without a measure of coverage.
3. The script passes on this repository. The CI job has not run yet: it starts with the first pull request.
4. The branch `feat/srd-003-approvals` of `idp`, with the exclusion of `*_test.go` removed: 0.5 seconds, 218 wrong references. 216 contain a version and 2 name the invented document `ADR-000` of a test. In the copy with the versions removed, the changed items 2 and 4 and the removed row `profile` of ADR-07.02, §3.1 gave the seven references to §3.1 that a manual search found, and not the references to item 3.
5. The README covers all the points.
