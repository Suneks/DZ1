package examples

import "fmt"

var globalMessage = "Я видна везде!"

var PublicMessage = "Видно всем"
var privateMessage = "Только здесь"

func printGlobal() {
	fmt.Println(globalMessage)
}

func MainSuccess() {
	fmt.Println(globalMessage)
	printGlobal()

	fmt.Println(PublicMessage)
	fmt.Println(privateMessage)
}
