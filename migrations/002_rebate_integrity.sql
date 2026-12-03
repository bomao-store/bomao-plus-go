-- Optional manual equivalent of repo.EnsureRebateIntegritySchema.
-- Run only after confirming there are no duplicate rows.
ALTER TABLE sys_rebate_record
  ADD UNIQUE INDEX uk_rebate_record_order (order_id);

ALTER TABLE sys_member_relation
  ADD UNIQUE INDEX uk_member_relation_child (child_id);

ALTER TABLE sys_member
  ADD UNIQUE INDEX uk_member_tenant_email (tenant_id, email);
