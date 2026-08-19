package scenario008

import "testing"

func TestRecoveredBuildDoesNotCachePartialSummary(t *testing.T) {
	c := NewCache()
	if err := Generate(c, "C8"); err == nil {
		t.Fatal("want build error")
	}
	if got := c.Get("C8"); got != nil {
		t.Fatalf("partial summary cached: %+v", got)
	}
}
