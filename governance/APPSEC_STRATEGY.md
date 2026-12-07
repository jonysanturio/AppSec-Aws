# Application Security & DevSecOps Strategy

## 1. Strategic Objective
Embed automated security guardrails across the Software Development Life Cycle (SDLC) for agile product squads without introducing deployment friction. Shift focus from reactive vulnerability firefighting to proactive risk governance and measurable engineering metrics.

## 2. Multi-Layered CI/CD Guardrails
Every pull request and merge to `main` enforces four automated gates:
1. **Secret Scanning (Gitleaks):** Blocks commits containing hardcoded credentials, API keys, or tokens before reaching shared branches.
2. **SAST (Semgrep):** Identifies insecure coding patterns, injection flaws, and misconfigurations in Go services early in development.
3. **Cloud IaC Security (Checkov):** Validates Terraform configurations against CIS AWS Foundations Benchmarks prior to provisioning.
4. **DAST (OWASP ZAP Baseline):** Executes dynamic runtime probes against containerized API endpoints to catch missing security headers and exposed surfaces.

## 3. Vulnerability Remediation SLAs & Policy Enforcement
Findings are centralized via SARIF ingestion into GitHub Security and triaged by business impact and exploitability:

| Severity | CVSS v3.1 Range | CI/CD Gate Behavior | Remediation SLA | Escalation Path |
| :--- | :--- | :--- | :--- | :--- |
| **Critical** | 9.0 – 10.0 | **Block Merge** | 48 hours | Immediate alert to Squad Lead & Product Security |
| **High** | 7.0 – 8.9 | **Block Merge** | 7 days | Tracked in current Sprint backlog |
| **Medium** | 4.0 – 6.9 | Warn & Log (SARIF) | 30 days | Scheduled in next Sprint planning |
| **Low / Info** | 0.1 – 3.9 | Log Only | 90 days / Best effort | Quarterly hygiene review |

## 4. Agile Squad Adoption & Security Champions
- **Developer-First Feedback:** Actionable SARIF annotations appear directly on pull request diffs to minimize context switching.
- **Security Champions Program:** Designate one engineer per regional squad (Argentina & Brazil) to act as a security multiplier, participating in bi-weekly threat modeling sessions and triage reviews.
- **Core KPIs Tracked:** Mean Time to Remediate (MTTR) by severity, False Positive Rate (<10% target), and Automated Gate Adoption across repositories.