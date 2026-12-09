package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	bank "github.com/maussym/Assignment-1/Bank"
	company "github.com/maussym/Assignment-1/Company"
	library "github.com/maussym/Assignment-1/Library"
	shapes "github.com/maussym/Assignment-1/Shapes"
)

var input = bufio.NewScanner(os.Stdin)

func ask(prompt string) string {
	fmt.Print(prompt)
	if !input.Scan() {
		if err := input.Err(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		os.Exit(0)
	}
	return strings.TrimSpace(input.Text())
}

func report(err error, success string) {
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println(success)
}

func main() {
	var books library.Library
	var account bank.BankAccount
	for {
		fmt.Println("\n1 Library | 2 Shapes | 3 Company | 4 Bank | 0 Exit")
		switch ask("Choice: ") {
		case "1":
			libraryMenu(&books)
		case "2":
			showShapes()
		case "3":
			showEmployees()
		case "4":
			bankMenu(&account)
		case "0":
			return
		default:
			fmt.Println("Choose a number from 0 to 4.")
		}
	}
}

func libraryMenu(books *library.Library) {
	for {
		fmt.Println("\n1 Add | 2 Borrow | 3 Return | 4 List available | 0 Back")
		switch ask("Library: ") {
		case "1":
			book := library.Book{
				ID:     ask("ID: "),
				Title:  ask("Title: "),
				Author: ask("Author: "),
			}
			report(books.AddBook(book), "Book added.")
		case "2":
			report(books.BorrowBook(ask("ID: ")), "Book borrowed.")
		case "3":
			report(books.ReturnBook(ask("ID: ")), "Book returned.")
		case "4":
			available := books.ListAvailableBooks()
			if len(available) == 0 {
				fmt.Println("No available books.")
			}
			for _, book := range available {
				fmt.Printf("%s | %s | %s\n", book.ID, book.Title, book.Author)
			}
		case "0":
			return
		default:
			fmt.Println("Choose a number from 0 to 4.")
		}
	}
}

func showShapes() {
	figures := []shapes.Shape{
		shapes.Rectangle{Width: 3, Height: 4},
		shapes.Circle{Radius: 2},
		shapes.Square{Side: 5},
		shapes.Triangle{A: 3, B: 4, C: 5},
	}
	for _, figure := range figures {
		fmt.Printf("%T | area %.2f | perimeter %.2f\n", figure, figure.Area(), figure.Perimeter())
	}
}

func showEmployees() {
	var team company.Company
	team.AddEmployee(101, company.FullTimeEmployee{Name: "Aida", MonthlySalary: 350000})
	team.AddEmployee(102, company.PartTimeEmployee{Name: "Amir", HourlyRate: 2500})
	team.ListEmployees()
}

func bankMenu(account *bank.BankAccount) {
	for {
		fmt.Println("\n1 Deposit | 2 Withdraw | 3 Balance | 0 Back")
		choice := ask("Bank: ")
		switch choice {
		case "1", "2":
			amount, err := strconv.ParseInt(ask("Amount (whole KZT): "), 10, 64)
			if err != nil {
				fmt.Println("Enter a whole number.")
				continue
			}
			if choice == "1" {
				report(account.Deposit(amount), "Deposit recorded.")
			} else {
				report(account.Withdraw(amount), "Withdrawal recorded.")
			}
		case "3":
			fmt.Printf("Balance: %d KZT\n", account.GetBalance())
		case "0":
			return
		default:
			fmt.Println("Choose a number from 0 to 3.")
		}
	}
}
