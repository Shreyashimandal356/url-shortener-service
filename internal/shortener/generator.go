package shortener

import (
    crypto_rand "crypto/rand"
    "math/big"
    "regexp"
)

var alphabet = []rune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789")

func RandomCode(n int) (string, error) {
    res := make([]rune, n)
    for i := range res {
        x, err := crypto_rand.Int(crypto_rand.Reader, big.NewInt(int64(len(alphabet))))
        if err != nil {
            return "", err
        }
        res[i] = alphabet[x.Int64()]
    }
    return string(res), nil
}

var codeRegex = regexp.MustCompile(`^[a-zA-Z0-9_-]{4,64}$`)

func IsValidCustomCode(code string) bool {
    return codeRegex.MatchString(code)
}
