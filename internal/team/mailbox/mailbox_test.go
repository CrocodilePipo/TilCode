package mailbox

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func TestMailboxWriteReadMark(t *testing.T) {
	box, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := box.Write("agent", Message{From: "lead", To: "agent", Type: TypeText, Summary: "hello", Content: "world"}); err != nil {
		t.Fatal(err)
	}
	indices, msgs, err := box.ReadUnread("agent")
	if err != nil {
		t.Fatal(err)
	}
	if len(indices) != 1 || len(msgs) != 1 || msgs[0].Content != "world" {
		t.Fatalf("unread = %v, %+v", indices, msgs)
	}
	if err := box.MarkRead("agent", indices); err != nil {
		t.Fatal(err)
	}
	_, msgs, err = box.ReadUnread("agent")
	if err != nil {
		t.Fatal(err)
	}
	if len(msgs) != 0 {
		t.Fatalf("messages should be read: %+v", msgs)
	}
}

func TestMailboxConcurrentWriteAndStaleLock(t *testing.T) {
	dir := t.TempDir()
	box, err := New(dir)
	if err != nil {
		t.Fatal(err)
	}
	lockPath := filepath.Join(dir, "agent.lock")
	if err := os.WriteFile(lockPath, []byte("stale"), 0o644); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-11 * time.Second)
	if err := os.Chtimes(lockPath, old, old); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = box.Write("agent", Message{From: "lead", To: "agent", Summary: "x", Content: "x"})
		}()
	}
	wg.Wait()
	msgs, err := box.Read("agent")
	if err != nil {
		t.Fatal(err)
	}
	if len(msgs) != 10 {
		t.Fatalf("message count = %d", len(msgs))
	}
}
