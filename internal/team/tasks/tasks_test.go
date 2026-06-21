package tasks

import "testing"

func TestStoreCRUDAndDependencies(t *testing.T) {
	s := New(t.TempDir() + "/tasks.json")
	a, err := s.Create(Task{Title: "a"})
	if err != nil {
		t.Fatal(err)
	}
	b, err := s.Create(Task{Title: "b"})
	if err != nil {
		t.Fatal(err)
	}
	if len(a) != len("task_000000") {
		t.Fatalf("task id = %q", a)
	}
	if err := s.Update(b, Patch{AddBlockedBy: []string{a}}); err != nil {
		t.Fatal(err)
	}
	taskB, err := s.Get(b)
	if err != nil {
		t.Fatal(err)
	}
	if taskB.IsReady {
		t.Fatal("b should not be ready while a is pending")
	}
	taskA, err := s.Get(a)
	if err != nil {
		t.Fatal(err)
	}
	if len(taskA.Blocks) != 1 || taskA.Blocks[0] != b {
		t.Fatalf("a blocks not updated: %+v", taskA)
	}
	done := StatusCompleted
	if err := s.Update(a, Patch{Status: &done}); err != nil {
		t.Fatal(err)
	}
	taskB, err = s.Get(b)
	if err != nil {
		t.Fatal(err)
	}
	if !taskB.IsReady {
		t.Fatal("b should be ready after a completed")
	}
}
