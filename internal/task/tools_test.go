package task

import "testing"

func TestTaskListSchemaRequiredIsArray(t *testing.T) {
	schema := NewTaskListTool(NewManager()).Parameters()
	required, ok := schema["required"].([]string)
	if !ok {
		t.Fatalf("required = %T, want []string", schema["required"])
	}
	if len(required) != 0 {
		t.Fatalf("required = %v, want empty", required)
	}
}
