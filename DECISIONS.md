## Checkpoint – week 2 practice, 18.12.2026

Aldina, SE-2518. Reviewer: Akmaral.

### Summary

- Ping-pong: answered 3 card(s) (✓ 2, ~ 1, ✗ 0), asked or judged 3.
- Sabotage: found the bug in 1:35, 1 hint(s) – Borrowed but not saved.
- Change race: Employees in order – 3/3 tests in 5:06.
- Recall: 3 of 5 answers about my code exactly right.

### Official check (A1 handout)

| #   | Check                | Result | Note |
| --- | -------------------- | ------ | ---- |
| 1   | go run, menu, go vet | Passed | –    |
| 2   | Library errors       | Passed | –    |
| 3   | Shapes 3-4-5         | Passed | –    |
| 4   | Bank edge cases      | Passed | –    |

- The clearest name, and why: ListAvailableBooks is the clearest name because it clearly explains that the method returns books that are currently available.
- The least clear name, and why: readLine is the least clear name because it does not show which input it reads or how the text will be used.

#### Requirements sweep

| ID  | Requirement                                                                       | Result  | Note                                                                                                                                |
| --- | --------------------------------------------------------------------------------- | ------- | ----------------------------------------------------------------------------------------------------------------------------------- |
| P1  | Four lowercase packages; only main.go has package main                            | OK      | –                                                                                                                                   |
| P2  | go run . works and go vet ./... is clean                                          | OK      | –                                                                                                                                   |
| L1  | Book has ID (string), Title, Author, IsBorrowed (bool)                            | OK      | –                                                                                                                                   |
| L2  | Library keeps a map[string]Book; NewLibrary() *Library makes the map              | OK      | –                                                                                                                                   |
| L3  | AddBook refuses a duplicate ID                                                    | OK      | –                                                                                                                                   |
| L4  | BorrowBook refuses a missing or already borrowed book                             | Problem | BorrowBook changes only a copy of the book and does not save it back to l.Books[id]. The same book can therefore be borrowed again. |
| L5  | ReturnBook refuses a missing or not borrowed book                                 | OK      | –                                                                                                                                   |
| L6  | ListAvailableBooks shows only books that are not borrowed                         | OK      | –                                                                                                                                   |
| L7  | Menu: Add, Borrow, Return, List available, Back                                   | OK      | –                                                                                                                                   |
| S1  | Shape interface with Area() and Perimeter() (float64)                             | OK      | –                                                                                                                                   |
| S2  | Rectangle, Circle, Square, Triangle implement Shape; triangle uses Heron          | OK      | –                                                                                                                                   |
| S3  | One []Shape loop prints type, area, perimeter with 2 decimals                     | OK      | –                                                                                                                                   |
| C1  | Employee interface with GetDetails() string                                       | OK      | –                                                                                                                                   |
| C2  | FullTimeEmployee and PartTimeEmployee both implement Employee                     | OK      | –                                                                                                                                   |
| C3  | Company keeps map[uint64]Employee; NewCompany() *Company                          | OK      | –                                                                                                                                   |
| C4  | AddEmployee refuses a duplicate ID                                                | OK      | –                                                                                                                                   |
| C5  | ListEmployees prints the details of every employee                                | OK      | –                                                                                                                                   |
| B1  | BankAccount has AccountNumber, HolderName, Balance (float64), a transaction slice | OK      | –                                                                                                                                   |
| B2  | Deposit refuses 0 and negative amounts                                            | OK      | –                                                                                                                                   |
| B3  | Withdraw refuses 0, negative and more than the balance                            | OK      | –                                                                                                                                   |
| B4  | GetBalance() returns the balance                                                  | OK      | –                                                                                                                                   |
| B5  | Only successful operations go into the history                                    | OK      | –                                                                                                                                   |
| B6  | Menu: Deposit, Withdraw, Balance, Transaction history, Back                       | OK      | –                                                                                                                                   |

### Fix before Sunday 23:59

- [x] L4 – BorrowBook changed only a copy of the book and did not save it back to l.Books[id]. Therefore, the book stayed available and could be borrowed again. _(Sabotage hunt)_
- [x] L4 – BorrowBook changes only a copy of the book and does not save it back to l.Books[id]. The same book can therefore be borrowed again. _(Official check by Akmaral)_

### Ping-pong cards I answered

| Card                          | Req. | Topic              | Result | My prediction | Did what A1 asks |
| ----------------------------- | ---- | ------------------ | ------ | ------------- | ---------------- |
| Lowercase it                  | P1   | Packages and names | ✓      | –             | yes              |
| The star that does not matter | L3   | Pointer receivers  | ~      | –             | yes              |
| x = append(x, …)              | B5   | Slices and append  | ✓      | –             | –                |

### Recall – my code from memory

| Question                                                                       | My answer                        | Result |
| ------------------------------------------------------------------------------ | -------------------------------- | ------ |
| The exact name and type of the field where BankAccount keeps its transactions. | Transactions []string            | ✓      |
| The exact error message when you borrow a book that does not exist.            | book X9 not found                | ✓      |
| Which of your BankAccount methods have a pointer receiver?                     | Deposit, Withdraw and GetBalance | ✓      |
| How does your Shapes loop print the type name (Rectangle, Circle…)?            | It uses fmt.Printf("%T", value)  | ✗      |
| Key type and value type of the map in Company.                                 | map[string]Employee              | ✗      |

### To revise before the Defence Quiz

- Maps – Lecture 1: comma ok, nil map, iteration order is not fixed.
- Interfaces – Lecture 2: implicit interfaces, the call goes to the stored concrete type.

### What I changed after the checkpoint

I fixed L4 in library/library.go by adding l.Books[id] = book after setting book.IsBorrowed = true. This saves the updated book back into the map and prevents the same book from being borrowed again. I ran go run . and go vet ./... after the fix, and both worked correctly. I committed the fix after the checkpoint.

## Assignment decisions

### 1. Map and slice

The Library uses a map because every book has a unique ID and the program needs to find books quickly by that ID. The BankAccount uses a slice because transactions must be stored as a chronological list. If the Library used a slice, finding a book would require checking every book. If the BankAccount used a map, it would be less suitable for keeping transaction order.

### 2. Pointer receiver

The methods Deposit and Withdraw in bank/bank.go need pointer receivers because they change the account balance and transaction history. With a value receiver, the method would modify only a copy of BankAccount. I checked this by observing that changes would not remain in the original account.

### 3. Employee interface

Company stores FullTimeEmployee and PartTimeEmployee in one map with type map[uint64]Employee. Both types implement GetDetails(). ListEmployees calls GetDetails() through the Employee interface, so Go automatically uses the correct method for the actual employee type.

### 4. Change request

To list books in the order they were added, I would add a slice containing the book IDs in Library. AddBook would append the new ID to this slice after adding the book to the map. ListAvailableBooks would loop through the slice instead of directly ranging over the map, because map iteration order is not fixed.

### 5. Checkpoint

During the checkpoint, BorrowBook had a bug because it changed only a copy of the book. The line l.Books[id] = book was missing, so the same book could be borrowed again. I added this line after setting IsBorrowed to true and then checked the project with go run . and go vet ./....
