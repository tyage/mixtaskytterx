package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	"graphql-memo-server/client"
)

type CreateMemoRequest struct {
	Content  string `json:"content"`
	IsPublic bool   `json:"isPublic"`
}

type Memo struct {
	ID        string     `json:"id"`
	Content   string     `json:"content"`
	CreatedAt string     `json:"createdAt"`
	User      PublicUser `json:"user"`
	IsPublic  bool       `json:"isPublic"`
}

type MemosResponse struct {
	Memos []Memo `json:"memos"`
}

type SearchMemosResponse struct {
	SearchMemos []Memo `json:"searchMemos"`
}

type CreateMemoResponse struct {
	CreateMemo Memo `json:"createMemo"`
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

type ResetAllReadResponse struct {
	ResetAllRead bool `json:"resetAllRead"`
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
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		query := fmt.Sprintf(`mutation { register(username: "%s", password: "%s") { id username token } }`, req.Username, req.Password)
		var result RegisterResponse
		err := gqlClient.Query(query, &result)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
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
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		query := fmt.Sprintf(`mutation { login(username: "%s", password: "%s") { id username token } }`, req.Username, req.Password)
		var result LoginResponse
		err := gqlClient.Query(query, &result)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(result.Login)
	})

	// Get all memos
	http.HandleFunc("/api/memos", func(w http.ResponseWriter, r *http.Request) {
		token := extractToken(r)
		switch r.Method {
		case http.MethodGet:
			// Get and validate page parameter
			pageStr := r.URL.Query().Get("page")
			if pageStr == "" {
				pageStr = "1"
			}

			page := 0
			_, err := fmt.Sscanf(pageStr, "%d", &page)
			if err != nil || page < 1 {
				http.Error(w, "Invalid page parameter: must be a positive integer", http.StatusBadRequest)
				return
			}

			query := fmt.Sprintf(`query { memos(page: %d) { id content createdAt user { id username } isPublic } }`, page)
			var result MemosResponse
			err = gqlClient.QueryWithToken(query, token, &result)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(result.Memos)
		case http.MethodPost:
			// Create memo
			var req CreateMemoRequest
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}

			isPublicStr := "false"
			if req.IsPublic {
				isPublicStr = "true"
			}
			query := fmt.Sprintf(`mutation { createMemo(content: "%s", isPublic: %s) { id content createdAt user { id username } isPublic } }`, req.Content, isPublicStr)
			var result CreateMemoResponse
			err := gqlClient.QueryWithToken(query, token, &result)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(result.CreateMemo)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	// Get user's memos by username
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
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		// Then get all memos by user (empty keyword to get all)
		query := fmt.Sprintf(`query { searchMemos(userId: "%s", keyword: "") { id content createdAt user { id username } isPublic } }`, userResult.UserByUsername.ID)
		var result SearchMemosResponse
		err = gqlClient.QueryWithToken(query, token, &result)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(result.SearchMemos)
	})

	// Search memos by username and keyword
	http.HandleFunc("/api/search", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		token := extractToken(r)
		if token == "" {
			http.Error(w, "Authorization required", http.StatusUnauthorized)
			return
		}

		username := r.URL.Query().Get("username")
		if username == "" {
			http.Error(w, "username parameter is required", http.StatusBadRequest)
			return
		}

		keyword := r.URL.Query().Get("keyword")
		if keyword == "" {
			http.Error(w, "keyword parameter is required", http.StatusBadRequest)
			return
		}

		// First, get user ID from username
		userQuery := fmt.Sprintf(`query { userByUsername(username: "%s") { id } }`, username)
		var userResult UserByUsernameResponse
		err := gqlClient.QueryWithToken(userQuery, token, &userResult)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		// Then search memos by user ID
		query := fmt.Sprintf(`query { searchMemos(userId: "%s", keyword: "%s") { id content createdAt user { id username } isPublic } }`, userResult.UserByUsername.ID, keyword)
		var result SearchMemosResponse
		err = gqlClient.QueryWithToken(query, token, &result)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(result.SearchMemos)
	})

	// Reset all read status
	http.HandleFunc("/api/reset-read", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		token := extractToken(r)
		if token == "" {
			http.Error(w, "Authorization required", http.StatusUnauthorized)
			return
		}

		query := `mutation { resetAllRead }`
		var result ResetAllReadResponse
		err := gqlClient.QueryWithToken(query, token, &result)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]bool{"success": result.ResetAllRead})
	})

	log.Printf("Web server listening on http://localhost:%s", port)
	log.Printf("GraphQL endpoint: %s", graphqlEndpoint)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
