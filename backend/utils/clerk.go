package utils

import (
	"context"
	"fmt"
	"os"

	"github.com/clerk/clerk-sdk-go/v2"
	"github.com/clerk/clerk-sdk-go/v2/jwks"
	"github.com/clerk/clerk-sdk-go/v2/user"
)

func InitClerk() {
	clerk.SetKey(os.Getenv("CLERK_SECRET_KEY"))
}

func NewJWKSClient() *jwks.Client {
	config := &clerk.ClientConfig{}
	config.Key = clerk.String(os.Getenv("CLERK_SECRET_KEY"))
	jwksClient := jwks.NewClient(config)
	return jwksClient
}

func ClerkCreateUser() (*clerk.User, error) {
	ctx := context.Background()
	newUser, err := user.Create(ctx, &user.CreateParams{})
	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}
	return newUser, nil
}

func ClerkGetUser(userID string) (*clerk.User, error) {
	ctx := context.Background()
	userDetails, err := user.Get(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	return userDetails, nil
}

func ClerkDeleteUser(userID string) error {
	ctx := context.Background()
	_, err := user.Delete(ctx, userID)
	if err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}
	return nil
}

func ClerkListUsers() ([]*clerk.User, error) {
	ctx := context.Background()
	userList, err := user.List(ctx, &user.ListParams{})
	if err != nil {
		return nil, fmt.Errorf("failed to list users: %w", err)
	}
	return userList.Users, nil
}
