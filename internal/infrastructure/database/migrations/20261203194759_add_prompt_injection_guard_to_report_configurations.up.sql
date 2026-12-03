-- modify "report_configurations" table
ALTER TABLE "report_configurations" ADD COLUMN "prompt_injection_guard" boolean NOT NULL;
