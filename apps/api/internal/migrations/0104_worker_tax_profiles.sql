-- 0104_worker_tax_profiles: worker-level withholding settings next to the
-- exemption flags: filing status, allowances, extra withholding, state code
-- and an optional guaranteed net amount per pay period (0 = off).

alter table employee_tax_profiles add column if not exists filing_status text not null default 'single';
alter table employee_tax_profiles add column if not exists allowances int not null default 0;
alter table employee_tax_profiles add column if not exists extra_withholding_cents bigint not null default 0;
alter table employee_tax_profiles add column if not exists state_code text not null default '';
alter table employee_tax_profiles add column if not exists guaranteed_net_cents bigint not null default 0;

do $$
begin
  if not exists (select 1 from pg_constraint where conname = 'employee_tax_profiles_filing_status_check') then
    alter table employee_tax_profiles add constraint employee_tax_profiles_filing_status_check
      check (filing_status in ('single','married_joint','married_separate','head'));
  end if;
  if not exists (select 1 from pg_constraint where conname = 'employee_tax_profiles_allowances_check') then
    alter table employee_tax_profiles add constraint employee_tax_profiles_allowances_check
      check (allowances >= 0 and allowances <= 20);
  end if;
  if not exists (select 1 from pg_constraint where conname = 'employee_tax_profiles_extra_withholding_check') then
    alter table employee_tax_profiles add constraint employee_tax_profiles_extra_withholding_check
      check (extra_withholding_cents >= 0);
  end if;
  if not exists (select 1 from pg_constraint where conname = 'employee_tax_profiles_guaranteed_net_check') then
    alter table employee_tax_profiles add constraint employee_tax_profiles_guaranteed_net_check
      check (guaranteed_net_cents >= 0);
  end if;
end $$;
