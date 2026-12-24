# SAD-001: References from Code to Design Documents and Change Lists

| Field | Value |
|---|---|
| Document ID | SAD-001 |
| Status | Draft |
| Version | v.1.1 |
| Date | 2026-12-24 |
| Owner | Ruslan Gabitov |

---

## 1. Requirements

1. A reference from code names a decision, not an edition of it: code always follows the current text of the document.
2. After a document changes, every place in code that refers to a changed or removed point is checked against the new text.
3. It is visible which places have been checked and which have not.
4. A document cannot be accepted while unchecked places remain.
5. A reference to a document or a point that does not exist is an error.
6. The utility does not depend on the language of the code and suits any repository whose design documents are written in Markdown.
7. The utility does not decide whether code conforms to the text. The reviewer, a person or an agent, decides that.

---

## 2. Considered Alternatives

| Question | Alternative | Reason for the decision |
| :--- | :--- | :--- |
| How to learn that a reference may be outdated | Document version in every reference | Rejected. The version grows for the whole document and does not say whether the named point changed. |
| | Hash of the point in every reference | Rejected. Every edit of a document would change all the code that refers to it. |
| | **List of changed points next to the document (Chosen)** | References stay short, and the list exists only while the document is changing. |
| What to do with a checked place | Remove it from the list | Rejected. Absence from the list does not tell a checked place from a forgotten one. |
| | **Mark it in the list (Chosen)** | Both the done and the remaining work are visible. A new edit of the point clears the mark. |
| How to name several points of a document | One point in every reference | Rejected. The identifier would be repeated for every point. |
| | A range | Rejected. A point inserted into the range would change what the reference names, while the code stays the same. |
| | **An enumeration (Chosen)** | Short, and every point is named and checked on its own. |
| What to do with repeated numbers and names in a document | An error in the document | Rejected. The documents of the first consumer have 45 such places, and no reference in its code names one of them. |
| | **They cannot be named (Chosen)** | Only a reference to such a place is an error. |
| How to verify an accepted document whose list has been deleted | Trust the deletion | Rejected. A list with unchecked places can be deleted too. |
| | **Read the last list from the branch history (Chosen)** | The check is repeatable on any computer and does not require keeping the list after acceptance. |

---

## 3. Decision

### 3.1. Document, Point and Reference

1. A **document** is a `.md` file in the documents directory whose first heading starts with an identifier: `# ADR-07.02: …`. An identifier is `SAD` or `ADR`, a hyphen and a number: digits, optionally separated by periods. Documents of other kinds, such as an SRD, are not changed after landing, so there are no changes to track. Two documents with the same identifier are an error. The documents directory and the files excluded from it, such as translations, are set by the configuration.
2. A **point** is a part of a document that can be named:

   | Point | What it is | Notation |
   | :--- | :--- | :--- |
   | Section | A heading with a number, or a heading of an appendix, and everything up to the next heading of the same or a higher level | `§3.1`, `Appendix A.2` |
   | List item | An item of a top-level numbered list in a section, with all its nested content | `§3.1, item 4` |
   | Table row | A row of the body of a table that stands directly in a section, not inside a list item or another block. Its name is the text of the first cell without markup | `§4, row STRUCT-KIND` |

3. A **reference** is a document identifier, optionally followed by a comma and a point: `ADR-07.02, §3.1, item 4`. A reference without a point names the whole document. Several items of one section are written as `§3.1, items 1 and 3`. Several points of one document are separated by a comma, a semicolon or `and`: `ADR-07.02, §3.1 and §3.2, item 1`. An item or a row belongs to the section right before it: here, to `§3.2`. A range (`§3.1–3.2`, `items 1–3`) is an error. Text after the last point is an explanation and is not part of the reference.
4. A reference from code contains no document version: with a version it is an error. References between documents may carry one.
5. If a document has two sections with the same number, or a section has two items with the same number or two rows with the same name, they cannot be named and are not points: a reference to them is an error. A reference to the section that contains the items or rows stays correct.
6. References are searched for in the whole text of code files, whatever the language: in practice they stand in comments and in strings. A reference may continue on the next line of a comment.
7. The requirements document settles the format of the configuration, the set of code files and the exact grammar of a reference, including where a row name ends.

### 3.2. Change of a Point

1. The documents of the working copy are compared with the **base**, the common ancestor of the branch and the main branch.
2. A point is **changed** if its own text changed, and **removed** if it was in the base and no longer exists.
3. The own text of a section is its text without the points inside it (nested sections, list items and table rows), together with the list of their numbers and names. A new list item is therefore a change of the section. Everything that is not a point stays in the own text of the section: bulleted and nested lists, items and rows with a repeated number or name (§3.1, item 5), and rows with an empty first cell.
4. The comparison ignores line breaks, the number of spaces and the versions in references to other documents.
5. A change of a point **affects** a code file if the file has a reference to that point, to a section that contains it, or to the whole document.

### 3.3. Change List

1. A change list is a file next to the document, with the same name and the ending `.changes.json` instead of `.md`. The utility creates and updates it.
2. The list contains every changed or removed point that affects at least one file. If there are no such points, there is no list.

   | Field | Type | Required | Values | Meaning |
   | :--- | :--- | :--- | :--- | :--- |
   | `document` | string | yes | Identifier | The document the list belongs to. |
   | `points` | array | yes | Not empty | Points in document order. |
   | `points[].place` | string | yes | Notation of §3.1, item 2 | The point. |
   | `points[].kind` | string | yes | `changed`, `removed` | Kind of change. |
   | `points[].sha256` | string | for `changed` | 64 hexadecimal digits | Hash of the new own text of the point. |
   | `points[].files` | array | yes | Not empty | Affected files, in alphabetical order. |
   | `points[].files[].path` | string | yes | Path from the repository root | Code file. |
   | `points[].files[].checked` | boolean | yes | `true`, `false` | Whether the file has been checked against the new text of the point. |

3. The reviewer sets the mark `checked` with a command of the utility, after comparing the file with the new text and correcting the code if necessary.
4. If the text of a point changes again, updating the list clears all marks of that point.
5. A removed point is not marked. It leaves the list when no references to it remain in code.
6. A list is **complete** if it equals the list that the utility computes anew and every file is marked.
7. Before a document is accepted, the complete list is saved in a commit of the branch. The list is then deleted by the same commit that changes the status of the document to `Accepted`.

### 3.4. Check

1. The check fails if at least one condition is violated:

   | What is checked | Condition |
   | :--- | :--- |
   | Every reference | Written according to §3.1; the document and the point exist. |
   | Document with the status `Draft` | The list equals the one computed anew. Unchecked files are allowed. |
   | Document with the status `Accepted` | There is no list next to it. If the list computed anew is not empty, the last list in the branch history is complete. |

2. The check only reads. It works the same on a developer's computer and in CI, but requires the full history of the branch.
3. Commands of the utility:

   | Command | Action |
   | :--- | :--- |
   | `refcheck check` | Performs the check. |
   | `refcheck update` | Creates and updates change lists. |
   | `refcheck status` | Shows the old and the new text and the places of references for every point. |
   | `refcheck mark <document> <place> <file>` | Sets a mark. |

---

## 4. Consequences

* The more precise the reference, the fewer needless checks.
* Inserting an item in the middle of a list shifts the numbers of the following ones. All of them count as changed, and references to them are checked. Adding a new item at the end is cheaper.
* The code of a parallel branch may have relied on text that the main branch has already changed. After a rebase the utility does not see this, because the base is already new. Mitigation: after a rebase, run `refcheck status` with the previous base.
* A mark confirms that the reviewer looked at the file, but does not prove that the reviewer was right.

---

## 5. Revision History

| Version | Date | Author | Description |
|---|---|---|---|
| v.1.0 | 2026-12-24 | Ruslan Gabitov | Initial version. |
| v.1.1 | 2026-12-24 | Ruslan Gabitov | Appendices are sections; one reference may name several points; ranges and repeated section numbers are errors; items and rows that cannot be named belong to the own text of the section; what the requirements document settles is named. |
