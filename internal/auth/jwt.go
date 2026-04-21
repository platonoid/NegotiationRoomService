package auth

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

var (
	DummyAdminID = uuid.MustParse("00000000-0000-0000-0000-000000000001")
	DummyUserID  = uuid.MustParse("00000000-0000-0000-0000-000000000002")
)

const (
	RoleAdmin = "admin"
	RoleUser  = "user"
)

type Claims struct {
	UserID string `json:"user_id"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

func DummyUserIDByRole(role string) (uuid.UUID, error) {
	switch role {
	case RoleAdmin:
		return DummyAdminID, nil
	case RoleUser:
		return DummyUserID, nil
	default:
		return uuid.Nil, fmt.Errorf("unsupported role: %s", role)
	}
}

func CreateDummyToken(role string) (string, uuid.UUID, error) {
	userID, err := DummyUserIDByRole(role)
	if err != nil {
		return "", uuid.Nil, err
	}

	now := time.Now().UTC()
	claims := Claims{
		UserID: userID.String(),
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(24 * time.Hour)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(jwtSecret()))
	if err != nil {
		return "", uuid.Nil, err
	}

	return signed, userID, nil
}

func Parse(token string) (Claims, error) {
	parsedToken, err := jwt.ParseWithClaims(token, &Claims{}, func(parsedToken *jwt.Token) (any, error) {
		if parsedToken.Method != jwt.SigningMethodHS256 {
			return nil, fmt.Errorf("unexpected signing method")
		}

		return []byte(jwtSecret()), nil
	})

	if err != nil {
		return Claims{}, err
	}

	claims, ok := parsedToken.Claims.(*Claims)
	if !ok || !parsedToken.Valid {
		return Claims{}, fmt.Errorf("invalid token")
	}

	return *claims, nil
}

func jwtSecret() string {
	secret := strings.TrimSpace(os.Getenv("JWT_SECRET"))
	if secret == "" {
		return "secret"
	}

	return secret
}
