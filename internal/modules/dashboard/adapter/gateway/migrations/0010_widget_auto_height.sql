-- Dynamic height (#1047): the web view takes the widget's height from its
-- content; h stays as stored for when the option is off.
ALTER TABLE dashboard_widgets ADD COLUMN auto_height INTEGER NOT NULL DEFAULT 0;
