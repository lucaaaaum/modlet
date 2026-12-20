-- create "system_settings" table
CREATE TABLE "system_settings" ("id" uuid NOT NULL, "created_at" timestamptz NOT NULL, "updated_at" timestamptz NOT NULL, "default_system_prompt" character varying(20000) NULL, "prompt_injection_guard" boolean NULL, PRIMARY KEY ("id"));
