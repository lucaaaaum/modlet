-- modify "report_attempts" table
ALTER TABLE "report_attempts" ADD COLUMN "input_tokens" bigint NOT NULL DEFAULT 0, ADD COLUMN "output_tokens" bigint NOT NULL DEFAULT 0, ADD COLUMN "reasoning_tokens" bigint NOT NULL DEFAULT 0, ADD COLUMN "cache_creation_tokens" bigint NOT NULL DEFAULT 0, ADD COLUMN "cache_read_tokens" bigint NOT NULL DEFAULT 0;
