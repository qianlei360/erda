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

	"github.com/erda-project/erda/internal/tools/orchestrator/scheduler/instanceinfo"
	"github.com/erda-project/erda/pkg/database/dbengine"
)

func timePtr(t time.Time) *time.Time { return &t }

func TestResolveFinishedAt(t *testing.T) {
	valid := time.Date(2026, time.December, 15, 10, 0, 0, 0, time.UTC)
	updated := time.Date(2026, time.December, 15, 9, 30, 0, 0, time.UTC)
	legacySentinel := time.Date(2000, time.January, 1, 0, 0, 0, 0, time.UTC)
	zero := time.Time{}

	tests := []struct {
		name     string
		instance instanceinfo.InstanceInfo
		want     *time.Time
	}{
		{
			name: "keeps valid finished_at",
			instance: instanceinfo.InstanceInfo{
				Phase:      instanceinfo.InstancePhaseDead,
				FinishedAt: timePtr(valid),
				BaseModel:  dbengine.BaseModel{UpdatedAt: updated},
			},
			want: &valid,
		},
		{
			name: "Dead with nil finished_at uses updated_at",
			instance: instanceinfo.InstanceInfo{
				Phase:     instanceinfo.InstancePhaseDead,
				BaseModel: dbengine.BaseModel{UpdatedAt: updated},
			},
			want: &updated,
		},
		{
			name: "Dead with zero finished_at uses updated_at",
			instance: instanceinfo.InstanceInfo{
				Phase:      instanceinfo.InstancePhaseDead,
				FinishedAt: &zero,
				BaseModel:  dbengine.BaseModel{UpdatedAt: updated},
			},
			want: &updated,
		},
		{
			name: "Dead with legacy 2000 sentinel uses updated_at",
			instance: instanceinfo.InstanceInfo{
				Phase:      instanceinfo.InstancePhaseDead,
				FinishedAt: &legacySentinel,
				BaseModel:  dbengine.BaseModel{UpdatedAt: updated},
			},
			want: &updated,
		},
		{
			name: "non-Dead does not use fallback",
			instance: instanceinfo.InstanceInfo{
				Phase:     instanceinfo.InstancePhaseHealthy,
				BaseModel: dbengine.BaseModel{UpdatedAt: updated},
			},
			want: nil,
		},
		{
			name: "invalid updated_at does not produce fallback",
			instance: instanceinfo.InstanceInfo{
				Phase:     instanceinfo.InstancePhaseDead,
				BaseModel: dbengine.BaseModel{UpdatedAt: legacySentinel},
			},
			want: nil,
		},
		{
			name: "zero updated_at does not produce fallback",
			instance: instanceinfo.InstanceInfo{
				Phase: instanceinfo.InstancePhaseDead,
			},
			want: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := resolveFinishedAt(tt.instance)
			if tt.want == nil {
				if got != nil {
					t.Fatalf("resolveFinishedAt() = %v, want nil", got)
				}
				return
			}
			if got == nil || !got.Equal(*tt.want) {
				t.Fatalf("resolveFinishedAt() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestIsValidFinishedAt(t *testing.T) {
	valid := time.Date(2019, time.October, 29, 19, 29, 1, 0, time.UTC)
	legacy := time.Date(2000, time.January, 1, 0, 0, 0, 0, time.UTC)
	zero := time.Time{}

	if isValidFinishedAt(nil) {
		t.Fatal("nil finished_at must be invalid")
	}
	if isValidFinishedAt(&zero) {
		t.Fatal("zero finished_at must be invalid")
	}
	if isValidFinishedAt(&legacy) {
		t.Fatal("legacy 2000 sentinel must be invalid")
	}
	if !isValidFinishedAt(&valid) {
		t.Fatalf("%v must be valid", valid)
	}
}
