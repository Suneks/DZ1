package examples

import "fmt"

func CreatePotok() {
	s := []int{10, 20, 30, 40, 50}

	fmt.Println("Чтение 1:")
	readSlice(s)

	fmt.Println("Чтение 2:")
	readSlice(s)
}

func readSlice(slice []int) {
	for i, val := range slice {
		fmt.Printf("  Элемент [%d] = %d\n", i, val)
	}
}

func CreatePotokWrite() {
	s := []int{0, 0, 0, 0, 0}
	fmt.Println("Начальныйслайс:", s)

	writeToSlice(&s, 2, 100)
	writeToSlice(&s, 2, 200)

	fmt.Println("Финальныйслайс:", s)
}

func writeToSlice(slice *[]int, index int, value int) {
	(*slice)[index] = value
	fmt.Printf("Записано: s[%d] = %d\n", index, value)
}
