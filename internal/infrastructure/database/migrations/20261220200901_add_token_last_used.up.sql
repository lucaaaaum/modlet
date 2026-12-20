-- modify "tokens" table
ALTER TABLE "tokens" ADD COLUMN "last_used_at" timestamptz NULL;
