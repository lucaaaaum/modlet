-- create "groups" table
CREATE TABLE "groups" ("id" uuid NOT NULL, "created_at" timestamptz NOT NULL, "updated_at" timestamptz NOT NULL, "name" character varying(100) NOT NULL, "description" character varying(500) NULL, "permissions" jsonb NULL, "builtin" boolean NOT NULL DEFAULT false, PRIMARY KEY ("id"));
-- create index "groups_name_key" to table: "groups"
CREATE UNIQUE INDEX "groups_name_key" ON "groups" ("name");
-- the built-in groups, whose permissions are defined in the code
INSERT INTO "groups" ("id", "created_at", "updated_at", "name", "description", "builtin") VALUES
  ('019b3d10-0000-7000-8000-000000000001', now(), now(), 'administrator', 'Everything, tokens and groups included.', true),
  ('019b3d10-0000-7000-8000-000000000002', now(), now(), 'moderation', 'Registers reports and reads them with their reviews.', true),
  ('019b3d10-0000-7000-8000-000000000003', now(), now(), 'read', 'Reads everything and changes nothing.', true),
  ('019b3d10-0000-7000-8000-000000000004', now(), now(), 'maintenance', 'Reads everything, and manages reports and settings.', true);
-- modify "tokens" table: the tokens issued so far had full access
ALTER TABLE "tokens" ADD COLUMN "group_id" uuid NULL;
UPDATE "tokens" SET "group_id" = '019b3d10-0000-7000-8000-000000000001';
ALTER TABLE "tokens" ALTER COLUMN "group_id" SET NOT NULL, ADD CONSTRAINT "tokens_groups_tokens" FOREIGN KEY ("group_id") REFERENCES "groups" ("id") ON UPDATE NO ACTION ON DELETE RESTRICT;
