package main

import (
  "crypto/sha256"
  "encoding/hex"
  "encoding/json"
  "fmt"
  "io"
  "os"
  "path/filepath"
  "strings"
)

const thresholdUSD = 100000000.0

type Evidence struct {
  Type string `json:"type"`
  Path string `json:"path"`
  SHA256 string `json:"sha256"`
  Status string `json:"status"`
}
type Approval struct {
  Role string `json:"role"`
  Human bool `json:"human"`
  Decision string `json:"decision"`
  EvidencePath string `json:"evidence_path"`
}
type Project struct {
  ProjectID string `json:"project_id"`
  ProjectType string `json:"project_type"`
  Currency string `json:"currency"`
  TotalProjectCost *float64 `json:"total_project_cost"`
  FXToUSD *float64 `json:"fx_to_usd"`
  FXSource string `json:"fx_source"`
  FELStage string `json:"fel_stage"`
  EstimateClass string `json:"estimate_class"`
  ScopeBaseline string `json:"scope_baseline"`
  ScheduleBaseline string `json:"schedule_baseline"`
  RiskRegister string `json:"risk_register"`
  FinancingPlan string `json:"financing_plan"`
  Evidence []Evidence `json:"evidence"`
  Approvals []Approval `json:"approvals"`
}
func fail(msg string) { fmt.Fprintln(os.Stderr, "FAIL:", msg); os.Exit(1) }
func unverified(msg string) { fmt.Fprintln(os.Stderr, "UNVERIFIED:", msg); os.Exit(2) }
func main() {
  if len(os.Args) != 2 { fail("usage: fel-verifier project/fel/project.json") }
  raw, err := os.ReadFile(os.Args[1]); if err != nil { unverified("project manifest unavailable: "+err.Error()) }
  var p Project
  if err := json.Unmarshal(raw, &p); err != nil { fail("invalid JSON: "+err.Error()) }
  if strings.ToLower(p.ProjectType) != "project" { fmt.Println("NOT_APPLICABLE: project_type is not project"); return }
  if p.TotalProjectCost == nil || *p.TotalProjectCost <= 0 { unverified("total_project_cost is missing or non-positive") }
  currency := strings.ToUpper(p.Currency)
  usd := *p.TotalProjectCost
  if currency != "USD" {
    if p.FXToUSD == nil || *p.FXToUSD <= 0 || strings.TrimSpace(p.FXSource) == "" { unverified("non-USD project requires positive fx_to_usd and fx_source") }
    usd *= *p.FXToUSD
  }
  fmt.Printf("PROJECT %s | %.2f %s | USD_EQUIVALENT=%.2f\n", p.ProjectID, *p.TotalProjectCost, currency, usd)
  if usd <= thresholdUSD { fmt.Println("NOT_APPLICABLE: project value does not exceed USD 100MM"); return }
  required := map[string]bool{"scope":false,"schedule":false,"risk_register":false,"financing_plan":false,"estimate_basis":false,"market_or_offtake":false,"permits_and_regulatory":false,"technical_basis":false}
  for _, e := range p.Evidence {
    if _, ok := required[e.Type]; ok && strings.EqualFold(e.Status,"verified") {
      path := filepath.Clean(e.Path)
      if path == "." || filepath.IsAbs(path) || strings.HasPrefix(path, "..") { fail("unsafe evidence path: "+e.Path) }
      f, err := os.Open(path); if err != nil { unverified("evidence file missing: "+e.Path) }
      h := sha256.New(); if _, err := io.Copy(h,f); err != nil { f.Close(); unverified("cannot hash evidence: "+e.Path) }; f.Close()
      got := hex.EncodeToString(h.Sum(nil))
      if !strings.EqualFold(got,e.SHA256) { fail("SHA-256 mismatch for "+e.Path) }
      required[e.Type] = true
    }
  }
  missing := []string{}
  for k,v := range required { if !v { missing=append(missing,k) } }
  if len(missing)>0 { unverified("missing verified, hash-matched evidence: "+strings.Join(missing,", ")) }
  for name,value := range map[string]string{"fel_stage":p.FELStage,"estimate_class":p.EstimateClass,"scope_baseline":p.ScopeBaseline,"schedule_baseline":p.ScheduleBaseline,"risk_register":p.RiskRegister,"financing_plan":p.FinancingPlan} {
    if strings.TrimSpace(value)=="" { unverified(name+" is required") }
  }
  humanApproval := map[string]bool{"investment_committee":false,"finance_controller":false,"technical_authority":false}
  for _, a := range p.Approvals {
    if a.Human && strings.EqualFold(a.Decision,"approved") && strings.TrimSpace(a.EvidencePath)!="" {
      if _,ok:=humanApproval[a.Role]; ok { humanApproval[a.Role]=true }
    }
  }
  for role,ok := range humanApproval { if !ok { unverified("missing explicit human approval with evidence: "+role) } }
  fmt.Println("PASS: FEL evidence integrity and governance checks passed; this is not an investment authorization.")
}
