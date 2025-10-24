package main

import (
	"fmt"
	"github.com/caelius321/bank"
	"log"
	"net/http"
	"strconv"
)

var accounts = map[float64]*bank.Account{}

func main() {
	accounts[1001] = &bank.Account{
		Customer: bank.Customer{
			Name:    "John",
			Address: "Los Angeles, California",
			Phone:   "(213) 555 0147",
		},
		Number: 1001,
	}
	accounts[1002] = &bank.Account{
		Customer: bank.Customer{
			Name:    "Xu",
			Address: "Los Angeles, California",
			Phone:   "(213) 256 0523",
		},
		Number: 1002,
	}

	http.HandleFunc("/statement", statement)
	http.HandleFunc("/deposit", deposit)
	http.HandleFunc("/withdraw", withdraw)
	http.HandleFunc("/transfer", transfer)
	log.Fatal(http.ListenAndServe("localhost:8080", nil))

}

func statement(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	numberqs := r.URL.Query().Get("number")
	fmt.Printf("Request Got:%v\n", r.URL)
	if numberqs == "" {
		fmt.Fprintf(w, "Account number is missing")
		return
	}

	if number, err := strconv.ParseFloat(numberqs, 64); err != nil {
		fmt.Fprintf(w, "Invalid account number")
	} else {
		account, ok := accounts[number]
		if !ok {
			fmt.Fprintf(w, "Account with number %v can't found", number)
		} else {
			fmt.Fprintf(w, bank.Statement(account))
		}
	}
}
func deposit(w http.ResponseWriter, req *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	numberqs := req.URL.Query().Get("number")
	amountqs := req.URL.Query().Get("amount")

	if numberqs == "" {
		fmt.Fprintf(w, "Account number is missing!")
		return
	}

	if number, err := strconv.ParseFloat(numberqs, 64); err != nil {
		fmt.Fprintf(w, "Invalid account number!")
	} else if amount, err := strconv.ParseFloat(amountqs, 64); err != nil {
		fmt.Fprintf(w, "Invalid amount number!")
	} else {
		account, ok := accounts[number]
		if !ok {
			fmt.Fprintf(w, "Account with number %v can't be found!", number)
		} else {
			err := account.Deposit(amount)
			if err != nil {
				fmt.Fprintf(w, "%v", err)
			} else {
				fmt.Fprintf(w, bank.Statement(account))
			}
		}
	}
}
func withdraw(w http.ResponseWriter, req *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	numberqs := req.URL.Query().Get("number")
	amountqs := req.URL.Query().Get("amount")

	if numberqs == "" {
		fmt.Fprintf(w, "Account number is missing!")
		return
	}

	if number, err := strconv.ParseFloat(numberqs, 64); err != nil {
		fmt.Fprintf(w, "Invalid account number!")
	} else if amount, err := strconv.ParseFloat(amountqs, 64); err != nil {
		fmt.Fprintf(w, "Invalid amount number!")
	} else {
		account, ok := accounts[number]
		if !ok {
			fmt.Fprintf(w, "Account with number %v can't be found!", number)
		} else {
			err := account.Withdraw(amount)
			if err != nil {
				fmt.Fprintf(w, "%v", err)
			} else {
				fmt.Fprintf(w, bank.Statement(account))
			}
		}
	}
}

func transfer(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	numberqs := r.URL.Query().Get("number")
	amountqs := r.URL.Query().Get("amount")
	receiverqs := r.URL.Query().Get("receiver")
	//get request

	if numberqs == "" {
		fmt.Fprintf(w, "Account number is missing!")
		return
	}
	if receiverqs == "" {
		fmt.Fprintf(w, "Receiver account number is missing!")
		return
	}
	//find query

	number, errn := strconv.ParseFloat(numberqs, 64)
	if errn != nil {
		fmt.Fprintf(w, "Invalid account number!")
		return
	}
	recnum, errr := strconv.ParseFloat(receiverqs, 64)
	if errr != nil {
		fmt.Fprintf(w, "Invalid receiver account number!")
		return
	}
	amount, erra := strconv.ParseFloat(amountqs, 64)
	if erra != nil {
		fmt.Fprintf(w, "Invalid amount number!")
		return
	}
	//get parameter

	account, ok := accounts[number]
	if !ok {
		fmt.Fprintf(w, "Account with number %v can't be found!", number)
		return
	}
	receiver, ook := accounts[recnum]
	if !ook {
		fmt.Fprintf(w, "Account with number %v can't be found!", recnum)
		return
	}
	//find accounts

	if err := account.Transfer(amount, receiver); err != nil {
		fmt.Fprintf(w, "%v", err)
	} else {
		fmt.Fprintf(w, "[%v,%v]", bank.Statement(account), bank.Statement(receiver))
	}
}
