-- Tables of the Homarr 1.x SQLite database that the import reads, taken from
-- the migrations of homarr-labs/homarr at v2.16.0 (packages/db/migrations/sqlite).
CREATE TABLE `app` (
	`id` text PRIMARY KEY NOT NULL,
	`name` text NOT NULL,
	`description` text,
	`icon_url` text NOT NULL,
	`href` text
, `ping_url` text, "docker_container" text);
CREATE TABLE "item" (
	`id` text PRIMARY KEY NOT NULL,
	`board_id` text NOT NULL,
	`kind` text NOT NULL,
	`options` text DEFAULT '{"json": {}}' NOT NULL,
	`advanced_options` text DEFAULT '{"json": {}}' NOT NULL,
	FOREIGN KEY (`board_id`) REFERENCES `board`(`id`) ON UPDATE no action ON DELETE cascade
);
