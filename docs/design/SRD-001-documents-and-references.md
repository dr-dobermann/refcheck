# SRD-001: Documents, Points and the Check of References

| Field | Value |
|---|---|
| Document ID | SRD-001 |
| Status | Draft |
| Version | v.1.0 |
| Date | 2026-12-24 |
| Owner | Ruslan Gabitov |
| Implements | SAD-001 v.1.1, §3.1 and the first condition of §3.4, item 1 |

---

## 1. Context

SAD-001 v.1.1 has two parts that can land separately: the check that every reference names something that exists (its §3.1), and the change lists built on top of it (its §3.2 and §3.3). This document lands the first part: the model of a document, the grammar of a reference and the command `refcheck check` limited to references. The change lists, the commands `update`, `status` and `mark`, and the conditions on the status of a document are left to the next SRD.

The first consumer is the repository `idp`. Its 51 files in the documents directory without translations, parsed with the library of §4.1, contain:

| Fact | Count | Consequence |
| :--- | :--- | :--- |
| Sections with a number, appendices included | 454 | The heading forms of §3.2, item 2 cover every heading except one, `Trust Boundary Matrix`, which has no number. |
| Items of top-level numbered lists | 492 | |
| Table rows | 1607 | |
| Row names with a space, comma or semicolon | 421 | The end of a row name cannot be found by punctuation (FR-6). |
| Repeated item numbers / row names within a section | 7 / 38 | The ambiguity rule is needed in practice. |
| Rows with an empty first cell | 20 | Such rows have no name. |

The Go code of its branch `feat/srd-003-approvals` has 172 mentions of `SAD` and `ADR` identifiers, all of them with a version. Under SAD-001 v.1.1, §3.1, item 4 those are errors, so `idp` has to rewrite them before it enables the check.

---

## 2. Requirements

### 2.1. Functional

* **FR-1. Configuration.** The utility reads `.refcheck.json` in the repository root (§3.1). Without the file the defaults apply. An unknown or repeated key, a value of a wrong type, `null` included, and a path or a pattern that breaks the rule of §3.1 are errors that name the key. An empty file, text after the object and other malformed JSON are errors that name the file.
* **FR-2. Files.** The set of files is what git tracks plus untracked files that are not ignored, without files deleted from the working copy and files matched by `exclude` (§3.1). Only regular files count: symbolic links, submodules and nested repositories are skipped. A file that git tracks counts even if its directory has become a repository of its own. A warning of git about the list, such as a directory it cannot open, stops the check, since the list may be incomplete. The ending `.md` is matched exactly, so `A.MD` is a code file. Documents are the `.md` files under the documents directory whose first heading starts with an identifier and a colon (§3.2, item 1); other `.md` files there are skipped. Code files are the files outside the documents directory, except `.md` files and binary files (a NUL byte in the first 8000 bytes). References in Markdown are never checked, neither in documents nor in the README: SAD-001 v.1.1, §3.1, item 4 sets the rules for references from code only. Two documents with one identifier are a problem reported for both files.
* **FR-3. Points.** A document is parsed into points by the rules of §3.2.
* **FR-4. Grammar.** References are found in code files by the grammar of §3.3. The problems of form are listed in §3.3, item 3.
* **FR-5. Continuation.** A line break inside a reference, together with the indentation of the next line and the longest comment marker it starts with, if any, counts as one space. If the next line starts with no marker, it may be code, so the problems of form (§3.3, item 3) are not looked for after such a break. An empty line, or a line with a comment marker only, ends the reference. The markers are `///`, `//!`, `//`, `/**`, `/*`, `*`, `#`, `--`, `;`, `%` and `<!--`.
* **FR-6. Resolution.** Every well-formed reference is resolved: the document exists, the section exists and its number is unique in the document, and the item or row exists and is unique in the section. A row name is the longest name of the section's rows that the text after `row` starts with, not followed by a letter or a digit. The conditions are checked in this order, and only the first one that fails is reported. A reference to a repeated identifier (FR-2) is not resolved and gives no problem of its own.
* **FR-7. Command.** `refcheck check [-root <dir>]` prints one line per problem, `path:line: message`, ordered by path, line and the order in which they are found. `-root` is any directory of the repository to check, by default the current one; the whole repository is always checked, and every path is relative to its root. The exit code is 0 without problems, 1 with problems, 2 if the check could not run (wrong arguments, configuration, not a git repository, unreadable file). Problems go to stdout; the reason for the code 2 goes to stderr.

### 2.2. Non-functional

* **NFR-1.** The check writes nothing to the repository and does not use the network.
* **NFR-2.** Two runs over the same working copy print the same bytes.
* **NFR-3.** A full run over `idp` takes less than 2 seconds on a developer's computer.
* **NFR-4.** Every exported function checks all its parameters and rejects a value that its contract forbids, such as a nil function or an empty path, with an error that names the function and the parameter. Empty file content is a valid value.
* **NFR-5.** The coverage of every function added by this work is at least 80 %.

---

## 3. Models

### 3.1. Configuration `.refcheck.json`

| Key | Type | Default | Meaning |
| :--- | :--- | :--- | :--- |
| `documents` | string | `docs/design` | Documents directory, from the repository root. |
| `exclude` | array of strings | `[]` | Git glob patterns, from the repository root, of files that are neither documents nor code: translations, fixtures. |

The configuration of `refcheck` itself:

```json
{
  "documents": "docs/design",
  "exclude": ["docs/design/ru/**", "**/*_test.go", "**/testdata/**"]
}
```

A pattern is passed to git as the pathspec `:(top,exclude,glob)<pattern>`, so `**` has the meaning that git gives it, and a pattern that names a directory excludes everything in it.

A path or a pattern is not empty and has no `.`, `..` or empty element, as in `a//b`, and no `/` at either end. Git would accept such patterns without a word: an empty one excludes every file, `./docs`, `/docs` and `docs//ru` exclude nothing. A documents directory that does not exist is not an error: every reference then gives "no such document".

### 3.2. Points of a Document

1. The first heading of the file gives the identifier: an `id` of §3.3 followed by a colon. It is not a section. The prefixes are those of SAD-001 v.1.1, §3.1, item 1: a file that starts with `SRD-001:` is not a document, and a mention of `SRD-001` in code is not a reference.
2. A heading is a section if its text starts with one of these forms, followed by an optional period and by a space or the end of the text:

   | Form | Example of a heading | Notation |
   | :--- | :--- | :--- |
   | Digits separated by periods | `### 3.1. Rule Registry` | `§3.1` |
   | `Appendix` and a letter | `## Appendix A. Fields` | `Appendix A` |
   | A letter and digits separated by periods | `### A.2. Manifest` | `Appendix A.2` |

3. A section ends before the next heading of the same or a higher level, with or without a number. A heading without a number starts no section: its content belongs to the innermost section that this heading does not end, or to no section if there is none: after `## 1. A` and `## Notes`, the items under `Notes` are not points.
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
   | `-` or `–`, then an optional `§` and a digit, after a section or an item number | Range |
   | A comma or `and`, then a digit, after `item` with a number, as in `item 1, 2` and `item 1 and 2`, or after the last number of a list with `and`, as in `items 1 and 2, 3` | Item list |
   | `§` or `Appendix` and a letter after the identifier and spaces, without a comma | Missing comma |

4. A reference with a problem of form gives that one problem and is not resolved.
5. A place with several items gives one reference per item. A reference keeps the line of its identifier.

### 3.4. Packages

| Package | Responsibility | Depends on |
| :--- | :--- | :--- |
| `internal/design` | Parses a document into points, finds a point by its place | goldmark |
| `internal/reference` | Finds references in the text of a file, reports problems of form; the caller gives it the row names of a section | `internal/design`, for the notation of a place |
| `internal/repo` | Configuration, list of files and their content | git |
| `internal/check` | Resolves references against documents, orders problems | the three above |
| `cmd/refcheck` | Arguments, output, exit code | `internal/check`, `internal/repo` |

`internal/design` and `internal/reference` take bytes and return values: they read no files and start no processes. The end of a row name is known only with the document at hand (FR-6), so `internal/reference` receives a function that takes an identifier and a section and returns the row names of that section, or none if the document or the section is unknown or ambiguous. `internal/check` parses all documents before it reads code. If no name matches, the reference ends at `row` and carries the text after it, up to the end of the line where `row` stands, for the message.

---

## 4. Analysis

### 4.1. Markdown Parser

| Alternative | Reason for the decision |
| :--- | :--- |
| Regular expressions over lines | Rejected. Code blocks, nested lists and list numbering would have to be reimplemented. |
| `github.com/yuin/goldmark/v2` v2.2.1 | Rejected for now. Its changed API of node sources gives this design nothing, and the counts of §1 were not taken with it. |
| **`github.com/yuin/goldmark` v1.8.8 with the table extension (Chosen)** | Parses all documents of `idp`, has no dependencies of its own. Only `internal/design` imports it, so a later move to v2 stays in one package. |

### 4.2. List of Files

| Alternative | Reason for the decision |
| :--- | :--- |
| Walk of the directory tree | Rejected. The rules of `.gitignore` would have to be reimplemented, or build output would be scanned. |
| **`git ls-files -z --cached --others --exclude-standard`, run in the root given by `git rev-parse --show-toplevel` (Chosen)** | Follows `.gitignore` and gives the patterns of §3.1 for free. The environment variables that point git to another repository or change the meaning of a pattern, such as `GIT_DIR` in a git hook, are not passed on. The change lists need git in any case (SAD-001 v.1.1, §3.2, item 1). |

### 4.3. Configuration Format

| Alternative | Reason for the decision |
| :--- | :--- |
| YAML | Rejected. Two keys do not justify another dependency. |
| Command flags | Rejected. A developer and CI could run different checks. |
| **JSON (Chosen)** | In the standard library, and the change list is JSON too (SAD-001 v.1.1, §3.3, item 1). |

### 4.4. Known Limits

* A place after an explanation is not seen: in `ADR-07.05, §3.2, policy rule 7; §3.3` the reference is `§3.2` only. The same holds for a number without `§`: `§3.1 and 3.2`. Each place then needs its own identifier or `§`.
* A reference split between two string literals is not joined: FR-5 joins lines of comments, not expressions.
* Code that needs an invented identifier, such as a test fixture, is excluded by a pattern as a whole file.

---

## 5. Messages

| Problem | Message |
| :--- | :--- |
| Version | `ADR-07.02: a reference must not contain a version` |
| Range | `ADR-07.02, §3.1: a range is not allowed, name every point` |
| Item list | `ADR-07.02, §3.1, item 1: write several items as "items 1 and 2"` |
| Missing comma | `ADR-07.02: a comma is required before the place` |
| No document | `ADR-07.02: no such document` |
| No section | `ADR-07.02, §3.9: no such section` |
| No item | `ADR-07.02, §3.1, item 9: no such item` |
| No row | `ADR-07.02, §3.2, row: no row of the section matches "polciy). The"` (the first 40 characters of the text) |
| Ambiguous place | `ADR-05.03, §3.1, item 1: the place is ambiguous, refer to the section` (for a section: `…, refer to the document`); a row is written as `row` and its name |
| Repeated identifier | `ADR-07.02: the identifier is also used by docs/design/other.md` (line 1 of each file) |

Example. `docs/design/a.md` has the heading `# ADR-01: Retries`, a section `## 1. Policy` with a list of two items, and no section 2. The file `retry.go` contains:

```go
// Limit is the number of attempts (ADR-01, §1,
// item 2).
const Limit = 3

// Pause follows ADR-01 v.2, §1 and Jitter follows ADR-01, §1 and §2.
```

`refcheck check` prints the following and exits with 1; the reference on lines 1 and 2 is correct:

```text
retry.go:5: ADR-01: a reference must not contain a version
retry.go:5: ADR-01, §2: no such section
```

---

## 6. Tests

| ID | Covers | What is asserted |
| :--- | :--- | :--- |
| T-1 | FR-1 | Defaults without a file; one key and both keys read; every error of FR-1 and §3.1, with the key or the file in the error. |
| T-2 | FR-2 | In a temporary git repository: tracked and untracked files are listed; ignored, deleted, excluded and binary files are not; a `.md` file is never code; links, submodules, nested repositories and a file in a merge conflict; names with spaces, line breaks and letters outside ASCII; an empty repository; the result is the same from a subdirectory and with `GIT_DIR` of another repository. |
| T-3 | FR-2 | Two documents with one identifier give a problem for each file. |
| T-4 | FR-3 | Every heading form of §3.2, a section closed by a heading without a number, list numbering by position, a list and a table nested in another block, a name with markup, an empty name, repeated numbers and names, a heading inside a code block. |
| T-5 | FR-4 | Every production of the grammar, every problem of form, identifiers inside file names, `\u00a7`, punctuation after a number. |
| T-6 | FR-5 | A break at every position of a reference where a space is allowed, for every comment marker; an empty comment line ends the reference; the line number is that of the identifier. |
| T-7 | FR-6 | Every message of §5 on resolution; the longest of two row names with a common start; a row name split between lines. |
| T-8 | FR-7, NFR-1, NFR-2 | Exit codes 0, 1 and 2, the streams, the order of problems, equal output of two runs, unchanged `git status`. |
| T-9 | NFR-4 | Every exported function rejects invalid parameters with an error that names the function and the parameter. |

---

## 7. Open Questions

None.

---

## 8. References

* **SAD-001 v.1.1** (`docs/design/SAD-001-references-from-code-and-change-lists.md`): the rules of documents, points and references, and the conditions of the check.

---

## 9. Definition of Done

1. T-1 to T-9 pass with the race detector; the linter reports nothing.
2. NFR-5 holds.
3. `refcheck check` passes on its own repository, and CI runs it.
4. A run over `idp` ends without a failure of the utility within the time of NFR-3. A sample of the reported problems is checked by hand, and each one is a real problem of the reference.
5. The README describes installation, configuration, the grammar and the exit codes, and says that change lists are not implemented yet.

---

## 10. Implementation Summary

Filled in after landing.
