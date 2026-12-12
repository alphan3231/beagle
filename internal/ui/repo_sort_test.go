package ui

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/beagle-oci/beagle/internal/meta"
	"github.com/beagle-oci/beagle/internal/oci/ocitest"
)

type sortingTestLister []meta.Repository

func (sortingTestLister) About() (string, string) { return "test registry", "fixture" }
func (sortingTestLister) DefaultNamespace(context.Context) (string, error) {
	return "test", nil
}
func (l sortingTestLister) Repositories(context.Context, string) ([]meta.Repository, error) {
	return l, nil
}

func TestNamespaceSortCycle(t *testing.T) {
	old, recent := time.Unix(100, 0), time.Unix(200, 0)
	h := newHarness(t, ocitest.New(), Options{Namespace: "test", Lister: sortingTestLister{
		{Name: "test/delta", Pulls: 1, Stars: 1, Updated: recent},
		{Name: "test/alpha", Pulls: 2, Stars: 1, Updated: old},
		{Name: "test/bravo", Pulls: 3, Stars: 1, Updated: old},
		{Name: "test/charlie", Pulls: 1, Stars: 2, Updated: old},
	}})
	for _, step := range []struct {
		hint  string
		first string
	}{
		{"sort: [name] / pulls / stars / updated", "alpha"},
		{"sort: name / [pulls] / stars / updated", "bravo"},
		{"sort: name / pulls / [stars] / updated", "charlie"},
		{"sort: name / pulls / stars / [updated]", "delta"},
		{"sort: [name] / pulls / stars / updated", "alpha"},
	} {
		s := h.expect(step.first, step.hint, "repositories(test)[4]")
		first := strings.Index(s, "│ test/"+step.first+" ")
		if first < 0 {
			t.Fatalf("missing first row %q:\n%s", step.first, s)
		}
		for _, other := range []string{"alpha", "bravo", "charlie", "delta"} {
			if other != step.first && strings.Index(s, "│ test/"+other+" ") < first {
				t.Fatalf("wrong row order for %q:\n%s", step.first, s)
			}
		}
		h.key("o")
	}
}

func TestNamespaceSortSkipsMissingMetadata(t *testing.T) {
	h := newHarness(t, ocitest.New(), Options{Namespace: "test", Lister: sortingTestLister{
		{Name: "test/alpha", Updated: time.Unix(100, 0)},
		{Name: "test/bravo", Updated: time.Unix(200, 0)},
	}})
	h.expect("initial", "sort: [name] / updated")
	h.key("o")
	h.expect("updated", "sort: name / [updated]")
	h.key("o")
	h.expect("back to name", "sort: [name] / updated")
}
