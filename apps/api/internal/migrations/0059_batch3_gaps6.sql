alter table performance_reviews add column if not exists dispute_status text not null default '';
alter table performance_reviews add column if not exists dispute_note text not null default '';
alter table performance_reviews add column if not exists response_note text not null default '';
alter table performance_reviews add column if not exists dispute_filed_at timestamptz;
alter table performance_reviews add column if not exists dispute_resolved_at timestamptz;

alter table employee_goals add column if not exists effective_from date;
alter table employee_goals add column if not exists effective_to date;
alter table employee_goals add column if not exists version int not null default 1;
alter table employee_goals add column if not exists superseded_by uuid;
alter table employee_goals add column if not exists history jsonb not null default '[]'::jsonb;

alter table hr_cases add column if not exists assigned_to uuid;
alter table hr_cases add column if not exists reviewer_id uuid;
alter table hr_cases add column if not exists owner_id uuid;
alter table hr_cases add column if not exists parent_case_id uuid references hr_cases (id) on delete set null;
alter table hr_cases add column if not exists original_case_id uuid references hr_cases (id) on delete set null;
alter table hr_cases add column if not exists appeal_of uuid references hr_cases (id) on delete set null;
alter table hr_cases add column if not exists related_case_id uuid;
