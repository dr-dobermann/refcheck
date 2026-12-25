# SAD-001: References from Code to Design Documents

| Field | Value |
|---|---|
| Document ID | SAD-001 |
| Status | Accepted |
| Version | v.2.0 |
| Date | 2026-12-25 |
| Owner | Ruslan Gabitov |

---

## 1. Requirements

1. A reference from code names a decision, not an edition of it: code always follows the current text of the document.
2. After a document changes, every place in code that refers to a changed or removed point is shown together with the old and the new text, so that only these places have to be checked.
3. A reference to a document or a point that does not exist is an error.
4. References are found in any text file, whatever its language or format, in any repository whose design documents are written in Markdown.
5. The utility does not decide whether code conforms to the text, and does not record who has checked it. The reviewer, a person or an agent, does both.
6. The files are independent of each other: what is found in one does not depend on the others, and a failure on one does not hide the results for the rest.
7. A check that is not complete never looks like a clean one: what could not be checked is named.

---

## 2. Considered Alternatives

| Question | Alternative | Reason for the decision |
| :--- | :--- | :--- |
| How to learn that a reference may be outdated | Document version in every reference | Rejected. The version grows for the whole document and does not say whether the named point changed. |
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

---

## 3. Decision

### 3.1. Document, Point and Reference

1. A **document** is a `.md` file in the documents directory whose first heading starts with an identifier: `# ADR-07.02: …`. An identifier is `SAD` or `ADR`, a hyphen and a number: digits, optionally separated by periods. Documents of other kinds, such as an SRD, are not changed after landing, so there are no changes to track. Two documents with the same identifier are an error. The script (§3.3) knows the documents directory and the files in it that are no documents, such as translations.
2. A **point** is a part of a document that can be named:

   | Point | What it is | Notation |
   | :--- | :--- | :--- |
   | Section | A heading that starts with a number, or a heading of an appendix, and everything up to the next heading of the same or a higher level | `§3.1`, `Appendix A.2` |
   | List item | An item of a top-level numbered list in a section, with all its nested content. Its number is the one a reader of the rendered document sees | `§3.1, item 4` |
   | Table row | A row of the body of a table that stands directly in a section, not inside a list item or another block. Its name is the text of the first cell without markup; a row with an empty first cell has no name and is not a point | `§4, row STRUCT-KIND` |

3. A **reference** is a document identifier, optionally followed by a comma and a point: `ADR-07.02, §3.1, item 4`. A reference without a point names the whole document. Several items of one section are written as `§3.1, items 1 and 3`. Several points of one document are separated by a comma, a semicolon or `and`: `ADR-07.02, §3.1 and §3.2, item 1`. An item or a row belongs to the section right before it: here, to `§3.2`. A range (`§3.1–3.2`, `items 1–3`) is an error. Text after the last point is an explanation and is not part of the reference.
4. A reference from code contains no document version: with a version it is an error. References between documents may carry one; the utility does not check them.
5. If a document has two sections with the same number, or a section has two items with the same number or two rows with the same name, they cannot be named and are not points: a reference to them is an error. A reference to the section that contains the items or rows stays correct.
6. References are searched for in the whole text of code files, whatever the language: in practice they stand in comments and in strings. A reference may be broken between lines: the line break and the comment marker at the start of the next line count as a space.
7. The requirements document settles the exact forms: which headings start a section or an appendix, the grammar of a reference with the end of a row name, what counts as a version, and the comment markers.

### 3.2. Change of a Point

1. The **old** version of a document is compared with the **new** one. For the work on a branch the old version is that of the **base**, the common ancestor of the branch and the main branch, and the new one is that of the working copy.
2. A point is **changed** if both versions have it and its own text differs, and **removed** if only the old version has it. A point that only the new version has is not reported by itself: it changes the section that contains it.
3. The **own text** of a point is its text in which every point inside it is replaced by the number or the name of that point. A new, removed or moved list item is therefore a change of the section, and a new text of an item is a change of the item only. Everything that is not a point stays in the own text of the section: bulleted and nested lists, rows without a name, and items, rows and sections that cannot be named (§3.1, item 5). The text outside every section, such as the table with the status of the document, belongs to no point, and a change of it is not reported. The same holds for a section that cannot be named and stands in no other section.
4. The comparison ignores line breaks, the number of spaces and the versions in references to other documents: a new version of another document changes no rule of this one.
5. A change of a point **affects** a reference to that point, to a section that contains it, or to the whole document. If both versions exist, the whole document is also affected by a section that only the new version has.
6. A reference that breaks the notation of §3.1, such as one with a version or a range, is only reported as wrong. What it names is certain only after its correction, so no change affects it until then.

### 3.3. Division of Work

| Part | Responsibility |
| :--- | :--- |
| Utility `refcheck` | Handles one document per run: parses its versions into points, finds the references to it in the given code files, reports wrong references and the places that a change affects. It reads only the files it is given, starts no other program and writes no files. |
| Script | Knows the repository: finds the documents, takes their old versions from git, chooses the code files, starts the utility for every document. It reports two documents with one identifier and references to a document that does not exist, since one run of the utility cannot see them; for that it knows the form of an identifier, but not of a point. |
| Reviewer | Compares the shown places with the new text, corrects the code, keeps the account of what has been checked. |

1. The script matches the versions of a document by its identifier, so a document may be renamed or moved. A document without an old version is only checked for wrong references; for one without a new version every reference is wrong.
2. The place of a reference is a file and a line. For Go the utility also names the declaration, such as a function, that the reference belongs to: a reviewer works with declarations, and the first consumer is written in Go.
3. The script passes every text file except the documents: a test, a configuration or a data file depends on a decision as code does. A file is left out only for a reason that the repository states in its script. What to do with a shown place is decided by the one who runs the check.
4. A wrong reference makes the check fail. A place affected by a change does not: it stays in the output as long as the branch exists, also after it has been checked. A reference to a removed point is both: it is wrong and is shown with the removed text.

### 3.4. Course of a Check

```mermaid
flowchart TD
    D["old and new version of the document"] --> C["criteria: which references are wrong, which changes affect them"]
    C -->|"the same for every file"| K["check of one file"]
    F["list of files"] -->|"file by file"| K
    K -->|"wrong or affected references"| R["report of the file"]
    K -->|"nothing"| N["silence"]
    K -->|"failure"| E["name of the file and the reason"]
    R --> S["outcome of the whole check"]
    N --> S
    E --> S
```

1. The document gives the **criteria**: which references are wrong and which changes affect them. The criteria know nothing of the files, and no file changes them. If the document cannot be read, nothing is checked.
2. The criteria are applied to every file of the list on its own. The choice of the files is not a part of this step (§3.3).
3. The **report** of a file has its wrong references, the changes that affect it with the old and the new text, and their places. It is shown as a whole as soon as the file is checked, and is enough to correct the file without the reports of the others.
4. A file without wrong and without affected references is not mentioned. On request it is named too, together with the numbers of files that were checked, that have a report, that have wrong references and that failed.
5. A file that cannot be checked is named with the reason, and the check goes on.
6. The outcome of the whole check is one of three: **incomplete**, if the references of any file or to any document could not be checked, whatever has been found; otherwise **wrong references**; otherwise **clean**. The script takes the worst outcome of its runs.
7. The same files and versions give the same output in the same order.

---

## 4. Consequences

* The more precise the reference, the fewer needless checks.
* Code without a reference is not found, whatever it depends on.
* Inserting an item in the middle of a list shifts the numbers of the following ones. All of them count as changed, and references to them are shown. Adding a new item at the end is cheaper.
* Nothing prevents the acceptance of a document while places remain unchecked.
* The code of a parallel branch may have relied on text that the main branch has already changed. After a rebase this is not seen, because the base is already new. Mitigation: after a rebase, run the script with the previous base.
* A change that affects many files is shown with its text in the report of each of them.
* Every repository needs a script. This repository holds one that can be copied.

---

## 5. Revision History

| Version | Date | Author | Description |
|---|---|---|---|
| v.1.0 | 2026-12-24 | Ruslan Gabitov | Initial version. |
| v.1.1 | 2026-12-24 | Ruslan Gabitov | Appendices are sections; one reference may name several points; ranges and repeated section numbers are errors; items and rows that cannot be named belong to the own text of the section; what the requirements document settles is named. |
| v.2.0 | 2026-12-25 | Ruslan Gabitov | One document per run; git and the choice of files move to a script; change lists, marks and the conditions on the status of a document are dropped; the declaration of a Go reference is named; the course of a check, its reports by file and its outcome are decided (§3.4). |
