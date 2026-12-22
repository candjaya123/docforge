---
schema_version: 1
document: INFRA
status: DRAFT
revision: 1
---
# Infrastructure Document

## Environments

### ENV-{{DOMAIN}}-{{NNN}} — {{environment name}}
- State: {{PLANNED, OBSERVED, or VERIFIED}}
- Source: {{SRC-NNN#location}}

#### Purpose
{{purpose, access boundary, and verification status}}

## Services

### SVC-{{DOMAIN}}-{{NNN}} — {{service name}}
- State: {{PLANNED, OBSERVED, or VERIFIED}}
- Environment: {{ENV ID}}
- Source: {{SRC-NNN#location}}

#### Service
{{non-secret server/service metadata and prerequisites}}

## Access

### ACC-{{DOMAIN}}-{{NNN}} — {{access role}}
- State: {{PLANNED, OBSERVED, or VERIFIED}}
- Environment: {{ENV ID}}
- Role: {{role}}
- Secret Alias: {{alias only, never value}}

#### Access Prerequisites
{{authorized access requirements, not credentials}}

## Operations
{{deployment, health, rollback, backup as relevant; or Not applicable: reason}}
