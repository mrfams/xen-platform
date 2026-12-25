alter table hr_case_access_log drop constraint if exists hr_case_access_log_action_check;
alter table hr_case_access_log add constraint hr_case_access_log_action_check
    check (action in ('list','read','create','event','close','access_log','denied'));
