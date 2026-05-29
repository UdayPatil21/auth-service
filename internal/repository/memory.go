package repository

import (
	"auth-service/internal/domain"
	"context"
	"errors"
	"sync"
)

type InMemoryUserRepo struct{
	mu sync.Mutex
	users map[string]string
}

func NewInMemoryUserRepo()domain.UserRepository{
	return  &InMemoryUserRepo{
		users: make(map[string]string),
	}
}

func (r *InMemoryUserRepo) Create(ctx context.Context,user *domain.User)error{
	r.mu.Lock()
	defer r.mu.Unlock()
		if _,exists:=r.users[user.Username]; exists{
			return errors.New("user already exists")
		}
		r.users[user.Username]=user.Password
		return  nil
}

func (r *InMemoryUserRepo)GetUserByName(ctx context.Context, username string)(*domain.User,error){
	r.mu.Lock()
	defer r.mu.Unlock()
	 hashedPassword, exists:=r.users[username]
	 if !exists{
		return nil,errors.New("User not found")
	}
	return &domain.User{
		Username: username,
		Password: hashedPassword,
	},nil
}