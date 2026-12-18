# Assignment 1 — Go Basics

Run `go run .` from the directory containing go.mod with Go 1.22 or later.
Enter a number and press Enter. Choose 0 to exit.

Choose 1 for Library. Options 2–4 are still placeholders.

## Library

The library keeps its books until you exit the program. Choose 0 to return
to the main menu.

This sample session omits repeated menus.

```text
=== Library ===
1. Add book
2. Borrow book
3. Return book
4. List available books
0. Back
> 1
ID: B1
Title: The Go Programming Language
Author: Donovan
Book added.
> 4
B1: The Go Programming Language by Donovan
> 2
ID: B1
Book borrowed.
> 4
No available books.
> 3
ID: B1
Book returned.
> 0
```
