package access

import (
	"context"
	"modlet/ent"
	"modlet/ent/group"
	"modlet/internal/application/uow"
	domainaccess "modlet/internal/domain/access"
	"modlet/internal/infrastructure/database/databasetest"
	"testing"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/google/uuid"

	_ "modlet/ent/runtime"
)

func TestTokenUsageKeepsTheLatestUse(t *testing.T) {
	usage := NewTokenUsage()
	tokenId := uuid.New()
	later := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	usage.Record(tokenId, later)
	usage.Record(tokenId, later.Add(-time.Minute))

	if got := usage.take()[tokenId]; !got.Equal(later) {
		t.Errorf("last use = %v, want %v", got, later)
	}
	if pending := usage.take(); len(pending) != 0 {
		t.Errorf("pending after take = %v, want none", pending)
	}
}

func TestTokenUsageFlush(t *testing.T) {
	db := databasetest.Open(t)
	client := ent.NewClient(ent.Driver(entsql.OpenDB(dialect.Postgres, db)))
	manager := uow.NewManager(db)
	ctx := t.Context()
	administrator := client.Group.Query().Where(group.Name(domainaccess.GroupAdministrator)).OnlyX(ctx)
	tokenEntity, _, err := IssueToken(ctx, client, "forum", administrator, domainaccess.Expiration{Never: true})
	if err != nil {
		t.Fatal(err)
	}
	before := client.Token.GetX(ctx, tokenEntity.ID)
	used := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	usage := NewTokenUsage()

	usage.Record(tokenEntity.ID, used)
	if err := usage.Flush(ctx, manager); err != nil {
		t.Fatalf("Flush() error = %v", err)
	}
	flushed := client.Token.GetX(ctx, tokenEntity.ID)
	if flushed.LastUsedAt == nil || !flushed.LastUsedAt.Equal(used) {
		t.Errorf("last_used_at = %v, want %v", flushed.LastUsedAt, used)
	}
	if !flushed.UpdatedAt.Equal(before.UpdatedAt) {
		t.Errorf("updated_at = %v, want it untouched at %v", flushed.UpdatedAt, before.UpdatedAt)
	}

	usage.Record(tokenEntity.ID, used.Add(-time.Hour))
	if err := usage.Flush(ctx, manager); err != nil {
		t.Fatalf("Flush() error = %v", err)
	}
	if got := client.Token.GetX(ctx, tokenEntity.ID).LastUsedAt; !got.Equal(used) {
		t.Errorf("an older use moved last_used_at back to %v", got)
	}

	usage.Record(tokenEntity.ID, used.Add(time.Hour))
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if err := usage.Flush(canceled, manager); err == nil {
		t.Fatal("Flush() on a canceled context succeeded")
	}
	if err := usage.Flush(ctx, manager); err != nil {
		t.Fatalf("Flush() error = %v", err)
	}
	if got := client.Token.GetX(ctx, tokenEntity.ID).LastUsedAt; !got.Equal(used.Add(time.Hour)) {
		t.Errorf("last_used_at = %v, want the use a failed flush kept", got)
	}
}
