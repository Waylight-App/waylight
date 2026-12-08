package kernel

import "context"

// Alert is a one-off message for the user, e.g. a sign-in from a new device.
// Unlike an Observation it has no state: every alert is delivered once.
type Alert struct {
	// Kind selects the notification rule and severity: "security",
	// "reminder" (to-do reminders) or "briefing" (daily briefing).
	Kind string
	// Title and Body are rendered in the account language by the receivers
	// (RenderAlertText, #928).
	Title Text
	Body  Text
	// Urgent alerts are delivered with high priority.
	Urgent bool
	// Link is where the app opens when the notification is tapped, e.g.
	// "waylight://?widget=waste"; empty opens the app.
	Link string
	// Topic names the part of Waylight the alert is about, e.g. "waste", so
	// the app can give it its own notification channel; empty is general.
	Topic string
	// Private alerts are about a record that not every account may see;
	// receivers that everyone can read leave them out.
	Private bool
}

// AlertLanguage returns the language ("de", "en" or empty) that receivers
// render alert texts in (#928).
type AlertLanguage func(ctx context.Context) string

// AlertSink receives alerts (output port shared by modules).
type AlertSink interface {
	Alert(ctx context.Context, a Alert)
}

// DiscardAlerts is an AlertSink that ignores everything.
type DiscardAlerts struct{}

// Alert implements AlertSink.
func (DiscardAlerts) Alert(context.Context, Alert) {}

// AuditEvent is a security-relevant action performed in another module,
// e.g. restoring data, for the security event log of the auth module.
type AuditEvent struct {
	// Type is a stable identifier such as "data_imported".
	Type   string
	Detail string
}

// AuditSink records audit events (output port shared by modules).
type AuditSink interface {
	Audit(ctx context.Context, e AuditEvent)
}

// DiscardAudit is an AuditSink that ignores everything.
type DiscardAudit struct{}

// Audit implements AuditSink.
func (DiscardAudit) Audit(context.Context, AuditEvent) {}
