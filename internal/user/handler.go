package user

import (
	"context"
	"encoding/json"
	"net/http"
    "strings"

	"github.com/golang-jwt/jwt/v5"
	"shop-cart-golang/pkg/response"
)

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
		Email    string `json:"email"`
		FullName string `json:"full_name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

    if req.Username == "" || req.Password == "" || req.Email == "" {
        response.Error(w, http.StatusBadRequest, "username, password and email required")
        return
    }

	user, err := h.service.Register(r.Context(), req.Username, req.Password, req.Email, req.FullName)
	if err != nil {
        if err == ErrUsernameTaken || err == ErrEmailTaken {
            response.Error(w, http.StatusConflict, err.Error())
            return
        }
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.JSON(w, http.StatusCreated, user)
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	token, err := h.service.Login(r.Context(), req.Username, req.Password)
	if err != nil {
        if err == ErrInvalidCredentials {
            response.Error(w, http.StatusUnauthorized, "invalid credentials")
            return
        }
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.JSON(w, http.StatusOK, map[string]string{"token": token})
}

func (h *Handler) GetProfile(w http.ResponseWriter, r *http.Request) {
    userID := h.userIDFromContext(r)
    if userID == "" {
        response.Error(w, http.StatusUnauthorized, "unauthorized")
        return
    }

	user, err := h.service.GetProfile(r.Context(), userID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.JSON(w, http.StatusOK, user)
}

func (h *Handler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
    userID := h.userIDFromContext(r)
    if userID == "" {
        response.Error(w, http.StatusUnauthorized, "unauthorized")
        return
    }
    
    var req struct {
        FullName string `json:"full_name"`
        Email    string `json:"email"`
    }
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        response.Error(w, http.StatusBadRequest, "invalid request body")
        return
    }

    user, err := h.service.UpdateProfile(r.Context(), userID, req.FullName, req.Email)
    if err != nil {
         if err == ErrEmailTaken {
            response.Error(w, http.StatusConflict, err.Error())
            return
        }
        response.Error(w, http.StatusInternalServerError, err.Error())
        return
    }
    response.JSON(w, http.StatusOK, user)
}

func (h *Handler) ChangePassword(w http.ResponseWriter, r *http.Request) {
    userID := h.userIDFromContext(r)
    if userID == "" {
        response.Error(w, http.StatusUnauthorized, "unauthorized")
        return
    }
    
    var req struct {
        OldPassword string `json:"old_password"`
        NewPassword string `json:"new_password"`
    }
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        response.Error(w, http.StatusBadRequest, "invalid request body")
        return
    }

    if err := h.service.ChangePassword(r.Context(), userID, req.OldPassword, req.NewPassword); err != nil {
        if err == ErrInvalidCredentials {
             response.Error(w, http.StatusUnauthorized, "invalid old password")
             return
        }
        response.Error(w, http.StatusInternalServerError, err.Error())
        return
    }
    response.JSON(w, http.StatusOK, map[string]string{"message": "password updated"})
}

// Helper to extract UserID from context (Middleware integration needed later)
// For now, let's assume it's passed via header "X-User-ID" for simple testing if middleware not ready,
// OR (better) use the Authorization header and parse JWT. 
// Given the timeline, I will stick to ParseToken manually or expect Middleware to put separate userID in context.
// Let's implement a simple JWT middleware logic here or reusing expected context key.
func (h *Handler) userIDFromContext(r *http.Request) string {
    // 1. Check Context (set by middleware)
    if userID, ok := r.Context().Value("user_id").(string); ok {
        return userID
    }
    // 2. Fallback to header for easy testing without full middleware setup yet?
    // No, let's rely on middleware. If middleware not there, this returns empty.
    // Actually, let's parse JWT here if simple.
    authHeader := r.Header.Get("Authorization")
    if authHeader == "" { return "" }
    // We can't verify signature without secret easily here unless we inject secret into Handler.
    // The service has the secret.
    // Recommendation: Use a Middleware that uses the service or secret to validate.
    // For now, let's assume a Middleware will populate the context.
    // IF NOT, I'll add a temporary "X-User-ID" read for testing in verify script, 
    // BUT since I am implementing Auth properly, I should add the Middleware in main.go
    
    return "" 
}

// Middleware to be used in main.go
func AuthMiddleware(secret string) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            authHeader := r.Header.Get("Authorization")
            if authHeader == "" {
                http.Error(w, "authorization header required", http.StatusUnauthorized)
                return
            }
            
            // Parse token
            token, err := jwt.Parse(strings.TrimPrefix(authHeader, "Bearer "), func(token *jwt.Token) (interface{}, error) {
                return []byte(secret), nil
            })
            
            if err != nil || !token.Valid {
                http.Error(w, "invalid token", http.StatusUnauthorized)
                return
            }
            
            if claims, ok := token.Claims.(jwt.MapClaims); ok {
                if userID, ok := claims["user_id"].(string); ok {
                     ctx := context.WithValue(r.Context(), "user_id", userID)
                     next.ServeHTTP(w, r.WithContext(ctx))
                     return
                }
            }
             http.Error(w, "invalid token claims", http.StatusUnauthorized)
        })
    }
}
