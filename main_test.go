package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func setupTest() {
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

	transactions = nil
}

func performTransaction(req TransactionRequest) *httptest.ResponseRecorder {

	body, _ := json.Marshal(req)

	request := httptest.NewRequest(
		http.MethodPost,
		"/api/transaction",
		bytes.NewBuffer(body),
	)

	request.Header.Set("Content-Type", "application/json")

	response := httptest.NewRecorder()

	transactionHandler(response, request)

	return response
}

func TestSuccessfulWithdrawal(t *testing.T) {
	setupTest()

	req := TransactionRequest{
		CardNumber: "4111111111111111",
		PIN:        "1234",
		Type:       "WITHDRAW",
		Amount:     500,
	}

	response := performTransaction(req)

	if response.Code != http.StatusOK {
		t.Errorf("Expected 200, got %d", response.Code)
	}

	if cards[req.CardNumber].Balance != 4500 {
		t.Errorf("Expected balance 4500")
	}
}

func TestSuccessfulTopup(t *testing.T) {
	setupTest()

	req := TransactionRequest{
		CardNumber: "4111111111111111",
		PIN:        "1234",
		Type:       "TOPUP",
		Amount:     1000,
	}

	response := performTransaction(req)

	if response.Code != http.StatusOK {
		t.Errorf("Expected 200, got %d", response.Code)
	}

	if cards[req.CardNumber].Balance != 6000 {
		t.Errorf("Expected balance 6000")
	}
}

func TestInvalidPIN(t *testing.T) {
	setupTest()

	req := TransactionRequest{
		CardNumber: "4111111111111111",
		PIN:        "9999",
		Type:       "WITHDRAW",
		Amount:     500,
	}

	response := performTransaction(req)

	if response.Code != http.StatusUnauthorized {
		t.Errorf("Expected 401, got %d", response.Code)
	}
}

func TestBlockedCard(t *testing.T) {
	setupTest()

	req := TransactionRequest{
		CardNumber: "4222222222222222",
		PIN:        "5678",
		Type:       "WITHDRAW",
		Amount:     500,
	}

	response := performTransaction(req)

	if response.Code != http.StatusForbidden {
		t.Errorf("Expected 403, got %d", response.Code)
	}
}

func TestInsufficientBalance(t *testing.T) {
	setupTest()

	req := TransactionRequest{
		CardNumber: "4111111111111111",
		PIN:        "1234",
		Type:       "WITHDRAW",
		Amount:     100000,
	}

	response := performTransaction(req)

	if response.Code != http.StatusBadRequest {
		t.Errorf("Expected 400, got %d", response.Code)
	}

	if cards[req.CardNumber].Balance != 5000 {
		t.Errorf("Balance should remain unchanged")
	}
}

func TestInvalidAmount(t *testing.T) {
	setupTest()

	req := TransactionRequest{
		CardNumber: "4111111111111111",
		PIN:        "1234",
		Type:       "TOPUP",
		Amount:     0,
	}

	response := performTransaction(req)

	if response.Code != http.StatusBadRequest {
		t.Errorf("Expected 400, got %d", response.Code)
	}
}
