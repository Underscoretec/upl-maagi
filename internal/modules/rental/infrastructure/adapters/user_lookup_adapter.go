package adapters

import (
	"context"
	"strings"

	sharedRepos "maagi/internal/shared/repositories"
	"maagi/internal/shared/domain"
)

// UserLookupAdapter implements interfaces.UserLookupService by wrapping the shared UserRepository
type UserLookupAdapter struct {
	userRepo sharedRepos.UserRepository
}

// NewUserLookupAdapter creates a new UserLookupAdapter
func NewUserLookupAdapter(userRepo sharedRepos.UserRepository) *UserLookupAdapter {
	return &UserLookupAdapter{userRepo: userRepo}
}

// GetUserDisplayNames resolves user IDs to display names (FirstName LastName)
func (a *UserLookupAdapter) GetUserDisplayNames(ctx context.Context, userIDs []domain.ID) (map[domain.ID]string, error) {
	if len(userIDs) == 0 {
		return map[domain.ID]string{}, nil
	}

	// Deduplicate and filter zero IDs
	seen := make(map[domain.ID]struct{})
	unique := make([]domain.ID, 0, len(userIDs))
	var zeroID domain.ID
	for _, id := range userIDs {
		if id == zeroID {
			continue
		}
		if _, ok := seen[id]; !ok {
			seen[id] = struct{}{}
			unique = append(unique, id)
		}
	}

	if len(unique) == 0 {
		return map[domain.ID]string{}, nil
	}

	users, err := a.userRepo.FindByIDs(ctx, unique)
	if err != nil {
		return nil, err
	}

	names := make(map[domain.ID]string, len(users))
	for _, u := range users {
		names[u.ID] = strings.TrimSpace(u.FirstName + " " + u.LastName)
	}
	return names, nil
}
