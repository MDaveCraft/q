package queue

import (
	"container/heap"
	"errors"
	"fmt"	
	"q/comparator"
	"slices"
	"strings"
)

type PriorityQueueType int

const (
	MaxHeap PriorityQueueType = iota
	MinHeap
)

var (
	ErrQueueEmpty      = errors.New("queue is empty")
	ErrIndexOutOfRange = errors.New("index out of range")
)

type PriorityQueue[T any] struct {
	items      []T
	queueType  PriorityQueueType
	comparator comparator.ComparatorFunc[T]
}

func NewPriorityQueue[T any](queueType PriorityQueueType, items []T, comparator comparator.ComparatorFunc[T]) *PriorityQueue[T] {
	pq := &PriorityQueue[T]{
		items:      items,
		queueType:  queueType,
		comparator: comparator,
	}
	heap.Init(pq)
	return pq
}

func NewMinPriorityQueue[T any](items []T, comparator comparator.ComparatorFunc[T]) *PriorityQueue[T] {
	return NewPriorityQueue(MinHeap, items, comparator)
}

func NewMaxPriorityQueue[T any](items []T, comparator comparator.ComparatorFunc[T]) *PriorityQueue[T] {
	return NewPriorityQueue(MaxHeap, items, comparator)
}

// Len returns the number of items in the queue.
func (pq *PriorityQueue[T]) Len() int {
	return len(pq.items)
}

// Less compares two items based on the queue type (min or max heap).
func (pq *PriorityQueue[T]) Less(i, j int) bool {
	cmp := pq.comparator(pq.items[i], pq.items[j])
	if pq.queueType == MinHeap {
		return cmp < 0
	}
	return cmp > 0
}

func (pq *PriorityQueue[T]) Swap(i, j int) {
	pq.items[i], pq.items[j] = pq.items[j], pq.items[i]
}

func (pq *PriorityQueue[T]) Push(x any) {
	pq.items = append(pq.items, x.(T))
	heap.Fix(pq, len(pq.items)-1)
}

func (pq *PriorityQueue[T]) Pop() any {
	n := len(pq.items)
	item := pq.items[n-1]
	pq.items[n-1] = *new(T) // Avoid memory leak for reference types
	pq.items = pq.items[:n-1]
	return item
}

// Add inserts a new item into the queue. O(log n)
func (pq *PriorityQueue[T]) Add(item T) {
	heap.Push(pq, item)
}

// Remove removes and returns the highest/lowest priority item. O(log n)
func (pq *PriorityQueue[T]) Remove() (T, error) {
	if pq.Len() == 0 {
		var zero T
		return zero, ErrQueueEmpty
	}
	return heap.Pop(pq).(T), nil
}

// Peek returns the item with highest/lowest priority without removing it. O(1)
func (pq *PriorityQueue[T]) Peek() (T, error) {
	if pq.Len() == 0 {
		var zero T
		return zero, ErrQueueEmpty
	}
	return pq.items[0], nil
}

// Update replaces the item at the given index and rebalances the heap. O(log n)
// The index must be valid; use RemoveAt for removal.
func (pq *PriorityQueue[T]) Update(index int, newItem T) error {
	if index < 0 || index >= pq.Len() {
		return ErrIndexOutOfRange
	}
	pq.items[index] = newItem
	heap.Fix(pq, index)
	return nil
}

// IsEmpty returns true if the queue is empty.
func (pq *PriorityQueue[T]) IsEmpty() bool {
	return pq.Len() == 0
}

// Items returns a copy of the internal slice. Note: The order is heap order, not sorted by priority.
func (pq *PriorityQueue[T]) Items() []T {
	result := make([]T, pq.Len())
	copy(result, pq.items)
	return result
}

// RemoveAt removes the item at the given index and rebalances the heap. O(log n)
func (pq *PriorityQueue[T]) RemoveAt(index int) (T, error) {
	if index < 0 || index >= pq.Len() {
		var zero T
		return zero, ErrIndexOutOfRange
	}
	item := pq.items[index]
	heap.Remove(pq, index)
	return item, nil
}

// AddAll adds multiple items efficiently. O(n) amortized for large batches.
func (pq *PriorityQueue[T]) AddAll(items []T) {
	pq.items = append(pq.items, items...)
	heap.Init(pq)
}

// Clone creates a deep copy of the priority queue. The new queue is already heapified.
func (pq *PriorityQueue[T]) Clone() *PriorityQueue[T] {
	newItems := make([]T, len(pq.items))
	copy(newItems, pq.items)
	return &PriorityQueue[T]{
		items:      newItems,
		queueType:  pq.queueType,
		comparator: pq.comparator,
	}
}

// Reheapify rebuilds the heap if the internal slice has been modified externally. O(n)
func (pq *PriorityQueue[T]) Reheapify() {
	heap.Init(pq)
}

// String returns a readable string representation of the priority queue.
// Note: Items are shown in internal heap order, not sorted.
func (pq *PriorityQueue[T]) String() string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("PriorityQueue (%s) [\n", pq.queueTypeString()))
	for i, item := range pq.items {
		sb.WriteString(fmt.Sprintf("  [%d]: %v\n", i, item))
	}
	sb.WriteString("]")
	return sb.String()
}

func (pq *PriorityQueue[T]) queueTypeString() string {
	if pq.queueType == MinHeap {
		return "MinHeap"
	}
	return "MaxHeap"
}

// ForEach applies a function to each item in internal heap order (not priority order).
func (pq *PriorityQueue[T]) ForEach(fn func(index int, item T)) {
	for i, item := range pq.items {
		fn(i, item)
	}
}

// Iter returns a channel that yields items in internal heap order (not priority order).
func (pq *PriorityQueue[T]) Iter() <-chan T {
	ch := make(chan T)
	go func() {
		defer close(ch)
		for _, item := range pq.items {
			ch <- item
		}
	}()
	return ch
}

func FromSlice[T any](items []T, queueType PriorityQueueType, comparator comparator.ComparatorFunc[T]) *PriorityQueue[T] {
	pq := &PriorityQueue[T]{
		items:      make([]T, len(items)),
		queueType:  queueType,
		comparator: comparator,
	}
	copy(pq.items, items)
	heap.Init(pq)
	return pq
}

func (pq *PriorityQueue[T]) Contains(target T) int {
 	return slices.IndexFunc(pq.items, func(item T) bool {
    return pq.comparator(item, target) == 0
  })
}