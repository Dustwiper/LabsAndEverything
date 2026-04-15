package lru

import (
	"Paging/algorithm"
)

type LRU struct {
	algorithm.Algorithm
}

func NewLRU(a *algorithm.Algorithm) *LRU {
	return &LRU{
		Algorithm: *a,
	}
}

func (l *LRU) IsInMemory(page int) (bool, int) {
	index := l.FindPageInMemory(page)
	if index == -1 {
		return false, index
	} else {
		return true, index
	}

}

func (l *LRU) MainBody() {
	for i, page := range l.PageStream {
		foundInMemory, index := l.IsInMemory(page)
		if foundInMemory {
			l.MakeRecord("❎", i+1, page)
			l.changePageAllocation(index, page)
			continue
		} else {
			l.PageFaults += 1

			l.CommonPart(i, page)
		}
	}
}

func (l *LRU) changePageAllocation(oldIndex int, page int) {
	copy(l.Memory[oldIndex:], l.Memory[oldIndex+1:])
	l.Memory[len(l.Memory)-1] = page
}
