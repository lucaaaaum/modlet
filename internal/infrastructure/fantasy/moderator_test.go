package fantasy

import (
	"modlet/ent"
	"testing"
)

func TestModerateRejectsConfigurationWithoutLoadedEdges(t *testing.T) {
	configuration := &ent.ReportConfiguration{Model: "gpt-5", MaxSteps: 10}

	_, err := NewFantasyModerator().Moderate(t.Context(), configuration, []byte("{}"))
	if !ent.IsNotLoaded(err) {
		t.Fatalf("Moderate() error = %v, want an ent.NotLoadedError", err)
	}
}
