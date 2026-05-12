package main

import "fmt"

func main() {
	var name string

	fmt.Print("名前を入力してください: ")
	fmt.Scanln(&name)

	fmt.Printf("こんにちは、%sさん！\n", name)
}