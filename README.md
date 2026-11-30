# Health Checker CLI

A simple, fast, and concurrent Command-Line Interface (CLI) tool written in Go to monitor the health and latency of websites.

## About The Project

This project was built to practice core Go concepts such as making HTTP requests, measuring execution time, formatting terminal output, and handling errors gracefully. It acts as a lightweight alternative to tools like `curl` or `ping`, specifically designed to check if a website is up and how fast it responds.

### Features
- **Fast HTTP Checks:** Uses `HEAD` requests to check status without downloading the full page body.
- **Latency Measurement:** Accurately measures the response time in milliseconds.
- **Clean Output:** Formats results in a readable table using `text/tabwriter`.
- **Timestamps:** Logs the exact time of the check.

## Getting Started

### Prerequisites
You need [Go](https://go.dev/doc/install) installed on your machine (version 1.20 or higher is recommended).

### Installation & Usage

1. Clone the repository:
   ```bash
   git clone https://github.com/your-username/health-checker.git
   cd health-checker
   ```
2. Run the tool directly, passing the URL you want to check as an argument:
   ```bash
   go run main.go https://google.com
   ```
### Example Output

``` text
STATUS   LATENCY   URL                    TIME
200 OK   555ms     https://google.com     21:56:32
```

### Built With

- Go - The programming language used.
- net/http - For making HTTP requests.
- text/tabwriter - For aligning the terminal output.
- time - For latency measurement and timestamps.


### License
Distributed under the MIT License.