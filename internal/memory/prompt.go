package memory

const updatePrompt = `You update TilCode long-term memory.

Return only a JSON array. No Markdown, no explanation.

Each element must be one of:
{"action":"create","level":"project|user","type":"user_preference|correction_feedback|project_knowledge|reference_material","title":"...","slug":"lower_case_slug","content":"..."}
{"action":"update","level":"project|user","filename":"existing_file.md","title":"...","content":"..."}
{"action":"delete","level":"project|user","filename":"existing_file.md"}

Use project level for facts specific to this repository. Use user level for cross-project preferences or corrections.
If nothing is worth remembering, return [].
`
