package controller

import (
	"bytes"
	"maps"
	"testing"

	corev1 "k8s.io/api/core/v1"
)

func TestConfigMapAdapterCopyData(t *testing.T) {
	src := &corev1.ConfigMap{
		Data:       map[string]string{"LOG_LEVEL": "info"},
		BinaryData: map[string][]byte{"logo.png": {0x89, 0x50, 0x4e, 0x47}},
	}
	dst := &corev1.ConfigMap{}

	configMapAdapter{}.CopyData(dst, src)

	if !maps.Equal(dst.Data, src.Data) {
		t.Errorf("Data = %v, want %v", dst.Data, src.Data)
	}
	if !maps.EqualFunc(dst.BinaryData, src.BinaryData, bytes.Equal) {
		t.Errorf("BinaryData = %v, want %v", dst.BinaryData, src.BinaryData)
	}

	dst.Data["extra"] = "x"
	if _, ok := src.Data["extra"]; ok {
		t.Error("changing the copy's Data changed the source")
	}
}
