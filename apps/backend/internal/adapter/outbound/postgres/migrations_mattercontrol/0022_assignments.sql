-- +goose Up
CREATE UNIQUE INDEX intake_matter_pair ON intake_records (matter_id,id);
CREATE TABLE legal_splits (
 id UUID PRIMARY KEY, matter_id UUID NOT NULL, intake_id UUID NOT NULL UNIQUE,
 UNIQUE(matter_id,id), FOREIGN KEY(matter_id,intake_id) REFERENCES intake_records(matter_id,id)
);
CREATE TABLE legal_assignments (
 id UUID PRIMARY KEY, matter_id UUID NOT NULL, split_id UUID NOT NULL,
 UNIQUE(matter_id,id), FOREIGN KEY(matter_id,split_id) REFERENCES legal_splits(matter_id,id)
);
CREATE TABLE assignment_revisions (
 matter_id UUID NOT NULL, assignment_id UUID NOT NULL, revision BIGINT NOT NULL CHECK(revision>0),
 operation TEXT NOT NULL CHECK(operation IN ('split','plan','brief','appoint','approve')),
 title TEXT NOT NULL CHECK(length(btrim(title)) BETWEEN 1 AND 300), owner_id UUID NOT NULL REFERENCES users,
 due_at TIMESTAMPTZ NOT NULL, actor_id UUID NOT NULL REFERENCES users, recorded_at TIMESTAMPTZ NOT NULL,
 PRIMARY KEY(matter_id,assignment_id,revision),
 FOREIGN KEY(matter_id,assignment_id) REFERENCES legal_assignments(matter_id,id)
);
CREATE TABLE assignment_appointments (
 matter_id UUID NOT NULL, assignment_id UUID NOT NULL, revision BIGINT NOT NULL,
 gate TEXT NOT NULL CHECK(gate IN ('D1','D2')), delegate UUID REFERENCES users, reason TEXT NOT NULL CHECK(length(btrim(reason))>0),
 workspace_revision BIGINT NOT NULL, membership_revision BIGINT NOT NULL,
 PRIMARY KEY(matter_id,assignment_id,revision),
 FOREIGN KEY(matter_id,assignment_id,revision) REFERENCES assignment_revisions
);
CREATE TABLE assignment_briefs (
 matter_id UUID NOT NULL, assignment_id UUID NOT NULL, revision BIGINT NOT NULL,
 facts JSONB NOT NULL CHECK(jsonb_typeof(facts)='object'),
 original_id UUID NOT NULL, main_id UUID NOT NULL,
 PRIMARY KEY(matter_id,assignment_id,revision),
 FOREIGN KEY(matter_id,assignment_id,revision) REFERENCES assignment_revisions,
 FOREIGN KEY(matter_id,original_id) REFERENCES document_versions(matter_id,id),
 FOREIGN KEY(matter_id,main_id) REFERENCES document_versions(matter_id,id)
);
CREATE TABLE assignment_annexes (
 matter_id UUID NOT NULL, assignment_id UUID NOT NULL, revision BIGINT NOT NULL, version_id UUID NOT NULL,
 PRIMARY KEY(matter_id,assignment_id,revision,version_id),
 FOREIGN KEY(matter_id,assignment_id,revision) REFERENCES assignment_briefs,
 FOREIGN KEY(matter_id,version_id) REFERENCES document_versions(matter_id,id)
);
CREATE TABLE assignment_approvals (
 matter_id UUID NOT NULL, assignment_id UUID NOT NULL, revision BIGINT NOT NULL, brief_revision BIGINT NOT NULL, appointment_revision BIGINT NOT NULL,
 PRIMARY KEY(matter_id,assignment_id,revision),
 FOREIGN KEY(matter_id,assignment_id,revision) REFERENCES assignment_revisions,
 FOREIGN KEY(matter_id,assignment_id,brief_revision) REFERENCES assignment_briefs,
 FOREIGN KEY(matter_id,assignment_id,appointment_revision) REFERENCES assignment_appointments
);
CREATE TRIGGER legal_splits_immutable BEFORE UPDATE OR DELETE ON legal_splits
 FOR EACH ROW EXECUTE FUNCTION forbid_mutation();
CREATE TRIGGER legal_assignments_immutable BEFORE UPDATE OR DELETE ON legal_assignments
 FOR EACH ROW EXECUTE FUNCTION forbid_mutation();
CREATE TRIGGER assignment_revisions_immutable BEFORE UPDATE OR DELETE ON assignment_revisions
 FOR EACH ROW EXECUTE FUNCTION forbid_mutation();
CREATE TRIGGER assignment_appointments_immutable BEFORE UPDATE OR DELETE ON assignment_appointments
 FOR EACH ROW EXECUTE FUNCTION forbid_mutation();
CREATE TRIGGER assignment_briefs_immutable BEFORE UPDATE OR DELETE ON assignment_briefs
 FOR EACH ROW EXECUTE FUNCTION forbid_mutation();
CREATE TRIGGER assignment_annexes_immutable BEFORE UPDATE OR DELETE ON assignment_annexes
 FOR EACH ROW EXECUTE FUNCTION forbid_mutation();
CREATE TRIGGER assignment_approvals_immutable BEFORE UPDATE OR DELETE ON assignment_approvals
 FOR EACH ROW EXECUTE FUNCTION forbid_mutation();

-- +goose Down
DROP TABLE assignment_approvals, assignment_annexes, assignment_briefs, assignment_appointments, assignment_revisions, legal_assignments, legal_splits;
DROP INDEX intake_matter_pair;
