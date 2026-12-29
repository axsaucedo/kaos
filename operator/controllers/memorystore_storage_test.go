package controllers

import (
	"testing"

	appsv1 "k8s.io/api/apps/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	kaosv1alpha1 "github.com/axsaucedo/kaos/operator/api/v1alpha1"
)

func newMemoryStore(storage kaosv1alpha1.MemoryStorageType) *kaosv1alpha1.MemoryStore {
	return &kaosv1alpha1.MemoryStore{
		ObjectMeta: metav1.ObjectMeta{Namespace: "demo", Name: "notes", UID: "store-uid"},
		Spec:       kaosv1alpha1.MemoryStoreSpec{Storage: kaosv1alpha1.MemoryStorage{Type: storage}},
	}
}

func TestLocalMemoryStoreStopsTheOldPodBeforeItStartsTheNewOne(t *testing.T) {
	t.Setenv("DEFAULT_MEMORY_SERVICE_IMAGE", "example/memory:test")
	for storage, want := range map[kaosv1alpha1.MemoryStorageType]appsv1.DeploymentStrategyType{
		kaosv1alpha1.MemoryStorageLocal:    appsv1.RecreateDeploymentStrategyType,
		kaosv1alpha1.MemoryStorageExternal: "",
	} {
		deployment, err := (&MemoryStoreReconciler{}).constructDeployment(newMemoryStore(storage), nil)
		if err != nil {
			t.Fatalf("constructDeployment: %v", err)
		}
		if got := deployment.Spec.Strategy.Type; got != want {
			t.Errorf("%s store: strategy = %q, want %q", storage, got, want)
		}
	}
}
