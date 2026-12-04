-- create "webhooks" table
CREATE TABLE "webhooks" ("id" uuid NOT NULL, "created_at" timestamptz NOT NULL, "updated_at" timestamptz NOT NULL, "name" character varying(100) NOT NULL, "url" character varying(2000) NOT NULL, "description" character varying(500) NULL, "secret" character varying(100) NOT NULL, "status" character varying NOT NULL DEFAULT 'active', PRIMARY KEY ("id"));
-- create index "webhooks_name_key" to table: "webhooks"
CREATE UNIQUE INDEX "webhooks_name_key" ON "webhooks" ("name");
