# Practice Week 4 — HTTP and a Go Web Server

**Student:** Akejan Ahmetov\
**Group:** SE-2504

## Project Description

This project implements a book catalog HTTP server using Go and the net/http package.

The server uses port 8081 because port 8080 is occupied by Apache.

## Features

- HTTP routing
- JSON requests and responses
- CRUD operations
- Book filtering
- Input validation
- Error handling
- Worker pool
- Context cancellation and timeout
- RWMutex synchronization
- Request logging

## Endpoints

| Method | Endpoint         | Description           |
| ------ | ---------------- | --------------------- |
| GET    | /health          | Check server          |
| GET    | /books           | List all books        |
| GET    | /books/{id}      | Find a book           |
| POST   | /books           | Add a book            |
| PUT    | /books/{id}      | Update a book         |
| DELETE | /books/{id}      | Delete a book         |
| GET    | /books/count     | Count books           |
| GET    | /books?year=2022 | Filter books          |
| GET    | /books/summary   | Concurrent book count |

## Basic B1 — HTTP Request

Command: `curl.exe -v http://localhost:8081/books/2`

Request line:

```
GET /books/2 HTTP/1.1
```

Request headers:

```
Host: localhost:8081
User-Agent: curl/7.83.1
```

Response status:

```
HTTP/1.1 200 OK
```

Response headers:

```
Content-Type: application/json
Date: Mon, 28 Dec 2026 23:10:59 GMT
```

Response body:

```
{"id":2,"title":"Let's Go","author":"Alex Edwards","year":2022}
```

## Basic B2 — Status Codes

| Request      | Expected status | Observed result     |
| ------------ | --------------- | ------------------- |
| GET /health  | 200             | 200 OK              |
| POST /health | 405             | Method Not Allowed  |
| GET /books/0 | 400             | ID validation error |
| GET /books/2 | 200             | 200 OK              |
| GET /nothing | 404             | 404 Not Found       |

## Basic B3 — Count Endpoint

Command: `curl.exe -i http://localhost:8081/books/count`

Result:

```
HTTP/1.1 200 OK
Content-Type: application/json
Content-Length: 12
```

The endpoint returns the number of books in the catalog. A fixed route is more specific than a route with an ID parameter.

## Basic B4 — Filtering

Command: `curl.exe -i "http://localhost:8081/books?year=2022"`

Result:

```
HTTP/1.1 200 OK
[{"id":2,"title":"Let's Go","author":"Alex Edwards","year":2022}]
```

Invalid year test:

```
HTTP/1.1 400 Bad Request
{"error":"invalid year"}
```

## Intermediate I1 — Status Code Bug

The status code must be written before the response body. Otherwise, Go automatically sends status 200.

The writeJSON function sets the content type, writes the status code and encodes the JSON response.

## Intermediate I2 — DELETE

Command: `curl.exe -i -X DELETE http://localhost:8081/books/3`

Result:

```
HTTP/1.1 204 No Content
```

The book was successfully deleted.

## Intermediate I3 — POST Validation

Successful POST result:

```
HTTP/1.1 201 Created
{"id":3,"title":"Concurrency in Go","author":"Katherine Cox-Buday","year":2017}
```

Invalid year test:

```
HTTP/1.1 400 Bad Request
{"error":"year must be between 1450 and 2100"}
```

The server validates the book ID, title and publication year.

## Intermediate I4 — Context Timeout

The summary handler uses context.WithTimeout with a limit of 50 milliseconds.

If processing exceeds the deadline, the server returns HTTP 504 Gateway Timeout.

Context cancellation allows workers to stop unnecessary processing. The timeout mechanism is implemented, but the slow-worker scenario has not been tested separately.

## Advanced A1 — Logging

Middleware logs the HTTP request method, path and processing duration.

Logging helps monitor server activity and identify performance problems.

## Advanced A2 — Concurrency and Race Detector

Race Detector command:

```
go run -race .
```

The concurrency test was performed using 50 HTTP requests submitted through PowerShell background jobs.

Test command:

```
$jobs = 1..50 | ForEach-Object {
    Start-Job -ScriptBlock {
        curl.exe -s -w "`nHTTP %{http_code}`n" http://localhost:8081/books/summary
    }
}

$jobs | Wait-Job | Receive-Job
$jobs | Remove-Job
```

Response:

```
{"after":2000,"count":325,"total":1000}
HTTP 200
```

Test results:

| Parameter                  | Result                             |
| -------------------------- | ---------------------------------- |
| Requests submitted         | 50                                 |
| Observed HTTP status       | 200 OK                             |
| Total books per request    | 1000                               |
| Books published after 2000 | 325                                |
| Response consistency       | Successful                         |
| Observed HTTP errors       | None                               |
| Race Detector warnings     | Not confirmed from server terminal |

All observed HTTP responses returned identical results. The worker pool successfully processed the requests.

The Race Detector checks for unsynchronized access to shared data. Its warnings appear in the server terminal rather than the client terminal.

## Advanced A3 — RWMutex

RWMutex protects shared catalog data during concurrent operations.

RLock and RUnlock are used for reading operations.

Lock and Unlock are used for adding, updating and deleting books.

This prevents unsynchronized access to the shared catalog.

## Advanced A4 — PUT

Command: `curl.exe -i -X PUT http://localhost:8081/books/3`

Result:

```
HTTP/1.1 200 OK
{"id":3,"title":"Updated Go Book","author":"Katherine Cox-Buday","year":2025}
```

The title and publication year were successfully updated.

## Self-study

### Successful Request

Command: `curl.exe -i "http://localhost:8081/books/summary?after=1990"`

Result:

```
HTTP/1.1 200 OK
Content-Type: application/json
Date: Mon, 28 Dec 2026 23:14:57 GMT
Content-Length: 40

{"after":1990,"count":455,"total":1000}
```

### Unknown Route

Command: `curl.exe -i http://localhost:8081/authors`

Result:

```
HTTP/1.1 404 Not Found
Content-Type: text/plain; charset=utf-8
X-Content-Type-Options: nosniff
Date: Mon, 28 Dec 2026 23:15:06 GMT
Content-Length: 19

404 page not found
```

### Worker Pool Explanation

The router receives an HTTP request and sends it to the summary handler. The handler reads the year parameter and starts the worker pool.

Four workers process 1000 generated books using goroutines and channels. The results are collected and returned in JSON format.

If the client disconnects or the timeout expires, context cancellation allows the workers to stop processing.

## Project Structure

```
week04/
    batch/
        batch.go
    catalog/
        catalog.go
    main.go
    go.mod
    README.md
```

## How to Run

Start the server:

```
go run .
```

Start the server with Race Detector:

```
go run -race .
```

Server address:

```
http://localhost:8081
```

## Conclusion

This practice demonstrates HTTP routing, JSON, CRUD operations, input validation, error handling and concurrent programming in Go.

The tested CRUD operations, filtering and worker pool returned the expected results. The 50-request concurrency test demonstrated consistent HTTP responses without observed HTTP errors.