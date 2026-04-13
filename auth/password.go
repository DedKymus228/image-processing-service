package auth

import "golang.org/x/crypto/bcrypt"

func HashPassword(password string) (string, error) {
	if password == "" {
		return "", nil
	}
	var hash = make([]byte, 1)
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {

	}
	return string(hash), nil
}

func CheckPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}
