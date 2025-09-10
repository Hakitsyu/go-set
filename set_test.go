package main

import (
	"reflect"
	"testing"
)

func TestAdd(t *testing.T) {
	set := NewSet[int]()
	if !set.Add(1) {
		t.Error("Add should return true when adding a new element")
	}
	if set.Count() != 1 {
		t.Error("Set should contain one element after Add")
	}
	if set.Add(1) {
		t.Error("Add should return false when adding a duplicate element")
	}
	if set.Count() != 1 {
		t.Error("Set should not increase count when adding duplicate")
	}
}

func TestRemove(t *testing.T) {
	set := NewSet[string]()
	set.Add("a")
	if !set.Remove("a") {
		t.Error("Remove should return true when removing existing element")
	}
	if set.Contains("a") {
		t.Error("Set should not contain removed element")
	}
	if set.Remove("a") {
		t.Error("Remove should return false when removing non-existent element")
	}
}

func TestContains(t *testing.T) {
	set := NewSet[int]()
	set.Add(42)
	if !set.Contains(42) {
		t.Error("Contains should return true for existing element")
	}
	if set.Contains(99) {
		t.Error("Contains should return false for non-existent element")
	}
}

func TestUnion(t *testing.T) {
	set1 := NewSet[int]()
	set2 := NewSet[int]()
	set1.Add(1)
	set1.Add(2)
	set2.Add(2)
	set2.Add(3)
	union := set1.Union(*set2)
	expected := []int{1, 2, 3}
	got := union.Values()
	if !equalUnordered(got, expected) {
		t.Errorf("Union failed, expected %v, got %v", expected, got)
	}
}

func TestIntersect(t *testing.T) {
	set1 := NewSet[int]()
	set2 := NewSet[int]()
	set1.Add(1)
	set1.Add(2)
	set2.Add(2)
	set2.Add(3)
	intersect := set1.Intersect(*set2)
	expected := []int{2}
	got := intersect.Values()
	if !equalUnordered(got, expected) {
		t.Errorf("Intersect failed, expected %v, got %v", expected, got)
	}
}

func TestClear(t *testing.T) {
	set := NewSet[int]()
	set.Add(1)
	set.Add(2)
	set.Clear()
	if set.Count() != 0 {
		t.Error("Clear should remove all elements from the set")
	}
}

func TestValues(t *testing.T) {
	set := NewSet[string]()
	set.Add("a")
	set.Add("b")
	values := set.Values()
	expected := []string{"a", "b"}
	if !equalUnordered(values, expected) {
		t.Errorf("Values failed, expected %v, got %v", expected, values)
	}
}

func TestCount(t *testing.T) {
	set := NewSet[int]()
	if set.Count() != 0 {
		t.Error("Count should be zero for empty set")
	}
	set.Add(1)
	set.Add(2)
	if set.Count() != 2 {
		t.Error("Count should reflect number of unique elements")
	}
}

func equalUnordered[T comparable](a, b []T) bool {
	if len(a) != len(b) {
		return false
	}
	ma := make(map[T]int)
	mb := make(map[T]int)
	for _, v := range a {
		ma[v]++
	}
	for _, v := range b {
		mb[v]++
	}
	return reflect.DeepEqual(ma, mb)
}
