-- modify "reports" table
ALTER TABLE "reports" DROP COLUMN "model", DROP COLUMN "effort", DROP COLUMN "provider_id";
-- drop "report_mcp_servers" table
DROP TABLE "report_mcp_servers";
