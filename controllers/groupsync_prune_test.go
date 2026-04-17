package controllers

import (
	"testing"

	userv1 "github.com/openshift/api/user/v1"
	redhatcopv1alpha1 "github.com/redhat-cop/group-sync-operator/api/v1alpha1"
	"github.com/redhat-cop/group-sync-operator/pkg/syncer"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
)

type stubGroupSyncer struct {
	name  string
	prune bool
}

func (s stubGroupSyncer) GetProviderName() string { return s.name }
func (s stubGroupSyncer) GetPrune() bool          { return s.prune }
func (stubGroupSyncer) Init() bool               { return false }
func (stubGroupSyncer) Bind() error              { return nil }
func (stubGroupSyncer) Sync() ([]userv1.Group, error) {
	return nil, nil
}
func (stubGroupSyncer) Validate() error { return nil }

func (stubGroupSyncer) HasExplicitAllowlist() bool { return false }

func TestIsGroupFoundByName(t *testing.T) {
	synced := []userv1.Group{{ObjectMeta: metav1.ObjectMeta{Name: "team-a"}}}
	ocp := userv1.Group{ObjectMeta: metav1.ObjectMeta{Name: "team-a", UID: types.UID("abc")}}
	if !isGroupFound(ocp, synced) {
		t.Fatal("expected name match when UID unset on synced group")
	}
}

func TestRemovedPrunedProviders(t *testing.T) {
	last := []redhatcopv1alpha1.SyncedProviderStatus{
		{Name: "keep-me", Prune: true},
		{Name: "gone", Prune: true},
		{Name: "gone-no-prune", Prune: false},
	}
	current := map[string]struct{}{"keep-me": {}}
	got := removedPrunedProviders(last, current)
	if len(got) != 1 || got[0].Name != "gone" {
		t.Fatalf("expected single removed pruned provider 'gone', got %#v", got)
	}
}

func TestBuildLastSyncedProviders(t *testing.T) {
	mgr := syncer.GroupSyncMgr{
		GroupSyncers: []syncer.GroupSyncer{
			stubGroupSyncer{name: "a", prune: true},
			stubGroupSyncer{name: "b", prune: false},
		},
	}
	got := buildLastSyncedProviders(mgr)
	if len(got) != 2 || got[0].Name != "a" || !got[0].Prune || got[1].Name != "b" || got[1].Prune {
		t.Fatalf("unexpected %#v", got)
	}
}
