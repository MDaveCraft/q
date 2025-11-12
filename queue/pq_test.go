package queue_test

import (
	"fmt"
	"testing"
	q "q/queue"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Comparator for integers
func intComparator(a, b int) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	default:
		return 0
	}
}

func TestNewPriorityQueue(t *testing.T) {
	pq := q.NewMinPriorityQueue([]int{}, intComparator)
	require.NotNil(t, pq)
	assert.True(t, pq.IsEmpty())
}

func TestAddAndRemove_MinHeap(t *testing.T) {
	pq := q.NewMinPriorityQueue([]int{5, 1, 3}, intComparator)

	item, err := pq.Remove()
	require.NoError(t, err)
	assert.Equal(t, 1, item)

	item, err = pq.Remove()
	require.NoError(t, err)
	assert.Equal(t, 3, item)

	item, err = pq.Remove()
	require.NoError(t, err)
	assert.Equal(t, 5, item)

	_, err = pq.Remove()
	assert.ErrorIs(t, err, q.ErrQueueEmpty)
}

func TestAddAndRemove_MaxHeap(t *testing.T) {
	pq := q.NewMaxPriorityQueue([]int{5, 1, 3}, intComparator)
	item, err := pq.Remove()
	require.NoError(t, err)
	assert.Equal(t, 5, item)
}

func TestPeek(t *testing.T) {
	pq := q.NewMinPriorityQueue([]int{}, intComparator)
	
	_, err := pq.Peek()
	assert.ErrorIs(t, err, q.ErrQueueEmpty)

	pq.AddAll([]int{2, 1})
	item, err := pq.Peek()
	require.NoError(t, err)
	assert.Equal(t, 1, item)
}

func TestUpdate(t *testing.T) {
	pq := q.NewMinPriorityQueue([]int{5, 10}, intComparator)

	pq.Update(0, 1)
	item, err := pq.Peek()
	require.NoError(t, err)
	assert.Equal(t, 1, item)
}

// func TestToSlice(t *testing.T) {
// 	pq := q.NewMinPriorityQueue([]int{4, 1, 3}, intComparator)

// 	slice := pq.ToSlice()
// 	assert.ElementsMatch(t, []int{4, 1, 3}, slice)
// }

// func TestPeekN(t *testing.T) {
// 	pq := q.NewMinPriorityQueue([]int{3, 1, 2}, intComparator)

// 	items, err := pq.PeekN(2)
// 	require.NoError(t, err)
// 	assert.Len(t, items, 2)

// 	_, err = pq.PeekN(10)
// 	assert.Error(t, err)
// }

func TestRemoveAt(t *testing.T) {
	pq := q.NewMinPriorityQueue([]int{5, 1, 3}, intComparator)
	pq.AddAll([]int{3, 1, 2})

	item, err := pq.RemoveAt(1)
	require.NoError(t, err)
	assert.Contains(t, []int{1, 2, 3}, item)

	_, err = pq.RemoveAt(100)
	assert.Error(t, err)
}

// func TestContains(t *testing.T) {
// 	pq := q.NewMinPriorityQueue([]int{1, 2, 3}, intComparator)

// 	assert.True(t, pq.Contains(func(x int) bool { return x == 2 }))
// 	assert.False(t, pq.Contains(func(x int) bool { return x == 99 }))
// }

// func TestFilter(t *testing.T) {
// 	pq := q.NewMinPriorityQueue([]int{1, 2, 3, 4}, intComparator)

// 	result := pq.Filter(func(x int) bool { return x%2 == 0 })
// 	assert.ElementsMatch(t, []int{2, 4}, result)
// }

func TestClone(t *testing.T) {
	pq := q.NewMinPriorityQueue([]int{1, 2, 3}, intComparator)

	clone := pq.Clone()
	assert.Equal(t, pq.Len(), clone.Len())

	clone.Add(99)
	assert.NotEqual(t, pq.Len(), clone.Len())
}

func TestReheapify(t *testing.T) {
	pq := q.NewMinPriorityQueue([]int{}, intComparator)
	pq.AddAll([]int{10, 5, 1})
	pq.Reheapify()
	item, err := pq.Peek()
	require.NoError(t, err)
	assert.Equal(t, 1, item)
}

func TestString(t *testing.T) {
	pq := q.NewMinPriorityQueue([]int{5, 1, 3}, intComparator)
	pq.AddAll([]int{2, 1})

	s := pq.String()
	assert.Contains(t, s, "PriorityQueue")
	assert.Contains(t, s, "1")
	assert.Contains(t, s, "2")
}

func TestForEach(t *testing.T) {
	pq := q.NewMinPriorityQueue([]int{1, 2, 3}, intComparator)

	sum := 0
	pq.ForEach(func(i, x int) {
		sum += x
	})
	assert.Equal(t, 6, sum)
}

func TestIter(t *testing.T) {
	pq := q.NewMinPriorityQueue([]int{1, 2, 3}, intComparator)

	var items []int
	for item := range pq.Iter() {
		items = append(items, item)
	}
	assert.ElementsMatch(t, []int{1, 2, 3}, items)
}

func TestFromSlice(t *testing.T) {
	items := []int{5, 1, 3}
	pq := q.FromSlice(items, q.MinHeap, intComparator)

	assert.Equal(t, 3, pq.Len())
	item, err := pq.Peek()
	require.NoError(t, err)
	assert.Equal(t, 1, item)
}

func BenchmarkAddRemove(b *testing.B) {
	pq := q.NewMinPriorityQueue([]int{5, 1, 3}, intComparator)
	for i := 0; i < b.N; i++ {
		pq.Add(i)
		pq.Remove()
	}
}

func ExamplePriorityQueue() {
	pq := q.NewMinPriorityQueue([]int{3, 1, 2}, intComparator)

	for !pq.IsEmpty() {
		item, _ := pq.Remove()
		fmt.Println(item)
	}
}
