package slug

import gonanoid "github.com/matoous/go-nanoid/v2"

const (
	alphabet = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	length   = 10
)

func Generate() (string, error) {
	return gonanoid.Generate(alphabet, length)
}
