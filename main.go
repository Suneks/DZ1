package main

import (
	"dz_sasha/examples"
	"fmt"
)

func main() {
	fmt.Println("=== Паника ===")
	examples.ExamplePanic()

	fmt.Println("\n=== Чтение и запись ===")
	examples.CreatePotok()
	examples.CreatePotokWrite()

	fmt.Println("\n=== Переменные ===")
	examples.MainSuccess()
}
