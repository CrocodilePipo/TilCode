package tool

import (
	"context"
	"encoding/json"
	"time"

	"tilcode/internal/llm"
)

const DefaultTimeout = 30 * time.Second

type Registry struct {
	order []string
	tools map[string]Tool
}

func NewRegistry() *Registry {
	return &Registry{tools: make(map[string]Tool)}
}

func NewDefaultRegistry() *Registry {
	r := NewRegistry()
	r.Register(readFileTool{})
	r.Register(writeFileTool{})
	r.Register(editFileTool{})
	r.Register(bashTool{})
	r.Register(globTool{})
	r.Register(grepTool{})
	return r
}

func (r *Registry) Register(t Tool) {
	if r.tools == nil {
		r.tools = make(map[string]Tool)
	}
	name := t.Name()
	if _, ok := r.tools[name]; !ok {
		r.order = append(r.order, name)
	}
	r.tools[name] = t
}

func (r *Registry) RegisterSkillTool(t Tool) {
	r.Register(t)
}

func (r *Registry) Get(name string) (Tool, bool) {
	if r == nil {
		return nil, false
	}
	t, ok := r.tools[name]
	return t, ok
}

func (r *Registry) Count() int {
	if r == nil {
		return 0
	}
	return len(r.tools)
}

func (r *Registry) Names() []string {
	if r == nil {
		return nil
	}
	return append([]string(nil), r.order...)
}

func (r *Registry) Definitions() []llm.ToolDefinition {
	if r == nil {
		return nil
	}
	defs := make([]llm.ToolDefinition, 0, len(r.order))
	for _, name := range r.order {
		t := r.tools[name]
		if IsHidden(t) {
			continue
		}
		defs = append(defs, llm.ToolDefinition{
			Name:        t.Name(),
			Description: t.Description(),
			InputSchema: t.Parameters(),
		})
	}
	return defs
}

func (r *Registry) DefinitionsFiltered(allowed []string) []llm.ToolDefinition {
	if r == nil {
		return nil
	}
	allow := make(map[string]struct{}, len(allowed))
	for _, name := range allowed {
		allow[name] = struct{}{}
	}
	defs := make([]llm.ToolDefinition, 0, len(r.order))
	for _, name := range r.order {
		t := r.tools[name]
		_, explicit := allow[name]
		if len(allow) > 0 && !explicit && !IsSystem(t) {
			continue
		}
		if len(allow) == 0 && IsHidden(t) {
			continue
		}
		defs = append(defs, llm.ToolDefinition{
			Name:        t.Name(),
			Description: t.Description(),
			InputSchema: t.Parameters(),
		})
	}
	return defs
}

func (r *Registry) ReadOnlyDefinitions() []llm.ToolDefinition {
	if r == nil {
		return nil
	}
	defs := make([]llm.ToolDefinition, 0, len(r.order))
	for _, name := range r.order {
		t := r.tools[name]
		if IsHidden(t) {
			continue
		}
		if !t.ReadOnly() {
			continue
		}
		defs = append(defs, llm.ToolDefinition{
			Name:        t.Name(),
			Description: t.Description(),
			InputSchema: t.Parameters(),
		})
	}
	return defs
}

func (r *Registry) IsReadOnly(name string) bool {
	t, ok := r.Get(name)
	return ok && t.ReadOnly()
}

func (r *Registry) HasTool(name string) bool {
	_, ok := r.Get(name)
	return ok
}

func (r *Registry) Execute(ctx context.Context, name string, args json.RawMessage) Result {
	t, ok := r.Get(name)
	if !ok {
		return Result{Content: "未知工具: " + name, IsError: true}
	}
	return t.Execute(ctx, args)
}

type systemTool interface {
	IsSystem() bool
}

type hiddenTool interface {
	IsHidden() bool
}

func IsSystem(t Tool) bool {
	if t == nil {
		return false
	}
	sys, ok := t.(systemTool)
	return ok && sys.IsSystem()
}

func IsHidden(t Tool) bool {
	if t == nil {
		return false
	}
	hidden, ok := t.(hiddenTool)
	return ok && hidden.IsHidden()
}
