#!/usr/bin/env bash
# Checks the references to the design documents of this repository and shows
# the places that refer to a changed or removed point.
#
# Usage: refcheck.sh [<main branch>]    (default: master)
#
# The exit code is 0 without wrong references, 1 with wrong references and 2 or
# more if the check could not run. Needs refcheck in PATH, bash 4.4 or newer and
# git with PCRE.

# What a repository adapts. The lists are pathspecs of git.
docs=docs/design
# Files in $docs that are no documents: translations.
not_docs=(":!$docs/ru")
# Files that are searched for references. Everything counts, also tests and
# data: leave a file out only for a reason, and write the reason here.
# Markdown refers to documents with a version, which is an error in code.
# The tests of the utility are full of invented identifiers.
code=(. ":!$docs" ':!*.md' ':!*_test.go')

set -Eeuo pipefail
# The order of the output and the letters in $identifier depend on the locale.
export LC_ALL=C.UTF-8
trap 'echo "refcheck.sh: the command in line $LINENO failed" >&2; exit 2' ERR

# identifier is the rule of the utility for an identifier in a text.
identifier='(?<![\pL\p{Nd}_-])(?:SAD|ADR)-[0-9]++(?:\.[0-9]++)*+(?![\pL\p{Nd}_-])'

root=$(git rev-parse --show-toplevel)
cd "$root"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

# git_list <file> <arguments of git> writes the output of git to the file. A
# warning is a failure too: the list may be incomplete. Code 1 of "git grep"
# means that nothing is found.
git_list() {
  local list=$1 code=0
  shift
  git "$@" >>"$list" 2>"$tmp/messages" || code=$?
  [[ $1 == grep && $code == 1 ]] && code=0
  if [[ $code != 0 || -s $tmp/messages ]]; then
    cat "$tmp/messages" >&2
    echo "refcheck.sh: git $1 failed" >&2
    exit 2
  fi
}

# index <list> <directory> prints "identifier<TAB>path" for every document of
# the list. The list of old files has the excluded ones too, since "git ls-tree"
# knows no exclusions; they are not in the directory.
index() {
  local path heading code
  while IFS= read -r -d '' path; do
    [[ $path == *.md && -f $2$path ]] || continue
    code=0
    heading=$(grep -m 1 '^#' -- "$2$path") || code=$?
    # Code 1 means that there is no such line.
    if ((code > 1)); then
      echo "refcheck.sh: $path cannot be read" >&2
      exit 2
    fi
    if [[ $heading =~ ^#+[[:blank:]]+((SAD|ADR)-[0-9]+(\.[0-9]+)*): ]]; then
      printf '%s\t%s\n' "${BASH_REMATCH[1]}" "$2$path"
    fi
  done <"$1"
}

# paths <index> <identifier> prints the paths of the documents.
paths() {
  awk -F '\t' -v id="$2" '$1 == id { print $2 }' "$1"
}

base=$(git merge-base "${1:-master}" HEAD) || {
  echo "refcheck.sh: no common ancestor with ${1:-master}" >&2
  exit 2
}

# The documents of the common ancestor and of the working copy.
mkdir "$tmp/old" "$tmp/files"
git_list "$tmp/old.list" ls-tree -r -z --name-only "$base" -- "$docs"
if [[ -s $tmp/old.list ]]; then
  git_list "$tmp/old.tar" archive "$base" -- "$docs" "${not_docs[@]}"
  tar -xf "$tmp/old.tar" -C "$tmp/old"
fi
git_list "$tmp/new.list" ls-files -z -co --exclude-standard --deduplicate -- "$docs" "${not_docs[@]}"
index "$tmp/old.list" "$tmp/old/" >"$tmp/old.ids"
index "$tmp/new.list" "" >"$tmp/new.ids"

status=0

for id in $(cut -f 1 "$tmp/new.ids" | sort | uniq -d); do
  echo "$id: the identifier is used by several documents: $(paths "$tmp/new.ids" "$id" | paste -s -d , | sed 's/,/, /g')"
  status=1
done
((status == 0)) || exit "$status"

# Every identifier in the code as "path NUL line NUL identifier". There are two
# searches, since --untracked leaves out a tracked file that .gitignore names.
git_list "$tmp/found" grep -znoIP -e "$identifier" -- "${code[@]}"
git_list "$tmp/found" grep -znoIP --untracked -e "$identifier" -- "${code[@]}"

cut -f 1 "$tmp/old.ids" "$tmp/new.ids" | sort -u >"$tmp/ids"
while IFS= read -r id; do
  : >"$tmp/files/$id"
done <"$tmp/ids"

while IFS= read -r -d '' path && IFS= read -r -d '' line && IFS= read -r id; do
  if [[ -f $tmp/files/$id ]]; then
    printf '%s\0' "$path" >>"$tmp/files/$id"
  else
    printf '%s:%s:%s: no such document\n' "$path" "$line" "$id"
  fi
done <"$tmp/found" >"$tmp/unknown"

while IFS= read -r id; do
  [[ -s $tmp/files/$id ]] || continue
  sort -zu "$tmp/files/$id" >"$tmp/list"
  mapfile -d '' -t files <"$tmp/list"

  versions=()
  old=$(paths "$tmp/old.ids" "$id")
  new=$(paths "$tmp/new.ids" "$id")
  if [[ $old == *$'\n'* && -n $new ]]; then
    echo "refcheck.sh: $id: no comparison, several old documents have the identifier" >&2
  elif [[ -n $old ]]; then
    versions+=(-old "${old%%$'\n'*}")
  fi
  [[ -n $new ]] && versions+=(-new "$new")

  result=0
  refcheck "${versions[@]}" -- "${files[@]}" >"$tmp/output" || result=$?
  if ((result > 1)); then
    echo "refcheck.sh: the check of $id failed" >&2
  # The results of two documents are divided by an empty line.
  elif [[ -s $tmp/output ]]; then
    [[ -s $tmp/printed ]] && echo
    tee "$tmp/printed" <"$tmp/output"
  fi
  ((result <= status)) || status=$result
done <"$tmp/ids"

if [[ -s $tmp/unknown ]]; then
  [[ -s $tmp/printed ]] && echo
  sort -u "$tmp/unknown" | sort -s -t : -k 1,1 -k 2,2n
  ((status > 0)) || status=1
fi

exit "$status"
