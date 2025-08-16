package service

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

// UserServiceClient implements UserService interface
type UserServiceClient struct {
	baseURL    string
	httpClient *http.Client
}

// NewUserServiceClient creates a new UserServiceClient
func NewUserServiceClient(baseURL string) *UserServiceClient {
	return &UserServiceClient{
		baseURL:    baseURL,
		httpClient: &http.Client{},
	}
}

// ValidateUser checks if a user exists in the user service
func (c *UserServiceClient) ValidateUser(ctx context.Context, userID string) (bool, error) {
	url := fmt.Sprintf("%s/api/users/%s", c.baseURL, userID)
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return false, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return false, nil
	}
	if resp.StatusCode != http.StatusOK {
		return false, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	return true, nil
}

// AuthServiceClient implements AuthService interface
type AuthServiceClient struct {
	baseURL    string
	httpClient *http.Client
}

// NewAuthServiceClient creates a new AuthServiceClient
func NewAuthServiceClient(baseURL string) *AuthServiceClient {
	return &AuthServiceClient{
		baseURL:    baseURL,
		httpClient: &http.Client{},
	}
}

// ValidateToken validates the authentication token
func (c *AuthServiceClient) ValidateToken(ctx context.Context, token string) (string, error) {
	url := fmt.Sprintf("%s/api/auth/validate", c.baseURL)
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return "", err
	}

	req.Header.Set("Authorization", token)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", ErrUnauthorized
	}

	var result struct {
		UserID string `json:"user_id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}

	return result.UserID, nil
}
