package service

import (
	"auth-service/internal/domain"
	"context"
	"crypto/ecdsa"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)


var jwtKey = []byte(`-----BEGIN EC PRIVATE KEY-----
MHcCAQEEICu+XxTFoccW+Ww6/d1IHNaNEhsz4gRGs3vYRYp4xV7hoAoGCCqGSM49
AwEHoUQDQgAEU4VeQ9bkQE4ZdUIYnAn4wiZVFoQRFZc+PbfLissA7cu5X239ZNFp
L9wY0fdry4NZBlLxX5LMIJVX1l4hyNdpFQ==
-----END EC PRIVATE KEY-----`)

type Claims struct{
	Username string `json:"username"`
	jwt.RegisteredClaims
}
type authService struct{
	repo domain.UserRepository
}

func NewAuthService(repo domain.UserRepository) domain.AuthService{
	return &authService{
		repo: repo,
	}
}
func(s *authService)Register(ctx context.Context,username, password string)error{
	hashedPassword,err:=bcrypt.GenerateFromPassword([]byte(password),bcrypt.DefaultCost)
	if err!=nil{
		return  err
	}
	user:= &domain.User{
		Username: username,
		Password: string(hashedPassword),
	}
	return s.repo.Create(ctx,user)
}
func (s *authService)Login(ctx context.Context,username, password string)(string,error){
	user,err:= s.repo.GetUserByName(ctx,username)
	if err != nil {
		return "", errors.New("invalid credentials")
	}
	err= bcrypt.CompareHashAndPassword([]byte(user.Password),[]byte(password))
	if err!=nil{
		return "", errors.New("invalid credentials")
	}
	expirationTime:=time.Now().Add(60 *time.Minute)
	claims:= &Claims{
		Username: username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
		},
	}
	
	token:=jwt.NewWithClaims(jwt.SigningMethodES256,claims)
	ecdsaPrivateKey,err:=jwt.ParseECPrivateKeyFromPEM(jwtKey)
	if err != nil {
    return "", errors.New("failed to parse ECDSA private key")
}
	return  token.SignedString(ecdsaPrivateKey)
}

func(s *authService)ValidateToken(ctx context.Context,tokenStr string)(string,error){
	claims:= &Claims{}
	// Parse the private key into an object
	privateKey, err := jwt.ParseECPrivateKeyFromPEM(jwtKey)
	if err != nil {
		panic(fmt.Sprintf("critical: failed to parse private key data: %v", err))
	}

	// AUTOMATIC EXTRACTION: Derives the public key directly from the private key
	var ok bool
	publicKey, ok := privateKey.Public().(*ecdsa.PublicKey)
	if !ok {
		panic("critical: failed to extract public key from the private key structure")
	}

	token, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (any, error) {
		// Enforce that the incoming token uses the exact algorithm expected
		if _, ok := t.Method.(*jwt.SigningMethodECDSA); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		
		// Verifies with *ecdsa.PublicKey
		return publicKey, nil
	})
	 if err != nil || !token.Valid {
		return "", errors.New("invalid token")
	}
	return claims.Username,nil
}
