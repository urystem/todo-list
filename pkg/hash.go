package pkg

import "golang.org/x/crypto/bcrypt"

// HashPassword хэширует пароль с использованием bcrypt.
// Возвращает строку, содержащую соль и хэш.
func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

// CheckPassword сравнивает обычный пароль с bcrypt-хэшем.
// Возвращает nil, если пароль верный.
func CheckPassword(hash string, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
}
