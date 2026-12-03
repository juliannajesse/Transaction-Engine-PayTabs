package main

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"strings"
	"sync"
	"time"
)

type Card struct {
	CardNumber string  `json:"cardNumber"`
	CardHolder string  `json:"cardHolder"`
	PINHash    string  `json:"-"`
	Balance    float64 `json:"balance"`
	Status     string  `json:"status"`
}

type Transaction struct {
	ID        string    `json:"id"`
	Card      string    `json:"card"`
	Type      string    `json:"type"`
	Amount    float64   `json:"amount"`
	Status    string    `json:"status"`
	Timestamp time.Time `json:"timestamp"`
}

type TransactionRequest struct {
	CardNumber string  `json:"cardNumber"`
	PIN        string  `json:"pin"`
	Type       string  `json:"type"`
	Amount     float64 `json:"amount"`
}

var (
	cards = map[string]*Card{
		"4111111111111111": {
			CardNumber: "4111111111111111",
			CardHolder: "Test Customer",
			PINHash:    hashPIN("1234"),
			Balance:    5000,
			Status:     "ACTIVE",
		},

		"4222222222222222": {
			CardNumber: "4222222222222222",
			CardHolder: "Blocked Customer",
			PINHash:    hashPIN("5678"),
			Balance:    3000,
			Status:     "BLOCKED",
		},
	}

	transactions []Transaction
	mu           sync.Mutex
)

func hashPIN(pin string) string {
	hash := sha256.Sum256([]byte(pin))
	return hex.EncodeToString(hash[:])
}

func generateID() string {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		panic(err)
	}
	return hex.EncodeToString(bytes)
}

func respond(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

// TRANSACTION API
func transactionHandler(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		respond(w, http.StatusMethodNotAllowed,
			map[string]string{"error": "POST method required"})
		return
	}

	var req TransactionRequest

	err := json.NewDecoder(r.Body).Decode(&req)

	if err != nil {
		respond(w, http.StatusBadRequest,
			map[string]string{"error": "Invalid JSON"})
		return
	}

	if req.Amount <= 0 {
		respond(w, http.StatusBadRequest,
			map[string]string{"error": "Amount must be positive"})
		return
	}

	if req.Amount*100 != float64(int64(req.Amount*100)) {
		respond(w, http.StatusBadRequest,
			map[string]string{"error": "Amount cannot have more than two decimal places"})
		return
	}

	req.Type = strings.ToUpper(req.Type)

	if req.Type != "WITHDRAW" && req.Type != "TOPUP" {
		respond(w, http.StatusBadRequest,
			map[string]string{"error": "Invalid transaction type"})
		return
	}

	mu.Lock()
	defer mu.Unlock()

	card, exists := cards[req.CardNumber]

	if !exists {
		respond(w, http.StatusUnauthorized,
			map[string]string{"error": "Invalid card"})
		return
	}

	if card.Status != "ACTIVE" {
		respond(w, http.StatusForbidden,
			map[string]string{"error": "Card is blocked"})
		return
	}

	if card.PINHash != hashPIN(req.PIN) {
		respond(w, http.StatusUnauthorized,
			map[string]string{"error": "Invalid PIN"})
		return
	}

	status := "SUCCESS"

	if req.Type == "WITHDRAW" {

		if card.Balance < req.Amount {
			status = "DECLINED"
		} else {
			card.Balance -= req.Amount
		}

	} else if req.Type == "TOPUP" {
		card.Balance += req.Amount
	}

	txn := Transaction{
		ID:        generateID(),
		Card:      req.CardNumber,
		Type:      req.Type,
		Amount:    req.Amount,
		Status:    status,
		Timestamp: time.Now(),
	}

	transactions = append(transactions, txn)

	if status == "DECLINED" {
		respond(w, http.StatusBadRequest, map[string]interface{}{
			"message":     "Insufficient balance",
			"transaction": txn,
			"balance":     card.Balance,
		})
		return
	}

	respond(w, http.StatusOK, map[string]interface{}{
		"message":     "Transaction successful",
		"transaction": txn,
		"balance":     card.Balance,
	})
}

// BALANCE API
func balanceHandler(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodGet {
		respond(w, http.StatusMethodNotAllowed,
			map[string]string{"error": "GET method required"})
		return
	}

	cardNumber := strings.TrimPrefix(
		r.URL.Path, "/api/card/balance/")

	mu.Lock()
	defer mu.Unlock()

	card, exists := cards[cardNumber]

	if !exists {
		respond(w, http.StatusNotFound,
			map[string]string{"error": "Card not found"})
		return
	}

	respond(w, http.StatusOK, card)
}

// TRANSACTION HISTORY API
func historyHandler(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodGet {
		respond(w, http.StatusMethodNotAllowed,
			map[string]string{"error": "GET method required"})
		return
	}

	cardNumber := strings.TrimPrefix(
		r.URL.Path, "/api/card/transactions/")

	mu.Lock()
	defer mu.Unlock()

	if _, exists := cards[cardNumber]; !exists {
		respond(w, http.StatusNotFound,
			map[string]string{"error": "Card not found"})
		return
	}

	var result []Transaction

	for _, txn := range transactions {
		if txn.Card == cardNumber {
			result = append(result, txn)
		}
	}

	respond(w, http.StatusOK, result)
}

func main() {

	http.HandleFunc("/api/transaction", transactionHandler)

	http.HandleFunc("/api/card/balance/", balanceHandler)

	http.HandleFunc("/api/card/transactions/", historyHandler)

	fmt.Println("===================================")
	fmt.Println(" PAYTABS TRANSACTION PROCESSING ENGINE")
	fmt.Println("===================================")
	fmt.Println("Server running at http://localhost:8081")

	log.Fatal(http.ListenAndServe(":8081", nil))
}
