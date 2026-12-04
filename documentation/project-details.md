Transaction Processing Engine

1. Project Overview

The Transaction Processing Engine is a backend application developed using Go (Golang) to simulate a simplified payment switch authorization system.

The application processes card-based financial transactions, validates card information, authenticates customers using PIN verification, maintains card balances and records transaction history.

The primary objective of this project is to demonstrate how a payment processing backend handles transaction requests while maintaining basic security and validation mechanisms.

The system supports two major transaction operations:

* Withdrawal: Deducts the requested amount from the available card balance.
* Top-up: Adds the requested amount to the existing card balance.

The application uses in-memory storage to maintain card information and transaction records during execution.

2. Objectives

The main objectives of this implementation are:

* Develop REST APIs for card transaction processing.
* Maintain card information using in-memory storage.
* Implement secure PIN verification using SHA-256 hashing.
* Validate card status before processing transactions.
* Support withdrawal and top-up operations.
* Prevent withdrawals when the available balance is insufficient.
* Maintain transaction history.
* Return appropriate responses for successful and declined transactions.
* Demonstrate API functionality through curl requests.

3. Technologies Used

Programming Language: Go (Golang)

Backend: Go standard library

API Architecture: REST API

Data Storage: In-memory storage using Go data structures

Security: SHA-256 hashing

Testing: Go testing package and curl

Development Environment: Visual Studio Code / Terminal

4. Application Features

Card Management

The application maintains card information in memory.

Each card contains:

* Card Number
* Cardholder Name
* Hashed PIN
* Available Balance
* Card Status

Card status is checked before processing a transaction. Blocked or invalid cards must not be allowed to perform transactions.

Transaction Processing

The application supports two transaction types.

Withdrawal

A withdrawal request deducts the requested amount from the card balance after validating the card, PIN and available funds.

If the requested amount exceeds the available balance, the transaction is declined.

Top-up

A top-up request increases the existing card balance after validating the card details and transaction amount.

PIN Authentication

Customer PINs are verified using SHA-256 hashing.

The application hashes the PIN received in the request and compares the resulting hash with the stored PIN hash.

Plaintext PIN values are not intended to be stored in the card records or included in transaction logs.

Transaction History

The application maintains transaction records containing transaction identifiers, card information, transaction type, amount, status and transaction timestamp.

This helps track the operations performed through the transaction engine.

5. API Documentation

The application exposes REST endpoints for transaction processing, balance enquiries and transaction history.

Transaction Processing

Endpoint: POST /api/transaction

This endpoint processes withdrawal and top-up requests.

Example request:

{
  "cardNumber": "4123456789012345",
  "pin": "1234",
  "type": "withdraw",
  "amount": 200
}

Example successful response:
{
  "status": "SUCCESS",
  "respCode": "00",
  "balance": 4800
}

The response balance depends on the initial card balance and the transaction amount.

Get Card Balance

Endpoint: GET /api/card/balance/{cardNumber}

This endpoint retrieves the current balance and available card information.

Example:
curl http://localhost:8081/api/card/balance/4123456789012345

Get Transaction History

Endpoint: GET /api/card/transactions/{cardNumber}

This endpoint retrieves the transaction history associated with a particular card.

Example:
curl http://localhost:8081/api/card/transactions/4123456789012345

Example Transaction Request Using curl

Withdrawal:
curl -X POST http://localhost:8081/api/transaction \
-H "Content-Type: application/json" \
-d '{"cardNumber":"4123456789012345","pin":"1234","type":"withdraw","amount":200}'

Top-up:
curl -X POST http://localhost:8081/api/transaction \
-H "Content-Type: application/json" \
-d '{"cardNumber":"4123456789012345","pin":"1234","type":"topup","amount":500}'

The examples assume the application is configured to listen on port 8081.

6. Validation and Error Handling

The application performs validation before processing a transaction.

The validation process includes:

* Checking whether the card exists.
* Verifying that the card is active.
* Authenticating the supplied PIN.
* Checking whether the transaction type is supported.
* Ensuring that the transaction amount is greater than zero.
* Checking available balance before withdrawals.

Transactions that fail validation are rejected with an appropriate error response.

Examples of validation scenarios include:

Invalid PIN

The transaction is rejected when the supplied PIN does not match the stored PIN hash.

Invalid Transaction Amount

Amounts equal to zero or below zero are rejected.

Insufficient Balance

Withdrawal requests exceeding the available balance are declined.

Invalid Card

Transactions involving cards that do not exist in the in-memory card storage are rejected.

7. Security Implementation

Security is an important component of payment processing.

The application implements SHA-256 hashing for PIN storage and verification.

The PIN received from a transaction request is hashed before comparison with the stored hash.

Additional security considerations include:

* Avoiding plaintext PIN storage.
* Preventing PIN information from appearing in transaction logs.
* Validating card information before processing.
* Rejecting invalid transaction requests.
* Maintaining transaction status information.

SHA-256 hashing demonstrates basic cryptographic PIN verification for this assessment. A production payment system would additionally require stronger password/PIN protection, secure key management, transport encryption and appropriate access controls.

8. Installation and Setup

Prerequisites

Install Go on your system.

Verify the installation:
go version

Clone the repository:
git clone https://github.com/juliannajesse/Transaction-Engine-PayTabs.git

Navigate to the project directory:
cd Transaction-Engine-PayTabs

Download and verify dependencies:
go mod tidy

9. Running the Application

Start the application using:
go run main.go

Once the application starts successfully, the terminal displays the server startup message.

The application listens on its configured port.

For the current development configuration, the API examples use:

http://localhost:8081

10. Testing and Validation

The application can be tested using curl or Postman.

The following scenarios are considered during validation:

* Successful withdrawal with valid card details.
* Successful top-up with valid card details.
* Rejection of an invalid PIN.
* Rejection of an invalid transaction amount.
* Rejection of an invalid card.
* Rejection of a withdrawal with insufficient balance.
* Verification of the updated card balance.
* Retrieval of transaction history.

The Go testing package can also be used to execute the available test cases.

Run tests using:
go test ./...

11. Project Structure

The repository contains the application source code, module configuration, test files, documentation and screenshots.

* main.go – Application entry point and server initialization.
* go.mod – Go module and dependency configuration.
* main_test.go – Automated test cases.
* documentation/ – Supporting project documentation.
* screenshots/ – API testing and execution evidence.

12. Data Storage

The application uses in-memory storage to maintain card details and transaction records.

This approach keeps the implementation simple and suitable for demonstrating the transaction processing workflow.

Since the storage is maintained in application memory, the data is temporary and is not preserved after the application stops or restarts.

13. Screenshots and Evidence

The screenshots directory contains supporting evidence of application execution and API validation.

The evidence is intended to demonstrate:

* Successful application startup.
* Card balance retrieval.
* Transaction API responses.
* PIN validation.
* Invalid amount validation.
* Other available transaction test cases.

14. Limitations

This application is developed as a proof of concept for an internship assessment.

The following limitations apply:

* Data is maintained in memory.
* Card and transaction records are not permanently stored.
* The application is intended for local testing and demonstration.
* It is not connected to an actual banking network or payment gateway.
* Production-level authentication and infrastructure security are outside the scope of this implementation.

15. Conclusion

The Transaction Processing Engine demonstrates the fundamental workflow of a simplified card payment authorization system.

It brings together REST API development, card validation, PIN hashing, balance management, transaction processing and transaction history management.

The implementation provides practical exposure to backend development using Go and demonstrates how basic payment processing operations can be organized into a working service.
