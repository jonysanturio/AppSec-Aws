# AppSec & Cloud DevSecOps Guardrails (AWS)

Reference architecture demonstrating an end-to-end **Application Security and Cloud DevSecOps program** for a Go REST API deployed on AWS ECS. Combines automated CI/CD security gates (SAST, DAST, Secret Scanning, IaC Scanning) with enterprise AppSec governance, SLAs, and STRIDE threat modeling.

## Architecture & Security Controls

- **Application (`app/`):** Lightweight Go REST API packaged with a hardened multi-stage Alpine `Dockerfile` running as a non-root user (`appuser`).
- **Cloud Infrastructure (`infra/`):** Terraform baseline for AWS (ECR with immutable tags & KMS encryption, hardened Security Groups, least-privilege IAM roles, ECS Fargate with Container Insights, and CloudWatch audit logging).
- **Automated Pipeline (`.github/workflows/appsec-pipeline.yml`):**
  - **Secret Scanning:** Gitleaks across full Git commit history.
  - **SAST:** Semgrep static analysis exporting SARIF findings to GitHub Code Scanning.
  - **Cloud IaC Security:** Checkov auditing Terraform against CIS AWS benchmarks.
  - **DAST:** OWASP ZAP Baseline dynamic scan executed against the live containerized API.
- **Governance & Strategy (`governance/`):**
  - [`APPSEC_STRATEGY.md`](governance/APPSEC_STRATEGY.md): SDLC integration model, severity-based remediation SLAs, KPIs (MTTR), and regional Security Champions framework.
  - [`THREAT_MODEL.md`](governance/THREAT_MODEL.md): Trust boundaries and STRIDE threat analysis mapped to technical controls.


## Repository Structure

```text
├── .github/workflows/   # Automated SAST, DAST, Secret Scanning & Checkov CI/CD
├── app/                 # Go REST API, unit tests, and non-root Dockerfile
├── governance/          # AppSec strategy, SLA policy, and STRIDE threat model
└── infra/               # Hardened AWS Terraform infrastructure (ECS, ECR, IAM, VPC SG)