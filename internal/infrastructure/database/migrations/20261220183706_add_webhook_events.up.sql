-- modify "webhooks" table
ALTER TABLE "webhooks" ADD COLUMN "global" boolean NOT NULL DEFAULT false, ADD COLUMN "events" jsonb NULL;
