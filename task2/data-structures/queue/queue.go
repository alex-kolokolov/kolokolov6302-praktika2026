package queue

import "errors"

type Queue struct {
	s         []any // слайс, в котором хранятся значения
	low, high int   // индексы нижней и верхней границы очереди
	size      int   // текущее количество элементов очереди
}

func NewQueue(size int) *Queue {
	return &Queue{
		s:    make([]any, 0, size),
		size: 0,
		low:  -1,
		high: -1,
	}
}

func Push(q *Queue, v any) {
	q.s = append(q.s, v)

	if q.low == -1 {
		q.low = 0
		q.high = 0
	} else {
		q.high++
	}

	q.size++
}

func Pop(q *Queue) (any, error) {
	if q.size == 0 {
		return nil, errors.New("queue is empty")
	}

	v := q.s[0]
	q.s[0] = nil
	q.s = q.s[1:]

	q.size--

	if q.size == 0 {
		q.low = -1
		q.high = -1
	} else {
		q.low = 0
		q.high--
	}

	return v, nil
}

func Size(q *Queue) int {
	return q.size
}

func Values(q *Queue) []any {
	out := make([]any, q.size)
	copy(out, q.s)
	return out
}
