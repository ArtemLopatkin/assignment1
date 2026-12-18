package library

import (
	"bufio"
	"fmt"
	"strings"
)

func readField(input *bufio.Scanner, prompt string) (string, bool) {
	for {
		fmt.Print(prompt)
		if !input.Scan() {
			return "", false
		}
		value := strings.TrimSpace(input.Text())
		if value != "" {
			return value, true
		}
		fmt.Println("This field cannot be empty.")
	}
}

func (l *Library) RunMenu(input *bufio.Scanner) {
	for {
		fmt.Println("=== Library ===")
		fmt.Println("1. Add book")
		fmt.Println("2. Borrow book")
		fmt.Println("3. Return book")
		fmt.Println("4. List available books")
		fmt.Println("0. Back")
		fmt.Print("> ")

		if !input.Scan() {
			return
		}

		switch strings.TrimSpace(input.Text()) {
		case "1":
			id, ok := readField(input, "ID: ")
			if !ok {
				return
			}
			if err := l.checkNewID(id); err != nil {
				fmt.Println("Error:", err)
				continue
			}
			title, ok := readField(input, "Title: ")
			if !ok {
				return
			}
			author, ok := readField(input, "Author: ")
			if !ok {
				return
			}
			book := Book{ID: id, Title: title, Author: author}
			if err := l.AddBook(book); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book added.")
			}
		case "2":
			id, ok := readField(input, "ID: ")
			if !ok {
				return
			}
			if err := l.BorrowBook(id); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book borrowed.")
			}
		case "3":
			id, ok := readField(input, "ID: ")
			if !ok {
				return
			}
			if err := l.ReturnBook(id); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book returned.")
			}
		case "4":
			books := l.ListAvailableBooks()
			if len(books) == 0 {
				fmt.Println("No available books.")
			}
			for _, book := range books {
				fmt.Printf("%s: %s by %s\n", book.ID, book.Title, book.Author)
			}
		case "0":
			return
		default:
			fmt.Println("Please enter a number from 0 to 4.")
		}
	}
}
