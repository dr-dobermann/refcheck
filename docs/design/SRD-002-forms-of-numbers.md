# SRD-002: Letters in Section Numbers and Forms Set by a Project

| Field | Value |
|---|---|
| Document ID | SRD-002 |
| Status | Accepted |
| Version | v.1.0 |
| Date | 2026-12-26 |
| Owner | Ruslan Gabitov |
| Implements | SAD-001 v.2.1, §3.1, items 8 to 10 |
| Changes | SRD-001 v.2.0, as §3.6 lists |

---

## 1. Context

`refcheck` v0.1.0 knows section numbers of digits only. A reference to `§2.13b.1e` is read as `§2.13` with an explanation and passes, whether the section exists or not.

The second consumer, `gobpm`, has 21 such headings in its SAD and ADRs and dozens of references to them in its code. Accepted documents refer to these numbers, so they stay. `gobpm` brings everything else into the notation of SAD-001 itself: the colon in the title, the comma before a point, references without a version.

These references passed v0.1.0 without a word; the document they were checked against has none of the points:

| Reference | Read as |
| :--- | :--- |
| `ADR-1, §2.13b.1e`, `ADR-1, §2.13zz`, `ADR-1, §2.13b-§2.13d` | `§2.13` |
| `ADR-1, §2.2/§9.9` | `§2.2` |
| `ADR-1, §2.2, item 1b`, `… item 1/9`, `… item 1.6`, `… item 1; item 9` | `§2.2, item 1` |
| `ADR-1, §abc`, `ADR-1, item 9`, `ADR-1, row Nope` | The whole document |
| `ADR-1x, §1` | No reference |

---

## 2. Requirements

* **FR-1. Section number.** By default a section number has the form of §3.1, with letters. Headings and references use one definition.
* **FR-2. Problems of form.** The texts in the table of §3.3 are problems of form in the sense of SRD-001 v.2.0, §3.3, item 3; §3.3, item 6 names those that are none after a line break.
* **FR-3. Options.** `refcheck [-id <form>] [-section <form>] …`: the forms of an identifier and of a section number, by default those of §3.1. An option given twice, an empty form and a form that §3.1, item 3 refuses are wrong arguments: exit code 2 with the help, and no file is read. For all four options an empty value has one message, `empty value`. With `-id` or `-section`, but without a version and files, the utility checks only the forms and prints nothing if they are valid.
* **FR-4. Script.** `scripts/refcheck.sh` has both forms as variables at its start and passes them to every run of the utility. It finds documents and references by the same form of an identifier.
* **FR-5. Attached letter.** The script reports an identifier with a letter right after it and exits with at least 1 (§3.4, item 4).
* **NFR-1.** The script needs what it needed in v0.1.0: bash 4.4 and git 2.31 with PCRE.
* **NFR-2.** NFR-1 to NFR-5 of SRD-001 v.2.0 hold.

---

## 3. Models

### 3.1. Forms

1. A form is a regular expression that describes the whole text of an identifier or of a section number:

   | Form | Default |
   | :--- | :--- |
   | Identifier | `(?:SAD\|ADR)-[0-9]+(?:\.[0-9]+)*` |
   | Section number | `[0-9]+[a-z]?(?:\.[0-9]+[a-z]?)*` |

2. The utility reads it by the syntax of Go (RE2), the script passes the form of an identifier to git too, which reads it by the syntax of PCRE. A form uses what both have in common. It has no anchors (`^`, `$`, `\b`), fits no space and no line break, and names digits as `[0-9]`: in PCRE `\d` may fit other digits than those of ASCII.
3. A form is refused if it is no valid expression, alone or as a group `(?:…)` of a longer one, or if it fits an empty text. The script tests both forms by both syntaxes, the utility by its own. The rules of item 2 about anchors, spaces, line breaks and `[0-9]` are not checked: what a form that breaks them finds is not defined.
4. A text **starts with** a form if the form fits at its first character; the fitting text is the one that the expression prefers, as in Perl: the first alternative that fits, with greedy repetitions. If the fitting text is empty, the text does not start with the form. So a form such as `\b`, which item 3 does not refuse, finds nothing.

### 3.2. Points of a Document

1. The first heading starts with the form of an identifier, and a colon stands right after the fitting text. It is not a section.
2. A heading is a section if its text starts with one of these, followed by an optional period and by a space or the end of the text. They are tried in this order:

   | Start of the heading | Example | Notation |
   | :--- | :--- | :--- |
   | The form of a section number | `#### 2.13b.1e Deep` | `§2.13b.1e` |
   | `Appendix`, one space and a letter `A`–`Z` (any run of spaces of a heading counts as one) | `## Appendix A. Fields` | `Appendix A` |
   | A letter `A`–`Z`, a period and the form of a section number | `### A.2b. Manifest` | `Appendix A.2b` |

3. The notation of a section of an appendix starts with `Appendix` and a space, every other one with the sign `§`.

### 3.3. Grammar of a Reference

In the grammar of SRD-001 v.2.0, §3.3 the productions `id` and `section` change; `form-id` and `form-section` are the fitting texts of §3.1, item 4:

```ebnf
id      = form-id ;
section = "§" , form-section | "Appendix" , ws , letter , [ "." , form-section ] ;
```

A **mark of a point** is one of: `§`; `Appendix`, spaces and a letter; `item` or `items`, spaces and a digit; `row` and a space. These texts are problems of form too:

| Text | Problem | Message |
| :--- | :--- | :--- |
| A letter or a digit of any alphabet or `_` right after a section (for the letter of an appendix see rule 3 below) or right after the number of an item in a reference: `§2.13zz`, `§2.13B`, `item 1b` | Attached text | `ADR-1, §2.13z: a letter, a digit or "_" is attached to the number` |
| A period and a digit right after the number of an item: `item 1.6` | Nested item | `ADR-1, §1, item 1: a nested item cannot be named, refer to this one` |
| A range by item 2 below: `§2.13b-§2.13d`, `items 1-3`, `row Gate - §9` | Range | `ADR-1, §2.13b: a range is not allowed, name every point` |
| `/` after a section, an item or a row, with or without spaces around it, then a digit, the form of a section number or a mark of a point: `§2.2/§2.3`, `§2.2 / 2.3`, `item 1/2` | Slash | `ADR-1, §2.2: a slash is not allowed, name every point with a comma or "and"` |
| `§` without a section number, after the comma of the identifier or after a separator: `ADR-1, §abc`, `ADR-1, § 3` | No number | `ADR-1: a section number is required right after "§"` |
| `item` or `items`, spaces and a digit, or `row` and a space, in the same places without a section right before: `ADR-1, item 4`, `§1, item 1; item 2` | No section | `ADR-1: a section is required right before an item or a row` |

1. The messages of the table are those of its first examples. The message names the point at which the problem stands, with the whole fitting text of its number: `§2.13z` for `§2.13zz`, `§1, item 1` for `item 1/2`. For the last two problems it is the last point before the problem, or the document if there is none: `ADR-1, §1, item 1` for `§1, item 1; item 2`.
2. A range is `-` or `–` after a section, an item or a row and then one of these:
   * a mark of a point, with or without spaces around the dash: `§2.13b-§2.13d`, `Appendix A – Appendix C`, `item 1 – item 3`, `row Gate - §9`;
   * a digit or the form of a section number, without spaces around the dash and not after a row: `§3-4`, `items 1-3`. With spaces it is an explanation, as in `§3 - 4 attempts`; after a row it may be another name, as in `row Gate-2`.
3. A small letter `a`–`z` right after the letter of an appendix makes a word: in `ADR-1, Appendix Above` the text after the comma is an explanation. Any other letter, a digit or `_` there is an attached text: `Appendix AB`, `Appendix A2`.
4. The identifier of a document after a dash or a slash starts another reference, also if an own form makes it look like a point or a number: `§2.2/ADR-2, §1` is no slash.
5. The name of a row ends before `_` no more than before a letter or a digit: `row STRUCT_KIND` does not name the row `STRUCT`.
6. After a line break without a comment marker the text may be code (SRD-001 v.2.0, FR-5), and a range, a slash, `§` without a number and an item or a row without a section are no problems there. An attached text and a nested item are problems also there: in `ADR-1,`, a break and `§2.13b1` the section after the break belongs to the reference, and so does what is attached to its number.

### 3.4. Script

1. The variables `id_form` and `section_form` stand at the start of the script, with the defaults of §3.1, next to `docs`, `not_docs` and `code` of SRD-001 v.2.0, §3.6, item 1.
2. Before anything else both forms are tested with git on an empty line. A form that fits it, or that git refuses, ends the script with a message and the code 2, also if the code has no references. For a form that fits, the message is `refcheck.sh: id_form fits an empty text: <form>`, or the same with `section_form`; for a form that git refuses it is the message of git, which also tells if git has no PCRE. Then the utility tests both forms (FR-3), and if it fails, the script ends with the code 2: it may refuse a form that git takes.
3. The identifier of a document is the fitting text after the `#` and the spaces of its first line that starts with `#`, with a colon right after it.
4. An identifier in the code is found by the rule of SRD-001 v.2.0, §3.3, item 1. In a second search the script finds what this rule leaves out only because of a letter: if no letter, digit, `-` or `_` stands right before the fitting text and a letter stands right after it, the script prints `path:line: ADR-07.02x: a letter is attached to the identifier`, with the letter and the letters, digits and `_` after it. Letters and digits are those of any alphabet. These lines and those about unknown documents are one list, sorted by path and then by line number. The utility takes no notice of such a text: it names no document.
5. If a text cannot be an identifier because of what stands around it, both the script and the utility look for another one from its second character on, but not right after a letter, a digit, `-` or `_`: with the form `(?:[a-z]+/)?ADR-[0-9]+` the text `my-doc/ADR-1` has the identifier `ADR-1`.
6. An identifier may have any characters except spaces, tabs and line breaks, `/` included. Identifiers are compared as texts, not as numbers.

### 3.5. Packages

| Package | Change |
| :--- | :--- |
| `internal/design` | New type `Forms`: `NewForms(id, section string) (*Forms, error)`, `DefaultID`, `DefaultSection`. It finds identifiers in a text, tells the length of the section number at the start of a text and is the only place that compiles the forms. `Parse(src, forms) (*Document, error)` returns `ErrNotDocument` for a file that is no document. `Compare` refuses versions that were not read with the same value of `Forms`. |
| `internal/reference` | `Find(src, forms, rows)`; the problems of §3.3 |
| `internal/criteria` | `Read(oldPath, newPath, forms)`; the messages of §3.3; `Criteria.References(src)` finds references with the forms of the document |
| `internal/check` | Asks the criteria for the references |
| `cmd/refcheck` | The options `-id` and `-section` |

### 3.6. What Changes in SRD-001

SRD-001 has landed and is not edited. This document replaces these parts of it; the rest holds:

| SRD-001 v.2.0 | Replaced by |
| :--- | :--- |
| FR-1, the command line | FR-3 |
| FR-6, the character after the name of a row | §3.3, item 5 |
| §3.2, items 1 and 2 | §3.2 |
| FR-5, the problems of form that are none after a line break without a comment marker | §3.3, item 6 |
| §3.3, the productions `id` and `section`; the row Range of the table of problems | §3.3 |
| §3.6, item 1, to which two variables are added; item 5, what is reported | §3.4 |

---

## 4. Analysis

| Question | Alternative | Reason for the decision |
| :--- | :--- | :--- |
| Which text a form takes | The longest one | Rejected. PCRE cannot be asked for it, so the script and the utility would find different identifiers. |
| | **The one that the expression prefers (Chosen)** | Both syntaxes define it equally. In the script the form is an atomic group: without it `ADR-07.0x` is found as `ADR-07`. |
| How the script reads the identifier of a heading | The operator `=~` of bash | Rejected. It knows neither `(?:` nor `\d`, so the form would stand in the script twice. |
| | `grep -P` | Rejected. Not every system has it. |
| | **`git grep --no-index` (Chosen)** | git with PCRE is required already. |
| Who reports `ADR-07.02x` | The utility | Rejected. Every run would report it, or none: it is unknown to which document it belongs. |
| | **The script (Chosen)** | It searches all identifiers once. |

### 4.1. Known Limits

* A period that no digit follows is punctuation, as before: `§2.13.b` is read as `§2.13`.
* A letter that is a part of a title can be read as a part of its number: `## 3d Models` is the section `3d`. The author writes a period or another word order.
* `ADR-07.02x` is found by the script only, not by a single run of the utility.
* The script does not parse references, so it reports an identifier inside the name of a row as well: `ADR-1, §1, row ADR-2x`, or `row ADR-9` without a document `ADR-9`.
* A slash before a letter of an appendix alone is not seen: `Appendix A/B`.
* The search for identifiers takes quadratic time in a text of many thousand characters that is almost an identifier in very many places, such as `1.1.1…1x` with the form `[0-9]+(?:\.[0-9]+)*`. The default form has no such texts.
* A form that breaks the rules of §3.1, item 2 without being refused, such as one that fits a space, is not found out.

---

## 5. Tests

| ID | Covers | What is asserted |
| :--- | :--- | :--- |
| T-1 | FR-1 | Headings with a letter on each level and in an appendix; two letters, a capital letter and a letter before a digit are no sections; `§2.13`, `§2.13b` and `§2.13b.1` are different; a changed and a removed section with a letter, and the reference to the section around it. |
| T-2 | FR-1 | References with a letter before a period, a comma, `;`, `and`, a dash, an item and the end of the text. |
| T-3 | FR-2 | Every row of the table of §3.3 with every example; each of its texts after a break with and without a comment marker; every example of the rules below the table; near misses that stay explanations. |
| T-4 | FR-2 | Every message of §3.3. |
| T-5 | FR-3 | Forms: another prefix, sections without letters, sections that start with a letter, a form with groups of its own; an invalid one, one that fits an empty text, one that fits nothing but an empty place; both options, each given twice and empty. |
| T-6 | FR-4, FR-5 | In temporary repositories: another prefix with `/` in the identifier; a section form without letters; an invalid form and one that fits an empty text, also without references; identifiers that are equal as numbers; an attached letter after a known and an unknown identifier, together with names of files. |
| T-7 | NFR-4 of SRD-001 v.2.0 | Invalid parameters of the exported functions that this work adds or changes. |

---

## 6. Open Questions

None.

---

## 7. References

* **SAD-001 v.2.1** (`docs/design/SAD-001-references-from-code.md`): the notation of points and references, what a project can set, the division of work.
* **SRD-001 v.2.0** (`docs/design/SRD-001-documents-and-references.md`): the rules that this document extends.

---

## 8. Definition of Done

1. T-1 to T-7 pass with the race detector; `make check` passes.
2. Every added or changed function is covered to at least 80 %.
3. The script passes on its own repository.
4. In a temporary copy of `gobpm` with the titles and the references brought into the notation, the 21 sections with a letter are points, and every reference to them is resolved.
5. The README describes both forms, the letters and the new errors.

---

## 9. Implementation Summary

| Commit | What it does |
| :--- | :--- |
| `b08bb4b` | feat: read section numbers with a letter |
| `cac3e4c` | feat: let a project set the forms of numbers |
| `ef07ac9` | feat: set the forms once in the script |
| `daf2917` | fix: repair what the reviews of the forms found |
| `f380012` | fix: close the gaps of the second review of the forms |
| `e221849` | fix: let the utility check the forms before the script starts |

Results of 2026-12-26:

* `make check` passes. All changed lines that can be covered are covered.
* In a temporary copy of `gobpm`, with the titles and the references brought into the notation, the 21 sections with a letter are points, and none of the references to them is reported. The findings of v0.1.0 are all still there; 15 new ones are references with a slash. The check takes 0.9 s.
* In `idp`, the first consumer, the output is the same as that of v0.1.0.

What the reviews of the code changed in this document: the search for an identifier inside a rejected text (§3.4, item 5), a range after a row and before an own form of a number (§3.3, item 2), an identifier after a slash (§3.3, item 4), the check of the forms without a document (FR-3; §3.4, item 2).
