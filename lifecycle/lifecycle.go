package lifecycle

import (
	"errors"
	"strings"
	"time"

	"github.com/k8sstormcenter/sbob-go/match"
	"github.com/k8sstormcenter/sbob-go/profile"
)

type State string

const (
	Init     State = "init"
	Starting State = "starting"
	Running  State = "running"
)

const ScopeContainer = "container"

var (
	ErrWhenInSection = errors.New("when in a per-container section")
	ErrWhenOnRuntime = errors.New("when on a fragment of class runtime")
	ErrNoCap         = errors.New("until without capSeconds")
	ErrUntilWithWhen = errors.New("until on a fragment that carries when")
	ErrWhenOnHost    = errors.New("when on a host document")
)

func Applies(when []profile.LifecycleCondition, state State) bool {
	for _, c := range when {
		if c.Scope != ScopeContainer || State(c.State) != state {
			return false
		}
	}
	return true
}

func Select(fragments []*profile.RuntimeProfile, classes []string, state State) ([]*profile.RuntimeProfile, []string) {
	var out []*profile.RuntimeProfile
	var outClasses []string
	for i, f := range fragments {
		if f == nil || !Applies(f.Spec.When, state) {
			continue
		}
		out = append(out, f)
		if i < len(classes) {
			outClasses = append(outClasses, classes[i])
		}
	}
	return out, outClasses
}

func Unconditioned(fragments []*profile.RuntimeProfile, classes []string) ([]*profile.RuntimeProfile, []string) {
	var out []*profile.RuntimeProfile
	var outClasses []string
	for i, f := range fragments {
		if f == nil || len(f.Spec.When) > 0 {
			continue
		}
		out = append(out, f)
		if i < len(classes) {
			outClasses = append(outClasses, classes[i])
		}
	}
	return out, outClasses
}

func Validate(f *profile.RuntimeProfile, class string) error {
	if f == nil {
		return nil
	}
	if len(f.Spec.When) > 0 && class == "runtime" {
		return ErrWhenOnRuntime
	}
	if len(f.Spec.When) > 0 && f.Subject == profile.SubjectHost {
		return ErrWhenOnHost
	}
	if len(f.Spec.When) > 0 && carriesUntil(f) {
		return ErrUntilWithWhen
	}
	for _, group := range [][]profile.Container{f.Spec.Containers, f.Spec.InitContainers, f.Spec.EphemeralContainers} {
		for i := range group {
			if _, ok := group[i].Extra["when"]; ok {
				return ErrWhenInSection
			}
			if u := group[i].Until; u != nil && (u.CapSeconds == nil || *u.CapSeconds <= 0) {
				return ErrNoCap
			}
		}
	}
	if u := f.Spec.Until; u != nil && (u.CapSeconds == nil || *u.CapSeconds <= 0) {
		return ErrNoCap
	}
	return nil
}

type Kind int

const (
	Exec Kind = iota + 1
	Inbound
)

type Observation struct {
	At           time.Duration
	Kind         Kind
	Path         string
	FirstOrChild bool
	Protocol     string
	Port         int32
}

type Container struct {
	Init       bool
	Start      time.Duration
	Unreadable bool
}

func End(c Container, until *profile.LifecycleUntil, observations []Observation) (time.Duration, bool) {
	if c.Init || c.Unreadable || until == nil || until.CapSeconds == nil || *until.CapSeconds <= 0 {
		return c.Start, false
	}
	end := c.Start + time.Duration(*until.CapSeconds)*time.Second
	for _, o := range observations {
		if o.At < c.Start || o.At >= end || !Marks(until, o) {
			continue
		}
		end = o.At
	}
	return end, true
}

func Decide(c Container, until *profile.LifecycleUntil, observations []Observation, now time.Duration) State {
	if c.Init {
		return Init
	}
	end, ok := End(c, until, observations)
	if !ok || now >= end {
		return Running
	}
	return Starting
}

func Marks(until *profile.LifecycleUntil, o Observation) bool {
	if until == nil {
		return false
	}
	switch o.Kind {
	case Exec:
		return o.FirstOrChild && until.Exec != "" && o.Path != "" && (o.Path == until.Exec || match.CompareDynamic(until.Exec, o.Path))
	case Inbound:
		for _, p := range until.Serve {
			if p.Port != nil && *p.Port == o.Port && (p.Protocol == "" || strings.EqualFold(p.Protocol, o.Protocol)) {
				return true
			}
		}
	}
	return false
}

func carriesUntil(f *profile.RuntimeProfile) bool {
	if f.Spec.Until != nil {
		return true
	}
	for _, group := range [][]profile.Container{f.Spec.Containers, f.Spec.InitContainers, f.Spec.EphemeralContainers} {
		for i := range group {
			if group[i].Until != nil {
				return true
			}
		}
	}
	return false
}
