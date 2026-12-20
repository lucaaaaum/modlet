package access

import (
	"context"
	"modlet/internal/application/uow"
	"sync"
	"time"

	"github.com/google/uuid"
)

// TokenUsage gathers when each token was last used, in memory, so a request
// never turns into a write: Flush writes what it gathered, once a minute or
// so. A crash loses the uses gathered since the last flush, which is accepted.
type TokenUsage struct {
	mutex    sync.Mutex
	lastUsed map[uuid.UUID]time.Time
}

func NewTokenUsage() *TokenUsage {
	return &TokenUsage{lastUsed: map[uuid.UUID]time.Time{}}
}

func (u *TokenUsage) Record(tokenId uuid.UUID, at time.Time) {
	u.mutex.Lock()
	defer u.mutex.Unlock()
	u.keepLatest(tokenId, at)
}

func (u *TokenUsage) keepLatest(tokenId uuid.UUID, at time.Time) {
	if previous, ok := u.lastUsed[tokenId]; !ok || at.After(previous) {
		u.lastUsed[tokenId] = at
	}
}

// Flush writes the uses gathered so far, keeping them for the next flush when
// the write fails. A token's last use never moves back, even when several
// instances of modlet flush the same token.
func (u *TokenUsage) Flush(ctx context.Context, manager *uow.Manager) error {
	pending := u.take()
	if len(pending) == 0 {
		return nil
	}
	err := manager.Write(ctx, func(ctx context.Context) error {
		transaction, err := uow.Transaction(ctx)
		if err != nil {
			return err
		}
		for tokenId, at := range pending {
			_, err := transaction.ExecContext(ctx,
				`UPDATE tokens SET last_used_at = $1 WHERE id = $2 AND (last_used_at IS NULL OR last_used_at < $1)`,
				at.UTC(), tokenId)
			if err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		u.giveBack(pending)
	}
	return err
}

func (u *TokenUsage) take() map[uuid.UUID]time.Time {
	u.mutex.Lock()
	defer u.mutex.Unlock()
	pending := u.lastUsed
	u.lastUsed = map[uuid.UUID]time.Time{}
	return pending
}

func (u *TokenUsage) giveBack(pending map[uuid.UUID]time.Time) {
	u.mutex.Lock()
	defer u.mutex.Unlock()
	for tokenId, at := range pending {
		u.keepLatest(tokenId, at)
	}
}
