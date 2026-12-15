package library

import (
	"bufio"
	"fmt"
	"io"
	"strings"
)

func RunMenu(in io.Reader, out io.Writer) {
	reader := bufio.NewReader(in)
	library := NewLibrary()

	for {
		fmt.Fprintln(out, "=== Library ===")
		fmt.Fprintln(out, "1. Add book  2. Borrow  3. Return  4. List available  0. Back")
		choice := readLine(reader)

		switch choice {
		case "1":
			addBook(reader, out, library)
		case "2":
			borrowBook(reader, out, library)
		case "3":
			returnBook(reader, out, library)
		case "4":
			listAvailable(out, library)
		case "0":
			return
		default:
			fmt.Fprintln(out, "Error: unknown menu option")
		}
	}
}

func addBook(reader *bufio.Reader, out io.Writer, library *Library) {
	fmt.Fprint(out, "ID: ")
	id := readLine(reader)
	fmt.Fprint(out, "Title: ")
	title := readLine(reader)
	fmt.Fprint(out, "Author: ")
	author := readLine(reader)

	if err := library.AddBook(Book{ID: id, Title: title, Author: author}); err != nil {
		fmt.Fprintln(out, "Error:", err)
		return
	}
	fmt.Fprintln(out, "Book added.")
}

func borrowBook(reader *bufio.Reader, out io.Writer, library *Library) {
	fmt.Fprint(out, "ID: ")
	id := readLine(reader)
	if err := library.BorrowBook(id); err != nil {
		fmt.Fprintln(out, "Error:", err)
		return
	}
	fmt.Fprintln(out, "Book borrowed.")
}

func returnBook(reader *bufio.Reader, out io.Writer, library *Library) {
	fmt.Fprint(out, "ID: ")
	id := readLine(reader)
	if err := library.ReturnBook(id); err != nil {
		fmt.Fprintln(out, "Error:", err)
		return
	}
	fmt.Fprintln(out, "Book returned.")
}

func listAvailable(out io.Writer, library *Library) {
	books := library.ListAvailableBooks()
	if len(books) == 0 {
		fmt.Fprintln(out, "No available books.")
		return
	}

	for _, book := range books {
		fmt.Fprintf(out, "%s: %s by %s\n", book.ID, book.Title, book.Author)
	}
}

func readLine(reader *bufio.Reader) string {
	line, err := reader.ReadString('\n')
	if err != nil && err != io.EOF {
		return ""
	}
	return strings.TrimSpace(line)
}
