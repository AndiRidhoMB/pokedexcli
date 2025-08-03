package main

import (
	"fmt"
	"strings"
)

func main () {
	fmt.Println("Hello, World!")
}


func cleanInput(text string) []string {
	formattedText := strings.ToLower(strings.TrimSpace(text))
	stringList := strings.Fields(formattedText)

	return stringList
}