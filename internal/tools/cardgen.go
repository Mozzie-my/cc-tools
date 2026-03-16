package tools

import (
	"fmt"
	"math/rand"
	"strings"
)

type GeneratedCard struct {
	Number string `json:"number"`
	Expiry string `json:"expiry"`
	CVV    string `json:"cvv"`
}

// GenerateCards generates card numbers from a BIN prefix using the Luhn algorithm.
func GenerateCards(bin string, count int, expiry string, cvv string) ([]GeneratedCard, error) {
	bin = strings.TrimSpace(bin)
	if len(bin) < 6 || len(bin) > 8 {
		return nil, fmt.Errorf("BIN must be 6-8 digits")
	}
	for _, c := range bin {
		if c < '0' || c > '9' {
			return nil, fmt.Errorf("BIN must contain only digits")
		}
	}
	if count <= 0 {
		count = 1
	}
	if count > 1000 {
		count = 1000
	}

	cardLen := 16
	if strings.HasPrefix(bin, "3") {
		cardLen = 15 // Amex
	}

	cards := make([]GeneratedCard, 0, count)
	seen := make(map[string]bool)

	for len(cards) < count {
		num := generateCardNumber(bin, cardLen)
		if seen[num] {
			continue
		}
		seen[num] = true

		card := GeneratedCard{Number: num}
		if expiry != "" {
			card.Expiry = expiry
		} else {
			card.Expiry = randomExpiry()
		}
		if cvv != "" {
			card.CVV = cvv
		} else {
			if cardLen == 15 {
				card.CVV = fmt.Sprintf("%04d", rand.Intn(10000))
			} else {
				card.CVV = fmt.Sprintf("%03d", rand.Intn(1000))
			}
		}
		cards = append(cards, card)
	}

	return cards, nil
}

func generateCardNumber(bin string, length int) string {
	// Fill random digits between BIN and check digit
	digits := make([]int, length)
	for i, c := range bin {
		digits[i] = int(c - '0')
	}
	for i := len(bin); i < length-1; i++ {
		digits[i] = rand.Intn(10)
	}

	// Luhn check digit
	digits[length-1] = luhnCheckDigit(digits[:length-1])

	var sb strings.Builder
	for _, d := range digits {
		sb.WriteByte(byte('0' + d))
	}
	return sb.String()
}

func luhnCheckDigit(digits []int) int {
	sum := 0
	// Process from right to left, doubling every second digit
	for i := len(digits) - 1; i >= 0; i-- {
		d := digits[i]
		if (len(digits)-i)%2 == 1 {
			d *= 2
			if d > 9 {
				d -= 9
			}
		}
		sum += d
	}
	return (10 - (sum % 10)) % 10
}

func randomExpiry() string {
	month := rand.Intn(12) + 1
	year := rand.Intn(5) + 25 // 2025-2029
	return fmt.Sprintf("%02d/%02d", month, year)
}

// FormatCardPipe returns card in pipe format: number|expiry|cvv
func FormatCardPipe(c GeneratedCard) string {
	return c.Number + "|" + c.Expiry + "|" + c.CVV
}
