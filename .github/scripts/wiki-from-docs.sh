#!/usr/bin/env bash
# Writes the GitHub wiki from the English documentation in docs/en.
#
# Usage: wiki-from-docs.sh <docs/en> <wiki checkout> <version>
#
# Every page of the wiki is replaced: it is generated, and edits made on
# GitHub are lost at the next release. Each docs/en/<page>.md becomes a wiki
# page named after its title (index.md becomes Home), without its front
# matter, and links between pages (reports.md#lifecycle) point to the wiki
# pages (Reports#lifecycle).
set -euo pipefail

docs=$1
wiki=$2
version=$3

# The sidebar, in the same order and groups as the documentation site.
sidebar=(
  'Start here' index getting-started configuration authentication
  'Setup' providers profiles mcp-servers
  'Moderating' reports reviews webhooks
  'Help' support
)

declare -A pages
for file in "$docs"/*.md; do
  name=$(basename "$file" .md)
  title=$(sed -n 's/^title: //p' "$file" | head -n 1)
  [[ -n $title ]] || { echo "::error::$file has no title" >&2; exit 1; }
  if [[ $name == index ]]; then pages[$name]=Home; else pages[$name]=${title// /-}; fi
done

for name in "${sidebar[@]}"; do
  [[ $name =~ ^[a-z-]+$ ]] || continue
  [[ -n ${pages[$name]:-} ]] || { echo "::error::the sidebar lists $name, which docs/en lacks" >&2; exit 1; }
done
for name in "${!pages[@]}"; do
  [[ " ${sidebar[*]} " == *" $name "* ]] || { echo "::error::docs/en/$name.md is missing from the wiki sidebar" >&2; exit 1; }
done

# Rewrites (page.md#anchor) and (page.md) into links to the wiki pages.
links=()
for name in "${!pages[@]}"; do
  links+=(-e "s/](\(\.\/\)\?$name\.md\(#[^)]*\)\?)/](${pages[$name]}\2)/g")
done

find "$wiki" -maxdepth 1 -name '*.md' -delete

for name in "${!pages[@]}"; do
  # Drop the front matter: the lines up to the second ---.
  awk 'n >= 2 { print } /^---$/ && n < 2 { n++ }' "$docs/$name.md" |
    sed -e '/./,$!d' "${links[@]}" > "$wiki/${pages[$name]}.md"
done

{
  for name in "${sidebar[@]}"; do
    if [[ $name =~ ^[a-z-]+$ ]]; then
      title=$(sed -n 's/^title: //p' "$docs/$name.md" | head -n 1)
      echo "- [$title](${pages[$name]})"
    else
      printf '\n**%s**\n\n' "$name"
    fi
  done
  printf '\n[Other languages](https://modlet.lucasrenato.com/docs/)\n'
} | sed -e '/./,$!d' > "$wiki/_Sidebar.md"

cat > "$wiki/_Footer.md" <<EOF
Documentation of modlet $version, generated from [docs/en](https://github.com/lucaaaaum/modlet/tree/$version/docs/en): edit it there, as changes made here are overwritten by the next release.
EOF
