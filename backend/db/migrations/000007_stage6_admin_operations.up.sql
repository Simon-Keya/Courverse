-- Stage 6 operational console query support. These indexes accelerate read-only
-- admin reporting without changing payment, identity or course state semantics.
CREATE INDEX payments_status_created_idx ON payments(status, created_at DESC);
CREATE INDEX payments_provider_created_idx ON payments(provider, created_at DESC);
CREATE INDEX audit_actor_created_idx ON audit_logs(actor_user_id, created_at DESC);
CREATE INDEX user_roles_role_user_idx ON user_roles(role_id, user_id);
CREATE INDEX course_staff_role_user_idx ON course_staff(assignment_role, user_id);
