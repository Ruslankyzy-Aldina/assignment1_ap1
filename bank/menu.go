package bank

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
)

func RunMenu(in io.Reader, out io.Writer) {
	reader := bufio.NewReader(in)
	account := NewBankAccount("A1", "Account holder", 0)

	for {
		fmt.Fprintln(out, "=== Bank ===")
		fmt.Fprintln(out, "1. Deposit  2. Withdraw  3. Balance  4. Transaction history  0. Back")

		switch readLine(reader) {
		case "1":
			amount, ok := readAmount(reader, out)
			if ok {
				if err := account.Deposit(amount); err != nil {
					fmt.Fprintln(out, "Error:", err)
				} else {
					fmt.Fprintln(out, "Deposit successful.")
				}
			}
		case "2":
			amount, ok := readAmount(reader, out)
			if ok {
				if err := account.Withdraw(amount); err != nil {
					fmt.Fprintln(out, "Error:", err)
				} else {
					fmt.Fprintln(out, "Withdrawal successful.")
				}
			}
		case "3":
			fmt.Fprintf(out, "Balance: %.2f\n", account.GetBalance())
		case "4":
			for _, transaction := range account.Transactions {
				fmt.Fprintln(out, transaction)
			}
		case "0":
			return
		default:
			fmt.Fprintln(out, "Error: unknown menu option")
		}
	}
}

func readAmount(reader *bufio.Reader, out io.Writer) (float64, bool) {
	fmt.Fprint(out, "Amount: ")
	amount, err := strconv.ParseFloat(readLine(reader), 64)
	if err != nil {
		fmt.Fprintln(out, "Error: invalid amount")
		return 0, false
	}
	return amount, true
}

func readLine(reader *bufio.Reader) string {
	line, err := reader.ReadString('\n')
	if err != nil && err != io.EOF {
		return ""
	}
	return strings.TrimSpace(line)
}
