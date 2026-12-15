// Copyright (c) 2021 Terminus, Inc.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package instanceinfosync

import (
	"testing"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/erda-project/erda/internal/tools/orchestrator/scheduler/instanceinfo"
)

func TestValidFinishedAtPtr(t *testing.T) {
	valid := time.Date(2026, time.December, 15, 10, 0, 0, 0, time.UTC)
	legacy := time.Date(2000, time.January, 1, 0, 0, 0, 0, time.UTC)
	zero := time.Time{}

	if got := validFinishedAtPtr(zero); got != nil {
		t.Fatalf("zero timestamp returned %v, want nil", got)
	}
	if got := validFinishedAtPtr(legacy); got != nil {
		t.Fatalf("legacy 2000 sentinel returned %v, want nil", got)
	}
	got := validFinishedAtPtr(valid)
	if got == nil || !got.Equal(valid) {
		t.Fatalf("valid timestamp returned %v, want %v", got, valid)
	}
}

func TestDeletionFinishedAt(t *testing.T) {
	valid := time.Date(2026, time.December, 15, 10, 0, 0, 0, time.UTC)

	if got := deletionFinishedAt(nil); got != nil {
		t.Fatalf("nil DeletionTimestamp returned %v, want nil", got)
	}
	if got := deletionFinishedAt(&metav1.Time{}); got != nil {
		t.Fatalf("zero DeletionTimestamp returned %v, want nil", got)
	}
	got := deletionFinishedAt(&metav1.Time{Time: valid})
	if got == nil || !got.Equal(valid) {
		t.Fatalf("valid DeletionTimestamp returned %v, want %v", got, valid)
	}
}

func TestUsableFinishedAt(t *testing.T) {
	valid := time.Date(2019, time.October, 29, 19, 29, 1, 0, time.UTC)
	legacy := time.Date(2000, time.January, 1, 0, 0, 0, 0, time.UTC)
	zero := time.Time{}

	if usableFinishedAt(nil) {
		t.Fatal("nil finished_at must not be usable")
	}
	if usableFinishedAt(&zero) {
		t.Fatal("zero finished_at must not be usable")
	}
	if usableFinishedAt(&legacy) {
		t.Fatal("legacy 2000 sentinel must not be usable")
	}
	if !usableFinishedAt(&valid) {
		t.Fatalf("%v must be usable", valid)
	}
}

func TestPreserveExistingFinishedAt(t *testing.T) {
	incoming := time.Date(2026, time.December, 15, 10, 0, 0, 0, time.UTC)
	existing := time.Date(2026, time.December, 14, 10, 0, 0, 0, time.UTC)
	legacy := time.Date(2000, time.January, 1, 0, 0, 0, 0, time.UTC)

	t.Run("no existing record is safe", func(t *testing.T) {
		instance := &instanceinfo.InstanceInfo{Phase: instanceinfo.InstancePhaseDead}
		preserveExistingFinishedAt(instance, nil)
		if instance.FinishedAt != nil {
			t.Fatalf("FinishedAt = %v, want nil", instance.FinishedAt)
		}
	})

	t.Run("non-Dead instance is unchanged", func(t *testing.T) {
		instance := &instanceinfo.InstanceInfo{Phase: instanceinfo.InstancePhaseHealthy}
		preserveExistingFinishedAt(instance, &instanceinfo.InstanceInfo{
			Phase:      instanceinfo.InstancePhaseDead,
			FinishedAt: &existing,
		})
		if instance.FinishedAt != nil {
			t.Fatalf("FinishedAt = %v, want nil", instance.FinishedAt)
		}
	})

	t.Run("incoming valid finish time wins", func(t *testing.T) {
		instance := &instanceinfo.InstanceInfo{
			Phase:      instanceinfo.InstancePhaseDead,
			FinishedAt: &incoming,
		}
		preserveExistingFinishedAt(instance, &instanceinfo.InstanceInfo{
			Phase:      instanceinfo.InstancePhaseDead,
			FinishedAt: &existing,
		})
		if instance.FinishedAt == nil || !instance.FinishedAt.Equal(incoming) {
			t.Fatalf("FinishedAt = %v, want incoming %v", instance.FinishedAt, incoming)
		}
	})

	for _, tt := range []struct {
		name       string
		finishedAt *time.Time
	}{
		{name: "missing"},
		{name: "legacy sentinel", finishedAt: &legacy},
	} {
		t.Run("existing valid finish time is preserved when incoming is "+tt.name, func(t *testing.T) {
			instance := &instanceinfo.InstanceInfo{
				Phase:      instanceinfo.InstancePhaseDead,
				FinishedAt: tt.finishedAt,
			}
			preserveExistingFinishedAt(instance, &instanceinfo.InstanceInfo{
				Phase:      instanceinfo.InstancePhaseDead,
				FinishedAt: &existing,
			})
			if instance.FinishedAt == nil || !instance.FinishedAt.Equal(existing) {
				t.Fatalf("FinishedAt = %v, want existing %v", instance.FinishedAt, existing)
			}
		})
	}
}
