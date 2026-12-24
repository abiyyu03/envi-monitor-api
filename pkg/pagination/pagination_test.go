package pagination

import "testing"

func TestNewPage(t *testing.T) {
	p, err := NewPage(0, 0)
	if err != nil || p.Number != 1 || p.Size != DefaultPageSize {
		t.Fatalf("defaults = %+v, %v", p, err)
	}
	p, _ = NewPage(3, 20)
	if p.Offset() != 40 {
		t.Errorf("offset of page 3 size 20 = %d, want 40", p.Offset())
	}
	for _, c := range [][2]int{{-1, 10}, {1, -1}, {1, MaxPageSize + 1}} {
		if _, err := NewPage(c[0], c[1]); err == nil {
			t.Errorf("NewPage(%d, %d) should fail", c[0], c[1])
		}
	}
}

func TestMeta(t *testing.T) {
	p, _ := NewPage(2, 50)
	for total, pages := range map[int64]int{0: 0, 1: 1, 50: 1, 51: 2, 2880: 58} {
		if m := p.Meta(total); m.TotalPages != pages || m.Page != 2 || m.PageSize != 50 || m.TotalItems != total {
			t.Errorf("Meta(%d) = %+v, want %d pages", total, m, pages)
		}
	}
}

func TestSort(t *testing.T) {
	allowed := map[string]string{"recorded_at": "recorded_at", "humidity": "humidity"}

	s, err := NewSort("", "", allowed, "recorded_at", true)
	if err != nil || s.Clause("recorded_at", "id") != "recorded_at DESC NULLS LAST, id DESC" {
		t.Errorf("default clause = %q, %v", s.Clause("recorded_at", "id"), err)
	}
	s, _ = NewSort("humidity", "ASC", allowed, "recorded_at", true)
	if got := s.Clause("recorded_at", "id"); got != "humidity ASC NULLS LAST, recorded_at ASC, id ASC" {
		t.Errorf("humidity asc clause = %q", got)
	}
	if _, err := NewSort("humidity; DROP TABLE x", "", allowed, "recorded_at", true); err == nil {
		t.Error("a field outside the whitelist must be rejected")
	}
	if _, err := NewSort("humidity", "sideways", allowed, "recorded_at", true); err == nil {
		t.Error("an order other than asc/desc must be rejected")
	}
}
