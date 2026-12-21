package hurlcheck

import "testing"

func TestEntryAccumulatorFlush_NoCurrentEntry(t *testing.T) {
	a := &entryAccumulator{}
	a.flush()
	if len(a.entries) != 0 || a.cur != nil {
		t.Fatalf("flush with no current entry must be a no-op, got entries=%v cur=%v", a.entries, a.cur)
	}
}

func TestEntryAccumulatorFlush_AppendsGradedEntry(t *testing.T) {
	a := &entryAccumulator{cur: &HurlEntry{Status: 200}}
	a.flush()
	if len(a.entries) != 1 || a.entries[0].Status != 200 {
		t.Fatalf("expected one flushed entry, got %+v", a.entries)
	}
	if a.cur != nil {
		t.Fatal("flush must clear the cursor")
	}
}
