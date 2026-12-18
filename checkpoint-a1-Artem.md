## Checkpoint – week 2 practice, 18.12.2026

Artem, SE-2507. Reviewer: Nursultan.

### Summary

- Ping-pong: answered 3 card(s) (✓ 2, ~ 1, ✗ 0), asked or judged 3.
- Sabotage: found the bug in 1:34, 1 hint(s) – Deposit loses its star.
- Change race: Employees in order – 3/3 tests in 3:52.
- Recall: 2 of 5 answers about my code exactly right.

### Official check (A1 handout)

| #   | Check                | Result          | Note                           |
| --- | -------------------- | --------------- | ------------------------------ |
| 1   | go run, menu, go vet | Passed          | –                              |
| 2   | Library errors       | Passed          | –                              |
| 3   | Shapes 3-4-5         | Passed          | –                              |
| 4   | Bank edge cases      | Could not check | bank structure is not finished |

- The clearest name, and why: ReturnBook is the clearest method
- The least clear name, and why: checkNewID is the least clear method beacause it isn't clear what this method checks

#### Requirements sweep

| ID  | Requirement                                                                       | Result  | Note                      |
| --- | --------------------------------------------------------------------------------- | ------- | ------------------------- |
| P1  | Four lowercase packages; only main.go has package main                            | OK      | –                         |
| P2  | go run . works and go vet ./... is clean                                          | OK      | –                         |
| L1  | Book has ID (string), Title, Author, IsBorrowed (bool)                            | OK      | –                         |
| L2  | Library keeps a map[string]Book; NewLibrary() *Library makes the map              | OK      | –                         |
| L3  | AddBook refuses a duplicate ID                                                    | OK      | –                         |
| L4  | BorrowBook refuses a missing or already borrowed book                             | OK      | –                         |
| L5  | ReturnBook refuses a missing or not borrowed book                                 | OK      | –                         |
| L6  | ListAvailableBooks shows only books that are not borrowed                         | OK      | –                         |
| L7  | Menu: Add, Borrow, Return, List available, Back                                   | OK      | –                         |
| S1  | Shape interface with Area() and Perimeter() (float64)                             | OK      | –                         |
| S2  | Rectangle, Circle, Square, Triangle implement Shape; triangle uses Heron          | OK      | –                         |
| S3  | One []Shape loop prints type, area, perimeter with 2 decimals                     | OK      | –                         |
| C1  | Employee interface with GetDetails() string                                       | Problem | structure is not finished |
| C2  | FullTimeEmployee and PartTimeEmployee both implement Employee                     | Problem | structure is not finished |
| C3  | Company keeps map[uint64]Employee; NewCompany() *Company                          | Problem | structure is not finished |
| C4  | AddEmployee refuses a duplicate ID                                                | Problem | structure is not finished |
| C5  | ListEmployees prints the details of every employee                                | Problem | structure is not finished |
| B1  | BankAccount has AccountNumber, HolderName, Balance (float64), a transaction slice | Problem | structure is not finished |
| B2  | Deposit refuses 0 and negative amounts                                            | Problem | structure is not finished |
| B3  | Withdraw refuses 0, negative and more than the balance                            | Problem | structure is not finished |
| B4  | GetBalance() returns the balance                                                  | Problem | structure is not finished |
| B5  | Only successful operations go into the history                                    | Problem | structure is not finished |
| B6  | Menu: Deposit, Withdraw, Balance, Transaction history, Back                       | Problem | structure is not finished |

### Fix before Sunday 23:59

Nothing found in class.

### Ping-pong cards I answered

| Card          | Req. | Topic                 | Result | My prediction                                                                       | Did what A1 asks |
| ------------- | ---- | --------------------- | ------ | ----------------------------------------------------------------------------------- | ---------------- |
| Lowercase it  | P1   | Packages and names    | ✓      | –                                                                                   | yes              |
| go vet        | P2   | Packages and names    | ✓      | I expected go vet ./... to print nothing because the project had no obvious errors. | –                |
| Same ID twice | L3   | Errors and edge cases | ~      | Error: Book with ID "id" already exists                                             | yes              |

### Recall – my code from memory

| Question                                                                       | My answer                                                                                                      | Result |
| ------------------------------------------------------------------------------ | -------------------------------------------------------------------------------------------------------------- | ------ |
| The exact name and type of the field where BankAccount keeps its transactions. | -                                                                                                              | ✗      |
| The exact error message when you borrow a book that does not exist.            | Error: Book "id" not found                                                                                     | ✓      |
| Which of your BankAccount methods have a pointer receiver?                     | -                                                                                                              | ✗      |
| How does your Shapes loop print the type name (Rectangle, Circle…)?            | use reflect.TypeOf(shape).Name() to get the name of each shape's concrete type and print it using fmt.Printf() | ✓      |
| Key type and value type of the map in Company.                                 | -                                                                                                              | ✗      |

### To revise before the Defence Quiz

- Maps – Lecture 1: comma ok, nil map, iteration order is not fixed.
- Slices and append – Lecture 1: append returns the new slice – always assign it.
- Pointer receivers – Lecture 2: value receiver = copy, pointer receiver = the original.

### What I changed after the checkpoint

(Write it here after you fix things, then commit.)
