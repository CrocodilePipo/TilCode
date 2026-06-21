---
name: test
description: Run project tests and analyze failures
allowed_tools: [bash, read_file, grep, glob]
mode: inline
---
# Test Skill

Find the project's likely test command, run the smallest useful verification first, and explain any failures with concrete next steps.

Prefer existing scripts, Makefile targets, package manager commands, or language-native test commands already present in the repository. Avoid broad slow commands until a narrower check has passed or the user asks for full validation.

$ARGUMENTS
