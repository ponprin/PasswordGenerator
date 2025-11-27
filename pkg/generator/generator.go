package generator

import (
	"crypto/rand"
	"errors"
	"math/big"
	"strings"
)

const (
	lowercaseLetters = "abcdefghijklmnopqrstuvwxyz"
	uppercaseLetters = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	numbers          = "0123456789"
	symbols          = "!@#$%^&*()_+-=[]{}|;:,.<>?"
	similarChars     = "il1Lo0O"
)

type Generator struct {
	options PasswordOptions
}

func NewGenerator(options PasswordOptions) *Generator {
	return &Generator{options: options}
}

func (g *Generator) Generate() (string, error) {
	var characterPool string

	characterPool = lowercaseLetters

	if g.options.UseUppercase {
		characterPool += uppercaseLetters
	}
	if g.options.UseNumbers {
		characterPool += numbers
	}
	if g.options.UseSymbols {
		characterPool += symbols
	}

	if g.options.ExcludeSimilar {
		characterPool = g.removeSimilarChars(characterPool)
	}

	if len(characterPool) == 0 {
		return "", ErrEmptyCharacterPool
	}

	return g.generatePassword(characterPool, g.options.Length)
}

func (g *Generator) GenerateMultiple(count int) ([]string, error) {
	passwords := make([]string, count)

	for i := 0; i < count; i++ {
		password, err := g.Generate()
		if err != nil {
			return nil, err
		}
		passwords[i] = password
	}

	return passwords, nil
}

func (g *Generator) generatePassword(characterPool string, length int) (string, error) {
	var password strings.Builder
	poolLength := big.NewInt(int64(len(characterPool)))

	for i := 0; i < length; i++ {
		randomIndex, err := rand.Int(rand.Reader, poolLength)
		if err != nil {
			return "", err
		}

		password.WriteByte(characterPool[randomIndex.Int64()])
	}

	return password.String(), nil
}

// del similar chars
func (g *Generator) removeSimilarChars(pool string) string {
	var result strings.Builder

	for _, char := range pool {
		if !strings.ContainsRune(similarChars, char) {
			result.WriteRune(char)
		}
	}

	return result.String()
}

// err
var (
	ErrEmptyCharacterPool = errors.New("character pool is empty")
)

func GeneratePassword(length int) string {
	charsType := []string{lowercaseLetters, uppercaseLetters, numbers, symbols, similarChars}
	allChars := strings.Join(charsType, "")
	// bytes := make([]byte, length)
	// _, err := rand.Read(bytes)
	// if err != nil {
	// 	log.Fatal(err)
	// }
	//garanty
	password := make([]byte, length)
	for i := 0; i < len(charsType); i++ {
		char := charsType[i]
		n, _ := rand.Int(rand.Reader, big.NewInt(int64(len(char))))
		password[length-i-1] = char[n.Int64()]
	}

	for i := 0; i < len(password)-len(charsType); i++ {
		n, _ := rand.Int(rand.Reader, big.NewInt(int64(len(allChars))))
		password[length-i-1-len(charsType)] = allChars[n.Int64()]
	}
	return string(password)
}
func randomInRange(min int, max int) {

}
