-- modify "profiles" table
ALTER TABLE "profiles" ADD COLUMN "extra_review_schema" jsonb NULL;
-- modify "report_configurations" table
ALTER TABLE "report_configurations" ADD COLUMN "extra_review_schema" jsonb NULL;
-- modify "reviews" table
ALTER TABLE "reviews" ADD COLUMN "extra" jsonb NULL;
