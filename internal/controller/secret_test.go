package controller

import (
	"bytes"
	"maps"
	"testing"

	corev1 "k8s.io/api/core/v1"
)

func TestSecretAdapterCopyData(t *testing.T) {
	src := &corev1.Secret{
		Type: corev1.SecretTypeTLS,
		Data: map[string][]byte{"tls.crt": []byte("cert"), "keystore.p12": {0x00, 0xff, 0x10}},
	}
	dst := &corev1.Secret{}

	secretAdapter{}.CopyData(dst, src)

	if dst.Type != src.Type {
		t.Errorf("Type = %q, want %q", dst.Type, src.Type)
	}
	if !maps.EqualFunc(dst.Data, src.Data, bytes.Equal) {
		t.Errorf("Data = %v, want %v", dst.Data, src.Data)
	}

	dst.Data["extra"] = []byte("x")
	if _, ok := src.Data["extra"]; ok {
		t.Error("changing the copy's Data changed the source")
	}
}

func TestSecretAdapterCanMirror(t *testing.T) {
	tests := []struct {
		secretType corev1.SecretType
		want       bool
	}{
		{secretType: corev1.SecretTypeOpaque, want: true},
		{secretType: corev1.SecretTypeTLS, want: true},
		{secretType: corev1.SecretTypeDockerConfigJson, want: true},
		{secretType: corev1.SecretTypeServiceAccountToken, want: false},
	}
	for _, tt := range tests {
		t.Run(string(tt.secretType), func(t *testing.T) {
			ok, reason := secretAdapter{}.CanMirror(&corev1.Secret{Type: tt.secretType})
			if ok != tt.want {
				t.Errorf("CanMirror() = %t, want %t", ok, tt.want)
			}
			if !ok && reason == "" {
				t.Error("CanMirror() returned false without a reason")
			}
		})
	}
}

func TestSecretAdapterCanUpdate(t *testing.T) {
	tests := []struct {
		name     string
		dst, src corev1.SecretType
		want     bool
	}{
		{name: "same type", dst: corev1.SecretTypeOpaque, src: corev1.SecretTypeOpaque, want: true},
		{name: "type changed", dst: corev1.SecretTypeOpaque, src: corev1.SecretTypeTLS, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ok, reason := secretAdapter{}.CanUpdate(&corev1.Secret{Type: tt.dst}, &corev1.Secret{Type: tt.src})
			if ok != tt.want {
				t.Errorf("CanUpdate() = %t, want %t", ok, tt.want)
			}
			if !ok && reason == "" {
				t.Error("CanUpdate() returned false without a reason")
			}
		})
	}
}
