package controller

// SetupRequestDTO is the body of POST /api/auth/setup.
type SetupRequestDTO struct {
	SetupToken string `json:"setupToken"`
	Password   string `json:"password"`
	// OnlineExamples allows example data that connects to the internet.
	OnlineExamples bool `json:"onlineExamples,omitempty"`
	// Profile is what the start page shows: "everyday" or "homelab" (#281).
	Profile string `json:"profile,omitempty"`
}

// LoginRequestDTO is the body of POST /api/auth/login.
type LoginRequestDTO struct {
	// Username is empty for the owner.
	Username string `json:"username,omitempty"`
	Password string `json:"password"`
	// Code is the TOTP or recovery code when two-factor authentication is enabled.
	Code string `json:"code,omitempty"`
}

// AppSessionRequestDTO is the body of POST /api/auth/app-sessions: the
// fields of a login, or a pairing code from the QR code, and the device name.
type AppSessionRequestDTO struct {
	Username    string `json:"username,omitempty"`
	Password    string `json:"password,omitempty"`
	Code        string `json:"code,omitempty"`
	PairingCode string `json:"pairingCode,omitempty"`
	// Verifier redeems the code of a browser handover (PKCE, #560).
	Verifier string `json:"verifier,omitempty"`
	Device   string `json:"device"`
}

// HandoverRequestDTO is the body of POST /api/auth/app-sessions/handover.
type HandoverRequestDTO struct {
	// Challenge is the S256 PKCE challenge the app passed to the sign-in page.
	Challenge string `json:"challenge"`
}

// TwoFactorCodeDTO is the body of POST /api/auth/totp/confirm.
type TwoFactorCodeDTO struct {
	Code string `json:"code"`
}

// DisableTwoFactorDTO is the body of POST /api/auth/totp/disable.
type DisableTwoFactorDTO struct {
	Password string `json:"password"`
	Code     string `json:"code"`
}

// SetEmailDTO is the body of PUT /api/auth/email: the address ("" removes
// it) and the current password.
type SetEmailDTO struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// DeletePasskeyDTO is the body of DELETE /api/auth/passkeys/{id}.
type DeletePasskeyDTO struct {
	Password string `json:"password"`
}

// ChangePasswordRequestDTO is the body of PUT /api/auth/password.
type ChangePasswordRequestDTO struct {
	CurrentPassword string `json:"currentPassword"`
	NewPassword     string `json:"newPassword"`
}

// GuestRequestDTO creates or updates a guest; an empty password keeps it.
type GuestRequestDTO struct {
	Name     string   `json:"name,omitempty"`
	Password string   `json:"password,omitempty"`
	Tabs     []string `json:"tabs"`
	Disabled bool     `json:"disabled"`
}

// MemberRequestDTO creates or updates a member; an empty password keeps it.
type MemberRequestDTO struct {
	Name     string `json:"name,omitempty"`
	Password string `json:"password,omitempty"`
	Disabled bool   `json:"disabled"`
	// Role is "member" or "admin" (#434); empty keeps it.
	Role string `json:"role,omitempty"`
}

// GroupRequestDTO creates or updates a group.
type GroupRequestDTO struct {
	Name     string   `json:"name"`
	Accounts []string `json:"accounts"`
}

// PreferencesRequestDTO changes the admin's preferences (ADR 0018).
type PreferencesRequestDTO struct {
	PrivateByDefault bool `json:"privateByDefault"`
}

// TokenRequestDTO creates an API token; ExpiresInDays 0 means never.
type TokenRequestDTO struct {
	Name          string   `json:"name"`
	Scopes        []string `json:"scopes"`
	ExpiresInDays int      `json:"expiresInDays"`
}

// SSOSecondFactorDTO finishes an SSO sign-in that needs the local code.
type SSOSecondFactorDTO struct {
	Ticket string `json:"ticket"`
	Code   string `json:"code"`
}

// PasskeyRegistrationDTO carries navigator.credentials.create() (base64url).
type PasskeyRegistrationDTO struct {
	Name              string `json:"name"`
	ClientDataJSON    string `json:"clientDataJSON"`
	AttestationObject string `json:"attestationObject"`
}

// PasskeyLoginDTO carries navigator.credentials.get() (base64url) and the
// ticket from the password step.
type PasskeyLoginDTO struct {
	Ticket            string `json:"ticket"`
	CredentialID      string `json:"credentialId"`
	ClientDataJSON    string `json:"clientDataJSON"`
	AuthenticatorData string `json:"authenticatorData"`
	Signature         string `json:"signature"`
}

// KioskRequestDTO creates or changes a kiosk display (#50).
type KioskRequestDTO struct {
	Name          string   `json:"name"`
	Tabs          []string `json:"tabs"`
	Disabled      bool     `json:"disabled"`
	RotateSeconds int      `json:"rotateSeconds"`
	NightFrom     string   `json:"nightFrom"`
	NightTo       string   `json:"nightTo"`
	LargeText     bool     `json:"largeText"`
}

// KioskLoginDTO is the body of POST /api/auth/kiosk/login.
type KioskLoginDTO struct {
	Token string `json:"token"`
}

// InviteRequestDTO is the body of POST /api/auth/invites (#296).
type InviteRequestDTO struct {
	Name      string   `json:"name"`
	Role      string   `json:"role"`
	Tabs      []string `json:"tabs"`
	ValidDays int      `json:"validDays"`
}

// LinkTokenDTO is the body of POST /api/auth/link/inspect.
type LinkTokenDTO struct {
	Token string `json:"token"`
}

// AcceptLinkDTO is the body of POST /api/auth/link/accept.
type AcceptLinkDTO struct {
	Token    string `json:"token"`
	Password string `json:"password"`
}

// PasswordResetRequestDTO is the body of POST /api/auth/password-reset.
type PasswordResetRequestDTO struct {
	Name string `json:"name"`
}
