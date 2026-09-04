package beancore

import (
	"path/filepath"
	"testing"

	"github.com/hmans/beans/pkg/bean"
	"github.com/hmans/beans/pkg/config"
)

func TestCreateProvenanceOptIn(t *testing.T) {
	for _, enabled := range []bool{false, true} {
		for _, actor := range []string{"", "agent:test"} {
			t.Setenv("BEANS_ACTOR", actor)
			cfg := config.Default()
			cfg.Beans.OKF = enabled
			c := New(filepath.Join(t.TempDir(), ".beans"), cfg)
			b := &bean.Bean{ID: "test-1234", Title: "Test", Status: "todo"}
			if err := c.Create(b, WithPersist(false)); err != nil {
				t.Fatal(err)
			}
			if !enabled {
				if len(b.Extra) != 0 {
					t.Fatal("provenance added without opt-in")
				}
				continue
			}
			wantActor := actor
			if wantActor == "" {
				wantActor = "process:delta-beans"
			}
			if b.Extra["id"] != b.ID || b.Extra["generated"].(map[string]any)["by"] != wantActor {
				t.Fatal(b.Extra)
			}
			if _, exists := b.Extra["verified"]; exists {
				t.Fatal("creation fabricated verification")
			}
			if b.Status != "todo" {
				t.Fatal("workflow status changed")
			}
		}
	}
}
