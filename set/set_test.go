package set_test

import (
	"slices"
	"testing"

	"github.com/elmq0022/gohan/set"
)

func TestNewSet(t *testing.T) {
	t.Run("empty", func(t *testing.T) {
		s := set.NewSet[int]()
		if s.Len() != 0 {
			t.Errorf("expected 0, got %d", s.Len())
		}
	})

	t.Run("with items", func(t *testing.T) {
		s := set.NewSet(1, 2, 3)
		if s.Len() != 3 {
			t.Errorf("expected 3, got %d", s.Len())
		}
	})

	t.Run("deduplicates", func(t *testing.T) {
		s := set.NewSet(1, 1, 2)
		if s.Len() != 2 {
			t.Errorf("expected 2, got %d", s.Len())
		}
	})
}

func TestAdd(t *testing.T) {
	s := set.NewSet[string]()
	s.Add("a", "b")
	if s.Len() != 2 {
		t.Errorf("expected 2, got %d", s.Len())
	}

	// adding duplicate should not grow the set
	s.Add("a")
	if s.Len() != 2 {
		t.Errorf("expected 2 after duplicate add, got %d", s.Len())
	}
}

func TestRemove(t *testing.T) {
	s := set.NewSet(1, 2, 3)
	s.Remove(2)
	if s.Contains(2) {
		t.Error("expected 2 to be removed")
	}
	if s.Len() != 2 {
		t.Errorf("expected 2, got %d", s.Len())
	}

	// removing a non-existent element should be a no-op
	s.Remove(99)
	if s.Len() != 2 {
		t.Errorf("expected 2 after no-op remove, got %d", s.Len())
	}
}

func TestContains(t *testing.T) {
	s := set.NewSet("x", "y")
	if !s.Contains("x") {
		t.Error("expected to contain 'x'")
	}
	if s.Contains("z") {
		t.Error("expected not to contain 'z'")
	}
}

func TestLen(t *testing.T) {
	s := set.NewSet(10, 20, 30)
	if s.Len() != 3 {
		t.Errorf("expected 3, got %d", s.Len())
	}
	s.Remove(10)
	if s.Len() != 2 {
		t.Errorf("expected 2, got %d", s.Len())
	}
}

func TestMerge(t *testing.T) {
	a := set.NewSet(1, 2)
	b := set.NewSet(2, 3, 4)
	a.Merge(b)
	if a.Len() != 4 {
		t.Errorf("expected 4, got %d", a.Len())
	}
	for _, v := range []int{1, 2, 3, 4} {
		if !a.Contains(v) {
			t.Errorf("expected to contain %d", v)
		}
	}
}

func TestIntersection(t *testing.T) {
	a := set.NewSet(1, 2, 3)
	b := set.NewSet(2, 3, 4)
	r := a.Intersection(b)
	if r.Len() != 2 {
		t.Errorf("expected 2, got %d", r.Len())
	}
	if !r.Contains(2) || !r.Contains(3) {
		t.Error("expected intersection to contain 2 and 3")
	}

	// disjoint sets
	c := set.NewSet(10, 11)
	empty := a.Intersection(c)
	if empty.Len() != 0 {
		t.Errorf("expected 0, got %d", empty.Len())
	}
}

func TestDifference(t *testing.T) {
	a := set.NewSet(1, 2, 3)
	b := set.NewSet(2, 3, 4)
	r := a.Difference(b)
	if r.Len() != 1 {
		t.Errorf("expected 1, got %d", r.Len())
	}
	if !r.Contains(1) {
		t.Error("expected difference to contain 1")
	}

	// identical sets → empty difference
	same := a.Difference(a)
	if same.Len() != 0 {
		t.Errorf("expected 0, got %d", same.Len())
	}
}

func TestSlice(t *testing.T) {
	s := set.NewSet(1, 2, 3)
	sl := s.Slice()
	if len(sl) != 3 {
		t.Errorf("expected 3 elements, got %d", len(sl))
	}
	slices.Sort(sl)
	if sl[0] != 1 || sl[1] != 2 || sl[2] != 3 {
		t.Errorf("unexpected slice contents: %v", sl)
	}
}

func TestAll(t *testing.T) {
	t.Run("iterates all elements", func(t *testing.T) {
		s := set.NewSet(1, 2, 3)
		seen := make(map[int]bool)
		for item := range s.All() {
			seen[item] = true
		}
		if len(seen) != 3 {
			t.Errorf("expected 3 elements, got %d", len(seen))
		}
		for _, v := range []int{1, 2, 3} {
			if !seen[v] {
				t.Errorf("expected to see %d", v)
			}
		}
	})

	t.Run("early break", func(t *testing.T) {
		s := set.NewSet(1, 2, 3, 4, 5)
		count := 0
		for range s.All() {
			count++
			if count == 2 {
				break
			}
		}
		if count != 2 {
			t.Errorf("expected 2 iterations before break, got %d", count)
		}
	})

	t.Run("empty set", func(t *testing.T) {
		s := set.NewSet[int]()
		count := 0
		for range s.All() {
			count++
		}
		if count != 0 {
			t.Errorf("expected 0 iterations, got %d", count)
		}
	})
}
