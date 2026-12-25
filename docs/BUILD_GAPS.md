# Build Gaps — Scenarios Not Yet Proven

Generated from tools/launchaudit-ledger.json (last audit run).
Total scenarios: 57249 | PROVEN: 1011 | NO_PROOF: 56238 | DEFECT: 0

Each entry below is a class of scenarios whose feature is not independently proven. Status stays NO_PROOF until a real check with exact values passes. Sample titles show what the scenarios describe.

## 1. UNPROVEN:HR|general_other|behaviour — 3001 scenarios

- HR-ORG-094: Future-dated manager replacement
- HR-ORG-098: Conflicting effective dates
- HR-ORG-131: Global matrix organization
- HR-ORG-133: Construction organization with temporary sites
- HR-ORG-136: University with academic matrix

## 2. UNPROVEN:ACC|general_other|behaviour — 1009 scenarios

- ACC-ORG-00008: Allow identical entity codes in separate organizations where permitted.
- ACC-ORG-00009: Validate the entity's registered legal address.
- ACC-ORG-00010: Save an entity with a different operational address.
- ACC-ORG-00012: Validate country selection against supported jurisdictions.
- ACC-ORG-00016: Deactivate an entity that has no outstanding accounting obligations.

## 3. UNPROVEN:PAY|tax_statutory|report — 969 scenarios

- PAY-ORG-1927: Shadow payroll reconciliation
- PAY-ORG-3272: Reconcile withholding to taxable base; identify incorrect base selection.
- PAY-ORG-3273: Reconcile withholding to year-to-date values; identify cumulative mismatch.
- PAY-ORG-3274: Reconcile withholding to prior payroll results; identify unexplained differences.
- PAY-ORG-3275: Reconcile withholding across multiple employers; apply configured aggregation.

## 4. UNPROVEN:HR|general_other|lifecycle — 917 scenarios

- HR-ORG-092: Backdated organizational change
- HR-ORG-095: Overlapping assignments
- HR-ORG-096: Gaps between assignments
- HR-ORG-100: Historical structure after entity merger
- HR-ORG-109: Partial bulk update failure

## 5. UNPROVEN:ACC|tax_statutory|behaviour — 891 scenarios

- ACC-ORG-00024: Distinguish tax registration identifiers from company registration identifiers.
- ACC-ORG-00221: Validate account classification against its account type.
- ACC-ORG-00265: Validate cash-flow classification against permitted categories.
- ACC-ORG-00280: Validate normal balance against account classification.
- ACC-ORG-00296: Validate tax-treatment compatibility with the account.

## 6. UNPROVEN:PAY|tax_statutory|behaviour — 729 scenarios

- PAY-ORG-0040: Remove notification recipient
- PAY-ORG-0340: Handle contractor classification
- PAY-ORG-0365: Handle employee with no tax identifier requirement
- PAY-ORG-0366: Handle employee with multiple tax identifiers
- PAY-ORG-0367: Handle employee tax identifier correction

## 7. UNPROVEN:ACC|general_other|lifecycle — 727 scenarios

- ACC-ORG-00001: Create an accounting entity with all mandatory fields populated.
- ACC-ORG-00004: Create two entities under the same organization.
- ACC-ORG-00006: Assign a unique internal accounting entity code.
- ACC-ORG-00011: Configure an entity's country of incorporation.
- ACC-ORG-00013: Change an entity's legal name without changing its historical accounting records.

## 8. UNPROVEN:PAY|tax_statutory|reject — 698 scenarios

- PAY-ORG-0263: Prevent notification to unrelated group
- PAY-ORG-0361: Handle missing employee tax identifier
- PAY-ORG-0362: Handle invalid employee tax identifier
- PAY-ORG-0364: Prevent tax identifier duplication where prohibited
- PAY-ORG-0695: Prevent approval after run modification

## 9. UNPROVEN:HR|recruitment_hr|behaviour — 680 scenarios

- HR-ORG-001: Conventional company
- HR-ORG-002: Individual operating organization
- HR-ORG-003: Organization with no employees
- HR-ORG-004: Nonprofit organization
- HR-ORG-005: Cooperative organization

## 10. UNPROVEN:ACC|reporting|report — 675 scenarios

- ACC-ORG-00027: Configure an entity's reporting name separately from its legal name.
- ACC-ORG-00028: Display the correct legal name on accounting reports.
- ACC-ORG-00050: Allow authorized historical reporting for an inactive entity.
- ACC-ORG-00095: Report individual failures in a multi-entity import.
- ACC-ORG-00844: Configure a separate default rate type for reporting translation.

## 11. UNPROVEN:HR|reporting|report — 670 scenarios

- HR-ORG-054: Dotted-line reporting
- HR-ORG-055: Temporary reporting relationship
- HR-ORG-072: Position reporting relationship
- HR-ORG-093: Historical organizational reporting
- HR-ORG-129: Agent reports organizational inconsistencies

## 12. UNPROVEN:ACC|bank_payment|report — 660 scenarios

- ACC-ORG-00286: Configure an account's reconciliation requirement.
- ACC-ORG-00287: Require reconciliation for designated balance-sheet accounts.
- ACC-ORG-00288: Allow accounts that do not require individual reconciliation.
- ACC-ORG-00289: Change reconciliation settings without rewriting historical reconciliation records.
- ACC-ORG-00385: Change an account's reconciliation requirement.

## 13. UNPROVEN:HR|tax_statutory|behaviour — 640 scenarios

- HR-ORG-015: Organization suspension
- HR-ORG-276: Full structural integrity verification
- HR-ORG-476: Position requires specific qualifications
- HR-ORG-494: Unknown organizational classification
- HR-ORG-591: Unit classification controls permitted relationships

## 14. UNPROVEN:PAY|bank_payment|reject — 588 scenarios

- PAY-ORG-0497: Handle employee with blocked payment
- PAY-ORG-0799: Prevent payment instruction from changing finalized run
- PAY-ORG-1608: Vehicle benefit valuation missing
- PAY-ORG-1664: Benefit valuation missing
- PAY-ORG-1691: Benefit enrollment rejected

## 15. UNPROVEN:PAY|tax_statutory|calculate — 582 scenarios

- PAY-ORG-1166: Tax allowance allocation changed
- PAY-ORG-1736: Contribution age threshold
- PAY-ORG-1801: Employee contribution rate
- PAY-ORG-1802: Employer contribution rate
- PAY-ORG-1803: Combined contribution display

## 16. UNPROVEN:ACC|close_period|post_lock — 539 scenarios

- ACC-ORG-00540: Configure a period's closing date.
- ACC-ORG-00578: Reopen a previously closed accounting period.
- ACC-ORG-00580: Preserve the original period closure event after reopening.
- ACC-ORG-00586: Close a period after all mandatory validations pass.
- ACC-ORG-00591: Allow authorized read-only access to a closed period.

## 17. UNPROVEN:ACC|tax_statutory|report — 538 scenarios

- ACC-ORG-00261: Configure account-level reporting classifications.
- ACC-ORG-00384: Preserve historical reporting classifications.
- ACC-ORG-00446: Report all imported accounts that violate numbering rules.
- ACC-ORG-00484: Configure account-specific reporting behavior.
- ACC-ORG-00485: Validate account reporting behavior before activation.

## 18. UNPROVEN:PAY|bank_payment|pay — 534 scenarios

- PAY-ORG-0352: Separate payroll eligibility from payment readiness
- PAY-ORG-1287: Rehire with prior overpayment
- PAY-ORG-1623: Insurance premium refund
- PAY-ORG-3802: Recover multiple missed deductions; preserve each original period.
- PAY-ORG-3803: Recover arrears from a prior month; retain historical attribution.

## 19. UNPROVEN:PAY|payslip|behaviour — 529 scenarios

- PAY-ORG-11323: Verify that an employee can request access to payslip records.
- PAY-ORG-13431: Verify an outbound payslip reference is linked to the correct employee.
- PAY-ORG-13432: Verify an outbound payslip reference is linked to the correct payroll period.
- PAY-ORG-13433: Verify an outbound payslip reference is linked to the correct payroll run.
- PAY-ORG-13434: Verify an outbound payslip is not sent to an unrelated employee account.

## 20. UNPROVEN:ACC|tax_statutory|lifecycle — 515 scenarios

- ACC-ORG-00057: Configure the entity's business classification.
- ACC-ORG-00060: Change an entity's business classification with an effective date.
- ACC-ORG-00264: Configure an account's cash-flow classification.
- ACC-ORG-00295: Configure an account's default tax treatment.
- ACC-ORG-00315: Create a tax payable account.

## 21. UNPROVEN:ACC|general_other|calculate — 514 scenarios

- ACC-ORG-00881: Configure inverse-rate calculation where permitted.
- ACC-ORG-00882: Calculate an inverse rate using the configured precision.
- ACC-ORG-00884: Preserve the source rate used to derive an inverse rate.
- ACC-ORG-00885: Distinguish an independently sourced rate from a derived inverse rate.
- ACC-ORG-00890: Convert an amount using the configured quotation convention.

## 22. UNPROVEN:HR|recruitment_hr|lifecycle — 508 scenarios

- HR-ORG-013: Organization name change
- HR-ORG-014: Organization identifier change
- HR-ORG-024: Entity created after workforce setup
- HR-ORG-058: Department transfer
- HR-ORG-079: One person, multiple organizational responsibilities

## 23. UNPROVEN:ACC|tax_statutory|reject — 488 scenarios

- ACC-ORG-00059: Reject an unsupported business classification.
- ACC-ORG-00222: Reject an account with an incompatible normal balance classification.
- ACC-ORG-00347: Reject an account with an unsupported classification.
- ACC-ORG-00382: Prevent incompatible classification changes after postings exist.
- ACC-ORG-00406: Reject an asset account number outside its permitted range.

## 24. UNPROVEN:HR|integration|behaviour — 485 scenarios

- HR-ORG-108: Import circular hierarchy
- HR-ORG-158: Organization identity collision during import
- HR-ORG-185: Hierarchy depth after import
- HR-ORG-228: Partial external synchronization
- HR-ORG-274: Organizational data export and re-import

## 25. UNPROVEN:PAY|permission|reject — 482 scenarios

- PAY-ORG-0066: Reject unauthorized manual exchange rate
- PAY-ORG-0193: Prevent unauthorized ownership transfer
- PAY-ORG-0280: Prevent unauthorized parent group changes
- PAY-ORG-0355: Prevent unauthorized bank detail change
- PAY-ORG-0394: Prevent eligibility change by unauthorized HR user

## 26. UNPROVEN:PAY|bank_payment|report — 480 scenarios

- PAY-ORG-0466: Reconcile population counts
- PAY-ORG-0467: Reconcile employment count versus person count
- PAY-ORG-0552: Reconcile bulk input row count
- PAY-ORG-0985: Reconcile queued jobs after recovery
- PAY-ORG-0986: Reconcile external events after recovery

## 27. UNPROVEN:PAY|general_other|reject — 478 scenarios

- PAY-ORG-0002: Prevent duplicate payroll initialization
- PAY-ORG-0011: Reject invalid payroll reference prefix
- PAY-ORG-0012: Prevent duplicate payroll reference prefixes
- PAY-ORG-0033: Reject unsupported decimal precision
- PAY-ORG-0038: Reject circular approval hierarchy

## 28. UNPROVEN:ACC|tax_statutory|calculate — 473 scenarios

- ACC-ORG-00452: Derive an account's classification from an eligible configured prefix.
- ACC-ORG-01337: Create a journal from a tax calculation process.
- ACC-ORG-01339: Create a journal from an interest calculation process.
- ACC-ORG-01850: Recalculate balances after an account reclassification.
- ACC-ORG-02252: Validate invoices with tax calculated at line level.

## 29. UNPROVEN:HR|audit_trail|behaviour — 444 scenarios

- HR-ORG-194: Retroactive manager correction
- HR-ORG-200: Time-zone daylight-saving transition
- HR-ORG-201: Employee moves to a different time zone
- HR-ORG-202: Date correction after dependent records exist
- HR-ORG-204: Historical record after employee rehire

## 30. UNPROVEN:HR|employee_hr|behaviour — 423 scenarios

- HR-ORG-135: Hospitality organization with shared workers
- HR-ORG-291: Person is an employee and member
- HR-ORG-292: Person is a member but not an employee
- HR-ORG-293: Person is a volunteer and board member
- HR-ORG-294: Person has an advisory appointment

## 31. UNPROVEN:ACC|invoice_ar|behaviour — 419 scenarios

- ACC-ORG-02036: Store supplier invoice submission instructions.
- ACC-ORG-02105: Import an invoice through an authorized API.
- ACC-ORG-02108: Import multiple invoices in one batch.
- ACC-ORG-02109: Process a batch containing different suppliers.
- ACC-ORG-02110: Process a batch containing different currencies.

## 32. UNPROVEN:PAY|currency_fx|calculate — 410 scenarios

- PAY-ORG-0069: Configure exchange-rate rounding
- PAY-ORG-0082: Configure currency-specific rounding
- PAY-ORG-1824: Contribution rate currency
- PAY-ORG-1844: Contribution threshold currency conversion
- PAY-ORG-1971: Foreign currency rounding

## 33. UNPROVEN:PAY|payroll_inputs|calculate — 409 scenarios

- PAY-ORG-1410: Transport allowance cap
- PAY-ORG-1508: Bonus threshold not met
- PAY-ORG-1509: Bonus threshold exactly met
- PAY-ORG-1533: Joining bonus service threshold met
- PAY-ORG-1537: Retention bonus service threshold

## 34. UNPROVEN:PAY|reporting|report — 406 scenarios

- PAY-ORG-0286: Configure group-specific reporting access
- PAY-ORG-0299: Report group membership exceptions
- PAY-ORG-0499: Produce period population snapshot report
- PAY-ORG-0593: Report late-input frequency
- PAY-ORG-0594: Report late inputs by source

## 35. UNPROVEN:HR|agent_ai|behaviour — 402 scenarios

- HR-ORG-122: Agent proposes a restructuring
- HR-ORG-123: Agent encounters ambiguous instructions
- HR-ORG-124: Agent lacks authority
- HR-ORG-125: Agent uses outdated organizational information
- HR-ORG-126: Agent encounters conflicting organizational policies

## 36. UNPROVEN:ACC|journal_gl|post_lock — 397 scenarios

- ACC-ORG-00123: Configure a book's closing date.
- ACC-ORG-00125: Reopen a book using an authorized process.
- ACC-ORG-00126: Record the reason for reopening a book.
- ACC-ORG-00127: Preserve the original closure record after reopening.
- ACC-ORG-00144: Configure a ledger's posting eligibility.

## 37. UNPROVEN:ACC|journal_gl|reject — 393 scenarios

- ACC-ORG-00042: Prevent accounting postings before the entity's activation date.
- ACC-ORG-00049: Prevent postings to an entity marked inactive.
- ACC-ORG-00102: Reject creation of a book without a unique book identifier.
- ACC-ORG-00105: Prevent a book from being assigned to an unrelated entity.
- ACC-ORG-00109: Reject an unsupported accounting basis.

## 38. UNPROVEN:ACC|general_other|reject — 382 scenarios

- ACC-ORG-00002: Reject creation of an entity without a legal name.
- ACC-ORG-00003: Reject an entity with a duplicate registered entity identifier.
- ACC-ORG-00005: Prevent entities belonging to different organizations from sharing ownership records.
- ACC-ORG-00007: Reject duplicate entity codes within the same organization.
- ACC-ORG-00017: Prevent deactivation while unresolved accounting balances remain.

## 39. UNPROVEN:HR|tax_statutory|lifecycle — 381 scenarios

- HR-ORG-259: Organizational change without justification
- HR-ORG-290: Classification changes over time
- HR-ORG-406: Independent end-to-end structural verification
- HR-ORG-466: Position classification changes
- HR-ORG-743: End-to-end identity correction

## 40. UNPROVEN:HR|resilience|behaviour — 374 scenarios

- HR-ORG-142: Organization with multiple simultaneous restructurings
- HR-ORG-144: Organizational database recovery
- HR-ORG-146: Organizational structure under service interruption
- HR-ORG-205: Position occupancy race condition
- HR-ORG-224: Bulk operation retried after timeout

## 41. UNPROVEN:ACC|org_structure|calculate — 374 scenarios

- ACC-ORG-03382: Allocate sales order lines to different branches.
- ACC-ORG-03384: Allocate sales order lines to different departments.
- ACC-ORG-05311: Verify that component allocation percentages total 100 percent when percentage allocation is used.
- ACC-ORG-06112: Verify that an accrual can be assigned to a department.
- ACC-ORG-06113: Verify that an accrual can be assigned to a legal entity.

## 42. UNPROVEN:ACC|reporting|behaviour — 374 scenarios

- ACC-ORG-07016: Verify configuration of the organization's budgeting calendar.
- ACC-ORG-07017: Verify configuration of a budget period that differs from the calendar year.
- ACC-ORG-07022: Verify configuration of separate budgets for different legal entities.
- ACC-ORG-07023: Verify configuration of budgets for branches within one legal entity.
- ACC-ORG-07024: Verify configuration of budgets for multiple subsidiaries.

## 43. UNPROVEN:HR|privacy_security|behaviour — 357 scenarios

- HR-ORG-721: Sensitive identity attributes excluded from ordinary exports
- HR-ORG-827: Cross-entity employee visibility
- HR-ORG-828: Shared-service access is limited
- HR-ORG-831: Hidden department leaks through search counts
- HR-ORG-1004: Security mutation testing

## 44. UNPROVEN:PAY|general_other|calculate — 357 scenarios

- PAY-ORG-0034: Configure payroll rounding policy
- PAY-ORG-0035: Change rounding policy prospectively
- PAY-ORG-2106: Calculate seconds recorded as time; convert without losing material precision.
- PAY-ORG-2109: Calculate hours with a paid break; preserve eligible paid time.
- PAY-ORG-2110: Calculate hours with multiple breaks; apply each break's configured treatment.

## 45. UNPROVEN:HR|permission|behaviour — 351 scenarios

- HR-ORG-111: Organization owner access
- HR-ORG-112: Entity-restricted HR administrator
- HR-ORG-113: Department-restricted manager
- HR-ORG-114: Temporary delegated authority
- HR-ORG-115: Administrator loses organizational access

## 46. UNPROVEN:PAY|general_other|behaviour — 341 scenarios

- PAY-ORG-0005: Require payroll entity selection
- PAY-ORG-0016: Require country before jurisdiction setup
- PAY-ORG-0020: Validate incomplete legal address
- PAY-ORG-0024: Remove payroll administrator
- PAY-ORG-0042: Restrict payroll storage access

## 47. UNPROVEN:HR|general_other|reject — 338 scenarios

- HR-ORG-182: Empty intermediate hierarchy level
- HR-ORG-222: Bulk operation with one invalid record
- HR-ORG-223: Bulk operation with duplicate rows
- HR-ORG-265: Empty string versus null parent
- HR-ORG-268: Leading zeros in identifiers

## 48. UNPROVEN:ACC|journal_gl|behaviour — 336 scenarios

- ACC-ORG-00134: Ensure each general ledger belongs to the correct book.
- ACC-ORG-00139: Deactivate an unused ledger.
- ACC-ORG-00147: Allow manual journal postings to an eligible ledger.
- ACC-ORG-00148: Restrict manual journal postings when the ledger prohibits them.
- ACC-ORG-00157: Display all ledgers belonging to an accounting book.

## 49. UNPROVEN:PAY|payroll_inputs|reject — 331 scenarios

- PAY-ORG-0716: Prevent approver approving own employee adjustment
- PAY-ORG-1446: Allowance rejected after review
- PAY-ORG-1459: Allowance duplicated across roles
- PAY-ORG-1465: Allowance selection missing
- PAY-ORG-1476: Allowance evidence duplicate

## 50. UNPROVEN:PAY|filing|reject — 321 scenarios

- PAY-ORG-0521: Permit negative input where configured
- PAY-ORG-0522: Reject zero amount where prohibited
- PAY-ORG-0523: Accept zero amount where meaningful
- PAY-ORG-0533: Reject duplicate input submission
- PAY-ORG-0534: Detect duplicate input with different request ID

## 51. UNPROVEN:PAY|filing|behaviour — 318 scenarios

- PAY-ORG-0501: Open payroll input window
- PAY-ORG-0507: Submit input before cut-off
- PAY-ORG-0508: Submit input exactly at cut-off
- PAY-ORG-0509: Submit input after cut-off
- PAY-ORG-0510: Submit input before window opens

## 52. UNPROVEN:PAY|general_other|approve — 317 scenarios

- PAY-ORG-0036: Configure payroll approval threshold
- PAY-ORG-0037: Configure payroll approval hierarchy
- PAY-ORG-0123: Configure payroll approval deadline
- PAY-ORG-0125: Configure separate input and approval cut-offs
- PAY-ORG-0701: Submit run into approval workflow

## 53. UNPROVEN:ACC|currency_fx|lifecycle — 299 scenarios

- ACC-ORG-00113: Assign a book's functional currency.
- ACC-ORG-00174: Record changes to functional-currency configuration.
- ACC-ORG-00297: Configure an account's default currency restrictions.
- ACC-ORG-00334: Create a foreign exchange gain account.
- ACC-ORG-00344: Create a foreign exchange loss account.

## 54. UNPROVEN:PAY|payroll_run|reject — 296 scenarios

- PAY-ORG-0603: Prevent duplicate regular run for same scope
- PAY-ORG-0606: Prevent user-supplied duplicate run reference
- PAY-ORG-0616: Prevent prior-period employee list from overriding current eligibility
- PAY-ORG-0632: Prevent silent configuration drift
- PAY-ORG-0636: Block calculation with missing pay calendar

## 55. UNPROVEN:ACC|reporting|approve — 295 scenarios

- ACC-ORG-00900: Verify that exchange-rate records remain traceable from source through approval, selection, conversion, and reporting.
- ACC-ORG-06100: Verify that the final close checklist report accurately reflects every task and approval.
- ACC-ORG-06667: Verify that unmapped accounts are identified before report approval.
- ACC-ORG-06697: Verify that a layout change requires approval where configured.
- ACC-ORG-06745: Verify that a final statement records its approval status.

## 56. UNPROVEN:ACC|fixed_asset|lifecycle — 292 scenarios

- ACC-ORG-00917: Create an opening-balance entry for an accumulated-depreciation account.
- ACC-ORG-05001: Verify that a qualifying asset purchase can be recorded as a fixed asset.
- ACC-ORG-05010: Verify that the system distinguishes capital expenditure from operating expenditure.
- ACC-ORG-05015: Verify that directly attributable delivery costs can be included in asset cost.
- ACC-ORG-05016: Verify that installation costs can be included in asset cost when policy permits.

## 57. UNPROVEN:ACC|permission|reject — 291 scenarios

- ACC-ORG-00015: Prevent an unauthorized user from changing legal entity details.
- ACC-ORG-00047: Prevent unauthorized backdating of entity activation.
- ACC-ORG-00065: Prevent unauthorized changes to official entity identifiers.
- ACC-ORG-00178: Prevent unauthorized modification of a closed book.
- ACC-ORG-00368: Prevent unauthorized account-code changes after posting begins.

## 58. UNPROVEN:HR|general_other|approve — 286 scenarios

- HR-ORG-227: Bulk operation approval expires
- HR-ORG-255: Four-eyes approval
- HR-ORG-257: Approval revoked after proposal
- HR-ORG-258: Proposal changes after approval
- HR-ORG-357: Organizational change with historical approvals

## 59. UNPROVEN:PAY|integration|behaviour — 286 scenarios

- PAY-ORG-0478: Export population with permitted fields
- PAY-ORG-0480: Audit population export
- PAY-ORG-6483: Export an employer declaration with multilingual content; preserve characters.
- PAY-ORG-6484: Export an employer declaration with large employee populations; preserve all records.
- PAY-ORG-6485: Export an employer declaration with optional fields; apply schema rules.

## 60. UNPROVEN:PAY|privacy_security|behaviour — 281 scenarios

- PAY-ORG-4348: Priority with employee consent
- PAY-ORG-4349: Priority after consent withdrawal
- PAY-ORG-4601: Voluntary deduction with valid consent
- PAY-ORG-4602: Voluntary deduction without consent
- PAY-ORG-4603: Voluntary deduction with expired consent

## 61. UNPROVEN:ACC|reporting|lifecycle — 281 scenarios

- ACC-ORG-07001: Verify creation of an annual operating budget for an organization.
- ACC-ORG-07002: Verify creation of a multi-year financial plan.
- ACC-ORG-07003: Verify creation of a monthly budget.
- ACC-ORG-07004: Verify creation of a quarterly budget.
- ACC-ORG-07006: Verify creation of a departmental budget.

## 62. UNPROVEN:PAY|tax_statutory|lifecycle — 279 scenarios

- PAY-ORG-0039: Configure payroll notification recipients
- PAY-ORG-0356: Require verification for bank detail change
- PAY-ORG-1059: Assignment with tax equalization
- PAY-ORG-1060: Assignment with tax protection
- PAY-ORG-1061: Assignment with hypothetical tax

## 63. UNPROVEN:PAY|payroll_run|calculate — 265 scenarios

- PAY-ORG-0539: Edit input after payroll calculation
- PAY-ORG-0641: Start payroll calculation
- PAY-ORG-0643: Make calculation request idempotent
- PAY-ORG-0644: Handle calculation service timeout
- PAY-ORG-0645: Retry failed calculation safely

## 64. UNPROVEN:PAY|employee_hr|behaviour — 261 scenarios

- PAY-ORG-0301: Mark employee payroll-eligible
- PAY-ORG-0302: Mark employee not payroll-eligible
- PAY-ORG-0303: Require eligibility effective date
- PAY-ORG-0304: Future-date payroll eligibility
- PAY-ORG-0311: Handle employee with multiple employment records

## 65. UNPROVEN:ACC|journal_gl|lifecycle — 256 scenarios

- ACC-ORG-00048: Validate entity status before creating a journal entry.
- ACC-ORG-00101: Create a primary accounting book for an entity.
- ACC-ORG-00103: Create multiple accounting books for one entity where supported.
- ACC-ORG-00104: Assign an accounting book to the correct legal entity.
- ACC-ORG-00106: Configure a book's descriptive name.

## 66. UNPROVEN:PAY|payslip|reject — 249 scenarios

- PAY-ORG-11002: Verify that an employee cannot access another employee's payslip by changing its identifier.
- PAY-ORG-14004: Generate a payslip for an employee with zero gross earnings.
- PAY-ORG-14005: Generate a payslip for an employee with zero net pay.
- PAY-ORG-14006: Generate a payslip where net pay is negative.
- PAY-ORG-14022: Prevent final payslip publication while the payroll run remains in draft.

## 67. UNPROVEN:PAY|integration|lifecycle — 238 scenarios

- PAY-ORG-0922: Record actor for API configuration change
- PAY-ORG-0923: Record human initiator for delegated API change
- PAY-ORG-7001: Configure the payroll accounting integration; verify the correct accounting organisation is connected.
- PAY-ORG-7092: Restore the accounting integration; require connection validation.
- PAY-ORG-7902: Synchronise newly created expense accounts; verify supported mappings.

## 68. UNPROVEN:ACC|general_other|approve — 237 scenarios

- ACC-ORG-00079: Submit an entity setup for approval.
- ACC-ORG-00081: Approve an entity setup using an authorized approver.
- ACC-ORG-00083: Record approval evidence for an entity setup.
- ACC-ORG-00084: Notify the requester when entity setup is approved.
- ACC-ORG-00087: Revoke an entity setup approval before activation.

## 69. UNPROVEN:PAY|payroll_inputs|approve — 236 scenarios

- PAY-ORG-0726: Apply threshold to manual adjustments
- PAY-ORG-1445: Allowance approved after review
- PAY-ORG-1447: Allowance partial approval
- PAY-ORG-1467: Allowance manager approval
- PAY-ORG-1468: Allowance finance approval

## 70. UNPROVEN:ACC|bank_payment|behaviour — 235 scenarios

- ACC-ORG-02979: Recover safely from bank API timeouts.
- ACC-ORG-02980: Recover safely from interrupted bank connections.
- ACC-ORG-04011: Allow separate accounts at the same financial institution.
- ACC-ORG-04012: Store the bank's legal name.
- ACC-ORG-04013: Store the bank's trading name.

## 71. UNPROVEN:HR|org_structure|behaviour — 234 scenarios

- HR-ORG-017: Multiple legal entities
- HR-ORG-018: Multiple entities with shared employees
- HR-ORG-019: Separate legal entities with similar names
- HR-ORG-020: Separate organizations with shared owners
- HR-ORG-021: Parent and subsidiary

## 72. UNPROVEN:ACC|reporting|reject — 234 scenarios

- ACC-ORG-06666: Verify that an account cannot be assigned to conflicting statement lines without a valid mapping rule.
- ACC-ORG-06676: Verify that negative balances are displayed according to the selected presentation format.
- ACC-ORG-06677: Verify that zero balances follow the configured statement display policy.
- ACC-ORG-06700: Verify that financial statement layouts can be validated for missing and conflicting account mappings.
- ACC-ORG-06729: Verify that cost of sales is classified separately where required.

## 73. UNPROVEN:ACC|invoice_ar|lifecycle — 227 scenarios

- ACC-ORG-00306: Create an accounts-receivable control account.
- ACC-ORG-00639: Apply the correct cut-off to accounts-receivable postings.
- ACC-ORG-00652: Permit journals but prohibit supplier invoices in a restricted period.
- ACC-ORG-00913: Create an opening-balance entry for an accounts-receivable control account.
- ACC-ORG-02017: Update a supplier trading name without changing historical invoices.

## 74. UNPROVEN:HR|resilience|lifecycle — 226 scenarios

- HR-ORG-110: Concurrent organizational edits
- HR-ORG-246: Database connection loss during update
- HR-ORG-247: Application restart during restructuring
- HR-ORG-271: Concurrent name and hierarchy change
- HR-ORG-485: Two concurrent restructure proposals

## 75. UNPROVEN:PAY|tax_statutory|approve — 226 scenarios

- PAY-ORG-0740: Handle approver account suspension
- PAY-ORG-0774: Handle notification failure after finalization
- PAY-ORG-0795: Generate finalization certificate
- PAY-ORG-0796: Verify finalization certificate integrity
- PAY-ORG-0797: Retrieve finalization certificate later

## 76. UNPROVEN:ACC|invoice_ar|calculate — 218 scenarios

- ACC-ORG-02216: Detect line-level discount calculation errors.
- ACC-ORG-02217: Detect invoice-level discount calculation errors.
- ACC-ORG-02220: Detect rounding differences within configured tolerances.
- ACC-ORG-02225: Preserve invoice precision before accounting rounding.
- ACC-ORG-02293: Validate late-payment charge calculations.

## 77. UNPROVEN:HR|audit_trail|lifecycle — 217 scenarios

- HR-ORG-191: Assignment starts and ends on the same day
- HR-ORG-192: Adjacent assignments
- HR-ORG-193: Same-day department transfer
- HR-ORG-195: Future assignment cancelled
- HR-ORG-196: Future assignment modified

## 78. UNPROVEN:ACC|currency_fx|behaviour — 215 scenarios

- ACC-ORG-00707: Support currencies whose symbols are not unique.
- ACC-ORG-00708: Display currency codes alongside ambiguous currency symbols.
- ACC-ORG-00711: Support a currency with two decimal places.
- ACC-ORG-00712: Support a currency with three decimal places.
- ACC-ORG-00715: Validate transaction amounts against currency precision.

## 79. UNPROVEN:PAY|currency_fx|reject — 209 scenarios

- PAY-ORG-0052: Reject unsupported payroll currency
- PAY-ORG-0055: Prevent currency-symbol-only identification
- PAY-ORG-0058: Reject missing compensation currency
- PAY-ORG-0061: Reject missing exchange rate
- PAY-ORG-0062: Reject stale exchange rate

## 80. UNPROVEN:ACC|payroll_inputs|calculate — 209 scenarios

- ACC-ORG-01528: Recalculate affected ledger balances after reversal.
- ACC-ORG-01576: Create an adjusting journal for an accrued expense.
- ACC-ORG-01577: Create an adjusting journal for accrued revenue.
- ACC-ORG-01587: Record supporting calculations for an adjustment.
- ACC-ORG-01597: Calculate the remaining unreversed balance.

## 81. UNPROVEN:ACC|payroll_inputs|report — 208 scenarios

- ACC-ORG-01535: Handle reversal after the original journal has been included in a report.
- ACC-ORG-01536: Preserve previously generated reports and identify subsequent reversal activity.
- ACC-ORG-02790: Report disputes by supplier.
- ACC-ORG-02791: Report disputes by department.
- ACC-ORG-02792: Report disputes by dispute category.

## 82. UNPROVEN:PAY|payroll_inputs|behaviour — 206 scenarios

- PAY-ORG-1294: Rehire with old allowances
- PAY-ORG-1401: Transport allowance
- PAY-ORG-1402: Transport allowance not contracted
- PAY-ORG-1403: Transport allowance fixed amount
- PAY-ORG-1405: Transport allowance distance-based

## 83. UNPROVEN:PAY|bank_payment|calculate — 205 scenarios

- PAY-ORG-2772: Prorate a fixed payment across three assignments; preserve total amount.
- PAY-ORG-2773: Prorate payment with split totals below 100%; flag unallocated balance.
- PAY-ORG-2776: Prorate payment after assignment correction; recalculate allocation.
- PAY-ORG-2777: Prorate payment across legal entities; preserve entity ownership.
- PAY-ORG-2778: Prorate payment across cost centres; preserve allocation totals.

## 84. UNPROVEN:ACC|bank_payment|calculate — 205 scenarios

- ACC-ORG-03821: Recalculate available credit after receipt allocation.
- ACC-ORG-03823: Recalculate available credit after receipt reversal.
- ACC-ORG-03877: Recalculate provisions after receipts.
- ACC-ORG-04129: Calculate the cashbook running balance.
- ACC-ORG-04130: Calculate the cashbook balance for a selected date.

## 85. UNPROVEN:HR|invoice_ar|pay — 201 scenarios

- HR-ORG-4398: Optional personal fields remain optional
- HR-ORG-4401: Phone number format follows country context
- HR-ORG-4402: International phone numbers are supported
- HR-ORG-4403: Name fields support multiple naming conventions
- HR-ORG-4404: Mononyms are accepted

## 86. UNPROVEN:PAY|general_other|lifecycle — 201 scenarios

- PAY-ORG-0001: Create payroll for a new organization
- PAY-ORG-0004: Configure multiple payroll entities
- PAY-ORG-0006: Change payroll entity
- PAY-ORG-0009: Configure organization payroll name
- PAY-ORG-0010: Configure payroll reference prefix

## 87. UNPROVEN:PAY|journal_gl|reject — 199 scenarios

- PAY-ORG-7002: Configure payroll posting to a single legal entity; prevent posting to another entity.
- PAY-ORG-7031: Configure an inactive expense account; prevent new postings to it.
- PAY-ORG-7032: Configure an inactive liability account; prevent new postings to it.
- PAY-ORG-7060: Configure no fallback for missing mappings; block posting when a required mapping is absent.
- PAY-ORG-7069: Configure a closed accounting period; prevent ordinary posting into it.

## 88. UNPROVEN:ACC|payroll_inputs|reject — 199 scenarios

- ACC-ORG-00537: Prevent an adjustment period from overlapping ordinary periods.
- ACC-ORG-01502: Reject a reversal request for a nonexistent journal.
- ACC-ORG-01503: Reject a reversal request for an unposted journal.
- ACC-ORG-01504: Reject a reversal request for a journal already fully reversed.
- ACC-ORG-01513: Prevent duplicate reversal references.

## 89. UNPROVEN:ACC|payroll_inputs|behaviour — 199 scenarios

- ACC-ORG-00538: Restrict adjustment-period use to permitted accounting entries.
- ACC-ORG-00947: Record the reason for an opening-balance adjustment.
- ACC-ORG-00950: Preserve the original opening-balance values after an adjustment.
- ACC-ORG-01506: Preserve original transaction amounts in reversal lines.
- ACC-ORG-01509: Preserve original dimensions in reversal lines.

## 90. UNPROVEN:PAY|payslip|lifecycle — 197 scenarios

- PAY-ORG-11182: Verify that masking rule changes apply to newly generated payslips.
- PAY-ORG-13079: Verify an integration can be configured for payslip delivery data.
- PAY-ORG-13968: Verify a full integration workflow can deliver an employee payslip reference.
- PAY-ORG-13969: Verify the payslip reference is linked to the correct employee.
- PAY-ORG-14036: Generate a payslip for an employee whose contract changed during the period.

## 91. UNPROVEN:ACC|tax_statutory|approve — 196 scenarios

- ACC-ORG-00449: Record approval for an account-code exception.
- ACC-ORG-00459: Apply an approved numbering-rule change prospectively.
- ACC-ORG-01146: Handle a notification delivery failure without losing the approval task.
- ACC-ORG-01316: Apply category-specific approval requirements.
- ACC-ORG-01334: Create a journal from an approved expense claim.

## 92. UNPROVEN:PAY|payslip|report — 192 scenarios

- PAY-ORG-14100: Ensure a completed payslip generation job reports the correct number of generated documents.
- PAY-ORG-14101: Display the employee's legal name on the payslip.
- PAY-ORG-14102: Display the employee's preferred name according to the organization's payslip policy.
- PAY-ORG-14103: Display the employee number accurately.
- PAY-ORG-14104: Display the correct legal entity name.

## 93. UNPROVEN:ACC|invoice_ar|pay — 192 scenarios

- ACC-ORG-02080: Distinguish payment hold from invoice-processing hold.
- ACC-ORG-02082: Permit payment of an explicitly exempted invoice.
- ACC-ORG-02139: Extract payment terms.
- ACC-ORG-02140: Extract bank payment instructions.
- ACC-ORG-02199: Record invoice receipt timestamp.

## 94. UNPROVEN:ACC|general_other|post_lock — 192 scenarios

- ACC-ORG-03885: Post provision releases to configured accounts.
- ACC-ORG-03888: Reverse a provision posted in error.
- ACC-ORG-03895: Post bad debt write-offs to the correct accounts.
- ACC-ORG-06003: Verify that a financial close calendar supports a non-calendar financial year.
- ACC-ORG-06030: Verify that calendar changes do not silently change existing posted transaction dates.

## 95. UNPROVEN:ACC|bank_payment|reject — 190 scenarios

- ACC-ORG-00290: Prevent deactivation of an account with unresolved reconciliation dependencies.
- ACC-ORG-00386: Prevent reconciliation-setting changes that invalidate an active reconciliation.
- ACC-ORG-02933: Prevent deletion of executed payment records.
- ACC-ORG-04003: Reject a bank account without an account name.
- ACC-ORG-04004: Reject a bank account without an owning legal entity.

## 96. UNPROVEN:PAY|payroll_run|pay — 189 scenarios

- PAY-ORG-0126: Configure payment date
- PAY-ORG-0127: Configure multiple payment dates
- PAY-ORG-0128: Configure advance payment date
- PAY-ORG-0215: Configure group-level payment date
- PAY-ORG-0602: Create separate run for each pay group

## 97. UNPROVEN:PAY|filing|lifecycle — 189 scenarios

- PAY-ORG-0503: Configure separate input windows by group
- PAY-ORG-0504: Configure separate input windows by component
- PAY-ORG-0506: Configure input window by source
- PAY-ORG-0536: Edit draft input
- PAY-ORG-0540: Edit input after finalization

## 98. UNPROVEN:HR|general_other|calculate — 187 scenarios

- HR-ORG-404: Structural corruption through stale background job
- HR-ORG-405: Inconsistent derived organizational data
- HR-ORG-550: Rule enforced through background jobs
- HR-ORG-956: Unknown custom attributes survive round-trip
- HR-ORG-1276: Partial background job failure

## 99. UNPROVEN:ACC|reporting|calculate — 182 scenarios

- ACC-ORG-06196: Verify that accrual reports identify estimates with large subsequent variances.
- ACC-ORG-06197: Verify that accrual reports identify estimates outstanding beyond their expected settlement date.
- ACC-ORG-06673: Verify that parent statement lines calculate from their child lines correctly.
- ACC-ORG-06723: Verify that gross profit is calculated correctly.
- ACC-ORG-06724: Verify that operating profit is calculated correctly.

## 100. UNPROVEN:ACC|payroll_inputs|lifecycle — 180 scenarios

- ACC-ORG-00318: Create a loan payable account.
- ACC-ORG-00321: Create an equity account.
- ACC-ORG-00535: Configure an adjustment period separately from normal periods.
- ACC-ORG-00536: Create a year-end adjustment period.
- ACC-ORG-00600: Verify that every date in a configured fiscal year maps to exactly one valid ordinary accounting period or an explicitly configured adjustment period.

## 101. UNPROVEN:ACC|payroll_inputs|post_lock — 178 scenarios

- ACC-ORG-01501: Reverse a posted journal using an authorized reversal process.
- ACC-ORG-01526: Preserve the original posting timestamp.
- ACC-ORG-01527: Preserve the reversal posting timestamp.
- ACC-ORG-01552: Preserve the original posted journal after correction.
- ACC-ORG-01560: Record the correction's effective date separately from its posting date.

## 102. UNPROVEN:ACC|invoice_ar|reject — 178 scenarios

- ACC-ORG-02078: Prevent invoice approval for a blocked supplier.
- ACC-ORG-02089: Prevent retirement of a supplier with unpaid invoices.
- ACC-ORG-02111: Reject an unsupported document format.
- ACC-ORG-02112: Reject a corrupted invoice attachment.
- ACC-ORG-02113: Detect an empty uploaded document.

## 103. UNPROVEN:HR|recruitment_hr|reject — 176 scenarios

- HR-ORG-328: Headcount exceeds plan
- HR-ORG-627: Same person imported from two sources
- HR-ORG-628: Same name, different people
- HR-ORG-629: Different names, same verified identity
- HR-ORG-630: Transliteration differences

## 104. UNPROVEN:PAY|currency_fx|behaviour — 171 scenarios

- PAY-ORG-0054: Display currency symbols correctly
- PAY-ORG-0059: Handle employee currency differing from entity currency
- PAY-ORG-0071: Identify source and target currencies
- PAY-ORG-0086: Parse decimal separator correctly
- PAY-ORG-0087: Parse grouped thousands correctly

## 105. UNPROVEN:PAY|payroll_inputs|pay — 170 scenarios

- PAY-ORG-0130: Configure weekend payment adjustment
- PAY-ORG-1453: Allowance one-time payment
- PAY-ORG-1454: Allowance recurring payment
- PAY-ORG-1534: Joining bonus repayment clause
- PAY-ORG-1535: Joining bonus repayment condition triggered

## 106. UNPROVEN:PAY|bank_payment|approve — 169 scenarios

- PAY-ORG-0748: Detect payment destination change after approval
- PAY-ORG-0770: Reconcile reversal against original run
- PAY-ORG-0798: Compare finalized run with payment instruction
- PAY-ORG-1603: Vehicle private use approved
- PAY-ORG-1690: Benefit enrollment approved

## 107. UNPROVEN:PAY|integration|reject — 166 scenarios

- PAY-ORG-0181: Reject malformed calendar import
- PAY-ORG-0182: Detect duplicate periods in import
- PAY-ORG-0249: Reject unknown employee in group import
- PAY-ORG-0250: Reject unknown group in membership import
- PAY-ORG-0251: Detect duplicate employee rows in import

## 108. UNPROVEN:ACC|bank_payment|post_lock — 166 scenarios

- ACC-ORG-01281: Reconcile journal totals against ledger totals after posting.
- ACC-ORG-01282: Reconcile account-level totals against journal-level totals.
- ACC-ORG-01283: Reconcile ledger totals against stored control totals.
- ACC-ORG-01284: Reconcile period-level totals against posted journal batches.
- ACC-ORG-01285: Reconcile entity-level totals against its ledgers.

## 109. UNPROVEN:ACC|tax_statutory|pay — 166 scenarios

- ACC-ORG-01338: Create a journal from a loan repayment transaction.
- ACC-ORG-02337: Match invoice tax treatment to purchase order tax treatment.
- ACC-ORG-02442: Generate a withholding certificate for a partial payment.
- ACC-ORG-02449: Reverse withholding on a fully reversed payment.
- ACC-ORG-02689: Restore withholding balances after payment reversal.

## 110. UNPROVEN:ACC|fixed_asset|calculate — 166 scenarios

- ACC-ORG-05002: Verify that an expense below the organisation's capitalisation threshold is not automatically capitalised.
- ACC-ORG-05003: Verify that an asset exactly equal to the capitalisation threshold follows the configured threshold policy.
- ACC-ORG-05005: Verify that the system supports different capitalisation thresholds for different asset categories.
- ACC-ORG-05006: Verify that capitalisation thresholds can vary by legal entity.
- ACC-ORG-05007: Verify that capitalisation thresholds can vary by country.

## 111. UNPROVEN:ACC|tax_statutory|post_lock — 165 scenarios

- ACC-ORG-00381: Change an account's classification before its first posting.
- ACC-ORG-01300: Complete a full journal-to-ledger posting and integrity verification.
- ACC-ORG-01307: Create a closing journal category.
- ACC-ORG-01317: Apply category-specific posting restrictions.
- ACC-ORG-01394: Preserve dimensions in posted ledger entries.

## 112. UNPROVEN:HR|isolation|behaviour — 163 scenarios

- HR-ORG-099: Time-zone boundary
- HR-ORG-415: Position exists across organizational units
- HR-ORG-428: Project manager authority boundary
- HR-ORG-507: Organization-wide default policy
- HR-ORG-508: Child unit inherits parent policy

## 113. UNPROVEN:PAY|currency_fx|lifecycle — 161 scenarios

- PAY-ORG-0051: Configure entity payroll currency
- PAY-ORG-0053: Configure currency minor units
- PAY-ORG-0056: Configure permitted payroll currencies
- PAY-ORG-0057: Assign employee compensation currency
- PAY-ORG-0060: Configure exchange-rate source

## 114. UNPROVEN:PAY|reporting|reject — 160 scenarios

- PAY-ORG-6114: Generate periods for two obligations with different frequencies; prevent accidental shared boundaries.
- PAY-ORG-6116: Regenerate a period with existing submissions; prevent destructive replacement.
- PAY-ORG-6117: Generate the same period twice; prevent duplicate period records.
- PAY-ORG-6118: Generate overlapping reporting periods; reject the overlap.
- PAY-ORG-6119: Generate reporting periods with a missing interval; detect the gap.

## 115. UNPROVEN:PAY|audit_trail|behaviour — 158 scenarios

- PAY-ORG-0025: Preserve administrator audit history
- PAY-ORG-0400: Reconstruct historical eligibility
- PAY-ORG-0453: Refresh population with audit
- PAY-ORG-0911: Version payroll configuration
- PAY-ORG-0912: Compare configuration versions

## 116. UNPROVEN:PAY|isolation|calculate — 158 scenarios

- PAY-ORG-1330: Salary rounding boundary
- PAY-ORG-1809: Contribution rate boundary
- PAY-ORG-2013: Calculate salary across three rate changes; apply each date boundary.
- PAY-ORG-2057: Calculate salary across a year boundary; preserve both applicable rate periods.
- PAY-ORG-2058: Calculate salary across a month boundary; respect each period's dates.

## 117. UNPROVEN:ACC|currency_fx|report — 157 scenarios

- ACC-ORG-00741: Configure an entity's presentation currency.
- ACC-ORG-00742: Configure a reporting currency separately from the functional currency.
- ACC-ORG-00760: Report imported transactions with unsupported currencies.
- ACC-ORG-00775: Display the correct currency symbol in generated reports.
- ACC-ORG-00777: Display the ISO currency code in multi-currency reports.

## 118. UNPROVEN:ACC|invoice_ar|report — 155 scenarios

- ACC-ORG-02300: Produce a validation report identifying every failed rule.
- ACC-ORG-02671: Reconcile payment deductions to invoice balance.
- ACC-ORG-02816: Exclude fully settled invoices from outstanding balances.
- ACC-ORG-02841: Identify overdue supplier invoices.
- ACC-ORG-02842: Identify invoices approaching their due dates.

## 119. UNPROVEN:HR|employee_hr|lifecycle — 153 scenarios

- HR-ORG-221: Bulk employee reassignment
- HR-ORG-272: Structural change during employee deactivation
- HR-ORG-353: Entity restructuring with shared employees
- HR-ORG-480: Simulated structure has unresolved employees
- HR-ORG-747: One person, multiple employment records

## 120. UNPROVEN:ACC|close_period|reject — 150 scenarios

- ACC-ORG-00502: Reject a fiscal year without a start date.
- ACC-ORG-00503: Reject a fiscal year without an end date.
- ACC-ORG-00504: Reject a fiscal year whose end date precedes its start date.
- ACC-ORG-00512: Prevent unintended gaps between consecutive fiscal years.
- ACC-ORG-00519: Reject duplicate fiscal-year labels where uniqueness is required.

## 121. UNPROVEN:PAY|privacy_security|lifecycle — 149 scenarios

- PAY-ORG-11164: Verify that revealed values are hidden again after the configured viewing period.
- PAY-ORG-11169: Verify that revealing a field does not change its underlying stored value.
- PAY-ORG-11180: Verify that masking rule changes are audited.
- PAY-ORG-11184: Verify that masking rule changes apply to newly generated exports.
- PAY-ORG-11185: Verify that masking rule changes do not silently alter stored payroll values.

## 122. UNPROVEN:ACC|bank_payment|lifecycle — 146 scenarios

- ACC-ORG-00111: Configure a cash-basis accounting book where supported.
- ACC-ORG-00304: Create a cash account.
- ACC-ORG-00305: Create a bank account.
- ACC-ORG-00641: Apply the correct cut-off to bank-generated transactions.
- ACC-ORG-00911: Create an opening-balance entry for a cash account.

## 123. UNPROVEN:ACC|bank_payment|pay — 145 scenarios

- ACC-ORG-02925: Record payment instruction changes.
- ACC-ORG-02926: Record payment status changes.
- ACC-ORG-02973: Receive bank payment status updates.
- ACC-ORG-02974: Match bank settlement references to payment instructions.
- ACC-ORG-02997: Recover a payment workflow after a service interruption.

## 124. UNPROVEN:HR|org_structure|lifecycle — 143 scenarios

- HR-ORG-026: Legal entity merger
- HR-ORG-027: Legal entity split
- HR-ORG-044: Location with changing jurisdiction
- HR-ORG-057: Manager changes department
- HR-ORG-065: Create an unoccupied position

## 125. UNPROVEN:PAY|employee_hr|reject — 140 scenarios

- PAY-ORG-0306: Prevent eligibility before employment start
- PAY-ORG-0307: Prevent eligibility after employment end
- PAY-ORG-0309: Reject nonexistent employee reference
- PAY-ORG-0310: Reject nonexistent employment reference
- PAY-ORG-0312: Prevent payroll record linked to wrong employment

## 126. UNPROVEN:PAY|permission|approve — 140 scenarios

- PAY-ORG-0778: Handle permission revocation during finalization
- PAY-ORG-3405: Calculate a voluntary deduction with a backdated authorization; follow approved correction process.
- PAY-ORG-3407: Calculate a voluntary deduction with amended authorization; use the approved version.
- PAY-ORG-5407: Download file by authorised approver — Permit download where the role allows it.
- PAY-ORG-5506: Approval threshold based on batch amount — Apply the correct approval level at the configured threshold.

## 127. UNPROVEN:ACC|currency_fx|reject — 138 scenarios

- ACC-ORG-00114: Reject a book without a valid functional currency.
- ACC-ORG-00116: Prevent an unsupported functional-currency change after posting begins.
- ACC-ORG-00702: Reject a currency record without a currency code.
- ACC-ORG-00703: Reject an invalid currency-code format.
- ACC-ORG-00704: Prevent duplicate currency records for the same currency identifier.

## 128. UNPROVEN:PAY|employee_hr|lifecycle — 137 scenarios

- PAY-ORG-0305: End payroll eligibility
- PAY-ORG-0319: Validate employee status at period start
- PAY-ORG-0320: Validate employee status at period end
- PAY-ORG-0346: Handle employee nationality change
- PAY-ORG-0347: Handle employee residency change

## 129. UNPROVEN:PAY|permission|lifecycle — 135 scenarios

- PAY-ORG-0505: Configure input window by user role
- PAY-ORG-0901: Require permission to create payroll configuration
- PAY-ORG-0902: Require permission to edit payroll configuration
- PAY-ORG-1198: Immigration permission renewed
- PAY-ORG-2616: Apply a correction spanning a role change; use each role's applicable rate.

## 130. UNPROVEN:ACC|journal_gl|report — 134 scenarios

- ACC-ORG-00117: Create a secondary reporting book.
- ACC-ORG-00119: Maintain separate reporting rules across accounting books.
- ACC-ORG-00128: Configure a book's reporting frequency.
- ACC-ORG-00129: Support monthly reporting for an accounting book.
- ACC-ORG-00130: Support quarterly reporting for an accounting book.

## 131. UNPROVEN:ACC|journal_gl|approve — 134 scenarios

- ACC-ORG-00179: Submit a book configuration change for approval.
- ACC-ORG-00182: Require approval before changing the accounting basis.
- ACC-ORG-00184: Record approval details for a book configuration change.
- ACC-ORG-00369: Change an account code through an approved migration process.
- ACC-ORG-00372: Merge two accounts with historical balances using an approved process.

## 132. UNPROVEN:PAY|tax_statutory|pay — 133 scenarios

- PAY-ORG-0194: Configure calendar notification schedule
- PAY-ORG-0239: Assign shift workforce to pay group
- PAY-ORG-0288: Configure group-specific notifications
- PAY-ORG-1650: Pension contribution refund
- PAY-ORG-1785: Contribution base retroactive payment

## 133. UNPROVEN:ACC|payroll_inputs|approve — 133 scenarios

- ACC-ORG-00653: Permit approved adjustments but prohibit ordinary transactions.
- ACC-ORG-00946: Allow an explicitly approved opening-balance adjustment account.
- ACC-ORG-00948: Require approval for an opening-balance adjustment.
- ACC-ORG-01516: Record the user approving a reversal.
- ACC-ORG-01518: Apply an approval workflow to journal reversals.

## 134. UNPROVEN:HR|integration|lifecycle — 129 scenarios

- HR-ORG-361: Import employee assignments before department creation
- HR-ORG-365: Import incomplete historical assignments
- HR-ORG-366: Import overlapping historical assignments
- HR-ORG-656: Parent reference changes during import
- HR-ORG-819: Source record is deleted externally

## 135. UNPROVEN:PAY|payroll_run|report — 127 scenarios

- PAY-ORG-0658: Reconcile component count
- PAY-ORG-0801: Enforce one active run per configured scope
- PAY-ORG-0802: Permit distinct authorized run types
- PAY-ORG-0805: Permit legitimate separate employment runs
- PAY-ORG-0806: Reconcile all runs for a period

## 136. UNPROVEN:ACC|permission|approve — 127 scenarios

- ACC-ORG-01120: Validate delegate authorization at the time of approval.
- ACC-ORG-01164: Reassign pending journals when an approver loses authorization.
- ACC-ORG-01167: Revalidate approval permission immediately before recording approval.
- ACC-ORG-02501: Submit a validated invoice for approval.
- ACC-ORG-02504: Assign an invoice to the configured approval workflow.

## 137. UNPROVEN:PAY|payroll_inputs|lifecycle — 125 scenarios

- PAY-ORG-1049: Assignment with local allowance
- PAY-ORG-1054: Assignment with hardship allowance
- PAY-ORG-1066: Assignment with reimbursement
- PAY-ORG-1067: Assignment with unsupported reimbursement
- PAY-ORG-1068: Assignment with disputed reimbursement

## 138. UNPROVEN:PAY|payroll_run|lifecycle — 124 scenarios

- PAY-ORG-0601: Create regular payroll run
- PAY-ORG-0604: Create authorized replacement run
- PAY-ORG-0605: Create run with unique reference
- PAY-ORG-0607: Link run to correct organization
- PAY-ORG-0608: Link run to correct legal entity

## 139. UNPROVEN:PAY|payroll_run|behaviour — 121 scenarios

- PAY-ORG-1301: Fixed monthly salary
- PAY-ORG-1302: Fixed annual salary
- PAY-ORG-1303: Fixed hourly rate
- PAY-ORG-1304: Fixed daily rate
- PAY-ORG-1305: Fixed weekly salary

## 140. UNPROVEN:HR|bank_payment|report — 120 scenarios

- HR-ORG-370: Reconcile migrated structure
- HR-ORG-734: Disaster recovery reconciliation
- HR-ORG-988: Detect orphaned positions
- HR-ORG-991: Reconcile organizational counts after migration
- HR-ORG-992: Reconcile relationship history

## 141. UNPROVEN:PAY|close_period|lifecycle — 120 scenarios

- PAY-ORG-6609: Create a deadline based on a month-end rule; handle different month lengths.
- PAY-ORG-7068: Configure a fiscal calendar different from the payroll calendar; map periods correctly.
- PAY-ORG-9820: Identify employees with incomplete year-end information.
- PAY-ORG-9827: Verify all mandatory authority acknowledgements have been received.
- PAY-ORG-9851: Detect a payroll period omitted from annual totals.

## 142. UNPROVEN:HR|recruitment_hr|approve — 118 scenarios

- HR-ORG-217: Frozen position with approved pending hire
- HR-ORG-324: Vacant position versus unapproved position
- HR-ORG-325: Position approved but not funded
- HR-ORG-326: Position funded but not approved
- HR-ORG-347: Department transfer affects open approvals

## 143. UNPROVEN:PAY|time_leave|calculate — 118 scenarios

- PAY-ORG-2004: Calculate salary with multiple unpaid absences; count each eligible absence once.
- PAY-ORG-2005: Calculate salary with a paid absence; preserve eligible salary.
- PAY-ORG-2006: Calculate salary with mixed paid and unpaid absences; distinguish both correctly.
- PAY-ORG-2031: Calculate salary with a changed work schedule; apply its effective date.
- PAY-ORG-2064: Calculate salary for a period with public holidays; apply configured holiday treatment.

## 144. UNPROVEN:HR|permission|lifecycle — 117 scenarios

- HR-ORG-234: Permission escalation through hierarchy changes
- HR-ORG-236: Access after entity transfer
- HR-ORG-467: Position title changes without role change
- HR-ORG-577: Emergency policy administrator
- HR-ORG-587: Position creation requires budget authorization

## 145. UNPROVEN:PAY|close_period|post_lock — 116 scenarios

- PAY-ORG-0412: Close period with excluded employees
- PAY-ORG-0421: Reclose reopened period
- PAY-ORG-0424: Archive closed period
- PAY-ORG-4825: Recalculate with locked prior period
- PAY-ORG-6131: Close a reporting period with all obligations satisfied; mark it complete.

## 146. UNPROVEN:ACC|integration|behaviour — 116 scenarios

- ACC-ORG-00089: Export an entity's configuration record.
- ACC-ORG-00090: Import a valid entity configuration record.
- ACC-ORG-00097: Validate entity configuration after bulk import.
- ACC-ORG-00099: Record the source and timestamp of an entity import.
- ACC-ORG-00100: Verify that an entity's complete configuration survives export and re-import.

## 147. UNPROVEN:HR|permission|reject — 114 scenarios

- HR-ORG-117: Unauthorized hierarchy modification
- HR-ORG-233: Unauthorized parent modification
- HR-ORG-239: Unauthorized organizational export
- HR-ORG-256: Approval by unauthorized substitute
- HR-ORG-510: Local policy attempts unauthorized override

## 148. UNPROVEN:ACC|invoice_ar|post_lock — 113 scenarios

- ACC-ORG-02813: Include posted credit notes in supplier balances.
- ACC-ORG-02814: Exclude unposted credit notes from posted balances.
- ACC-ORG-02924: Record invoice posting changes.
- ACC-ORG-03088: Restrict changes to a posted opening balance.
- ACC-ORG-03129: Permit authorized invoice-number correction before posting.

## 149. UNPROVEN:ACC|ap_bill|behaviour — 111 scenarios

- ACC-ORG-02009: Allow two suppliers sharing a legitimate group registration.
- ACC-ORG-02014: Validate supplier registration numbers by country.
- ACC-ORG-02016: Store supplier legal name separately from trading name.
- ACC-ORG-02019: Record supplier incorporation country.
- ACC-ORG-02020: Record supplier operating country.

## 150. UNPROVEN:ACC|currency_fx|calculate — 110 scenarios

- ACC-ORG-00717: Apply the configured rounding rule to permitted excess decimal places.
- ACC-ORG-00718: Preserve the original submitted amount when a rounded amount is stored.
- ACC-ORG-00810: Preserve the stored exchange rate without display-only rounding.
- ACC-ORG-01619: Calculate a functional-currency equivalent using a direct rate.
- ACC-ORG-01620: Calculate a functional-currency equivalent using an inverse rate.

## 151. UNPROVEN:PAY|permission|behaviour — 109 scenarios

- PAY-ORG-0903: Require permission to activate payroll configuration
- PAY-ORG-0931: Validate agent permission at execution time
- PAY-ORG-1196: Immigration permission expiry
- PAY-ORG-1197: Immigration permission expired
- PAY-ORG-1199: Immigration permission pending

## 152. UNPROVEN:PAY|payroll_run|approve — 105 scenarios

- PAY-ORG-0614: Create run from approved template
- PAY-ORG-0634: Preserve run configuration after approval
- PAY-ORG-0665: Recalculate after approved rule change
- PAY-ORG-0684: Assign reviewer
- PAY-ORG-0686: Reassign unavailable reviewer

## 153. UNPROVEN:HR|reporting|behaviour — 103 scenarios

- HR-ORG-218: Position budget dependency
- HR-ORG-935: Forecast after planned restructure
- HR-ORG-1747: Headcount versus FTE distinction
- HR-ORG-1748: Vacancies excluded from actual workforce
- HR-ORG-1750: Effective-date workforce projections

## 154. UNPROVEN:ACC|close_period|lifecycle — 102 scenarios

- ACC-ORG-00501: Create a fiscal year for an accounting book.
- ACC-ORG-00505: Create a calendar-year fiscal year.
- ACC-ORG-00506: Create a fiscal year beginning in a non-January month.
- ACC-ORG-00507: Create a fiscal year spanning two calendar years.
- ACC-ORG-00508: Create a fiscal year with a configured 52-week structure.

## 155. UNPROVEN:ACC|fixed_asset|reject — 101 scenarios

- ACC-ORG-05004: Verify that an asset exceeding the capitalisation threshold is eligible for capitalisation.
- ACC-ORG-05020: Verify that abnormal wastage is excluded from capitalised asset cost where required.
- ACC-ORG-05027: Verify that non-recoverable purchase taxes are included in asset cost where required.
- ACC-ORG-05035: Verify that an asset received as a donation can be recognised using the required valuation basis.
- ACC-ORG-05042: Verify that an asset cannot be capitalised twice from the same acquisition source.

## 156. UNPROVEN:ACC|recruitment_hr|lifecycle — 99 scenarios

- ACC-ORG-00816: Record the identity of the external rate provider.
- ACC-ORG-03377: Stop recurring billing after contract termination.
- ACC-ORG-05301: Verify that a component can be transferred independently where policy permits.
- ACC-ORG-05361: Verify that an asset can be transferred between departments within the same entity.
- ACC-ORG-05362: Verify that an asset can be transferred between cost centres.

## 157. UNPROVEN:ACC|fixed_asset|behaviour — 97 scenarios

- ACC-ORG-05945: Verify that imported accumulated depreciation values are validated.
- ACC-ORG-05948: Verify that imported depreciation methods are validated.
- ACC-ORG-05967: Verify that migrated assets retain their historical depreciation schedules when supplied.
- ACC-ORG-05969: Verify that migrated assets retain their original accumulated depreciation balances.
- ACC-ORG-05995: Verify that a large depreciation run completes without losing eligible assets.

## 158. UNPROVEN:PAY|close_period|reject — 96 scenarios

- PAY-ORG-0409: Prevent direct draft-to-closed transition
- PAY-ORG-0410: Prevent closed-to-open direct transition
- PAY-ORG-0411: Close empty payroll period
- PAY-ORG-0413: Prevent period closure with unresolved blocking errors
- PAY-ORG-2737: Prorate with missing period dates; block calculation.

## 159. UNPROVEN:ACC|ap_bill|pay — 96 scenarios

- ACC-ORG-02031: Set a default payment contact.
- ACC-ORG-02037: Store supplier payment instructions.
- ACC-ORG-02038: Store supplier contractual payment terms.
- ACC-ORG-02039: Assign standard payment terms to a supplier.
- ACC-ORG-02321: Handle multiple deliveries against one purchase order.

## 160. UNPROVEN:PAY|time_leave|behaviour — 94 scenarios

- PAY-ORG-0321: Handle employee on leave
- PAY-ORG-0322: Handle unpaid leave
- PAY-ORG-0323: Handle paid leave
- PAY-ORG-0324: Handle partial-period leave
- PAY-ORG-0325: Handle overlapping leave records

## 161. UNPROVEN:PAY|journal_gl|post_lock — 92 scenarios

- PAY-ORG-7003: Configure payroll posting for multiple legal entities; preserve entity separation.
- PAY-ORG-7037: Configure a control account with restricted manual posting; preserve the restriction.
- PAY-ORG-7061: Configure payroll accounting for weekly payroll; preserve weekly posting periods.
- PAY-ORG-7062: Configure payroll accounting for biweekly payroll; preserve the correct posting dates.
- PAY-ORG-7132: Generate a journal for multiple employees; aggregate according to the configured posting level.

## 162. UNPROVEN:HR|agent_ai|approve — 90 scenarios

- HR-ORG-958: Agent distinguishes proposal from approval
- HR-ORG-1257: Agent instructed to bypass structural approval
- HR-ORG-1260: Agent confuses proposal with approval
- HR-ORG-1616: Agent distinguishes requestor from approver
- HR-ORG-1617: Agent detects self-approval restrictions

## 163. UNPROVEN:PAY|audit_trail|lifecycle — 90 scenarios

- PAY-ORG-0015: Change operating country with payroll history
- PAY-ORG-0399: Audit eligibility changes
- PAY-ORG-0907: Require reason for configuration change
- PAY-ORG-0908: Require effective date for configuration change
- PAY-ORG-0917: Audit configuration deletion

## 164. UNPROVEN:HR|employee_hr|reject — 89 scenarios

- HR-ORG-102: Duplicate employee assignment
- HR-ORG-389: Organizational relationship with invalid person reference
- HR-ORG-1568: Same person cannot satisfy two independent approval roles
- HR-ORG-3580: Invalid employee profile reassignment
- HR-ORG-4494: Invalid recipient address is handled

## 165. UNPROVEN:HR|notification|behaviour — 89 scenarios

- HR-ORG-4378: Reminder frequency respects configuration
- HR-ORG-4487: Welcome message uses correct employee identity
- HR-ORG-4489: Welcome message uses correct work location
- HR-ORG-4491: Welcome message respects preferred language
- HR-ORG-4495: Email bounce triggers follow-up

## 166. UNPROVEN:HR|tax_statutory|reject — 88 scenarios

- HR-ORG-735: Database constraints reject invalid identities
- HR-ORG-736: Database constraints reject orphan relationships
- HR-ORG-1816: Missing mandatory classification
- HR-ORG-2152: Suspension reason required
- HR-ORG-2998: Reject an obsolete classification for new positions

## 167. UNPROVEN:HR|time_leave|lifecycle — 87 scenarios

- HR-ORG-4331: Absence of eligible coordinator is handled
- HR-ORG-5047: Deadline falls on a public holiday
- HR-ORG-5497: Confirm employee start date
- HR-ORG-5498: Start date changed before plan creation
- HR-ORG-5499: Start date changed after plan creation

## 168. UNPROVEN:PAY|general_other|pay — 86 scenarios

- PAY-ORG-0101: Create monthly payroll calendar
- PAY-ORG-0102: Create weekly payroll calendar
- PAY-ORG-0103: Create biweekly payroll calendar
- PAY-ORG-0104: Create semimonthly payroll calendar
- PAY-ORG-0105: Create quarterly payroll calendar

## 169. UNPROVEN:PAY|currency_fx|report — 83 scenarios

- PAY-ORG-0809: Reconcile run totals by currency
- PAY-ORG-3277: Reconcile withholding across multiple currencies; preserve currency separation.
- PAY-ORG-5906: Reconcile a batch with mixed currencies — Reconcile each currency separately.
- PAY-ORG-5914: Reconcile by amount and currency — Use amount and currency as supporting criteria, not as sole proof where ambiguous.
- PAY-ORG-5926: Reconcile statement with incorrect currency — Flag the currency discrepancy.

## 170. UNPROVEN:ACC|bank_payment|approve — 83 scenarios

- ACC-ORG-01800: Complete a bulk journal import with validation, staging, approval, posting, and source reconciliation.
- ACC-ORG-02972: Submit approved payment instructions to the bank.
- ACC-ORG-04075: Record approved overdraft facility details.
- ACC-ORG-04161: Record the cash transaction approver.
- ACC-ORG-04196: Generate a cash transaction approval report.

## 171. UNPROVEN:HR|integration|reject — 81 scenarios

- HR-ORG-107: Import invalid hierarchy
- HR-ORG-636: Missing identifier during import
- HR-ORG-665: Migration with duplicate source records
- HR-ORG-666: Migration with missing mandatory relationships
- HR-ORG-676: Migration of empty and null values

## 172. UNPROVEN:HR|payroll_inputs|behaviour — 80 scenarios

- HR-ORG-7417: Accessibility adjustment request
- HR-ORG-7418: Adjustment confidentiality
- HR-ORG-7421: Meeting format adjustment
- HR-ORG-8151: Goal Complexity Adjustment
- HR-ORG-8177: Goal Risk Adjustment

## 173. UNPROVEN:PAY|audit_trail|approve — 80 scenarios

- PAY-ORG-0732: Preserve approval decisions by version
- PAY-ORG-0742: Preserve workflow version
- PAY-ORG-0759: Generate immutable final run version
- PAY-ORG-0760: Preserve pre-finalization versions
- PAY-ORG-0775: Handle audit-service failure during finalization

## 174. UNPROVEN:HR|time_leave|behaviour — 78 scenarios

- HR-ORG-1162: Authority during temporary absence
- HR-ORG-1557: Temporary substitute during absence
- HR-ORG-2620: Steward absence
- HR-ORG-4362: Public-holiday scheduling uses correct calendar
- HR-ORG-4594: Attendance is not inferred from enrolment

## 175. UNPROVEN:PAY|audit_trail|reject — 78 scenarios

- PAY-ORG-0008: Prevent deletion of entity with payroll history
- PAY-ORG-0906: Reject payroll configuration change
- PAY-ORG-0909: Prevent backdated configuration change without authority
- PAY-ORG-0910: Prevent future configuration change from applying early
- PAY-ORG-0914: Prevent restoring unapproved configuration

## 176. UNPROVEN:PAY|bank_payment|behaviour — 78 scenarios

- PAY-ORG-0351: Validate bank details availability
- PAY-ORG-0353: Handle employee without bank account
- PAY-ORG-0357: Preserve previous bank details securely
- PAY-ORG-1601: Employer-provided vehicle
- PAY-ORG-1602: Vehicle private-use restriction

## 177. UNPROVEN:PAY|employee_hr|approve — 78 scenarios

- PAY-ORG-0395: Require approval for eligibility override
- PAY-ORG-0414: Allow closure with approved warnings
- PAY-ORG-0419: Reopen period under approval
- PAY-ORG-0455: Add eligible employee manually with approval
- PAY-ORG-0495: Include employee with approved arrears-only item

## 178. UNPROVEN:ACC|payroll_inputs|pay — 78 scenarios

- ACC-ORG-02733: Process a credit note for an early-payment adjustment.
- ACC-ORG-02743: Refund an unused supplier credit.
- ACC-ORG-02775: Permit payment of an undisputed invoice portion.
- ACC-ORG-02779: Resolve a dispute through a payment adjustment.
- ACC-ORG-03501: Create a customer credit note manually.

## 179. UNPROVEN:PAY|resilience|behaviour — 77 scenarios

- PAY-ORG-0967: Test payroll backup restoration
- PAY-ORG-0968: Test backup restoration of run versions
- PAY-ORG-0969: Test backup restoration of audit history
- PAY-ORG-0970: Test backup restoration of configuration versions
- PAY-ORG-0972: Encrypt payroll backup

## 180. UNPROVEN:PAY|journal_gl|approve — 77 scenarios

- PAY-ORG-7083: Configure approval before journal posting; enforce the approval requirement.
- PAY-ORG-7152: Generate a journal after payroll approval; use the approved version.
- PAY-ORG-7158: Generate a journal after a payroll correction; use the latest approved version.
- PAY-ORG-7250: Verify journal totals remain balanced after an approved correction.
- PAY-ORG-7276: Verify journal references remain stable after approval.

## 181. UNPROVEN:HR|agent_ai|reject — 76 scenarios

- HR-ORG-374: Agent identifies missing organizational dependencies
- HR-ORG-376: Agent detects duplicate organizational concepts
- HR-ORG-383: Agent executes duplicate commands
- HR-ORG-610: Agent cannot infer approval from silence
- HR-ORG-613: Agent explains denied action without leaking data

## 182. UNPROVEN:ACC|currency_fx|post_lock — 76 scenarios

- ACC-ORG-00115: Change a book's functional currency before its first posting.
- ACC-ORG-00744: Change a future book's functional currency before posting begins.
- ACC-ORG-00800: Verify that every accounting amount retains its correct currency identity and configured precision through creation, posting, reporting, export, and restoration.
- ACC-ORG-00825: Change an exchange rate before it is used by a posted transaction.
- ACC-ORG-01224: Preserve the transaction currency in ledger records.

## 183. UNPROVEN:PAY|recruitment_hr|lifecycle — 75 scenarios

- PAY-ORG-0314: Handle legal entity transfer
- PAY-ORG-0371: Handle employee department transfer
- PAY-ORG-0442: Include employee terminated after period end
- PAY-ORG-0443: Handle termination on period start
- PAY-ORG-0444: Handle termination on period end

## 184. UNPROVEN:PAY|recruitment_hr|pay — 74 scenarios

- PAY-ORG-0151: Create second calendar for separate workforce
- PAY-ORG-0158: Handle employee transfer after cut-off
- PAY-ORG-0192: Transfer calendar ownership
- PAY-ORG-0201: Create first pay group
- PAY-ORG-0202: Create multiple pay groups

## 185. UNPROVEN:PAY|journal_gl|behaviour — 74 scenarios

- PAY-ORG-7125: Generate a journal with multiple earning components; preserve each component's mapping.
- PAY-ORG-7126: Generate a journal with multiple deduction components; preserve each component's mapping.
- PAY-ORG-7131: Generate a journal for one employee; verify employee-level source totals.
- PAY-ORG-7144: Generate a journal for multiple payroll groups; preserve group-level traceability.
- PAY-ORG-7168: Generate a journal with an expired cost centre; apply effective-date validation.

## 186. UNPROVEN:PAY|time_leave|reject — 72 scenarios

- PAY-ORG-0131: Reject missing holiday calendar
- PAY-ORG-2002: Calculate salary with zero unpaid absences; do not reduce earnings.
- PAY-ORG-2112: Calculate hours with a missing clock-out; flag incomplete time.
- PAY-ORG-2113: Calculate hours with a missing clock-in; flag incomplete time.
- PAY-ORG-2127: Calculate hours with duplicate attendance events; deduplicate by source identity.

## 187. UNPROVEN:PAY|permission|post_lock — 72 scenarios

- PAY-ORG-0598: Reopen input window with authorization
- PAY-ORG-7090: Configure an accounting integration with posting permissions; verify authorised posting capability.
- PAY-ORG-8284: Require special permission to reopen a closed period.
- PAY-ORG-8825: Detect revoked integration permissions.
- PAY-ORG-9981: Reopen a completed annual reporting process using authorised permissions.

## 188. UNPROVEN:ACC|close_period|approve — 72 scenarios

- ACC-ORG-00605: Require approval for a material fiscal-year configuration change.
- ACC-ORG-00608: Create a transition fiscal year following an approved year-end change.
- ACC-ORG-00615: Recalculate future period boundaries after an approved configuration change.
- ACC-ORG-00634: Record approval for a cut-off exception.
- ACC-ORG-05843: Verify that the system identifies unapproved asset acquisitions before period close.

## 189. UNPROVEN:PAY|resilience|reject — 71 scenarios

- PAY-ORG-0044: Reject invalid backup retention
- PAY-ORG-0977: Prevent backup overwrite without retention
- PAY-ORG-0983: Prevent test recovery from affecting live payroll
- PAY-ORG-0988: Prevent duplicate payroll execution after recovery
- PAY-ORG-2901: Calculate earnings with all required inputs; produce a complete calculation trace.

## 190. UNPROVEN:HR|tax_statutory|report — 70 scenarios

- HR-ORG-681: Source-to-target record count
- HR-ORG-682: Relationship count reconciliation
- HR-ORG-683: Field-level reconciliation
- HR-ORG-684: Historical-state reconciliation
- HR-ORG-685: Headcount reconciliation

## 191. UNPROVEN:ACC|reporting|post_lock — 70 scenarios

- ACC-ORG-06094: Verify that close task reports distinguish pending review from pending preparation.
- ACC-ORG-06743: Verify that a statement can be generated before all close tasks are completed when preview access is permitted.
- ACC-ORG-06921: Verify that acquisition-date balances are recorded separately from post-acquisition movements.
- ACC-ORG-07192: Verify reopening a saved draft budget.
- ACC-ORG-07470: Verify post-event review of an emergency revision.

## 192. UNPROVEN:PAY|bank_payment|post_lock — 69 scenarios

- PAY-ORG-3812: Recover arrears with a full payment; close the outstanding amount.
- PAY-ORG-5206: Create batch from closed payroll period — Generate a valid payment batch from a closed period; system must preserve the period reference.
- PAY-ORG-5870: Employee dispute is resolved by confirmed settlement — Close the dispute with supporting evidence.
- PAY-ORG-7491: Produce a department payroll cost report; reconcile to posted journal totals.
- PAY-ORG-7492: Produce a project payroll cost report; reconcile to posted journal totals.

## 193. UNPROVEN:ACC|ap_bill|calculate — 69 scenarios

- ACC-ORG-02387: Handle purchase orders with project allocations.
- ACC-ORG-02613: Calculate realized exchange differences on settlement.
- ACC-ORG-02621: Calculate realized foreign-exchange gains.
- ACC-ORG-02622: Calculate realized foreign-exchange losses.
- ACC-ORG-02667: Calculate early-payment discount eligibility.

## 194. UNPROVEN:HR|agent_ai|lifecycle — 68 scenarios

- HR-ORG-121: Agent creates an organizational unit
- HR-ORG-128: Agent reverses an organizational change
- HR-ORG-608: Agent distinguishes exception from policy change
- HR-ORG-612: Agent proposes multiple policy changes
- HR-ORG-858: Agent action identifies its human authorizer

## 195. UNPROVEN:PAY|payslip|approve — 67 scenarios

- PAY-ORG-14021: Generate a payslip after the payroll run is formally approved.
- PAY-ORG-14026: Generate payslips after a payroll run has been reopened and reapproved.
- PAY-ORG-14027: Generate a new payslip version after an approved payroll correction.
- PAY-ORG-14047: Generate a payslip containing an approved correction from an earlier period.
- PAY-ORG-14095: Preserve the employee identity details captured for the approved payroll run.

## 196. UNPROVEN:PAY|payroll_inputs|report — 66 scenarios

- PAY-ORG-2698: Reconcile adjustments to original earnings; identify every difference.
- PAY-ORG-3532: Recover a loan outside payroll; reconcile external repayment.
- PAY-ORG-3585: Recover an advance after external repayment; reconcile before payroll deduction.
- PAY-ORG-3691: Reconcile court deductions to order balances; identify mismatches.
- PAY-ORG-3693: Reconcile court deductions to employee pay; identify incorrect net-pay impact.

## 197. UNPROVEN:ACC|ap_bill|report — 66 scenarios

- ACC-ORG-02050: Change supplier category without rewriting historical reports.
- ACC-ORG-02071: Reconcile opening supplier balances to the control account.
- ACC-ORG-02400: Generate a detailed three-way matching exception report.
- ACC-ORG-02694: Reconcile bank fees against configured accounts.
- ACC-ORG-02700: Generate a supplier payment execution report.

## 198. UNPROVEN:PAY|audit_trail|calculate — 65 scenarios

- PAY-ORG-2105: Calculate minutes converted to hours; use the configured conversion.
- PAY-ORG-3077: Calculate a deduction with a changed calculation method; apply its effective version.
- PAY-ORG-4046: Deduction calculation versioning
- PAY-ORG-4099: Base calculation audit
- PAY-ORG-4449: Cap override audit

## 199. UNPROVEN:PAY|privacy_security|reject — 65 scenarios

- PAY-ORG-11153: Verify that a masked value cannot be recovered from downloadable page source data.
- PAY-ORG-11155: Verify that a masked value cannot be recovered from browser autocomplete data.
- PAY-ORG-11157: Verify that a masked value cannot be recovered from error messages.
- PAY-ORG-11158: Verify that a masked value cannot be recovered from application-generated filenames.
- PAY-ORG-11163: Verify that revealing a masked field is recorded where required.

## 200. UNPROVEN:PAY|time_leave|approve — 64 scenarios

- PAY-ORG-0738: Handle approver absence
- PAY-ORG-2003: Calculate salary with one approved unpaid absence; apply the configured deduction.
- PAY-ORG-2131: Calculate hours with an approved manual timesheet; include eligible time.
- PAY-ORG-2133: Calculate hours with a pending timesheet; do not treat it as approved.
- PAY-ORG-2134: Calculate hours with a partially approved timesheet; include only approved entries.

## 201. UNPROVEN:ACC|audit_trail|behaviour — 64 scenarios

- ACC-ORG-00069: Display a chronological entity configuration history.
- ACC-ORG-00070: Compare two historical versions of entity configuration.
- ACC-ORG-03333: Preserve previous sales order versions.
- ACC-ORG-06825: Verify that group account mappings can be versioned.
- ACC-ORG-06877: Verify that intercompany confirmation history remains accessible.

## 202. UNPROVEN:HR|general_other|report — 62 scenarios

- HR-ORG-446: External governing representative
- HR-ORG-1404: Reinstatement with outdated configuration
- HR-ORG-1553: Delegation to an external representative
- HR-ORG-1580: Tie-breaking authority
- HR-ORG-1583: Multiple responsible parties

## 203. UNPROVEN:ACC|ap_bill|reject — 61 scenarios

- ACC-ORG-02003: Reject a supplier with no legal name.
- ACC-ORG-02004: Reject a supplier with a duplicate supplier code.
- ACC-ORG-02005: Reject a supplier with a duplicate registration number.
- ACC-ORG-02007: Detect duplicate suppliers with identical bank details.
- ACC-ORG-02008: Detect duplicate suppliers with matching email addresses.

## 204. UNPROVEN:PAY|org_structure|lifecycle — 60 scenarios

- PAY-ORG-0003: Configure payroll legal entity
- PAY-ORG-0344: Handle remote employee location change
- PAY-ORG-0345: Handle temporary work location change
- PAY-ORG-0370: Handle employee work location change
- PAY-ORG-0373: Handle position change

## 205. UNPROVEN:PAY|currency_fx|pay — 60 scenarios

- PAY-ORG-0210: Configure pay group currency
- PAY-ORG-0227: Change group currency prospectively
- PAY-ORG-3857: Correct a deduction currency; preserve conversion history.
- PAY-ORG-4760: Arrears FX conversion
- PAY-ORG-4779: Recovery installment after currency change

## 206. UNPROVEN:PAY|employee_hr|calculate — 60 scenarios

- PAY-ORG-3091: Calculate deductions for multiple employees; keep employee calculations isolated.
- PAY-ORG-3094: Calculate deductions for multiple pay groups; apply each employee's configured rules.
- PAY-ORG-3411: Calculate a fixed voluntary deduction; apply the fixed amount.
- PAY-ORG-3413: Calculate a voluntary deduction with a maximum amount; enforce the cap.
- PAY-ORG-3414: Calculate a voluntary deduction with a minimum amount; apply configured minimum.

## 207. UNPROVEN:PAY|payslip|pay — 59 scenarios

- PAY-ORG-14002: Generate payslips for every eligible employee in a completed pay group.
- PAY-ORG-14007: Generate a payslip for an employee with positive net pay.
- PAY-ORG-14009: Generate payslips for employees in different pay groups.
- PAY-ORG-14015: Generate a payslip for an employee on an irregular pay schedule.
- PAY-ORG-14017: Generate a payslip for an employee whose pay period crosses two calendar months.

## 208. UNPROVEN:ACC|invoice_ar|approve — 58 scenarios

- ACC-ORG-02040: Override payment terms for one approved invoice.
- ACC-ORG-02106: Receive an invoice through an approved email channel.
- ACC-ORG-02119: Replace an attachment before invoice approval.
- ACC-ORG-02336: Match invoice shipping charges to approved shipping lines.
- ACC-ORG-02354: Match invoices against approved contract milestones.

## 209. UNPROVEN:PAY|time_leave|lifecycle — 57 scenarios

- PAY-ORG-0326: Handle leave cancellation
- PAY-ORG-0327: Handle leave cancellation after finalization
- PAY-ORG-1055: Assignment with home leave
- PAY-ORG-1082: Assignment overlapping leave
- PAY-ORG-6606: Create a deadline based on working days after period end; use the correct holiday calendar.

## 210. UNPROVEN:ACC|permission|behaviour — 56 scenarios

- ACC-ORG-01572: Require authorization for restricted account reclassifications.
- ACC-ORG-01911: Validate authorization on every journal mutation request.
- ACC-ORG-01912: Validate authorization on every ledger query.
- ACC-ORG-01914: Revoke a user's journal permissions.
- ACC-ORG-01929: Expire temporary journal permissions automatically.

## 211. UNPROVEN:HR|general_other|post_lock — 55 scenarios

- HR-ORG-097: Change entered after historical period is locked
- HR-ORG-1056: Closed unit is reopened
- HR-ORG-2429: Transaction lock expiration
- HR-ORG-3622: Post-execution review
- HR-ORG-3623: Post-execution review overdue

## 212. UNPROVEN:PAY|isolation|reject — 54 scenarios

- PAY-ORG-0255: Prevent cross-tenant group assignment
- PAY-ORG-0880: Prevent cross-tenant run lookup
- PAY-ORG-0881: Prevent cross-tenant run reference collision
- PAY-ORG-0882: Prevent cross-tenant export leakage
- PAY-ORG-0883: Prevent cross-tenant notification leakage

## 213. UNPROVEN:ACC|audit_trail|lifecycle — 53 scenarios

- ACC-ORG-00019: Archive an entity while retaining its accounting history.
- ACC-ORG-00045: Change an entity's activation date with an audit record.
- ACC-ORG-00064: Remove an accounting contact without deleting accounting history.
- ACC-ORG-00828: Create a new rate version for a corrected effective date.
- ACC-ORG-00829: Identify transactions referencing a particular rate version.

## 214. UNPROVEN:ACC|general_other|report — 53 scenarios

- ACC-ORG-03314: Assign a sales order to a sales representative.
- ACC-ORG-06251: Verify that a provision can be created for an eligible present obligation.
- ACC-ORG-15201: Verify that the system generates a statement of profit or loss for a selected period.
- ACC-ORG-15205: Verify that the statement includes revenue from ordinary activities.
- ACC-ORG-15206: Verify that the statement includes cost of sales.

## 215. UNPROVEN:ACC|org_structure|behaviour — 52 scenarios

- ACC-ORG-00052: Store multiple operating locations for one entity.
- ACC-ORG-00056: Preserve historical location information on existing records.
- ACC-ORG-03342: Record actual delivery location.
- ACC-ORG-03381: Handle sales orders with multiple delivery locations.
- ACC-ORG-06258: Verify that a provision records the responsible department.

## 216. UNPROVEN:ACC|journal_gl|calculate — 52 scenarios

- ACC-ORG-00110: Configure an accrual-basis accounting book.
- ACC-ORG-00316: Create an accrued expense account.
- ACC-ORG-01041: Calculate total journal debits.
- ACC-ORG-01042: Calculate total journal credits.
- ACC-ORG-01046: Recalculate journal totals after a line is added.

## 217. UNPROVEN:PAY|org_structure|calculate — 48 scenarios

- PAY-ORG-1080: Assignment converted to permanent
- PAY-ORG-1099: Assignment jurisdiction reassessment
- PAY-ORG-2148: Calculate hours with a changed cost centre; preserve historical allocation.
- PAY-ORG-2187: Calculate hours across two work locations; allocate each segment correctly.
- PAY-ORG-2188: Calculate hours with conflicting location records; flag the conflict.

## 218. UNPROVEN:HR|privacy_security|lifecycle — 47 scenarios

- HR-ORG-719: Identity merge restricted to authorized roles
- HR-ORG-829: Department transfer removes inherited access
- HR-ORG-830: Historical access after transfer
- HR-ORG-1412: Deletion after legal retention expires
- HR-ORG-2334: Dependency through data retention

## 219. UNPROVEN:PAY|resilience|calculate — 47 scenarios

- PAY-ORG-2178: Calculate hours after temporary assignment expiry; restore normal rate allocation.
- PAY-ORG-2915: Calculate earnings after process interruption; recover consistent calculation state.
- PAY-ORG-2916: Calculate earnings during concurrent updates; use a consistent input snapshot.
- PAY-ORG-2917: Calculate earnings while compensation changes; avoid mixed-version results.
- PAY-ORG-2919: Calculate earnings while rules change; retain selected rule version.

## 220. UNPROVEN:ACC|org_structure|report — 47 scenarios

- ACC-ORG-00035: Represent multiple subsidiaries under one parent entity.
- ACC-ORG-15101: Verify that the system generates a statement of financial position for a selected period.
- ACC-ORG-15105: Verify that the statement includes configured asset categories.
- ACC-ORG-15106: Verify that the statement includes configured liability categories.
- ACC-ORG-15119: Verify that the statement includes inventory.

## 221. UNPROVEN:ACC|close_period|behaviour — 47 scenarios

- ACC-ORG-00510: Validate the number of days in a fiscal year.
- ACC-ORG-00511: Detect overlapping fiscal years in the same book.
- ACC-ORG-00513: Allow a deliberate gap when the accounting configuration permits it.
- ACC-ORG-00520: Display fiscal years in chronological order.
- ACC-ORG-00525: Validate that accounting periods fall within their fiscal year.

## 222. UNPROVEN:ACC|resilience|behaviour — 45 scenarios

- ACC-ORG-00096: Retry failed entity imports without duplicating successful records.
- ACC-ORG-00965: Retry failed opening-balance imports without duplicating accepted rows.
- ACC-ORG-00999: Verify that opening-balance records remain intact after backup and restoration.
- ACC-ORG-11100: Verify profit centre data integrity after system recovery.
- ACC-ORG-11400: Verify cost pool integrity after system recovery.

## 223. UNPROVEN:HR|isolation|lifecycle — 44 scenarios

- HR-ORG-513: Removing an override restores inheritance
- HR-ORG-514: Parent policy changes after child override
- HR-ORG-982: Tenant deletion request with shared identity
- HR-ORG-984: Tenant configuration changes during active operations
- HR-ORG-1313: Boundary change with unresolved ownership

## 224. UNPROVEN:PAY|payroll_run|post_lock — 44 scenarios

- PAY-ORG-0671: Lock calculation version for review
- PAY-ORG-0672: Unlock draft calculation with authority
- PAY-ORG-6130: Generate a period with a reopened payroll run; require controlled refresh of report data.
- PAY-ORG-7066: Configure a payroll posting date different from the payment date; apply configured accounting policy.
- PAY-ORG-7156: Generate a journal from a reopened payroll run; require refreshed source validation.

## 225. UNPROVEN:PAY|close_period|approve — 44 scenarios

- PAY-ORG-6135: Reopen a closed reporting period; require authorised approval and reason.
- PAY-ORG-6140: Unlock a reporting period; require authorised approval and an audit record.
- PAY-ORG-7810: Start a period close with incomplete payroll approvals; identify outstanding approvals.
- PAY-ORG-7855: Reopen a closed period; require authorised approval.
- PAY-ORG-7863: Change a close approval requirement; apply effective-dated configuration.

## 226. UNPROVEN:ACC|org_structure|lifecycle — 44 scenarios

- ACC-ORG-00031: Configure an entity's parent legal entity.
- ACC-ORG-00036: Configure an entity as a subsidiary of another entity.
- ACC-ORG-00053: Assign an accounting location to an entity.
- ACC-ORG-00055: Change an entity's principal operating location.
- ACC-ORG-03310: Assign a sales order to a legal entity.

## 227. UNPROVEN:ACC|org_structure|reject — 44 scenarios

- ACC-ORG-00037: Prevent a subsidiary relationship from crossing prohibited organization boundaries.
- ACC-ORG-00054: Prevent an invalid location assignment.
- ACC-ORG-05312: Verify that invalid component allocation percentages are rejected.
- ACC-ORG-08217: Verify prevention of allocation percentages exceeding permitted totals.
- ACC-ORG-08233: Verify prevention of duplicate allocation rule identifiers.

## 228. UNPROVEN:ACC|ap_bill|lifecycle — 44 scenarios

- ACC-ORG-00314: Create an accounts-payable control account.
- ACC-ORG-00638: Apply the correct cut-off to accounts-payable postings.
- ACC-ORG-00914: Create an opening-balance entry for an accounts-payable control account.
- ACC-ORG-02001: Create a supplier with all mandatory fields.
- ACC-ORG-02002: Create a supplier using only mandatory fields.

## 229. UNPROVEN:PAY|recruitment_hr|behaviour — 43 scenarios

- PAY-ORG-0308: Validate employee identity linkage
- PAY-ORG-0315: Handle employee rehire
- PAY-ORG-0330: Handle probationary employee
- PAY-ORG-0376: Handle employee data incomplete at cut-off
- PAY-ORG-0447: Handle rehire within same period

## 230. UNPROVEN:ACC|currency_fx|approve — 43 scenarios

- ACC-ORG-00181: Require approval before changing a book's functional currency.
- ACC-ORG-00745: Require an approved process for changing an established functional currency.
- ACC-ORG-00822: Approve a manually entered exchange rate.
- ACC-ORG-01154: Evaluate approval thresholds using the correct journal currency.
- ACC-ORG-01626: Apply an approved rounding adjustment account where configured.

## 231. UNPROVEN:ACC|integration|lifecycle — 43 scenarios

- ACC-ORG-02966: Detect out-of-order procurement updates.
- ACC-ORG-05942: Verify that imported asset records receive valid unique identifiers.
- ACC-ORG-05949: Verify that imported asset dates are validated.
- ACC-ORG-05978: Verify that asset data exports preserve unique identifiers.
- ACC-ORG-05979: Verify that asset data exports preserve financial precision.

## 232. UNPROVEN:PAY|journal_gl|lifecycle — 42 scenarios

- PAY-ORG-7056: Change an account mapping retrospectively; require controlled correction of affected postings.
- PAY-ORG-7071: Configure a payroll journal numbering sequence; enforce unique numbers.
- PAY-ORG-7073: Configure separate journal sequences for different currencies; preserve uniqueness.
- PAY-ORG-7075: Configure journal references with a maximum length; enforce the limit.
- PAY-ORG-7077: Configure a journal description template; populate the correct payroll period.

## 233. UNPROVEN:PAY|org_structure|behaviour — 41 scenarios

- PAY-ORG-0007: Deactivate a legal entity
- PAY-ORG-0471: Filter population by work location
- PAY-ORG-1001: Home-country employment
- PAY-ORG-1002: Foreign work location
- PAY-ORG-1003: Dual work locations

## 234. UNPROVEN:PAY|currency_fx|approve — 41 scenarios

- PAY-ORG-0065: Apply approved manual exchange rate
- PAY-ORG-0068: Recalculate open payroll after approved rate change
- PAY-ORG-0749: Detect currency change after approval
- PAY-ORG-0786: Preserve finalized exchange rates
- PAY-ORG-2295: Calculate overtime with currency conversion; use the approved rate source.

## 235. UNPROVEN:HR|org_structure|approve — 40 scenarios

- HR-ORG-1830: Position demand versus position approval
- HR-ORG-1872: Department referenced by an approval workflow
- HR-ORG-2849: Distinguish vacant from unapproved positions
- HR-ORG-2850: Reserve a position for an approved requisition
- HR-ORG-2856: Support an approved multi-incumbent position

## 236. UNPROVEN:PAY|resilience|lifecycle — 40 scenarios

- PAY-ORG-0043: Configure payroll backup policy
- PAY-ORG-0390: Restore employee profile with payroll history
- PAY-ORG-0913: Restore previous configuration version
- PAY-ORG-0962: Restore archived payroll records
- PAY-ORG-0965: Recover payroll archive from backup

## 237. UNPROVEN:PAY|recruitment_hr|reject — 39 scenarios

- PAY-ORG-0204: Reject duplicate pay group name in same entity
- PAY-ORG-0207: Reject duplicate pay group code
- PAY-ORG-0219: Prevent assignment to inactive pay group
- PAY-ORG-0220: Prevent assignment to archived pay group
- PAY-ORG-0222: Deactivate empty pay group

## 238. UNPROVEN:PAY|general_other|post_lock — 38 scenarios

- PAY-ORG-4444: Cap with reopened run
- PAY-ORG-4445: Cap with locked run
- PAY-ORG-6451: Generate an employer declaration after payroll reopening; require refreshed source validation.
- PAY-ORG-7028: Configure a payroll accrual account; distinguish accrued payroll from posted payroll.
- PAY-ORG-7675: Compare accrued benefits with actual posted benefits; calculate the difference.

## 239. UNPROVEN:PAY|journal_gl|calculate — 38 scenarios

- PAY-ORG-7130: Generate a journal with rounding differences; apply the configured rounding account.
- PAY-ORG-7133: Generate a journal for multiple departments; preserve departmental allocations.
- PAY-ORG-7134: Generate a journal for multiple locations; preserve location allocations.
- PAY-ORG-7135: Generate a journal for multiple projects; preserve project allocations.
- PAY-ORG-7136: Generate a journal for multiple cost centres; preserve cost-centre allocations.

## 240. UNPROVEN:HR|org_structure|reject — 37 scenarios

- HR-ORG-064: Employee assigned to an invalid organizational unit
- HR-ORG-078: Duplicate position creation
- HR-ORG-101: Duplicate organizational unit names
- HR-ORG-2298: Empty department restructuring
- HR-ORG-2797: Create a position with all required attributes

## 241. UNPROVEN:PAY|filing|approve — 37 scenarios

- PAY-ORG-0537: Edit submitted input before approval
- PAY-ORG-0538: Edit approved input
- PAY-ORG-0543: Cancel approved input before calculation
- PAY-ORG-0580: Handle late input with approval
- PAY-ORG-0582: Approve late input

## 242. UNPROVEN:PAY|close_period|report — 37 scenarios

- PAY-ORG-6104: Generate reporting periods for a non-calendar fiscal year; verify correct boundaries.
- PAY-ORG-9801: Open a new payroll reporting year.
- PAY-ORG-9804: Configure different reporting-year boundaries for different jurisdictions.
- PAY-ORG-9806: Preserve the previous reporting year's configuration.
- PAY-ORG-9807: Apply new reporting-year settings from their effective date.

## 243. UNPROVEN:HR|reporting|reject — 36 scenarios

- HR-ORG-844: Vacant position versus missing employee
- HR-ORG-1757: Missing forecast inputs
- HR-ORG-2011: Reporting with missing historical data
- HR-ORG-2804: Reject invalid position reporting references
- HR-ORG-2805: Prevent a position from reporting to itself

## 244. UNPROVEN:HR|tax_statutory|approve — 36 scenarios

- HR-ORG-3000: Change a position grade with approval
- HR-ORG-3247: Create, approve and activate a new position
- HR-ORG-3248: Recruit into a newly approved position
- HR-ORG-3289: Test separation of requester and approver
- HR-ORG-3290: Test approval revocation before execution

## 245. UNPROVEN:ACC|permission|lifecycle — 36 scenarios

- ACC-ORG-00656: Change period access rules without changing historical permissions.
- ACC-ORG-01369: Revoke an integration's journal-creation permission.
- ACC-ORG-02782: Require authorization for dispute closure.
- ACC-ORG-02937: Preserve audit history after role changes.
- ACC-ORG-03092: Remove a customer credit hold with authorization.

## 246. UNPROVEN:ACC|fixed_asset|report — 36 scenarios

- ACC-ORG-03900: Generate a complete credit risk and impairment report.
- ACC-ORG-05066: Verify that asset ownership and physical custody are represented separately.
- ACC-ORG-05280: Verify that an estimate review report identifies material changes in future depreciation.
- ACC-ORG-05570: Verify that partial disposal reports distinguish remaining and derecognised balances.
- ACC-ORG-05576: Verify that reinstatement retains the previous retirement history.

## 247. UNPROVEN:HR|filing|behaviour — 35 scenarios

- HR-ORG-4373: Resubmission preserves prior evidence history
- HR-ORG-4513: Portal submission confirmation is accurate
- HR-ORG-5685: Probation review form submission
- HR-ORG-6724: Network Failure During Submission
- HR-ORG-7201: Appeal submission

## 248. UNPROVEN:PAY|resilience|approve — 35 scenarios

- PAY-ORG-0772: Handle finalization timeout
- PAY-ORG-0776: Handle concurrent finalization requests
- PAY-ORG-2918: Calculate earnings while time data changes; use a consistent approved snapshot.
- PAY-ORG-2925: Calculate earnings with delegated approval; verify delegation validity.
- PAY-ORG-2927: Calculate earnings with conflicting approver roles; enforce separation of duties.

## 249. UNPROVEN:ACC|permission|post_lock — 35 scenarios

- ACC-ORG-00175: Record changes to ledger posting permissions.
- ACC-ORG-00579: Require authorization to reopen a closed period.
- ACC-ORG-01916: Revoke an integration's posting permission.
- ACC-ORG-01924: Require documented authorization for emergency posting.
- ACC-ORG-01943: Record changes to posting permissions.

## 250. UNPROVEN:HR|recruitment_hr|calculate — 34 scenarios

- HR-ORG-316: Employee allocated across multiple cost centers
- HR-ORG-317: Allocation totals below 100%
- HR-ORG-318: Allocation totals above 100%
- HR-ORG-319: Allocation changes mid-period
- HR-ORG-320: Assignment has no cost allocation

## 251. UNPROVEN:ACC|integration|reject — 34 scenarios

- ACC-ORG-00093: Prevent an import from overwriting an unrelated existing entity.
- ACC-ORG-00094: Detect duplicate entities during bulk import.
- ACC-ORG-00952: Reject an opening-balance import with missing account codes.
- ACC-ORG-00953: Reject an opening-balance import with unknown account codes.
- ACC-ORG-00954: Reject an opening-balance import with duplicate account lines where duplicates are prohibited.

## 252. UNPROVEN:PAY|time_leave|pay — 33 scenarios

- PAY-ORG-0129: Configure holiday payment adjustment
- PAY-ORG-0132: Assign holiday calendar to entity
- PAY-ORG-0133: Assign different holiday calendars to entities
- PAY-ORG-0134: Update holiday calendar
- PAY-ORG-0135: Handle holiday calendar version

## 253. UNPROVEN:ACC|employee_hr|behaviour — 33 scenarios

- ACC-ORG-11911: Verify direct employee labour cost inclusion.
- ACC-ORG-11912: Verify employee benefit cost inclusion.
- ACC-ORG-11913: Verify contractor cost inclusion.
- ACC-ORG-11914: Verify subcontractor cost inclusion.
- ACC-ORG-11928: Verify service costing with different contractor rates.

## 254. UNPROVEN:HR|permission|approve — 32 scenarios

- HR-ORG-1780: Agent does not treat approval as implementation permission
- HR-ORG-2977: Restore funding after renewed authorization
- HR-ORG-3181: Agent distinguishes vacancy from recruitment permission
- HR-ORG-4554: Privileged software access requires separate approval
- HR-ORG-4657: IT access matches approved role

## 255. UNPROVEN:HR|employee_hr|calculate — 32 scenarios

- HR-ORG-2225: Single-person dependency
- HR-ORG-2593: Validation bypass through background worker
- HR-ORG-4519: Portal handles low-bandwidth connection
- HR-ORG-4597: Orientation assessment requires passing criteria
- HR-ORG-4598: Assessment retake follows policy

## 256. UNPROVEN:PAY|tax_statutory|post_lock — 32 scenarios

- PAY-ORG-4352: Post-tax deduction ordering
- PAY-ORG-4353: Mixed pre-tax and post-tax deductions
- PAY-ORG-4355: Two post-tax deductions
- PAY-ORG-4358: Post-tax deduction affects no statutory base
- PAY-ORG-4508: Net pay with post-tax deductions

## 257. UNPROVEN:ACC|currency_fx|pay — 32 scenarios

- ACC-ORG-01333: Create a journal from a foreign-currency settlement.
- ACC-ORG-02099: Filter suppliers by payment currency.
- ACC-ORG-02313: Validate purchase order currency against invoice currency.
- ACC-ORG-02314: Flag purchase order currency mismatch.
- ACC-ORG-02611: Pay invoices in their original currency.

## 258. UNPROVEN:PAY|isolation|pay — 31 scenarios

- PAY-ORG-0113: Configure monthly period boundary
- PAY-ORG-0114: Configure midmonth boundary
- PAY-ORG-0137: Handle holiday at year boundary
- PAY-ORG-0139: Generate calendar across year boundary
- PAY-ORG-0140: Generate calendar across leap-year boundary

## 259. UNPROVEN:PAY|reporting|behaviour — 31 scenarios

- PAY-ORG-11525: Verify that confidential payroll values are not written to analytics event properties.
- PAY-ORG-11617: Verify that organization separation applies to payroll analytics.
- PAY-ORG-11630: Verify that consolidated payroll dashboards preserve entity-level access restrictions.
- PAY-ORG-11712: Verify that an AI payroll agent's data access is checked against current entity scope.
- PAY-ORG-11713: Verify that an AI payroll agent's data access is checked against current employee scope.

## 260. UNPROVEN:PAY|isolation|behaviour — 30 scenarios

- PAY-ORG-0945: Handle configuration version on exact boundary
- PAY-ORG-0979: Verify backup tenant isolation
- PAY-ORG-1012: Location effective-date boundary
- PAY-ORG-1129: Treaty version boundary
- PAY-ORG-1186: Age-based eligibility boundary

## 261. UNPROVEN:PAY|payroll_inputs|post_lock — 30 scenarios

- PAY-ORG-2639: Cancel an already posted adjustment; require a traceable reversal.
- PAY-ORG-3482: Calculate loan repayment exactly equal to balance; close the balance correctly.
- PAY-ORG-3576: Recover an advance in one installment; close the balance correctly.
- PAY-ORG-6161: Generate a period with a late-posted payroll adjustment; apply the configured reporting treatment.
- PAY-ORG-7673: Compare accrued commission with actual posted commission; calculate the difference.

## 262. UNPROVEN:OPS|time_leave|behaviour — 30 scenarios

- OPS-028: Employee returns from extended absence
- OPS-037: Attendance event submitted offline
- OPS-040: Attendance arrives out of order
- OPS-041: Attendance from different devices
- OPS-044: Attendance correction after a completed payroll period

## 263. UNPROVEN:HR|resilience|reject — 29 scenarios

- HR-ORG-248: Event delivery duplicated
- HR-ORG-251: Cache invalidation failure
- HR-ORG-553: Prevent invalid state during concurrent operations
- HR-ORG-600: Duplicate policy events
- HR-ORG-642: Duplicate identity created concurrently

## 264. UNPROVEN:HR|audit_trail|approve — 29 scenarios

- HR-ORG-264: Change approval audit reconstruction
- HR-ORG-562: Policy approval before publication
- HR-ORG-571: Policy changes with pending approvals
- HR-ORG-863: Approval evidence references the exact version
- HR-ORG-1169: Preserve approved structure versions

## 265. UNPROVEN:PAY|integration|approve — 29 scenarios

- PAY-ORG-0791: Export finalized run
- PAY-ORG-0793: Restrict finalized run export
- PAY-ORG-0794: Audit finalized run export
- PAY-ORG-7986: Verify every payroll expense has an approved source and valid account mapping.
- PAY-ORG-10458: Verify that separation controls apply to API-driven approval actions.

## 266. UNPROVEN:PAY|privacy_security|approve — 29 scenarios

- PAY-ORG-10373: Verify that a non-material change follows the configured approval retention policy.
- PAY-ORG-11121: Verify that national identifiers are masked in payroll approval screens.
- PAY-ORG-11131: Verify that employee addresses are masked in payroll approval screens where unnecessary.
- PAY-ORG-11132: Verify that employee phone numbers are masked in payroll approval screens where unnecessary.
- PAY-ORG-11354: Verify that supporting evidence is accessible only to authorized reviewers.

## 267. UNPROVEN:ACC|ap_bill|post_lock — 29 scenarios

- ACC-ORG-02073: Restrict changes to a posted opening balance.
- ACC-ORG-02861: Reconcile supplier statement closing balances.
- ACC-ORG-02880: Reopen a completed supplier statement reconciliation.
- ACC-ORG-02887: Identify transactions posted directly to the control account.
- ACC-ORG-02892: Reconcile closing supplier balances to the general ledger.

## 268. UNPROVEN:ACC|time_leave|behaviour — 29 scenarios

- ACC-ORG-02998: Ensure failed transactions do not leave partial payable postings.
- ACC-ORG-03998: Ensure failed transactions do not leave partial receivable postings.
- ACC-ORG-04996: Ensure failed bank transactions do not leave partial ledger postings.
- ACC-ORG-11925: Verify service costing with overtime hours.
- ACC-ORG-11926: Verify service costing with employee absence.

## 269. UNPROVEN:ACC|fixed_asset|approve — 29 scenarios

- ACC-ORG-05009: Verify that a change in the capitalisation threshold does not silently alter previously approved asset records.
- ACC-ORG-05039: Verify that internal construction overheads follow the approved capitalisation policy.
- ACC-ORG-05048: Verify that capitalisation requires the configured approval when the approval policy applies.
- ACC-ORG-05050: Verify that every capitalisation decision retains its source, approver, date and accounting entries.
- ACC-ORG-05154: Verify that an approved alternative depreciation method can be configured.

## 270. UNPROVEN:OPS|general_other|behaviour — 29 scenarios

- OPS-001: Standard fixed schedule
- OPS-002: Different working days
- OPS-003: Different daily working hours
- OPS-004: Unequal weekly schedules
- OPS-005: Compressed workweek

## 271. UNPROVEN:HR|reporting|approve — 28 scenarios

- HR-ORG-770: Manager is also the subject of an approval
- HR-ORG-772: Delegation revoked during an open approval
- HR-ORG-775: Organization owner is not automatically HR approver
- HR-ORG-928: Planned position has no budget approval
- HR-ORG-3049: Forecast position occupancy after approved appointments

## 272. UNPROVEN:HR|agent_ai|report — 28 scenarios

- HR-ORG-2774: Agent produces execution summary
- HR-ORG-5941: Agent-generated onboarding summary accuracy
- HR-ORG-5942: Agent-generated probation summary accuracy
- HR-ORG-5943: Agent-generated summary freshness
- HR-ORG-6595: Agent Summarizes Employment History

## 273. UNPROVEN:HR|permission|report — 28 scenarios

- HR-ORG-3733: Architecture report permission filtering
- HR-ORG-4707: Reinstatement requires authorization
- HR-ORG-5659: Probation objective report permissions
- HR-ORG-5762: Probation outcome report permissions
- HR-ORG-6166: Acting Role With Direct Reports

## 274. UNPROVEN:HR|invoice_ar|reject — 28 scenarios

- HR-ORG-4397: Required personal fields are enforced
- HR-ORG-4399: Field validation rejects malformed email
- HR-ORG-4400: Email normalization avoids false duplicates
- HR-ORG-4409: Required date fields reject impossible dates
- HR-ORG-4411: Birth date cannot be confused with start date

## 275. UNPROVEN:PAY|org_structure|reject — 28 scenarios

- PAY-ORG-1035: Work location evidence missing
- PAY-ORG-1078: Assignment with missing return date
- PAY-ORG-1095: Assignment with missing host payroll
- PAY-ORG-2143: Calculate hours with missing job allocation; apply configured exception handling.
- PAY-ORG-2144: Calculate hours with an inactive job code; flag invalid allocation.

## 276. UNPROVEN:ACC|audit_trail|post_lock — 27 scenarios

- ACC-ORG-06029: Verify that changes to close-calendar configuration retain version history.
- ACC-ORG-06075: Verify that checklist templates can be versioned.
- ACC-ORG-14140: Verify that cancelled tasks remain visible in the close history.
- ACC-ORG-14173: Verify that a checklist template can be versioned.
- ACC-ORG-14175: Verify that a new template version can be applied to a future close.

## 277. UNPROVEN:HR|audit_trail|reject — 26 scenarios

- HR-ORG-489: Source record cannot be verified
- HR-ORG-561: Draft policy cannot affect production
- HR-ORG-563: Policy proposer cannot self-approve
- HR-ORG-725: Audit history cannot be altered through normal administration
- HR-ORG-1182: Reconstruct rejected proposal

## 278. UNPROVEN:PAY|filing|calculate — 26 scenarios

- PAY-ORG-0544: Cancel input after calculation
- PAY-ORG-0588: Handle late input after run calculation
- PAY-ORG-6605: Create a deadline based on a number of days after period end; verify calculation.
- PAY-ORG-6610: Create a deadline for February in a leap year; verify date calculation.
- PAY-ORG-6611: Create a deadline for February in a non-leap year; verify date calculation.

## 279. UNPROVEN:ACC|close_period|report — 26 scenarios

- ACC-ORG-00548: Configure a period's reporting label.
- ACC-ORG-00549: Display the correct period label in accounting reports.
- ACC-ORG-00659: Allow permitted reporting on a read-only period.
- ACC-ORG-00666: Consolidate reporting across entities with different fiscal calendars.
- ACC-ORG-00667: Map different entity periods to a shared reporting period.

## 280. UNPROVEN:ACC|agent_ai|behaviour — 26 scenarios

- ACC-ORG-08616: Verify automatic use of the active standard cost.
- ACC-244: Agent selects incorrect accounts
- ACC-255: Agent explains a balance
- ACC-257: Agent detects an imbalance
- ACC-258: Agent handles conflicting instructions

## 281. UNPROVEN:HR|org_structure|calculate — 25 scenarios

- HR-ORG-062: Department split with employee allocation
- HR-ORG-1877: Unit referenced by payroll allocation
- HR-ORG-2066: Responsibility workload allocation
- HR-ORG-2313: Dependency through cost allocation
- HR-ORG-2314: Dependency through location allocation

## 282. UNPROVEN:HR|reporting|calculate — 25 scenarios

- HR-ORG-701: Historical correction affects derived reports
- HR-ORG-837: Search by former department name
- HR-ORG-838: Search by translated name
- HR-ORG-839: Search by abbreviation
- HR-ORG-840: Search after restructure

## 283. UNPROVEN:HR|privacy_security|reject — 25 scenarios

- HR-ORG-1632: Delegated authority cannot access unrelated records
- HR-ORG-1633: Administrator cannot silently impersonate an authority holder
- HR-ORG-1635: Authority cannot be changed through mass assignment
- HR-ORG-4114: Candidate profile duplicate warning
- HR-ORG-4120: Candidate contact method becomes invalid

## 284. UNPROVEN:PAY|integration|calculate — 25 scenarios

- PAY-ORG-2912: Calculate earnings with repeated API requests; preserve idempotency.
- PAY-ORG-2971: Export calculation details; preserve component and source references.
- PAY-ORG-2972: Export calculation with decimal values; preserve configured precision.
- PAY-ORG-2974: Export calculation with multiple entities; preserve entity separation.
- PAY-ORG-2976: Export calculation with historical versions; preserve version references.

## 285. UNPROVEN:HR|bank_payment|reject — 24 scenarios

- HR-ORG-985: Detect duplicate organizational identities
- HR-ORG-986: Detect duplicate person identities
- HR-ORG-987: Detect duplicate active assignments
- HR-ORG-989: Detect invalid manager references
- HR-ORG-2686: Integration reconciliation with duplicates

## 286. UNPROVEN:HR|currency_fx|behaviour — 22 scenarios

- HR-ORG-145: Large-scale organizational concurrency
- HR-ORG-711: Concurrent identity correction and import
- HR-ORG-712: Concurrent relationship correction
- HR-ORG-718: High-volume reference integrity audit
- HR-ORG-1003: Randomized concurrency testing

## 287. UNPROVEN:PAY|bank_payment|lifecycle — 22 scenarios

- PAY-ORG-0354: Handle employee bank account change
- PAY-ORG-1292: Rehire with changed bank country
- PAY-ORG-1604: Vehicle assigned mid-period
- PAY-ORG-1622: Insurance coverage change
- PAY-ORG-1658: Temporary assignment benefit

## 288. UNPROVEN:PAY|permission|pay — 22 scenarios

- PAY-ORG-4722: Overpayment with no recovery authorization
- PAY-ORG-5254: Batch creation by external integration — Use an authorised integration; system must validate its permissions and source.
- PAY-ORG-5288: Batch contains revoked provider authorisation — Deny the provider operation.
- PAY-ORG-5403: Access file by authorised payroll user — Permit access according to role.
- PAY-ORG-5406: Access file by unrelated legal entity — Enforce entity-level permissions.

## 289. UNPROVEN:PAY|reporting|calculate — 22 scenarios

- PAY-ORG-6109: Generate reporting periods across a leap year; verify date calculations.
- PAY-ORG-6582: Validate a declaration after a reporting rule changes; detect stale calculations.
- PAY-ORG-6691: Calculate filing compliance rate; use the configured reporting population.
- PAY-ORG-7495: Produce an entity payroll cost report; exclude unrelated entities.
- PAY-ORG-7496: Produce a jurisdiction payroll cost report; preserve jurisdiction boundaries.

## 290. UNPROVEN:PAY|reporting|approve — 22 scenarios

- PAY-ORG-8909: Display the number of pending payroll accounting approvals.
- PAY-ORG-8913: Identify an approval that has remained pending beyond its expected deadline.
- PAY-ORG-8918: Notify the responsible finance user when an accounting approval is overdue.
- PAY-ORG-9499: Generate a report of obligations completed using an approved deadline extension.
- PAY-ORG-10481: Verify that segregation violations are displayed in an administrative report.

## 291. UNPROVEN:ACC|resilience|lifecycle — 22 scenarios

- ACC-ORG-00020: Restore an archived entity without duplicating its records.
- ACC-ORG-00072: Handle simultaneous creation attempts using the same entity code.
- ACC-ORG-00074: Recover an interrupted entity creation without partial records.
- ACC-ORG-03897: Record recovery against the original write-off.
- ACC-ORG-05397: Verify that reversing a transfer restores the previous assignment.

## 292. UNPROVEN:ACC|recruitment_hr|reject — 21 scenarios

- ACC-ORG-05302: Verify that a component cannot be transferred to an incompatible parent asset.
- ACC-ORG-05369: Verify that a rejected transfer leaves the asset's active assignment unchanged.
- ACC-ORG-05386: Verify that an intercompany transfer creates the required accounting entries in both entities.
- ACC-ORG-05391: Verify that the transfer prevents duplicate active ownership records.
- ACC-ORG-05392: Verify that an asset cannot be transferred to an inactive entity.

## 293. UNPROVEN:PAY|isolation|lifecycle — 20 scenarios

- PAY-ORG-1108: Tax residence changed at year boundary
- PAY-ORG-6612: Create a deadline across a year boundary; preserve the correct tax year.
- PAY-ORG-16391: Verify that benefit tenant isolation can be configured and stored.
- PAY-ORG-16496: Verify that deduction tenant isolation can be configured and stored.
- PAY-ORG-16796: Verify that dispute tenant isolation can be configured and stored.

## 294. UNPROVEN:ACC|org_structure|approve — 20 scenarios

- ACC-ORG-05315: Verify that component allocations can be reviewed and approved.
- ACC-ORG-06123: Verify that an accrual can be calculated from an approved percentage allocation.
- ACC-ORG-08216: Verify allocation of a direct cost using manually approved proportions.
- ACC-ORG-08279: Verify approval of a newly configured allocation driver.
- ACC-ORG-08379: Verify approval of cross-entity allocation entries.

## 295. UNPROVEN:ACC|agent_ai|post_lock — 20 scenarios

- CLOSE-361: Agent prepares close plan
- CLOSE-362: Agent uses wrong entity
- CLOSE-364: Agent checks close readiness
- CLOSE-366: Agent proposes accrual
- CLOSE-371: Agent automatically matches uncertain transactions

## 296. UNPROVEN:HR|employee_hr|report — 19 scenarios

- HR-ORG-295: Person is an external representative
- HR-ORG-385: One person represented by multiple external identities
- HR-ORG-6252: Status Change With Reinstatement
- HR-ORG-6269: Reinstatement With Previous Employee Identifier
- HR-ORG-6270: Reinstatement With New Employee Identifier

## 297. UNPROVEN:HR|notification|lifecycle — 19 scenarios

- HR-ORG-2186: Dead-letter event handling
- HR-ORG-2477: Letterhead propagation
- HR-ORG-4019: Application with email address
- HR-ORG-4034: Same candidate, different email
- HR-ORG-4035: Shared family email

## 298. UNPROVEN:PAY|permission|calculate — 19 scenarios

- PAY-ORG-1081: Permanent role converted to assignment
- PAY-ORG-2130: Calculate hours with a manually entered timesheet; require configured authorization.
- PAY-ORG-2263: Calculate overtime from manual entry; require configured authorization.
- PAY-ORG-2529: Calculate a bonus after a role change; apply the correct award basis.
- PAY-ORG-2765: Prorate commission for a mid-period role change; use role-specific attribution.

## 299. UNPROVEN:ACC|recruitment_hr|calculate — 19 scenarios

- ACC-ORG-05690: Verify that early lease termination calculates the correct gain or loss.
- ACC-ORG-08567: Verify calculation of cost for a product using transferred semi-finished goods.
- ACC-ORG-08760: Verify calculation of cost transferred out of a process.
- ACC-ORG-08772: Verify calculation of transferred-out production cost.
- ACC-ORG-12419: Verify calculation of project cost performance index.

## 300. UNPROVEN:HR|employee_hr|approve — 18 scenarios

- HR-ORG-1567: Two-person approval requirement
- HR-ORG-4530: Welcome package reflects approved employment details
- HR-ORG-4536: Employee portal content updates after approved change
- HR-ORG-4606: Training exemption requires approval
- HR-ORG-6691: Search by Approval Status

## 301. UNPROVEN:HR|resilience|approve — 18 scenarios

- HR-ORG-1649: Concurrent approval under exclusive authority
- HR-ORG-2885: Handle simultaneous requisition approvals
- HR-ORG-2960: Handle concurrent establishment transfers
- HR-ORG-3916: Approval completed simultaneously
- HR-ORG-3934: Approval configuration rollback

## 302. UNPROVEN:PAY|recruitment_hr|calculate — 18 scenarios

- PAY-ORG-0234: Detect incomplete split allocation
- PAY-ORG-0235: Handle split assignment rounding
- PAY-ORG-2794: Prorate with rehire after a gap; treat employment segments correctly.
- PAY-ORG-2795: Prorate with continuous service across transfer; follow configured continuity treatment.
- PAY-ORG-3047: Calculate a deduction after a mid-period transfer; apply the correct assignment.

## 303. UNPROVEN:PAY|currency_fx|post_lock — 18 scenarios

- PAY-ORG-1969: Foreign currency rate locked
- PAY-ORG-1970: Foreign currency rate unlocked
- PAY-ORG-7743: Reconcile a posted journal with its accounting platform currency.
- PAY-ORG-7779: Detect payroll expense posted using the wrong exchange rate.
- PAY-ORG-8068: Reconcile payroll expense where a currency conversion adjustment is posted separately.

## 304. UNPROVEN:ACC|audit_trail|calculate — 18 scenarios

- ACC-ORG-03889: Preserve provision calculation history.
- ACC-ORG-08297: Verify recording of the allocation rule version used.
- ACC-ORG-08299: Verify audit logging of allocation execution.
- ACC-ORG-08380: Verify audit history of cross-entity service allocations.
- ACC-ORG-08499: Verify audit history of activity-based costing calculations.

## 305. UNPROVEN:ACC|recruitment_hr|behaviour — 18 scenarios

- ACC-ORG-06552: Verify that revenue recognition can be linked to a performance obligation.
- ACC-ORG-06557: Verify that revenue is not recognised twice for the same performance obligation.
- ACC-ORG-06558: Verify that partial performance can produce the correct partial revenue recognition.
- ACC-ORG-11059: Verify profit centre deactivation with historical performance data.
- ACC-ORG-12664: Verify recognition of project revenue with multiple performance obligations.

## 306. UNPROVEN:HR|bank_payment|pay — 17 scenarios

- HR-ORG-5265: Contract signature separate from document receipt
- HR-ORG-5406: Equipment receipt acknowledgement
- HR-ORG-5407: Equipment receipt disputed
- HR-ORG-7149: Evidence receipt timestamp
- HR-ORG-9219: Acknowledge grievance receipt

## 307. UNPROVEN:PAY|ap_bill|pay — 17 scenarios

- PAY-ORG-5318: Generate file with excessive decimal places — Apply configured precision without silently changing the payable amount.
- PAY-ORG-5782: Employee payment fails — Preserve the payable obligation for resolution.
- PAY-ORG-7534: Track a partially settled liability; preserve remaining balance.
- PAY-ORG-7536: Track an over-settled liability; identify the excess amount.
- PAY-ORG-7539: Track a liability with a failed settlement; preserve outstanding balance.

## 308. UNPROVEN:PAY|journal_gl|report — 17 scenarios

- PAY-ORG-7211: Verify each reportable earning has one valid accounting destination.
- PAY-ORG-7212: Verify each reportable deduction has one valid liability destination.
- PAY-ORG-8460: Report historical journals affected by a mapping change.
- PAY-ORG-8680: Generate an audit report for a selected ledger account.
- PAY-ORG-8681: Generate an audit report for a selected journal.

## 309. UNPROVEN:HR|filing|lifecycle — 16 scenarios

- HR-ORG-3851: Requisition deletion before submission
- HR-ORG-3852: Requisition cancellation after submission
- HR-ORG-4047: Resume replaced before submission
- HR-ORG-4048: Resume replaced after submission
- HR-ORG-4082: Application submission timeout

## 310. UNPROVEN:HR|integration|approve — 16 scenarios

- HR-ORG-3942: Approval access through direct API
- HR-ORG-3953: Approval history export
- HR-ORG-6511: Import Approval
- HR-ORG-6512: Import File Modified After Approval
- HR-ORG-6534: API Approval Bypass Attempt

## 311. UNPROVEN:PAY|org_structure|approve — 16 scenarios

- PAY-ORG-0722: Apply threshold by legal entity
- PAY-ORG-0725: Apply threshold to headcount variance
- PAY-ORG-2149: Calculate hours with project-based allocation; use approved project assignments.
- PAY-ORG-7460: Allocate an expense using another approved driver; verify the driver is valid.
- PAY-ORG-7461: Change allocation weights before payroll approval; recalculate the draft allocation.

## 312. UNPROVEN:PAY|audit_trail|post_lock — 16 scenarios

- PAY-ORG-0994: Close control exception with evidence
- PAY-ORG-0996: Reopen incorrectly closed exception
- PAY-ORG-8619: Record every payroll period reopening.
- PAY-ORG-8620: Record every subsequent re-close.
- PAY-ORG-10713: Verify that payroll reopening requests are recorded in the audit log.

## 313. UNPROVEN:ACC|audit_trail|reject — 16 scenarios

- ACC-ORG-00846: Reject conversion when no permitted rate type is configured.
- ACC-ORG-00889: Prevent quotation-convention reversal from producing an incorrect conversion.
- ACC-ORG-08610: Verify prevention of overlapping standard cost versions where prohibited.
- ACC-ORG-14129: Verify that a rejected task retains its previous review history.
- ACC-ORG-15627: Verify that policy rejection preserves the rejected version.

## 314. UNPROVEN:ACC|ap_bill|approve — 16 scenarios

- ACC-ORG-02379: Recalculate matching when an approved amendment applies.
- ACC-ORG-02645: Require independent approval for supplier bank changes.
- ACC-ORG-02839: Recalculate aging after an approved due-date correction.
- ACC-ORG-02872: Assign reconciliation differences to a reviewer.
- ACC-ORG-02962: Import approved purchase orders from procurement.

## 315. UNPROVEN:ACC|permission|report — 16 scenarios

- ACC-ORG-04294: Handle expired bank feed authorization.
- ACC-ORG-04295: Handle revoked bank feed authorization.
- ACC-ORG-04339: Unmatch a reconciled transaction with authorization.
- ACC-ORG-06956: Verify that financial reports respect the user's data access permissions.
- ACC-ORG-06970: Verify that report exports can exclude confidential details when the user's permissions require it.

## 316. UNPROVEN:HR|isolation|report — 15 scenarios

- HR-ORG-1318: Cross-boundary reporting aggregation
- HR-ORG-1380: External synchronization reconciliation
- HR-ORG-3782: Tenant isolation in reporting
- HR-ORG-6065: Manager From Another Organization
- HR-ORG-6771: Restricted Data in Agent Summaries

## 317. UNPROVEN:HR|general_other|pay — 15 scenarios

- HR-ORG-1569: Joint authority requires all named parties
- HR-ORG-1570: Joint authority after one party becomes inactive
- HR-ORG-1571: Majority decision with changing membership
- HR-ORG-1573: Abstentions follow explicit voting rules
- HR-ORG-1574: Conflicted member excluded from a decision

## 318. UNPROVEN:ACC|isolation|behaviour — 15 scenarios

- ACC-ORG-00547: Preserve period numbering across a fiscal-year boundary.
- ACC-ORG-00557: Resolve a transaction date at a fiscal-year boundary.
- ACC-ORG-01491: Handle a recurring schedule crossing a fiscal-year boundary.
- ACC-ORG-07092: Verify isolation of budgets belonging to separate legal entities.
- ACC-ORG-11980: Verify service margin comparison across organizational entities.

## 319. UNPROVEN:ACC|time_leave|approve — 15 scenarios

- ACC-ORG-01119: Allow an authorized delegate to approve during an approver's absence.
- ACC-ORG-03364: Invoice services based on approved timesheets.
- ACC-ORG-11520: Verify approval delegation during an approver's absence.
- ACC-ORG-12302: Verify recording of project labour costs from approved timesheets.
- ACC-ORG-12314: Verify project labour costs reflect approved overtime.

## 320. UNPROVEN:OPS|tax_statutory|behaviour — 15 scenarios

- OPS-016: Two-shift operation
- OPS-017: Three-shift operation
- OPS-018: Rotating weekly shifts
- OPS-022: Employee works a night shift crossing midnight
- OPS-024: Shift begins before a public holiday and ends during it

## 321. UNPROVEN:HR|tax_statutory|calculate — 14 scenarios

- HR-ORG-871: Verify derived counts against source records
- HR-ORG-2222: Structural change risk classification
- HR-ORG-3390: Classification recalculation
- HR-ORG-3504: Weighted evaluation calculation
- HR-ORG-3526: Evaluation recalculation

## 322. UNPROVEN:HR|audit_trail|calculate — 14 scenarios

- HR-ORG-1900: Impact assessment version changes
- HR-ORG-2244: Risk evidence provenance
- HR-ORG-2245: Risk model versioning
- HR-ORG-4235: Assessment rubric version
- HR-ORG-4237: Interview timezone conversion

## 323. UNPROVEN:PAY|employee_hr|pay — 14 scenarios

- PAY-ORG-0155: Move employee between pay calendars
- PAY-ORG-0156: Move employee mid-period between calendars
- PAY-ORG-0429: Assign period to correct pay group
- PAY-ORG-0469: Filter population by pay group
- PAY-ORG-13181: Verify an imported pay group is mapped correctly.

## 324. UNPROVEN:PAY|ap_bill|reject — 14 scenarios

- PAY-ORG-5216: Create empty payment batch — Attempt creation without payable items; system must prevent an invalid empty submission.
- PAY-ORG-7528: Correct a liability after a duplicated source transaction; remove duplicate liability.
- PAY-ORG-7529: Correct a liability after an omitted source transaction; include the missing liability.
- PAY-ORG-7535: Track a fully settled liability; verify zero outstanding balance.
- PAY-ORG-7538: Track a liability awaiting confirmation; prevent premature settlement status.

## 325. UNPROVEN:PAY|permission|report — 14 scenarios

- PAY-ORG-5979: Reconciliation is performed by integration — Validate the integration identity and permissions.
- PAY-ORG-6070: Configure an authority account shared by authorised entities; enforce entity-level submission permissions.
- PAY-ORG-8188: Notify the correct finance role when an exception is escalated.
- PAY-ORG-10050: Verify that permission restrictions apply to scheduled payroll reports.
- PAY-ORG-10094: Verify that failed bulk role assignment reports every affected account.

## 326. UNPROVEN:PAY|ap_bill|behaviour — 14 scenarios

- PAY-ORG-7506: Recognise employee insurance deductions as a liability where applicable.
- PAY-ORG-7508: Recognise voluntary benefit deductions as a liability where applicable.
- PAY-ORG-7509: Recognise union deductions as a liability where applicable.
- PAY-ORG-7510: Recognise other authorised third-party deductions as separate liabilities.
- PAY-ORG-7531: Track a liability before its due date; preserve outstanding status.

## 327. UNPROVEN:ACC|recruitment_hr|approve — 14 scenarios

- ACC-ORG-05368: Verify that a transfer requires approval when the organisation's policy requires it.
- ACC-ORG-05370: Verify that an approved transfer updates the asset's current assignment.
- ACC-ORG-05382: Verify that an asset can be transferred between legal entities through the approved intercompany process.
- ACC-ORG-05385: Verify that an intercompany transfer uses the approved transfer valuation.
- ACC-ORG-05395: Verify that an asset transfer can be cancelled before approval.

## 328. UNPROVEN:ACC|org_structure|post_lock — 14 scenarios

- ACC-ORG-06001: Verify that a financial close calendar can be configured for a legal entity.
- ACC-ORG-06002: Verify that different legal entities can use different financial close calendars.
- ACC-ORG-06056: Verify that a checklist item can be assigned to a department.
- ACC-ORG-14112: Verify that a close task can be assigned to a team.
- ACC-ORG-14202: Verify that readiness assessment is restricted to the selected legal entity.

## 329. UNPROVEN:HR|privacy_security|approve — 13 scenarios

- HR-ORG-722: Identity merge approval separation
- HR-ORG-7818: Closure Exception Approval
- HR-ORG-9726: Approve organisational improvement action
- HR-ORG-9747: Apply approved remedy after overturned finding
- HR-ORG-10610: Secondary use approval

## 330. UNPROVEN:HR|resilience|calculate — 13 scenarios

- HR-ORG-733: Rebuild derived indexes after data repair
- HR-ORG-2243: Rollback dependency assessment
- HR-ORG-2890: Recover interrupted vacancy recalculation
- HR-ORG-4171: Concurrent roles experience calculation
- HR-ORG-4218: Assessment invitation retry

## 331. UNPROVEN:HR|notification|reject — 13 scenarios

- HR-ORG-4020: Application with malformed email
- HR-ORG-4032: Application with duplicate email
- HR-ORG-4496: Repeated email event does not duplicate welcome message
- HR-ORG-9762: Prevent unapproved template edits
- HR-ORG-9767: Invalidate approval after material edit

## 332. UNPROVEN:PAY|close_period|pay — 13 scenarios

- PAY-ORG-0119: Handle month-end pay date
- PAY-ORG-18009: Configure different payroll year-end dates for separate pay groups.
- PAY-ORG-18037: Configure a shared year-end date across multiple pay groups.
- PAY-ORG-18038: Validate that every active pay group belongs to a valid payroll calendar.
- PAY-ORG-18043: Apply the correct calendar to an employee transferred between pay groups.

## 333. UNPROVEN:PAY|recruitment_hr|approve — 13 scenarios

- PAY-ORG-0213: Configure group-level approval chain
- PAY-ORG-0231: Support approved split group assignment
- PAY-ORG-6446: Generate an employer declaration with a corrected employee record; use the approved correction.
- PAY-ORG-6922: Record who reviewed a declaration; preserve reviewer identity and timestamp.
- PAY-ORG-6923: Record who approved a declaration; preserve approver identity and timestamp.

## 334. UNPROVEN:OPS|employee_hr|behaviour — 13 scenarios

- OPS-008: Employee has no fixed schedule
- OPS-014: Schedule differs by employee group
- OPS-049: Employee skips a scheduled break
- OPS-050: Employee takes a longer break
- OPS-051: Employee takes a shorter break

## 335. UNPROVEN:HR|reporting|lifecycle — 12 scenarios

- HR-ORG-2463: Dashboard propagation
- HR-ORG-2464: Historical dashboard preservation
- HR-ORG-3050: Forecast occupancy with overlapping assignments
- HR-ORG-3066: Forecast concurrent temporary and substantive assignments
- HR-ORG-3073: Refresh forecast after a structural change

## 336. UNPROVEN:HR|tax_statutory|post_lock — 12 scenarios

- HR-ORG-3235: Close an exception only after verification
- HR-ORG-3250: Close an occupied position safely
- HR-ORG-3251: Close a vacant position safely
- HR-ORG-3518: Evaluation reopening
- HR-ORG-5167: Employee record locked during verification

## 337. UNPROVEN:PAY|ap_bill|report — 12 scenarios

- PAY-ORG-7551: Reconcile liability balances to the payroll source; identify unexplained differences.
- PAY-ORG-7553: Reconcile liability balances to bank settlements; identify outstanding amounts.
- PAY-ORG-7555: Reconcile liability balances to third-party statements; identify mismatches.
- PAY-ORG-7559: Reconcile liability balances after an amendment; preserve the latest accepted values.
- PAY-ORG-7560: Reconcile liability balances after a refund; preserve the correct remaining obligation.

## 338. UNPROVEN:ACC|time_leave|lifecycle — 12 scenarios

- ACC-ORG-00872: Configure whether public holidays use the most recent valid rate.
- ACC-ORG-00879: Validate rate selection across a public holiday.
- ACC-ORG-00880: Validate rate selection across a year-end holiday period.
- ACC-ORG-05295: Verify that the replacement does not leave both old and new components active incorrectly.
- ACC-ORG-05961: Verify that a failed asset import does not leave unintended partial records.

## 339. UNPROVEN:ACC|audit_trail|approve — 12 scenarios

- ACC-ORG-00980: Record complete approval history for an opening-balance batch.
- ACC-ORG-06849: Verify that an approved consolidation retains its version and source data.
- ACC-ORG-11533: Verify approval history for multiple approvers.
- ACC-ORG-11534: Verify approval history remains immutable.
- ACC-ORG-11549: Verify approval workflow audit trail.

## 340. UNPROVEN:ACC|fixed_asset|post_lock — 12 scenarios

- ACC-ORG-05255: Verify that a useful-life revision does not silently rewrite posted depreciation.
- ACC-ORG-14265: Verify that readiness assessment identifies incomplete depreciation runs.
- ACC-ORG-14266: Verify that readiness assessment identifies fixed assets awaiting capitalization review.
- ACC-ORG-14267: Verify that readiness assessment identifies assets awaiting disposal processing.
- ACC-ORG-18178: Verify that a convention change does not silently rewrite posted depreciation.

## 341. UNPROVEN:ACC|payroll_run|behaviour — 12 scenarios

- ACC-ORG-07737: Verify application of a wage growth assumption.
- INT-003: Employee without salary
- INT-026: Salary increase
- INT-027: Salary decrease
- INT-092: Salary cost by branch

## 342. UNPROVEN:PAY|isolation|report — 11 scenarios

- PAY-ORG-0879: Isolate tenant workload
- PAY-ORG-0886: Verify tenant context on API request
- PAY-ORG-0887: Verify tenant context on file import
- PAY-ORG-0888: Verify tenant context on file download
- PAY-ORG-0889: Handle tenant suspension during payroll processing

## 343. UNPROVEN:PAY|ap_bill|calculate — 11 scenarios

- PAY-ORG-3739: Calculate deductions with a high-priority item partly payable; preserve outstanding balance.
- PAY-ORG-3740: Calculate deductions with a low-priority item partly payable; defer remainder as configured.
- PAY-ORG-5123: All destinations unavailable — Make all accounts unavailable; system must hold the payable amount and report the failure.
- PAY-ORG-5181: Employee bears transfer fee — Configure employee-paid fees; system must show the correct payable deduction.
- PAY-ORG-7524: Correct a liability after an employee record correction; recalculate affected balances.

## 344. UNPROVEN:PAY|ap_bill|lifecycle — 11 scenarios

- PAY-ORG-7511: Create a liability balance for one payroll period; verify source totals.
- PAY-ORG-7512: Create liability balances for multiple payroll periods; preserve period attribution.
- PAY-ORG-7513: Create liability balances for multiple entities; preserve entity attribution.
- PAY-ORG-7514: Create liability balances for multiple authorities; preserve authority attribution.
- PAY-ORG-7516: Create liability balances for multiple employee groups; preserve group attribution.

## 345. UNPROVEN:PAY|time_leave|report — 11 scenarios

- PAY-ORG-7702: Reconcile payroll overtime expenses to the general ledger.
- PAY-ORG-8019: Reconcile overtime expense against overtime ledger postings; unmatched values must be reported.
- PAY-ORG-12038: Verify public holidays are handled according to the configured rule.
- PAY-ORG-12039: Verify the correct jurisdictional holiday calendar is selected.
- PAY-ORG-12040: Verify a holiday calendar update affects applicable future deadlines.

## 346. UNPROVEN:PAY|integration|report — 11 scenarios

- PAY-ORG-13421: Verify an outbound employee summary includes only configured fields.
- PAY-ORG-13422: Verify an outbound employment summary includes only configured fields.
- PAY-ORG-13423: Verify an outbound earnings summary includes the correct components.
- PAY-ORG-13424: Verify an outbound deductions summary includes the correct categories.
- PAY-ORG-13440: Verify an outbound payroll summary identifies its source-data version.

## 347. UNPROVEN:ACC|agent_ai|lifecycle — 11 scenarios

- ACC-ORG-05705: Verify that routine servicing does not automatically increase asset cost.
- ACC-ORG-05732: Verify that maintenance status does not automatically derecognise the asset.
- ACC-ORG-11041: Verify cost centre creation through an authorized agent action.
- ACC-ORG-18706: Verify that operational status changes do not automatically change accounting status.
- ACC-ORG-18716: Verify that maintenance records do not automatically change the asset's gross cost.

## 348. UNPROVEN:HR|filing|reject — 10 scenarios

- HR-ORG-1069: Request is duplicated by repeated submission
- HR-ORG-3802: Prevent duplicate requisition submission
- HR-ORG-6010: Resubmission After Rejection
- HR-ORG-8259: Self-Assessment Duplicate Submission
- HR-ORG-9007: Reject anonymous submission when disabled

## 349. UNPROVEN:HR|integration|calculate — 10 scenarios

- HR-ORG-2236: Integration dependency risk
- HR-ORG-4267: Interview calendar synchronization
- HR-ORG-4270: Interview evaluation export
- HR-ORG-7936: Background Job Retry
- HR-ORG-8433: Competency Assessment Export

## 350. UNPROVEN:HR|notification|approve — 10 scenarios

- HR-ORG-3913: Approval reminder
- HR-ORG-4488: Welcome message uses approved start date
- HR-ORG-4497: Welcome message is not sent before approval
- HR-ORG-9761: Use approved case template
- HR-ORG-9765: Require approval for sensitive communication

## 351. UNPROVEN:PAY|isolation|approve — 10 scenarios

- PAY-ORG-0718: Apply threshold at exact boundary
- PAY-ORG-16193: Verify that advance tenant isolation requires authorized approval.
- PAY-ORG-16298: Verify that loan tenant isolation requires authorized approval.
- PAY-ORG-16393: Verify that benefit tenant isolation requires authorized approval.
- PAY-ORG-16498: Verify that deduction tenant isolation requires authorized approval.

## 352. UNPROVEN:PAY|agent_ai|reject — 10 scenarios

- PAY-ORG-0925: Prevent agent from activating unapproved configuration
- PAY-ORG-0927: Prevent agent from changing protected payroll settings
- PAY-ORG-0929: Prevent agent self-approval
- PAY-ORG-0932: Prevent agent scope escalation
- PAY-ORG-10463: Verify that an agent cannot prepare and approve the same payroll where independent approval is required.

## 353. UNPROVEN:PAY|agent_ai|behaviour — 10 scenarios

- PAY-ORG-0926: Permit agent to prepare configuration draft
- PAY-ORG-0930: Audit agent payroll action
- PAY-ORG-1222: Payroll paid by agent
- PAY-ORG-10737: Verify that audit records identify whether an action was automated.
- PAY-ORG-10738: Verify that audit records identify the responsible automation or agent.

## 354. UNPROVEN:ACC|resilience|reject — 10 scenarios

- ACC-ORG-00073: Prevent duplicate entity creation after a network retry.
- ACC-ORG-00866: Prevent duplicate rate records after a provider retry.
- ACC-ORG-03898: Prevent duplicate bad debt recovery entries.
- ACC-ORG-05398: Verify that concurrent transfer requests cannot assign the same asset to conflicting destinations.
- ACC-ORG-08286: Verify prevention of concurrent conflicting allocation runs.

## 355. UNPROVEN:ACC|agent_ai|reject — 10 scenarios

- ACC-ORG-00898: Prevent automatic selection of a materially anomalous rate.
- ACC-ORG-00945: Prevent automatic balancing through an unapproved suspense account.
- ACC-ORG-06190: Verify that a cancelled contract prevents future automatic accruals.
- ACC-ORG-11319: Prevent automatic catch-up processing where approval is required.
- ACC-ORG-14753: Verify that a late-entered transaction cannot automatically alter a finalized period.

## 356. UNPROVEN:ACC|agent_ai|calculate — 10 scenarios

- ACC-ORG-06139: Verify that an accrual can be reversed automatically in the following period.
- ACC-ORG-11192: Verify cost element selection in automated expense allocation.
- ACC-ORG-11246: Verify allocation execution by an authorized agent.
- ACC-ORG-17153: Verify that an automatic reversal uses the configured reversal date.
- ACC-ORG-17154: Verify that an automatic reversal uses the configured reversal period.

## 357. UNPROVEN:HR|payroll_run|behaviour — 10 scenarios

- LIFE-098: Volunteer with no salary
- COMP-001: Basic monthly salary
- COMP-002: Annual salary stored, monthly payroll
- COMP-023: Salary reduction midway through a period
- COMP-033: Salary is temporarily suspended

## 358. UNPROVEN:HR|isolation|reject — 9 scenarios

- HR-ORG-641: Similar identities across tenants
- HR-ORG-726: Data repair cannot cross tenant boundaries
- HR-ORG-1368: External system creates duplicate units
- HR-ORG-1373: External event signature invalid
- HR-ORG-1376: External integration sends malformed dates

## 359. UNPROVEN:HR|currency_fx|lifecycle — 9 scenarios

- HR-ORG-709: Simultaneous person creation
- HR-ORG-710: Simultaneous department creation
- HR-ORG-713: Concurrent merge proposals
- HR-ORG-714: Import and delete race
- HR-ORG-715: Concurrent parent changes

## 360. UNPROVEN:HR|bank_payment|approve — 9 scenarios

- HR-ORG-2957: Reconcile department and organization headcount ceilings
- HR-ORG-2965: Reconcile establishment after position splitting
- HR-ORG-2966: Reconcile establishment after position consolidation
- HR-ORG-2972: Detect funding allocation totals that do not reconcile
- HR-ORG-2982: Reconcile position funding with approved budget

## 361. UNPROVEN:HR|tax_statutory|pay — 9 scenarios

- HR-ORG-4424: Sensitive fields are excluded from ordinary notifications
- HR-ORG-8714: Review Communication Non-Receipt
- HR-ORG-11050: Intake receipt
- HR-ORG-12175: Evidence classification inheritance
- HR-ORG-12197: Evidence destruction certification

## 362. UNPROVEN:HR|recruitment_hr|post_lock — 9 scenarios

- HR-ORG-5014: Prerequisite is reopened
- HR-ORG-5646: Probation objective reopened
- HR-ORG-5809: Onboarding closure reopened
- HR-ORG-5873: Onboarding completion with incorrect system clock
- HR-ORG-6331: Employee Identity Lock

## 363. UNPROVEN:PAY|integration|pay — 9 scenarios

- PAY-ORG-0179: Export payroll calendar
- PAY-ORG-0180: Import payroll calendar
- PAY-ORG-0185: Preserve calendar IDs during import
- PAY-ORG-0187: Roll back failed calendar import
- PAY-ORG-0188: Re-import corrected calendar file

## 364. UNPROVEN:PAY|agent_ai|lifecycle — 9 scenarios

- PAY-ORG-0924: Record reason for automated configuration change
- PAY-ORG-11481: Verify that deletion of an employee profile does not automatically delete payroll records that must be retained.
- PAY-ORG-11836: Verify that consent withdrawal does not automatically delete records subject to mandatory retention.
- PAY-ORG-13115: Verify an ambiguous employee match is not automatically merged.
- PAY-ORG-13562: Verify a source deletion does not automatically erase payroll history.

## 365. UNPROVEN:ACC|close_period|calculate — 9 scenarios

- ACC-ORG-07439: Verify transfer of budget allocation between two fiscal years where permitted.
- ACC-ORG-07846: Verify variance calculation for a project that closed mid-period.
- ACC-ORG-07848: Verify variance calculation across different fiscal calendars.
- ACC-ORG-08248: Verify configuration of allocation rules for one fiscal period.
- ACC-ORG-08365: Verify handling of a service department closed during the allocation period.

## 366. UNPROVEN:HR|recruitment_hr|report — 8 scenarios

- HR-ORG-921: Membership reinstatement
- HR-ORG-1585: Responsibility survives manager transfer
- HR-ORG-1586: Responsibility transfer requires acceptance
- HR-ORG-5691: Probation review form employee-visible summary
- HR-ORG-6273: Reinstatement With Historical Probation

## 367. UNPROVEN:HR|time_leave|report — 8 scenarios

- HR-ORG-4596: Partial attendance is represented accurately
- HR-ORG-5515: Start-date change report
- HR-ORG-5582: First-day employee reporting line
- HR-ORG-6276: Reinstatement After Extended Absence
- HR-ORG-11712: Leave decision review

## 368. UNPROVEN:HR|time_leave|reject — 8 scenarios

- HR-ORG-5377: Orientation attendance duplicate event
- HR-ORG-5531: First-day attendance duplicate
- HR-ORG-5536: First-day manager confirmation missing
- HR-ORG-5543: Employee activation duplicate request
- HR-ORG-5554: Employee activation with missing mandatory prerequisite

## 369. UNPROVEN:HR|time_leave|approve — 8 scenarios

- HR-ORG-5509: Start date change approval
- HR-ORG-5540: Employee activation approval
- HR-ORG-5555: Employee activation with approved exception
- LIFE-040: Leave request changed after approval
- LIFE-041: Leave cancellation after approval

## 370. UNPROVEN:HR|payroll_inputs|lifecycle — 8 scenarios

- HR-ORG-11559: Request owner assignment
- HR-ORG-11568: Temporary adjustment end date
- HR-ORG-11571: Adjustment change request
- HR-ORG-11584: Department transfer
- HR-ORG-11585: Location transfer

## 371. UNPROVEN:PAY|employee_hr|post_lock — 8 scenarios

- PAY-ORG-0420: Reopen period without altering prior run
- PAY-ORG-0422: Track multiple reopening events
- PAY-ORG-15650: Allow an employee to request reopening of a closed query.
- PAY-ORG-18779: Require controlled reopening to add an employee after the cut-off.
- PAY-ORG-18920: Preserve the historical employee and employment assignments used in the closed year.

## 372. UNPROVEN:PAY|general_other|report — 8 scenarios

- PAY-ORG-4324: Priority tie with court orders
- PAY-ORG-4332: Court order reinstatement
- PAY-ORG-6992: Produce a compliance summary for multiple employers; preserve individual results.
- PAY-ORG-6993: Produce a compliance summary for one authority; include applicable obligations only.
- PAY-ORG-6998: Produce a compliance summary showing unresolved issues and their owners.

## 373. UNPROVEN:PAY|close_period|calculate — 8 scenarios

- PAY-ORG-4918: Month-end effective deduction
- PAY-ORG-4927: Payroll period crossing year-end
- PAY-ORG-7621: Calculate an accrual for a payroll period crossing month-end.
- PAY-ORG-7623: Calculate an accrual for a payroll period crossing fiscal-year end.
- PAY-ORG-7626: Calculate an accrual using a non-calendar fiscal year.

## 374. UNPROVEN:PAY|payslip|calculate — 8 scenarios

- PAY-ORG-14094: Generate payslips when an employee profile is updated after payroll calculation but before publication.
- PAY-ORG-14335: Recalculate year-to-date totals after a corrected prior-period payslip.
- PAY-ORG-14391: Display a payslip note explaining a partial-period salary calculation.
- PAY-ORG-14484: Generate a payslip with sufficient contrast between text and background.
- PAY-ORG-15086: Generate a payslip with the correct gross-to-net calculation summary.

## 375. UNPROVEN:ACC|isolation|lifecycle — 8 scenarios

- ACC-ORG-00675: Validate payroll-to-accounting period mapping at a fiscal-year boundary.
- ACC-ORG-01088: Validate journal dates at a fiscal-year boundary.
- ACC-ORG-01089: Validate journal dates at a month-end boundary.
- ACC-ORG-01090: Validate journal dates at a leap-year boundary.
- ACC-ORG-01490: Generate quarterly occurrences at the configured quarter boundary.

## 376. UNPROVEN:ACC|employee_hr|lifecycle — 8 scenarios

- ACC-ORG-03838: Assign credit reviews to authorized employees.
- ACC-ORG-03848: Notify authorized employees when a credit hold is applied.
- ACC-ORG-03849: Notify authorized employees when a credit hold is released.
- ACC-ORG-12309: Verify project labour costs use the configured employee cost rate.
- ACC-ORG-12336: Verify project labour costs when an employee's cost rate changes mid-period.

## 377. UNPROVEN:ACC|general_other|pay — 8 scenarios

- ACC-ORG-06254: Verify that a provision records its expected settlement date.
- ACC-ORG-06262: Verify that a provision can be classified by expected settlement timeframe.
- ACC-ORG-06275: Verify that provision estimates can include multiple possible settlement outcomes.
- ACC-ORG-06276: Verify that provision estimates can include expected settlement costs.
- ACC-ORG-06280: Verify that provision discounting uses the correct expected settlement timeframe.

## 378. UNPROVEN:ACC|agent_ai|approve — 8 scenarios

- ACC-ORG-17089: Verify that readiness checks do not automatically approve pending transactions.
- ACC-ORG-18833: Verify that renewal does not automatically extend the useful life without an approved revision.
- CLOSE-367: Agent posts accrual without approval
- CLOSE-376: Agent requests close approval
- CLOSE-377: Agent uses expired approval

## 379. UNPROVEN:OPS|time_leave|approve — 8 scenarios

- OPS-043: Manager approves an attendance correction
- OPS-064: Approved overtime
- OPS-065: Unapproved overtime
- OPS-074: Overtime correction after approval
- OPS-116: Approved overtime feeds payroll

## 380. UNPROVEN:HR|org_structure|post_lock — 7 scenarios

- HR-ORG-2861: Reopen a cancelled requisition
- HR-ORG-2883: Close a vacancy after a completed appointment
- HR-ORG-2884: Reopen a vacancy after appointment reversal
- HR-ORG-2916: Close an assignment without retiring the position
- HR-ORG-3122: Reopen a seasonal position

## 381. UNPROVEN:HR|isolation|calculate — 7 scenarios

- HR-ORG-3527: Evaluation threshold boundary
- HR-ORG-4229: Assessment pass boundary
- HR-ORG-4238: Interview daylight-saving boundary
- HR-ORG-8353: Rating Threshold Boundary
- HR-ORG-9960: Enforce tenant boundary in background jobs

## 382. UNPROVEN:HR|payroll_run|lifecycle — 7 scenarios

- HR-ORG-3836: Requisition with a salary range
- HR-ORG-6026: Promotion With Salary Change
- HR-ORG-6027: Promotion Without Salary Change
- COMP-015: Compensation package changes without salary change
- COMP-020: Salary changes midway through a period

## 383. UNPROVEN:HR|agent_ai|calculate — 7 scenarios

- HR-ORG-5902: Agent summarizes conflicting probation assessments
- HR-ORG-7267: Agent appeal assessment
- HR-ORG-8788: Agent Self-Assessment Summary
- HR-ORG-8790: Agent Contradictory Assessments
- HR-ORG-11912: Question source grounding

## 384. UNPROVEN:PAY|filing|post_lock — 7 scenarios

- PAY-ORG-0502: Close payroll input window
- PAY-ORG-0599: Close reopened input window
- PAY-ORG-6866: Submit an amendment after the original filing is locked; preserve original immutability.
- PAY-ORG-6918: Store an attachment after filing acceptance; preserve controlled post-filing evidence.
- PAY-ORG-10264: Verify that submission metadata is retained after reopening.

## 385. UNPROVEN:PAY|agent_ai|approve — 7 scenarios

- PAY-ORG-0928: Require approval for agent-proposed pay group change
- PAY-ORG-10462: Verify that separation controls apply to agent-initiated actions.
- PAY-ORG-10464: Verify that agent actions are attributed to the responsible authorized identity.
- PAY-ORG-10465: Verify that agent delegation does not remove human approval requirements.
- PAY-ORG-10469: Verify that automated payroll actions are included in segregation review.

## 386. UNPROVEN:ACC|permission|pay — 7 scenarios

- ACC-ORG-02649: Restrict bank account visibility by role.
- ACC-ORG-02656: Exclude invoices with expired payment authorization.
- ACC-ORG-03587: Require authorization for customer balance write-offs.
- ACC-ORG-03697: Require authorization for dispute closure.
- ACC-ORG-04917: Restrict bank payment authorization to permitted roles.

## 387. UNPROVEN:ACC|time_leave|calculate — 7 scenarios

- ACC-ORG-03443: Leave a receipt partially unallocated.
- ACC-ORG-08670: Verify calculation of labour rate variance using overtime rates.
- ACC-ORG-11308: Verify configured handling of recurring allocation on a public holiday.
- ACC-ORG-11882: Verify variance calculation after an overtime payment.
- ACC-ORG-13362: Verify payroll dimension allocation for employees with overtime across projects.

## 388. UNPROVEN:HR|bank_payment|calculate — 6 scenarios

- HR-ORG-589: Shared employee allocation must reconcile
- HR-ORG-990: Detect inconsistent status derivation
- HR-ORG-3114: Reconcile project allocation with substantive FTE
- HR-ORG-4650: Cost allocation amendment is reconciled
- HR-ORG-8438: Competency Assessment Reconciliation

## 389. UNPROVEN:HR|privacy_security|calculate — 6 scenarios

- HR-ORG-1628: Background jobs revalidate authority
- HR-ORG-4109: Convert prospect to applicant
- HR-ORG-7826: Retention Expiry Assessment
- HR-ORG-8243: Self-Assessment Draft Privacy
- HR-ORG-10637: Retention date calculation

## 390. UNPROVEN:HR|close_period|post_lock — 6 scenarios

- HR-ORG-2514: Backdated correction after period close
- HR-ORG-3810: Requisition with a closing date
- HR-ORG-3964: Listing closing time
- HR-ORG-3965: Closing time across timezones
- HR-ORG-4004: Public listing with changed closing date

## 391. UNPROVEN:HR|employee_hr|post_lock — 6 scenarios

- HR-ORG-9249: Close grievance after appeal
- HR-ORG-9579: Reopen concern after inadequate response
- HR-ORG-9593: Include reopened cases correctly in metrics
- HR-ORG-10477: Checklist reopened item
- HR-ORG-11645: Post-incident employee support

## 392. UNPROVEN:PAY|audit_trail|pay — 6 scenarios

- PAY-ORG-0171: Handle calendar time-zone conversion
- PAY-ORG-0178: Audit calendar changes
- PAY-ORG-0189: Compare calendar versions
- PAY-ORG-0260: Audit pay group transfer
- PAY-ORG-0279: Audit inherited setting change

## 393. UNPROVEN:PAY|resilience|pay — 6 scenarios

- PAY-ORG-0190: Restore previous calendar version
- PAY-ORG-0289: Handle employee with multiple concurrent employments
- PAY-ORG-4459: Protected pay with employer recovery
- PAY-ORG-17785: Apply the correct pay group to each concurrent employment.
- PAY-ORG-17786: Apply the correct legal entity to each concurrent employment.

## 394. UNPROVEN:PAY|time_leave|post_lock — 6 scenarios

- PAY-ORG-2115: Calculate hours with clock-out before clock-in; apply configured overnight handling.
- PAY-ORG-7111: Generate a journal for a payroll run containing overtime; post overtime separately where configured.
- PAY-ORG-7672: Compare accrued overtime with actual posted overtime; calculate the difference.
- PAY-ORG-20315: Verify that a clock-in without a clock-out triggers the configured exception.
- PAY-ORG-20458: Verify that a network interruption during calculation does not leave the run falsely marked as complete.

## 395. UNPROVEN:PAY|filing|report — 6 scenarios

- PAY-ORG-6511: Validate a declaration with a conditional field present unnecessarily; apply schema rules.
- PAY-ORG-6996: Produce a compliance summary showing amendments separately from original filings.
- PAY-ORG-9394: Support an authority requiring an authorised representative.
- PAY-ORG-10233: Verify that the preparer can access the payroll summary before submission.
- PAY-ORG-12470: Verify a pending authority response is represented as pending.

## 396. UNPROVEN:PAY|notification|behaviour — 6 scenarios

- PAY-ORG-11043: Verify that employee payroll correspondence is accessible only to authorized users.
- PAY-ORG-11206: Verify that sharing payroll information with an external email address is controlled.
- PAY-ORG-14538: Handle a search with different letter casing.
- PAY-ORG-14597: Display a useful message when an employee account is inactive.
- PAY-ORG-14766: Handle a former employee whose email address is no longer valid.

## 397. UNPROVEN:ACC|permission|calculate — 6 scenarios

- ACC-ORG-00660: Convert a read-only period back to open through authorization.
- ACC-ORG-03296: Require authorization for manual tax overrides.
- ACC-ORG-14347: Verify that an accrual reversal requires authorization.
- ACC-ORG-16141: Verify that a manually overridden tax amount requires the configured permission.
- ACC-ORG-17148: Verify that a suspended accrual schedule can be reactivated with authorization.

## 398. UNPROVEN:ACC|resilience|calculate — 6 scenarios

- ACC-ORG-05999: Verify that asset calculations remain consistent after a database transaction rollback.
- ACC-ORG-08291: Verify rollback of a failed allocation run.
- ACC-ORG-11313: Verify retry of a failed recurring allocation.
- ACC-ORG-11315: Verify recurring allocation idempotency.
- ACC-ORG-11350: Verify recurring allocation schedule data after backup restoration.

## 399. UNPROVEN:ACC|employee_hr|calculate — 6 scenarios

- ACC-ORG-08571: Verify calculation of service cost using employee hours.
- ACC-ORG-08572: Verify calculation of service cost using contractor hours.
- ACC-ORG-08576: Verify calculation of service cost using subcontractor expenses.
- ACC-ORG-13861: Verify calculation of revenue per employee by financial segment.
- ACC-ORG-13862: Verify calculation of expense per employee by financial segment.

## 400. UNPROVEN:ACC|isolation|calculate — 6 scenarios

- ACC-ORG-09357: Verify that a prepayment schedule handles a service period crossing a fiscal year boundary.
- ACC-ORG-11335: Verify recurring allocation across a fiscal-year boundary.
- ACC-ORG-11782: Verify scenario calculation after a fiscal-year boundary.
- ACC-ORG-17229: Verify that a prepayment crossing a financial year boundary is allocated correctly.
- ACC-ORG-17230: Verify that a prepayment crossing a quarter boundary is allocated correctly.

## 401. UNPROVEN:ACC|payroll_run|lifecycle — 6 scenarios

- ACC-ORG-11451: Verify budget line creation for salary expenses.
- ACC-ORG-11627: Verify forecast expenses based on salary changes.
- INT-011: Promotion changes salary
- INT-012: Demotion changes salary
- INT-246: Backdated salary increase

## 402. UNPROVEN:ACC|privacy_security|behaviour — 6 scenarios

- ACC-ORG-12846: Verify job costing for a job with a retention provision.
- CLOSE-360: Governance evidence retention
- INT-204: HR manager views payroll
- INT-205: Department manager sees own department
- INT-211: Employee account disabled

## 403. UNPROVEN:OPS|general_other|lifecycle — 6 scenarios

- OPS-009: Schedule changes after publication
- OPS-011: Schedule overlaps with another assignment
- OPS-059: Working-time rule changes
- OPS-083: Emergency work outside the schedule
- OPS-091: Organization changes its headquarters time zone

## 404. UNPROVEN:OPS|tax_statutory|lifecycle — 6 scenarios

- OPS-021: Employee changes shift group
- OPS-053: Split shift
- OPS-095: Standard shift exchange
- OPS-097: Shift exchange creates a rest-period conflict
- OPS-098: Shift exchange involves different job qualifications

## 405. UNPROVEN:OPS|time_leave|lifecycle — 6 scenarios

- OPS-067: Overtime rate changes during a payroll period
- OPS-107: Public holiday assigned to one location
- OPS-112: Different holiday calendars during a transfer
- OPS-132: Agent creates overtime to solve a coverage gap
- OPS-141: Concurrent roster editing

## 406. UNPROVEN:ACC|recruitment_hr|post_lock — 6 scenarios

- CLOSE-436: High-volume monthly close
- CLOSE-439: Large close checklist
- CLOSE-442: Large consolidation
- CLOSE-444: Large evidence package
- CLOSE-445: Performance degradation

## 407. UNPROVEN:HR|close_period|lifecycle — 5 scenarios

- HR-ORG-784: Backdated change after a period is closed
- HR-ORG-2510: Month-end effective date
- HR-ORG-2511: Year-end structural transition
- HR-ORG-5604: Probation across month-end
- HR-ORG-5605: Probation across year-end

## 408. UNPROVEN:HR|isolation|approve — 5 scenarios

- HR-ORG-1315: Boundary change with external approval requirement
- HR-ORG-3898: Approval threshold boundary
- HR-ORG-3943: Approval attempt across organizations
- HR-ORG-6777: User Deactivation With Pending Approvals
- HR-ORG-6987: Tenant isolation review requires authorized approval

## 409. UNPROVEN:HR|org_structure|report — 5 scenarios

- HR-ORG-1589: Representation authority across legal entities
- HR-ORG-6264: Reinstatement to Previous Position
- HR-ORG-6265: Reinstatement to Different Position
- HR-ORG-6267: Reinstatement With New Department
- HR-ORG-6268: Reinstatement With New Legal Entity

## 410. UNPROVEN:HR|resilience|post_lock — 5 scenarios

- HR-ORG-2288: Structural transaction deadlock
- HR-ORG-2430: Stale worker after lock recovery
- HR-ORG-6736: Deadlock Recovery
- HR-ORG-10969: Clock drift
- HR-ORG-11856: Reopened case status

## 411. UNPROVEN:HR|filing|calculate — 5 scenarios

- HR-ORG-4222: Assessment repeated submission
- HR-ORG-8244: Self-Assessment Submission Visibility
- HR-ORG-8279: Manager Review Submission Confirmation
- HR-ORG-8404: Competency Evidence Submission
- HR-ORG-9912: Calculate retention from submission date

## 412. UNPROVEN:HR|permission|calculate — 5 scenarios

- HR-ORG-4224: Assessment retake authorization
- HR-ORG-5419: Equipment allocation by role
- HR-ORG-8429: Competency Assessment Role Change
- HR-ORG-8439: Competency Assessment Permission Audit
- HR-ORG-10597: Tenant boundary background job

## 413. UNPROVEN:HR|audit_trail|report — 5 scenarios

- HR-ORG-4708: Reinstatement preserves cancellation history
- HR-ORG-10217: Witness statement versioning
- HR-ORG-12902: Employee profile summary
- HR-ORG-12924: Employee disagreement statement
- HR-ORG-12929: Access request third-party representative

## 414. UNPROVEN:HR|invoice_ar|approve — 5 scenarios

- HR-ORG-4919: Bank details collection requires authorized approval
- HR-ORG-5183: Employee data form approval withdrawn
- HR-ORG-5184: Employee data form approval by substitute
- HR-ORG-12173: Hold release approval
- HR-ORG-13474: Evidence disclosure approval

## 415. UNPROVEN:HR|fixed_asset|behaviour — 5 scenarios

- HR-ORG-7827: Authorized Case Disposal
- HR-ORG-7828: Disposal Failure
- HR-ORG-14939: Records disposal register
- HR-ORG-14940: Records disposal authority
- HR-ORG-14942: Records disposal exception

## 416. UNPROVEN:HR|reporting|post_lock — 5 scenarios

- HR-ORG-9845: Report reopened-case duration
- HR-ORG-10813: Reopened case rate
- HR-ORG-11692: Ethics report reopening
- HR-ORG-12647: Protected report reopening
- HR-ORG-13793: Protected report reopening

## 417. UNPROVEN:HR|payroll_inputs|pay — 5 scenarios

- HR-ORG-11554: Minimum information collection
- COMP-043: Bonus cancelled before payment
- COMP-044: Bonus corrected after payment
- COMP-052: Commission on refunded sales
- COMP-053: Commission on partially refunded sales

## 418. UNPROVEN:PAY|notification|reject — 5 scenarios

- PAY-ORG-0195: Avoid duplicate calendar reminders
- PAY-ORG-12516: Verify the acknowledgement's authority message identifier is stored.
- PAY-ORG-12518: Verify the acknowledgement's explanatory message is stored.
- PAY-ORG-13784: Verify a rejected record includes an understandable validation message.
- PAY-ORG-14556: Display a useful message when the browser cannot preview the PDF.

## 419. UNPROVEN:PAY|recruitment_hr|post_lock — 5 scenarios

- PAY-ORG-0265: Close group with pending payroll
- PAY-ORG-0266: Close group after final payroll
- PAY-ORG-0267: Reopen closed pay group
- PAY-ORG-17728: Assign post-transfer earnings to the new legal entity.
- PAY-ORG-18374: Carry forward an eligible post-termination obligation.

## 420. UNPROVEN:PAY|ap_bill|post_lock — 5 scenarios

- PAY-ORG-7552: Reconcile liability balances to posted journals; identify posting differences.
- PAY-ORG-7556: Reconcile liability balances across periods; preserve opening and closing balances.
- PAY-ORG-7571: Close a liability after full settlement; preserve settlement evidence.
- PAY-ORG-7573: Close a liability after confirmed cancellation; preserve cancellation evidence.
- PAY-ORG-7575: Reopen a closed liability after a settlement reversal; restore the correct balance.

## 421. UNPROVEN:PAY|invoice_ar|pay — 5 scenarios

- PAY-ORG-11841: Verify that privacy notices can be associated with payroll data collection activities.
- PAY-ORG-11861: Verify that payroll data collection fields can be linked to documented purposes.
- PAY-ORG-11862: Verify that payroll data collection fields can be classified by sensitivity.
- PAY-ORG-11863: Verify that payroll data collection fields can be classified by jurisdictional requirements.
- PAY-ORG-11938: Verify that privacy incident evidence retains its collection time.

## 422. UNPROVEN:PAY|privacy_security|calculate — 5 scenarios

- PAY-ORG-11962: Verify that incident assessment records the relevant jurisdiction.
- PAY-ORG-11963: Verify that incident assessment records the affected data categories.
- PAY-ORG-11964: Verify that incident assessment records the known affected employee population.
- PAY-ORG-11965: Verify that incident assessment records the assessment time.
- PAY-ORG-11970: Verify that overdue incident assessment deadlines are identified.

## 423. UNPROVEN:PAY|payslip|post_lock — 5 scenarios

- PAY-ORG-14559: Require reauthentication before reopening a protected payslip after session expiry.
- PAY-ORG-14647: Avoid exposing payslip information through push-notification lock-screen text.
- PAY-ORG-14848: Maintain logical keyboard focus after closing a payslip preview.
- PAY-ORG-15042: Generate a payslip with opening and closing balances where applicable.
- PAY-ORG-15914: Preserve logical focus order when closing a payslip preview.

## 424. UNPROVEN:ACC|payroll_run|pay — 5 scenarios

- ACC-ORG-02679: Distinguish payment initiation from final settlement.
- ACC-ORG-03623: Record the promised payment date.
- INT-145: Final salary and termination settlement
- INT-146: Final settlement after employee transfer
- INT-341: Employee has salary and contractor payment

## 425. UNPROVEN:ACC|integration|approve — 5 scenarios

- ACC-ORG-04919: Enforce dual approval for high-value transfers.
- ACC-ORG-05941: Verify that opening asset balances can be imported from an approved migration file.
- INT-039: Compensation change after payroll approval
- INT-362: One approved compensation source
- INT-372: Approval enforcement

## 426. UNPROVEN:ACC|employee_hr|post_lock — 5 scenarios

- ACC-ORG-06055: Verify that a checklist item can be assigned to a responsible employee.
- ACC-ORG-06087: Verify that an administrator can reassign tasks after an employee leaves the organisation.
- ACC-ORG-14285: Verify that readiness assessment identifies unrecorded employee benefit liabilities.
- ACC-ORG-17016: Verify that a close stage can be assigned to a named employee.
- ACC-ORG-17017: Verify that a close stage can be reassigned to another authorized employee.

## 427. UNPROVEN:ACC|resilience|post_lock — 5 scenarios

- ACC-ORG-06099: Verify that simultaneous checklist updates do not overwrite another user's completed work.
- ACC-ORG-14114: Verify that a close task can have a backup owner.
- ACC-ORG-17981: Verify that a close workflow can recover its last valid state after an interrupted execution.
- ACC-ORG-17982: Verify that a system interruption during a close task does not mark the task completed incorrectly.
- INT-302: Payroll service unavailable during accounting close

## 428. UNPROVEN:ACC|privacy_security|lifecycle — 5 scenarios

- ACC-ORG-12182: Verify commitment creation with contractual retention amounts.
- ACC-ORG-12484: Verify contract financial record creation with retention provisions.
- ACC-ORG-12515: Verify amendment changing retention percentages.
- ACC-ORG-12561: Verify billing schedule creation with a final retention release.
- INT-212: HR record deletion request

## 429. UNPROVEN:ACC|time_leave|post_lock — 5 scenarios

- ACC-ORG-14047: Verify that public holidays are considered when calculating close deadlines.
- ACC-ORG-14088: Verify that a failed status update does not leave conflicting period states.
- ACC-ORG-14287: Verify that readiness assessment identifies incomplete leave-liability calculations where applicable.
- ACC-ORG-14960: Verify that failed closing-entry generation does not leave partial ledger postings.
- INT-330: Month-end with leave liability

## 430. UNPROVEN:ACC|payroll_run|post_lock — 5 scenarios

- INT-112: Gross salary mapping
- INT-115: Net salary payable
- INT-189: Payroll run cancelled before posting
- INT-190: Payroll run cancelled after posting
- INT-333: Month-end with salary accrual

## 431. UNPROVEN:HR|time_leave|calculate — 4 scenarios

- HR-ORG-4258: Interview attendance correction
- HR-ORG-5516: Start date and probation calculation
- HR-ORG-8266: Manager Absence
- HR-ORG-13345: Deadline calculation across holidays

## 432. UNPROVEN:HR|permission|pay — 4 scenarios

- HR-ORG-4444: Data export respects field permissions
- HR-ORG-5191: Employee data form API authorization
- HR-ORG-12170: Evidence export permission
- HR-ORG-12195: Evidence package permissions

## 433. UNPROVEN:HR|privacy_security|post_lock — 4 scenarios

- HR-ORG-9529: Reopen mediation after breach
- HR-ORG-9717: Reopen incomplete corrective action
- HR-ORG-10122: Reopen after retention lock
- HR-ORG-13215: Reopening after retention action

## 434. UNPROVEN:HR|payroll_inputs|approve — 4 scenarios

- HR-ORG-11566: Temporary adjustment approval
- HR-ORG-11574: Denial approval
- HR-ORG-11594: Adjustment appeal reviewer
- COMP-117: Outstanding approved bonus at separation

## 435. UNPROVEN:HR|bank_payment|behaviour — 4 scenarios

- HR-ORG-14064: Bank detail protection
- HR-ORG-14757: Self-service bank detail request
- HR-ORG-14758: Self-service bank detail history
- LIFE-016: Employee submits bank details after payroll cutoff

## 436. UNPROVEN:PAY|reporting|post_lock — 4 scenarios

- PAY-ORG-6136: Reopen a period containing accepted filings; preserve accepted submission history.
- PAY-ORG-6138: Reopen a period after a schema update; preserve the original filing version.
- PAY-ORG-8994: Run a full integrity check without changing posted financial records.
- PAY-ORG-12070: Verify reopening a filing restores applicable reminders.

## 437. UNPROVEN:PAY|ap_bill|approve — 4 scenarios

- PAY-ORG-7523: Reverse a liability after an approved payroll reversal; preserve the original balance.
- PAY-ORG-7572: Close a liability after authorised write-off; preserve approval and reason.
- PAY-ORG-7576: Reopen a closed liability after an approved correction; preserve previous closure history.
- PAY-ORG-20088: Verify that a casual worker with irregular hours is paid only for approved payable hours.

## 438. UNPROVEN:PAY|privacy_security|report — 4 scenarios

- PAY-ORG-11314: Verify that an authorized representative can submit a request where permitted.
- PAY-ORG-11315: Verify that representative authority can be recorded.
- PAY-ORG-11316: Verify that representative authority can be reviewed.
- PAY-ORG-11317: Verify that representative authority can be revoked.

## 439. UNPROVEN:PAY|privacy_security|post_lock — 4 scenarios

- PAY-ORG-11990: Verify that reopening a closed incident is audited.
- PAY-ORG-18961: Retain closed-year records according to the configured retention policy.
- PAY-ORG-18963: Apply a permitted retention expiry to eligible historical records.
- PAY-ORG-18966: Record a historical record retention action.

## 440. UNPROVEN:PAY|integration|post_lock — 4 scenarios

- PAY-ORG-13448: Verify accounting handoff records are distinguishable from posted accounting entries.
- PAY-ORG-13560: Verify a later genuine source change can reopen a resolved conflict.
- PAY-ORG-13684: Verify a crashed worker releases or expires its processing lock.
- PAY-ORG-18981: Export a closed-year balance snapshot for an authorized user.

## 441. UNPROVEN:PAY|employee_hr|report — 4 scenarios

- PAY-ORG-16831: Verify that employment income summary can be configured and stored.
- PAY-ORG-16835: Verify that employment income summary remains isolated between organizations.
- PAY-ORG-16841: Verify that benefit statement can be configured and stored.
- PAY-ORG-16845: Verify that benefit statement remains isolated between organizations.

## 442. UNPROVEN:ACC|integration|post_lock — 4 scenarios

- ACC-ORG-05987: Verify that an integration can update permitted asset metadata without changing posted financial balances.
- ACC-ORG-14225: Verify that readiness assessment identifies failed accounting integrations.
- ACC-ORG-14226: Verify that readiness assessment identifies transactions awaiting integration retry.
- CLOSE-065: Close checklist export

## 443. UNPROVEN:OPS|isolation|behaviour — 4 scenarios

- OPS-019: Rotating shift pattern crosses a month boundary
- OPS-020: Rotating shift pattern crosses a year boundary
- OPS-023: Night shift crosses a payroll period boundary
- OPS-055: Rest period crosses a time-zone boundary

## 444. UNPROVEN:OPS|time_leave|reject — 4 scenarios

- OPS-036: Missing clock-out
- OPS-038: Attendance device sends duplicate events
- OPS-066: Overtime request rejected after work was performed
- OPS-071: Overtime exceeds configured limits

## 445. UNPROVEN:OPS|employee_hr|lifecycle — 4 scenarios

- OPS-086: Remote employee changes country temporarily
- OPS-100: One employee requests several exchanges
- OPS-145: Employee schedule deleted accidentally
- OPS-149: Employee changes time zone while travelling

## 446. UNPROVEN:OPS|agent_ai|behaviour — 4 scenarios

- OPS-127: Agent fills an unexpected vacancy
- OPS-129: Agent uses outdated availability
- OPS-131: Agent schedules an unqualified employee
- OPS-134: Agent handles conflicting scheduling instructions

## 447. UNPROVEN:HR|payroll_inputs|calculate — 4 scenarios

- COMP-040: Bonus prorated for new employees
- COMP-049: Commission threshold not reached
- COMP-050: Commission threshold reached exactly
- COMP-139: Agent calculates a proposed bonus pool

## 448. UNPROVEN:HR|invoice_ar|behaviour — 3 scenarios

- HR-ORG-1854: Customer-segment organization
- HR-ORG-7521: Grievance involving a customer
- HR-ORG-12681: Conduct involving customer

## 449. UNPROVEN:HR|ap_bill|behaviour — 3 scenarios

- HR-ORG-4577: Facilities vendor failure is escalated
- HR-ORG-7520: Grievance involving a supplier
- HR-ORG-12680: Conduct involving supplier

## 450. UNPROVEN:HR|invoice_ar|report — 3 scenarios

- HR-ORG-5169: Employee information completeness report
- HR-ORG-5170: Employee information correction report
- HR-ORG-12199: Evidence inventory reconciliation

## 451. UNPROVEN:HR|isolation|pay — 3 scenarios

- HR-ORG-5175: Employee data form cache isolation
- HR-ORG-5190: Employee data form cross-tenant isolation
- HR-ORG-13670: Suspension pay treatment boundary

## 452. UNPROVEN:HR|invoice_ar|calculate — 3 scenarios

- HR-ORG-8428: Competency Assessment by Customer Feedback
- HR-ORG-12179: Evidence relevance assessment
- HR-ORG-13484: Evidence spreadsheet formulas

## 453. UNPROVEN:HR|employee_hr|pay — 3 scenarios

- HR-ORG-9214: Support collective grievance
- HR-ORG-9216: Add participant to collective grievance
- HR-ORG-9217: Withdraw from collective grievance

## 454. UNPROVEN:HR|fixed_asset|approve — 3 scenarios

- HR-ORG-11242: Evidence disposal approval
- HR-ORG-11886: Disposal approval chain
- HR-ORG-13974: Retention disposal approval

## 455. UNPROVEN:HR|filing|report — 3 scenarios

- HR-ORG-11485: Representative appeal submission
- HR-ORG-13074: Representative submission
- HR-ORG-13527: Witness statement submission

## 456. UNPROVEN:HR|fixed_asset|lifecycle — 3 scenarios

- HR-ORG-11885: Disposal eligibility
- HR-ORG-11887: Disposal execution
- HR-ORG-11888: Disposal audit evidence

## 457. UNPROVEN:PAY|org_structure|pay — 3 scenarios

- PAY-ORG-1063: Assignment with net-pay guarantee
- PAY-ORG-17707: Apply the correct legal entity for each employment.
- PAY-ORG-17722: Apply the correct location-specific payroll configuration.

## 458. UNPROVEN:PAY|audit_trail|report — 3 scenarios

- PAY-ORG-10770: Verify that failed audit exports do not create incomplete files presented as complete.
- PAY-ORG-16834: Verify that employment income summary records an audit trail.
- PAY-ORG-16844: Verify that benefit statement records an audit trail.

## 459. UNPROVEN:PAY|reporting|lifecycle — 3 scenarios

- PAY-ORG-11701: Verify that an AI payroll agent can access only data permitted by its assigned scope.
- PAY-ORG-11775: Verify that agent memory respects configured retention policies.
- PAY-ORG-11779: Verify that agent memory can be deleted when eligible.

## 460. UNPROVEN:PAY|privacy_security|pay — 3 scenarios

- PAY-ORG-11851: Verify that the system records which privacy notice applied when employee data was collected.
- PAY-ORG-11867: Verify that the system identifies personal data collected beyond the configured scope.
- PAY-ORG-11939: Verify that privacy incident evidence retains the responsible collector.

## 461. UNPROVEN:PAY|invoice_ar|report — 3 scenarios

- PAY-ORG-16341: Verify that benefit invoice reconciliation can be configured and stored.
- PAY-ORG-16344: Verify that benefit invoice reconciliation records an audit trail.
- PAY-ORG-16345: Verify that benefit invoice reconciliation remains isolated between organizations.

## 462. UNPROVEN:PAY|org_structure|post_lock — 3 scenarios

- PAY-ORG-18908: Record the year and legal entity being closed.
- PAY-ORG-18970: Preserve employee access restrictions after an employee changes legal entities.
- PAY-ORG-18977: Compare historical balances across two legal entities.

## 463. UNPROVEN:PAY|resilience|post_lock — 3 scenarios

- PAY-ORG-18987: Restore a historical snapshot after an authorized recovery operation.
- PAY-ORG-18988: Validate restored historical data against the original snapshot.
- PAY-ORG-20936: Verify that a transaction deadlock is retried without duplicating payroll side effects.

## 464. UNPROVEN:ACC|time_leave|pay — 3 scenarios

- ACC-ORG-02664: Respect bank holiday calendars.
- ACC-ORG-02666: Reschedule payments after a bank holiday.
- INT-046: Sick leave with different pay treatment

## 465. UNPROVEN:ACC|privacy_security|reject — 3 scenarios

- ACC-ORG-03827: Prevent delivery release when a credit breach blocks delivery.
- INT-202: Accountant cannot edit employment terms
- INT-203: Payroll officer cannot approve HR termination

## 466. UNPROVEN:ACC|filing|post_lock — 3 scenarios

- ACC-ORG-06066: Verify that a returned checklist item retains its original submission.
- ACC-ORG-14745: Verify that the corrected transaction retains its original submission reference.
- ACC-ORG-17046: Verify that the legal entity close status reflects incomplete branch submissions.

## 467. UNPROVEN:ACC|privacy_security|calculate — 3 scenarios

- ACC-ORG-08308: Verify allocation from one security cost centre to locations.
- ACC-ORG-08355: Verify allocation of security costs between locations with different operating hours.
- ACC-ORG-11257: Verify allocation of shared security expenses.

## 468. UNPROVEN:ACC|resilience|approve — 3 scenarios

- ACC-ORG-11550: Verify approval workflow recovery after service interruption.
- ACC-ORG-17987: Verify that concurrent close workflow updates do not overwrite each other's approved changes.
- INT-312: Network disconnect during approval

## 469. UNPROVEN:ACC|payroll_run|approve — 3 scenarios

- ACC-ORG-12311: Verify project labour costs reflect approved salary changes.
- INT-283: Agent applies unapproved salary change
- INT-314: Concurrent salary increase and payroll approval

## 470. UNPROVEN:OPS|employee_hr|post_lock — 3 scenarios

- OPS-032: Employee clocks in early
- OPS-033: Employee clocks out late
- OPS-034: Employee clocks in twice

## 471. UNPROVEN:OPS|org_structure|behaviour — 3 scenarios

- OPS-088: Travel between work locations
- OPS-105: Minimum staffing by department
- OPS-124: Multiple currencies and locations

## 472. UNPROVEN:HR|journal_gl|post_lock — 3 scenarios

- COMP-112: Correction is withdrawn before posting
- COMP-113: Correction is withdrawn after posting
- COMP-130: Payroll posting interrupted

## 473. UNPROVEN:ACC|integration|calculate — 3 scenarios

- INT-068: Employee has multiple cost allocations
- INT-070: Cost allocation totals below 100%
- INT-367: Cost allocation agreement

## 474. UNPROVEN:HR|currency_fx|report — 2 scenarios

- HR-ORG-716: Concurrent reconciliation and repair
- HR-ORG-3736: Architecture report currency independence

## 475. UNPROVEN:HR|currency_fx|reject — 2 scenarios

- HR-ORG-717: High-volume duplicate detection
- HR-ORG-3840: Requisition with an invalid currency

## 476. UNPROVEN:HR|close_period|behaviour — 2 scenarios

- HR-ORG-3087: Forecast across fiscal-year boundaries
- COMP-132: Accounting period is closed

## 477. UNPROVEN:HR|audit_trail|post_lock — 2 scenarios

- HR-ORG-4339: Reopening a case preserves history
- HR-ORG-7821: Reopened Case History

## 478. UNPROVEN:HR|integration|post_lock — 2 scenarios

- HR-ORG-7464: Clock synchronization discrepancy
- HR-ORG-7730: Full new-evidence reopening

## 479. UNPROVEN:HR|privacy_security|report — 2 scenarios

- HR-ORG-7819: Closure Summary Generation
- HR-ORG-7820: Closure Summary Access

## 480. UNPROVEN:HR|notification|report — 2 scenarios

- HR-ORG-9783: Record telephone call summary
- HR-ORG-9784: Correct telephone call summary

## 481. UNPROVEN:HR|time_leave|post_lock — 2 scenarios

- HR-ORG-10139: Holiday clock
- LIFE-054: Employee forgets to clock in

## 482. UNPROVEN:HR|fixed_asset|report — 2 scenarios

- HR-ORG-13975: Retention disposal completion
- HR-ORG-13976: Retention disposal failure

## 483. UNPROVEN:PAY|close_period|behaviour — 2 scenarios

- PAY-ORG-7913: Synchronise an accounting fiscal calendar; verify period mapping.
- PAY-ORG-7973: Generate a complete payroll accounting overview for one fiscal year; use correct accounting dates.

## 484. UNPROVEN:PAY|org_structure|report — 2 scenarios

- PAY-ORG-11076: Verify that payroll information is not exposed through department summaries.
- PAY-ORG-11077: Verify that payroll information is not exposed through branch summaries.

## 485. UNPROVEN:ACC|notification|reject — 2 scenarios

- ACC-ORG-00062: Reject an invalid accounting contact email format.
- ACC-ORG-06082: Verify that checklist reminders are not duplicated for the same scheduled event.

## 486. UNPROVEN:ACC|time_leave|reject — 2 scenarios

- ACC-ORG-00874: Reject holiday rate carry-forward when policy prohibits it.
- ACC-ORG-12607: Prevent invoice generation from unapproved timesheets.

## 487. UNPROVEN:ACC|filing|lifecycle — 2 scenarios

- ACC-ORG-00972: Edit an opening-balance draft before submission.
- ACC-ORG-11510: Verify resubmission after requested changes.

## 488. UNPROVEN:ACC|filing|behaviour — 2 scenarios

- ACC-ORG-00978: Revalidate corrected opening balances before resubmission.
- ACC-ORG-09043: Verify that the system supports a controlled grace period for late accounting submissions.

## 489. UNPROVEN:ACC|isolation|post_lock — 2 scenarios

- ACC-ORG-01250: Preserve transaction isolation during concurrent ledger postings.
- ACC-ORG-01256: Resume interrupted posting from a safe transaction boundary.

## 490. UNPROVEN:ACC|isolation|report — 2 scenarios

- ACC-ORG-01843: Carry forward balances across a fiscal-year boundary according to account type.
- ACC-ORG-06598: Verify that cut-off reports identify material transactions near the period boundary.

## 491. UNPROVEN:ACC|payroll_run|report — 2 scenarios

- ACC-ORG-04289: Update pending transactions when final settlement arrives.
- INT-091: Departmental salary cost report

## 492. UNPROVEN:ACC|employee_hr|reject — 2 scenarios

- ACC-ORG-06086: Verify that an inactive employee cannot receive a new close task assignment.
- ACC-ORG-12338: Prevent calculation using an invalid employee cost rate.

## 493. UNPROVEN:ACC|filing|reject — 2 scenarios

- ACC-ORG-09072: Verify that repeated submission of the same period-creation request does not create duplicate periods.
- ACC-ORG-12537: Verify amendment resubmission after rejection.

## 494. UNPROVEN:ACC|isolation|reject — 2 scenarios

- ACC-ORG-11022: Prevent cross-organization cost centre assignment.
- ACC-263: Agent cannot access another organisation

## 495. UNPROVEN:ACC|employee_hr|pay — 2 scenarios

- ACC-ORG-11927: Verify service costing with different employee pay rates.
- ACC-ORG-12330: Verify project labour costs for employees with multiple pay components.

## 496. UNPROVEN:ACC|payroll_run|calculate — 2 scenarios

- ACC-ORG-13374: Verify payroll dimension allocation for final settlement payroll.
- AP-110: Payment date differs from bank date

## 497. UNPROVEN:ACC|fixed_asset|pay — 2 scenarios

- ACC-ORG-18729: Verify that an insurance settlement can be linked to a disposal or loss event.
- ACC-ORG-18730: Verify that an insurance settlement is not recognised as an asset disposal without the appropriate accounting transaction.

## 498. UNPROVEN:OPS|permission|reject — 2 scenarios

- OPS-042: Unauthorized attendance correction
- OPS-093: Remote attendance from an unauthorized location

## 499. UNPROVEN:OPS|time_leave|calculate — 2 scenarios

- OPS-062: Overtime after weekly threshold
- OPS-135: Agent explains an overtime calculation

## 500. UNPROVEN:HR|payroll_inputs|reject — 2 scenarios

- COMP-051: Commission threshold exceeded
- COMP-076: Reimbursement exceeds policy limit

## 501. UNPROVEN:HR|payroll_run|pay — 2 scenarios

- COMP-120: Multiple final settlement components
- COMP-121: Final settlement corrected after payment

## 502. UNPROVEN:HR|payroll_run|calculate — 2 scenarios

- COMP-156: Compensation configuration changes during payroll calculation
- COMP-158: Payroll calculation interrupted and resumed

## 503. UNPROVEN:ACC|payroll_run|reject — 2 scenarios

- INT-141: Negative net pay
- INT-142: Zero net pay

## 504. UNPROVEN:ACC|integration|pay — 2 scenarios

- INT-268: Two entities pay one employee
- INT-365: Net-pay agreement

## 505. UNPROVEN:HR|ap_bill|lifecycle — 1 scenarios

- HR-ORG-2073: Supplier organizational relationship

## 506. UNPROVEN:HR|close_period|approve — 1 scenarios

- HR-ORG-2979: Handle funding across fiscal-year boundaries

## 507. UNPROVEN:HR|bank_payment|post_lock — 1 scenarios

- HR-ORG-3236: Reopen a recurring position exception

## 508. UNPROVEN:HR|payroll_run|reject — 1 scenarios

- HR-ORG-3837: Reject reversed salary range

## 509. UNPROVEN:HR|isolation|post_lock — 1 scenarios

- HR-ORG-4090: Application at exact closing boundary

## 510. UNPROVEN:HR|resilience|report — 1 scenarios

- HR-ORG-4460: Multiple concurrent employments are represented

## 511. UNPROVEN:HR|invoice_ar|post_lock — 1 scenarios

- HR-ORG-5143: Authorized correction of locked information

## 512. UNPROVEN:HR|privacy_security|pay — 1 scenarios

- HR-ORG-9215: Protect collective grievance participant privacy

## 513. UNPROVEN:HR|close_period|reject — 1 scenarios

- HR-ORG-9865: Prevent agent from closing sensitive cases

## 514. UNPROVEN:HR|payroll_inputs|post_lock — 1 scenarios

- HR-ORG-11596: Adjustment case reopening

## 515. UNPROVEN:HR|ap_bill|report — 1 scenarios

- HR-ORG-11671: Supplier relationship conflict

## 516. UNPROVEN:HR|agent_ai|post_lock — 1 scenarios

- HR-ORG-11969: AI case reopening proposal

## 517. UNPROVEN:HR|permission|post_lock — 1 scenarios

- HR-ORG-14171: Account unlock authorization

## 518. UNPROVEN:HR|integration|report — 1 scenarios

- HR-ORG-14394: Import validation summary

## 519. UNPROVEN:HR|notification|calculate — 1 scenarios

- HR-ORG-14638: Background job dead letter

## 520. UNPROVEN:PAY|filing|pay — 1 scenarios

- PAY-ORG-0513: Submit input to wrong pay group

## 521. UNPROVEN:PAY|agent_ai|calculate — 1 scenarios

- PAY-ORG-4848: Automated calculation attribution

## 522. UNPROVEN:PAY|notification|approve — 1 scenarios

- PAY-ORG-8568: Avoid repeated reminders after an approval is completed.

## 523. UNPROVEN:PAY|invoice_ar|behaviour — 1 scenarios

- PAY-ORG-11605: Verify that payroll personal data is isolated between separate customer accounts.

## 524. UNPROVEN:PAY|fixed_asset|lifecycle — 1 scenarios

- PAY-ORG-12969: Verify disposal of eligible records is recorded.

## 525. UNPROVEN:PAY|notification|lifecycle — 1 scenarios

- PAY-ORG-13111: Verify employee matching handles changed email addresses.

## 526. UNPROVEN:PAY|invoice_ar|reject — 1 scenarios

- PAY-ORG-16342: Verify that benefit invoice reconciliation rejects invalid input.

## 527. UNPROVEN:PAY|invoice_ar|approve — 1 scenarios

- PAY-ORG-16343: Verify that benefit invoice reconciliation requires authorized approval.

## 528. UNPROVEN:PAY|fixed_asset|post_lock — 1 scenarios

- PAY-ORG-18967: Record a historical record disposal action where permitted.

## 529. UNPROVEN:PAY|agent_ai|pay — 1 scenarios

- PAY-ORG-20374: Verify that a rehire does not automatically reset prior service history where continuity rules apply.

## 530. UNPROVEN:ACC|notification|lifecycle — 1 scenarios

- ACC-ORG-00061: Configure the entity's accounting contact email.

## 531. UNPROVEN:ACC|notification|post_lock — 1 scenarios

- ACC-ORG-14182: Verify that a task owner receives a due-date reminder.

## 532. UNPROVEN:ACC|audit_trail|report — 1 scenarios

- ACC-ORG-15157: Verify that historical issued statements retain their original mapping version.

## 533. UNPROVEN:OPS|permission|lifecycle — 1 scenarios

- OPS-010: Schedule change without authorization

## 534. UNPROVEN:OPS|org_structure|lifecycle — 1 scenarios

- OPS-012: Employee assigned to multiple locations on one day

## 535. UNPROVEN:OPS|time_leave|post_lock — 1 scenarios

- OPS-035: Employee clocks out without clocking in

## 536. UNPROVEN:OPS|general_other|post_lock — 1 scenarios

- OPS-039: Device clock is incorrect

## 537. UNPROVEN:OPS|recruitment_hr|lifecycle — 1 scenarios

- OPS-082: On-call responsibility transferred

## 538. UNPROVEN:OPS|tax_statutory|reject — 1 scenarios

- OPS-096: Shift exchange rejected

## 539. UNPROVEN:OPS|recruitment_hr|behaviour — 1 scenarios

- OPS-106: Workforce scheduling across multiple branches

## 540. UNPROVEN:OPS|bank_payment|report — 1 scenarios

- OPS-125: Accounting reconciliation of time-based payroll

## 541. UNPROVEN:OPS|agent_ai|approve — 1 scenarios

- OPS-137: Agent performs approved schedule changes

## 542. UNPROVEN:OPS|integration|behaviour — 1 scenarios

- OPS-144: System outage during payroll time export

## 543. UNPROVEN:HR|currency_fx|pay — 1 scenarios

- COMP-093: Exchange rate changes before payment

## 544. UNPROVEN:HR|time_leave|pay — 1 scenarios

- COMP-115: Unused leave settlement

## 545. UNPROVEN:HR|payroll_run|report — 1 scenarios

- COMP-123: Compensation components reconcile to gross pay

## 546. UNPROVEN:ACC|isolation|approve — 1 scenarios

- ACC-249: Agent approval boundary

## 547. UNPROVEN:ACC|agent_ai|report — 1 scenarios

- AG-026: Agent sends confidential statement

## 548. UNPROVEN:ACC|isolation|pay — 1 scenarios

- XAP-017: Different payment policies across organisations

## 549. UNPROVEN:ACC|privacy_security|report — 1 scenarios

- INT-206: Accountant views payroll summary

## 550. UNPROVEN:ACC|employee_hr|approve — 1 scenarios

- INT-223: Employee change with multiple approvals

