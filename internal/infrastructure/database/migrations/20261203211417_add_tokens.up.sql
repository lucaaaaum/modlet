-- create "tokens" table
CREATE TABLE "tokens" ("id" uuid NOT NULL, "created_at" timestamptz NOT NULL, "updated_at" timestamptz NOT NULL, "name" character varying(100) NOT NULL, "token_hash" bytea NOT NULL, "expires_at" timestamptz NULL, "status" character varying NOT NULL DEFAULT 'active', "revoked_at" timestamptz NULL, PRIMARY KEY ("id"), CONSTRAINT "tokens_revoked_at_iff_revoked" CHECK (((status)::text = 'revoked'::text) = (revoked_at IS NOT NULL)));
-- create index "tokens_name_key" to table: "tokens"
CREATE UNIQUE INDEX "tokens_name_key" ON "tokens" ("name");
-- create index "tokens_token_hash_key" to table: "tokens"
CREATE UNIQUE INDEX "tokens_token_hash_key" ON "tokens" ("token_hash");
