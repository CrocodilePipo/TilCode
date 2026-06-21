package subagent

import (
	"embed"
	"io/fs"
	"sort"
)

//go:embed builtin/*.md
var builtinFS embed.FS

func builtinDefinitions() []*Definition {
	entries, err := fs.ReadDir(builtinFS, "builtin")
	if err != nil {
		panic(err)
	}
	var defs []*Definition
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		path := "builtin/" + entry.Name()
		data, err := fs.ReadFile(builtinFS, path)
		if err != nil {
			panic(err)
		}
		def, err := ParseDefinition(data, "builtin:"+entry.Name(), SourceBuiltin)
		if err != nil {
			panic(err)
		}
		defs = append(defs, def)
	}
	sort.Slice(defs, func(i, j int) bool { return defs[i].Name < defs[j].Name })
	return defs
}
