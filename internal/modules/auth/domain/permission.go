package domain

import (
	"slices"
	"strings"
)

// guestSelfService are the auth endpoints a guest may use for its own
// account (password, two-factor, sessions, logout, linked sign-ins) with any
// method.
var guestSelfService = []string{"/api/auth/logout", "/api/auth/password", "/api/auth/totp", "/api/auth/sessions", "/api/auth/app-sessions", "/api/auth/passkeys", "/api/auth/my-groups", "/api/auth/email", "/api/auth/identities", "/api/auth/microsoft"}

// guestReadable are read endpoints every guest needs to render the page.
// /api/search is the web search of the search field, which is part of every
// page since the search widget was removed (#221); it only redirects to the
// search engine, the search settings stay closed. The help (#678) explains
// the widgets the guest sees and links the public documentation.
var guestReadable = []string{"/api/dashboard", "/api/modules", "/api/appearance", "/api/auth/status", "/api/search", "/api/help/widgets", "/api/help/docs"}

// GuestReach is what a guest's tabs open up: the modules whose widgets are on
// them, minus the routes a module reserves for a widget kind that is not
// there (#168), e.g. the call list without a calls widget.
type GuestReach struct {
	Modules map[string]bool
	// Closed are path prefixes the guest may not read despite its modules.
	Closed []string
}

// GuestMayAccess decides whether a guest may call method on path, which
// module serves (see ModuleOfPath). The modules of reach have their read
// endpoints allowed, except settings and the closed prefixes. Everything else
// is denied — the rule is an allow-list, so new endpoints are closed for
// guests by default.
func GuestMayAccess(method, path, module string, reach GuestReach) bool {
	for _, p := range guestSelfService {
		if path == p || strings.HasPrefix(path, p+"/") {
			return true
		}
	}
	if method != "GET" && method != "HEAD" {
		return false
	}
	for _, p := range guestReadable {
		if path == p {
			return true
		}
	}
	if strings.Contains(path, "/settings") {
		return false
	}
	for _, p := range reach.Closed {
		if path == p || strings.HasPrefix(path, p+"/") {
			return false
		}
	}
	if !strings.HasPrefix(path, "/api/") || module == "" {
		return false
	}
	switch module {
	case "auth", "dashboard", "transfer", "backup", "notifications", "backupmonitor":
		return false
	}
	return reach.Modules[module]
}

// Data kinds of modules as the composition root reports them (ADR 0018). The
// values match modules.DataKind; auth's domain does not import the module
// registry.
const (
	KindPersonalContent  = "personal-content"
	KindPersonalSettings = "personal-settings"
)

// adminOnly are the modules a member may not use at all, not even to read:
// account management, the instance export and backups, the backup checks,
// notification channels (they hold webhook secrets) and the device of a Pi
// appliance.
var adminOnly = []string{"auth", "transfer", "backup", "backupmonitor", "notifications", "device", "docker", "system"}

// MemberMayAccess decides whether a member may call method on path (#294),
// which module serves (see ModuleOfPath). kinds maps module names to their
// data kind. A member
//
//   - uses the self-service endpoints of its own account like a guest,
//   - reads every module except the admin-only ones and settings pages of
//     instance modules (which may name hosts and keys),
//   - writes only to modules with personal content or personal settings.
//
// Everything else is denied, so a new module without a kind stays closed for
// writes by members.
func MemberMayAccess(method, path, module string, kinds map[string]string) bool {
	for _, p := range guestSelfService {
		if path == p || strings.HasPrefix(path, p+"/") {
			return true
		}
	}
	if path == "/api/auth/status" && (method == "GET" || method == "HEAD") {
		return true
	}
	if !strings.HasPrefix(path, "/api/") {
		return false
	}
	if module == "" || slices.Contains(adminOnly, module) {
		return false
	}
	kind := kinds[module]
	personal := kind == KindPersonalContent || kind == KindPersonalSettings
	if method == "GET" || method == "HEAD" {
		return personal || !strings.Contains(path, "/settings")
	}
	return personal
}

// ModuleOfPath is the module an API path belongs to when no registered
// routes say otherwise: its first segment, "/api/notes/1" → "notes". The
// composition root knows the modules whose routes start differently
// (countdown serves /api/countdowns) and resolves those through GuestScope.
func ModuleOfPath(path string) string {
	module, _, _ := strings.Cut(strings.TrimPrefix(path, "/api/"), "/")
	return module
}

// secondFactorSetup are the routes an account may call while it still has to
// set up a second factor, as "METHOD path": the sign-in status, signing out,
// setting up TOTP or a passkey, and what the interface needs to draw the
// setup page. Everything else waits until the account is protected, so a
// password alone cannot create tokens, kiosks or invitations.
var secondFactorSetup = []string{
	"GET /api/auth/status",
	"POST /api/auth/logout",
	"GET /api/auth/totp",
	"POST /api/auth/totp/setup",
	"POST /api/auth/totp/confirm",
	"GET /api/auth/passkeys",
	"POST /api/auth/passkeys/register/begin",
	"POST /api/auth/passkeys/register/finish",
	"GET /api/modules",
	"GET /api/appearance",
}

// SecondFactorSetupPath reports what an account may reach while an admin
// policy requires a second factor it has not set up yet (#304); see
// secondFactorSetup. HEAD counts as GET.
func SecondFactorSetupPath(method, path string) bool {
	if method == "HEAD" {
		method = "GET"
	}
	return slices.Contains(secondFactorSetup, method+" "+path)
}

// ownerOnlyPrefixes are the routes only the owner may use, also against
// admins (ADR 0022): backups and the data transfer contain or replace the
// data of everyone, including private records and the owner's account.
// "/api/backup" is the compact state of the backup widget (#677).
var ownerOnlyPrefixes = []string{"/api/backups", "/api/backup", "/api/transfer"}

// OwnerOnlyPath reports whether path is one of the owner's alone.
func OwnerOnlyPath(path string) bool {
	for _, p := range ownerOnlyPrefixes {
		if path == p || strings.HasPrefix(path, p+"/") {
			return true
		}
	}
	return false
}
