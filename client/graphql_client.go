package client

import (
	"context"
	"fmt"

	"github.com/machinebox/graphql"
)

type GraphQLClient struct {
	client *graphql.Client
}

func NewGraphQLClient(endpoint string) *GraphQLClient {
	return &GraphQLClient{
		client: graphql.NewClient(endpoint),
	}
}

func (c *GraphQLClient) Query(query string, result interface{}) error {
	return c.QueryWithToken(query, "", result)
}

func (c *GraphQLClient) QueryWithToken(query string, token string, result interface{}) error {
	req := graphql.NewRequest(query)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	ctx := context.Background()
	if err := c.client.Run(ctx, req, result); err != nil {
		return fmt.Errorf("graphql request failed: %w", err)
	}

	return nil
}
