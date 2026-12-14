#!/usr/bin/env python3
"""Fail-closed FEL/CAPEX evidence gate verifier. Standard-library only."""
import json
import sys
from pathlib import Path

MANIFEST = Path("governance/fel-capex.json")
BANDS = [
    (10_000_000, "SMALL"),
    (50_000_000, "MEDIUM"),
    (250_000_000, "LARGE"),
    (float("inf"), "STRATEGIC"),
]
VALID = {"PASS", "FAIL", "UNVERIFIED"}

def classify(amount):
    if amount is None:
        return "UNVERIFIED"
    if not isinstance(amount, (int, float)) or amount < 0:
        raise ValueError("capex_amount_brl must be a non-negative number or null")
    for ceiling, label in BANDS:
        if amount <= ceiling:
            return label
    return "STRATEGIC"

def main():
    data = json.loads(MANIFEST.read_text(encoding="utf-8"))
    errors, warnings = [], []
    required = ("repository", "project", "capex_amount_brl", "capex_basis", "gates")
    for key in required:
        if key not in data:
            errors.append(f"missing required field: {key}")
    if errors:
        print("\n".join("FAIL: " + e for e in errors))
        return 1

    actual_class = classify(data["capex_amount_brl"])
    declared_class = data.get("capex_class", "UNVERIFIED")
    if declared_class != actual_class:
        errors.append(f"capex_class mismatch: declared={declared_class}, calculated={actual_class}")
    if data["capex_amount_brl"] is not None and not data.get("capex_basis"):
        errors.append("quantified CAPEX requires a traceable capex_basis")
    if data["capex_amount_brl"] is None:
        warnings.append("CAPEX amount absent: volume classification remains UNVERIFIED")

    gates = data["gates"]
    if not isinstance(gates, dict) or not gates:
        errors.append("gates must be a non-empty object")
    else:
        for gate, record in gates.items():
            status = record.get("status") if isinstance(record, dict) else None
            evidence = record.get("evidence", []) if isinstance(record, dict) else []
            if status not in VALID:
                errors.append(f"{gate}: status must be PASS, FAIL or UNVERIFIED")
            elif status == "PASS" and not evidence:
                errors.append(f"{gate}: PASS requires at least one evidence reference")
            elif status == "UNVERIFIED":
                errors.append(f"{gate}: UNVERIFIED blocks the gate")
            elif status == "FAIL":
                errors.append(f"{gate}: FAIL blocks the gate")
            if gate in {"INVESTMENT_APPROVAL", "EXECUTION_RELEASE"} and status == "PASS":
                if not record.get("human_approver") or not record.get("decision_reference"):
                    errors.append(f"{gate}: PASS requires human_approver and decision_reference")

    print(f"Repository: {data['repository']}")
    print(f"Project: {data['project']}")
    print(f"CAPEX BRL: {data['capex_amount_brl']}")
    print(f"CAPEX class: {actual_class}")
    for warning in warnings:
        print("WARN: " + warning)
    if errors:
        for error in errors:
            print("BLOCK: " + error)
        print("RESULT: FAIL — gate blocked; evidence/approval incomplete.")
        return 1
    print("RESULT: PASS — all declared gates satisfy evidence controls.")
    return 0

if __name__ == "__main__":
    try:
        sys.exit(main())
    except Exception as exc:
        print(f"RESULT: FAIL — verifier error: {exc}")
        sys.exit(2)
