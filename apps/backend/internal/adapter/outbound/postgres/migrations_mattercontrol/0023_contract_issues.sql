-- +goose Up
ALTER TABLE assignment_revisions DROP CONSTRAINT assignment_revisions_operation_check,
 ADD CHECK (operation IN ('split','plan','brief','appoint','approve','issue','confirm-source','answer'));
CREATE TABLE contract_issues (
 matter_id UUID NOT NULL, assignment_id UUID NOT NULL, issue_id UUID NOT NULL,
 PRIMARY KEY (matter_id,assignment_id,issue_id),
 FOREIGN KEY(matter_id,assignment_id) REFERENCES legal_assignments(matter_id,id)
);
CREATE TABLE contract_issue_revisions (
 matter_id UUID NOT NULL, assignment_id UUID NOT NULL, revision BIGINT NOT NULL,
 issue_id UUID NOT NULL, brief_revision BIGINT NOT NULL, depends_on UUID,
 display_number TEXT NOT NULL, classification TEXT NOT NULL CHECK(classification IN ('A','B','C')),
 proposal JSONB NOT NULL,
 PRIMARY KEY(matter_id,assignment_id,revision),
 FOREIGN KEY(matter_id,assignment_id,revision) REFERENCES assignment_revisions,
 FOREIGN KEY(matter_id,assignment_id,brief_revision) REFERENCES assignment_briefs,
 FOREIGN KEY(matter_id,assignment_id,issue_id) REFERENCES contract_issues,
 FOREIGN KEY(matter_id,assignment_id,depends_on) REFERENCES contract_issues
);
CREATE TABLE contract_issue_locations (
 matter_id UUID NOT NULL, assignment_id UUID NOT NULL, revision BIGINT NOT NULL, ordinal INTEGER NOT NULL,
 version_id UUID, reference_text TEXT NOT NULL, missing_owner UUID REFERENCES users,
 PRIMARY KEY(matter_id,assignment_id,revision,ordinal),
 CHECK((version_id IS NULL) <> (missing_owner IS NULL)),
 FOREIGN KEY(matter_id,version_id) REFERENCES document_versions(matter_id,id),
 FOREIGN KEY(matter_id,assignment_id,revision) REFERENCES contract_issue_revisions
);
CREATE TABLE contract_issue_sources (
 matter_id UUID NOT NULL, assignment_id UUID NOT NULL, revision BIGINT NOT NULL, details JSONB NOT NULL,
 PRIMARY KEY(matter_id,assignment_id,revision),
 FOREIGN KEY(matter_id,assignment_id,revision) REFERENCES contract_issue_revisions
);
CREATE TABLE contract_issue_questions (
 matter_id UUID NOT NULL, assignment_id UUID NOT NULL, revision BIGINT NOT NULL, details JSONB NOT NULL,
 PRIMARY KEY(matter_id,assignment_id,revision),
 FOREIGN KEY(matter_id,assignment_id,revision) REFERENCES contract_issue_revisions
);
CREATE TRIGGER contract_issues_immutable BEFORE UPDATE OR DELETE ON contract_issues FOR EACH ROW EXECUTE FUNCTION forbid_mutation();
CREATE TRIGGER contract_issue_revisions_immutable BEFORE UPDATE OR DELETE ON contract_issue_revisions FOR EACH ROW EXECUTE FUNCTION forbid_mutation();
CREATE TRIGGER contract_issue_locations_immutable BEFORE UPDATE OR DELETE ON contract_issue_locations FOR EACH ROW EXECUTE FUNCTION forbid_mutation();
CREATE TRIGGER contract_issue_sources_immutable BEFORE UPDATE OR DELETE ON contract_issue_sources FOR EACH ROW EXECUTE FUNCTION forbid_mutation();
CREATE TRIGGER contract_issue_questions_immutable BEFORE UPDATE OR DELETE ON contract_issue_questions FOR EACH ROW EXECUTE FUNCTION forbid_mutation();
-- +goose Down
DROP TABLE contract_issue_questions, contract_issue_sources, contract_issue_locations, contract_issue_revisions, contract_issues;
ALTER TABLE assignment_revisions DROP CONSTRAINT assignment_revisions_operation_check,
 ADD CHECK (operation IN ('split','plan','brief','appoint','approve'));
