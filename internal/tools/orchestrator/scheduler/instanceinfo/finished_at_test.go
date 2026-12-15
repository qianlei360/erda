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

package instanceinfo

import (
	"testing"
	"time"
)

func TestEnsureFinishedAt(t *testing.T) {
	valid := time.Date(2019, time.October, 29, 19, 29, 1, 0, time.UTC)
	legacy := time.Date(2000, time.January, 1, 0, 0, 0, 0, time.UTC)
	zero := time.Time{}

	t.Run("nil instance is ignored", func(t *testing.T) {
		ensureFinishedAt(nil)
	})

	t.Run("non-Dead instance is unchanged", func(t *testing.T) {
		instance := &InstanceInfo{Phase: InstancePhaseHealthy}
		ensureFinishedAt(instance)
		if instance.FinishedAt != nil {
			t.Fatalf("non-Dead FinishedAt = %v, want nil", instance.FinishedAt)
		}
	})

	for _, tt := range []struct {
		name       string
		finishedAt *time.Time
	}{
		{name: "nil"},
		{name: "zero", finishedAt: &zero},
		{name: "legacy 2000 sentinel", finishedAt: &legacy},
	} {
		t.Run("Dead "+tt.name+" is filled", func(t *testing.T) {
			instance := &InstanceInfo{Phase: InstancePhaseDead, FinishedAt: tt.finishedAt}
			ensureFinishedAt(instance)

			if !isValidFinishedAt(instance.FinishedAt) {
				t.Fatalf("FinishedAt = %v, want a valid current timestamp", instance.FinishedAt)
			}
			if tt.finishedAt != nil && instance.FinishedAt.Equal(*tt.finishedAt) {
				t.Fatalf("FinishedAt was not replaced: %v", instance.FinishedAt)
			}
		})
	}

	t.Run("valid finished_at is preserved", func(t *testing.T) {
		instance := &InstanceInfo{Phase: InstancePhaseDead, FinishedAt: &valid}
		ensureFinishedAt(instance)
		if instance.FinishedAt != &valid || !instance.FinishedAt.Equal(valid) {
			t.Fatalf("FinishedAt = %v, want original %v", instance.FinishedAt, valid)
		}
	})
}
