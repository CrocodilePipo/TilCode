package llm

import (
	"errors"
	"testing"
)

func TestWrapPromptTooLong(t *testing.T) {
	err := wrapPromptTooLong(errors.New("prompt_too_long: request exceeds context window"))
	if !errors.Is(err, ErrPromptTooLong) {
		t.Fatalf("wrapped error does not match ErrPromptTooLong: %v", err)
	}
}

func TestWrapPromptTooLongLeavesOtherErrors(t *testing.T) {
	orig := errors.New("temporary upstream failure")
	err := wrapPromptTooLong(orig)
	if errors.Is(err, ErrPromptTooLong) {
		t.Fatalf("non-PTL error matched ErrPromptTooLong: %v", err)
	}
	if err != orig {
		t.Fatalf("error changed: %v", err)
	}
}
