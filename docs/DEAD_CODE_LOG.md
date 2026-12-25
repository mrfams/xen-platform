# Dead Code Log

This file lists code that may be dead. We do not remove it yet.
We decide each item after the launch gate passes.

Rules:
- A route is dead only if no web page, agent, Android app, or API client uses it.
- A table is dead only if no non-test Go source reads or writes it.
- A table can also be dead if its route is dead.
- Nothing here is removed without a separate decision.

## Candidate routes

Status: open.

## Candidate tables

Status: open. The following 213 tables have no references in non-test Go source.
They are candidates for removal. Removal happens in batches via migrations.

| # | Table |
|---|---|

## How we decide

1. Search the web, Android, and agent code for the path or table name.
2. Check the route against the product scope.
3. If still dead, remove the route, the handler, and its table in one change.
4. Re-run the audit and the gate.
| 1 | account_mappings |
| 2 | accounting_agent_actions |
| 3 | accounting_agent_proposals |
| 4 | accounting_agent_reviews |
| 5 | accounting_anomalies |
| 6 | accounting_disputes |
| 7 | accounting_policies |
| 8 | advance_payments |
| 9 | agent_anomalies |
| 10 | agent_context |
| 11 | agent_run_steps |
| 12 | allowance_eligibility |
| 13 | allowance_rules |
| 14 | approved_locations |
| 15 | asset_acquisitions |
| 16 | asset_depreciation_schedules |
| 17 | asset_impairments |
| 18 | asset_transfers |
| 19 | attendance_exceptions |
| 20 | availability_records |
| 21 | backup_restore_runs |
| 22 | bank_feed_duplicates |
| 23 | bank_feed_rules |
| 24 | bank_files |
| 25 | bank_match_tolerances |
| 26 | benefit_in_kind |
| 27 | bonus_awards |
| 28 | bonus_corrections |
| 29 | bonus_disputes |
| 30 | bonus_installments |
| 31 | bonus_plans |
| 32 | bonus_pools |
| 33 | cash_positions |
| 34 | close_adjustments |
| 35 | close_agent_proposals |
| 36 | close_agent_reviews |
| 37 | close_agent_runs |
| 38 | close_approvals |
| 39 | close_audit_trail |
| 40 | close_backup_runs |
| 41 | close_checklists |
| 42 | close_control_tests |
| 43 | close_evidence |
| 44 | close_exceptions |
| 45 | close_lock_events |
| 46 | close_notes |
| 47 | close_notifications |
| 48 | close_reconciliations |
| 49 | close_reopen_requests |
| 50 | close_reports |
| 51 | close_retention |
| 52 | close_runs |
| 53 | close_schedules |
| 54 | close_signoffs |
| 55 | close_tasks |
| 56 | closed_accounting_periods |
| 57 | collection_queue |
| 58 | combined_employments |
| 59 | commission_calculations |
| 60 | commission_reversals |
| 61 | comp_agent_anomalies |
| 62 | comp_agent_explanations |
| 63 | comp_agent_instructions |
| 64 | comp_agent_proposals |
| 65 | comp_agent_runs |
| 66 | comp_eligibility_rules |
| 67 | comp_job_templates |
| 68 | comp_proration_rules |
| 69 | comp_retro_runs |
| 70 | comp_suspensions |
| 71 | consolidation_eliminations |
| 72 | consolidation_groups |
| 73 | consolidation_ownerships |
| 74 | cost_centre_allocations |
| 75 | customer_refunds |
| 76 | data_retention_policies |
| 77 | deduction_balances |
| 78 | dunning_letters |
| 79 | duplicate_payment_recoveries |
| 80 | duplicate_reviews |
| 81 | emergency_assignments |
| 82 | exception_queue |
| 83 | expense_policy_limits |
| 84 | expense_receipts |
| 85 | holiday_work_segments |
| 86 | hr_expense_claims |
| 87 | integration_access |
| 88 | integration_alerts |
| 89 | integration_audit |
| 90 | integration_audit_trail |
| 91 | integration_backups |
| 92 | integration_batch_runs |
| 93 | integration_billing |
| 94 | integration_caching |
| 95 | integration_change_log |
| 96 | integration_conflicts |
| 97 | integration_connectors |
| 98 | integration_dead_letters |
| 99 | integration_diagnostics |
| 100 | integration_encryption |
| 101 | integration_endpoints |
| 102 | integration_errors |
| 103 | integration_events |
| 104 | integration_exports |
| 105 | integration_failover |
| 106 | integration_health_checks |
| 107 | integration_imports |
| 108 | integration_jobs |
| 109 | integration_logging |
| 110 | integration_logs |
| 111 | integration_mappings |
| 112 | integration_metrics |
| 113 | integration_monitoring |
| 114 | integration_notifications |
| 115 | integration_payloads |
| 116 | integration_permissions |
| 117 | integration_queues |
| 118 | integration_rate_limits |
| 119 | integration_reconciliation |
| 120 | integration_recovery |
| 121 | integration_reports |
| 122 | integration_retention |
| 123 | integration_retries |
| 124 | integration_roles |
| 125 | integration_rollback |
| 126 | integration_runs |
| 127 | integration_sanitization |
| 128 | integration_schedules |
| 129 | integration_security |
| 130 | integration_signing |
| 131 | integration_staging |
| 132 | integration_status |
| 133 | integration_subscriptions |
| 134 | integration_sync_state |
| 135 | integration_tenants |
| 136 | integration_test_runs |
| 137 | integration_throttling |
| 138 | integration_tracing |
| 139 | integration_transformations |
| 140 | integration_users |
| 141 | integration_validation |
| 142 | integration_validation_rules |
| 143 | integration_version |
| 144 | integration_webhooks |
| 145 | integration_workers |
| 146 | intercompany_matches |
| 147 | intercompany_settlements |
| 148 | journal_attachments |
| 149 | journal_drafts |
| 150 | journal_rounding_policies |
| 151 | leave_shift_conflicts |
| 152 | load_test_runs |
| 153 | loan_suspensions |
| 154 | mileage_rates |
| 155 | multi_country_payroll |
| 156 | multi_org_allocations |
| 157 | offline_punch_queue |
| 158 | on_call_assignments |
| 159 | on_call_callouts |
| 160 | on_call_escalations |
| 161 | on_call_transfers |
| 162 | opening_balance_migrations |
| 163 | overtime_excess_reviews |
| 164 | overtime_limits |
| 165 | pack_items |
| 166 | party_bank_accounts |
| 167 | party_branches |
| 168 | party_contacts |
| 169 | party_statements |
| 170 | payment_allocations |
| 171 | payment_batch_approvals |
| 172 | payment_batches |
| 173 | payment_scheme_setups |
| 174 | payroll_account_mappings |
| 175 | payroll_adjustments |
| 176 | payroll_expense_claims |
| 177 | payroll_fx_rates |
| 178 | payroll_posting_jobs |
| 179 | payroll_time_references |
| 180 | per_diem_rates |
| 181 | performance_bonus_links |
| 182 | performance_targets |
| 183 | promise_to_pay |
| 184 | recovery_records |
| 185 | reimbursement_batches |
| 186 | remote_work_arrangements |
| 187 | roster_drafts |
| 188 | roster_optimizations |
| 189 | rotation_patterns |
| 190 | rotation_rules |
| 191 | schedule_change_requests |
| 192 | schedule_days |
| 193 | schedule_notifications |
| 194 | schedule_publications |
| 195 | shift_exchange_requests |
| 196 | shift_group_assignments |
| 197 | shift_handovers |
| 198 | skill_expiry_notifications |
| 199 | supplier_credit_notes |
| 200 | supplier_returns |
| 201 | tax_exemptions |
| 202 | tax_jurisdictions |
| 203 | tax_returns |
| 204 | time_exceptions |
| 205 | time_export_jobs |
| 206 | toil_balances |
| 207 | travel_time_records |
| 208 | unapplied_cash |
| 209 | vacant_shifts |
| 210 | vehicle_benefits |
| 211 | withholding_tax |
| 212 | work_schedules |
| 213 | write_offs |
