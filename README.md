# FX CLI

A command-line application built with Go for checking currency exchange rates, stock prices, cryptocurrency prices, and converting currencies.

FX CLI communicates with an API to retrieve financial data and displays the results directly in your terminal.

## Features

- **Exchange Rates:** Get the exchange rate between two currencies.
- **Stock Prices:** Retrieve stock prices and related market information.
- **Cryptocurrency Prices:** Check the current price of supported cryptocurrencies.
- **Currency Conversion:** Convert an amount from one currency to another.
- **Input Validation:** Validate currency codes, stock tickers, and cryptocurrency symbols against local JSON datasets.

## Built With

- [Go](https://go.dev/)
- [godotenv](https://github.com/joho/godotenv)
- Go standard library (`net/http`, `encoding/json`, `os`, `time`, etc.)

## Requirements

- Go 1.22 or later
- Access to the API used by this application
- A valid API key

## Installation

Clone the repository:

```bash
git clone <repository-url>
```

Navigate into the project directory:

```bash
cd fx
```

Install dependencies:

```bash
go mod tidy
```

## Configuration

Create a `.env` file from `.env.example` in the root directory:

```env
BASE_URL=https://your-api-url.com
API_KEY=your-api-key
```

| Variable | Description |
|---|---|
| `BASE_URL` | Base URL of the financial data API |
| `API_KEY` | API key used to authenticate requests |

**Important:** Never commit your `.env` file or expose your API key publicly.

Add `.env` to your `.gitignore`:

```gitignore
.env
```

## Data Files

The application uses three JSON files in the project root to validate supported currencies, stocks, and cryptocurrencies.

### currency.json

```json
[
    {
        "symbol": "USD",
        "name": "United States Dollar"
    },
    {
        "symbol": "EUR",
        "name": "Euro"
    },
    {
        "symbol": "GBP",
        "name": "British Pound"
    }
]
```

### stocks.json

```json
[
    {
        "ticker": "TSLA",
        "company": "Tesla, Inc."
    },
    {
        "ticker": "AAPL",
        "company": "Apple Inc."
    }
]
```

### crypto.json

```json
[
    {
        "symbol": "BTCUSDT",
        "name": "Bitcoin"
    },
    {
        "symbol": "ETHUSDT",
        "name": "Ethereum"
    }
]
```

These are sample entries. You can add more supported currencies, stocks, and cryptocurrencies to the respective files.

## Usage

Run the application:

```bash
go run .
```

### 1. Get Exchange Rate

Retrieve the exchange rate between two currencies.

```bash
go run . rate USD_NGN
```

Example output:

```text
Currency Pair: USD_NGN
Exchange Rate: 1450.25
Timestamp: 14 Dec 2026 10:30:00
```

### 2. Get Stock Price

Retrieve information about a stock using its ticker symbol.

```bash
go run . stock TSLA
```

Example output:

```text
Ticker: TSLA
Name: Tesla, Inc.
Price: 349.17
Exchange: NASDAQ
Volume: 12345678
Previous Close: 345.50
Change: 3.67
Updated: 14 Dec 2026 10:30:00
```

### 3. Get Cryptocurrency Price

Retrieve the price of a cryptocurrency using its symbol.

```bash
go run . crypto BTCUSDT
```

Example output:

```text
Symbol: BTCUSDT
Price: 104500.50
Timestamp: 14 Dec 2026 10:30:00
```

### 4. Convert Currency

Convert an amount from one currency to another.

```bash
go run . convert USD NGN 100
```

Example output:

```text
New Amount: 145025
New Currency: NGN
Old Currency: USD
Old Amount: 100
Timestamp: 14 Dec 2026 10:30:00
```

### 5. Display Help

Display available commands and usage instructions.

```bash
go run . help
```

You can also use:

```bash
go run . --help
```

or:

```bash
go run . -h
```

## Building the Executable

Build the application:

```bash
go build -o fx
```

On Windows:

```bash
go build -o fx.exe
```

You can then run the executable directly:

```bash
./fx rate USD_NGN
```

On Windows:

```powershell
.\fx.exe rate USD_NGN
```

Make sure the `.env` file and the three JSON data files are available in the working directory when running the executable.

## Project Structure

```text
fx/
│
├── main.go
├── go.mod
├── go.sum
├── .env
├── .gitignore
│
├── currency.json
├── stocks.json
└── crypto.json
```

## Learning Goals

This project was built as part of my journey learning Go, with the aim of applying concepts from the language to a practical command-line application.

Some of the Go concepts explored include:

- Command-line arguments with `os.Args`
- Environment variables and `.env` configuration
- HTTP requests and API authentication
- JSON decoding and encoding
- Structs and JSON struct tags
- Generics
- File handling
- Error handling
- URL query parameters
- Time formatting
- String manipulation

## License

This project is open-source and available under the MIT License.