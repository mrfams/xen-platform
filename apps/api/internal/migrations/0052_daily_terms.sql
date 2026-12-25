alter table employment_terms drop constraint if exists employment_terms_kind_check;
alter table employment_terms add constraint employment_terms_kind_check
  check (kind in ('salary','hourly','daily'));
