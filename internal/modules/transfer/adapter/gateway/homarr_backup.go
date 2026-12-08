package gateway

import (
	"archive/zip"
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"slices"
	"strings"
	"time"

	"waylight/internal/modules/transfer/domain"
	"waylight/internal/shared/kernel"
)

// The backup of Homarr (Manage → Tools → Backup, since 1.65) is a ZIP with
// the SQLite database and metadata.json. Only the database member is opened:
// metadata.json holds the key that decrypts the stored credentials, and the
// tables with credentials are never queried.
const (
	zipMagic          = "PK\x03\x04"
	homarrDatabase    = "db.sqlite"
	maxArchiveMembers = 16
	maxDatabaseBytes  = 64 << 20
	maxOptionsChars   = 64 << 10
	maxWidgetItems    = 200
	maxOtherKinds     = 50
	maxKindChars      = 40
	// maxNamedApps is how many apps without a link are listed by name.
	maxNamedApps = 50
	// databaseTimeout stops a crafted database from keeping a request busy.
	databaseTimeout = 10 * time.Second
	// directBookmark marks a bookmark entry that is an address rather than
	// the ID of an app.
	directBookmark = "url:"
)

var (
	errNotBackup = kernel.NewValidationError("file", "This is not a readable Homarr backup. Download it in Homarr under Manage, Tools, Backup.")
	errTooLarge  = kernel.NewValidationErrorf("file", "The database in the backup is larger than {limit} MB.", "limit", maxDatabaseBytes>>20)
)

func (h Homarr) parseBackup(ctx context.Context, data []byte) (domain.ImportPlan, error) {
	database, err := backupDatabase(data)
	if err != nil {
		return domain.ImportPlan{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, databaseTimeout)
	defer cancel()
	plan := domain.ImportPlan{Source: "Homarr", Notes: []string{
		"Boards, sections and positions are not carried over; supported widgets go to one new tab.",
		"Integrations and their credentials are not imported; connect services in the settings instead.",
	}}
	// Only what reading the content reports is the fault of the file.
	var contentErr error
	err = h.ReadDatabase(ctx, database, func(c *sql.Conn) error {
		for _, read := range []func(context.Context, *sql.Conn, *domain.ImportPlan) error{requireTables, homarrApps, homarrWidgets, homarrOtherWidgets} {
			if contentErr = read(ctx, c, &plan); contentErr != nil {
				break
			}
		}
		return contentErr
	})
	switch {
	case err == nil:
		return plan, nil
	case ctx.Err() != nil:
		return domain.ImportPlan{}, fmt.Errorf("read Homarr backup: %w", ctx.Err())
	case contentErr == nil:
		return domain.ImportPlan{}, fmt.Errorf("read Homarr backup: %w", err)
	}
	// The driver's text would only describe the inside of the file.
	return domain.ImportPlan{}, errNotBackup
}

// backupDatabase reads the one member that is needed into memory. Member
// names are only compared, never used as paths, and the size is bounded
// while reading because the declared size can lie.
func backupDatabase(data []byte) ([]byte, error) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil || len(zr.File) > maxArchiveMembers {
		return nil, errNotBackup
	}
	i := slices.IndexFunc(zr.File, func(f *zip.File) bool { return f.Name == homarrDatabase })
	if i < 0 {
		return nil, errNotBackup
	}
	r, err := zr.File[i].Open()
	if err != nil {
		return nil, errNotBackup
	}
	defer func() { _ = r.Close() }()
	out, err := io.ReadAll(io.LimitReader(r, maxDatabaseBytes+1))
	if err != nil {
		return nil, errNotBackup
	}
	if len(out) > maxDatabaseBytes {
		return nil, errTooLarge
	}
	return out, nil
}

// requireTables insists on plain tables with stored columns: a view, virtual
// table or generated column could compute without limit when read. PRAGMA
// statements are used because a table of the file cannot shadow them.
func requireTables(ctx context.Context, c *sql.Conn, _ *domain.ImportPlan) error {
	plain := 0
	err := eachRow(ctx, c, func(rows *sql.Rows) error {
		var schema, name, kind string
		var columns, withoutRowID, strict int
		if err := rows.Scan(&schema, &name, &kind, &columns, &withoutRowID, &strict); err != nil {
			return err
		}
		if (name == "app" || name == "item") && kind == "table" {
			plain++
		}
		return nil
	}, "PRAGMA main.table_list")
	if err == nil && plain != 2 {
		return errNotBackup
	}
	for _, query := range []string{"PRAGMA main.table_xinfo(app)", "PRAGMA main.table_xinfo(item)"} {
		if err != nil {
			break
		}
		err = eachRow(ctx, c, func(rows *sql.Rows) error {
			var id, notNull, primaryKey, hidden int
			var name, kind string
			var fallback sql.NullString
			if err := rows.Scan(&id, &name, &kind, &notNull, &fallback, &primaryKey, &hidden); err != nil {
				return err
			}
			if hidden != 0 {
				return errNotBackup
			}
			return nil
		}, query)
	}
	return err
}

// eachRow runs query and hands every row to scan.
func eachRow(ctx context.Context, c *sql.Conn, scan func(*sql.Rows) error, query string, args ...any) error {
	rows, err := c.QueryContext(ctx, query, args...)
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		if err := scan(rows); err != nil {
			return err
		}
	}
	return rows.Err()
}

func homarrApps(ctx context.Context, c *sql.Conn, plan *domain.ImportPlan) error {
	// One character more than allowed tells an address that was cut off.
	const text = domain.MaxImportURLBytes + 1
	unusable := 0
	// No LIMIT: apps without a usable link must not count against the
	// number of tiles.
	err := eachRow(ctx, c, func(rows *sql.Rows) error {
		var name, description, icon, href string
		if err := rows.Scan(&name, &description, &icon, &href); err != nil {
			return err
		}
		switch {
		case !isHTTP(href) || len(strings.TrimSpace(href)) > domain.MaxImportURLBytes:
			if unusable++; unusable <= maxNamedApps {
				plan.Warnings = append(plan.Warnings, fmt.Sprintf("App %s skipped: it has no http(s) link.", name))
			}
		case len(plan.Tiles) <= domain.MaxImportTiles: // one more, so that the plan reports the cut
			plan.Tiles = append(plan.Tiles, domain.ImportTile{Name: name, URL: href, Icon: iconURL(icon, name, plan), Description: description})
		}
		return nil
	}, `SELECT substr(coalesce(name, ''), 1, ?), substr(coalesce(description, ''), 1, ?),
		substr(coalesce(icon_url, ''), 1, ?), substr(coalesce(href, ''), 1, ?)
		FROM app ORDER BY name, id`, text, text, text, text)
	if unusable > maxNamedApps {
		plan.Notes = append(plan.Notes, fmt.Sprintf("%d apps without an http(s) link are skipped.", unusable))
	}
	return err
}

// homarrOptions are the widget options that have a counterpart. Homarr
// stores them as superjson, with the plain values under "json".
type homarrOptions struct {
	JSON struct {
		Title    string   `json:"title"`
		Items    []string `json:"items"`
		Location *struct {
			Name      string  `json:"name"`
			Latitude  float64 `json:"latitude"`
			Longitude float64 `json:"longitude"`
		} `json:"location"`
	} `json:"json"`
}

func homarrWidgets(ctx context.Context, c *sql.Conn, plan *domain.ImportPlan) error {
	n, clock, places := 0, false, map[[2]float64]bool{}
	return eachRow(ctx, c, func(rows *sql.Rows) error {
		var kind, raw string
		var size int
		if err := rows.Scan(&kind, &raw, &size); err != nil {
			return err
		}
		if n++; n > maxWidgetItems {
			plan.Notes = append(plan.Notes, fmt.Sprintf("Only the first %d clock, weather and bookmark widgets are read.", maxWidgetItems))
			return nil
		}
		if size > maxOptionsChars {
			plan.Warnings = append(plan.Warnings, fmt.Sprintf("Widget %s skipped: its settings are too large.", kind))
			return nil
		}
		var o homarrOptions
		if err := json.Unmarshal([]byte(raw), &o); err != nil {
			plan.Warnings = append(plan.Warnings, fmt.Sprintf("Widget %s skipped: its settings cannot be read.", kind))
			return nil
		}
		switch kind {
		case "clock":
			if !clock {
				clock = true
				plan.Widgets = append(plan.Widgets, domain.ImportWidget{Kind: "clock"})
			}
		case "weather":
			l := o.JSON.Location
			if l == nil || (l.Latitude == 0 && l.Longitude == 0) {
				plan.Warnings = append(plan.Warnings, "Widget weather skipped: it has no location.")
				return nil
			}
			if at := [2]float64{l.Latitude, l.Longitude}; !places[at] {
				places[at] = true
				plan.Widgets = append(plan.Widgets, weather(l.Name, l.Latitude, l.Longitude))
			}
		case "bookmarks":
			homarrBookmarks(o.JSON.Title, o.JSON.Items, plan)
		}
		return nil
	}, `SELECT kind, substr(coalesce(options, ''), 1, ?), length(coalesce(options, '')) FROM item
		WHERE kind IN ('clock', 'weather', 'bookmarks') ORDER BY id LIMIT ?`, maxOptionsChars, maxWidgetItems+1)
}

// homarrBookmarks takes the addresses entered directly into a bookmarks
// widget; its other entries are apps, which become tiles.
func homarrBookmarks(title string, entries []string, plan *domain.ImportPlan) {
	folder := domain.ImportFolder{Name: title}
	for _, e := range entries {
		link, direct := strings.CutPrefix(e, directBookmark)
		switch {
		case !direct:
		case !isHTTP(link):
			plan.Warnings = append(plan.Warnings, fmt.Sprintf("Bookmark %s skipped: it has no http(s) link.", withoutUser(link)))
		case len(folder.Links) <= domain.MaxImportLinks:
			folder.Links = append(folder.Links, domain.ImportLink{Title: hostOf(link), URL: link})
		}
	}
	if len(folder.Links) > 0 {
		plan.Folders = append(plan.Folders, folder)
	}
}

// hostOf labels a bookmark that has no title of its own, as Homarr does.
func hostOf(link string) string {
	u, err := url.Parse(strings.TrimSpace(link))
	if err != nil {
		return ""
	}
	return u.Hostname()
}

func homarrOtherWidgets(ctx context.Context, c *sql.Conn, plan *domain.ImportPlan) error {
	return eachRow(ctx, c, func(rows *sql.Rows) error {
		var kind string
		var n int
		if err := rows.Scan(&kind, &n); err != nil {
			return err
		}
		plan.Notes = append(plan.Notes, fmt.Sprintf("Widget %s skipped (%d): Waylight has no counterpart.", kind, n))
		return nil
	}, `SELECT substr(coalesce(kind, ''), 1, ?), count(*) FROM item
		WHERE kind NOT IN ('app', 'clock', 'weather', 'bookmarks') GROUP BY 1 ORDER BY 1 LIMIT ?`, maxKindChars, maxOtherKinds)
}
