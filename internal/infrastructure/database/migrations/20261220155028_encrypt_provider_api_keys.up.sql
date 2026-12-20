-- modify "providers" table
ALTER TABLE "providers" DROP COLUMN "api_key", ADD COLUMN "encrypted_api_key" bytea NULL;
