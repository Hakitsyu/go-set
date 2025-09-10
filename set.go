package main

type Set[T comparable] struct {
	m map[T]bool
}

func (s *Set[T]) Add(item T) bool {
	if !s.Contains(item) {
		s.m[item] = true
		return true
	}

	return false
}

func (s *Set[T]) Remove(item T) bool {
	if s.Contains(item) {
		delete(s.m, item)
		return true
	}

	return false
}

func (s *Set[T]) Contains(item T) bool {
	_, contains := s.m[item]
	return contains
}

func (s *Set[T]) Union(other Set[T]) *Set[T] {
	result := NewSet[T]()

	for key, _ := range s.m {
		result.Add(key)
	}

	for key, _ := range other.m {
		result.Add(key)
	}

	return result
}

func (s *Set[T]) Intersect(other Set[T]) *Set[T] {
	result := NewSet[T]()

	for key, _ := range other.m {
		if s.Contains(key) {
			result.Add(key)
		}
	}

	return result
}

func (s *Set[T]) Clear() {
	s.m = make(map[T]bool)
}

func (s *Set[T]) Values() []T {
	result := make([]T, 0)
	for key, _ := range s.m {
		result = append(result, key)
	}

	return result
}

func (s *Set[T]) Count() int {
	return len(s.m)
}

func NewSet[T comparable]() *Set[T] {
	m := make(map[T]bool)

	return &Set[T]{m: m}
}
