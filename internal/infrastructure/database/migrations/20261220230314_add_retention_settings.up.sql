-- modify "system_settings" table
ALTER TABLE "system_settings" ADD COLUMN "retention_positive_days" bigint NULL, ADD COLUMN "retention_negative_days" bigint NULL, ADD COLUMN "retention_inconclusive_days" bigint NULL, ADD COLUMN "retention_unreviewed_days" bigint NULL;
