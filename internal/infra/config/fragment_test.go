//go:build integration_tests || unit_tests || config_tests || config_unit_tests

package config

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/a-castellano/apothikarios/internal/domain"
)

// TestPublicationFragment checks that the fragment of a publication, with
// every setting it can have, is read back by the reader, through the schema,
// as the same publication, and that the settings with their default value
// are left out. A pinned component and an unsigned publication are read
// back too.
//
// This test was written by an AI agent (Claude).
func TestPublicationFragment(t *testing.T) {
	nodejs := domain.ResourceRef{Kind: domain.KindMirror, Name: "nodejs"}
	tools := domain.ResourceRef{Kind: domain.KindLocalRepo, Name: "tools"}
	ubuntu := domain.ResourceRef{Kind: domain.KindMerge, Name: "ubuntu"}
	publications := []domain.Publication{
		{
			Name:         "ubuntu",
			Prefix:       ".",
			Distribution: "resolute",
			Update:       domain.UpdatePolicy{Trigger: domain.UpdateOnSchedule, Schedule: &domain.Schedule{Weekday: "*", Hour: "9", Minute: "0"}},
			Components: []domain.Component{
				{Name: "latest", Origin: &nodejs, Selection: domain.SnapshotSelection{Mode: domain.SelectLast, Last: 5}, Rule: domain.MergeRuleNoRemove},
				{Name: "listed", Origin: &nodejs, Selection: domain.SnapshotSelection{Mode: domain.SelectList, List: []string{"mirror~nodejs~snapshot~custom~20261201060512"}}, Rule: domain.MergeRuleSourceOrder},
				{Name: "main", PromotedFrom: "latest", Selection: domain.SnapshotSelection{Mode: domain.SelectLatest}, Rule: domain.MergeRuleSourceOrder},
				{Name: "safepoint", Origin: &ubuntu, Selection: domain.SnapshotSelection{Mode: domain.SelectLatest}, Rule: domain.MergeRuleSourceOrder, PinnedSnapshot: "merge~ubuntu~snapshot~managed~20261101060512"},
				{Name: "tools", Origin: &tools, Selection: domain.SnapshotSelection{Mode: domain.SelectLatest}, Rule: domain.MergeRuleSourceOrder},
			},
			Signing: domain.PublicationSigning{Key: "release"},
			Comment: "Clients choose their stage.",
		},
		{
			Name:         "nodejs",
			Prefix:       "nodejs",
			Distribution: "nodistro",
			Update:       domain.UpdatePolicy{Trigger: domain.UpdateOnNewSnapshot},
			Components: []domain.Component{
				{Name: "main", Origin: &nodejs, Selection: domain.SnapshotSelection{Mode: domain.SelectLatest}, Rule: domain.MergeRuleSourceOrder, PinnedSnapshot: "mirror~nodejs~snapshot~scheduled~20261115071000"},
			},
			Signing: domain.PublicationSigning{Unsigned: true},
		},
	}
	for _, publication := range publications {
		fragment, err := PublicationFragment(publication)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(fragment, "source_order") || strings.Contains(fragment, "snapshots: latest") {
			t.Fatalf("defaults in the fragment:\n%s", fragment)
		}
		path := filepath.Join(t.TempDir(), "config.yaml")
		if err := os.WriteFile(path, []byte("api:\n  url: http://localhost:8080\n"+fragment), 0o600); err != nil {
			t.Fatal(err)
		}
		configuration, err := NewReader(path).ReadConfiguration(t.Context())
		if err != nil {
			t.Fatalf("fragment not read back: %v\n%s", err, fragment)
		}
		if len(configuration.Resources.Publications) != 1 {
			t.Fatalf("publications %+v", configuration.Resources.Publications)
		}
		got := configuration.Resources.Publications[0]
		got.Components = sortedLike(got.Components, publication.Components)
		if !reflect.DeepEqual(got, publication) {
			t.Fatalf("read back as\n%+v\nwant\n%+v\nfragment:\n%s", got, publication, fragment)
		}
	}
}

// sortedLike returns the components in the order of the wanted ones, since
// the reader sorts them by name.
//
// This function was written by an AI agent (Claude).
func sortedLike(components, want []domain.Component) []domain.Component {
	sorted := make([]domain.Component, 0, len(components))
	for _, w := range want {
		for _, c := range components {
			if c.Name == w.Name {
				sorted = append(sorted, c)
			}
		}
	}
	return sorted
}
