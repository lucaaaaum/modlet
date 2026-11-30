-- modify "reports" table
ALTER TABLE "reports" DROP COLUMN "severity", DROP COLUMN "category_id";
-- drop "report_categories" table
DROP TABLE "report_categories";
