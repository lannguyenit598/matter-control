-- +goose Up
ALTER TABLE assignment_revisions DROP CONSTRAINT assignment_revisions_operation_check,
 ADD CHECK(operation IN ('split','plan','brief','appoint','approve','issue','confirm-source','answer','grant','revoke','submit','exposed','compare'));
CREATE TABLE review_packages (
 id UUID PRIMARY KEY, matter_id UUID NOT NULL, assignment_id UUID NOT NULL, revision BIGINT NOT NULL,
 reviewer UUID NOT NULL REFERENCES users, workspace_revision BIGINT NOT NULL CHECK(workspace_revision>0),
 approval_revision BIGINT NOT NULL, inputs JSONB NOT NULL, reason TEXT NOT NULL,
 UNIQUE (matter_id,assignment_id,revision), UNIQUE(matter_id,assignment_id,id),
 FOREIGN KEY(matter_id,assignment_id,revision) REFERENCES assignment_revisions,
 FOREIGN KEY(matter_id,assignment_id,approval_revision) REFERENCES assignment_approvals
);
CREATE TABLE review_package_files (
 matter_id UUID NOT NULL, assignment_id UUID NOT NULL, package_id UUID NOT NULL, version_id UUID NOT NULL,
 PRIMARY KEY(matter_id,assignment_id,package_id,version_id),
 FOREIGN KEY(matter_id,assignment_id,package_id) REFERENCES review_packages(matter_id,assignment_id,id),
 FOREIGN KEY(matter_id,version_id) REFERENCES document_versions(matter_id,id)
);
CREATE TABLE review_package_outcomes (
 matter_id UUID NOT NULL, assignment_id UUID NOT NULL, revision BIGINT NOT NULL,
 package_id UUID NOT NULL, status TEXT NOT NULL CHECK(status IN ('revoke','submit','exposed','compare')),
 result JSONB NOT NULL,
 PRIMARY KEY(matter_id,assignment_id,revision),
 FOREIGN KEY(matter_id,assignment_id,revision) REFERENCES assignment_revisions,
 FOREIGN KEY(matter_id,assignment_id,package_id) REFERENCES review_packages(matter_id,assignment_id,id)
);
CREATE UNIQUE INDEX single_review_closure ON review_package_outcomes(package_id) WHERE status <> 'compare';
CREATE TRIGGER review_packages_immutable BEFORE UPDATE OR DELETE ON review_packages FOR EACH ROW EXECUTE FUNCTION forbid_mutation();
CREATE TRIGGER review_package_files_immutable BEFORE UPDATE OR DELETE ON review_package_files FOR EACH ROW EXECUTE FUNCTION forbid_mutation();
CREATE TRIGGER review_package_outcomes_immutable BEFORE UPDATE OR DELETE ON review_package_outcomes FOR EACH ROW EXECUTE FUNCTION forbid_mutation();
-- +goose Down
DROP TABLE review_package_outcomes,review_package_files,review_packages;
ALTER TABLE assignment_revisions DROP CONSTRAINT assignment_revisions_operation_check,
 ADD CHECK(operation IN ('split','plan','brief','appoint','approve','issue','confirm-source','answer'));
