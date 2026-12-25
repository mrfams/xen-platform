-- 0044_batch2_fixes: payroll frequency and Batch 2 schema capabilities.

alter table pay_cycles drop constraint if exists pay_cycles_frequency_check;
alter table pay_cycles add constraint pay_cycles_frequency_check
  check (frequency in ('daily','weekly','biweekly','semimonthly','monthly','custom'));

alter table employment_terms drop constraint if exists employment_terms_pay_frequency_check;
alter table employment_terms add constraint employment_terms_pay_frequency_check
  check (pay_frequency in ('daily','weekly','biweekly','semimonthly','monthly'));
