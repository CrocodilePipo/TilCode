package registry

import "testing"

func TestRegistryRegisterResolve(t *testing.T) {
	r := New()
	r.Register("alice", "agent-1")
	if got, ok := r.Resolve("alice"); !ok || got != "agent-1" {
		t.Fatalf("Resolve(alice) = %q, %v", got, ok)
	}
	if got, ok := r.NameOf("agent-1"); !ok || got != "alice" {
		t.Fatalf("NameOf = %q, %v", got, ok)
	}
	r.Register("bob", "agent-1")
	if _, ok := r.Resolve("alice"); ok {
		t.Fatal("alice should have been removed when agent id moved")
	}
	if got, ok := r.NameOf("agent-1"); !ok || got != "bob" {
		t.Fatalf("NameOf moved id = %q, %v", got, ok)
	}
}
