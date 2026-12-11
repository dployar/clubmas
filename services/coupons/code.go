package coupons

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

const codeAlphabet = "ABCDEFGHJKMNPQRSTUVWXYZ23456789"

// GenerateCode crea un código alfanumérico de 120 bits en cuatro grupos.
func GenerateCode() (string, error) {
	letters := make([]byte, 16)
	for i := range letters {
		char, err := randomLetter()
		if err != nil {
			return "", err
		}
		letters[i] = char
	}

	groups := []string{
		string(letters[0:4]),
		string(letters[4:8]),
		string(letters[8:12]),
		string(letters[12:16]),
	}

	return strings.Join(groups, "-"), nil
}

// Normalize deja el código en mayúsculas y sin separadores.
func Normalize(code string) string {
	normalized := strings.ToUpper(strings.TrimSpace(code))
	normalized = strings.TrimPrefix(normalized, "CLUBMAS-1:")
	replacer := strings.NewReplacer("-", "", " ", "")
	return replacer.Replace(normalized)
}

// Hash devuelve el SHA-256 hexadecimal del código normalizado.
func Hash(code string) string {
	sum := sha256.Sum256([]byte(Normalize(code)))
	return hex.EncodeToString(sum[:])
}

// QRContent arma el contenido público del QR, sin datos personales.
func QRContent(code string) string {
	return "CLUBMAS-1:" + Normalize(code)
}

func randomLetter() (byte, error) {
	limit := 256 - (256 % len(codeAlphabet))
	buffer := []byte{0}
	for {
		if _, err := rand.Read(buffer); err != nil {
			return 0, err
		}
		if int(buffer[0]) < limit {
			return codeAlphabet[int(buffer[0])%len(codeAlphabet)], nil
		}
	}
}
