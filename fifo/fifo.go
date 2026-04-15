package fifo

import (
	"Paging/algorithm"
)

type FIFO struct {
	algorithm.Algorithm
}

func NewFIFO(alg *algorithm.Algorithm) *FIFO {
	return &FIFO{
		Algorithm: *alg,
	}
}

func (f *FIFO) IsInMemory(page int) bool {
	index := f.FindPageInMemory(page)
	if index == -1 {
		return false
	} else {
		return true
	}

}

func (f *FIFO) MainBody() {
	for i, page := range f.PageStream {
		foundInMemory := f.IsInMemory(page)

		if foundInMemory {
			f.MakeRecord("❎", i+1, page)
			continue
		}

		f.PageFaults += 1

		f.CommonPart(i, page)

	}
}
