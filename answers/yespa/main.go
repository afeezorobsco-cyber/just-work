package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

func main() {
	file, err := os.ReadFile("standard.txt")
	if err != nil {
		log.Fatal("error reading file", err)
		return 
	}
	
	arc := strings.Split(string(file), "\n")

	var result strings.Builder

	text := "Hello"

	for i := 0; i <= 8; i++ {
		for _, ch := range text {
			if ch < 32 || ch > 126 {
				continue 
			}
			print := int(ch) - 32
			start := print * 9
			result.WriteString(arc[start+i])
		}
		result.WriteString("\n")

	}
	fmt.Print(result.String())
}