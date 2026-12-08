-- Sample rows in the shape Homarr writes them: widget options are superjson.
INSERT INTO app (id, name, description, icon_url, href, ping_url) VALUES
  ('a1', 'Jellyfin', 'Movies and series', 'https://icons.example.org/jellyfin.svg', 'https://jellyfin.example.org', 'http://jellyfin:8096'),
  ('a2', 'Router', NULL, '/api/user-medias/m1', 'http://192.168.1.1', NULL),
  ('a3', 'No link', NULL, 'https://icons.example.org/none.svg', NULL, NULL),
  ('a4', 'Script', NULL, '', 'javascript:alert(1)', NULL);
INSERT INTO item (id, board_id, kind, options) VALUES
  ('i1', 'b1', 'app', '{"json": {"appId": "a1"}}'),
  ('i2', 'b1', 'clock', '{"json": {"is24HourFormat": true}}'),
  ('i3', 'b2', 'clock', '{"json": {}}'),
  ('i4', 'b1', 'weather', '{"json": {"location": {"name": "Berlin", "latitude": 52.52, "longitude": 13.405}}}'),
  ('i5', 'b1', 'weather', '{"json": {}}'),
  ('i6', 'b1', 'bookmarks', '{"json": {"title": "Reading", "items": ["a1", "url:https://docs.example.org/start", "url:ftp://files.example.org"]}}'),
  ('i7', 'b1', 'downloads', '{"json": {}}'),
  ('i8', 'b2', 'downloads', '{"json": {}}'),
  ('i9', 'b1', 'bookmarks', 'not json');
