# SAD-001: References to Design Documents

| Field | Value |
|---|---|
| Document ID | SAD-001 |
| Status | Draft |
| Version | v.2.2 |
| Date | 2026-12-28 |
| Owner | Ruslan Gabitov |

---

## 1. Requirements

1. A reference from code names a decision, not an edition of it: code always follows the current text of the document.
2. After a document changes, every place in code that refers to a changed or removed point is shown together with the text of the point in each version that has it, so that only these places have to be checked.
3. A reference to a document or a point that does not exist is an error.
4. References are found in any text file, whatever its language or format, in any repository whose design documents are written in Markdown.
5. The utility does not decide whether code conforms to the text, and does not record who has checked it. The reviewer, a person or an agent, does both.
6. The files are independent of each other: what is found in one does not depend on the others, and a failure on one does not hide the results for the rest. Only the list of item 9 and the outcome of the whole check with its numbers need all the files.
7. A check that is not complete never looks like a clean one: what could not be checked is named.
8. A reference between documents may name the version that its author has read. If the document has another version now, the reference is an error: its author has to read the document again.
9. On request the points of a document that nothing refers to are listed: the rules without a test, the points that a table of cases has missed.

---

## 2. Considered Alternatives

| Question | Alternative | Reason for the decision |
| :--- | :--- | :--- |
| How to learn that a reference from code may be outdated | Document version in every reference | Rejected. The version grows for the whole document and does not say whether the named point changed. |
| | Hash of the point in every reference | Rejected. Every edit of a document would change all the code that refers to it. |
| | **Comparison of the old and the new version of the document (Chosen)** | References stay short, and nothing has to be stored. |
| What the utility receives | Nothing: it calls git and walks the repository itself | Rejected. The rules of git, its environment and its failures become a part of the utility, and another way to choose the files or the old version needs a new build. |
| | A diff of the document | Rejected. A diff names lines, not points: the old text is needed to know which point a line belonged to. |
| | All documents at once | Rejected. The utility would need the list of documents and its rules, while one run takes milliseconds. |
| | **One document in two versions and the code files (Chosen)** | The utility only reads the files it is given. A script chooses them and is changed without a build. |
| What to do with a checked place | A list next to the document with a mark for every checked file | Rejected. It needs a format, a history and commands of its own, and a mark proves only that somebody looked. |
| | **Nothing: the reviewer keeps the account (Chosen)** | A stricter control can be added to the script without a change of the utility. |
| How to arrange the results | By the changed point, with the places of all files under it | Rejected. The text of a change stands there once, but all the results have to be collected before the first one is shown. |
| | **By the file (Chosen)** | The result for a file is shown as soon as it is ready and is enough to correct that file. The text of a change is repeated for every file that it affects. |
| What to do if a file cannot be checked | Stop | Rejected. One file hides the results for all the others. |
| | **Name it, go on, and report the check as incomplete (Chosen)** | The reviewer can work with the rest at once. |
| How to name several points of a document | One point in every reference | Rejected. The identifier would be repeated for every point. |
| | A range | Rejected. A point inserted into the range would change what the reference names, while the code stays the same. |
| | **An enumeration (Chosen)** | Short, and every point is named and checked on its own. |
| What to do with repeated numbers and names in a document | An error in the document | Rejected. The documents of the first consumer have 45 such places, and no reference in its code names one of them. |
| | **They cannot be named (Chosen)** | Only a reference to such a place is an error. |
| Which section numbers can be named | Digits only | Rejected. A section inserted later may get a letter, so that its neighbours keep their numbers: the documents of the second consumer have 21 such sections. Accepted documents refer to them and are not edited, so new numbers are no way out. |
| | One wider form for all | Rejected. A form that fits every project takes mistakes of the others for numbers. |
| | **A default with letters that a project can replace (Chosen)** | A project with other numbers names exactly what it uses. A project can replace the form of an identifier too; its default has no letters. |
| What else of the notation a project can set | The comma, the sign `§`, the words | Rejected. They tell a wrong reference from an explanation, and code, unlike an accepted document, can always be corrected. |
| | **Nothing (Chosen)** | One notation in all projects. |
| Where a project sets the forms | A configuration file that the utility reads | Rejected. The script needs the form of an identifier too, so it would have to read the same file. |
| | **In the script, which passes them to the utility (Chosen)** | Each form stands once, next to the other settings of the project. |
| What to do with text attached to a number, as in `§2.13zz` | Read the number and take the rest for an explanation | Rejected. A wrong reference passes, and nobody looks at it. |
| | **An error (Chosen)** | A needless correction costs less than a wrong reference that passes. |
| What to do with text attached to an identifier, as in `ADR-07.02x` | Take it for another word | Rejected. A mistake in the identifier hides the whole reference. |
| | An error for `-` and `_` too | Rejected. Names of files with an identifier stand in code, and they are no references. |
| | **An error for a letter only (Chosen)** | A mistake is found, and the names of files stay out. |
| What to do with an item or a row without a section, as in `ADR-07.02, item 4` | Read it as a reference to the whole document with an explanation | Rejected. The author takes the item for checked, and nothing has checked it. |
| | **An error (Chosen)** | The code of the first two consumers has no such reference, so nothing has to be rewritten. The same holds for a nested item. |
| What an outdated version in a reference between documents is | A warning that does not make the check fail | Rejected. In an automatic check nobody reads it, and the reference stays outdated. |
| | A mistake of the notation, as a version in code is | Rejected. No change affects such a reference (§3.2, item 6). After an amendment every version is outdated, so the places that rely on the changed point would never be shown. |
| | **A wrong reference that a change still affects (Chosen)** | The check fails, and the changed points stand next to the places that rely on them. |
| How accepted documents that are not edited keep their old versions | A mark in the document that the utility reads | Rejected. The utility would need the statuses of a project. |
| | **The script does not pass them (Chosen)** | The choice of files belongs to the script already. |
| Where the current version of a document is read from | A form set by the project | Rejected for now. The documents of the first two consumers have one and the same row. |
| | **The row `Version` of the first table (Chosen)** | Nothing has to be set. |
| Which reference counts for a point in the list of points without one | Also one to a section around the point | Rejected. One reference to the section would hide all its points that were missed. |
| | **Only one to the point itself (Chosen)** | The list is longer, but nothing is missing from it without a word. |
| What to do with marks of Markdown in a reference | An error | Rejected. In Markdown a name is naturally written as code, and it is seen by a reader without the marks. |
| | An explanation | Rejected. In `**ADR-07.02**, §9` the section would not be checked, and nobody would know. |
| | **They are ignored (Chosen)** | The reference is read as a reader of the rendered text sees it. |

---

## 3. Decision

### 3.1. Document, Point and Reference

1. A **document** is a `.md` file in the documents directory whose first heading starts with an identifier and a colon right after it: `# ADR-07.02: …`. By default an identifier is `SAD` or `ADR`, a hyphen and a number: digits without letters, optionally separated by periods. A project can set another form (item 8). Documents of other kinds, such as an SRD, are not changed after landing, so there are no changes to track. Two documents with the same identifier are an error. The script (§3.3) knows the documents directory and the files in it that are no documents, such as translations.
2. A **point** is a part of a document that can be named:

   | Point | What it is | Notation |
   | :--- | :--- | :--- |
   | Section | A heading that starts with a section number (item 8), or a heading of an appendix, and everything up to the next heading of the same or a higher level | `§3.1`, `§2.13b`, `Appendix A.2` |
   | List item | An item of a top-level numbered list in a section, with all its nested content. Its number is the one a reader of the rendered document sees | `§3.1, item 4` |
   | Table row | A row of the body of a table that stands directly in a section, not inside a list item or another block. Its name is the text of the first cell as a reader of the rendered document sees it, commas and the word `and` included; a row with an empty first cell has no name and is not a point. A reference repeats the name with the same letters in the same case; the number of spaces between words does not matter. The name in a reference is the longest one that a row of the section has in either version; if none fits, the reference is wrong and ends there | `§4, row STRUCT-KIND` |

3. A **reference** is a document identifier, optionally followed by a comma and a point: `ADR-07.02, §3.1, item 4`. A reference without a point names the whole document. Several items of one section are written as `§3.1, items 1 and 3`. Several points of one document are separated by a comma, a semicolon or `and`: `ADR-07.02, §3.1 and §3.2, item 1`. An item or a row belongs to the section right before it: here, to `§3.2`. A range (`§3.1–3.2`, `items 1–3`) is an error. Text after the last point is an explanation and is not part of the reference, except for the errors of item 10.
4. A reference from code contains no document version: with a version it is an error. A reference between documents may have one right after the identifier: `ADR-07.02 v.3, §3.1`. Then its points are searched for in the current text, as without a version, and the version is compared with that of the document. Another one, older or newer, is **outdated**, and the reference is wrong. The version of a document is the one in the row `Version` of its first table. Whether references may have versions is told to the utility for a whole run. In a run that allows them a document without a version is one that cannot be read (§3.4, item 1): nothing is checked, whether a reference has a version or not.
5. If a document has two sections with the same number, or a section has two items with the same number or two rows with the same name, they cannot be named and are not points: a reference to them is an error. A reference to the section that contains the items or rows stays correct. If a section cannot be named, its items and rows are not points either, and a reference to them is an error.
6. References are searched for in the whole text of code files, whatever the language: in practice they stand in comments and in strings. A reference may be broken between lines: the line break and the comment marker at the start of the next line count as a space.
7. The requirements document settles the exact forms: which headings start a section or an appendix, the grammar of a reference with the end of a row name, what counts as a version, when two versions are equal, which marks of Markdown are ignored and where, which characters before a point are an error and which end the reference, the comment markers, how a form is written, where spaces may stand around a slash, and what counts as a declaration of Go (§3.3, item 2).
8. A project can set two forms: that of an identifier and that of a **section number**. By default a section number is made of parts separated by periods, and a part is digits with at most one letter `a`–`z` right after them: `2.7a`, `2.13b.1e`. A form holds for documents and references alike, and for both versions of a document. In an appendix the part after the letter of the appendix and a period has the form of a section number: `Appendix A.2b`. A form that is not valid, or that fits an empty text, is refused, and nothing is checked. The rest of the notation is the same in all projects; the numbers of items are digits only.
9. Section numbers are compared as they are written: `§2.13`, `§2.13b` and `§2.13b.1` are three different sections. Which section contains another is decided by the levels of their headings, not by their numbers.
10. What looks like an identifier or a point but is not written by the notation is an error, not an explanation. Points are looked for only in a reference, that is after an identifier: `§2.13zz` alone is not reported.
    * a letter right after a whole identifier: `ADR-07.02x`. With `-` or `_` after it, it is a part of a longer name, such as that of a file, and no reference: `ADR-07.02-rules.md`;
    * a letter, a digit or `_` right after a whole section number (item 8) or the number of an item: `§2.13zz`, `§2.13b1`, `item 1b`;
    * a slash between points: `§2.2/§2.3`, `item 1/2`;
    * the sign `§` without a section number where a point may stand: `ADR-07.02, §abc`;
    * an item or a row without a section right before it: `ADR-07.02, item 4`, `§3.1, item 1; item 2`. Every section has its own item 4, so the first names none; the second has one notation, `§3.1, items 1 and 2` (item 3);
    * a number of a nested item: `item 1.6`. Only the items of a top-level list are points, and the reference names the one that contains it: `item 1`;
    * a point with something else than the comma or another separator of item 3 before it, such as a space alone, a parenthesis, a colon, a dash or a slash: `ADR-07.02 §3.1`, `ADR-07.02 (§3.1)`, `ADR-07.02: §3.1`, `§3.1, (item 4)`;
    * a second version: `ADR-07.02 v.2 and v.3`. A reference names one.
11. Marks of Markdown in a reference, those of code, of bold and italic text and of a link, are ignored in every file: `` **ADR-07.02**, §4, row `STRUCT-KIND` `` names the row `STRUCT-KIND`. The identifier itself is found by its own characters only, so with `_` next to it, as in `_ADR-07.02_`, it is a part of a longer name (item 10).

### 3.2. Change of a Point

1. The **old** version of a document is compared with the **new** one. For the work on a branch the old version is that of the **base**, the common ancestor of the branch and the main branch, and the new one is that of the working copy.
2. The points of the two versions are matched by their numbers and names. A point is **changed** if both versions have it and its own text differs, and **removed** if only the old version has it. A point that only the new version has is not reported by itself: it changes the section that contains it.
3. The **own text** of a point is its text in which every point inside it is replaced by the number or the name of that point. The number of a list item is not a part of its own text. A new or removed list item is therefore a change of the section, and a new text of an item is a change of the item only. A move inside one list changes the items whose numbers now stand at another text, and not the section; a move to another section changes both sections. Everything that is not a point stays in the own text of the innermost point that contains it, an item, a row or a section: bulleted and nested lists, rows without a name, and items, rows and sections that cannot be named (§3.1, item 5). The text outside every section, such as the table with the status of the document, belongs to no point, and a change of it is not reported. The same holds for a section that cannot be named and stands in no other section.
4. The comparison ignores line breaks, the number of spaces and the versions in references to other documents: a new version of another document changes no rule of this one.
5. A change of a point **affects** a reference to that point, to a section that contains it, or to the whole document. The whole document is also affected by a section that only the new version has: if no other section contains it, it changes no point and would stay unseen. A reference to the whole document is shown once, as affected by a change of the document, however many points have changed. In the document itself its identifier alone, without a point and a version, is its name, as in its title: no change affects it.
6. A reference that breaks the notation of §3.1, such as one with a range or, in code, with a version, is only reported as wrong. What it names is certain only after its correction, so no change affects it until then. An outdated version (§3.1, item 4) does not break the notation: a change affects such a reference as any other.

### 3.3. Division of Work

| Part | Responsibility |
| :--- | :--- |
| Utility `refcheck` | Handles one document per run: parses its versions into points, finds the references to it in the given files, reports wrong references and the places that a change affects, and on request lists the points without a reference. It reads only the files it is given, starts no other program and writes no files. |
| Script | Knows the repository: finds the documents, takes their old versions from git, chooses the code files and the documents whose references are checked, starts the utility for every document. It reports two documents with one identifier and references to a document that does not exist, since one run of the utility cannot see them; for that it uses the form of an identifier. An identifier with a letter attached (§3.1, item 10) names no document either, so the script reports it, and the utility does not. It holds both forms that a project can set (§3.1, item 8) and passes them to the utility. |
| Reviewer | Compares the shown places with the new text, corrects the code, keeps the account of what has been checked. |

1. The script matches the versions of a document by its identifier, so a document may be renamed or moved. For a document without an old version there is no comparison; for one without a new version every reference is wrong.
2. The place of a reference is a file and the line of its identifier. For Go the utility also names the declaration, such as a function, that the reference belongs to: a reviewer works with declarations, and the first consumer is written in Go. A reference outside every declaration, or in a file that Go cannot parse, has only the file and the line; this is no failure.
3. The script passes every text file outside the documents directory: a test, a configuration or a data file depends on a decision as code does. A file is left out only for a reason that the repository states in its script. What to do with a shown place is decided by the one who runs the check.
4. A wrong reference makes the check fail. A place affected by a change does not: it stays in the output as long as the branch exists, also after it has been checked. A reference to a removed point is both: it is wrong and is shown with the removed text.
5. The repository lists in its script the documents whose references are checked with their versions (§3.1, item 4). At first the list is empty: a repository may have many outdated references, and it decides when to correct them. Accepted documents that are not edited any more stay out of the list. The files of this list are checked in runs of their own, since versions are allowed in them and not in code.

### 3.4. Course of a Check

```mermaid
flowchart TD
    D["old and new version of the document"] --> C["criteria: which references are wrong, which changes affect them"]
    C -->|"the same for every file"| K["check of one file"]
    F["list of files"] -->|"file by file"| K
    K -->|"points that are referred to"| U["on request: points without a reference"]
    C -->|"points of the document"| U
    K -->|"wrong or affected references"| R["report of the file"]
    K -->|"nothing"| N["silence"]
    K -->|"failure"| E["name of the file and the reason"]
    R --> S["outcome of the whole check"]
    N --> S
    E --> S
```

1. The document gives the **criteria**: which references are wrong and which changes affect them. The criteria know nothing of the files, and no file changes them. If the document cannot be read, nothing is checked.
2. The criteria are applied to every file of the list on its own. The choice of the files is not a part of this step (§3.3).
3. The **report** of a file has its wrong references, the changes that affect it, and their places. A change of a point has the own text of the point (§3.2, item 3) in each version that has it; a change of the whole document (§3.2, item 5) has none. It is shown as a whole as soon as the file is checked.
4. A file without wrong and without affected references is not mentioned. On request it is named too, together with the numbers of files that were checked, that have a report, that have wrong references and that failed.
5. A file that cannot be checked is named with the reason, and the check goes on.
6. The outcome of the whole check is one of three: **incomplete**, if the references of any file or to any document could not be checked, whatever has been found; otherwise **wrong references**; otherwise **clean**. The script takes the worst outcome of its runs.
7. The same files and versions give the same output in the same order.
8. The list of points without a reference is limited to a kind of point and, if wanted, to a section. It names the points of the new version to which no file has a correct reference; an outdated version does not matter here. A reference to a section does not count for the points inside it. The sections, items and rows that are no points because they cannot be named (§3.1, item 5) are listed too and marked so: no reference can cover them. The list stands after all the reports and does not change the outcome. If any file could not be checked, there is no list, and this is said: it would name points that the file may refer to. The list is that of one run, and the one who asks for it chooses the files, such as the tests alone. The script does not ask for it.

---

## 4. Consequences

* The more precise the reference, the fewer needless checks.
* Code without a reference is not found, whatever it depends on.
* Two numbered lists in one section repeat their numbers, so the items with these numbers cannot be named, and a second list added later makes the references to them wrong. The author divides the section or continues the numbers.
* Inserting an item in the middle of a list shifts the numbers of the following ones. All of them count as changed, and references to them are shown. Adding a new item at the end is cheaper.
* Nothing prevents the acceptance of a document while places remain unchecked.
* The code of a parallel branch may have relied on text that the main branch has already changed. After a rebase this is not seen, because the base is already new. Mitigation: after a rebase, run the script with the previous base.
* A change that affects many files is shown with its text in the report of each of them.
* A mistake in a form set by a project can hide references: what does not match the form of an identifier is not found.
* Another form of section numbers changes which headings are points. The old and the new version are read with the same form, so the change of a form alone is not reported as a change of a document.
* When the version of a document rises, every reference with the old one becomes wrong, also if its point has not changed. The report shows which of them a change affects; the others need only the new version.
* A row of a revision history that names an old version of another document is an outdated reference too. In a document that is checked, such a row names the other document without a version.
* Every repository needs a script. This repository holds one that can be copied.

---

## 5. Revision History

| Version | Date | Author | Description |
|---|---|---|---|
| v.1.0 | 2026-12-24 | Ruslan Gabitov | Initial version. |
| v.1.1 | 2026-12-24 | Ruslan Gabitov | Appendices are sections; one reference may name several points; ranges and repeated section numbers are errors; items and rows that cannot be named belong to the own text of the section; what the requirements document settles is named. |
| v.2.0 | 2026-12-25 | Ruslan Gabitov | One document per run; git and the choice of files move to a script; change lists, marks and the conditions on the status of a document are dropped; the declaration of a Go reference is named; the course of a check, its reports by file and its outcome are decided (§3.4). |
| v.2.1 | 2026-12-26 | Ruslan Gabitov | Section numbers may have letters; a project can set the forms of an identifier and of a section number; text attached to an identifier or a number, a slash between points, `§` without a number, an item or a row without a section and a nested item are errors (§3.1, items 8 to 10); what was left unsaid about names, moves and the texts in a report is stated. |
| v.2.2 | 2026-12-28 | Ruslan Gabitov | References between documents may have a version, which is compared with the current one (§3.1, item 4); marks of Markdown are ignored (§3.1, item 11); a point without a comma and a second version are errors (§3.1, item 10); the points without a reference are listed on request (§3.4, item 8); the script has a list of documents to check (§3.3, item 5). |
