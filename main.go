package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatalf("Error loading .env file: %v", err)
	}

	args := os.Args
	if len(args) < 2 {
		log.Fatalf("Insufficient arguments")
	}
	switch args[1] {
	case "help", "--help", "-h":
		printUsage()

	case "rate":
		exchangeRate(args[2])
	case "stock":
		stockPrice(args[2])
	case "crypto":
		cryptoPrice(args[2])
	case "convert":
		if len(args) < 5 {
			log.Fatalf("Insufficient arguments for conversion")
		}
		convertCurrency(args[2], args[3], args[4])
	default:
		log.Fatalf("Unknown command: %s", args[1])
	}
}

func printUsage() {
	fmt.Println(`
Usage:
fx <command> [arguments]

Commands:
rate <FROM_TO>             Get exchange rate (e.g. rate USD_NGN)
stock <TICKER>             Get stock price (e.g. stock TSLA)
crypto <SYMBOL>            Get crypto price (e.g. crypto BTCUSDT)
convert <FROM> <TO> <AMOUNT>  Convert currency (e.g. convert USD NGN 100)

Options:
help, --help, -h           Show this help message

Examples:
fx rate USD_NGN
fx stock TSLA
fx crypto BTCUSDT
fx convert USD NGN 100
`)
}

func exchangeRate(pair string) {
	baseURL, err := getRequiredEnv("BASE_URL")
	if err != nil {
		log.Fatalf("Failed to get BASE_URL: %v", err)
	}
	currencies, err := loadFile[Currency]("currency.json")
	if err != nil {
		log.Fatalf("Failed to read currency file: %v", err)
	}
	currenciesSlice := getKeys(currencies, func(c Currency) string { return c.Symbol })

	pairs := strings.Split(pair, "_")
	if len(pairs) != 2 {
		log.Fatalf("Invalid currency pair: %s", pair)
	}
	for _, currency := range pairs {
		if !contains(currenciesSlice, currency) {
			log.Fatalf("Invalid currency: %s", currency)
		}
	}
	params := url.Values{}
	params.Set("pair", pair)
	endpoint := baseURL + "/exchangerate?" + params.Encode()

	body, err := makeRequest(endpoint)
	if err != nil {
		log.Fatalf("Failed to get exchange rate: %v", err)
	}

	var result map[string]any
	err = json.Unmarshal(body, &result)
	if err != nil {
		log.Fatalf("Failed to decode exchange rate response: %v", err)
	}

	fields := []Field{
		{Key: "currency_pair", Label: "Currency Pair"},
		{Key: "exchange_rate", Label: "Exchange Rate"},
		{Key: "timestamp", Label: "Timestamp"},
	}

	fmt.Println(formatResponse(result, fields))
}

func stockPrice(ticker string) {
	baseURL, err := getRequiredEnv("BASE_URL")
	if err != nil {
		log.Fatalf("Failed to get BASE_URL: %v", err)
	}
	tickers, err := loadFile[Stock]("stocks.json")
	if err != nil {
		log.Fatalf("Failed to read ticker file: %v", err)
	}

	tickersSlice := getKeys(tickers, func(s Stock) string { return s.Ticker })
	if !contains(tickersSlice, ticker) {
		log.Fatalf("Invalid ticker: %s", ticker)
	}

	params := url.Values{}
	params.Set("ticker", ticker)
	endpoint := baseURL + "/stockprice?" + params.Encode()

	body, err := makeRequest(endpoint)
	if err != nil {
		log.Fatalf("Failed to get stock price: %v", err)
	}

	var result map[string]any
	err = json.Unmarshal(body, &result)
	if err != nil {
		log.Fatalf("Failed to decode stock price response: %v", err)
	}

	fields := []Field{
		{Key: "ticker", Label: "Ticker"},
		{Key: "name", Label: "Name"},
		{Key: "price", Label: "Price"},
		{Key: "exchange", Label: "Exchange"},
		{Key: "volume", Label: "Volume"},
		{Key: "previous_close", Label: "Previous Close"},
		{Key: "change", Label: "Change"},
		{Key: "updated", Label: "Updated"},
	}

	fmt.Println(formatResponse(result, fields))
}

func cryptoPrice(symbol string) {
	baseURL, err := getRequiredEnv("BASE_URL")
	if err != nil {
		log.Fatalf("Failed to get BASE_URL: %v", err)
	}
	cryptos, err := loadFile[Crypto]("crypto.json")
	if err != nil {
		log.Fatalf("Failed to read crypto file: %v", err)
	}

	cryptoSlice := getKeys(cryptos, func(c Crypto) string { return c.Symbol })
	if !contains(cryptoSlice, symbol) {
		log.Fatalf("Invalid crypto symbol: %s", symbol)
	}

	params := url.Values{}
	params.Set("symbol", symbol)
	endpoint := baseURL + "/cryptoprice?" + params.Encode()

	res, err := makeRequest(endpoint)
	if err != nil {
		log.Fatalf("Failed to get crypto price: %v", err)
	}

	var result map[string]any
	err = json.Unmarshal(res, &result)
	if err != nil {
		log.Fatalf("Failed to decode crypto price response: %v", err)
	}

	fields := []Field{
		{Key: "symbol", Label: "Symbol"},
		{Key: "price", Label: "Price"},
		{Key: "timestamp", Label: "Timestamp"},
	}

	fmt.Println(formatResponse(result, fields))
}

func convertCurrency(have string, want string, amount string) {
	baseURL, err := getRequiredEnv("BASE_URL")
	if err != nil {
		log.Fatalf("Failed to get BASE_URL: %v", err)
	}
	currencies, err := loadFile[Currency]("currency.json")
	if err != nil {
		log.Fatalf("Failed to read currency file: %v", err)
	}

	currenciesSlice := getKeys(currencies, func(c Currency) string { return c.Symbol })

	if !contains(currenciesSlice, have) {
		log.Fatalf("Invalid currency: %s", have)
	}

	if !contains(currenciesSlice, want) {
		log.Fatalf("Invalid currency: %s", want)
	}

	params := url.Values{}
	params.Set("have", have)
	params.Set("want", want)
	params.Set("amount", amount)

	endpoint := baseURL + "/convertcurrency?" + params.Encode()

	res, err := makeRequest(endpoint)
	if err != nil {
		log.Fatalf("Failed to convert currency: %v", err)
	}

	var result map[string]any
	err = json.Unmarshal(res, &result)
	if err != nil {
		log.Fatalf("Failed to decode currency conversion response: %v", err)
	}

	fields := []Field{
		{Key: "new_amount", Label: "New Amount"},
		{Key: "new_currency", Label: "New Currency"},
		{Key: "old_currency", Label: "Old Currency"},
		{Key: "old_amount", Label: "Old Amount"},
		{Key: "timestamp", Label: "Timestamp"},
	}

	fmt.Println(formatResponse(result, fields))
}

type Currency struct {
	Symbol string `json:"symbol"`
	Name   string `json:"name"`
}

type Stock struct {
	Ticker  string `json:"ticker"`
	Company string `json:"company"`
}
type Crypto struct {
	Symbol string `json:"symbol"`
	Name   string `json:"name"`
}

type Field struct {
	Key   string
	Label string
}

func makeRequest(url string) ([]byte, error) {
	apiKey, err := getRequiredEnv("API_KEY")
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("Failed to create request: %v", err)
	}

	req.Header.Set("Accept", "application/json")
	req.Header.Add("X-Api-Key", apiKey)

	client := &http.Client{
		Timeout: 15 * time.Second,
	}
	res, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("Failed to perform request: %v", err)
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, fmt.Errorf("Failed to read response body: %v", err)
	}

	if res.StatusCode >= 400 {
		return nil, fmt.Errorf("Request failed with status code: %d", res.StatusCode)
	}

	return body, nil
}

func getRequiredEnv(key string) (string, error) {
	value := os.Getenv(key)

	if value == "" {
		return "", fmt.Errorf("Missing required environment variable: %s", key)
	}

	return value, nil
}

func loadFile[T any](filename string) ([]T, error) {
	data, err := os.ReadFile(filename)

	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("failed to read %s: %w", filename, err)
		}

		return nil, err
	}

	if len(data) == 0 {
		return []T{}, nil
	}

	var items []T

	if err := json.Unmarshal(data, &items); err != nil {
		return nil, err
	}

	return items, nil
}

func getKeys[T any](data []T, selector func(T) string) []string {
	var keys []string
	for _, item := range data {
		keys = append(keys, selector(item))
	}

	return keys
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

func formatTimestamp(timestamp float64) string {
	timestampInt := int64(timestamp)

	return time.Unix(timestampInt, 0).Format("02 Jan 2006 15:04:05")
}

func formatResponse(data map[string]any, fields []Field) string {
	var output strings.Builder

	for _, field := range fields {
		if field.Label == "Timestamp" || field.Label == "Updated" {
			fmt.Fprintf(&output, "%s: %v\n", field.Label, formatTimestamp(data[field.Key].(float64)))
			continue
		}
		fmt.Fprintf(&output, "%s: %v\n", field.Label, data[field.Key])
	}

	return strings.TrimSpace(output.String())
}
