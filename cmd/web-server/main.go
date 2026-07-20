package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	"mixtaskytterx/client"
)

type CreateTweeyoRequest struct {
	Content  string `json:"content"`
	IsPublic bool   `json:"isPublic"`
}

type Tweeyo struct {
	ID        string     `json:"id"`
	Content   string     `json:"content"`
	CreatedAt string     `json:"createdAt"`
	User      PublicUser `json:"user"`
	IsPublic  bool       `json:"isPublic"`
}

type TweeyosResponse struct {
	Tweeyos []Tweeyo `json:"tweeyos"`
	HasMore bool     `json:"hasMore"`
}

type UserTweeyo struct {
	ID        string `json:"id"`
	Content   string `json:"content"`
	CreatedAt string `json:"createdAt"`
	IsPublic  bool   `json:"isPublic"`
}

type UserTweeyosResponse struct {
	UserTweeyos []UserTweeyo `json:"userTweeyos"`
}

type CreateTweeyoResponse struct {
	CreateTweeyo Tweeyo `json:"createTweeyo"`
}

type RegisterRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type User struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Token    string `json:"token"`
}

type MeResponse struct {
	Me User `json:"me"`
}

type PublicUser struct {
	ID       string `json:"id"`
	Username string `json:"username"`
}

type RegisterResponse struct {
	Register User `json:"register"`
}

type LoginResponse struct {
	Login User `json:"login"`
}

type UserResponse struct {
	User PublicUser `json:"user"`
}

type UserByUsernameResponse struct {
	UserByUsername PublicUser `json:"userByUsername"`
}

func getCurrentUserID(token string, gqlClient *client.GraphQLClient) (string, error) {
	if token == "" {
		return "", nil
	}
	var meResult MeResponse
	err := gqlClient.QueryWithToken(`query { me { id } }`, token, &meResult)
	if err != nil {
		return "", err
	}
	return meResult.Me.ID, nil
}

func shouldShowTweeyo(isPublic bool, tweeyoOwnerID string, currentUserID string) bool {
	return isPublic || (currentUserID != "" && tweeyoOwnerID == currentUserID)
}

func main() {
	graphqlEndpoint := os.Getenv("GRAPHQL_ENDPOINT")
	if graphqlEndpoint == "" {
		graphqlEndpoint = "http://localhost:8080/query"
	}

	port := os.Getenv("WEB_PORT")
	if port == "" {
		port = "8081"
	}

	gqlClient := client.NewGraphQLClient(graphqlEndpoint)

	// Helper function to extract token from Authorization header
	extractToken := func(r *http.Request) string {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			return ""
		}
		token := strings.TrimPrefix(authHeader, "Bearer ")
		if token == authHeader {
			return ""
		}
		return token
	}

	// Serve static files
	http.Handle("/", http.FileServer(http.Dir("./static")))

	// Register
	http.HandleFunc("/api/register", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var req RegisterRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}

		query := fmt.Sprintf(`mutation { register(username: "%s", password: "%s") { id username token } }`, req.Username, req.Password)
		var result RegisterResponse
		err := gqlClient.Query(query, &result)
		if err != nil {
			http.Error(w, fmt.Sprintf("Registration failed (query: %s): %v", query, err), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(result.Register)
	})

	// Login
	http.HandleFunc("/api/login", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var req LoginRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}

		query := fmt.Sprintf(`mutation { login(username: "%s", password: "%s") { id username token } }`, req.Username, req.Password)
		var result LoginResponse
		err := gqlClient.Query(query, &result)
		if err != nil {
			http.Error(w, fmt.Sprintf("Login failed (query: %s): %v", query, err), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(result.Login)
	})

	// Get all tweeyos
	http.HandleFunc("/api/tweeyos", func(w http.ResponseWriter, r *http.Request) {
		token := extractToken(r)
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		// Get and validate page parameter
		pageStr := r.URL.Query().Get("page")
		if pageStr == "" {
			pageStr = "1"
		}

		page := 0
		_, err := fmt.Sscanf(pageStr, "%d", &page)
		if err != nil || page < 1 {
			http.Error(w, "Invalid page parameter", http.StatusBadRequest)
			return
		}

		query := fmt.Sprintf(`query { tweeyos(page: %d) { id content createdAt user { id username } isPublic } }`, page)
		var result TweeyosResponse
		err = gqlClient.QueryWithToken(query, token, &result)
		if err != nil {
			http.Error(w, fmt.Sprintf("Failed to fetch tweeyos (query: %s): %v", query, err), http.StatusInternalServerError)
			return
		}

		// Filter tweeyos
		currentUserID, _ := getCurrentUserID(token, gqlClient)

		var filteredTweeyos []Tweeyo
		for _, tweeyo := range result.Tweeyos {
			if shouldShowTweeyo(tweeyo.IsPublic, tweeyo.User.ID, currentUserID) {
				filteredTweeyos = append(filteredTweeyos, tweeyo)
			}
		}

		// hasMore is true if we got exactly 20 tweeyos from GraphQL (before filtering)
		hasMore := len(result.Tweeyos) == 20

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"tweeyos": filteredTweeyos,
			"hasMore": hasMore,
		})
	})

	// Create tweeyo
	http.HandleFunc("/api/tweeyos/create", func(w http.ResponseWriter, r *http.Request) {
		token := extractToken(r)
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		// Create tweeyo
		var req CreateTweeyoRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}

		isPublicStr := "false"
		if req.IsPublic {
			isPublicStr = "true"
		}
		query := fmt.Sprintf(`mutation { createTweeyo(content: "%s", isPublic: %s) { id content createdAt user { id username } isPublic } }`, req.Content, isPublicStr)
		var result CreateTweeyoResponse
		err := gqlClient.QueryWithToken(query, token, &result)
		if err != nil {
			http.Error(w, fmt.Sprintf("Failed to create tweeyo (query: %s): %v", query, err), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(result.CreateTweeyo)
	})

	// Get user's tweeyos by username
	http.HandleFunc("/api/user/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		token := extractToken(r)

		// Extract username from path /api/user/:username
		username := strings.TrimPrefix(r.URL.Path, "/api/user/")
		if username == "" {
			http.Error(w, "Username is required", http.StatusBadRequest)
			return
		}

		// First, get user ID from username
		userQuery := fmt.Sprintf(`query { userByUsername(username: "%s") { id } }`, username)
		var userResult UserByUsernameResponse
		err := gqlClient.QueryWithToken(userQuery, token, &userResult)
		if err != nil {
			http.Error(w, fmt.Sprintf("User not found (query: %s): %v", userQuery, err), http.StatusNotFound)
			return
		}

		// Then get all tweeyos by user
		query := fmt.Sprintf(`query { userTweeyos(userId: "%s") { id content createdAt isPublic } }`, userResult.UserByUsername.ID)
		var result UserTweeyosResponse
		err = gqlClient.QueryWithToken(query, token, &result)
		if err != nil {
			http.Error(w, fmt.Sprintf("Failed to fetch user tweeyos (query: %s): %v", query, err), http.StatusInternalServerError)
			return
		}

		// Filter out non-public tweeyos
		currentUserID, _ := getCurrentUserID(token, gqlClient)
		var filteredTweeyos []UserTweeyo
		for _, tweeyo := range result.UserTweeyos {
			if shouldShowTweeyo(tweeyo.IsPublic, userResult.UserByUsername.ID, currentUserID) {
				filteredTweeyos = append(filteredTweeyos, tweeyo)
			}
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(filteredTweeyos)
	})

	limiter := newRateLimiter(defaultRateLimitRequests, defaultRateLimitWindow)
	log.Fatal(http.ListenAndServe(":"+port, rateLimitAPI(limiter, http.DefaultServeMux)))
}
