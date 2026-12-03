-- modify "reviews" table
ALTER TABLE "reviews" ADD COLUMN "attempt_id" uuid NOT NULL, ADD CONSTRAINT "reviews_report_attempts_review" FOREIGN KEY ("attempt_id") REFERENCES "report_attempts" ("id") ON UPDATE NO ACTION ON DELETE CASCADE;
-- create index "reviews_attempt_id_key" to table: "reviews"
CREATE UNIQUE INDEX "reviews_attempt_id_key" ON "reviews" ("attempt_id");
