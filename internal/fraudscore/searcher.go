package fraudscore

import (
	"container/heap"
	"fmt"
	"math"
	"sort"
)

type Searcher interface {
	Search(query Vector, limit int) ([]Neighbor, error)
}

type ExactSearcher struct {
	references []Reference
}

func NewExactSearcher(references []Reference) (*ExactSearcher, error) {
	if len(references) < NeighborCount {
		return nil, fmt.Errorf("exact searcher requires at least %d references, got %d", NeighborCount, len(references))
	}

	return &ExactSearcher{references: references}, nil
}

func (s *ExactSearcher) Search(query Vector, limit int) ([]Neighbor, error) {
	if limit <= 0 {
		return nil, fmt.Errorf("search limit must be greater than zero")
	}

	if limit > len(s.references) {
		return nil, fmt.Errorf("search limit %d exceeds reference count %d", limit, len(s.references))
	}

	nearest := &neighborHeap{}
	heap.Init(nearest)

	for _, reference := range s.references {
		entry := heapNeighbor{
			distanceSquared: squaredEuclideanDistance(query, reference.Vector),
			label:           reference.Label,
		}

		if nearest.Len() < limit {
			heap.Push(nearest, entry)
			continue
		}

		if entry.distanceSquared < (*nearest)[0].distanceSquared {
			(*nearest)[0] = entry
			heap.Fix(nearest, 0)
		}
	}

	results := make([]Neighbor, 0, nearest.Len())
	for nearest.Len() > 0 {
		entry := heap.Pop(nearest).(heapNeighbor)
		results = append(results, Neighbor{
			Distance: math.Sqrt(entry.distanceSquared),
			Label:    entry.label,
		})
	}

	sort.Slice(results, func(left int, right int) bool {
		return results[left].Distance < results[right].Distance
	})

	return results, nil
}

func squaredEuclideanDistance(left Vector, right Vector) float64 {
	var sum float64

	for index := range left {
		delta := float64(left[index] - right[index])
		sum += delta * delta
	}

	return sum
}

type heapNeighbor struct {
	distanceSquared float64
	label           string
}

type neighborHeap []heapNeighbor

func (h neighborHeap) Len() int {
	return len(h)
}

func (h neighborHeap) Less(left int, right int) bool {
	return h[left].distanceSquared > h[right].distanceSquared
}

func (h neighborHeap) Swap(left int, right int) {
	h[left], h[right] = h[right], h[left]
}

func (h *neighborHeap) Push(value any) {
	*h = append(*h, value.(heapNeighbor))
}

func (h *neighborHeap) Pop() any {
	old := *h
	lastIndex := len(old) - 1
	value := old[lastIndex]
	*h = old[:lastIndex]
	return value
}
