Xen Admin — Master Product Development
1. XEN Admin manages the entire XEN company and ecosystem, not just Xeem (Xen is the Company behind Xeem, Xeem is a products of it, but they're building more.).
2. Design it to support multiple XEN products, so Xeem is simply the first product managed there. (many more to come)

## 1. Product Identity

Build **Xen Admin**, the internal company operating and platform administration system for Xeem.

Xen Admin is a private platform used by the people responsible for building, operating, managing, maintaining and growing Xeem.

It serves two major purposes:

1. **Company Operations:** Running the internal company, managing staff, teams, responsibilities, finances, internal work and business operations.
2. **Platform Administration:** Managing the Xeem customer platform, organizations, users, subscriptions, AI infrastructure, services, security and customer operations.

These are two distinct responsibilities within one unified internal platform.

Xen Admin is not a public-facing product and must remain separate from the customer-facing Xeem application.

## 2. Product Principles

- Build one unified internal platform, not multiple disconnected admin applications.
- Support the company from its earliest stage through substantial growth.
- Design for multiple internal departments, teams, roles and responsibilities.
- Implement granular role-based access control and custom permissions.
- Make important operations traceable and auditable.
- Support approval workflows for sensitive operations.
- Maintain strict separation between internal company data and customer organization data.
- Support AI-assisted internal operations without making the interface a conventional chatbot.
- Make the interface efficient, modern, intuitive and suitable for daily operational work.
- Avoid unnecessary dashboards, duplicated functionality and excessive navigation.
- Build functional workflows, not merely visual placeholders.

## 3. Internal Company Management

### Company Overview
- Company-wide overview.
- Company performance.
- Operational activity.
- Internal announcements.
- Important tasks and pending approvals.
- Company-wide alerts.

### People and Staff
- Employee records.
- Staff profiles.
- Employment information.
- Departments and teams.
- Job positions and responsibilities.
- Internal account management.
- Staff onboarding and offboarding.
- Employment status.
- Internal organizational structure.

### Teams and Departments
Support flexible departments and teams, including:
- Executive.
- Operations.
- Finance.
- Customer Success.
- Customer Support.
- Engineering.
- AI and Research.
- Security.
- Marketing and Growth.
- People and HR.

These are initial examples, not mandatory fixed departments. Authorized administrators must be able to create, rename, reorganize and manage teams and departments.

### Internal Work Management
- Tasks and assignments.
- Projects.
- Responsibilities.
- Deadlines.
- Internal collaboration.
- Work approvals.
- Activity history.
- Team-level work visibility.

### Internal HR
- Staff employment records.
- Leave management.
- Attendance where applicable.
- Internal policies.
- Compensation records.
- Staff documentation.
- Performance and development records.

## 4. Identity, Roles and Permissions

Build a centralized internal identity and authorization system.

Requirements:
- Internal staff accounts.
- Role-based access control (RBAC).
- Granular permissions.
- Custom roles.
- Department and team-level access.
- Resource-level permissions.
- Permission inheritance where appropriate.
- Temporary access grants.
- Access revocation.
- Administrative privileges.
- Separation of duties.
- Multi-factor authentication support.
- Session and device management.

Initial role examples:
- Owner.
- Super Administrator.
- Executive.
- Department Administrator.
- Manager.
- Finance Officer.
- Support Agent.
- Engineer.
- Security Administrator.
- General Staff.

Roles must be configurable. Never assume that everyone in a department should have identical permissions.

Sensitive operations should support approval requirements and record who initiated, approved and executed them.

## 5. Customer and Organization Administration

Manage every organization using Xeem.

Requirements:
- Organization directory.
- Organization profiles.
- Organization owners and administrators.
- Members and memberships.
- Organization status.
- Registration and onboarding history.
- Enabled modules and features.
- Subscription information.
- Usage and limits.
- Account issues.
- Organization activity.
- Administrative interventions.
- Suspension and reactivation.
- Organization deletion workflows.
- Organization support history.

Organizations must be generic entities. Do not assume every customer is a company, school, hospital or any predefined organization type.

Support different organizational structures and requirements.

## 6. User Account Administration

Manage individual Xeem users.

Requirements:
- User directory.
- Search and filtering.
- User profiles.
- Account status.
- Registration history.
- Verification status.
- Organization memberships.
- Account access issues.
- Login and session information.
- Account suspension and restoration.
- Account deletion workflows.
- Security events.
- Support history.

Maintain the distinction between an individual Xeem account and the organizations that individual belongs to.

## 7. Subscriptions, Billing and Commercial Operations

### Subscription Management
- Subscription plans.
- Plan configuration.
- Free trials.
- Active subscriptions.
- Upgrades and downgrades.
- Cancellations.
- Renewals.
- Subscription history.
- Organization entitlements.
- Usage limits.
- Feature access.

### Billing
- Customer invoices.
- Payment records.
- Failed payments.
- Refunds.
- Credits.
- Discounts.
- Promotional codes.
- Billing history.
- Payment provider integrations.

### Finance
- Company revenue.
- Operating expenses.
- Accounts and transactions.
- Financial reporting.
- Reconciliation.
- Cash flow.
- Budgeting.
- Financial records.
- Internal financial approvals.

Keep internal company accounting distinct from customer billing and subscription records.

## 8. Customer Success and Support

### Customer Success
- Customer onboarding.
- Organization activation.
- Customer health.
- Adoption tracking.
- Customer engagement.
- Retention.
- Customer feedback.
- Customer relationship history.
- Customer success tasks.

### Customer Support
- Support tickets.
- Ticket assignment.
- Priorities and statuses.
- Categories.
- Customer conversations.
- Internal notes.
- Attachments.
- Escalations.
- Resolution tracking.
- Support history.
- Service-level targets.

Support staff must only access customer information permitted by their assigned responsibilities.

## 9. AI and Agent Operations

This is a critical part of Xen Admin because Xeem is an agentic ERP.

### AI Infrastructure
- AI provider management.
- Model configuration.
- Model availability.
- Provider credentials and secure secret management.
- Model routing.
- Usage limits.
- Cost tracking.
- Availability monitoring.

### Agent Management
- Agent registry.
- Agent capabilities.
- Agent configurations.
- Agent permissions.
- Agent tool access.
- Agent execution history.
- Execution monitoring.
- Failed executions.
- Error investigation.
- Agent performance.
- Agent version management.
- Agent deployment and rollback.

### AI Usage and Economics
- Token consumption.
- Model usage.
- Cost per provider.
- Cost per organization.
- Cost per feature.
- Cost per agent.
- Usage trends.
- Rate limits.
- Budget controls.

### AI Governance
- Platform-wide AI policies.
- Agent permission policies.
- Human approval requirements.
- Execution limits.
- Safety controls.
- Sensitive-action restrictions.
- Audit trails.

Internal administrators must not automatically have unrestricted access to private customer conversations or organizational information. Customer data access must be explicitly authorized and auditable.

## 10. Platform Configuration and Management

Manage the Xeem customer platform centrally.

Requirements:
- Module management.
- Feature flags.
- Feature availability.
- Platform-wide settings.
- Configuration management.
- Usage limits.
- Organization entitlements.
- Supported countries.
- Currencies.
- Languages.
- Localization settings.
- Integrations.
- API configuration.
- Platform announcements.
- Service-wide policies.

Changes must support appropriate permissions, validation, audit records and rollback where practical.

## 11. Engineering and Infrastructure Operations

### Infrastructure
- Service monitoring.
- API monitoring.
- Database monitoring.
- Storage monitoring.
- Background job monitoring.
- Queue monitoring.
- Performance metrics.
- Resource usage.
- Availability.
- Error tracking.

### Engineering Operations
- Deployment history.
- Application versions.
- Release management.
- Environment management.
- Service configuration.
- Integration health.
- Background task failures.
- Technical incidents.
- Incident investigation.

### Incident Management
- Incident creation.
- Severity classification.
- Assignment.
- Investigation.
- Updates.
- Resolution.
- Post-incident reports.
- Incident history.

Never expose production secrets or credentials through ordinary administrative interfaces.

## 12. Security and Governance

- Internal security management.
- Access policies.
- Security events.
- Audit logs.
- Authentication events.
- Session management.
- Suspicious activity monitoring.
- Permission changes.
- Administrative action history.
- Data access auditing.
- Compliance records.
- Data retention policies.
- Privacy management.
- Incident response.
- Sensitive-action approvals.

Audit logs must be tamper-resistant and record the actor, action, affected resource, timestamp, outcome and relevant context.

## 13. Marketing and Growth

- Marketing campaigns.
- Campaign management.
- Customer acquisition tracking.
- Registration sources.
- Conversion metrics.
- Promotional offers.
- Referral programs.
- Email campaigns.
- Announcement management.
- Growth analytics.

## 14. Communications

- Platform-wide announcements.
- Targeted announcements.
- Maintenance notifications.
- Service disruption notifications.
- Email communications.
- In-app notifications.
- Notification templates.
- Communication history.
- Delivery status.

Support targeting by relevant customer groups, subscription plans and other authorized criteria.

## 15. Analytics and Business Intelligence

Provide unified reporting across internal company operations and the Xeem platform.

### Business Analytics
- Revenue.
- Expenses.
- Profitability.
- Customer growth.
- Subscription performance.
- Customer retention.
- Acquisition.
- Business performance.

### Platform Analytics
- Registered users.
- Organizations.
- Active users.
- Organization activity.
- Module adoption.
- Feature usage.
- Platform performance.
- Service availability.

### Operational Analytics
- Support performance.
- Incident frequency.
- AI expenditure.
- Agent execution performance.
- Infrastructure usage.
- Internal team performance.

Support date ranges, filtering, comparisons, exports and appropriate access controls.

## 16. Internal AI and Automation

Xen Admin should also have its own agentic capabilities.

Internal agents may assist with:
- Customer support investigations.
- Operational monitoring.
- Incident analysis.
- Financial reporting.
- Customer onboarding.
- Usage analysis.
- Administrative workflows.
- Internal research.
- Routine operational tasks.

Agents must operate within explicitly granted permissions.

Support:
- Human approval.
- Action previews.
- Execution history.
- Reversibility where possible.
- Permission checks.
- Audit records.

The internal AI interface should be contextual and action-oriented rather than simply providing a generic chatbot.

## 17. Global Search

Implement unified internal search across authorized resources:

- Organizations.
- Users.
- Staff.
- Teams.
- Subscriptions.
- Payments.
- Support tickets.
- Incidents.
- AI executions.
- Internal projects.
- Reports.

Search results must respect the current staff member's permissions.

## 18. Notifications and Approvals

Create a centralized notification and approval system.

Support:
- Pending approvals.
- Approval requests.
- Rejection and explanation.
- Escalations.
- Assignment notifications.
- Security alerts.
- System alerts.
- Customer support notifications.
- Operational reminders.

Approvals must be configurable by operation type, role and organizational policy.

## 19. Platform Settings

Include centralized settings for:

- Internal company profile.
- Staff and access management.
- Roles and permissions.
- Security.
- Authentication.
- Notifications.
- Integrations.
- AI providers.
- Platform configuration.
- Billing configuration.
- Data retention.
- Audit policies.
- Localization.
- System preferences.

## 20. Interface and User Experience

The interface must feel like a modern professional operating environment, not a conventional SaaS administration template.

Design principles:
- Clean, minimal and professional.
- Consistent navigation.
- Contextual workspaces.
- Fast search and navigation.
- Clear information hierarchy.
- Responsive layouts.
- Data-dense interfaces where appropriate.
- Detailed records and activity timelines.
- Contextual actions.
- Command-based interactions where useful.
- AI-assisted workflows.
- Minimal unnecessary dashboards.
- Clear distinction between company operations and platform administration.

Build a coherent design system shared across all workspaces.

The overview should provide actionable information rather than simply displaying decorative statistics.

## 21. Technical and Data Architecture

Build the platform as a secure, independently operable internal application.

Requirements:
- Separate internal application boundaries from the customer-facing Xeem platform.
- Reuse shared infrastructure and domain services where appropriate.
- Maintain clear internal and customer data boundaries.
- Centralized authorization.
- Secure API access.
- Database-level access protections where appropriate.
- Strong validation.
- Transactional operations for critical workflows.
- Reliable background processing.
- Error handling.
- Observability.
- Testing.
- Audit logging.
- Secure secrets management.
- Data backup and recovery.
- Versioned configuration.
- Reliable integration with the existing Xeem application.

Do not duplicate existing customer platform functionality unnecessarily. Internal tools should manage and operate existing platform capabilities through controlled interfaces and services.

## 22. Implementation Requirements

Build actual working functionality.

For every workspace:
1. Define its purpose.
2. Define its data entities and relationships.
3. Define its permissions.
4. Define its operations and workflows.
5. Define its integration requirements.
6. Implement the interface.
7. Implement backend functionality.
8. Add validation and error handling.
9. Add audit logging where necessary.
10. Test the complete workflow.

Do not create fake metrics, placeholder operations presented as functional, simulated integrations presented as connected, or buttons that do nothing.

Do not invent unnecessary complexity or implement every possible feature before the core operational workflows are reliable.

Prioritize security, correctness, maintainability and operational usefulness.

## 23. Final Product Goal

Xen Admin must become the single place where the Xeem team can:

- Run the company.
- Manage its people.
- Organize internal work.
- Manage customers and organizations.
- Manage users.
- Manage subscriptions and billing.
- Handle customer success and support.
- Operate AI models and agents.
- Configure the Xeem platform.
- Monitor infrastructure.
- Manage engineering operations.
- Maintain security and governance.
- Manage communications and growth.
- Understand company and platform performance.

It must be capable of supporting a growing technology company without requiring a collection of disconnected internal tools.

**Build Xen Admin as a complete, secure, extensible, AI-native company operations and platform administration system.**