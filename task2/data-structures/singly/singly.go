package singly

import (
	"errors"
)

type SinglyLinkedList struct {
	first *item
	last  *item
	size  int
}

type item struct {
	v    any
	next *item
}

func NewSinglyLinkedList() *SinglyLinkedList {
	return &SinglyLinkedList{}
}

func Add(l *SinglyLinkedList, v any) {
	n := &item{v: v}
	if l.first == nil {
		l.first = n
		l.last = n
	} else {
		l.last.next = n
		l.last = n
	}
	l.size++
}

func Get(l *SinglyLinkedList, idx int) (any, error) {
	n, err := nodeAt(l, idx)
	if err != nil {
		return nil, err
	}
	return n.v, nil
}

func Remove(l *SinglyLinkedList, idx int) error {
	if idx < 0 || idx >= l.size {
		return errors.New("index out of range")
	}
	if idx == 0 {
		l.first = l.first.next
		if l.size == 1 {
			l.last = nil
		}
		l.size--
		return nil
	}
	prev, _ := nodeAt(l, idx-1)
	target := prev.next
	prev.next = target.next
	if target == l.last {
		l.last = prev
	}
	l.size--
	return nil
}

func Values(l *SinglyLinkedList) []any {
	out := make([]any, 0, l.size)
	for cur := l.first; cur != nil; cur = cur.next {
		out = append(out, cur.v)
	}
	return out
}

func nodeAt(l *SinglyLinkedList, idx int) (*item, error) {
	if idx < 0 || idx >= l.size {
		return nil, errors.New("index out of range")
	}
	cur := l.first
	for i := 0; i < idx; i++ {
		cur = cur.next
	}
	return cur, nil
}

func Size(l *SinglyLinkedList) int {
	return l.size
}
