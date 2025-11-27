package main

import (
	"flag"
	"fmt"
	"os"

	"passGenerator/pkg/generator"
)

func main() {
	var (
		length         = flag.Int("length", 12, "Длина пароля")
		count          = flag.Int("count", 1, "Количество паролей")
		useUppercase   = flag.Bool("uppercase", true, "Использовать заглавные буквы")
		useNumbers     = flag.Bool("numbers", true, "Использовать цифры")
		useSymbols     = flag.Bool("symbols", true, "Использовать специальные символы")
		excludeSimilar = flag.Bool("exclude-similar", false, "Исключить похожие символы (i,l,1,L,o,0,O)")
		version        = flag.Bool("version", false, "Показать версию")
	)
	flag.Parse()
	// Валидация параметров
	if *version {
		fmt.Println("Password Generator v1.0.0")
		return
	}
	if *length < 4 {
		fmt.Println("Ошибка: Длина пароля должна быть не менее 4 символов")
		os.Exit(1)
	}

	if *count < 1 {
		fmt.Println("Ошибка: Количество паролей должно быть положительным числом")
		os.Exit(1)
	}

	// Создаем настройки
	options := generator.PasswordOptions{
		Length:         *length,
		UseUppercase:   *useUppercase,
		UseNumbers:     *useNumbers,
		UseSymbols:     *useSymbols,
		ExcludeSimilar: *excludeSimilar,
	}

	// Создаем генератор
	gen := generator.NewGenerator(options)

	// Генерируем пароли
	passwords, err := gen.GenerateMultiple(*count)
	if err != nil {
		fmt.Printf("Ошибка генерации: %v\n", err)
		os.Exit(1)
	}

	// Выводим результат
	for i, password := range passwords {
		if *count > 1 {
			fmt.Printf("%d: %s", i+1, password)
		} else {
			fmt.Printf("%s", password)
		}

		fmt.Println()
	}
}
