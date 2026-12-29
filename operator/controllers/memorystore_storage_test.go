package controllers

import (
	"context"
	"testing"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"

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

// Kubernetes deletes a claim together with its owner, so a claim without one stays.
func TestMemoryClaimHasNoOwnerThatTakesItAlong(t *testing.T) {
	ctx := context.Background()
	scheme := newTestScheme(t)
	store := newMemoryStore(kaosv1alpha1.MemoryStorageLocal)
	owned := &corev1.PersistentVolumeClaim{ObjectMeta: metav1.ObjectMeta{Namespace: "demo", Name: memoryStorePVCName("notes")}}
	if err := controllerutil.SetControllerReference(store, owned, scheme); err != nil {
		t.Fatal(err)
	}
	for name, before := range map[string][]client.Object{"new claim": nil, "claim of an earlier version": {owned}} {
		t.Run(name, func(t *testing.T) {
			c := fake.NewClientBuilder().WithScheme(scheme).WithObjects(before...).Build()
			r := &MemoryStoreReconciler{Client: c, Scheme: scheme}
			if err := r.reconcilePVC(ctx, store); err != nil {
				t.Fatalf("reconcilePVC: %v", err)
			}
			claim := &corev1.PersistentVolumeClaim{}
			if err := c.Get(ctx, types.NamespacedName{Namespace: "demo", Name: memoryStorePVCName("notes")}, claim); err != nil {
				t.Fatalf("get claim: %v", err)
			}
			if len(claim.OwnerReferences) != 0 {
				t.Errorf("owner references = %+v, want none", claim.OwnerReferences)
			}
		})
	}
}
