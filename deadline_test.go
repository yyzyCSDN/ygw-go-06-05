package reportdeadline

import (
	"context"
	"testing"
	"time"
)

func TestWithBudgetKeepsEarlierParentDeadline(t *testing.T) {
	parent, cancelParent := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancelParent()
	child, cancelChild := WithBudget(parent, time.Second)
	defer cancelChild()
	parentDeadline, _ := parent.Deadline()
	childDeadline, _ := child.Deadline()
	if !childDeadline.Equal(parentDeadline) {
		t.Fatalf("child extended parent deadline: parent=%v child=%v", parentDeadline, childDeadline)
	}
}

func TestWithBudgetZeroDoesNotSetDeadline(t *testing.T) {
	ctx, cancel := WithBudget(context.Background(), 0)
	defer cancel()
	if _, ok := ctx.Deadline(); ok {
		t.Fatal("zero budget unexpectedly set a deadline")
	}
	if err := ctx.Err(); err != nil {
		t.Fatalf("zero budget context is already done: %v", err)
	}
}

func TestResultCopiesAreIndependent(t *testing.T) {
	cache := NewResultCache()
	cache.Put("one", Document{Sections: []string{"original"}, Metadata: map[string]string{"tenant": "a"}})
	first, _ := cache.Get("one")
	first.Sections[0] = "changed"
	first.Metadata["tenant"] = "b"
	second, _ := cache.Get("one")
	if second.Sections[0] != "original" || second.Metadata["tenant"] != "a" {
		t.Fatalf("cache was mutated through caller: %+v", second)
	}
}
