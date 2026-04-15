package main

import (
	"Paging/algorithm"
	"Paging/fifo"
	"Paging/lru"
	"fmt"
)

type inputData struct {
	initialMemoryData []int
	memoryBlocks      int
	pageFlow          []int
}

func main() {
	inputCondition := allocateInputCondition()

	newAlgorithmFIFO := algorithm.NewAlgorithm(
		"FIFO",
		inputCondition.memoryBlocks,
		inputCondition.initialMemoryData,
		inputCondition.pageFlow,
	)

	showInitialData(inputCondition)

	FIFO := fifo.NewFIFO(newAlgorithmFIFO)
	FIFO.MainBody()
	FIFO.Show()

	newAlgorithmLRU := algorithm.NewAlgorithm(
		"LRU",
		inputCondition.memoryBlocks,
		inputCondition.initialMemoryData,
		inputCondition.pageFlow,
	)

	LRU := lru.NewLRU(newAlgorithmLRU)
	LRU.MainBody()
	LRU.Show()

}

func allocateInputCondition() *inputData {
	return &inputData{
		initialMemoryData: []int{8, 2, 9, 6},
		memoryBlocks:      6,
		pageFlow:          []int{7, 8, 9, 2, 1, 0, 8, 9, 2, 4, 6, 8, 2, 1, 8, 9},
	}

}

func showInitialData(i *inputData) {
	fmt.Println("Исходные данные в памяти: ", i.initialMemoryData)
	fmt.Println("Порядок запрашиваемых страниц: ", i.pageFlow)
}
