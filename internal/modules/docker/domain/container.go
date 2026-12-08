package domain

import (
	"cmp"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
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

// Container is a Docker container as shown on the dashboard.
type Container struct {
	ID      string
	Name    string
	Image   string
	State   string // running, exited, restarting, paused, created, dead
	Status  string // human readable, e.g. "Up 3 hours (healthy)"
	Project string // compose project, if any
	Created time.Time
	// Labels are the container labels (used by service discovery, #78).
	Labels map[string]string
	// Ports are the TCP ports the container exposes, and Addresses its IPs
	// in the Docker networks; the widget setup finds services by them (#590).
	Ports     []Port
	Addresses []string
}

// Port is an exposed TCP port; Public is 0 when it is not published on the
// host.
type Port struct {
	Private, Public int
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
	default:
		return HealthNone
	}
}

var exitCode = regexp.MustCompile(`^Exited \((-?\d+)\)`)

// ExitCode returns the exit code of an exited container from its status
// ("Exited (137) 2 hours ago"); ok is false when it has none.
func (c Container) ExitCode() (code int, ok bool) {
	m := exitCode.FindStringSubmatch(c.Status)
	if m == nil {
		return 0, false
	}
	code, err := strconv.Atoi(m[1])
	return code, err == nil
}

// Exit codes of a process ended by a stop signal (128 + signal number).
// "docker stop" ends a container with SIGTERM, and with SIGKILL when it
// does not react in time.
const (
	exitSIGKILL = 137
	exitSIGTERM = 143
)

// StoppedOnPurpose reports whether a stop signal ended the container and
// nothing brought it back.
func (c Container) StoppedOnPurpose() bool {
	code, ok := c.ExitCode()
	return c.State == "exited" && ok && (code == exitSIGKILL || code == exitSIGTERM)
}

// NeedsAttention reports whether the container failed: unhealthy,
// restarting, dead, or exited with an error. A one-off container that
// finished cleanly (Exited (0)) or one that was only created is no
// incident (#313), and neither is one that a stop signal ended and no
// restart policy brought back: it was stopped on purpose.
func (c Container) NeedsAttention() bool {
	switch c.State {
	case "running":
		return c.Health() == HealthUnhealthy
	case "restarting", "dead":
		return true
	case "exited":
		code, ok := c.ExitCode()
		return !ok || (code != 0 && !c.StoppedOnPurpose())
	}
	return false // created, paused, removing
}

// Summary counts containers by condition.
type Summary struct {
	Total, Running, Stopped, Unhealthy int
	// Failed counts the containers needing attention that do not run.
	Failed int
}

// Summarise counts the containers.
func Summarise(cs []Container) Summary {
	s := Summary{Total: len(cs)}
	for _, c := range cs {
		switch {
		case c.State == "running" && c.Health() == HealthUnhealthy:
			s.Running++
			s.Unhealthy++
		case c.State == "running":
			s.Running++
		default:
			s.Stopped++
			if c.NeedsAttention() {
				s.Failed++
			}
		}
	}
	return s
}

// SortForDisplay puts containers needing attention first, then the running
// ones, then the rest, each group by name.
func SortForDisplay(cs []Container) {
	slices.SortStableFunc(cs, func(a, b Container) int {
		return cmp.Or(cmp.Compare(a.displayRank(), b.displayRank()), strings.Compare(a.Name, b.Name))
	})
}

func (c Container) displayRank() int {
	switch {
	case c.NeedsAttention():
		return 0
	case c.State == "running":
		return 1
	}
	return 2
}
