package access

import (
	"modlet/internal/infrastructure/database/databasetest"
	"testing"
)

func TestMain(m *testing.M) {
	databasetest.Main(m)
}
