PAYTABS TRANSACTION PROCESSING ENGINE

1. Project Overview

The PayTabs Transaction Processing Engine is a backend application developed using Go (Golang). It simulates basic card-based financial transactions such as withdrawals and top-ups.

The application provides REST APIs to process transactions, retrieve card balances and maintain transaction history.

2. Objectives

* Develop a transaction processing system using Go.
* Implement card authentication using PIN hashing.
* Support withdrawal and top-up operations.
* Validate transaction amounts.
* Prevent transactions on blocked cards.
* Generate unique transaction IDs.
* Maintain transaction records with timestamps.

3. Technologies Used

* Programming Language: Go
* HTTP Server: Go net/http
* Data Format: JSON
* Security: SHA-256 PIN hashing
* Testing: Go testing package
* API Testing: cURL
* Version Control: Git and GitHub

4. System Architecture

Customer
|
v
REST API
|
v
Transaction Processing Engine
|
v
Card Authentication
|
v
Transaction Validation
|
v
Balance Update
|
v
Transaction History

5. API Endpoints

POST /api/transaction

Processes withdrawal and top-up transactions.

GET /api/card/balance/{cardNumber}

Retrieves card balance and card information.

GET /api/card/transactions/{cardNumber}

Retrieves transaction history.

6. Security Features

* PINs are stored as SHA-256 hashes.
* Invalid PIN attempts are rejected.
* Blocked cards cannot perform transactions.
* Transaction amounts must be positive.
* Insufficient balance transactions are declined.

Note: This is an educational prototype. Production payment systems require stronger authentication, secure PIN storage, access controls and persistent transaction storage.

7. Testing

The application was tested using cURL and Go unit tests.

Test cases include:

* Successful withdrawal.
* Successful top-up.
* Invalid PIN.
* Blocked card.
* Insufficient balance.
* Invalid transaction amount.

8. Limitations

* Transaction information is stored in memory.
* Data resets when the application restarts.
* Production-grade authentication is not implemented.
* A persistent database is not integrated.

9. Conclusion

The project demonstrates the implementation of a basic transaction processing engine using Go. It provides REST APIs, transaction validation, card authentication and transaction tracking.
