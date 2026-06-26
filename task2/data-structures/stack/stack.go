package stack

import (
	"errors"
)

type Stack struct {
	s    []any
	head int
}

func NewStack(size int) *Stack {
	return &Stack{
		s:    make([]any, size),
		head: -1,
	}
}

func Push(s *Stack, v any) error {
	if s.head+1 >= len(s.s) {
		return errors.New("stack overflow")
	}
	s.head++
	s.s[s.head] = v
	return nil
}

func Pop(s *Stack) (any, error) {
	if s.head == -1 {
		return nil, errors.New("stack is empty")
	}
	v := s.s[s.head]
	s.s[s.head] = nil
	s.head--
	return v, nil
}

func Peek(s *Stack) (any, error) {
	if s.head == -1 {
		return nil, errors.New("stack is empty")
	}
	return s.s[s.head], nil
}
