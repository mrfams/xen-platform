# XEEM — HUMAN RESOURCES (HR) IMPLEMENTATION SPECIFICATION

## 1. Mission

Build a comprehensive, flexible, production-grade Human Resources capability inside Xeem.

Xeem is an agentic ERP system. HR must not become a collection of disconnected forms, dashboards or rigid workflows. It must give organizations the ability to manage their workforce in the way their organization actually operates.

The system must accommodate companies, hospitals, universities, government agencies, NGOs, schools, small businesses and organizations with structures or practices that may not have been anticipated during development.

**Core principle: Xeem must adapt to the organization. The organization should not have to adapt to Xeem.**

Templates and standard HR practices may be provided as starting points, but they must never limit what an organization can configure.

HR must work natively with Xeem's agent, payroll, accounting, permissions, documents, workflows and other existing capabilities.

## 2. First: Inspect the Existing Xeem System

Before implementation:

1. Inspect the complete existing codebase and architecture.
2. Identify existing people, users, organizations, employees, roles, permissions, teams, departments, workflows, documents, notifications, audit logs and agent capabilities.
3. Identify existing payroll, compensation, attendance, leave and accounting functionality.
4. Understand existing database models, APIs, services, background jobs and UI patterns.
5. Identify what can be reused, extended or improved.
6. Identify missing capabilities and architectural conflicts.
7. Produce a concise implementation assessment before making major changes.

Do not create duplicate systems where functionality already exists.

Do not introduce a second employee database, permissions system, workflow engine, document system or accounting system.

HR must integrate with existing Xeem capabilities.

Follow the existing technology choices where they are sound. Do not introduce unnecessary infrastructure or replace working architecture without a clear reason.

## 3. Foundational Workforce Model

This is the most important architectural decision.

Do not treat a person, employee, employment, job, position and contract as the same thing.

Model them separately.

### 3.1 Person

A central record representing an individual.

It may contain:

- Full name and preferred name.
- Contact information.
- Addresses and locations.
- Emergency contacts.
- Identification documents.
- Nationality and residency information where relevant.
- Education and qualifications.
- Skills and competencies.
- Certifications and licences.
- Work history.
- Relevant personal documents.
- Custom attributes.

Not every field should be mandatory. Organizations must be able to configure fields, validation, visibility and access.

Sensitive information must have strict access controls.

### 3.2 Employment relationship

A person may have one or multiple employment relationships with the same organization.

Each employment relationship must have its own:

- Employment identifier.
- Employment status.
- Start and end dates.
- Employment classification.
- Legal employer.
- Work location and jurisdiction.
- Contract relationship.
- Compensation arrangement.
- Working arrangement.
- Reporting relationships.
- Probation conditions.
- Relevant policies and benefits.

For example, one person may work as a lecturer and separately hold a part-time administrative position at the same university.

These must be independently manageable without creating duplicate person records.

### 3.3 Organizational assignments

An employment relationship may have one or more organizational assignments.

Support:

- Departments.
- Teams.
- Positions.
- Job titles.
- Grades and levels.
- Locations.
- Cost centres.
- Projects or other organizational units.
- Reporting relationships.
- Multiple managers.
- Matrix reporting.
- Temporary assignments.
- Acting appointments.
- Transfers and restructures.

Do not force every organization into one department → team → employee hierarchy.

Organizations must be able to define their own organizational dimensions and relationships.

### 3.4 Positions and jobs

Support reusable positions and job definitions, including:

- Job title.
- Description.
- Responsibilities.
- Required skills.
- Qualifications.
- Grade or level.
- Department or organizational assignment.
- Reporting relationships.
- Position status.
- Headcount allocation.
- Employment requirements.

Allow multiple employees to occupy a position where appropriate, and allow positions to exist before they are filled.

### 3.5 Contracts and agreements

Contracts must be separate from the person and employment record.

Support:

- Permanent contracts.
- Fixed-term contracts.
- Temporary contracts.
- Part-time contracts.
- Casual employment.
- Seasonal employment.
- Apprenticeships.
- Internships.
- Consultancy and contractor agreements.
- Custom employment classifications.

Allow organizations to create their own classifications.

Support contract templates, document generation, signatures through available integrations, amendments, renewals, extensions, expiry tracking and termination.

All changes must preserve historical versions and effective dates.

### 3.6 Working arrangements

Working arrangements must be independently configurable.

Support:

- Fixed schedules.
- Flexible working hours.
- Rotating shifts.
- Split shifts.
- Night shifts.
- On-call work.
- Part-time schedules.
- Hourly and daily arrangements.
- Weekly schedules.
- Remote work.
- Hybrid work.
- Multiple locations.
- Custom arrangements.

Do not assume all employees work Monday to Friday or follow the same schedule.

## 4. HR Modules and Capabilities

### 4.1 People Management

Provide a complete person and workforce record.

Capabilities:

- Create and manage people.
- Search, filter and organize records.
- Employee profiles.
- Employment history.
- Organizational assignments.
- Documents and attachments.
- Qualifications and certifications.
- Skills and competencies.
- Emergency contacts.
- Custom fields and sections.
- Configurable validation.
- Profile visibility and permissions.
- Duplicate detection and record merging.
- Bulk import and export.
- Historical changes.

The profile should provide a coherent view of the person without exposing information the current user is not authorized to see.

### 4.2 Recruitment and Hiring

Support the complete recruitment process.

Capabilities:

- Workforce requests.
- Vacancy creation.
- Job descriptions.
- Recruitment planning.
- Candidate profiles.
- CVs and supporting documents.
- Applications.
- Candidate stages.
- Interview scheduling.
- Interview feedback.
- Assessments.
- Reference checks.
- Candidate comparisons.
- Offer preparation.
- Offer approvals.
- Offer acceptance or rejection.
- Candidate communication.
- Conversion of successful candidates into people and employment records.

Recruitment workflows must be configurable.

Agents may help write job descriptions, organize applications, schedule interviews and summarize candidate information.

Hiring decisions must remain under authorized human oversight. Do not build discriminatory candidate screening or automated decisions based on protected characteristics.

### 4.3 Employment Administration

Manage the full employment lifecycle.

Capabilities:

- Employment creation.
- Contract management.
- Probation tracking.
- Contract renewals.
- Contract amendments.
- Promotions.
- Transfers.
- Changes in responsibilities.
- Changes in managers.
- Changes in working arrangements.
- Changes in employment classification.
- Salary and compensation changes.
- Suspensions where legally applicable.
- Employment expiry.
- Employment status management.

Every change must support effective dates, authorization, history and auditability.

A historical record must not be silently overwritten when an employee's circumstances change.

### 4.4 Organizational Management

Allow organizations to define and manage their own workforce structure.

Capabilities:

- Departments and teams.
- Positions and job families.
- Grades and levels.
- Locations and branches.
- Reporting structures.
- Matrix organizations.
- Multiple managers.
- Temporary assignments.
- Organizational restructuring.
- Position vacancies.
- Headcount allocation.
- Cost-centre relationships.
- Organizational charts and reports.

The structure must be flexible enough for organizations that do not use conventional departments or reporting hierarchies.

### 4.5 Compensation and Benefits Integration

HR must connect directly to Xeem Payroll.

Do not build a duplicate payroll or compensation calculation engine.

HR should manage the employment information that payroll needs, including:

- Salary and compensation assignments.
- Compensation changes.
- Allowance eligibility.
- Benefit eligibility.
- Employment-specific compensation arrangements.
- Effective dates.
- Compensation approvals.
- Supporting documents.

Payroll remains responsible for payroll calculations, deductions, contributions, payslips and payment processing.

HR must be able to coordinate with payroll when employment information changes.

### 4.6 Time, Attendance and Scheduling

Support different ways of recording and managing working time.

Capabilities:

- Attendance records.
- Clock-in and clock-out where required.
- Timesheets.
- Manual attendance entry.
- Attendance device integrations.
- External system integrations.
- Shift scheduling.
- Rotating schedules.
- Split shifts.
- Night shifts.
- On-call schedules.
- Flexible working arrangements.
- Overtime records.
- Late arrivals and absences.
- Attendance corrections.
- Manager approvals.
- Attendance reports.

Attendance must not be mandatory for every employee.

For example, a salaried employee may not need daily clock-in records, while an hourly employee may require detailed timesheets.

Connect approved attendance and working-time information to payroll.

### 4.7 Leave and Absence Management

Support standard and custom leave types.

Examples:

- Annual leave.
- Sick leave.
- Maternity leave.
- Paternity leave.
- Parental leave.
- Compassionate leave.
- Study leave.
- Unpaid leave.
- Public holidays.
- Special leave.
- Organization-specific leave types.

Organizations must configure:

- Eligibility.
- Accrual methods.
- Entitlement.
- Carryover rules.
- Expiry.
- Maximum balances.
- Waiting periods.
- Approval requirements.
- Supporting documentation.
- Payroll treatment.
- Applicable employee groups.
- Jurisdiction-specific rules.

Support leave requests, approvals, balances, calendars, cancellations, adjustments and historical records.

Legal requirements must take precedence over conflicting organization policies.

### 4.8 Performance Management

Support configurable performance processes.

Capabilities:

- Individual goals.
- Team goals.
- Organizational goals.
- KPIs and measurable targets.
- Performance review cycles.
- Self-assessments.
- Manager assessments.
- Peer feedback.
- Continuous feedback.
- Probation reviews.
- Performance history.
- Development recommendations.
- Promotion recommendations.
- Performance improvement plans.

Organizations must be able to create their own evaluation criteria, review cycles, scoring methods and approval processes.

Do not impose one universal performance framework.

### 4.9 Learning and Development

Manage employee development.

Capabilities:

- Skills profiles.
- Competency frameworks.
- Training requirements.
- Courses and learning materials.
- Training sessions.
- Course attendance.
- Assessments.
- Certifications.
- Licence tracking.
- Expiry reminders.
- Development plans.
- Training budgets.
- Learning progress.
- Required training by role or assignment.

Support external learning systems through integrations where available.

### 4.10 Employee Relations and HR Cases

Provide secure management of sensitive workforce matters.

Support:

- Grievances.
- Complaints.
- Disciplinary cases.
- Workplace investigations.
- Workplace incidents.
- Conflict resolution.
- Warnings.
- Appeals.
- Case documentation.
- Follow-up actions.
- Case closure.

Access must be restricted to specifically authorized users.

Case information must not become generally visible through ordinary employee profiles, reports or agent searches.

Maintain detailed audit trails for access and changes to sensitive cases.

### 4.11 Workforce Planning

Help organizations understand and plan their workforce.

Capabilities:

- Current headcount.
- Planned headcount.
- Vacant positions.
- Staffing requirements.
- Workforce capacity.
- Skills shortages.
- Upcoming retirements.
- Contract expirations.
- Workforce costs.
- Recruitment needs.
- Organizational changes.
- Future staffing scenarios.

Allow agents to identify potential problems and prepare recommendations using authorized organizational information.

### 4.12 Onboarding

Support complete onboarding processes.

When a candidate becomes an employee, Xeem should coordinate the required work.

Possible tasks:

- Create or complete the person record.
- Create the employment relationship.
- Prepare the contract.
- Collect required documents.
- Obtain approvals and signatures.
- Assign a position and reporting relationships.
- Configure working arrangements.
- Coordinate payroll setup.
- Assign equipment and access requests.
- Schedule required training.
- Assign policies for acknowledgment.
- Prepare an onboarding plan.
- Track outstanding tasks.

Onboarding must be configurable by organization, role, location, employment classification and other relevant conditions.

### 4.13 Offboarding and Separation

Support:

- Resignation.
- Termination.
- Retirement.
- Contract expiry.
- Mutual separation.
- Death-related administrative processes.
- Other organization-defined separation reasons.

Coordinate:

- Required approvals.
- Notice periods.
- Exit interviews.
- Handover.
- Return of equipment.
- Access revocation requests.
- Outstanding leave.
- Final compensation information.
- Payroll final settlement.
- Required documents.
- Historical record preservation.

Do not automatically revoke access or execute consequential actions without the required permissions and approvals.

## 5. Policy and Organizational Knowledge

HR must understand how the organization operates.

Organizations must be able to define policies and procedures covering areas such as:

- Recruitment.
- Hiring approvals.
- Probation.
- Working hours.
- Leave.
- Attendance.
- Performance reviews.
- Promotions.
- Transfers.
- Disciplinary procedures.
- Onboarding.
- Offboarding.
- Benefits.
- Employee responsibilities.

Policies must support:

- Versioning.
- Effective dates.
- Applicability conditions.
- Approval.
- Review dates.
- Acknowledgment.
- Historical versions.
- Supporting documents.

A policy may apply to everyone or only to certain locations, employment classifications, positions or other configurable conditions.

Xeem agents must use the applicable policy version when preparing or executing HR work.

Policies cannot override applicable law.

## 6. Configurability and Extensibility

This is a core requirement, not an optional feature.

Xeem must support organizational practices that developers did not explicitly anticipate.

Organizations should be able to configure:

- Custom employee attributes.
- Custom employment classifications.
- Custom organizational structures.
- Custom position types.
- Custom contract types.
- Custom leave types.
- Custom HR records.
- Custom workflows.
- Custom approval chains.
- Custom forms and documents.
- Custom eligibility conditions.
- Custom policy rules.
- Custom notifications.
- Custom reporting dimensions.

The platform must provide reusable configuration primitives rather than implementing every new organizational requirement as a separate hardcoded feature.

Where a requirement cannot be represented by existing configuration capabilities, the system should support a controlled extension mechanism.

Configuration must not bypass permissions, legal requirements, validation, auditability or data integrity.

## 7. Country and Legal Flexibility

Organizations operate under different legal systems.

Do not hardcode one country's employment practices into the entire HR system.

Support applicable legal rules at the relevant jurisdictional levels, including national, regional, state, provincial and local levels where applicable.

The system must distinguish:

1. Applicable law.
2. Organization policies.
3. Individual employment agreements.
4. Operational preferences.

Applicable law takes precedence over conflicting policies or agreements.

Legal rules must be versioned and effective-dated.

Where legal requirements are implemented, they must be based on verified sources and reviewed before activation.

Agents may identify possible legal changes and propose updates, but must not silently publish unverified legal rules.

Do not claim that a country or jurisdiction is supported unless its relevant rules have actually been implemented and verified.

## 8. Agentic HR

The agent is a central part of Xeem.

It must behave like a capable HR colleague who understands the organization, its workforce, policies and responsibilities.

It is not simply a chatbot that answers questions about employee records.

### Example: Onboarding

A user says:

"Prepare onboarding for our new finance officer."

The agent should:

1. Identify the relevant person or candidate.
2. Determine the position and employment details.
3. Check applicable onboarding policies.
4. Identify missing information.
5. Prepare the required documents.
6. Request necessary approvals.
7. Coordinate the employment record.
8. Prepare payroll-related information.
9. Assign onboarding tasks.
10. Track completion and report outstanding work.

### Example: Contract monitoring

A user asks:

"Which employment contracts expire next month?"

The agent should identify relevant contracts, check their dates and statuses, and present a useful result.

It may also identify required renewal decisions and prepare follow-up tasks.

### Example: Leave

A manager asks:

"Can this employee take leave during that period?"

The agent should consider the employee's applicable entitlement, policies, existing approved leave, scheduling constraints and relevant legal rules.

It should explain its reasoning and request a decision or approval where required.

### Example: Workforce planning

A user asks:

"Do we have enough nurses for the next month?"

The agent should use authorized staffing, shift, availability and workforce information to analyze capacity and identify gaps.

### Agent permissions and autonomy

Organizations must be able to control what agents can do.

Support:

- Read-only access.
- Preparation of records and documents.
- Drafting and recommendations.
- Submission for approval.
- Execution of explicitly authorized actions.
- Configurable approval thresholds.
- Separation of duties.
- Restricted access to sensitive information.
- Audit trails for agent actions.

Agents should be proactive within their permissions.

They may monitor contract expirations, missing documents, certifications, probation reviews, leave balances, training requirements and other relevant events.

They must not silently make consequential employment decisions or bypass required approvals.

## 9. HR Workflows and Automation

Use Xeem's existing workflow infrastructure.

Support configurable workflows for:

- Recruitment.
- Hiring.
- Onboarding.
- Contract creation.
- Contract renewal.
- Employment amendments.
- Promotions.
- Transfers.
- Leave.
- Attendance corrections.
- Overtime.
- Performance reviews.
- Training.
- Grievances.
- Disciplinary cases.
- Offboarding.

Workflows must support:

- Conditions.
- Multiple approval stages.
- Different approvers.
- Delegation.
- Escalation.
- Deadlines.
- Notifications.
- Rejection and resubmission.
- Attachments.
- Audit history.
- Agent participation.

Do not hardcode one approval sequence for every organization.

## 10. Employee Self-Service

Provide an appropriate employee-facing experience.

Depending on permissions and organization configuration, employees may:

- View their own profile.
- Update permitted personal information.
- View employment details.
- Access contracts and documents.
- Request leave.
- View leave balances.
- Submit timesheets.
- Review schedules.
- View training assignments.
- Update qualifications.
- Complete onboarding tasks.
- Acknowledge policies.
- Access performance reviews.
- Submit HR requests.
- Track request status.

Managers should have appropriate workforce views and approval capabilities.

Employees must not see another employee's confidential information without authorization.

## 11. Reporting and HR Intelligence

Provide useful workforce reporting.

Examples:

- Headcount.
- Workforce distribution.
- Employment classifications.
- Contract expirations.
- Recruitment pipeline.
- Vacancies.
- Leave utilization.
- Attendance.
- Overtime.
- Staff turnover.
- Skills and qualifications.
- Training completion.
- Performance review completion.
- Workforce costs.
- Staffing capacity.
- Organizational changes.

Reports must be configurable and respect permissions.

Agents should be able to answer workforce questions and prepare reports from authorized data.

Do not create misleading metrics or present incomplete data as definitive.

## 12. Data Architecture and Engineering

Design the data model around the foundational workforce concepts.

At minimum, account for:

- Person.
- Employment relationship.
- Organizational unit.
- Organizational assignment.
- Position.
- Job definition.
- Employment classification.
- Contract.
- Working arrangement.
- Schedule.
- Leave type.
- Leave entitlement.
- Leave request.
- Attendance record.
- Performance cycle.
- Performance review.
- Skill and qualification.
- Training record.
- HR case.
- Policy.
- Workflow instance.
- HR document.
- Relevant historical and audit records.

These are conceptual requirements, not instructions to create duplicate tables if equivalent models already exist.

### Database requirements

- Use relational structures for core records and relationships.
- Use effective dates and historical records where appropriate.
- Use JSONB for extensible attributes and configurable conditions where appropriate, not as a substitute for the entire relational model.
- Enforce organization isolation.
- Enforce referential integrity.
- Support transactional updates.
- Avoid duplicate person records.
- Maintain audit history.
- Support reliable queries and reporting.
- Index common search and filtering fields.
- Protect sensitive data.

Use the existing database and migration conventions.

## 13. Security and Privacy

HR contains highly sensitive information.

Implement:

- Organization-level data isolation.
- Role-based and resource-level permissions.
- Field-level access where needed.
- Restricted sensitive records.
- Secure document access.
- Audit logs.
- Controlled exports.
- Appropriate data retention.
- Secure integration access.
- Protection against unauthorized agent retrieval.
- Access logging for sensitive HR information.

Permissions must be checked at the service and data-access layers, not only hidden in the interface.

Agents must inherit the requesting user's permissions and any additional explicitly granted authority.

## 14. User Interface

The interface should feel like Xeem, not a separate conventional HR SaaS product.

Use the existing design system and navigation patterns.

Prioritize:

- Clear employee and workforce records.
- Contextual actions.
- Useful search.
- Dynamic forms.
- Configurable views.
- Relevant timelines and histories.
- Approvals and pending work.
- Agent-assisted operations.
- Clear explanations of decisions.
- Responsive layouts.

Avoid unnecessary dashboards, excessive navigation, duplicated information and large collections of forms.

The interface should expose complexity when needed without forcing every user to deal with it.

Use dynamic interfaces where they make a task easier. An agent should be able to prepare a structured employee record, review, approval interface or report rather than merely returning paragraphs of text.

## 15. Integrations

Use existing Xeem integration infrastructure where available.

Potential integrations include:

- Payroll.
- Accounting.
- Attendance devices.
- Recruitment platforms.
- Email.
- Calendars.
- Document signing.
- Learning management systems.
- Identity and access management.
- External government or compliance systems where supported.

Integrations must have clear permissions, error handling, synchronization rules and auditability.

Do not make HR dependent on an external provider for its core functionality.

## 16. Testing and Reliability

Implement thorough tests.

Cover:

- Multiple employment relationships for one person.
- Different organizational structures.
- Multiple managers.
- Matrix reporting.
- Contract changes.
- Promotions and transfers.
- Effective-dated changes.
- Different working arrangements.
- Rotating and split shifts.
- Different leave policies.
- Different jurisdictions.
- Multiple leave approval processes.
- Sensitive HR cases.
- Permission enforcement.
- Agent authorization.
- Payroll integration.
- Onboarding and offboarding.
- Historical record preservation.
- Bulk imports.
- Concurrent updates.
- Workflow failures and retries.

Include realistic scenarios from different kinds of organizations.

Do not assume that one company's HR practices represent every organization.

Test that configuration changes do not break existing organizations or historical records.

## 17. Implementation Principles

Follow these principles throughout development:

1. Inspect before building.
2. Reuse existing Xeem infrastructure.
3. Build the foundational workforce model first.
4. Keep people, employments, assignments, contracts and working arrangements separate.
5. Prefer configuration over hardcoding.
6. Do not impose one organizational structure.
7. Keep HR and payroll integrated without duplicating payroll functionality.
8. Preserve history and effective dates.
9. Make permissions enforceable at every layer.
10. Make agents useful, proactive and permission-aware.
11. Keep legal requirements above organizational preferences.
12. Build production-grade functionality, not superficial demo screens.
13. Do not use mock data as a substitute for real implementation.
14. Do not claim a capability is complete until its backend, data model, permissions, workflows and UI work together.
15. Avoid unnecessary infrastructure and architectural complexity.

## 18. Recommended Build Order

Implement in a dependency-aware sequence.

**Phase 1 — Workforce foundation**
- Person records.
- Employment relationships.
- Organizational structures.
- Assignments.
- Positions and job definitions.
- Contracts.
- Working arrangements.
- Effective dates and history.

**Phase 2 — Core HR operations**
- Employee profiles.
- Employment administration.
- Documents.
- Onboarding.
- Offboarding.
- Employee self-service.

**Phase 3 — Workforce operations**
- Leave.
- Attendance.
- Scheduling.
- Timesheets.
- Payroll integration.

**Phase 4 — People development**
- Recruitment.
- Performance.
- Learning and development.
- Skills and qualifications.

**Phase 5 — Sensitive HR operations**
- Employee relations.
- Grievances.
- Disciplinary processes.
- Investigations.

**Phase 6 — Intelligence and automation**
- Workforce planning.
- HR reporting.
- Policy management.
- Proactive monitoring.
- Agentic workflows.
- Advanced configuration and extensions.

The order may be adjusted when existing Xeem capabilities or technical dependencies make another sequence more appropriate.

## 19. Definition of Done

HR is not complete simply because the screens exist.

It is complete when:

- An organization can model its workforce without being forced into a rigid structure.
- One person can have multiple independent employment relationships.
- Contracts, positions, assignments and working arrangements can change independently.
- Changes preserve historical information.
- Different organizations can configure their own HR practices.
- HR connects correctly with payroll and other Xeem capabilities.
- Employees and managers can perform their authorized tasks.
- Workflows and approvals operate correctly.
- Sensitive records are protected.
- Agents can understand organizational policies and execute authorized HR work.
- Proactive monitoring works reliably.
- The system has meaningful automated tests.
- The implementation is production-grade and maintainable.

**Final direction:** Build HR as a flexible workforce-management capability within Xeem. Do not build a conventional HR application and simply add an AI chat window. The agent must be able to understand, coordinate and perform real HR work through Xeem's underlying systems, while people retain control over decisions and actions that require their authorization.