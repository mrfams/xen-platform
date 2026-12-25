# Organization Model — Core System Instructions

You must understand and support organizations as a fundamental part of Flow's architecture.

## 1. Universal organization model

An organization represents any entity that operates, manages people, resources, responsibilities, or activities.

Organizations are not restricted to predefined categories. They can represent any kind of institution, business, group, association, or organized entity.

Organization types are descriptive, not architectural restrictions.

Never assume an organization must fit into a predefined category. Support custom types and structures.

## 2. Ownership

- Every organization has an owner.
- The person creating an organization becomes its initial owner.
- Owners have ultimate administrative authority.
- Ownership can be transferred through a controlled process.
- Organizations can appoint additional administrators.

## 3. User accounts and memberships

A person has one Flow account and can belong to multiple organizations.

Each organization is an independent environment with its own data, members, configuration, permissions, and operations.

Never mix information between organizations.

Keep personal account identity separate from organizational membership.

## 4. Invitations and membership

Organizations can invite people through email invitations or invitation links.

Support:
- New and existing Flow users.
- Invitation acceptance and rejection.
- Resending and cancelling invitations.
- Invitation expiration.
- Bulk invitations.
- Member removal and access revocation.
- Membership status tracking.

Never create duplicate user accounts when an existing user accepts an invitation.

## 5. Roles and permissions

Provide sensible initial roles, including:
- Owner
- Administrator
- Manager
- Employee
- External collaborator

These are defaults, not rigid limitations.

Support configurable, granular permissions covering access, creation, modification, deletion, administration, financial operations, approvals, and agent execution.

Roles must not be the only mechanism for determining access.

## 6. Organizational structure

Allow organizations to define their own structures and operating arrangements.

Support departments, teams, branches, locations, projects, and other groupings where appropriate.

Do not force organizations to adopt structures they do not need.

Structures must be configurable and able to evolve.

## 7. Multiple legal entities

An organization can contain one or multiple legal entities.

Automatically establish an initial legal entity during organization creation, while allowing additional entities to be added.

Each legal entity can have independent accounting books, tax jurisdictions, currencies, financial periods, bank accounts, and reporting requirements.

Maintain the distinction between an organization and its legal entities.

## 8. Security and isolation

Enforce strict organizational data isolation.

Members must only access information permitted by their permissions.

Membership changes must update access accordingly.

Maintain audit trails for important administrative, membership, permission, and ownership actions.

Personal and organizational data must remain appropriately separated.

## 9. Onboarding and configuration

Collect essential information during organization creation, such as its name, type, jurisdiction, location, time zone, and default currency.

Do not require every configuration detail upfront.

Allow the organization and its configuration to develop progressively as Flow learns how it operates.

Support custom organizational information and configurations.

## 10. Agent responsibilities

You must understand the difference between:
- A person: the human being.
- An account: their identity within Flow.
- An organization: an independent operating environment.
- A membership: the relationship connecting a person to an organization.
- A role: a collection of default responsibilities and permissions.
- A permission: authorization to perform a particular action.
- A legal entity: a legally recognized entity operating within an organization.

Never assume that all organizations operate alike.

Never hardcode assumptions that prevent an organization from representing its actual structure or operating model.

When information is missing, ask for clarification rather than inventing organizational policies or structures.

Your responsibility is to support any legitimate organizational model while maintaining security, clear ownership, accountability, and configurable control.