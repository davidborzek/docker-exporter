package collector

import (
	"testing"

	"github.com/moby/moby/api/types/container"
)

func TestBuildContainerLabels(t *testing.T) {
	labels := buildContainerLabels([]string{
		"com.docker.compose.project",
		"my-label",
		"a.b",
		"a-b", // sanitizes to the same name as "a.b" -> conflict suffix
	})

	want := []containerLabel{
		{dockerKey: "com.docker.compose.project", promName: "container_label_com_docker_compose_project"},
		{dockerKey: "my-label", promName: "container_label_my_label"},
		{dockerKey: "a.b", promName: "container_label_a_b"},
		{dockerKey: "a-b", promName: "container_label_a_b_conflict2"},
	}

	if len(labels) != len(want) {
		t.Fatalf("got %d labels, want %d: %+v", len(labels), len(want), labels)
	}

	for i, w := range want {
		if labels[i] != w {
			t.Errorf("label %d = %+v, want %+v", i, labels[i], w)
		}
	}
}

func TestSelectedLabelKeys(t *testing.T) {
	c := &DockerCollector{containerLabelKeys: []string{"app", "team"}}
	ctr := container.Summary{
		Labels: map[string]string{
			// "team" duplicates a global key; whitespace and empty entries are
			// trimmed/dropped.
			exposedLabelsLabel: "team, project ,, role",
		},
	}

	got := c.selectedLabelKeys(ctr)
	want := []string{"app", "team", "project", "role"}

	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i, w := range want {
		if got[i] != w {
			t.Errorf("key %d = %q, want %q", i, got[i], w)
		}
	}
}

func TestBuildContainerLabelsConflictSuffixCollision(t *testing.T) {
	// The "_conflict2" suffix generated for "a_b" must not collide with the
	// sanitized name of a literal "a_b_conflict2" key (in either order):
	// duplicate Prometheus label names make MustNewConstMetric panic.
	for _, keys := range [][]string{
		{"a.b", "a_b", "a_b_conflict2"},
		{"a_b_conflict2", "a.b", "a_b"},
	} {
		labels := buildContainerLabels(keys)
		seen := make(map[string]string, len(labels))
		for _, l := range labels {
			if prev, dup := seen[l.promName]; dup {
				t.Errorf("keys %v: promName %q used for both %q and %q", keys, l.promName, prev, l.dockerKey)
			}
			seen[l.promName] = l.dockerKey
		}
	}
}
