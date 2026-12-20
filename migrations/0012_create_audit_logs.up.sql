-- Migration: 0012_create_audit_logs.up.sql
-- Description: Create dedicated admin_audit_logs table for GOZ Backoffice audit trail without colliding with Aksornsara activity_logs.

CREATE TABLE IF NOT EXISTS admin_audit_logs (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    log_code    VARCHAR(32) NOT NULL,
    actor_id    UUID REFERENCES users(id) ON DELETE SET NULL,
    actor_name  VARCHAR(255) NOT NULL DEFAULT '',
    actor_role  VARCHAR(50) NOT NULL DEFAULT 'member',
    action      VARCHAR(255) NOT NULL,
    entity_type VARCHAR(80) NOT NULL DEFAULT '',
    entity_id   VARCHAR(255) NOT NULL DEFAULT '',
    detail      TEXT NOT NULL DEFAULT '',
    ip_device   VARCHAR(255) NOT NULL DEFAULT '',
    status      VARCHAR(30) NOT NULL DEFAULT 'approved'
                CHECK (status IN ('approved', 'denied', 'pending', 'failed')),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_admin_audit_logs_created_at ON admin_audit_logs(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_admin_audit_logs_actor_role ON admin_audit_logs(actor_role);
CREATE INDEX IF NOT EXISTS idx_admin_audit_logs_status ON admin_audit_logs(status);
CREATE INDEX IF NOT EXISTS idx_admin_audit_logs_entity ON admin_audit_logs(entity_type, entity_id);
