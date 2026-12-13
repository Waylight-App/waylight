package config

import (
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"net/netip"
	"net/url"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// SecretKeyBytes is the required length of the decoded SECRET_KEY (AES-256).
const SecretKeyBytes = 32

// DefaultAllowedCIDRs covers loopback and all private address ranges, which
// is a safe default for a service that must not be reachable from the internet.
const DefaultAllowedCIDRs = "127.0.0.0/8,::1/128,10.0.0.0/8,172.16.0.0/12,192.168.0.0/16,fc00::/7"

// DefaultMicrosoftClientID is Waylight's public app registration at
// Microsoft for personal accounts (#535). It is not a secret: the device
// flow uses no secret, and the id only names the app on Microsoft's consent
// page. MICROSOFT_CLIENT_ID replaces it; an empty value turns the feature off.
const DefaultMicrosoftClientID = "967b34c1-d6bd-4e2c-a4ae-b34c6d1d277d"

// MicrosoftConsumersIssuer is the issuer of personal Microsoft accounts.
const MicrosoftConsumersIssuer = "https://login.microsoftonline.com/" + MicrosoftConsumersTenant + "/v2.0"

// MicrosoftConsumersTenant is the directory of every personal Microsoft
// account.
const MicrosoftConsumersTenant = "9188040d-6c67-4c5b-b112-36a304b66dad"

// MicrosoftCommonIssuer is the multi-tenant endpoint for personal and work
// or school accounts (#537).
const MicrosoftCommonIssuer = "https://login.microsoftonline.com/common/v2.0"

// DefaultPushRelayURL is the push relay run by the project (ADR 0025).
const DefaultPushRelayURL = "https://push.getwaylight.app"

// Config is the validated runtime configuration.
type Config struct {
	ListenAddr      string
	DatabasePath    string
	LogLevel        slog.Level
	LogFormat       string
	AllowedCIDRs    []netip.Prefix
	TrustedProxies  []netip.Prefix
	CookieSecure    bool
	SessionTTL      time.Duration
	SecretKey       []byte
	SetupToken      string
	DisabledModules []string
	ShutdownTimeout time.Duration
	DockerProxyURL  string
	// DockerActions enables restart and logs for DockerActionsContainers;
	// restarts use DockerActionsProxyURL (a restart-only socket proxy).
	DockerActions bool
	// MetricsEnabled exposes GET /metrics (Prometheus) protected by
	// MetricsToken (bearer) and ALLOWED_CIDRS (#109).
	MetricsEnabled          bool
	MetricsToken            string
	DockerActionsContainers []string
	DockerActionsProxyURL   string
	// DNSPauseProviders are the DNS filters (adguard, pihole) whose blocking
	// may be paused from the widget (#177); empty = read-only.
	DNSPauseProviders []string
	// SmartHomeActionsEntities are the Home Assistant entities that may be
	// switched or pressed from the dashboard (#49); empty disables actions.
	SmartHomeActionsEntities []string
	// ProxmoxActionsGuests are the Proxmox guest IDs that may be started and
	// shut down from the dashboard (#84); empty disables actions.
	ProxmoxActionsGuests []int
	// WolRelay is host:port of the Wake-on-LAN relay; empty sends
	// WolBroadcast directly (host network / no Docker).
	// TransitAPIURL is the MOTIS API for departures (default Transitous).
	TransitAPIURL string
	// FuelAPIURL is the Tankerkönig API for fuel prices (#53).
	FuelAPIURL string
	// MarketsECBURL and MarketsStooqURL are the sources of the markets
	// widget (#284): ECB reference rates and Stooq daily closes.
	MarketsECBURL   string
	MarketsStooqURL string
	// CurrencyRates lets the search convert currencies with the ECB's daily
	// reference rates (#482); off for installations without internet.
	CurrencyRates bool
	// SportsAPIURL is the OpenLigaDB API for football results (#285).
	SportsAPIURL string
	// ElectricityAPIURL is the aWATTar market data API (#288); "{tld}" is
	// replaced by de or at.
	ElectricityAPIURL string
	// SpaceLaunchAPIURL and SpacePictureAPIURL are Launch Library 2 and NASA
	// APOD for the space widget (#64).
	SpaceLaunchAPIURL  string
	SpacePictureAPIURL string
	// WireGuardDir contains the export of scripts/wireguard-export.sh.
	WireGuardDir string
	// ConfigFile is a waylight.yaml applied at every start; the sections
	// it contains are read-only in the UI (#88). Empty disables managed mode.
	ConfigFile string
	// DiskHealthDir contains the export of scripts/smart-export.sh; exports
	// older than DiskHealthStaleAfter are shown as unknown.
	DiskHealthDir        string
	DiskHealthStaleAfter time.Duration
	WolRelay             string
	WolBroadcast         string
	HostProcPath         string
	HostSysPath          string
	DiskPaths            []string
	// SampleData fills a fresh installation with example widgets and data.
	SampleData bool
	// DemoMode runs a public showcase: no login, sample data reset every
	// DemoResetInterval, no outbound requests and no stored credentials.
	DemoMode          bool
	DemoResetInterval time.Duration
	// DeviceDir is where an appliance exchanges the display mode with its
	// root-owned path unit (#140); only used with INSTALL_METHOD=appliance.
	DeviceDir string
	// InstallMethod is set by the Dockerfile, the native package and the
	// Raspberry Pi image (docker, package, appliance); empty when unknown.
	InstallMethod string
	// Single sign-on for the owner (ADR 0013).
	OIDCIssuer          string
	OIDCClientID        string
	OIDCClientSecret    string
	OIDCRedirectURL     string
	OIDCAllowedSubjects []string
	OIDCAllowedEmails   []string
	// OIDCGroupsClaim names the ID token claim with a person's groups (#302).
	OIDCGroupsClaim string
	AuthProxyHeader string
	AuthProxyUsers  []string
	PasswordLogin   bool
	SSORequire2FA   bool
	// MicrosoftClientID is the public app registration used to sign in with
	// a Microsoft account by code (#535); empty turns that off.
	MicrosoftClientID string
	// MicrosoftIssuer is the Microsoft identity platform for personal
	// accounts; tests point it at a fake.
	MicrosoftIssuer string
	// MicrosoftTenants are the directories whose accounts may sign in by
	// code (#537): personal accounts plus MICROSOFT_ALLOWED_TENANTS. Empty
	// when that is not set, which keeps MicrosoftIssuer the single issuer.
	MicrosoftTenants []string
	// OIDCButtonLabel, OIDCButtonIcon and OIDCAutoRedirect shape the
	// sign-in page for single sign-on (#514).
	OIDCButtonLabel  string
	OIDCButtonIcon   string
	OIDCAutoRedirect bool
	// OIDCLogout sends people to the provider's end-session page when they
	// log out and no password form is offered (#1061); on by default.
	OIDCLogout bool
	// OIDCLogoutURL replaces the provider's end_session_endpoint for that
	// redirect (#1070); empty uses the discovered one.
	OIDCLogoutURL string
	// DefaultTheme is the id of a built-in theme for the sign-in page and
	// every account without its own appearance (#507). Amber unless the
	// operator names another theme; "none" leaves it empty, which keeps the
	// look of the plain design tokens.
	DefaultTheme string
	// PushRelayURL is the push relay for the mobile app (ADR 0025); empty
	// when PUSH_RELAY_URL is "off".
	PushRelayURL string
	// PublicURL is the address users open, e.g. https://home.example.org;
	// required for passkeys (WebAuthn needs a fixed origin and HTTPS).
	PublicURL *url.URL
	// SampleWeather is the location of the example weather widget.
	SampleWeather SampleLocation
	// SampleFeeds are subscribed as example RSS feeds.
	SampleFeeds []string
	// BackupDir, BackupInterval and BackupRetention configure automatic
	// database backups.
	BackupDir       string
	BackupInterval  time.Duration
	BackupRetention int
}

// SampleLocation is a named coordinate.
type SampleLocation struct {
	Name     string
	Lat, Lon float64
}

// ModuleEnabled reports whether the module with the given name is enabled.
func (c Config) ModuleEnabled(name string) bool {
	return !slices.Contains(c.DisabledModules, name)
}

// Load reads the configuration using getenv (usually os.Getenv) and returns
// all problems at once so that misconfiguration is fixed in one go.
func Load(getenv func(string) string) (Config, error) {
	l := loader{getenv: getenv}
	cfg := Config{
		ListenAddr:               l.str("LISTEN_ADDR", ":8090"),
		DatabasePath:             l.str("DATABASE_PATH", "data/waylight.db"),
		LogLevel:                 l.level("LOG_LEVEL", slog.LevelInfo),
		LogFormat:                l.oneOf("LOG_FORMAT", "json", "json", "text"),
		AllowedCIDRs:             l.prefixes("ALLOWED_CIDRS", DefaultAllowedCIDRs),
		TrustedProxies:           l.prefixes("TRUSTED_PROXIES", ""),
		CookieSecure:             l.boolean("COOKIE_SECURE", false),
		SessionTTL:               l.duration("SESSION_TTL", 30*24*time.Hour),
		SecretKey:                l.secretKey("SECRET_KEY"),
		SetupToken:               l.str("SETUP_TOKEN", ""),
		DisabledModules:          l.list("MODULES_DISABLED", ""),
		ShutdownTimeout:          l.duration("SHUTDOWN_TIMEOUT", 15*time.Second),
		DockerProxyURL:           l.str("DOCKER_PROXY_URL", "http://docker-socket-proxy:2375"),
		DockerActions:            l.boolean("DOCKER_ACTIONS", false),
		MetricsEnabled:           l.boolean("METRICS_ENABLED", false),
		MetricsToken:             l.str("METRICS_TOKEN", ""),
		DockerActionsContainers:  l.rawList("DOCKER_ACTIONS_CONTAINERS", ""),
		DockerActionsProxyURL:    l.str("DOCKER_ACTIONS_PROXY_URL", "http://docker-actions-proxy:2375"),
		ProxmoxActionsGuests:     l.ids("PROXMOX_ACTIONS_GUESTS"),
		SmartHomeActionsEntities: l.list("SMARTHOME_ACTIONS_ENTITIES", ""),
		DNSPauseProviders:        l.list("DNS_PAUSE_PROVIDERS", ""),
		WolRelay:                 l.str("WOL_RELAY", ""),
		WireGuardDir:             l.str("WIREGUARD_DIR", ""),
		ConfigFile:               l.str("CONFIG_FILE", ""),
		DiskHealthDir:            l.str("DISKHEALTH_DIR", ""),
		DiskHealthStaleAfter:     l.duration("DISKHEALTH_STALE_AFTER", 2*time.Hour),
		TransitAPIURL:            l.str("TRANSIT_API_URL", "https://api.transitous.org"),
		FuelAPIURL:               l.str("FUEL_API_URL", "https://creativecommons.tankerkoenig.de/json"),
		CurrencyRates:            l.boolean("CURRENCY_RATES", true),
		MarketsECBURL:            l.str("MARKETS_ECB_URL", "https://www.ecb.europa.eu/stats/eurofxref/eurofxref-hist-90d.xml"),
		MarketsStooqURL:          l.str("MARKETS_STOOQ_URL", "https://stooq.com/q/d/l/"),
		SportsAPIURL:             l.str("SPORTS_API_URL", "https://api.openligadb.de"),
		ElectricityAPIURL:        l.str("ELECTRICITY_API_URL", "https://api.awattar.{tld}/v1"),
		SpaceLaunchAPIURL:        l.str("SPACE_LAUNCH_API_URL", "https://ll.thespacedevs.com/2.2.0/launch/upcoming/"),
		SpacePictureAPIURL:       l.str("SPACE_APOD_API_URL", "https://api.nasa.gov/planetary/apod"),
		WolBroadcast:             l.str("WOL_BROADCAST", "255.255.255.255:9"),
		HostProcPath:             l.str("HOST_PROC", "/proc"),
		HostSysPath:              l.str("HOST_SYS", "/sys"),
		DiskPaths:                l.rawList("SYSTEM_DISK_PATHS", "/"),
		SampleData:               l.boolean("SAMPLE_DATA", true),
		SampleWeather:            l.location("SAMPLE_WEATHER_LOCATION", "Berlin,52.52,13.41"),
		SampleFeeds:              l.rawList("SAMPLE_FEEDS", "https://go.dev/blog/feed.atom,https://hnrss.org/frontpage"),
		BackupInterval:           l.duration("BACKUP_INTERVAL", 24*time.Hour),
		BackupRetention:          l.integer("BACKUP_RETENTION", 7),
		DemoMode:                 l.boolean("DEMO_MODE", false),
		DemoResetInterval:        l.duration("DEMO_RESET_INTERVAL", 3*time.Hour),
		InstallMethod:            l.oneOf("INSTALL_METHOD", "", "", "docker", "package", "appliance"),
		DeviceDir:                l.str("DEVICE_DIR", "/var/lib/waylight/device"),
		OIDCIssuer:               l.str("OIDC_ISSUER", ""),
		OIDCClientID:             l.str("OIDC_CLIENT_ID", ""),
		OIDCClientSecret:         l.str("OIDC_CLIENT_SECRET", ""),
		OIDCRedirectURL:          l.str("OIDC_REDIRECT_URL", ""),
		OIDCAllowedSubjects:      l.rawList("OIDC_ALLOWED_SUBJECTS", ""),
		OIDCAllowedEmails:        l.rawList("OIDC_ALLOWED_EMAILS", ""),
		OIDCGroupsClaim:          l.str("OIDC_GROUPS_CLAIM", ""),
		AuthProxyHeader:          l.str("AUTH_PROXY_HEADER", ""),
		AuthProxyUsers:           l.rawList("AUTH_PROXY_USERS", ""),
		PasswordLogin:            l.boolean("PASSWORD_LOGIN", true),
		SSORequire2FA:            l.boolean("SSO_REQUIRE_2FA", false),
		OIDCButtonLabel:          strings.TrimSpace(l.str("OIDC_BUTTON_LABEL", "")),
		OIDCButtonIcon:           strings.ToLower(strings.TrimSpace(l.str("OIDC_BUTTON_ICON", ""))),
		OIDCAutoRedirect:         l.boolean("OIDC_AUTO_REDIRECT", false),
		OIDCLogout:               l.boolean("OIDC_LOGOUT", true),
		OIDCLogoutURL:            l.str("OIDC_LOGOUT_URL", ""),
		MicrosoftClientID:        strings.TrimSpace(l.str("MICROSOFT_CLIENT_ID", DefaultMicrosoftClientID)),
		MicrosoftIssuer:          MicrosoftConsumersIssuer,
		DefaultTheme:             defaultTheme(l.str("DEFAULT_THEME", "amber")),
	}
	if tenants := l.rawList("MICROSOFT_ALLOWED_TENANTS", ""); len(tenants) > 0 {
		for _, t := range tenants {
			if !isDirectoryID(t) {
				l.fail("MICROSOFT_ALLOWED_TENANTS", "must list directory (tenant) IDs, e.g. 72f988bf-86f1-41af-91ab-2d7cd011db47")
			}
		}
		cfg.MicrosoftIssuer = MicrosoftCommonIssuer
		cfg.MicrosoftTenants = append([]string{MicrosoftConsumersTenant}, tenants...)
	}
	cfg.PushRelayURL = l.str("PUSH_RELAY_URL", DefaultPushRelayURL)
	if cfg.PushRelayURL == "off" {
		cfg.PushRelayURL = ""
	} else if u, err := url.Parse(cfg.PushRelayURL); err != nil || u.Scheme != "https" || u.Host == "" {
		l.fail("PUSH_RELAY_URL", "must be an https:// address or off")
	}
	if raw := l.getenv("PUBLIC_URL"); raw != "" {
		u, err := url.Parse(strings.TrimRight(raw, "/"))
		local := err == nil && (u.Hostname() == "localhost" || u.Hostname() == "127.0.0.1")
		secure := err == nil && (u.Scheme == "https" || (u.Scheme == "http" && local))
		if !secure || u.Host == "" || u.Path != "" {
			l.fail("PUBLIC_URL", "must be an https:// origin without path, e.g. https://home.example.org")
		} else {
			cfg.PublicURL = u
		}
	}
	cfg.BackupDir = l.str("BACKUP_DIR", filepath.Join(filepath.Dir(cfg.DatabasePath), "backups"))
	if len(cfg.AllowedCIDRs) == 0 && l.getenv("ALLOWED_CIDRS") != "" {
		l.fail("ALLOWED_CIDRS", "must contain at least one CIDR")
	}
	if cfg.MetricsEnabled && len(cfg.MetricsToken) < minMetricsToken {
		l.fail("METRICS_TOKEN", "must be at least 32 characters when METRICS_ENABLED=true (e.g. openssl rand -hex 32)")
	}
	for _, id := range cfg.SmartHomeActionsEntities {
		if !entityID.MatchString(id) {
			l.fail("SMARTHOME_ACTIONS_ENTITIES", "must list Home Assistant entity IDs such as switch.coffee_machine")
			break
		}
	}
	for _, p := range cfg.DNSPauseProviders {
		if p != "adguard" && p != "pihole" {
			l.fail("DNS_PAUSE_PROVIDERS", "must list adguard and/or pihole")
			break
		}
	}
	if cfg.DockerActions && len(cfg.DockerActionsContainers) == 0 {
		l.fail("DOCKER_ACTIONS_CONTAINERS", "must list the containers that may be restarted when DOCKER_ACTIONS=true")
	}
	// The display mode only exists on the appliance image (#140).
	if cfg.InstallMethod != "appliance" && !slices.Contains(cfg.DisabledModules, "device") {
		cfg.DisabledModules = append(cfg.DisabledModules, "device")
	}
	if cfg.DemoMode {
		cfg.SampleData = true
		for key, set := range map[string]bool{"DOCKER_ACTIONS": cfg.DockerActions, "SMARTHOME_ACTIONS_ENTITIES": len(cfg.SmartHomeActionsEntities) > 0, "PROXMOX_ACTIONS_GUESTS": len(cfg.ProxmoxActionsGuests) > 0, "DNS_PAUSE_PROVIDERS": len(cfg.DNSPauseProviders) > 0, "WOL_RELAY": cfg.WolRelay != "", "WIREGUARD_DIR": cfg.WireGuardDir != "", "DISKHEALTH_DIR": cfg.DiskHealthDir != ""} {
			if set {
				l.fail(key, "must not be set together with DEMO_MODE=true (a demo must not reach real systems)")
			}
		}
	}
	if cfg.OIDCIssuer != "" {
		if cfg.OIDCClientID == "" || cfg.OIDCRedirectURL == "" {
			l.fail("OIDC_CLIENT_ID", "OIDC_CLIENT_ID and OIDC_REDIRECT_URL are required with OIDC_ISSUER")
		}
		if len(cfg.OIDCAllowedSubjects) == 0 && len(cfg.OIDCAllowedEmails) == 0 {
			l.fail("OIDC_ALLOWED_EMAILS", "list who may sign in (OIDC_ALLOWED_EMAILS or OIDC_ALLOWED_SUBJECTS)")
		}
	}
	if cfg.AuthProxyHeader != "" && (len(cfg.TrustedProxies) == 0 || len(cfg.AuthProxyUsers) == 0) {
		l.fail("AUTH_PROXY_HEADER", "needs TRUSTED_PROXIES (the proxy that sets the header) and AUTH_PROXY_USERS")
	}
	if utf8.RuneCountInString(cfg.OIDCButtonLabel) > 40 {
		l.fail("OIDC_BUTTON_LABEL", "must be at most 40 characters")
	}
	if cfg.OIDCButtonIcon != "" && cfg.OIDCButtonIcon != "microsoft" && cfg.OIDCButtonIcon != "key" {
		l.fail("OIDC_BUTTON_ICON", "must be microsoft, key or empty")
	}
	if cfg.OIDCLogoutURL != "" {
		if u, err := url.Parse(cfg.OIDCLogoutURL); err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
			l.fail("OIDC_LOGOUT_URL", "must be an absolute http(s):// address")
		}
	}
	if cfg.OIDCAutoRedirect && cfg.OIDCIssuer == "" {
		l.fail("OIDC_AUTO_REDIRECT", "needs OpenID Connect (OIDC_ISSUER)")
	}
	if !cfg.PasswordLogin && cfg.OIDCIssuer == "" && cfg.AuthProxyHeader == "" {
		l.fail("PASSWORD_LOGIN", "can only be false when OIDC or the proxy header login is configured")
	}
	if len(cfg.SetupToken) > 0 && len(cfg.SetupToken) < 16 {
		l.fail("SETUP_TOKEN", "must be at least 16 characters long")
	}
	return cfg, errors.Join(l.errs...)
}

type loader struct {
	getenv func(string) string
	errs   []error
}

func (l *loader) fail(key, msg string) {
	l.errs = append(l.errs, fmt.Errorf("%s: %s", key, msg))
}

func (l *loader) str(key, def string) string {
	if v := strings.TrimSpace(l.getenv(key)); v != "" {
		return v
	}
	return def
}

// defaultTheme maps DEFAULT_THEME to a theme id; "none" turns the default
// theme off.
func defaultTheme(v string) string {
	v = strings.ToLower(v)
	if v == "none" {
		return ""
	}
	return v
}

// entityID matches Home Assistant entity IDs such as switch.coffee.
var entityID = regexp.MustCompile(`^[a-z0-9_]+\.[a-z0-9_]+$`)

// list returns a lower-cased, comma-separated list (for identifiers).
func (l *loader) list(key, def string) []string {
	out := l.rawList(key, def)
	for i := range out {
		out[i] = strings.ToLower(out[i])
	}
	return out
}

// rawList returns a comma-separated list preserving case (for paths).
func (l *loader) rawList(key, def string) []string {
	var out []string
	for part := range strings.SplitSeq(l.str(key, def), ",") {
		if p := strings.TrimSpace(part); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// ids returns a comma-separated list of positive integers, e.g. guest IDs.
func (l *loader) ids(key string) []int {
	var out []int
	for _, part := range l.rawList(key, "") {
		id, err := strconv.Atoi(part)
		if err != nil || id <= 0 {
			l.fail(key, "must be a comma-separated list of numeric IDs, e.g. 100,101")
			return nil
		}
		out = append(out, id)
	}
	return out
}

func (l *loader) integer(key string, def int) int {
	v, err := strconv.Atoi(l.str(key, strconv.Itoa(def)))
	if err != nil {
		l.fail(key, "must be a whole number")
		return def
	}
	return v
}

func (l *loader) oneOf(key, def string, allowed ...string) string {
	v := strings.ToLower(l.str(key, def))
	if !slices.Contains(allowed, v) {
		l.fail(key, fmt.Sprintf("must be one of %v", allowed))
	}
	return v
}

// minMetricsToken is the minimum length of METRICS_TOKEN.
const minMetricsToken = 32

func (l *loader) boolean(key string, def bool) bool {
	raw := l.str(key, strconv.FormatBool(def))
	v, err := strconv.ParseBool(raw)
	if err != nil {
		l.fail(key, "must be true or false")
	}
	return v
}

func (l *loader) duration(key string, def time.Duration) time.Duration {
	v, err := time.ParseDuration(l.str(key, def.String()))
	if err != nil || v <= 0 {
		l.fail(key, "must be a positive duration such as 720h")
		return def
	}
	return v
}

func (l *loader) level(key string, def slog.Level) slog.Level {
	var lvl slog.Level
	if err := lvl.UnmarshalText([]byte(l.str(key, def.String()))); err != nil {
		l.fail(key, "must be debug, info, warn or error")
		return def
	}
	return lvl
}

func (l *loader) prefixes(key, def string) []netip.Prefix {
	var out []netip.Prefix
	for _, raw := range l.list(key, def) {
		p, err := netip.ParsePrefix(raw)
		if err != nil {
			l.fail(key, fmt.Sprintf("invalid CIDR %q", raw))
			continue
		}
		out = append(out, p.Masked())
	}
	return out
}

// location parses "Name,lat,lon".
func (l *loader) location(key, def string) SampleLocation {
	parts := strings.Split(l.str(key, def), ",")
	if len(parts) != 3 {
		l.fail(key, `must look like "Berlin,52.52,13.41"`)
		return SampleLocation{}
	}
	lat, errLat := strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
	lon, errLon := strconv.ParseFloat(strings.TrimSpace(parts[2]), 64)
	if errLat != nil || errLon != nil || lat < -90 || lat > 90 || lon < -180 || lon > 180 {
		l.fail(key, "contains invalid coordinates")
		return SampleLocation{}
	}
	return SampleLocation{Name: strings.TrimSpace(parts[0]), Lat: lat, Lon: lon}
}

func (l *loader) secretKey(key string) []byte {
	raw := l.str(key, "")
	if raw == "" {
		l.fail(key, "is required; generate one with: openssl rand -base64 32")
		return nil
	}
	b, err := base64.StdEncoding.DecodeString(raw)
	if err != nil || len(b) != SecretKeyBytes {
		l.fail(key, fmt.Sprintf("must be %d random bytes, base64 encoded (openssl rand -base64 32)", SecretKeyBytes))
		return nil
	}
	return b
}

// isDirectoryID reports whether s looks like a Microsoft directory ID, a
// GUID such as 72f988bf-86f1-41af-91ab-2d7cd011db47.
func isDirectoryID(s string) bool {
	if len(s) != 36 {
		return false
	}
	for i, r := range s {
		switch {
		case i == 8 || i == 13 || i == 18 || i == 23:
			if r != '-' {
				return false
			}
		case !strings.ContainsRune("0123456789abcdefABCDEF", r):
			return false
		}
	}
	return true
}
