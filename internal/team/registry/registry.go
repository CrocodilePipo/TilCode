package registry

import (
	"strings"
	"sync"
)

type AgentNameRegistry struct {
	mu     sync.Mutex
	byName map[string]string
	byID   map[string]string
}

func New() *AgentNameRegistry {
	return &AgentNameRegistry{byName: map[string]string{}, byID: map[string]string{}}
}

func (r *AgentNameRegistry) Register(name, agentID string) {
	if r == nil || strings.TrimSpace(name) == "" || strings.TrimSpace(agentID) == "" {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if oldID := r.byName[name]; oldID != "" {
		delete(r.byID, oldID)
	}
	if oldName := r.byID[agentID]; oldName != "" {
		delete(r.byName, oldName)
	}
	r.byName[name] = agentID
	r.byID[agentID] = name
}

func (r *AgentNameRegistry) Unregister(name string) {
	if r == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if id := r.byName[name]; id != "" {
		delete(r.byID, id)
	}
	delete(r.byName, name)
}

func (r *AgentNameRegistry) UnregisterByAgentID(agentID string) {
	if r == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if name := r.byID[agentID]; name != "" {
		delete(r.byName, name)
	}
	delete(r.byID, agentID)
}

func (r *AgentNameRegistry) Resolve(nameOrID string) (string, bool) {
	if r == nil {
		return "", false
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if id, ok := r.byName[nameOrID]; ok {
		return id, true
	}
	if _, ok := r.byID[nameOrID]; ok {
		return nameOrID, true
	}
	return "", false
}

func (r *AgentNameRegistry) NameOf(agentID string) (string, bool) {
	if r == nil {
		return "", false
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	name, ok := r.byID[agentID]
	return name, ok
}

func (r *AgentNameRegistry) List() map[string]string {
	out := map[string]string{}
	if r == nil {
		return out
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	for k, v := range r.byName {
		out[k] = v
	}
	return out
}
