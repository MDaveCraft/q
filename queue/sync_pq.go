package queue

import (
	"sync"
	c "q/comparator"
)

// SyncPriorityQueue is a thread-safe wrapper around PriorityQueue.
// It uses a RWMutex for concurrent reads and exclusive writes.
// All operations are synchronized; direct access to the underlying PriorityQueue is private.
type SyncPriorityQueue[T any] struct {
	mu sync.RWMutex
	pq *PriorityQueue[T]
}

// NewSyncPriorityQueue creates a new thread-safe priority queue of the given type, optionally with initial items.
func NewSyncPriorityQueue[T any](queueType PriorityQueueType, items []T, comparator c.ComparatorFunc[T]) *SyncPriorityQueue[T] {
	pq := NewPriorityQueue(queueType, items, comparator)
	return &SyncPriorityQueue[T]{
		pq: pq,
	}
}

// NewSyncMinPriorityQueue creates a new thread-safe min-heap priority queue, optionally with initial items.
func NewSyncMinPriorityQueue[T any](items []T, comparator c.ComparatorFunc[T]) *SyncPriorityQueue[T] {
	return NewSyncPriorityQueue(MinHeap, items, comparator)
}

// NewSyncMaxPriorityQueue creates a new thread-safe max-heap priority queue, optionally with initial items.
func NewSyncMaxPriorityQueue[T any](items []T, comparator c.ComparatorFunc[T]) *SyncPriorityQueue[T] {
	return NewSyncPriorityQueue(MaxHeap, items, comparator)
}

// Add inserts a new item into the queue. O(log n)
func (spq *SyncPriorityQueue[T]) Add(item T) {
	spq.mu.Lock()
	defer spq.mu.Unlock()
	spq.pq.Add(item)
}

// Remove removes and returns the highest/lowest priority item. O(log n)
func (spq *SyncPriorityQueue[T]) Remove() (T, error) {
	spq.mu.Lock()
	defer spq.mu.Unlock()
	return spq.pq.Remove()
}

// Peek returns the item with highest/lowest priority without removing it. O(1)
func (spq *SyncPriorityQueue[T]) Peek() (T, error) {
	spq.mu.RLock()
	defer spq.mu.RUnlock()
	return spq.pq.Peek()
}

// Update replaces the item at the given index and rebalances the heap. O(log n)
func (spq *SyncPriorityQueue[T]) Update(index int, newItem T) error {
	spq.mu.Lock()
	defer spq.mu.Unlock()
	return spq.pq.Update(index, newItem)
}

// IsEmpty returns true if the queue is empty. O(1)
func (spq *SyncPriorityQueue[T]) IsEmpty() bool {
	spq.mu.RLock()
	defer spq.mu.RUnlock()
	return spq.pq.IsEmpty()
}

// Len returns the number of items in the queue. O(1)
func (spq *SyncPriorityQueue[T]) Len() int {
	spq.mu.RLock()
	defer spq.mu.RUnlock()
	return spq.pq.Len()
}

// Items returns a copy of the internal slice. Note: The order is heap order, not sorted by priority. O(n)
func (spq *SyncPriorityQueue[T]) Items() []T {
	spq.mu.RLock()
	defer spq.mu.RUnlock()
	return spq.pq.Items()
}

// RemoveAt removes the item at the given index and rebalances the heap. O(log n)
func (spq *SyncPriorityQueue[T]) RemoveAt(index int) (T, error) {
	spq.mu.Lock()
	defer spq.mu.Unlock()
	return spq.pq.RemoveAt(index)
}

// AddAll adds multiple items efficiently. O(n) amortized for large batches.
func (spq *SyncPriorityQueue[T]) AddAll(items []T) {
	spq.mu.Lock()
	defer spq.mu.Unlock()
	spq.pq.AddAll(items)
}

// Clone creates a thread-safe deep copy of the priority queue. The new queue is independent.
func (spq *SyncPriorityQueue[T]) Clone() *SyncPriorityQueue[T] {
	spq.mu.RLock()
	defer spq.mu.RUnlock()
	clonedPQ := spq.pq.Clone()
	return &SyncPriorityQueue[T]{pq: clonedPQ}
}

// Reheapify rebuilds the heap if the internal slice has been modified externally. O(n)
// Note: In a synced queue, this should rarely be needed unless locks are bypassed.
func (spq *SyncPriorityQueue[T]) Reheapify() {
	spq.mu.Lock()
	defer spq.mu.Unlock()
	spq.pq.Reheapify()
}

// String returns a readable string representation of the priority queue.
// Note: Items are shown in internal heap order, not sorted. O(n)
func (spq *SyncPriorityQueue[T]) String() string {
	spq.mu.RLock()
	defer spq.mu.RUnlock()
	return spq.pq.String()
}

// ForEach applies a function to each item in internal heap order (not priority order).
// The function runs under a read lock; it should not modify the queue.
func (spq *SyncPriorityQueue[T]) ForEach(fn func(index int, item T)) {
	spq.mu.RLock()
	defer spq.mu.RUnlock()
	spq.pq.ForEach(fn)
}

// Iter returns a channel that yields items in internal heap order (not priority order).
// The iteration is done under a read lock, and the channel is populated synchronously.
func (spq *SyncPriorityQueue[T]) Iter() <-chan T {
	spq.mu.RLock()
	defer spq.mu.RUnlock()
	return spq.pq.Iter()
}