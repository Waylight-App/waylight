package domain

import (
	"cmp"
	"regexp"
	"slices"
	"strings"
)

// Limits of the module.
const (
	// MaxSources bounds the Portainers one widget asks.
	MaxSources = 10
	// MaxEnvironments bounds the environments read per Portainer, since the
	// containers of each take a request of their own.
	MaxEnvironments = 20
	// MaxContainers bounds the containers listed per environment; the counts
	// include the others.
	MaxContainers = 50
)

// Health of a container as reported by its health check.
type Health string

// Health values.
const (
	HealthNone      Health = "none"
	HealthHealthy   Health = "healthy"
	HealthUnhealthy Health = "unhealthy"
	HealthStarting  Health = "starting"
)

// Container states of the Docker API the rules look at.
const (
	stateRunning    = "running"
	stateRestarting = "restarting"
	stateDead       = "dead"
	stateExited     = "exited"
)

// Container is a Docker container of an environment.
type Container struct {
	Name string
	// State is the Docker state, such as running or exited.
	State string
	// Status is the text of Docker, such as "Up 3 hours (healthy)".
	Status string
}

// Health derives the health check state from the status text.
func (c Container) Health() Health {
	switch {
	case strings.Contains(c.Status, "(healthy)"):
		return HealthHealthy
	case strings.Contains(c.Status, "(unhealthy)"):
		return HealthUnhealthy
	case strings.Contains(c.Status, "(health: starting)"):
		return HealthStarting
	}
	return HealthNone
}

// cleanExit matches an exit without an error, or one by SIGKILL or SIGTERM
// (137, 143), which is how "docker stop" ends a container.
var cleanExit = regexp.MustCompile(`^Exited \((0|137|143)\)`)

// NeedsAttention reports whether the container failed, by the same rules as
// the Docker widget: unhealthy, restarting, dead, or exited with an error.
func (c Container) NeedsAttention() bool {
	switch c.State {
	case stateRunning:
		return c.Health() == HealthUnhealthy
	case stateRestarting, stateDead:
		return true
	case stateExited:
		return !cleanExit.MatchString(c.Status)
	}
	return false
}

func (c Container) rank() int {
	switch {
	case c.NeedsAttention():
		return 0
	case c.State == stateRunning:
		return 1
	}
	return 2
}

// State is what is known about an environment.
type State string

// States, in the order environments are listed.
const (
	// StateDown is an environment Portainer cannot reach.
	StateDown State = "down"
	// StateUnreadable is an environment whose containers were not read.
	StateUnreadable State = "unreadable"
	StateOK         State = "ok"
	// StateNoData is an edge environment Portainer has no snapshot of yet.
	StateNoData State = "nodata"
	// StateUnsupported is an environment without containers to read, such as
	// Kubernetes.
	StateUnsupported State = "unsupported"
)

var stateOrder = []State{StateDown, StateUnreadable, StateOK, StateNoData, StateUnsupported}

// Counts sums up the containers of an environment. Stopped counts every one
// that does not run.
type Counts struct {
	Running, Stopped, Unhealthy int
}

// Environment is a host or cluster managed by Portainer.
type Environment struct {
	Source string
	Name   string
	State  State
	// CountsOnly marks an edge environment, whose containers are known from
	// the last snapshot of Portainer only.
	CountsOnly bool
	Counts     Counts
	// Problems counts the containers needing attention, listed or not.
	Problems int
	// Containers lists at most MaxContainers, troubled ones first.
	Containers []Container
	// Err is why the containers of an unreadable environment were not read.
	Err error
}

// WithContainers returns e as read, with its containers counted and cut to
// what is listed.
func (e Environment) WithContainers(all []Container) Environment {
	slices.SortStableFunc(all, func(a, b Container) int {
		return cmp.Or(cmp.Compare(a.rank(), b.rank()), strings.Compare(a.Name, b.Name))
	})
	e.State, e.Counts, e.Problems = StateOK, Counts{}, 0
	for _, c := range all {
		if c.State == stateRunning {
			e.Counts.Running++
		} else {
			e.Counts.Stopped++
		}
		if c.State == stateRunning && c.Health() == HealthUnhealthy {
			e.Counts.Unhealthy++
		}
		if c.NeedsAttention() {
			e.Problems++
		}
	}
	e.Containers = slices.Clone(all[:min(len(all), MaxContainers)])
	return e
}

// WithCounts returns e with the counts of a snapshot.
func (e Environment) WithCounts(c Counts) Environment {
	e.State, e.CountsOnly, e.Counts, e.Problems = StateOK, true, c, c.Unhealthy
	return e
}

// Snapshot is what one Portainer reports.
type Snapshot struct {
	Environments []Environment
	// Omitted counts the environments beyond MaxEnvironments.
	Omitted int
}

// SourceStatus summarises one Portainer.
type SourceStatus struct {
	Name string
	// Err is why it could not be read, nil when it answered.
	Err error
}

// Overview merges what all asked Portainers report.
type Overview struct {
	Sources []SourceStatus
	// Environments lists the ones needing a look first.
	Environments []Environment
	Omitted      int
}

// Merge combines the snapshots in source order; errs[i] is why source i did
// not answer. The snapshots are not changed.
func Merge(sources []Source, snaps []Snapshot, errs []error) Overview {
	var o Overview
	for i, s := range sources {
		o.Sources = append(o.Sources, SourceStatus{Name: s.Name, Err: errs[i]})
		o.Environments = append(o.Environments, snaps[i].Environments...)
		o.Omitted += snaps[i].Omitted
	}
	rank := func(e Environment) int { return slices.Index(stateOrder, e.State) }
	slices.SortStableFunc(o.Environments, func(a, b Environment) int {
		// Among the readable ones, those with problems come first.
		return cmp.Or(cmp.Compare(rank(a), rank(b)), cmp.Compare(min(b.Problems, 1), min(a.Problems, 1)))
	})
	return o
}
