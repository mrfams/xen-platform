# Xeem Payroll — Complete Engineering & Implementation Specification

## 1. Objective

Implement a complete, production-grade, AI-native payroll capability within the existing Xeem application.

Xeem is an agentic ERP. Payroll is an existing organizational capability within Xeem, not a separate application, standalone product, or independent user experience.

The objective is to build a flexible payroll system that can accommodate organizations of different sizes, industries, countries, employment structures, compensation policies, and operational practices.

Do not build only for conventional monthly salaried employees. Support organizations and employment arrangements that may have requirements we have not anticipated.

The system must be extensible without requiring database redesign or rewriting the payroll engine whenever a new country, compensation component, employment category, or calculation method is introduced.

**Core principle:**

Xeem provides the capabilities. Countries determine legal obligations. Organizations determine their policies and operating practices. Employment agreements determine individual arrangements. Agents help operate the system within authorized permissions.

## 2. First: Inspect the Existing Xeem Codebase

Before implementing anything:

1. Inspect the complete existing application architecture.
2. Identify existing employee, organization, department, position, contract, accounting, attendance, leave, permissions, agent, approval, and workflow implementations.
3. Identify existing database tables, relationships, APIs, services, and reusable components.
4. Understand how Xeem's agentic interface works and how agents execute organizational actions.
5. Identify existing payroll functionality, if any.
6. Identify existing financial calculation, journal-entry, payment, and audit infrastructure.
7. Identify existing UI conventions and design systems.

Reuse and extend existing infrastructure wherever appropriate.

Do not duplicate existing capabilities or create parallel implementations of existing modules.

Do not introduce a second employee database, accounting system, permission system, or agent framework.

Do not redesign unrelated areas of Xeem.

After inspection, establish an implementation plan based on the actual codebase.

## 3. Architecture

Use the existing project architecture and technology choices.

The intended architecture is:

- Next.js for the existing application and UI.
- Go for payroll domain services and calculation engines, if consistent with the existing backend architecture.
- PostgreSQL for persistent data.
- Existing Xeem agent infrastructure for agentic interactions.
- Existing background-job infrastructure for scheduled and asynchronous operations.
- Existing object storage for supporting documents and generated files.

Do not introduce additional infrastructure without a demonstrated technical requirement.

Separate payroll domain logic from UI and agent orchestration.

Organize the implementation into cohesive domain components:

- Compensation management.
- Earnings and deductions.
- Employee employment records.
- Payroll inputs.
- Payroll calculations.
- Country compliance.
- Payroll processing.
- Payroll payments.
- Payroll reporting.
- Accounting integration.
- Payroll governance and audit.

These are architectural boundaries, not instructions to create separate products or necessarily separate microservices.

## 4. Flexible Compensation System

Build a reusable compensation component system.

Do not hardcode a fixed list of allowances, benefits, or earnings into employee database columns.

Provide a useful initial library of common components, while allowing organizations to create entirely new components.

### Initial component library

**Earnings and allowances:**

- Basic salary.
- Housing allowance.
- Transport allowance.
- Meal allowance.
- Communication allowance.
- Medical allowance.
- Education allowance.
- Utility allowance.
- Hardship allowance.
- Shift allowance.
- Night allowance.
- Overtime.
- Weekend pay.
- Public holiday pay.
- Commission.
- Performance bonus.
- Annual bonus.
- Thirteenth-month pay.
- Gratuity.
- Tips and service charges.
- Benefits in kind.
- Reimbursements.
- Other organization-defined earnings.

**Deductions:**

- Income tax.
- Employee social security.
- Employee pension.
- Health insurance.
- Insurance premiums.
- Union dues.
- Loan repayments.
- Salary advance recovery.
- Court-ordered deductions.
- Voluntary savings.
- Other statutory and organization-defined deductions.

**Employer-funded contributions and benefits:**

- Employer social security.
- Employer pension.
- Employer health insurance.
- Workers' compensation.
- Employer insurance.
- Retirement benefits.
- Statutory levies.
- Other employer-funded benefits.

### Component configuration

Each component should support:

- Unique identifier and organization ownership.
- Name, description and category.
- Fixed amount.
- Percentage calculation.
- Formula-based calculation.
- Hourly or daily calculation.
- Usage-based calculation.
- Attendance-based calculation.
- Quantity-based calculation.
- Recurring or one-time payments.
- Eligibility conditions.
- Effective dates.
- Currency.
- Minimum and maximum limits.
- Frequency.
- Priority and calculation order.
- Applicable employee groups.
- Optional or mandatory assignment.
- Tax and contribution classifications.
- Accounting mapping.
- Approval requirements where applicable.

Support component dependencies, such as transport allowance calculated as a percentage of basic salary.

Support components whose values change over time.

Support components that depend on attendance, shifts, performance, sales, approved expenses, or other Xeem records.

### Important flexibility requirement

An organization must be able to create a compensation component that Xeem's original developers never anticipated.

For example, an organization may have a location-specific allowance, an unusual industry benefit, or a contractual payment unique to its operations.

Do not require a developer to modify the database schema whenever an organization creates a new component.

However, never allow an organization to bypass statutory tax treatment simply by labeling a component as tax-exempt.

Legal treatment must be determined by the applicable compliance rules.

## 5. Compensation Structures and Assignments

Organizations must be able to create reusable compensation structures.

Examples:

- Administrative staff: basic salary, housing and transport.
- Sales employees: basic salary, commission and transport.
- Hospital employees: basic salary, shift allowances and overtime.
- Executives: basic salary, housing, vehicle benefits and annual bonuses.

Allow structures to be assigned to:

- Individual employees.
- Employment records.
- Departments.
- Positions.
- Grades and salary bands.
- Locations.
- Employee categories.
- Other organization-defined groups.

Support individual overrides with appropriate authorization, effective dates, and audit history.

An employee must not be forced to have every available component.

Unassigned optional components must not affect payroll.

Allow multiple compensation structures to coexist within one organization.

## 6. Employee and Employment Model

Distinguish between a person and their employment relationships.

A person may have multiple employment records within the same organization.

For example:

- A full-time employee in one department.
- A part-time lecturer in another.
- A separate consulting engagement.

Each employment relationship must support:

- Employment identifier.
- Contract and employment classification.
- Position and department.
- Work location.
- Employment start and end dates.
- Salary structure.
- Compensation assignments.
- Working schedule.
- Pay frequency.
- Currency.
- Applicable jurisdiction.
- Tax classification.
- Applicable exemptions.
- Employment status.
- Effective-dated changes.

Maintain a unified person identity without forcing all employment relationships into one payroll arrangement.

Support permanent, temporary, fixed-term, part-time, casual, hourly, daily, weekly, seasonal, contract-based, and other employment classifications.

Do not assume this list is exhaustive.

Allow additional classifications where organizations or legal systems require them.

## 7. Employee Eligibility and Legal Classification

The payroll engine must not determine legal treatment based on nationality alone.

Build an extensible employee classification and eligibility system.

Potential employee attributes include:

- Nationality, including multiple nationalities.
- Tax residency.
- Immigration and residency status.
- Work location.
- Employment location.
- Employment type.
- Contract type.
- Employee category.
- Age, where legally relevant.
- Disability status, where legally relevant and lawfully processed.
- Industry classification.
- Tax classification.
- Applicable exemptions.
- Other jurisdiction-specific attributes.

Support organization-defined attributes and jurisdiction-specific attributes without requiring changes to the central employee schema for every new legal concept.

Use effective-dated records where changes affect historical or future payroll calculations.

Avoid collecting sensitive personal information unless there is a legitimate, documented requirement.

## 8. Payroll Inputs

Payroll should integrate with Xeem's existing HR, attendance, leave, compensation, and other relevant capabilities.

However, attendance must not be mandatory for every organization.

Support several sources of payroll inputs:

- Employee compensation records.
- Attendance records.
- Working schedules.
- Overtime records.
- Approved leave.
- Unpaid absences.
- Shift records.
- Commissions.
- Bonuses.
- Approved expenses.
- Salary adjustments.
- Loans and advances.
- External integrations.
- Authorized manual entries.
- Agent-prepared records requiring appropriate approval.

Every input must retain its source, relevant period, approval status, and audit history.

The calculation engine should consume normalized, validated payroll inputs regardless of their original source.

Support organizations that:

- Use attendance and time tracking.
- Use fixed monthly salaries without attendance integration.
- Pay employees hourly or daily.
- Calculate compensation using sales or output.
- Use external attendance systems.
- Supply approved payroll inputs manually.

## 9. Working Time, Attendance and Leave

Support:

- Fixed schedules.
- Flexible working hours.
- Rotating shifts.
- Split shifts.
- Night shifts.
- On-call schedules.
- Multiple shifts.
- Part-time schedules.
- Hourly and daily work.
- Overtime.
- Weekend work.
- Public holiday work.
- Late arrivals.
- Early departures.
- Absences.
- Attendance corrections.

Support different working arrangements for different employees, departments, locations, and employment relationships.

Integrate with Xeem's existing leave capabilities.

Support annual leave, sick leave, maternity leave, paternity leave, parental leave, unpaid leave, compassionate leave, study leave, special leave, and other configurable leave categories.

Support leave accruals, balances, carryovers, encashments, partial-day leave, and applicable statutory requirements.

Never assume all countries or organizations have identical leave policies.

## 10. Country Compliance Engine

Build a reusable country and jurisdiction compliance system.

The user experience should be simple: an organization selects its applicable country and jurisdiction, provides the required organizational and employee information, and Xeem loads the appropriate compliance configuration.

Users should not have to research and manually configure every tax bracket and statutory contribution themselves.

### Compliance hierarchy

Support:

1. National legislation.
2. State, provincial, regional, and municipal legislation where applicable.
3. Organization policies.
4. Individual employment agreements and arrangements.

These layers must interact according to legal precedence.

Organization policies and employment agreements cannot override mandatory legal obligations.

### Compliance configuration

Support:

- Income tax.
- Progressive tax brackets.
- Flat-rate taxation.
- Tax credits.
- Tax allowances.
- Taxable benefits.
- Social security.
- Employer contributions.
- Employee contributions.
- Pension.
- Health insurance.
- Workers' compensation.
- Statutory levies.
- Contribution thresholds.
- Minimum and maximum contribution bases.
- Annual and monthly limits.
- Exemptions.
- Tax residency distinctions.
- Nationality-based distinctions where legislation explicitly requires them.
- Employment-category distinctions.
- Industry-specific obligations.
- Reporting requirements.
- Filing deadlines.
- Other statutory obligations.

Do not assume that every jurisdiction has every obligation.

Do not assume that two countries use the same terminology or calculation methods.

### Rules engine

Store legal rules as structured, versioned data rather than scattering country-specific calculations throughout Go code.

Support:

- Eligibility conditions.
- AND/OR condition groups.
- Nested conditions.
- Comparison operators.
- Thresholds.
- Ranges.
- Progressive brackets.
- Fixed amounts.
- Percentage calculations.
- Capped percentages.
- Minimum contributions.
- Maximum contributions.
- Formula-based calculations.
- Tax credits.
- Exemptions.
- Calculation bases.
- Component inclusion and exclusion.
- Effective dates.
- Priority and precedence.
- Employer versus employee responsibility.
- Currency.
- Rounding rules.
- Annual and cumulative calculations.

Use a controlled calculation-method registry implemented in Go.

Never execute arbitrary code, SQL, or unrestricted expressions stored in the database.

Use a safe, validated expression language if more advanced formulas are necessary.

### Country packages

Each compliance package must have:

- Country and jurisdiction identifiers.
- Package version.
- Effective date.
- Expiration date where applicable.
- Publication status.
- Legal source references.
- Verification status.
- Approval records.
- Regression tests.

Never overwrite historical published packages.

A payroll run must retain the exact compliance package and rule versions used.

### Legislative updates

Use agents to monitor official government sources and detect potential legislative changes.

Agents may:

- Research new legislation.
- Compare existing and proposed rules.
- Identify affected calculations.
- Prepare rule updates.
- Generate test cases.
- Notify authorized reviewers.

Agents must not silently publish unverified legal changes or alter historical payroll results.

Require appropriate human verification and approval before publishing consequential compliance changes.

Clearly distinguish verified, unverified, outdated, and unsupported jurisdictions.

Never pretend that Xeem supports a country completely when its legal requirements have not been verified.

## 11. Payroll Calculation Engine

Implement the calculation engine in Go, following the existing backend architecture.

Use decimal arithmetic for all financial calculations. Do not use float64 for monetary values.

Support:

- Gross earnings.
- Taxable earnings.
- Pensionable earnings.
- Contribution bases.
- Employer contributions.
- Employee deductions.
- Progressive taxes.
- Cumulative year-to-date calculations.
- Tax credits.
- Thresholds.
- Caps and floors.
- Proration.
- Rounding.
- Multiple currencies.
- Retroactive adjustments.
- Final settlements.

### Calculation methods

Create reusable calculation methods for:

- Fixed amount.
- Flat percentage.
- Progressive percentage.
- Tiered calculations.
- Capped percentage.
- Minimum contribution.
- Maximum contribution.
- Threshold-based calculations.
- Formula-based calculations.
- Quantity-based calculations.
- Hourly calculations.
- Daily calculations.
- Attendance-based calculations.
- Component-dependent calculations.

The engine must support new calculation methods through controlled code extensions without changing the database schema for every new rule.

### Calculation order

Define an explicit and configurable dependency-aware calculation sequence.

A typical calculation may involve:

1. Collect approved earnings.
2. Calculate attendance-dependent earnings.
3. Calculate overtime and bonuses.
4. Calculate gross earnings.
5. Determine taxable earnings.
6. Determine pensionable and other contribution bases.
7. Calculate statutory employee deductions.
8. Calculate employer contributions.
9. Calculate voluntary deductions.
10. Apply applicable limits and priorities.
11. Calculate net pay.
12. Calculate total employer cost.
13. Produce a complete calculation breakdown.

Do not assume this sequence is universally correct for every jurisdiction. Allow country rules to define required calculation dependencies and ordering.

Progressive tax brackets must be calculated marginally.

Handle rounding at legally appropriate stages, not arbitrarily throughout intermediate calculations.

## 12. Payroll Lifecycle

Support the complete payroll lifecycle:

- Payroll periods.
- Payroll groups.
- Payroll calendars.
- Payroll preparation.
- Input collection.
- Input validation.
- Calculation.
- Exception detection.
- Review.
- Approval.
- Finalization.
- Payment preparation.
- Payment execution.
- Accounting posting.
- Statutory reporting.
- Reconciliation.
- Historical records.

Support monthly, weekly, biweekly, semimonthly, daily, and custom pay frequencies.

Allow different payroll groups and schedules within one organization.

Support off-cycle payroll, advances, corrections, reversals, supplementary payments, and final settlements.

Prevent duplicate processing and duplicate payments through idempotency and appropriate state transitions.

## 13. Payroll Scenarios

Explicitly implement and test:

- New employee joining halfway through a period.
- Employee termination halfway through a period.
- Salary increase.
- Retroactive salary increase.
- Promotion.
- Department transfer.
- Location transfer.
- Change in employment type.
- Change in tax residency.
- Change in nationality where legally relevant.
- Unpaid leave.
- Paid leave.
- Sick leave.
- Overtime.
- Multiple employments.
- Multiple compensation structures.
- Multiple payroll groups.
- Multiple currencies.
- Negative net pay.
- Insufficient earnings for deductions.
- Failed employee payment.
- Payroll correction.
- Payroll reversal.
- Retirement.
- Death-related final settlements where applicable.
- Statutory rule changes.
- Recalculation of historical payroll.

Preserve historical records and never silently rewrite approved payroll.

## 14. Payroll Governance and Agent Autonomy

Integrate with Xeem's existing agentic architecture.

Agents should be able to:

- Gather payroll inputs.
- Identify missing employee information.
- Prepare payroll.
- Calculate payroll.
- Explain calculations.
- Detect unusual changes.
- Identify compliance exceptions.
- Prepare reports.
- Generate payslips.
- Prepare payment batches.
- Reconcile payment results.
- Monitor upcoming obligations.
- Suggest corrections.
- Prepare statutory filings.

Implement permission-based autonomy.

Organizations should be able to configure:

- Which agents can prepare payroll.
- Which agents can modify payroll inputs.
- Which agents can approve specific operations.
- Which agents can execute payments.
- Which operations require human approval.
- Approval thresholds.
- Multi-level approvals.
- Separation of duties.

An agent must never gain permissions simply because it can perform an action.

Approval, finalization, payment, and reversal must be controlled, auditable operations.

An agent must not silently alter finalized payroll.

## 15. Payments

Support payment preparation and tracking through Xeem's existing payment infrastructure where available.

Support:

- Bank transfers.
- Mobile money.
- Cash.
- Cheques.
- Payment batches.
- Multiple payment currencies.
- Multiple employee bank accounts where permitted.
- Partial payments.
- Failed payments.
- Reconciliation.
- Payment confirmations.

Use provider integrations through controlled interfaces.

Do not assume every payment method is available in every country.

Maintain payment status and references for every employee payment.

## 16. Payslips and Employee Access

Generate clear, detailed payslips.

Include:

- Employee and employment details.
- Pay period.
- Basic salary.
- Individual earnings.
- Allowances.
- Bonuses.
- Overtime.
- Deductions.
- Tax.
- Employee contributions.
- Employer contributions where appropriate.
- Gross pay.
- Net pay.
- Payment information.
- Year-to-date summaries.

Provide historical payslip access through Xeem's existing employee experience.

Support organization-specific payslip layouts and legally required disclosures.

## 17. Accounting Integration

Integrate directly with Xeem's existing accounting system.

Do not create a separate accounting ledger.

Support:

- Salary expenses.
- Allowance expenses.
- Bonus expenses.
- Employer contribution expenses.
- Employee deduction liabilities.
- Tax liabilities.
- Pension liabilities.
- Salary payable.
- Payment reconciliation.
- Department allocation.
- Project allocation.
- Cost-center allocation.
- Accruals and provisions.
- Payroll reversals.

Generate balanced journal entries after the appropriate payroll approval and finalization stages.

Prevent duplicate journal posting.

Maintain references linking payroll runs, journal entries, liabilities, and payments.

Support reconciliation between payroll calculations, payment transactions, and accounting records.

## 18. Reporting and Analytics

Support:

- Payroll cost by department.
- Payroll cost by location.
- Payroll cost by employee category.
- Gross and net payroll.
- Employer contribution totals.
- Tax liabilities.
- Pension liabilities.
- Overtime costs.
- Allowance breakdowns.
- Salary distribution.
- Headcount.
- Payroll trends.
- Budget versus actual payroll.
- Year-to-date summaries.
- Historical comparisons.
- Statutory reports.
- Filing calendars.
- Outstanding obligations.

Reports must respect organization permissions and data access restrictions.

## 19. Database Requirements

Design a normalized PostgreSQL schema that supports the entire domain.

Expected conceptual entities include:

- Compensation components.
- Compensation structures.
- Compensation assignments.
- Compensation component assignments.
- Earnings.
- Deductions.
- Benefits.
- Employee employment relationships.
- Employment history.
- Payroll input records.
- Payroll periods.
- Payroll groups.
- Payroll runs.
- Payroll calculations.
- Calculation line items.
- Calculation snapshots.
- Countries.
- Jurisdictions.
- Compliance packages.
- Payroll rules.
- Rule conditions.
- Rule brackets.
- Rule versions.
- Legal sources.
- Rule approvals.
- Payment batches.
- Employee payments.
- Accounting mappings.
- Payroll reports.
- Filing obligations.
- Approval records.
- Audit events.

These are conceptual entities, not a requirement to duplicate existing tables.

Inspect the existing database before deciding which entities should be reused, extended, or created.

Use:

- UUID identifiers consistent with the existing application.
- Foreign keys.
- Appropriate unique constraints.
- Decimal monetary fields.
- Effective-dated records.
- Organization-level data isolation.
- Indexes for common queries.
- Transactional operations.
- Referential integrity.

Avoid putting the entire payroll model into JSONB.

Use relational columns for core business relationships and structured JSONB for genuinely extensible attributes and rule conditions.

Design migrations carefully and preserve existing data.

## 20. Go Implementation Requirements

Build clear, testable domain packages.

Suggested logical organization:

- compensation
- employment
- inputs
- eligibility
- compliance
- rules
- calculations
- payroll
- approvals
- payments
- accounting
- reporting
- audit

Keep domain calculations independent of HTTP handlers, database access, and agent orchestration.

Define explicit interfaces for:

- Loading applicable rules.
- Resolving employee eligibility.
- Resolving calculation bases.
- Evaluating calculation methods.
- Resolving dependencies.
- Calculating earnings.
- Calculating deductions.
- Calculating employer contributions.
- Producing calculation results.

Return explainable calculation results containing:

- Applied rule identifiers.
- Rule versions.
- Input references.
- Calculation bases.
- Rates.
- Thresholds.
- Intermediate amounts.
- Rounding decisions.
- Final amounts.
- Excluded rules and reasons where useful.

Use deterministic calculations so the same inputs and rule versions produce the same results.

## 21. Auditability, Security and Accuracy

Payroll contains highly sensitive organizational and employee information.

Implement:

- Strict organization isolation.
- Role-based and permission-based access.
- Field-level restrictions where appropriate.
- Encryption of sensitive information.
- Secure handling of bank details.
- Audit trails.
- Approval history.
- Immutable finalized payroll snapshots.
- Idempotent operations.
- Transactional posting.
- Secure agent permissions.
- Protection against unauthorized data access.
- Appropriate retention and deletion policies.

Every finalized payroll calculation must be reproducible using its original inputs, calculation engine version, and compliance rule versions.

Never silently modify historical results.

## 22. Testing Requirements

Testing is essential.

Implement:

- Unit tests for every calculation method.
- Eligibility evaluator tests.
- Progressive tax tests.
- Threshold and cap tests.
- Rounding tests.
- Compensation component tests.
- Multiple-employment tests.
- Multiple-country tests.
- Effective-date tests.
- Retroactive adjustment tests.
- Integration tests.
- Database migration tests.
- Accounting reconciliation tests.
- Payment idempotency tests.
- Permission and approval tests.
- Historical reproducibility tests.
- Regression tests for every published country package.

Use independently verified legal examples for country-specific tests.

Never invent tax rates or legal obligations and present them as real.

## 23. Implementation Process

Do not attempt to implement the entire system in one uncontrolled pass.

First produce:

1. Existing architecture assessment.
2. Reuse-versus-new implementation map.
3. Domain model.
4. PostgreSQL schema proposal.
5. Go package architecture.
6. Calculation and eligibility interfaces.
7. API integration plan.
8. Existing Xeem UI integration plan.
9. Agent integration and permission plan.
10. Testing strategy.
11. Phased implementation plan.

Then implement in coherent, testable phases.

Suggested phases:

**Phase 1:** Compensation components, structures, employment relationships and assignments.

**Phase 2:** Payroll input normalization and calculation engine.

**Phase 3:** Country compliance packages, eligibility evaluation and rule execution.

**Phase 4:** Payroll processing, review, approvals and finalization.

**Phase 5:** Accounting integration and payment workflows.

**Phase 6:** Payslips, employee access, reports and statutory reporting.

**Phase 7:** Agentic payroll operations, monitoring and legislative update workflows.

Do not create mock implementations that appear production-ready.

Clearly identify incomplete capabilities and unsupported jurisdictions.

## 24. Definition of Done

Payroll is not complete simply because it can calculate a monthly salary.

It must demonstrate that:

- Organizations can create compensation components we did not originally anticipate.
- Employees can have different compensation packages.
- Multiple employment relationships work correctly.
- Different payroll frequencies coexist.
- Attendance can be integrated or omitted.
- Different countries can have fundamentally different legal rules.
- Employee eligibility is evaluated correctly.
- Legal changes can be versioned without corrupting history.
- Payroll calculations are explainable and reproducible.
- Agents can operate within configurable permissions.
- Humans can review and approve consequential actions.
- Payments and accounting entries reconcile.
- Historical payroll remains auditable.
- The system passes comprehensive automated tests.

**Final product requirement:**

Xeem must not impose one universal definition of employment, compensation, payroll, or organizational policy.

It must provide a flexible, extensible operating system for payroll that can represent different ways organizations compensate people and different ways jurisdictions regulate employment.

Do not optimize exclusively for today's known requirements. Build a sound domain architecture that can accommodate tomorrow's requirements without turning every new situation into a special-case rewrite.

Most importantly, deliver this as a native capability of Xeem's existing agentic ERP, using its existing interface, organizational context, permissions, agents, accounting, and infrastructure.