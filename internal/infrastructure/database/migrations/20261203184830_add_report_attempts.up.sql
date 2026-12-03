-- create "report_attempts" table
CREATE TABLE "report_attempts" ("id" uuid NOT NULL, "created_at" timestamptz NOT NULL, "updated_at" timestamptz NOT NULL, "status" character varying NOT NULL, "error" character varying(2000) NULL, "started_at" timestamptz NOT NULL, "finished_at" timestamptz NOT NULL, "report_id" uuid NOT NULL, PRIMARY KEY ("id"), CONSTRAINT "report_attempts_reports_attempts" FOREIGN KEY ("report_id") REFERENCES "reports" ("id") ON UPDATE NO ACTION ON DELETE CASCADE, CONSTRAINT "report_attempts_error_iff_failed" CHECK (((status)::text = 'failed'::text) = (error IS NOT NULL)));
-- drop "report_failures" table
DROP TABLE "report_failures";
