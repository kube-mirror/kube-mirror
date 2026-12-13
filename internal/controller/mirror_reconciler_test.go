package controller

import (
	"context"
	"strings"
	"testing"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/tools/events"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/event"
)

func TestParseSourceKey(t *testing.T) {
	tests := []struct {
		in     string
		want   types.NamespacedName
		wantOK bool
	}{
		{in: "infra/db-creds", want: types.NamespacedName{Namespace: "infra", Name: "db-creds"}, wantOK: true},
		{in: "", wantOK: false},
		{in: "db-creds", wantOK: false},
		{in: "/db-creds", wantOK: false},
		{in: "infra/", wantOK: false},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			got, ok := parseSourceKey(tt.in)
			if ok != tt.wantOK || got != tt.want {
				t.Errorf("parseSourceKey(%q) = %v, %t; want %v, %t", tt.in, got, ok, tt.want, tt.wantOK)
			}
		})
	}
}

func TestParseSourceKeyRoundTrip(t *testing.T) {
	src := &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: "db-creds"}}

	got, ok := parseSourceKey(sourceKey(src))
	if !ok || got != (types.NamespacedName{Namespace: "infra", Name: "db-creds"}) {
		t.Errorf("parseSourceKey(sourceKey(src)) = %v, %t", got, ok)
	}
}

func TestApplySource(t *testing.T) {
	r := NewSecretReconciler(nil, nil, nil)

	t.Run("marks the copy as managed and records its source", func(t *testing.T) {
		src := newSecret("infra", "db-creds", nil)
		dst := newSecret("app", "db-creds", nil)

		r.applySource(dst, src)

		if got := dst.Labels[LabelManagedBy]; got != ManagedByValue {
			t.Errorf("label %s = %q, want %q", LabelManagedBy, got, ManagedByValue)
		}
		if got := dst.Annotations[AnnotationSource]; got != "infra/db-creds" {
			t.Errorf("annotation %s = %q, want %q", AnnotationSource, got, "infra/db-creds")
		}
	})

	t.Run("keeps labels and annotations set by others", func(t *testing.T) {
		src := newSecret("infra", "db-creds", nil)
		dst := newSecret("app", "db-creds", nil)
		dst.Labels = map[string]string{"team": "payments"}
		dst.Annotations = map[string]string{"note": "keep"}

		r.applySource(dst, src)

		if dst.Labels["team"] != "payments" || dst.Annotations["note"] != "keep" {
			t.Errorf("foreign metadata was not kept: labels=%v annotations=%v", dst.Labels, dst.Annotations)
		}
	})

	t.Run("does not copy the source's own metadata", func(t *testing.T) {
		src := newSecret("infra", "db-creds", map[string]string{AnnotationTargetNamespaces: "app"})
		src.Labels = map[string]string{LabelEnabled: "true"}
		dst := newSecret("app", "db-creds", nil)

		r.applySource(dst, src)

		if _, ok := dst.Labels[LabelEnabled]; ok {
			t.Errorf("copy has label %s; a copy must never become a source", LabelEnabled)
		}
		if _, ok := dst.Annotations[AnnotationTargetNamespaces]; ok {
			t.Errorf("copy has annotation %s", AnnotationTargetNamespaces)
		}
	})

	t.Run("stamps the Retain policy", func(t *testing.T) {
		src := newSecret("infra", "db-creds", map[string]string{AnnotationDeletionPolicy: DeletionPolicyRetain})
		dst := newSecret("app", "db-creds", nil)

		r.applySource(dst, src)

		if got := dst.Annotations[AnnotationDeletionPolicy]; got != DeletionPolicyRetain {
			t.Errorf("annotation %s = %q, want %q", AnnotationDeletionPolicy, got, DeletionPolicyRetain)
		}
	})

	t.Run("removes the Retain policy when the source drops it", func(t *testing.T) {
		src := newSecret("infra", "db-creds", nil)
		dst := newSecret("app", "db-creds", map[string]string{AnnotationDeletionPolicy: DeletionPolicyRetain})

		r.applySource(dst, src)

		if _, ok := dst.Annotations[AnnotationDeletionPolicy]; ok {
			t.Errorf("annotation %s is still set", AnnotationDeletionPolicy)
		}
	})
}

type sourceOnlyClient struct {
	client.Client
	src *corev1.Secret
}

func (c sourceOnlyClient) Get(_ context.Context, _ client.ObjectKey, obj client.Object, _ ...client.GetOption) error {
	c.src.DeepCopyInto(obj.(*corev1.Secret))
	return nil
}

func TestReconcileSkipsServiceAccountToken(t *testing.T) {
	src := newSecret("infra", "sa-token", map[string]string{AnnotationTargetNamespaces: "app"})
	src.Type = corev1.SecretTypeServiceAccountToken
	rec := events.NewFakeRecorder(1)
	r := NewSecretReconciler(sourceOnlyClient{src: src}, nil, rec)

	res, err := r.Reconcile(context.Background(), ctrl.Request{NamespacedName: client.ObjectKeyFromObject(src)})
	if err != nil || !res.IsZero() {
		t.Errorf("Reconcile() = %v, %v; want no retry", res, err)
	}

	select {
	case got := <-rec.Events:
		if !strings.Contains(got, "SourceNotSupported") {
			t.Errorf("event = %q, want reason SourceNotSupported", got)
		}
	default:
		t.Error("no event recorded")
	}
}

func TestAcceptChanged(t *testing.T) {
	accepting := newNamespace(map[string]string{LabelAccept: "true"})
	plain := newNamespace(nil)

	updates := []struct {
		name     string
		old, new *corev1.Namespace
		want     bool
	}{
		{name: "label added", old: plain, new: accepting, want: true},
		{name: "label removed", old: accepting, new: plain, want: true},
		{name: "label value changed", old: accepting, new: newNamespace(map[string]string{LabelAccept: "false"}), want: true},
		{name: "other label changed", old: accepting, new: newNamespace(map[string]string{LabelAccept: "true", "team": "a"}), want: false},
		{name: "no labels", old: plain, new: plain, want: false},
	}
	for _, tt := range updates {
		t.Run("update/"+tt.name, func(t *testing.T) {
			if got := acceptChanged.Update(event.UpdateEvent{ObjectOld: tt.old, ObjectNew: tt.new}); got != tt.want {
				t.Errorf("Update() = %t, want %t", got, tt.want)
			}
		})
	}

	t.Run("create", func(t *testing.T) {
		if !acceptChanged.Create(event.CreateEvent{Object: plain}) {
			t.Error("Create() = false, want true")
		}
	})
	t.Run("delete", func(t *testing.T) {
		if acceptChanged.Delete(event.DeleteEvent{Object: accepting}) {
			t.Error("Delete() = true, want false")
		}
	})
}

func newSecret(namespace, name string, annotations map[string]string) *corev1.Secret {
	return &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Namespace: namespace, Name: name, Annotations: annotations}}
}

func newNamespace(labels map[string]string) *corev1.Namespace {
	return &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "app", Labels: labels}}
}
