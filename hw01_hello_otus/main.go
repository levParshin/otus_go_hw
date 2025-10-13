package main

import (
	"fmt"

	"golang.org/x/example/hello/reverse"
)

func main() {
	originString := "Hello, OTUS!"
	reversedString := reverse.String(originString)
	fmt.Println(reversedString)
}
