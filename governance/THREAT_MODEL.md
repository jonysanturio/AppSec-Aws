# Threat Model: Product Security REST API (AWS ECS)

## 1. Architecture & Trust Boundaries
- **External Boundary:** Clients accessing the API over HTTPS via an internal Application Load Balancer (ALB).
- **Compute Boundary:** Containerized Go microservice (`appuser` non-root) running on AWS ECS Fargate inside private subnets (`10.0.0.0/16`).
- **Registry & Supply Chain Boundary:** AWS ECR with immutable image tags, KMS encryption, and automated scan-on-push.

## 2. STRIDE Analysis & Mitigations

| Category | Threat Scenario | Implemented Control |
| :--- | :--- | :--- |
| **Spoofing** | Unauthorized registry push or image tag overwrite | ECR `IMMUTABLE` tags + least-privilege IAM execution role |
| **Tampering** | Malicious code or secret injected into repository | Branch protection + Gitleaks + Semgrep SAST on every PR |
| **Repudiation** | Lack of audit trail for container runtime events | Centralized CloudWatch Log Group with 90-day retention & ECS Container Insights |
| **Information Disclosure** | Unrestricted inbound network exposure or verbose headers | Security Group restricted to port `8080` from `10.0.0.0/16` + DAST header validation |
| **Denial of Service** | Unbounded container resource consumption or port abuse | ECS Fargate task isolation + strict ingress/egress firewall rules |
| **Elevation of Privilege** | Container breakout running as `root` | Multi-stage Alpine Dockerfile executing strictly under non-root `appuser` |