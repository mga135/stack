// Package stack
package stack

import (
	"fmt"
	"strings"
)

type Stack[T any] struct {
	size  int
	first *Element[T]
}

type Element[T any] struct {
	value T
	next  *Element[T]
}

func New[T any]() *Stack[T] {
	return new(Stack[T])
}

func (s *Stack[T]) Len() int {
	return s.size
}

func (s *Stack[T]) Push(value T) {
	e := &Element[T]{value: value, next: s.first}

	s.first = e
	s.size++
}

func (s *Stack[T]) Top() *T {
	if s.first == nil {
		return nil
	}

	value := s.first.value

	return &value
}

func (s *Stack[T]) Pop() *T {
	if s.first == nil {
		return nil
	}

	value := s.first.value

	s.first = s.first.next
	s.size--

	return &value
}

func (s *Stack[T]) String() string {
	var b strings.Builder

	current := s.first

	for current != nil {
		fmt.Fprintf(&b, "%v -> ", current.value)
		current = current.next
	}

	b.WriteString("nil")

	return b.String()
}
