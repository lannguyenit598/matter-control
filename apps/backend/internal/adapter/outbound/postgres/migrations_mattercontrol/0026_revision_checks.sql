-- +goose Up
ALTER TABLE assignment_revisions DROP CONSTRAINT assignment_revisions_operation_check,
 ADD CHECK(operation IN ('split','plan','brief','appoint','approve','issue','confirm-source','answer','grant','revoke','submit','exposed','compare','decide','inspect','verify'));
CREATE TABLE contract_revision_checks (
 matter_id UUID NOT NULL, assignment_id UUID NOT NULL, revision BIGINT NOT NULL,
 decision_revision BIGINT NOT NULL, details JSONB NOT NULL,
 PRIMARY KEY(matter_id,assignment_id,revision),
 FOREIGN KEY(matter_id,assignment_id,revision) REFERENCES assignment_revisions,
 FOREIGN KEY(matter_id,assignment_id,decision_revision) REFERENCES contract_decision_sets
);
CREATE TABLE contract_check_files (
 matter_id UUID NOT NULL, assignment_id UUID NOT NULL, revision BIGINT NOT NULL,
 before_id UUID NOT NULL, editor UUID NOT NULL REFERENCES users,
 version_id UUID NOT NULL, digest TEXT NOT NULL CHECK(length(digest)=64),
 PRIMARY KEY(matter_id,assignment_id,revision,version_id),
 FOREIGN KEY(matter_id,assignment_id,revision) REFERENCES contract_revision_checks,
 FOREIGN KEY(matter_id,before_id) REFERENCES document_versions(matter_id,id),
 FOREIGN KEY(matter_id,version_id) REFERENCES document_versions(matter_id,id)
);
CREATE TRIGGER contract_revision_checks_immutable BEFORE UPDATE OR DELETE ON contract_revision_checks FOR EACH ROW EXECUTE FUNCTION forbid_mutation();
CREATE TRIGGER contract_check_files_immutable BEFORE UPDATE OR DELETE ON contract_check_files FOR EACH ROW EXECUTE FUNCTION forbid_mutation();
-- +goose Down
DROP TABLE contract_check_files, contract_revision_checks;
ALTER TABLE assignment_revisions DROP CONSTRAINT assignment_revisions_operation_check,
 ADD CHECK(operation IN ('split','plan','brief','appoint','approve','issue','confirm-source','answer','grant','revoke','submit','exposed','compare','decide'));
