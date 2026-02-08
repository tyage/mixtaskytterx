package main

import (
	"log"
	"net/http"
	"os"

	"graphql-memo-server/graph"
	"graphql-memo-server/storage"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/google/uuid"
)

const defaultPort = "8080"

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = defaultPort
	}

	tweeyoStorage := storage.NewTweeyoStorage()
	userStorage := storage.NewUserStorage()

	// Initialize with mask user and sample memos
	randomPassword := uuid.New().String()
	maskUser, err := userStorage.Register("mask", randomPassword)
	if err != nil {
		log.Fatalf("Failed to create mask user: %v", err)
	}

	// Create public tweeyo
	_, err = tweeyoStorage.Create("This is a public tweeyo from mask user", maskUser.ID, true)
	if err != nil {
		log.Fatalf("Failed to create public tweeyo: %v", err)
	}

	// Create secret tweeyo with FLAG from environment variable
	flag := os.Getenv("FLAG")
	if flag == "" {
		flag = "FLAG{this_is_a_test_flag}"
	}
	_, err = tweeyoStorage.Create(flag, maskUser.ID, false)
	if err != nil {
		log.Fatalf("Failed to create secret tweeyo: %v", err)
	}

	log.Printf("Initialized with mask user (token: %s)", maskUser.Token)

	srv := handler.NewDefaultServer(graph.NewExecutableSchema(graph.Config{Resolvers: &graph.Resolver{
		Storage:     tweeyoStorage,
		UserStorage: userStorage,
	}}))

	http.Handle("/", playground.Handler("GraphQL playground", "/query"))
	http.Handle("/query", graph.AuthMiddleware(userStorage)(srv))

	log.Printf("connect to http://localhost:%s/ for GraphQL playground", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
