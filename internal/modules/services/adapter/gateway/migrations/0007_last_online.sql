-- Time of the latest successful check per service, shown as "last
-- reachable" while the service is down (#1105). The history keeps points
-- only for a short time; this row survives longer outages.
CREATE TABLE services_last_online (
    service_id TEXT PRIMARY KEY REFERENCES services (id) ON DELETE CASCADE,
    online_at  TEXT NOT NULL
);
