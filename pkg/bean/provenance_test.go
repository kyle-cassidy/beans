package bean

import (
	"reflect"
	"strings"
	"testing"
)

func TestUnknownProvenanceSurvivesWorkflowUpdate(t *testing.T) {
	b, err := Parse(strings.NewReader(`---
title: Governed work
status: todo
type: task
id: sample-1234
generated: {by: "agent:test", at: "2026-09-04T10:00:00Z"}
verified: [{by: "human:reviewer", at: "2026-09-04T11:00:00Z"}]
delta: {authored_by: ["agent:test"], scope: {program: tonnage}}
links: [{rel: references, to: rule-1}]
custom_future_key: {nested: [false, 3, value]}
---

Evidence remains here.
`))
	if err != nil {
		t.Fatal(err)
	}
	original := b.Extra
	b.Status = "in-progress"
	encoded, err := b.Render()
	if err != nil {
		t.Fatal(err)
	}
	got, err := Parse(strings.NewReader(string(encoded)))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(original, got.Extra) {
		t.Fatalf("provenance changed: %#v", got.Extra)
	}
	if got.Status != "in-progress" || got.Body != b.Body {
		t.Fatal("workflow/body changed unexpectedly")
	}
}
