# SRD-003: References Between Documents and Points Without a Reference

| Field | Value |
|---|---|
| Document ID | SRD-003 |
| Status | Accepted |
| Date | 2026-12-28 |
| Owner | Ruslan Gabitov |
| Implements | SAD-001, §1, items 8 and 9; §3.1, items 4, 10 and 11; §3.2, item 5; §3.3, item 5; §3.4, item 8 |
| Changes | SRD-001 and SRD-002, as §3.8 lists |

---

## 1. Context

The utility is now used on Markdown too: on tables of cases, whose rows refer to the points that settle them. Issue #4 names three things that are missing there. They were run with the document of the issue (`ADR-01` v.2 with the section 1 and its rows `R-1` and `R-2`):

| Reference | Result of the current utility |
| :--- | :--- |
| ``ADR-01, §1, row `R-1` `` | Wrong: no such row |
| `ADR-01 v.2, §1` | Wrong: a version |
| `**ADR-01**, §9`, `[ADR-01](x.md) v.1, §9` | Nothing, although there is no section 9 |
| ``ADR-01, `§9` ``, `ADR-01 (§9)`, `ADR-01, §1 (item 9)`, ``ADR-01, §1/`§2` `` | Nothing, the same |

The issue asks for a version in the references between documents. The owner has decided otherwise: a reference has no version anywhere (SAD-001, §2), and its first part comes down to the check of documents without one.

---

## 2. Requirements

* **FR-1. Marks.** Marks of Markdown in a reference are ignored by the rules of §3.1, in every file.
* **FR-2. Missing comma.** A point without a comma or another separator before it is a problem of form by §3.2, in every file, and so is an appendix with a number.
* **FR-3. Version.** A version after an identifier is a problem of form by §3.3, in every file.
* **FR-4. Name of the document.** In the document itself its name is affected by nothing, by §3.4.
* **FR-5. Script.** `scripts/refcheck.sh` checks the references of the documents listed in its variable `living` together with the code, by §3.7.
* **FR-6. Option `-unreferenced <scope>`.** After the reports the utility prints the points of the scope that have no reference, by §3.5. The exit code does not depend on them.
* **FR-7. Arguments.** These are wrong arguments, with the exit code 2 and the help: `-unreferenced` given twice, with an empty value, with a scope that §3.5, item 1 does not describe, or without `-new`, also together with `-id` or `-section`: the check of the forms alone (SRD-002, FR-3) has no other options but `-v`.
* **NFR-1.** NFR-1 to NFR-5 of SRD-001 and NFR-1 of SRD-002 hold. Without the new option and with an empty `living` the output differs from that of v0.2.0 only by FR-1 to FR-4.

---

## 3. Models

### 3.1. Marks of Markdown

1. A **mark** is one of these texts:
   * `` ` ``, `*` or `[`;
   * `]`, together with a text in `(…)` or `[…]` right after it, if there is one. It ends on the same line, at the `)` or `]` that closes it: pairs inside it, at most 31 in each other, belong to it, as in `[ADR-1](rules(v2).md)`. If none closes it or the pairs are deeper, it ends at its first `)` or `]` before that depth; without one there it is not skipped;
   * `_`, if it opens or closes: it opens if no letter or digit stands right before it and, after any `` ` ``, `*`, `[` and `_`, a letter, a digit or `§` follows; any later one of the same reference closes.
2. Between two tokens of a reference any number of marks may stand in any order, on both sides of the spaces that are allowed there. They are ignored: the reference is read as the same text without them, the problems of form too. So ``§2.2/`§2.3` `` has a slash, and `§2.2**b**` an attached text.
3. The **tokens** are an identifier, each part of an `edition` (§3.3), the sign `§` with its number, the word `Appendix`, the letter of an appendix with the number after it, `item`, `items`, `row`, `and`, the number of an item, and each of `,` `;` `(` `)` `/` `:` and the dashes. A mark inside a token is not ignored: after ``§`3` `` the number is missing. If marks split a section or the letter of an appendix from a period and a digit after it, on either side of the period, this is an attached text: `**§2**.3`, `§2.**3**`. An item split so is a nested item: `item **1**.6`. For the name of a row item 5 holds.
4. The texts `//` and `*/` end the reference, so that a comment in code does not join what stands after it: `/* ADR-1, §2 */ 3` has no slash. Only a `*/` with another `*` right before it, or with a `§` after it and any `` ` ``, `*`, `[` and `_`, is a mark and a slash, as in `**§2**/§3` and `*§2*/*§3*`. At the start of a line, after its indentation, one or more `*` and a `/` always end the reference.
   A list item ends the reference too: `*`, `-`, `–` or `—` and a space at the start of a line, after its comment marker. It is another text: `// see ADR-1, §2` and `// - §4` on the next line.
   Marks after the last token do not belong to the reference. A comment marker at the start of a line (SRD-001, FR-5) is taken before the marks: `*` there is a marker, unless it belongs to the end of a comment.
5. The name of a row is compared with the text after `row` character by character. A space of the name fits any spaces of the text, a line break of SRD-001, FR-5 included, and `§` fits each form of the sign, as before. In addition:
   1. Before the first character of the name every `` ` ``, `*`, `_` and `[` that is not that character is skipped.
   2. Before every other character of the name, a space included, each `` ` `` and `*` that is not that character is skipped. A `_` is not: `row STRUCT_KIND` does not name the row `STRUCTKIND`.
   3. A backslash before a punctuation character of ASCII is skipped, unless it is the next character of the name.
   4. After the last character every `` ` ``, `*` and `]` with its address (item 1) is skipped, and `_` too if step 1 has skipped one or a `_` of the reference has opened before. Then neither a letter, a digit nor `_` may follow (SRD-002, §3.3, item 5).

   The longest name that fits is taken, as before. Of several with the same length it is the first one, those of the old version before those of the new one, each in the order of the document.

### 3.2. What Stands Before a Point

1. Before a point stands a separator of SRD-001, §3.3, or after the identifier a comma, and nothing else but spaces and marks.
2. A **gap** is any sequence of spaces, marks, separators, `(`, `/`, `:`, `-`, `–` and `—` in any order, with at most one line break of SRD-001, FR-5. It may be empty, as in `**§1**§2`. `Appendix` is a mark of a point only if a section can be read there or a number follows (item 5): `ADR-1: Appendix layout` has none. If a gap that item 1 does not allow stands between an identifier, a section, an item or a row and a mark of a point (SRD-002, §3.3), this is the problem Missing comma, unless it is a range or a slash by SRD-002, §3.3:

   | Between | Examples |
   | :--- | :--- |
   | An identifier and a point | `ADR-1 §2`, `ADR-1 (§2)`, `ADR-1/§2`, `ADR-1 — §2`, `ADR-1: §2`, `ADR-1, (§2)` |
   | Two points | `§2 item 1`, `§2 (item 1)`, `§2, (item 1)`, `§1 and (§2)`, `§1 (and §2)`, `§1 — §2`, `item 1 (§3)` |

3. The message names the last point before the problem, or the document if there is none: `ADR-1, §2: a comma is required right before the place`. The word `right` is new in it.
4. Any other character ends the reference, `)` among them: in `(see ADR-1, §2), §4` the text after the parenthesis is an explanation. After a line break without a comment marker a gap is no problem (SRD-002, §3.3, item 6). A gap also ends before a line that starts with `*` after its indentation: in Markdown this may be a list item, such as `* See ADR-1` and `* §2 describes` on the next line. A separator goes over such a line as over any other: `/* ADR-1,` and ` * §2 */`.
5. `Appendix`, spaces and a digit are a mark of a point too. Where a point may stand, this is the problem No letter: `ADR-1: a letter is required right after "Appendix"` for `ADR-1, Appendix 1`. The message names the last point before it, as in item 3.

### 3.3. Version in a Reference

1. A reference has no version (SAD-001, §3.1, item 4). If a gap (§3.2, item 2) and an `edition` follow an identifier, this is the problem Version of SRD-001, §3.3:

   ```ebnf
   edition = ( "v" | "V" ) , [ "." ] , [ sp ] , digit ;
   ```

   Here `sp` is any number of spaces of one line. So `ADR-1 v.2`, `ADR-1, v2`, `ADR-1 (v.2)`, `ADR-1: v.2`, `ADR-1 v. 2` and `**ADR-1** V.2` are errors. Before, the last three passed in silence, and a point after them was not checked. The digit is enough: what follows it does not matter.
2. The problem names the document: `ADR-1: a reference must not contain a version`. It goes before Missing comma: `ADR-1 (v.2, §1)` has only this problem.
3. A version in any other place, such as `ADR-1, §3 v.2`, is an explanation, and so is one after a line break without a comment marker, as before, or on a line that starts with `*` (§3.2, item 4).

### 3.4. The Document Itself

If the file given with `-new` is also one of the checked files, a reference to the whole document in it is affected by nothing (SAD-001, §3.2, item 5). The two are the same file if the system says so, however their paths are written. A reference to a point there is treated as in any other file.

The identifier in the title of the document is no reference there, so what follows it is no problem of form: `# ADR-1: V2 rollout`. This holds for a title that starts with the identifier as README requires; marks of Markdown around it do no harm. Any other mention, also one in the title, is a reference.

### 3.5. Points Without a Reference

1. A scope is `[ <section> ", " ] <kind>`:
   * `<section>` is the notation of a section, `§1` or `Appendix A.2`, by the form of the run. Without it the scope is the whole document.
   * `<kind>` is `sections`, `items`, `rows` or `points`, which means all three.

   The last comma ends the section. Any number of spaces may stand around it, and none anywhere else outside the notation. Examples: `§1, rows`, `points`.
2. The scope has the points of the kind that stand inside the section at any depth, in the order of the document. The section itself is not one of them.
3. A point has a reference if a file has a well-formed one to exactly this point.
4. What cannot be named (SAD-001, §3.1, item 5) is listed always, once for each number or name, at its first place in the scope: an item or a row if its kind is in the scope, a section with a repeated number for every kind, since its items and rows cannot be named either. Those are not listed one by one. A section inside it has its own number and is treated as any other.
5. A section of the scope that the new version does not have or that is ambiguous ends the utility with the code 2 before it reads any file. So does a scope that has nothing to list or to refer to, as `§1, items` for a section without items: the empty output would look as if every point had a reference. The messages are in §3.6.
6. If a file could not be checked, there is no list, and stderr has the line `refcheck: the points without a reference are not listed: <n> of <m> files could not be checked`.
7. Without files every point of the scope is listed.

### 3.6. Output

| Case | Line |
| :--- | :--- |
| Point without a reference | `ADR-01, §1, row R-2: no reference` |
| Item or row that cannot be named | `ADR-01, §1, item 1: the place is ambiguous, refer to the section` |
| Section that cannot be named | `ADR-01, §3: the place is ambiguous, refer to the document` |

The errors of the scope (§3.5, item 5) go to stderr:

| Case | Line |
| :--- | :--- |
| The section is missing | `refcheck: ADR-01, §9: no such section` |
| The section is ambiguous | `refcheck: ADR-01, §3: the place is ambiguous, refer to the document` |
| Nothing of the kind | `refcheck: nothing to list in ADR-01: §1, items`, with the scope as it is given |

The wrong arguments of the option go to stderr with the help, as `refcheck: ` and:

| Case | Text |
| :--- | :--- |
| Wrong section | `ParseScope: invalid scope "§x, rows": no section before the comma` |
| Wrong kind | `ParseScope: invalid scope "row": the kind is not sections, items, rows or points` |
| No new version | `-unreferenced needs -new`; without any version `neither -old nor -new is given` |
| Empty value, given twice | As for the other options |

The list stands after the last report and before the line with the numbers of files, and ends with an empty line if it is not empty.

Example: with the document of §1 as `doc.md` and the file `t.md`

```markdown
| Case | Source |
|---|---|
| a | ADR-01, §1, row `R-1` |
| b | **ADR-01**, §1 and §9 |
```

the command `refcheck -unreferenced '§1, rows' -new doc.md t.md` prints this with an empty line at the end and exits with 1:

```text
t.md:4: ADR-01, §9: no such section

ADR-01, §1, row R-2: no reference
```

### 3.7. Script

1. The array `living` stands next to `code`: pathspecs of the documents that are still edited, whose references are checked. By default it is empty, and then nothing is searched for it: for git an empty list of paths means every file. The same holds for an empty `code`.
2. Its files are searched for identifiers as those of `code` are (SRD-001, §3.6, items 4 and 5; SRD-002, §3.4, item 4): unknown documents and attached letters are reported in the same list.
3. The utility is started once for every document, with the files of both arrays. A file of both is checked once.
4. The script does not use `-unreferenced`: the scope depends on the question.

### 3.8. What Changes in Earlier Documents

SRD-001 and SRD-002 have landed and are not edited. This document replaces these parts of them; the rest holds:

| Document | Part | Replaced by |
| :--- | :--- | :--- |
| SRD-001 | FR-1 and SRD-002, FR-3, the command line | FR-6, FR-7 |
| | FR-2, only the content and the report of one file are held in memory | With `-unreferenced` the places that are referred to are held too |
| | FR-6, the comparison of the name of a row | §3.1, item 5 |
| | §3.3, the rows Version and Missing comma of the table of problems; §5, the message of the latter | §3.1 to §3.3 |
| | §3.6, item 1, to which a variable is added; item 4 | §3.7 |
| SRD-002 | §3.3, the row Attached text, for `_` | A `_` that closes (§3.1, item 1) is a mark |

### 3.9. Packages

| Package | Change |
| :--- | :--- |
| `internal/design` | `ParseScope(text, forms) (Scope, error)`. `Document.List(scope) ([]Listed, error)`: the places of the scope in order, each with whether it is ambiguous. |
| `internal/reference` | The reading of §3.1 to §3.3. The new problem `NoLetter`. |
| `internal/criteria` | `Change.Affects` receives whether the reference stands in the new version itself. `Criteria.References` receives the same and leaves out the title. `Criteria.List(scope)` gives a list or an error of §3.5, item 5; the list takes the references of every file and gives the lines. |
| `internal/check` | It receives the scope, makes the list for one run before the first file, gives it the references of every file and prints it after the last one. It tells the criteria whether a file is the new version itself. |
| `cmd/refcheck` | The option `-unreferenced` |

---

## 4. Analysis

| Question | Alternative | Reason for the decision |
| :--- | :--- | :--- |
| How to ignore marks in a reference | Parse the file as Markdown | Rejected. The utility reads any text file, and a table of cases may stand in a comment. |
| | Remove all marks from the text before the search | Rejected. `*` is a comment marker and an operator in code, and `_` a part of names. |
| | **Skip them where the grammar has a boundary (Chosen)** | Only a text that is a reference already is read in another way. |
| Whether marks need an option | An option for Markdown | Rejected. Without it a wrong reference with marks passes in silence, in a comment of code too. |
| | **In every file (Chosen)** | One notation. |
| One document for the three parts of issue #4 | A document of its own for the points without a reference | Rejected by the owner. The parts share the notation and the output. |
| | **One, with three milestones (Chosen)** | |
| A line that starts with `*`: a list item of Markdown or the next line of a comment `/* … */` | A missing comma is a problem there | Rejected. Lists of Markdown give false errors. |
| | Only a `*` without indentation starts a list item | Rejected. Nested lists still give false errors. |
| | **A gap ends before it (Chosen)** | The same as for the other list items. A comma missing exactly at such a break is not reported (§4.1). |

### 4.1. Known Limits

* Marks of HTML, `~~`, images and character references such as `&amp;` in a reference are not ignored, and neither is a link around a part of the name of a row. A `)` or `]` without a pair ends the address of a link, also one after a backslash, between `<` and `>` or in the title of the link.
* In a comment whose lines start with `*` a comma missing exactly at a line break is not reported, and neither is a version right after such a break, also after a comma (§3.2, item 4).
* Italics that open before the identifier are not seen as open: in `_see ADR-01, §1_` the last `_` is an attached text.
* A number alone after a gap is an explanation: `items 1 and (2)`.
* `_ADR-01_` is no reference (SAD-001, §3.1, item 11), and neither the utility nor the script reports it.
* A row whose name differs from another text only by `` ` `` or `*` inside is named by that text too: `row 2*3` fits the name `23`, if there is no row `2*3`.
* If the name of a row starts with `_`, `*` or `` ` ``, marks of the same character around it are not told from it: `__id_` does not name `_id`.
* A word after an identifier can look like a version: `ADR-1: v2 of the format` is an error. The author changes the words.
* The comparison leaves out only a version written as SRD-001, §3.3 has it: `v` in lower case, no space before the digit, after spaces, a comma or `(`. The removal of any other one, such as one with marks before it, is shown as a change of the point.
* A version in words is an explanation: in `ADR-01 version 2, §9` the section is not checked.
* Two rows whose names differ only by `` ` `` or `*` inside can both fit a reference (§3.1, item 5). The first one is taken, and nothing is reported.
* In text without comment markers a problem of form after a line break is not seen, as before (SRD-001, FR-5).
* The words after a point can look like another one: `ADR-1, §2 row order` and `§2: row order` are a missing comma. The author adds a comma or changes the words.
* A version in a revision history is an error like any other (SAD-001, §4).
* The address of a link is skipped only inside a reference, that is before one more part of it. Anywhere else it is text like any other, and an identifier in it is a mention: `[rules](ADR-01(v2).md)` and `[ADR-01](ADR-01(v2).md)` report a version. After a problem of form it is read again too: in `[ADR-01](ADR-01.md) v.1` it is one more mention of the document, in the same line. The script looks for identifiers in every address: in `[ADR-01](ADR-99(v2).md), §1` it reports an unknown `ADR-99`.
* If the form of a project lets an identifier start with a mark of Markdown or with `#`, its title may be refused or report a version in itself. README asks for a letter or a digit there.

---

## 5. Tests

| ID | Covers | What is asserted |
| :--- | :--- | :--- |
| T-1 | FR-1 | Every mark of §3.1 at every boundary of a reference with all kinds of points: the result is that of the text without marks. Several marks in a row, in links with formatted text among them. `_` that opens, closes and does neither. Marks inside a token, after the last one, after each comment marker. Each text that ends a reference, before a number, a point and the word `row`. Addresses of links with pairs inside and without a closing one. Long runs of every mark and character of a gap: the time does not grow with the square of the length. |
| T-2 | FR-1 | Every step of §3.1, item 5: names with marks around and inside, with `_` and `*` of their own, with a backslash, with a link around it, with several spaces and a line break, with each form of `§`, a longer and a shorter name; the names of §4.1. On random texts the result equals that of a listing of all ways to leave marks out, for names that start with a letter. |
| T-3 | FR-2 | Every character of a gap alone and beside a separator, between every pair of §3.2, item 2; every example of §3.2 and of SAD-001, §3.1, item 10; near misses; after a break with and without a marker and before a line with `*`; an appendix with a number at every place of a point. |
| T-4 | FR-3 | Every example of §3.3; an `edition` after every character of a gap, with marks and spaces between its parts; near misses, such as `ADR-1 value` and `ADR-1 v.x`; after a break with and without a marker. |
| T-5 | FR-4 | The document checks itself, under the same and another path: its title and its identifier in the first table are not affected; a point and the same text in another file are. A title with every kind of problem after its identifier, and other mentions in it and before it. |
| T-6 | FR-5 | In temporary repositories: an empty `living`, an empty `code` and two paths in `living`; a document with a right and a wrong reference, one with a version, one that a change affects; one left out; an unknown document and an attached letter; code and documents that refer to one document; a file of both arrays. |
| T-7 | FR-6 | Every item of §3.5; every kind with and without a section; nested sections; a reference to the section around a point, to the document, to another document, with a problem of form, a version among them; two files with one point each; two runs with the same criteria. |
| T-8 | FR-6, FR-7 | The example of §3.6 byte for byte; the streams, the exit codes and the order with `-v`, with a file that cannot be read, without files; every error of FR-7. |
| T-9 | NFR-1 | Invalid parameters of the exported functions that this work adds or changes. |

---

## 6. Open Questions

None.

---

## 7. References

* **SAD-001** (`docs/design/SAD-001-references-from-code.md`): what a version, a mark and the list of points mean, the division of work.
* **SRD-001** (`docs/design/SRD-001-documents-and-references.md`) and **SRD-002** (`docs/design/SRD-002-forms-of-numbers.md`): the rules that this document extends.

---

## 8. Definition of Done

1. T-1 to T-9 pass with the race detector; `make check` passes.
2. Every added or changed function is covered to at least 80 %.
3. The script passes on its own repository. Its list `living` is empty there: the examples in SAD-001 name documents that do not exist.
4. The README describes the marks, the option, the variable and the new errors, says that documents refer to each other without a version, and states the requirements for a document.

---

## 9. Implementation Summary

| Commit | What it does |
| :--- | :--- |
| `2cd125b` | docs: decide references between documents and SRD-003 |
| `bd4df9b` | feat: ignore Markdown marks and report every missing comma |
| `d178243` | docs: write references between documents without a version |
| `4cac377` | feat: check the references of living documents |
| `b55d6d3` | feat: state the requirements for documents |
| `a774143` | feat: list the points without a reference |
| `71c4018` | fix: close the findings of the external review |
| `e59596a` | fix: accept a title whose identifier starts with a mark |

Results of 2026-12-28: `make check` passes; every function is covered to at least 80 %. In a new repository the script with a document in `living` reports a version, a missing comma, an appendix with a number and a changed row.

What the checks of the milestones changed in this document: the requirements for documents and the problem No letter (§3.2, item 5); the comparison of versions next to marks was dropped (§4.1); the forms of a scope and the texts of its errors (§3.5, §3.6).

What the external review changed: the address of a link with pairs inside (§3.1, item 1), the lines that start with `*` (§3.2, item 4), the title of the document (§3.4), an empty `code` (§3.7, item 1), the scope as a parameter of a run (§3.9), an identifier in the address of a link and one that starts with a mark (§4.1).
