-- +goose Up
ALTER TABLE assignment_revisions DROP CONSTRAINT assignment_revisions_operation_check,
 ADD CHECK(operation IN ('split','plan','brief','appoint','approve','issue','confirm-source','answer','grant','revoke','submit','exposed','compare','decide','inspect','verify','preflight','approve-dispatch','sent','discrepancy'));
CREATE TABLE contract_dispatches (
 matter_id UUID NOT NULL, assignment_id UUID NOT NULL, revision BIGINT NOT NULL,
 check_revision BIGINT NOT NULL, details JSONB NOT NULL,
 PRIMARY KEY(matter_id,assignment_id,revision),
 FOREIGN KEY(matter_id,assignment_id,revision) REFERENCES assignment_revisions,
 FOREIGN KEY(matter_id,assignment_id,check_revision) REFERENCES contract_revision_checks
);
CREATE TABLE contract_dispatch_files (
 matter_id UUID NOT NULL, assignment_id UUID NOT NULL, revision BIGINT NOT NULL,

 version_id UUID NOT NULL, digest TEXT NOT NULL CHECK(length(digest)=64),
 PRIMARY KEY(matter_id,assignment_id,revision,version_id),
 FOREIGN KEY(matter_id,assignment_id,revision) REFERENCES contract_dispatches,

 FOREIGN KEY(matter_id,version_id) REFERENCES document_versions(matter_id,id)
);
CREATE TRIGGER contract_dispatches_immutable BEFORE UPDATE OR DELETE ON contract_dispatches FOR EACH ROW EXECUTE FUNCTION forbid_mutation();
CREATE TRIGGER contract_dispatch_files_immutable BEFORE UPDATE OR DELETE ON contract_dispatch_files FOR EACH ROW EXECUTE FUNCTION forbid_mutation();
-- +goose Down
DROP TABLE contract_dispatch_files, contract_dispatches;
ALTER TABLE assignment_revisions DROP CONSTRAINT assignment_revisions_operation_check,
 ADD CHECK(operation IN ('split','plan','brief','appoint','approve','issue','confirm-source','answer','grant','revoke','submit','exposed','compare','decide','inspect','verify'));
