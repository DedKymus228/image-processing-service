package auth

import (
	"context"
	"fmt"
	"image-processing-service/db/dbgen"
	"os"

	"github.com/golang-jwt/jwt/v5"
)

func Register(ctx context.Context, q *dbgen.Queries, username string, password string) (dbgen.User, error) {
	if len(username) == 0 {
		return dbgen.User{}, fmt.Errorf("username cannot be empty")
	}

	heshedpaswword, err := HashPassword(password)
	if err != nil {
		return dbgen.User{}, fmt.Errorf("error hashing password")
	}
	//quer := dbgen.New(db)
	params := dbgen.CreateUserParams{
		Username:     username,
		PasswordHash: heshedpaswword,
	}

	user, err := q.CreateUser(ctx, params)
	if err != nil {
		return dbgen.User{}, fmt.Errorf("failed to create user in db: %w", err)
	}
	return user, nil
}

func Login(ctx context.Context, q *dbgen.Queries, username string, password string) (string, error) {
	user, err := q.GetUserByUsername(ctx, username)
	if err != nil {
		return "", err
	}
	valid := CheckPasswordHash(password, user.PasswordHash)
	if !valid {
		return "", fmt.Errorf("invalid password or username")
	}
	token, err := GenerateJWT(int(user.ID))
	if err != nil {
		return "", fmt.Errorf("failed to generate token: %w", err)
	}
	return token, nil
}

func GetUserID(tokenString string) (int32, error) {
	jwtSecret := os.Getenv("JWT_SECRET")

	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(jwtSecret), nil
	})
	if err != nil {
		return 0, err
	}
	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		idFloat, ok := claims["user_id"].(float64)
		if !ok {
			return 0, fmt.Errorf("id not found in claims")
		}
		return int32(idFloat), nil
	}
	return 0, fmt.Errorf("invalid token")
}
