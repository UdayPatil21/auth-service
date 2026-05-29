package domain

import "context"

type User struct{
	Username string
	Password string //Hashed Version
}

// User repository defines how we stote/retrive data
type UserRepository interface{
	Create(ctx context.Context,user *User)error
	GetUserByName(ctx context.Context,username string)(*User,error)
}

// AuthService defines our core business operations
type AuthService interface{
	Register(ctx context.Context, username,password string)error
	Login(ctx context.Context, username, password string)(string, error)
	ValidateToken(ctx context.Context, tokenStr string)(string, error)
}

