#!/bin/sh
# A per-change check enforcing decision B: fails if any given file calls fmt.Println.
status=0
for file in "$@"; do
  if grep -q "fmt\.Println" "$file"; then
    echo "$file: fmt.Println is not allowed; use log.Printf" >&2
    status=1
  fi
done
exit $status
