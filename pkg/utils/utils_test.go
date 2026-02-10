/*
Copyright 2024 IBM Corporation.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package utils

import (
	"testing"

	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

// podTemplateSpecObj returns an unstructured object with a PodTemplateSpec at spec.template
// (e.g., Deployment-style: spec.template.metadata + spec.template.spec.containers)
func podTemplateSpecObj() *unstructured.Unstructured {
	return &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "apps/v1",
			"kind":       "Deployment",
			"metadata":   map[string]interface{}{"name": "test-deploy"},
			"spec": map[string]interface{}{
				"replicas": int64(1),
				"template": map[string]interface{}{
					"metadata": map[string]interface{}{
						"labels": map[string]interface{}{"app": "test"},
					},
					"spec": map[string]interface{}{
						"containers": []interface{}{
							map[string]interface{}{
								"name":  "main",
								"image": "busybox:latest",
								"resources": map[string]interface{}{
									"requests": map[string]interface{}{
										"cpu": "100m",
									},
								},
							},
						},
					},
				},
			},
		},
	}
}

// rawPodSpecObj returns an unstructured object with a raw PodSpec at spec.template
// (e.g., LLMInferenceService-style: spec.template.containers directly)
func rawPodSpecObj() *unstructured.Unstructured {
	return &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "serving.example.io/v1alpha1",
			"kind":       "CustomInferenceService",
			"metadata":   map[string]interface{}{"name": "test-inference"},
			"spec": map[string]interface{}{
				"replicas": int64(1),
				"template": map[string]interface{}{
					"containers": []interface{}{
						map[string]interface{}{
							"name":  "model-server",
							"image": "model:latest",
							"resources": map[string]interface{}{
								"requests": map[string]interface{}{
									"cpu":    "1",
									"memory": "2Gi",
								},
							},
						},
					},
				},
				"worker": map[string]interface{}{
					"containers": []interface{}{
						map[string]interface{}{
							"name":  "worker",
							"image": "worker:latest",
							"resources": map[string]interface{}{
								"requests": map[string]interface{}{
									"cpu":    "2",
									"memory": "4Gi",
								},
							},
						},
					},
				},
			},
		},
	}
}

func TestIsPodSpecPath(t *testing.T) {
	tests := []struct {
		name     string
		obj      *unstructured.Unstructured
		path     string
		expected bool
	}{
		{
			name:     "PodTemplateSpec path returns false",
			obj:      podTemplateSpecObj(),
			path:     "template.spec.template",
			expected: false,
		},
		{
			name:     "Raw PodSpec at spec.template returns true",
			obj:      rawPodSpecObj(),
			path:     "template.spec.template",
			expected: true,
		},
		{
			name:     "Raw PodSpec at spec.worker returns true",
			obj:      rawPodSpecObj(),
			path:     "template.spec.worker",
			expected: true,
		},
		{
			name:     "Invalid path returns false",
			obj:      rawPodSpecObj(),
			path:     "template.spec.nonexistent",
			expected: false,
		},
		{
			name:     "Pod (has spec at top level) returns false",
			obj:      podObj(),
			path:     "template",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IsPodSpecPath(tt.obj, tt.path)
			if result != tt.expected {
				t.Errorf("IsPodSpecPath() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestGetPodTemplateSpec_PodTemplateSpec(t *testing.T) {
	obj := podTemplateSpecObj()
	pts, err := GetPodTemplateSpec(obj, "template.spec.template")
	if err != nil {
		t.Fatalf("GetPodTemplateSpec() error = %v", err)
	}
	if len(pts.Spec.Containers) != 1 {
		t.Fatalf("expected 1 container, got %d", len(pts.Spec.Containers))
	}
	if pts.Spec.Containers[0].Name != "main" {
		t.Errorf("container name = %v, want main", pts.Spec.Containers[0].Name)
	}
	if pts.Labels["app"] != "test" {
		t.Errorf("label 'app' = %v, want 'test'", pts.Labels["app"])
	}
}

func TestGetPodTemplateSpec_RawPodSpec(t *testing.T) {
	obj := rawPodSpecObj()

	// Test spec.template (raw PodSpec)
	pts, err := GetPodTemplateSpec(obj, "template.spec.template")
	if err != nil {
		t.Fatalf("GetPodTemplateSpec() error = %v", err)
	}
	if len(pts.Spec.Containers) != 1 {
		t.Fatalf("expected 1 container, got %d", len(pts.Spec.Containers))
	}
	if pts.Spec.Containers[0].Name != "model-server" {
		t.Errorf("container name = %v, want model-server", pts.Spec.Containers[0].Name)
	}
	// Raw PodSpec has no metadata, so labels should be empty
	if len(pts.Labels) != 0 {
		t.Errorf("expected no labels for raw PodSpec, got %v", pts.Labels)
	}

	// Test spec.worker (raw PodSpec)
	pts, err = GetPodTemplateSpec(obj, "template.spec.worker")
	if err != nil {
		t.Fatalf("GetPodTemplateSpec() for worker error = %v", err)
	}
	if len(pts.Spec.Containers) != 1 {
		t.Fatalf("expected 1 container in worker, got %d", len(pts.Spec.Containers))
	}
	if pts.Spec.Containers[0].Name != "worker" {
		t.Errorf("worker container name = %v, want worker", pts.Spec.Containers[0].Name)
	}
}

func TestGetPodTemplateSpec_InvalidPath(t *testing.T) {
	obj := rawPodSpecObj()

	// Path that resolves to neither PodTemplateSpec nor PodSpec
	_, err := GetPodTemplateSpec(obj, "template.spec")
	if err == nil {
		t.Fatal("expected error for path resolving to neither PodTemplateSpec nor PodSpec")
	}
}

// podObj returns an unstructured Pod object (spec is directly under template)
func podObj() *unstructured.Unstructured {
	return &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "v1",
			"kind":       "Pod",
			"metadata":   map[string]interface{}{"name": "test-pod"},
			"spec": map[string]interface{}{
				"restartPolicy": "Never",
				"containers": []interface{}{
					map[string]interface{}{
						"name":  "main",
						"image": "busybox:latest",
						"resources": map[string]interface{}{
							"requests": map[string]interface{}{
								"cpu": "100m",
							},
						},
					},
				},
			},
		},
	}
}

func TestGetPodTemplateSpec_Pod(t *testing.T) {
	// A Pod's path is "template" which resolves to the entire Pod object.
	// Pod has spec.containers, so it's a PodTemplateSpec shape (has "spec" sub-field).
	obj := podObj()
	pts, err := GetPodTemplateSpec(obj, "template")
	if err != nil {
		t.Fatalf("GetPodTemplateSpec() for Pod error = %v", err)
	}
	if len(pts.Spec.Containers) != 1 {
		t.Fatalf("expected 1 container, got %d", len(pts.Spec.Containers))
	}
	if pts.Spec.Containers[0].Name != "main" {
		t.Errorf("container name = %v, want main", pts.Spec.Containers[0].Name)
	}
}
