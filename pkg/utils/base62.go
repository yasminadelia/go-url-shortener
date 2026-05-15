package utils

import (
	"errors"
	"strings"
)

const charset = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

// Encode convert ID (uint64) ke string Base62
func Encode(number uint64) string {
	if number == 0 {
		return string(charset[0])
	}

	var sb strings.Builder
	length := uint64(len(charset))

	for number > 0 {
		remainder := number % length
		sb.WriteByte(charset[remainder])
		number = number / length
	}

	// Hasilnya perlu di-reverse karena kita ambil sisa bagi dari belakang
	return reverse(sb.String())
}

func reverse(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

// Decode convert string Base62 balik ke ID (uint64) - Opsional tapi berguna
func Decode(s string) (uint64, error) {
	var number uint64
	length := uint64(len(charset))

	for _, r := range s {
		index := strings.IndexRune(charset, r)
		if index == -1 {
			return 0, errors.New("invalid character in base62 string")
		}
		number = number*length + uint64(index)
	}
	return number, nil
}