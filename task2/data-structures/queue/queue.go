package queue

import (
	"errors"
)

type Queue struct {
	s         []any
	low, high int
	size      int
}

func NewQueue(size int) *Queue {
	return &Queue{
		s:    make([]any, size),
		size: size,
		low:  -1,
		high: -1,
	}
}

func Push(q *Queue, v any) error {
	if q.low != -1 && (q.high+1)%q.size == q.low {
		return errors.New("queue overflow")
	}
	if q.low == -1 {
		q.low = 0
		q.high = 0
	} else {
		q.high = (q.high + 1) % q.size
	}
	q.s[q.high] = v
	return nil
}

func Pop(q *Queue) (any, error) {
	if q.low == -1 {
		return nil, errors.New("queue is empty")
	}
	v := q.s[q.low]
	q.s[q.low] = nil
	if q.low == q.high {
		q.low = -1
		q.high = -1
	} else {
		q.low = (q.low + 1) % q.size
	}
	return v, nil
}
