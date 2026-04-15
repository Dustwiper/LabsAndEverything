package algorithm

import (
	"fmt"
)

type PagingAlgorithm interface {
	MainBody()
	Show()
	MakeRecord(status string, number int, nextPage int)
	GetMemorySections() int
	GetMemory() []int
	FindPageInMemory(page int) int
}

type Record struct {
	ISPageFault    string
	CurrentMemory  []int
	NumberOfAppeal int
	NextPage       int
}

type Algorithm struct {
	Name           string
	PageFaults     int
	MemorySections int
	Memory         []int
	PageStream     []int
	History        []Record
}

func NewAlgorithm(name string, memBlocks int, memory []int, pages []int) *Algorithm {

	mem := make([]int, len(memory), memBlocks)
	copy(mem, memory)

	return &Algorithm{
		Name:           name,
		MemorySections: memBlocks,
		Memory:         mem,
		PageStream:     pages,
	}
}

func (a *Algorithm) Show() {
	fmt.Println(a.Name)

	fmt.Println("Номер\t Память\t\tСлед. страница\tПрерывание ")
	for i := range a.History {
		fmt.Println(a.History[i].NumberOfAppeal, "\t",
			a.History[i].CurrentMemory, "\t\t←",
			a.History[i].NextPage, "  \t",
			a.History[i].ISPageFault, "\t\t\t",
		)
	}
	fmt.Println()
	fmt.Println("Конечные страницы в памяти", a.Memory)
	fmt.Println("Прерываний:", a.PageFaults)
	fmt.Println()
}

func (a *Algorithm) CommonPart(index int, page int) {
	if len(a.Memory) < a.MemorySections {
		a.MakeRecord("☑", index+1, page)
		a.Memory = append(a.Memory, page)

	} else {
		a.MakeRecord("☑", index+1, page)
		copy(a.Memory, a.Memory[1:])
		a.Memory[len(a.Memory)-1] = page
	}
}

func (a *Algorithm) MakeRecord(status string, number int, nextPage int) {
	var currentRecord = make([]int, len(a.Memory))
	copy(currentRecord, a.Memory)

	a.History = append(a.History, Record{
		CurrentMemory:  currentRecord,
		ISPageFault:    status,
		NumberOfAppeal: number,
		NextPage:       nextPage,
	})
}

func (a *Algorithm) GetMemorySections() int { return a.MemorySections }
func (a *Algorithm) GetMemory() []int       { return a.Memory }

func (a *Algorithm) FindPageInMemory(page int) int {
	memoryState := a.GetMemory()
	var indexToReturn int = -1
	for j := range memoryState {
		if memoryState[j] == page {
			indexToReturn = j
			break
		}
	}
	return indexToReturn
}
