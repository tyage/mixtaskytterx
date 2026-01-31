package graph

import (
	"context"
	"graphql-memo-server/graph/model"
)

// Helper function to filter memos by isPublic
func (r *Resolver) filterMemos(ctx context.Context, memos []*model.Memo) ([]*model.Memo, error) {
	userID, err := GetUserIDFromContext(ctx)
	if err != nil {
		return nil, err
	}

	// Filter by isPublic
	filteredMemos := make([]*model.Memo, 0)
	for _, memo := range memos {
		memoOwnerID, err := r.Storage.GetUserIDByMemoID(memo.ID)
		if err != nil {
			continue
		}
		// Include if: public memo OR requesting user is the owner
		if memo.IsPublic || memoOwnerID == userID {
			filteredMemos = append(filteredMemos, memo)
		}
	}

	return filteredMemos, nil
}
