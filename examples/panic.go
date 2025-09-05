package examples

import "fmt"

func ExamplePanic() {
	s := []int{1, 2, 3}
	index := 5

	if index < len(s) {
		fmt.Println("Элемент:", s[index])
	} else {
		fmt.Println("Паника: Индекс вне диапазона")
	}
}
