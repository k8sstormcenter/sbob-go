package profile

import (
	"errors"
	"testing"
)

func TestSubjectFromLabelsReadsOnlyTheSubjectTypeLabel(t *testing.T) {
	cases := []struct {
		labels map[string]string
		want   Subject
	}{
		{nil, SubjectContainer},
		{map[string]string{SubjectTypeLabel: SubjectTypeHost}, SubjectHost},
		{map[string]string{SubjectTypeLabel: SubjectTypeContainer}, SubjectContainer},
		{map[string]string{SubjectTypeLabel: "node"}, SubjectContainer},
		{map[string]string{"kubescape.io/sbom-type": "node"}, SubjectContainer},
	}
	for _, c := range cases {
		if got := SubjectFromLabels(c.labels); got != c.want {
			t.Errorf("labels %v: subject %q, want %q", c.labels, got, c.want)
		}
	}
}

func TestWithSubjectTypeWritesTheSubjectValue(t *testing.T) {
	for _, s := range []Subject{SubjectContainer, SubjectHost} {
		got := WithSubjectType(map[string]string{"app": "web"}, s)
		if got[SubjectTypeLabel] != SubjectTypeValue(s) || got["app"] != "web" || len(got) != 2 {
			t.Errorf("subject %q: labels %v", s, got)
		}
		if SubjectFromLabels(got) != s {
			t.Errorf("subject %q does not survive its own label", s)
		}
	}
	if SubjectTypeValue(SubjectHost) != "host" || SubjectTypeValue(SubjectContainer) != "container" {
		t.Errorf("subject values %q %q", SubjectTypeValue(SubjectHost), SubjectTypeValue(SubjectContainer))
	}
}

func TestValidateRefusesASubjectLabelThatDiffersFromTheSubject(t *testing.T) {
	doc := func(s Subject, labels map[string]string) *RuntimeProfile {
		p := &RuntimeProfile{Kind: Kind, APIVersion: APIVersion, Subject: s}
		p.Metadata.Name = "p"
		p.Metadata.Labels = labels
		return p
	}
	labelErr := func(errs []error) bool {
		for _, err := range errs {
			var inv *Invalid
			if errors.As(err, &inv) && inv.Field == "metadata.labels["+SubjectTypeLabel+"]" {
				return true
			}
		}
		return false
	}
	cases := []struct {
		p       *RuntimeProfile
		refused bool
	}{
		{doc(SubjectHost, map[string]string{SubjectTypeLabel: SubjectTypeHost}), false},
		{doc(SubjectContainer, map[string]string{SubjectTypeLabel: SubjectTypeContainer}), false},
		{doc(SubjectHost, map[string]string{SubjectTypeLabel: SubjectTypeContainer}), true},
		{doc(SubjectHost, map[string]string{SubjectTypeLabel: "node"}), true},
		{doc(SubjectContainer, nil), true},
	}
	for i, c := range cases {
		if got := labelErr(Validate(c.p)); got != c.refused {
			t.Errorf("case %d: refused %v, want %v", i, got, c.refused)
		}
	}
}

func TestValidateRefusesAnotherGroup(t *testing.T) {
	cases := []struct {
		apiVersion string
		refused    bool
	}{
		{APIVersion, false},
		{Group + "/v2", false},
		{"spdx.softwarecomposition.kubescape.io/v1beta1", true},
		{Group, true},
		{Group + "/", true},
		{"", true},
		{"other.example/" + Version, true},
	}
	for _, c := range cases {
		p := &RuntimeProfile{Kind: Kind, APIVersion: c.apiVersion, Subject: SubjectContainer}
		p.Metadata.Name = "p"
		p.Metadata.Labels = map[string]string{SubjectTypeLabel: SubjectTypeContainer}
		refused := false
		for _, err := range Validate(p) {
			var inv *Invalid
			if errors.As(err, &inv) && inv.Field == "apiVersion" {
				refused = true
			}
		}
		if refused != c.refused {
			t.Errorf("apiVersion %q: refused %v, want %v", c.apiVersion, refused, c.refused)
		}
	}
}
