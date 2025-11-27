package generator

type PasswordOptions struct {
	Length         int
	UseUppercase   bool
	UseNumbers     bool
	UseSymbols     bool
	ExcludeSimilar bool
}

func NewPasswordOptions() PasswordOptions {
	return PasswordOptions{
		Length:         12,
		UseUppercase:   true,
		UseNumbers:     true,
		UseSymbols:     true,
		ExcludeSimilar: false,
	}
}
