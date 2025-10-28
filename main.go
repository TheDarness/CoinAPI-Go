package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type RateResponse struct {
	AssetIDBase  *string  `json:"asset_id_base"`
	AssetIDQuote *string  `json:"asset_id_quote"`
	Rate         *float64 `json:"rate"`
}

func GetCryptoRate(apiKey, base, quote string) (*RateResponse, error) {
	url := fmt.Sprintf("https://rest.coinapi.io/v1/exchangerate/%s/%s", strings.ToUpper(base), strings.ToUpper(quote))

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("помилка створення запиту: %v", err)
	}

	req.Header.Add("X-CoinAPI-Key", apiKey)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("помилка мережі при запиті до API: %v", err)
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:
		var result RateResponse
		if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
			return nil, fmt.Errorf("помилка обробки json: %v", err)
		}
		return &result, nil

	case http.StatusUnauthorized, http.StatusForbidden:
		return nil, fmt.Errorf("помилка авторизації (Код: %d). Перевірте API-ключ: можливо, він недійсний", resp.StatusCode)

	case http.StatusNotFound, http.StatusBadRequest:
		return nil, fmt.Errorf("помилка в даних (Код: %d). Перевірте введений код крипто/валюти (%s/%s)", resp.StatusCode, base, quote)

	default:
		return nil, fmt.Errorf("непередбачена помилка API (Код: %d)", resp.StatusCode)
	}
}

func main() {
	godotenv.Load()

	apiKey := os.Getenv("COINAPI_KEY")

	if apiKey == "" {
		fmt.Println("Помилка: API-ключ (COINAPI_KEY) не знайдено")
		fmt.Println("Переконайтеся, що файл .env існує або змінна середовища встановлена")
		os.Exit(1)
	}

	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Введіть назву криптовалюти (наприклад BTC): ")
	base, _ := reader.ReadString('\n')
	base = strings.TrimSpace(base)

	fmt.Print("Введіть валюту для порівняння (наприклад USD): ")
	quote, _ := reader.ReadString('\n')
	quote = strings.TrimSpace(quote)

	fmt.Println("\nОтримую курс...")

	rate, err := GetCryptoRate(apiKey, base, quote)
	if err != nil {
		fmt.Println("не вдалося отримати курс:", err)
		return
	}

	fmt.Printf("Успіх: 1 %s = %.2f %s\n", *rate.AssetIDBase, *rate.Rate, *rate.AssetIDQuote)
}
