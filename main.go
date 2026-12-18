package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/ArtemLopatkin/assignment1/library"
	"github.com/ArtemLopatkin/assignment1/shapes"
)

func main() {
	input := bufio.NewScanner(os.Stdin)
	lib := library.NewLibrary()

	for {
		fmt.Println("=== Assignment 1 ===")
		fmt.Println("1. Library")
		fmt.Println("2. Shapes")
		fmt.Println("3. Company")
		fmt.Println("4. Bank")
		fmt.Println("0. Exit")
		fmt.Print("> ")

		if !input.Scan() {
			break
		}

		switch strings.TrimSpace(input.Text()) {
		case "1":
			lib.RunMenu(input)
		case "2":
			shapes.PrintShapes()
		case "3":
			fmt.Println("Company is not implemented yet.")
		case "4":
			fmt.Println("Bank is not implemented yet.")
		case "0":
			return
		default:
			fmt.Println("Please enter a number from 0 to 4.")
		}
	}

	if err := input.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "Input error:", err)
	}
}
