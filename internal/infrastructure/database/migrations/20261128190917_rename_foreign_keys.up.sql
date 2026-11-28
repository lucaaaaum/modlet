-- rename "mcp_tools" foreign key
ALTER TABLE "mcp_tools" RENAME COLUMN "mcp_tool_mcp_server" TO "mcp_server_id";
ALTER INDEX "mcptool_name_mcp_tool_mcp_server" RENAME TO "mcptool_name_mcp_server_id";
-- rename "mcp_tool_calls" foreign key
ALTER TABLE "mcp_tool_calls" RENAME COLUMN "mcp_tool_call_mcp_tool" TO "mcp_tool_id";
-- rename "profiles" foreign key
ALTER TABLE "profiles" RENAME COLUMN "profile_provider" TO "provider_id";
-- rename "reports" foreign keys
ALTER TABLE "reports" RENAME COLUMN "report_category" TO "category_id";
ALTER TABLE "reports" RENAME COLUMN "report_provider" TO "provider_id";
ALTER TABLE "reports" RENAME COLUMN "report_profile" TO "profile_id";
-- rename "reviews" foreign key
ALTER TABLE "reviews" RENAME COLUMN "report_reviews" TO "report_id";
