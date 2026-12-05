package core

import "testing"

func TestNewPageMeta(t *testing.T) {
	meta := NewPageMeta(5, 2, 2)
	if meta.Total != 5 || meta.Pages != 3 || meta.Page != 2 || meta.Size != 2 {
		t.Fatalf("meta = %+v", meta)
	}

	meta = NewPageMeta(0, 0, 0)
	if meta.Page != 1 || meta.Size != 20 || meta.Pages != 0 {
		t.Fatalf("defaults = %+v", meta)
	}
}
