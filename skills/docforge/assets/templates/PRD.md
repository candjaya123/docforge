---
schema_version: 1
document: PRD
status: DRAFT
revision: 1
---
# Product Requirements Document

## Context
{{problem, objective, users, and source IDs with locations}}

## Users and Roles
{{confirmed actors and their goals, or an explicit unresolved question}}

## Scope
{{included behavior and explicit exclusions}}

## Functional Requirements

### FR-{{DOMAIN}}-{{NNN}} — {{requirement title}}
- Status: {{PROPOSED or CONFIRMED}}
- Priority: {{MUST, SHOULD, or COULD}}
- Source: {{SRC-NNN#location}}
- Actor: {{actor}}

#### Description
{{observable behavior}}

#### Acceptance Criteria
- AC-{{DOMAIN}}-{{NNN}}: {{testable outcome}}

## Nonfunctional Requirements

### NFR-{{DOMAIN}}-{{NNN}} — {{nonfunctional requirement}}
- Status: {{PROPOSED or CONFIRMED}}
- Priority: {{MUST, SHOULD, or COULD}}
- Source: {{SRC-NNN#location}}
- Testability: TESTABLE

#### Description
{{measurable quality constraint}}

#### Acceptance Criteria
- AC-{{DOMAIN}}-{{NNN}}: {{measurable outcome}}

For an exempt NFR, set `Testability: EXEMPT`, add `Exemption Reason: {{reason}}`, and omit Acceptance Criteria.

## Business Rules

### BR-{{DOMAIN}}-{{NNN}} — {{business rule}}
- Status: {{PROPOSED or CONFIRMED}}
- Priority: {{MUST, SHOULD, or COULD}}
- Source: {{SRC-NNN#location}}
- Testability: TESTABLE

#### Description
{{rule stated as observable behavior}}

#### Acceptance Criteria
- AC-{{DOMAIN}}-{{NNN}}: {{testable outcome}}

For an exempt BR, set `Testability: EXEMPT`, add `Exemption Reason: {{reason}}`, and omit Acceptance Criteria.

## Flows
{{user flow or Not applicable: reason}}

## Risks and Open Questions
{{risk, assumption, and Q blocks for unresolved material questions, or Not applicable: reason}}
