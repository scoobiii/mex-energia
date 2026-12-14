# FEL Investment Assurance Team — projects above USD 100MM

## Mandate
A cross-functional, human-led FEL team supports project definition and investment readiness. The CI verifier is a deterministic evidence-integrity gate; it is not an autonomous investment committee, engineering authority, lender, auditor, or regulator.

## Roles (agent-assisted, human-accountable)
- FEL Program Lead: stage plan, deliverables, interfaces and gate calendar.
- Project Controls Analyst: schedule, estimate basis, cost breakdown, contingency and change control.
- Finance / Project Finance Analyst: sources & uses, funding plan, debt assumptions, covenants, tax and downside cases.
- Technical Authority: design basis, alternatives, safety, operability, constructability and independent technical review.
- Commercial & Offtake Analyst: demand, customer/offtake, EPC/OEM and supply-chain evidence.
- Permitting & ESG Analyst: permits, land, water, energy, environmental/social and regulatory pathway.
- Risk & Assurance Analyst: risk register, quantitative risk, assurance actions and evidence traceability.
- VUC Evidence Verifier: provenance, file hashes, signatures and PASS/FAIL/UNVERIFIED evidence status.
- Human Investment Committee: sole decision owner for investment authorization, with finance controller and technical authority approvals.

## Stage gates
FEL-0 concept; FEL-1 opportunity / pre-feasibility; FEL-2 feasibility and selected concept; FEL-3 FEED / execution definition; FEL-4 execution; FEL-5 commissioning and operations. The organization must approve gate definitions and estimate-class mapping before contractual use.

## CI policy
- Scope: project_type=project and total project value strictly greater than USD 100,000,000.
- Non-USD projects require a positive FX rate and a traceable FX source.
- Required evidence classes: scope, schedule, risk register, financing plan, estimate basis, market/offtake, permits/regulatory and technical basis.
- Each evidence item marked verified must point to a repository-relative file whose SHA-256 matches the manifest.
- Required human approvals: investment committee, finance controller and technical authority, each with an approval evidence path.
- Exit 0: not applicable or checks passed; exit 1: malformed/tampered evidence; exit 2: incomplete/unverified evidence. CI treats exit 1/2 as failure.
- PASS means only that configured manifest and evidence checks passed. It never authorizes CAPEX, debt draw, procurement, construction, public claims or financial close.

## Human controls
Agent output is advisory. Humans remain accountable for estimates, legal/regulatory conclusions, safety, accounting judgments, financing commitments and investment decisions. Never place secrets, personal data, bank credentials or privileged legal material in the manifest.
