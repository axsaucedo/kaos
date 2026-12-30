package controllers

import (
	"context"
	"testing"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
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

func TestLocalMemoryStoreOfAnEarlierVersionLosesItsRollingUpdate(t *testing.T) {
	t.Setenv("DEFAULT_MEMORY_SERVICE_IMAGE", "example/memory:test")
	ctx := context.Background()
	scheme := newTestScheme(t)
	store := newMemoryStore(kaosv1alpha1.MemoryStorageLocal)
	r := &MemoryStoreReconciler{Scheme: scheme}
	existing, err := r.constructDeployment(store, nil)
	if err != nil {
		t.Fatal(err)
	}
	existing.Spec.Strategy.Type = appsv1.RollingUpdateDeploymentStrategyType
	r.Client = fake.NewClientBuilder().WithScheme(scheme).WithObjects(existing).Build()
	if _, err := r.reconcileDeployment(ctx, store, nil); err != nil {
		t.Fatalf("reconcileDeployment: %v", err)
	}
	if err := r.Get(ctx, client.ObjectKeyFromObject(existing), existing); err != nil {
		t.Fatal(err)
	}
	if got := existing.Spec.Strategy.Type; got != appsv1.RecreateDeploymentStrategyType {
		t.Errorf("strategy = %q, want Recreate", got)
	}
}

// Kubernetes deletes a claim together with its owner, so a claim without one stays.
func TestNewMemoryClaimHasNoOwner(t *testing.T) {
	scheme := newTestScheme(t)
	store := newMemoryStore(kaosv1alpha1.MemoryStorageLocal)
	c := fake.NewClientBuilder().WithScheme(scheme).Build()
	r := &MemoryStoreReconciler{Client: c, Scheme: scheme}
	if err := r.reconcilePVC(context.Background(), store); err != nil {
		t.Fatalf("reconcilePVC: %v", err)
	}
	expectClaimWithoutOwner(t, c)
}

func TestMemoryClaimLosesItsOldOwnerWhileTheModelsAreMissing(t *testing.T) {
	ctx := context.Background()
	scheme := newTestScheme(t)
	for _, storage := range []kaosv1alpha1.MemoryStorageType{kaosv1alpha1.MemoryStorageLocal, kaosv1alpha1.MemoryStorageExternal} {
		t.Run(string(storage), func(t *testing.T) {
			store := newMemoryStore(storage)
			store.Status.Phase = "Ready"
			owned := &corev1.PersistentVolumeClaim{ObjectMeta: metav1.ObjectMeta{Namespace: "demo", Name: memoryStorePVCName("notes")}}
			if err := controllerutil.SetControllerReference(store, owned, scheme); err != nil {
				t.Fatal(err)
			}
			c := fake.NewClientBuilder().WithScheme(scheme).WithStatusSubresource(store).WithObjects(store, owned).Build()
			r := &MemoryStoreReconciler{Client: c, Scheme: scheme}
			if _, err := r.Reconcile(ctx, ctrl.Request{NamespacedName: client.ObjectKeyFromObject(store)}); err != nil {
				t.Fatalf("Reconcile: %v", err)
			}
			if err := c.Get(ctx, client.ObjectKeyFromObject(store), store); err != nil || store.Status.Phase != "Pending" {
				t.Fatalf("store isn't held back by the missing model: phase %q, error %v", store.Status.Phase, err)
			}
			expectClaimWithoutOwner(t, c)
		})
	}
}

func expectClaimWithoutOwner(t *testing.T, c client.Client) {
	t.Helper()
	claim := &corev1.PersistentVolumeClaim{}
	if err := c.Get(context.Background(), types.NamespacedName{Namespace: "demo", Name: memoryStorePVCName("notes")}, claim); err != nil {
		t.Fatalf("get claim: %v", err)
	}
	if len(claim.OwnerReferences) != 0 {
		t.Errorf("owner references = %+v, want none", claim.OwnerReferences)
	}
}
