-- create "mcp_servers" table
CREATE TABLE "mcp_servers" ("id" uuid NOT NULL, "created_at" timestamptz NOT NULL, "updated_at" timestamptz NOT NULL, "name" character varying(100) NOT NULL, "description" character varying(500) NULL, "url" character varying(200) NOT NULL, "status" character varying NOT NULL DEFAULT 'active', PRIMARY KEY ("id"));
-- create index "mcp_servers_name_key" to table: "mcp_servers"
CREATE UNIQUE INDEX "mcp_servers_name_key" ON "mcp_servers" ("name");
-- create index "mcp_servers_url_key" to table: "mcp_servers"
CREATE UNIQUE INDEX "mcp_servers_url_key" ON "mcp_servers" ("url");
-- create "mcp_tools" table
CREATE TABLE "mcp_tools" ("id" uuid NOT NULL, "created_at" timestamptz NOT NULL, "updated_at" timestamptz NOT NULL, "name" character varying(250) NOT NULL, "description" character varying(500) NULL, "version" character varying(50) NOT NULL, "mcp_tool_mcp_server" uuid NOT NULL, PRIMARY KEY ("id"), CONSTRAINT "mcp_tools_mcp_servers_mcp_server" FOREIGN KEY ("mcp_tool_mcp_server") REFERENCES "mcp_servers" ("id") ON UPDATE NO ACTION ON DELETE CASCADE);
-- create index "mcptool_name_mcp_tool_mcp_server" to table: "mcp_tools"
CREATE UNIQUE INDEX "mcptool_name_mcp_tool_mcp_server" ON "mcp_tools" ("name", "mcp_tool_mcp_server");
-- create "mcp_tool_calls" table
CREATE TABLE "mcp_tool_calls" ("id" uuid NOT NULL, "created_at" timestamptz NOT NULL, "updated_at" timestamptz NOT NULL, "mcp_tool_call_mcp_tool" uuid NOT NULL, PRIMARY KEY ("id"), CONSTRAINT "mcp_tool_calls_mcp_tools_mcp_tool" FOREIGN KEY ("mcp_tool_call_mcp_tool") REFERENCES "mcp_tools" ("id") ON UPDATE NO ACTION ON DELETE CASCADE);
-- create "providers" table
CREATE TABLE "providers" ("id" uuid NOT NULL, "created_at" timestamptz NOT NULL, "updated_at" timestamptz NOT NULL, "name" character varying(50) NOT NULL, "kind" character varying NOT NULL, "description" character varying(500) NULL, "base_url" character varying(200) NULL, "api_key" character varying(500) NULL, "status" character varying NOT NULL DEFAULT 'active', PRIMARY KEY ("id"));
-- create index "providers_name_key" to table: "providers"
CREATE UNIQUE INDEX "providers_name_key" ON "providers" ("name");
-- create "profiles" table
CREATE TABLE "profiles" ("id" uuid NOT NULL, "created_at" timestamptz NOT NULL, "updated_at" timestamptz NOT NULL, "name" character varying(100) NOT NULL, "description" character varying(500) NULL, "model" character varying(200) NOT NULL, "effort" character varying NULL, "system_prompt" character varying(20000) NULL, "max_steps" bigint NOT NULL DEFAULT 10, "status" character varying NOT NULL DEFAULT 'active', "profile_provider" uuid NOT NULL, PRIMARY KEY ("id"), CONSTRAINT "profiles_providers_provider" FOREIGN KEY ("profile_provider") REFERENCES "providers" ("id") ON UPDATE NO ACTION ON DELETE RESTRICT);
-- create index "profiles_name_key" to table: "profiles"
CREATE UNIQUE INDEX "profiles_name_key" ON "profiles" ("name");
-- create "profile_mcp_servers" table
CREATE TABLE "profile_mcp_servers" ("profile_id" uuid NOT NULL, "mcp_server_id" uuid NOT NULL, PRIMARY KEY ("profile_id", "mcp_server_id"), CONSTRAINT "profile_mcp_servers_mcp_server_id" FOREIGN KEY ("mcp_server_id") REFERENCES "mcp_servers" ("id") ON UPDATE NO ACTION ON DELETE CASCADE, CONSTRAINT "profile_mcp_servers_profile_id" FOREIGN KEY ("profile_id") REFERENCES "profiles" ("id") ON UPDATE NO ACTION ON DELETE CASCADE);
-- create "report_categories" table
CREATE TABLE "report_categories" ("id" uuid NOT NULL, "created_at" timestamptz NOT NULL, "updated_at" timestamptz NOT NULL, "name" character varying(100) NOT NULL, "description" character varying(500) NULL, PRIMARY KEY ("id"));
-- create index "report_categories_name_key" to table: "report_categories"
CREATE UNIQUE INDEX "report_categories_name_key" ON "report_categories" ("name");
-- create "reports" table
CREATE TABLE "reports" ("id" uuid NOT NULL, "created_at" timestamptz NOT NULL, "updated_at" timestamptz NOT NULL, "severity" character varying NOT NULL DEFAULT 'medium', "payload" jsonb NOT NULL, "reviewed_at" timestamptz NULL, "resolved_at" timestamptz NULL, "status" character varying NOT NULL DEFAULT 'pending', "model" character varying(200) NOT NULL, "effort" character varying NULL, "report_category" uuid NULL, "report_provider" uuid NOT NULL, "report_profile" uuid NULL, PRIMARY KEY ("id"), CONSTRAINT "reports_profiles_profile" FOREIGN KEY ("report_profile") REFERENCES "profiles" ("id") ON UPDATE NO ACTION ON DELETE RESTRICT, CONSTRAINT "reports_providers_provider" FOREIGN KEY ("report_provider") REFERENCES "providers" ("id") ON UPDATE NO ACTION ON DELETE RESTRICT, CONSTRAINT "reports_report_categories_category" FOREIGN KEY ("report_category") REFERENCES "report_categories" ("id") ON UPDATE NO ACTION ON DELETE SET NULL);
-- create "report_mcp_servers" table
CREATE TABLE "report_mcp_servers" ("report_id" uuid NOT NULL, "mcp_server_id" uuid NOT NULL, PRIMARY KEY ("report_id", "mcp_server_id"), CONSTRAINT "report_mcp_servers_mcp_server_id" FOREIGN KEY ("mcp_server_id") REFERENCES "mcp_servers" ("id") ON UPDATE NO ACTION ON DELETE CASCADE, CONSTRAINT "report_mcp_servers_report_id" FOREIGN KEY ("report_id") REFERENCES "reports" ("id") ON UPDATE NO ACTION ON DELETE CASCADE);
-- create "reviews" table
CREATE TABLE "reviews" ("id" uuid NOT NULL, "created_at" timestamptz NOT NULL, "updated_at" timestamptz NOT NULL, "report_summary" character varying(500) NOT NULL, "review_summary" character varying(500) NOT NULL, "status" character varying NOT NULL DEFAULT 'inconclusive', "report_reviews" uuid NOT NULL, PRIMARY KEY ("id"), CONSTRAINT "reviews_reports_reviews" FOREIGN KEY ("report_reviews") REFERENCES "reports" ("id") ON UPDATE NO ACTION ON DELETE CASCADE);
