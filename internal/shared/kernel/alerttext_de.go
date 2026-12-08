package kernel

// germanAlerts maps the English templates of alert texts to LanguageGerman.
var germanAlerts = map[string]string{
	verbatimAlertTemplate: verbatimAlertTemplate,

	"Off-site backup failed":   "Externes Backup fehlgeschlagen",
	"Database restore started": "Wiederherstellung der Datenbank gestartet",
	"Waylight restarts with a restored backup. The state before is kept as the backup {name} and as waylight.db.before-restore.": "Waylight startet mit einem wiederhergestellten Backup neu. Der Stand davor bleibt als Backup {name} und als waylight.db.before-restore erhalten.",

	"To-do due today.":                         "To-do heute fällig.",
	"To-do due tomorrow.":                      "To-do morgen fällig.",
	"To-do overdue since {dueDate}.":           "To-do überfällig seit {dueDate}.",
	"To-do due on {dueDate} (in {days} days).": "To-do fällig am {dueDate} (in {days} Tagen).",

	"A private contract": "Ein privater Vertrag",
	"A private to-do":    "Ein privates To-do",
	"Cancel by {deadlineDate} to end the contract on {endDate}.":                                          "Bis {deadlineDate} kündigen, damit der Vertrag am {endDate} endet.",
	"Cancel by {deadlineDate} to end the contract on {endDate}. Otherwise it renews for 1 month.":         "Bis {deadlineDate} kündigen, damit der Vertrag am {endDate} endet. Sonst verlängert er sich um 1 Monat.",
	"Cancel by {deadlineDate} to end the contract on {endDate}. Otherwise it renews for {months} months.": "Bis {deadlineDate} kündigen, damit der Vertrag am {endDate} endet. Sonst verlängert er sich um {months} Monate.",

	"Birthday today.":    "Hat heute Geburtstag.",
	"Turns {age} today.": "Wird heute {age}.",

	"New sign-in to {instance}":                                         "Neue Anmeldung bei {instance}",
	"A new device signed in from {ip}: {agent}":                         "Ein neues Gerät hat sich von {ip} angemeldet: {agent}",
	"{instance}: repeated failed logins":                                "{instance}: wiederholt fehlgeschlagene Anmeldungen",
	"Logins from {ip} are temporarily blocked after repeated failures.": "Anmeldungen von {ip} sind nach wiederholten Fehlversuchen vorübergehend gesperrt.",

	"Tomorrow: {types}": "Morgen: {types}",
	"Waste collection tomorrow. Put the bins out tonight.": "Morgen ist Müllabfuhr. Stell die Tonnen heute Abend raus.",
}
