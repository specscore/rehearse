package testscenario

import (
	jsonv1 "encoding/json"
	"strings"
	"testing"
	"time"
)

func TestFormatResultJSONLegacyCompatibility(t *testing.T) {
	special := "<script>&\u2028\u2029\xff"
	tests := []struct {
		name   string
		input  ScenarioResult
		legacy jsonResult
	}{
		{
			name:   "empty failure",
			legacy: jsonResult{Result: "failed"},
		},
		{
			name:   "empty success",
			input:  ScenarioResult{ScenarioTitle: "empty", Passed: true},
			legacy: jsonResult{Scenario: jsonScenario{Name: "empty"}, Result: "passed"},
		},
		{
			name: "mixed steps and special text",
			input: ScenarioResult{
				ScenarioTitle: special,
				Duration:      1250 * time.Millisecond,
				StepResults: []StepResult{
					{StepName: "zero", Passed: true},
					{
						StepName: special, Stdout: special, Stderr: special,
						ExitCode: 2, Duration: 250 * time.Millisecond,
						ACResults: []ACResult{
							{FeaturePath: "feature", ACSlug: "pass", Passed: true},
							{FeaturePath: special, ACSlug: "fail", Error: special},
						},
					},
				},
			},
			legacy: jsonResult{
				Scenario: jsonScenario{Name: special}, Result: "failed", Duration: 1.25,
				Steps: []jsonStep{
					{Name: "zero", Status: "passed"},
					{
						Name: special, Status: "failed", Stdout: special, Stderr: special,
						ExitCode: 2, Duration: 0.25,
						ACs: []jsonAC{
							{Feature: "feature", Slug: "pass", Status: "passed"},
							{Feature: special, Slug: "fail", Status: "failed", Error: special},
						},
					},
				},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			legacy, err := jsonv1.MarshalIndent(tt.legacy, "", "  ")
			if err != nil {
				t.Fatal(err)
			}
			want := string(legacy) + "\n"
			got := FormatResultJSON(tt.input)
			if got != want {
				t.Fatalf("JSON output changed\ngot:  %q\nwant: %q", got, want)
			}
			if len(tt.input.StepResults) == 0 && !strings.Contains(got, `"steps": null`) {
				t.Fatalf("empty results must retain null steps: %s", got)
			}
		})
	}
}
