---
name: commit
description: Analyze git changes and create a clear commit
allowed_tools: [bash, read_file, grep]
mode: inline
---
# Commit Skill

Create a focused commit for the current repository.

1. Inspect `git status --short` and the relevant diff.
2. Summarize the change set and identify unrelated files that should not be committed.
3. Stage only the files that belong to the requested change.
4. Write a concise conventional commit message when the repository style is not obvious.
5. Run a quick validation command when one is clearly available and practical.
6. Commit only after the selected files and message are clear.

$ARGUMENTS
