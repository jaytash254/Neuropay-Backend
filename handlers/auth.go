package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"paybill-system/security"
	"time"
)

// LoginRequest represents the login request payload
type LoginRequest struct {
	Username string `json:"username" validate:"required"`
	Password string `json:"password" validate:"required"`
}

// LoginResponse represents the login response
type LoginResponse struct {
	Token        string `json:"token"`
	RefreshToken string `json:"refresh_token,omitempty"`
	ExpiresAt    int64  `json:"expires_at"`
	User         UserInfo `json:"user"`
}

// UserInfo represents basic user information
type UserInfo struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Role     string `json:"role"`
	Email    string `json:"email,omitempty"`
}

// RefreshTokenRequest for token refresh
type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

// AuthHandler handles authentication-related endpoints
type AuthHandler struct {
	authMgr *security.AuthManager
}

// NewAuthHandler creates a new authentication handler
func NewAuthHandler(authMgr *security.AuthManager) *AuthHandler {
	return &AuthHandler{
		authMgr: authMgr,
	}
}

// Login handles user login
func (ah *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	log.Printf("LOGIN: %s %s from %s", r.Method, r.URL.Path, r.RemoteAddr)
	
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("LOGIN ERROR: Failed to decode request: %v", err)
		http.Error(w, "Invalid request format", http.StatusBadRequest)
		return
	}

	// For demo purposes, we'll use hardcoded credentials
	// In production, you'd validate against a database with hashed passwords
	var user UserInfo
	if ah.validateCredentials(req.Username, req.Password, &user) {
		// Create JWT token
		var role security.UserRole
		if user.Role == "admin" {
			role = security.RoleAdmin
		} else {
			role = security.RoleCustomer
		}

		token, err := ah.authMgr.GenerateToken(user.ID, user.Username, role, 24*time.Hour)
		if err != nil {
			log.Printf("LOGIN ERROR: Failed to generate token: %v", err)
			http.Error(w, "Failed to generate authentication token", http.StatusInternalServerError)
			return
		}

		// Calculate expiration (24 hours)
		expiresAt := time.Now().Add(24 * time.Hour).Unix()

		response := LoginResponse{
			Token:     token,
			ExpiresAt: expiresAt,
			User:      user,
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
		
		log.Printf("LOGIN SUCCESS: User %s (%s) authenticated", user.Username, user.Role)
	} else {
		log.Printf("LOGIN FAILED: Invalid credentials for user: %s", req.Username)
		time.Sleep(time.Second) // Prevent brute force attacks
		http.Error(w, "Invalid credentials", http.StatusUnauthorized)
	}
}

// Logout handles user logout
func (ah *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// In a real application, you might want to blacklist the token
	// For now, we'll just return success and let the frontend remove the token
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Logged out successfully",
	})
	
	log.Printf("LOGOUT: %s %s from %s", r.Method, r.URL.Path, r.RemoteAddr)
}

// RefreshToken handles token refresh
func (ah *AuthHandler) RefreshToken(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req RefreshTokenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request format", http.StatusBadRequest)
		return
	}

	// In a real application, you'd validate the refresh token
	// For now, we'll return an error since we don't implement refresh tokens yet
	http.Error(w, "Refresh token functionality not implemented", http.StatusNotImplemented)
}

// Me returns current user information
func (ah *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Get user claims from context (set by auth middleware)
	claims := security.GetClaims(r.Context())
	if claims == nil {
		http.Error(w, "No authentication context found", http.StatusUnauthorized)
		return
	}

	user := UserInfo{
		ID:       claims.UserID,
		Username: claims.PhoneNumber, // Using PhoneNumber as Username in this context
		Role:     string(claims.Role),
		Email:    "", // Email not available in Claims struct
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}

// validateCredentials validates user credentials
// In production, this should check against a database with hashed passwords
func (ah *AuthHandler) validateCredentials(username, password string, user *UserInfo) bool {
	// Demo credentials - replace with database lookup in production
	demoUsers := map[string]struct {
		password string
		role     string
		email    string
		id       string
	}{
		"admin": {
			password: "admin123",
			role:     "admin",
			email:    "admin@paybill.com",
			id:       "user_admin_001",
		},
		"user": {
			password: "user123",
			role:     "user",
			email:    "user@paybill.com",
			id:       "user_regular_002",
		},
		"manager": {
			password: "manager123",
			role:     "admin", // Managers have admin role
			email:    "manager@paybill.com",
			id:       "user_manager_003",
		},
	}

	if userData, exists := demoUsers[username]; exists && userData.password == password {
		user.ID = userData.id
		user.Username = username
		user.Role = userData.role
		user.Email = userData.email
		return true
	}

	return false
}

// ChangePassword handles password change (requires authentication)
func (ah *AuthHandler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Get user claims from context
	claims := security.GetClaims(r.Context())
	if claims == nil {
		http.Error(w, "Authentication required", http.StatusUnauthorized)
		return
	}

	var req struct {
		CurrentPassword string `json:"current_password" validate:"required"`
		NewPassword     string `json:"new_password" validate:"required,min=8"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request format", http.StatusBadRequest)
		return
	}

	// In production, you'd:
	// 1. Verify current password against database
	// 2. Hash the new password
	// 3. Update the database
	// 4. Optionally invalidate existing tokens
	
	log.Printf("PASSWORD CHANGE: Request from user %s (%s)", claims.PhoneNumber, claims.UserID)
	
	// For demo, we'll just return success
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Password changed successfully",
	})
}
