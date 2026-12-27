-- +goose Up
ALTER TABLE assignment_revisions DROP CONSTRAINT assignment_revisions_operation_check,
 ADD CHECK(operation IN ('split','plan','brief','appoint','approve','issue','confirm-source','answer','grant','revoke','submit','exposed','compare','decide'));
CREATE TABLE contract_decision_sets (
 matter_id UUID NOT NULL, assignment_id UUID NOT NULL, revision BIGINT NOT NULL,
 package_id UUID NOT NULL, appointment_revision BIGINT NOT NULL, approval_revision BIGINT NOT NULL,
 PRIMARY KEY(matter_id,assignment_id,revision),
 FOREIGN KEY(matter_id,assignment_id,revision) REFERENCES assignment_revisions,
 FOREIGN KEY(matter_id,assignment_id,package_id) REFERENCES review_packages(matter_id,assignment_id,id),
 FOREIGN KEY(matter_id,assignment_id,appointment_revision) REFERENCES assignment_appointments,
 FOREIGN KEY(matter_id,assignment_id,approval_revision) REFERENCES assignment_approvals
);
ALTER TABLE contract_issue_revisions ADD CONSTRAINT issue_revision_identity UNIQUE (matter_id,assignment_id,issue_id,revision);
CREATE TABLE contract_decisions (
 matter_id UUID NOT NULL, assignment_id UUID NOT NULL, revision BIGINT NOT NULL, issue_id UUID NOT NULL,
 issue_revision BIGINT NOT NULL, ordinal INT NOT NULL, choice TEXT NOT NULL CHECK(choice IN ('KEEP','REVISE','ADD','REMOVE','REJECT','ESCALATE','DEFER')),
 terms JSONB NOT NULL, PRIMARY KEY(matter_id,assignment_id,revision,issue_id),
 FOREIGN KEY(matter_id,assignment_id,revision) REFERENCES contract_decision_sets,
 FOREIGN KEY(matter_id,assignment_id,issue_id,issue_revision) REFERENCES contract_issue_revisions(matter_id,assignment_id,issue_id,revision)
);
CREATE TRIGGER contract_decision_sets_immutable BEFORE UPDATE OR DELETE ON contract_decision_sets FOR EACH ROW EXECUTE FUNCTION forbid_mutation();
CREATE TRIGGER contract_decisions_immutable BEFORE UPDATE OR DELETE ON contract_decisions FOR EACH ROW EXECUTE FUNCTION forbid_mutation();
-- +goose Down
DROP TABLE contract_decisions, contract_decision_sets;
ALTER TABLE contract_issue_revisions DROP CONSTRAINT issue_revision_identity;
ALTER TABLE assignment_revisions DROP CONSTRAINT assignment_revisions_operation_check,
 ADD CHECK(operation IN ('split','plan','brief','appoint','approve','issue','confirm-source','answer','grant','revoke','submit','exposed','compare'));
