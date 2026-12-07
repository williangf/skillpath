package learning

import (
	"context"
	"uuid"
)

// Store keeps profiles. Every method reports [ErrNotFound] for a profile
// it does not hold.
type Store interface {
	// Create saves a new profile.
	Create(ctx context.Context, p Profile) error

	// Profile returns one profile with everything that belongs to it.
	Profile(ctx context.Context, id uuid.UUID) (Profile, error)

	// Profiles lists every profile, the most recently changed first.
	Profiles(ctx context.Context) ([]Summary, error)

	// Update loads a profile, hands it to change and saves what change
	// left of it, as one unit: two updates of the same profile never see
	// each other half done. When change returns an error nothing is saved
	// and Update returns that error.
	Update(ctx context.Context, id uuid.UUID, change func(*Profile) error) error

	// Delete removes a profile and everything that belongs to it.
	Delete(ctx context.Context, id uuid.UUID) error
}
