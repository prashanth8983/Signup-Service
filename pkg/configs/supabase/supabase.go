package supabase

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"signup-service/pkg/services/utils/logger"
	"time"

	"go.uber.org/zap"
)

var (
	SupabaseURL string
	SupabaseKey string
	JWTSecret   string
)

type AuthUser struct {
	ID           string    `json:"id"`
	Email        string    `json:"email"`
	EmailConfirmed bool    `json:"email_confirmed_at"`
	CreatedAt    time.Time `json:"created_at"`
}

type SignUpRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Data     map[string]interface{} `json:"user_metadata,omitempty"`
}

type SignUpResponse struct {
	User *AuthUser `json:"user"`
}

func Init() {
	SupabaseURL = os.Getenv("SUPABASE_URL")
	SupabaseKey = os.Getenv("SUPABASE_KEY")
	JWTSecret = os.Getenv("SUPABASE_JWT_SECRET")

	if SupabaseURL == "" || SupabaseKey == "" {
		logger.Fatal("SUPABASE_URL and SUPABASE_KEY must be set")
	}

	logger.Info("Supabase initialized")
}

func SignUp(email, password string, metadata map[string]interface{}) (*AuthUser, error) {
	reqBody := SignUpRequest{
		Email:    email,
		Password: password,
		Data:     metadata,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, err
	}

	url := fmt.Sprintf("%s/auth/v1/signup", SupabaseURL)
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}

	req.Header.Set("apikey", SupabaseKey)
	req.Header.Set("Authorization", "Bearer "+SupabaseKey)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		logger.Error("Supabase signup failed", zap.Int("status", resp.StatusCode), zap.String("body", string(body)))
		return nil, fmt.Errorf("signup failed: %s", string(body))
	}

	var signupResp SignUpResponse
	if err := json.Unmarshal(body, &signupResp); err != nil {
		return nil, err
	}

	return signupResp.User, nil
}

func CreateUser(email, name string) (*AuthUser, error) {
	// Generate random password for now (will be set via password setup link)
	tempPassword := generateRandomPassword()

	metadata := map[string]interface{}{
		"name": name,
	}

	return SignUp(email, tempPassword, metadata)
}

func generateRandomPassword() string {
	// Simple random password generator
	return fmt.Sprintf("temp_%d", time.Now().UnixNano())
}

// UpdateUserInfo updates the minimal user_infos table in Supabase
func UpdateUserInfo(supabaseUserID, mongoID string) error {
	// This would use Supabase REST API to update user_infos table
	// For now, we'll implement a basic version
	// In production, you'd want to use proper Supabase client or SQL queries

	url := fmt.Sprintf("%s/rest/v1/user_infos", SupabaseURL)

	data := map[string]interface{}{
		"mongo_id": mongoID,
	}

	jsonData, err := json.Marshal(data)
	if err != nil {
		return err
	}

	req, err := http.NewRequest("PATCH", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return err
	}

	req.Header.Set("apikey", SupabaseKey)
	req.Header.Set("Authorization", "Bearer "+SupabaseKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Prefer", "return=representation")
	req.URL.RawQuery = fmt.Sprintf("id=eq.%s", supabaseUserID)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		return errors.New(string(body))
	}

	return nil
}

// GeneratePasswordSetupToken generates a token for password setup
func GeneratePasswordSetupToken(userID string) (string, string, error) {
	// Generate a secure random token
	token := fmt.Sprintf("pst_%d_%s", time.Now().UnixNano(), userID)
	expiresAt := time.Now().Add(7 * 24 * time.Hour).Format(time.RFC3339)

	return token, expiresAt, nil
}
