package controller

import (
	"slices"
	"testing"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestTargetNamespaces(t *testing.T) {
	tests := []struct {
		name       string
		annotation *string
		want       []string
	}{
		{name: "no annotation", annotation: nil, want: nil},
		{name: "empty", annotation: ptr(""), want: nil},
		{name: "single", annotation: ptr("app"), want: []string{"app"}},
		{name: "multiple", annotation: ptr("app,staging"), want: []string{"app", "staging"}},
		{name: "whitespace is trimmed", annotation: ptr(" app , staging "), want: []string{"app", "staging"}},
		{name: "empty entries are skipped", annotation: ptr("app,,staging,"), want: []string{"app", "staging"}},
		{name: "own namespace is skipped", annotation: ptr("infra,app"), want: []string{"app"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			obj := &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: "db-creds"}}
			if tt.annotation != nil {
				obj.Annotations = map[string]string{AnnotationTargetNamespaces: *tt.annotation}
			}

			if got := targetNamespaces(obj); !slices.Equal(got, tt.want) {
				t.Errorf("targetNamespaces() = %q, want %q", got, tt.want)
			}
		})
	}
}

func ptr(s string) *string { return &s }
