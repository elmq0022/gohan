package set

import "iter"

type Set[T comparable] struct {
	m map[T]struct{}
}

func NewSet[T comparable](items ...T) *Set[T] {
	s := &Set[T]{m: make(map[T]struct{}, len(items))}
	for _, item := range items {
		s.m[item] = struct{}{}
	}
	return s
}

func (s *Set[T]) Add(items ...T) {
	for _, item := range items {
		s.m[item] = struct{}{}
	}
}

func (s *Set[T]) Remove(items ...T) {
	for _, item := range items {
		delete(s.m, item)
	}
}

func (s *Set[T]) Contains(item T) bool {
	_, ok := s.m[item]
	return ok
}

func (s *Set[T]) Len() int {
	return len(s.m)
}

// Merge adds all elements from other into s.
func (s *Set[T]) Merge(other *Set[T]) {
	for item := range other.m {
		s.m[item] = struct{}{}
	}
}

// Intersection returns a new set with elements common to both s and other.
func (s *Set[T]) Intersection(other *Set[T]) *Set[T] {
	result := NewSet[T]()
	for item := range s.m {
		if other.Contains(item) {
			result.m[item] = struct{}{}
		}
	}
	return result
}

// Difference returns a new set with elements in s that are not in other.
func (s *Set[T]) Difference(other *Set[T]) *Set[T] {
	result := NewSet[T]()
	for item := range s.m {
		if !other.Contains(item) {
			result.m[item] = struct{}{}
		}
	}
	return result
}

// All returns an iterator over all elements in the set.
func (s *Set[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		for item := range s.m {
			if !yield(item) {
				return
			}
		}
	}
}

// Slice returns all elements as a slice (unordered).
func (s *Set[T]) Slice() []T {
	out := make([]T, 0, len(s.m))
	for item := range s.m {
		out = append(out, item)
	}
	return out
}
