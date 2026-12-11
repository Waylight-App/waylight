package presenter

import (
	"encoding/base64"
	"time"

	"waylight/internal/modules/auth/domain"
	"waylight/internal/modules/auth/usecase"
)

// StatusDTO is returned by GET /api/auth/status.
type StatusDTO struct {
	SetupRequired bool   `json:"setupRequired"`
	Authenticated bool   `json:"authenticated"`
	CSRFToken     string `json:"csrfToken,omitempty"`
	// Demo is true on a public demo instance; DemoPassword is the public
	// password the sign-in page shows there.
	Demo         bool   `json:"demo"`
	DemoPassword string `json:"demoPassword,omitempty"`
	// Role ("owner" or "guest") and Username of the signed-in account.
	Role     string `json:"role,omitempty"`
	Username string `json:"username,omitempty"`
	// SSO lists the available sign-in methods.
	SSO SSOStatusDTO `json:"sso"`
	// PasswordReset is true when members and guests can ask for a reset
	// link by e-mail (#296).
	PasswordReset bool `json:"passwordReset"`
	// SecondFactorRequired is true while an admin policy requires a second
	// factor the account has not set up (#304); the interface shows the setup.
	SecondFactorRequired bool `json:"secondFactorRequired"`
}

// SSOStatusDTO tells the login page which methods exist.
type SSOStatusDTO struct {
	// Microsoft: sign in with a Microsoft account by code (#535).
	Microsoft  bool `json:"microsoft,omitempty"`
	OIDC       bool `json:"oidc"`
	Header     bool `json:"header"`
	LocalLogin bool `json:"localLogin"`
	// ButtonLabel names the provider ("Microsoft"); empty for the generic text (#514).
	ButtonLabel string `json:"buttonLabel,omitempty"`
	// ButtonIcon is a bundled icon for the button, or empty.
	ButtonIcon string `json:"buttonIcon,omitempty" tstype:"'' | 'microsoft' | 'key'"`
	// AutoRedirect: go to the provider at once; ?local=1 shows the page.
	AutoRedirect bool `json:"autoRedirect,omitempty"`
	// ProviderLogout: after logout go to /api/auth/oidc/logout (#1061).
	ProviderLogout bool `json:"providerLogout,omitempty"`
}

// SSOTicketDTO is returned when an SSO sign-in still needs the local code.
type SSOTicketDTO struct {
	Ticket string `json:"ticket"`
}

// SessionDTO is returned after setup, login and password change. The session
// token itself is only sent as an HttpOnly cookie.
type SessionDTO struct {
	CSRFToken string    `json:"csrfToken"`
	ExpiresAt time.Time `json:"expiresAt"`
}

// Status maps a StatusResponse to its DTO.
func Status(r usecase.StatusResponse) StatusDTO {
	return StatusDTO{SetupRequired: r.SetupRequired, Authenticated: r.Authenticated, CSRFToken: r.CSRFToken, Role: r.Role, Username: r.Username,
		SecondFactorRequired: r.SecondFactorRequired}
}

// Session maps a SessionResponse to its DTO.
func Session(r usecase.SessionResponse) SessionDTO {
	return SessionDTO{CSRFToken: r.CSRFToken, ExpiresAt: r.ExpiresAt}
}

// SessionInfoDTO describes an active session in the session overview.
type SessionInfoDTO struct {
	ID string `json:"id"`
	// Device is the device name of an app session; empty for browsers.
	Device     string    `json:"device,omitempty"`
	UserAgent  string    `json:"userAgent"`
	ClientIP   string    `json:"clientIp"`
	CreatedAt  time.Time `json:"createdAt"`
	LastSeenAt time.Time `json:"lastSeenAt"`
	ExpiresAt  time.Time `json:"expiresAt"`
	Current    bool      `json:"current"`
}

// AppSessionDTO is returned once when an app session is created (#559).
type AppSessionDTO struct {
	Token     string    `json:"token"`
	Device    string    `json:"device"`
	ExpiresAt time.Time `json:"expiresAt"`
}

// AppSession maps an AppSessionResponse to its DTO.
func AppSession(r usecase.AppSessionResponse) AppSessionDTO {
	return AppSessionDTO{Token: r.Token, Device: r.Device, ExpiresAt: r.ExpiresAt}
}

// PairingCodeDTO is a pairing code for the QR code of the web interface.
type PairingCodeDTO struct {
	Code      string    `json:"code"`
	ExpiresAt time.Time `json:"expiresAt"`
}

// PairingCode maps a PairingCodeResponse to its DTO.
func PairingCode(r usecase.PairingCodeResponse) PairingCodeDTO {
	return PairingCodeDTO{Code: r.Code, ExpiresAt: r.ExpiresAt}
}

// RevokedDTO is returned by POST /api/auth/sessions/revoke-others.
type RevokedDTO struct {
	Revoked int64 `json:"revoked"`
}

// Sessions maps session views.
func Sessions(vs []usecase.SessionView) []SessionInfoDTO {
	out := make([]SessionInfoDTO, 0, len(vs))
	for _, v := range vs {
		out = append(out, SessionInfoDTO(v))
	}
	return out
}

// TwoFactorStatusDTO is returned by GET /api/auth/totp.
type TwoFactorStatusDTO struct {
	Enabled           bool `json:"enabled"`
	RecoveryCodesLeft int  `json:"recoveryCodesLeft"`
}

// EnrollmentDTO is returned by POST /api/auth/totp/setup; uri is encoded as QR code.
type EnrollmentDTO struct {
	Secret string `json:"secret"`
	URI    string `json:"uri"`
}

// RecoveryCodesDTO is returned once by POST /api/auth/totp/confirm.
type RecoveryCodesDTO struct {
	Codes []string `json:"codes"`
}

// SecurityEventDTO is one entry of GET /api/auth/events.
type SecurityEventDTO struct {
	ID        string    `json:"id"`
	At        time.Time `json:"at"`
	Type      string    `json:"type"`
	AccountID string    `json:"accountId"`
	IP        string    `json:"ip"`
	UserAgent string    `json:"userAgent"`
	Detail    string    `json:"detail"`
}

// SecurityEvents maps the security log.
func SecurityEvents(list []usecase.SecurityEventView) []SecurityEventDTO {
	out := make([]SecurityEventDTO, 0, len(list))
	for _, e := range list {
		out = append(out, SecurityEventDTO(e))
	}
	return out
}

// GuestDTO is a guest account in GET /api/auth/guests.
type GuestDTO struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Tabs      []string  `json:"tabs"`
	Disabled  bool      `json:"disabled"`
	CreatedAt time.Time `json:"createdAt"`
}

// Guest maps one guest.
func Guest(g usecase.GuestView) GuestDTO { return GuestDTO(g) }

// Guests maps the guest list.
func Guests(list []usecase.GuestView) []GuestDTO {
	out := make([]GuestDTO, 0, len(list))
	for _, g := range list {
		out = append(out, Guest(g))
	}
	return out
}

// MemberDTO is a member or admin account (#294, #434).
type MemberDTO struct {
	ID     string   `json:"id"`
	Name   string   `json:"name"`
	Groups []string `json:"groups"`
	// Role is "member" or "admin"; RoleSource is "" (set by hand), "sso" or
	// "directory".
	Role       string    `json:"role"`
	RoleSource string    `json:"roleSource"`
	Disabled   bool      `json:"disabled"`
	CreatedAt  time.Time `json:"createdAt"`
}

// MembersDTO is GET /api/auth/members. Available is false while members
// cannot be created in this version (ADR 0018 follow-up work).
type MembersDTO struct {
	Available bool        `json:"available"`
	Members   []MemberDTO `json:"members"`
}

// Member maps one member.
func Member(m usecase.MemberView) MemberDTO { return MemberDTO(m) }

// Members maps the member list.
func Members(available bool, list []usecase.MemberView) MembersDTO {
	out := MembersDTO{Available: available, Members: make([]MemberDTO, 0, len(list))}
	for _, m := range list {
		out.Members = append(out.Members, Member(m))
	}
	return out
}

// GroupDTO is a group (#294).
type GroupDTO struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Accounts  []string  `json:"accounts"`
	CreatedAt time.Time `json:"createdAt"`
}

// Group maps one group.
func Group(g usecase.GroupView) GroupDTO { return GroupDTO(g) }

// Groups maps the group list.
func Groups(list []usecase.GroupView) []GroupDTO {
	out := make([]GroupDTO, 0, len(list))
	for _, g := range list {
		out = append(out, Group(g))
	}
	return out
}

// PreferencesDTO is GET /api/auth/preferences.
type PreferencesDTO struct {
	PrivateByDefault bool `json:"privateByDefault"`
}

// TokenDTO describes an API token without its secret.
type TokenDTO struct {
	ID         string     `json:"id"`
	Name       string     `json:"name"`
	Scopes     []string   `json:"scopes"`
	CreatedAt  time.Time  `json:"createdAt"`
	ExpiresAt  *time.Time `json:"expiresAt"`
	LastUsedAt *time.Time `json:"lastUsedAt"`
	LastUsedIP string     `json:"lastUsedIp"`
}

// CreatedTokenDTO is returned once after creation.
type CreatedTokenDTO struct {
	TokenDTO
	Token string `json:"token"`
}

func optional(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	return &t
}

// Token maps one token.
func Token(t usecase.TokenView) TokenDTO {
	return TokenDTO{ID: t.ID, Name: t.Name, Scopes: t.Scopes, CreatedAt: t.CreatedAt, ExpiresAt: optional(t.ExpiresAt),
		LastUsedAt: optional(t.LastUsedAt), LastUsedIP: t.LastUsedIP}
}

// Tokens maps the token list.
func Tokens(list []usecase.TokenView) []TokenDTO {
	out := make([]TokenDTO, 0, len(list))
	for _, t := range list {
		out = append(out, Token(t))
	}
	return out
}

// CreatedToken maps a new token including its secret.
func CreatedToken(t usecase.CreatedToken) CreatedTokenDTO {
	return CreatedTokenDTO{TokenDTO: Token(t.TokenView), Token: t.Token}
}

func b64(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }

// SecondFactorDTO is returned with 202 when the login needs a second step.
type SecondFactorDTO struct {
	SecondFactor struct {
		Ticket           string   `json:"ticket"`
		Challenge        string   `json:"challenge"`
		RPID             string   `json:"rpId"`
		AllowCredentials []string `json:"allowCredentials"`
		TOTP             bool     `json:"totp"`
	} `json:"secondFactor"`
}

// SecondFactor maps the passkey challenge of the login.
func SecondFactor(s *usecase.SecondFactorRequired) SecondFactorDTO {
	var dto SecondFactorDTO
	dto.SecondFactor.Ticket, dto.SecondFactor.Challenge, dto.SecondFactor.RPID, dto.SecondFactor.TOTP = s.Ticket, b64(s.Challenge), s.RPID, s.TOTP
	dto.SecondFactor.AllowCredentials = []string{}
	for _, c := range s.Credentials {
		dto.SecondFactor.AllowCredentials = append(dto.SecondFactor.AllowCredentials, b64(c))
	}
	return dto
}

// PasskeyDTO describes a registered passkey.
type PasskeyDTO struct {
	ID         string     `json:"id"`
	Name       string     `json:"name"`
	CreatedAt  time.Time  `json:"createdAt"`
	LastUsedAt *time.Time `json:"lastUsedAt"`
}

// PasskeysDTO is returned by GET /api/auth/passkeys.
type PasskeysDTO struct {
	Available bool         `json:"available"`
	Passkeys  []PasskeyDTO `json:"passkeys"`
}

func passkey(p usecase.PasskeyView) PasskeyDTO {
	return PasskeyDTO{ID: p.ID, Name: p.Name, CreatedAt: p.CreatedAt, LastUsedAt: optional(p.LastUsedAt)}
}

// Passkeys maps the passkey list.
func Passkeys(available bool, list []usecase.PasskeyView) PasskeysDTO {
	out := PasskeysDTO{Available: available, Passkeys: []PasskeyDTO{}}
	for _, p := range list {
		out.Passkeys = append(out.Passkeys, passkey(p))
	}
	return out
}

// RegisteredPasskeyDTO is returned after a registration; RecoveryCodes are
// only set when new codes were issued (shown once).
type RegisteredPasskeyDTO struct {
	Passkey       PasskeyDTO `json:"passkey"`
	RecoveryCodes []string   `json:"recoveryCodes"`
}

// RegisteredPasskey maps a new passkey.
func RegisteredPasskey(p usecase.PasskeyView, codes []string) RegisteredPasskeyDTO {
	if codes == nil {
		codes = []string{}
	}
	return RegisteredPasskeyDTO{Passkey: passkey(p), RecoveryCodes: codes}
}

// RegistrationOptionsDTO holds the parameters for navigator.credentials.create().
type RegistrationOptionsDTO struct {
	Challenge string   `json:"challenge"`
	RPID      string   `json:"rpId"`
	UserID    string   `json:"userId"`
	UserName  string   `json:"userName"`
	Exclude   []string `json:"excludeCredentials"`
}

// RegistrationOptions maps the registration parameters.
func RegistrationOptions(o usecase.RegistrationOptions) RegistrationOptionsDTO {
	dto := RegistrationOptionsDTO{Challenge: b64(o.Challenge), RPID: o.RPID, UserID: b64(o.UserID), UserName: o.UserName, Exclude: []string{}}
	for _, c := range o.Exclude {
		dto.Exclude = append(dto.Exclude, b64(c))
	}
	return dto
}

// KioskOptionsDTO are the display options of a kiosk (#50).
type KioskOptionsDTO struct {
	// RotateSeconds switches tabs; 0 = no rotation.
	RotateSeconds int `json:"rotateSeconds"`
	// NightFrom and NightTo ("HH:MM", display time) dim the screen.
	NightFrom string `json:"nightFrom"`
	NightTo   string `json:"nightTo"`
	// LargeText enlarges the text of the display (#680).
	LargeText bool `json:"largeText"`
}

// KioskDTO is a kiosk display in GET /api/auth/kiosks.
type KioskDTO struct {
	ID              string     `json:"id"`
	Name            string     `json:"name"`
	Tabs            []string   `json:"tabs"`
	Disabled        bool       `json:"disabled"`
	CreatedAt       time.Time  `json:"createdAt"`
	LastUsedAt      *time.Time `json:"lastUsedAt"`
	KioskOptionsDTO `tstype:",extends"`
}

// KioskCreatedDTO answers POST /api/auth/kiosks; the token is shown once.
type KioskCreatedDTO struct {
	Kiosk KioskDTO `json:"kiosk"`
	Token string   `json:"token"`
}

// KioskLinkDTO answers a renewed link.
type KioskLinkDTO struct {
	Token string `json:"token"`
}

// KioskOptions maps the options.
func KioskOptions(o domain.KioskOptions) KioskOptionsDTO { return KioskOptionsDTO(o) }

// Kiosk maps a display.
func Kiosk(k usecase.KioskView) KioskDTO {
	d := KioskDTO{ID: k.ID, Name: k.Name, Tabs: k.Tabs, Disabled: k.Disabled, CreatedAt: k.CreatedAt, KioskOptionsDTO: KioskOptions(k.Options)}
	if !k.LastUsedAt.IsZero() {
		t := k.LastUsedAt
		d.LastUsedAt = &t
	}
	return d
}

// Kiosks maps a list.
func Kiosks(list []usecase.KioskView) []KioskDTO {
	out := make([]KioskDTO, 0, len(list))
	for _, k := range list {
		out = append(out, Kiosk(k))
	}
	return out
}

// InviteDTO is an open invitation in GET /api/auth/invites (#296).
type InviteDTO struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Role      string    `json:"role"`
	Tabs      []string  `json:"tabs"`
	CreatedAt time.Time `json:"createdAt"`
	ExpiresAt time.Time `json:"expiresAt"`
}

// InviteCreatedDTO answers POST /api/auth/invites; the token is shown once.
type InviteCreatedDTO struct {
	Invite InviteDTO `json:"invite"`
	Token  string    `json:"token"`
}

// ResetLinkDTO answers POST /api/auth/accounts/{id}/reset-link.
type ResetLinkDTO struct {
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expiresAt"`
}

// LinkInfoDTO says what a link does: "invite" or "reset", for which name.
type LinkInfoDTO struct {
	Purpose string `json:"purpose"`
	Name    string `json:"name"`
	// SSO: the invitation can be accepted through the provider (#528).
	SSO bool `json:"sso,omitempty"`
}

// Invite maps an invitation.
func Invite(v usecase.InviteView) InviteDTO {
	tabs := v.Tabs
	if tabs == nil {
		tabs = []string{}
	}
	return InviteDTO{ID: v.ID, Name: v.Name, Role: v.Role, Tabs: tabs, CreatedAt: v.CreatedAt, ExpiresAt: v.ExpiresAt}
}

// Invites maps the open invitations.
func Invites(list []usecase.InviteView) []InviteDTO {
	out := make([]InviteDTO, 0, len(list))
	for _, v := range list {
		out = append(out, Invite(v))
	}
	return out
}

// LinkInfo maps what a link does.
func LinkInfo(i usecase.LinkInfo) LinkInfoDTO {
	return LinkInfoDTO{Purpose: string(i.Purpose), Name: i.Name, SSO: i.SSO}
}

// EmailDTO is the own address for reset links (GET/PUT /api/auth/email).
type EmailDTO struct {
	Email string `json:"email"`
}

// IdentityDTO is a sign-in at the OpenID Connect provider linked to the
// account (#527).
type IdentityDTO struct {
	// Subject identifies the link for DELETE; it is the provider's id.
	Subject string `json:"subject"`
	// Email helps people recognise the account; it decides nothing.
	Email    string    `json:"email"`
	LinkedAt time.Time `json:"linkedAt"`
	// OnlySignIn: the account has no known password yet (#528), so this
	// sign-in cannot be disconnected.
	OnlySignIn bool `json:"onlySignIn,omitempty"`
}

// Identities maps the linked sign-ins; never null.
func Identities(list []domain.IdentityLink) []IdentityDTO {
	out := make([]IdentityDTO, 0, len(list))
	for _, l := range list {
		out = append(out, IdentityDTO{Subject: l.Subject, Email: l.Email, LinkedAt: l.CreatedAt, OnlySignIn: l.OnlySignIn})
	}
	return out
}

// LinkStartDTO is returned by POST /api/auth/identities/link: the page opens
// the provider's sign-in at Redirect.
type LinkStartDTO struct {
	Redirect string `json:"redirect"`
}

// DeviceFlowDTO is a started sign-in with a Microsoft account by code (#535):
// the page opens VerificationURI, shows UserCode and polls with Flow.
type DeviceFlowDTO struct {
	Flow            string    `json:"flow"`
	UserCode        string    `json:"userCode"`
	VerificationURI string    `json:"verificationUri"`
	ExpiresAt       time.Time `json:"expiresAt"`
	// Interval is the number of seconds to wait between two polls.
	Interval int `json:"interval"`
}

// DeviceFlow maps a started flow.
func DeviceFlow(f usecase.DeviceFlow) DeviceFlowDTO {
	return DeviceFlowDTO{Flow: f.ID, UserCode: f.UserCode, VerificationURI: f.VerificationURI, ExpiresAt: f.ExpiresAt,
		Interval: int(f.Interval.Seconds())}
}

// DevicePollDTO answers POST /api/auth/microsoft/poll unless a session starts.
type DevicePollDTO struct {
	Pending bool   `json:"pending,omitempty"`
	Linked  bool   `json:"linked,omitempty"`
	Ticket  string `json:"ticket,omitempty"`
}
