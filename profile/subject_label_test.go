package profile

import (
	"encoding/json"
	"testing"
)

func legacyDoc(t *testing.T, labels map[string]string) []byte {
	t.Helper()
	doc := map[string]any{
		"apiVersion": LegacyAPIVersion,
		"kind":       LegacyKind,
		"metadata":   map[string]any{"name": "p", "namespace": "ns", "labels": labels},
		"spec":       map[string]any{},
	}
	b, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func labelsOf(t *testing.T, doc []byte) map[string]string {
	t.Helper()
	var out struct {
		Metadata struct {
			Labels map[string]string `json:"labels"`
		} `json:"metadata"`
	}
	if err := json.Unmarshal(doc, &out); err != nil {
		t.Fatal(err)
	}
	return out.Metadata.Labels
}

func TestFromLegacyReadsTheSubjectTypeLabelFirst(t *testing.T) {
	cases := []struct {
		labels map[string]string
		want   Subject
	}{
		{nil, SubjectContainer},
		{map[string]string{SubjectTypeLabel: SubjectTypeNode}, SubjectHost},
		{map[string]string{SubjectTypeLabel: SubjectTypeContainer}, SubjectContainer},
		{map[string]string{LegacySubjectTypeLabel: LegacySubjectTypeNode}, SubjectHost},
		{map[string]string{LegacySubjectTypeLabel: "container"}, SubjectContainer},
		{map[string]string{SubjectTypeLabel: SubjectTypeContainer, LegacySubjectTypeLabel: LegacySubjectTypeNode}, SubjectContainer},
		{map[string]string{SubjectTypeLabel: SubjectTypeNode, LegacySubjectTypeLabel: "container"}, SubjectHost},
		{map[string]string{SubjectTypeLabel: "host"}, SubjectHost},
	}
	for _, c := range cases {
		p, err := FromLegacy(legacyDoc(t, c.labels))
		if err != nil {
			t.Fatal(err)
		}
		if p.Subject != c.want {
			t.Errorf("labels %v: subject %q, want %q", c.labels, p.Subject, c.want)
		}
	}
}

func TestToLegacyWritesOnlyTheSubjectTypeLabel(t *testing.T) {
	cases := []struct {
		subject Subject
		labels  map[string]string
		want    string
	}{
		{SubjectHost, nil, SubjectTypeNode},
		{SubjectHost, map[string]string{"a": "b"}, SubjectTypeNode},
		{SubjectContainer, map[string]string{SubjectTypeLabel: SubjectTypeNode}, SubjectTypeContainer},
		{SubjectContainer, map[string]string{LegacySubjectTypeLabel: LegacySubjectTypeNode, "a": "b"}, SubjectTypeContainer},
	}
	for _, c := range cases {
		in := map[string]string{}
		for k, v := range c.labels {
			in[k] = v
		}
		p := &RuntimeProfile{Kind: Kind, APIVersion: APIVersion, Subject: c.subject}
		p.Metadata.Name = "p"
		p.Metadata.Labels = in
		doc, err := ToLegacy(p)
		if err != nil {
			t.Fatal(err)
		}
		got := labelsOf(t, doc)
		if got[SubjectTypeLabel] != c.want {
			t.Errorf("subject %q: %s=%q, want %q", c.subject, SubjectTypeLabel, got[SubjectTypeLabel], c.want)
		}
		if _, ok := got[LegacySubjectTypeLabel]; ok {
			t.Errorf("subject %q: legacy label %s still written", c.subject, LegacySubjectTypeLabel)
		}
		if c.labels["a"] != "" && got["a"] != "b" {
			t.Errorf("subject %q: other labels lost: %v", c.subject, got)
		}
		if len(in) != len(c.labels) || in[SubjectTypeLabel] != c.labels[SubjectTypeLabel] {
			t.Errorf("subject %q: input labels mutated: %v", c.subject, in)
		}
	}
}

func TestToLegacyLeavesAgreeingLabelsAlone(t *testing.T) {
	cases := []struct {
		subject Subject
		labels  map[string]string
	}{
		{SubjectContainer, nil},
		{SubjectContainer, map[string]string{"a": "b"}},
		{SubjectHost, map[string]string{LegacySubjectTypeLabel: LegacySubjectTypeNode}},
		{SubjectHost, map[string]string{SubjectTypeLabel: SubjectTypeNode}},
	}
	for _, c := range cases {
		p := &RuntimeProfile{Kind: Kind, APIVersion: APIVersion, Subject: c.subject}
		p.Metadata.Name = "p"
		p.Metadata.Labels = c.labels
		doc, err := ToLegacy(p)
		if err != nil {
			t.Fatal(err)
		}
		got := labelsOf(t, doc)
		if len(got) != len(c.labels) {
			t.Errorf("subject %q labels %v: written as %v", c.subject, c.labels, got)
		}
		for k, v := range c.labels {
			if got[k] != v {
				t.Errorf("subject %q labels %v: written as %v", c.subject, c.labels, got)
			}
		}
	}
}

func TestSubjectSurvivesTheLegacyRoundTrip(t *testing.T) {
	for _, s := range []Subject{SubjectHost, SubjectContainer} {
		p := &RuntimeProfile{Kind: Kind, APIVersion: APIVersion, Subject: s}
		p.Metadata.Name = "p"
		doc, err := ToLegacy(p)
		if err != nil {
			t.Fatal(err)
		}
		back, err := FromLegacy(doc)
		if err != nil {
			t.Fatal(err)
		}
		if back.Subject != s {
			t.Errorf("subject %q came back as %q", s, back.Subject)
		}
	}
}
