package auditor

import (
"bytes"
"encoding/json"
"os"
)

type DesiredResource struct {
ID            string  `json:"id"`
Provider      string  `json:"provider"`
DesiredState  string  `json:"desired_state"`
HourlyCostUSD float64 `json:"hourly_cost_usd"`
}

type DesiredManifest struct {
Environment string            `json:"environment"`
Resources   []DesiredResource `json:"resources"`
}

type LiveSnapshot struct {
Resources []struct {
ID          string `json:"id"`
ActualState string `json:"actual_state"`
} `json:"resources"`
}

type DriftFinding struct {
ResourceID      string  `json:"resource_id"`
Provider        string  `json:"provider"`
DesiredState    string  `json:"desired_state"`
ActualState     string  `json:"actual_state"`
Drifted         bool    `json:"drifted"`
HourlyLeakUSD   float64 `json:"hourly_leak_usd"`
Projected72hUSD float64 `json:"projected_72h_usd"`
}

type CostAuditSummary struct {
Environment        string         `json:"environment"`
TotalResources     int            `json:"total_resources"`
DriftedCount       int            `json:"drifted_count"`
TotalHourlyLeakUSD float64        `json:"total_hourly_leak_usd"`
Findings           []DriftFinding `json:"findings"`
}

type SchemaSpec struct {
Table   string   `json:"table"`
Columns []string `json:"columns"`
}

type SchemaDriftSummary struct {
Table          string   `json:"table"`
InSync         bool     `json:"in_sync"`
MissingInCloud []string `json:"missing_in_cloud"`
ExtraInCloud   []string `json:"extra_in_cloud"`
}

func readJSONClean(path string, target any) error {
raw, err := os.ReadFile(path)
if err != nil {
return err
}
raw = bytes.TrimPrefix(raw, []byte{0xEF, 0xBB, 0xBF})
return json.Unmarshal(raw, target)
}

func EvaluateCostDrift(desiredPath, livePath string) (CostAuditSummary, error) {
var desired DesiredManifest
if err := readJSONClean(desiredPath, &desired); err != nil {
return CostAuditSummary{}, err
}
var live LiveSnapshot
if err := readJSONClean(livePath, &live); err != nil {
return CostAuditSummary{}, err
}
liveMap := make(map[string]string)
for _, r := range live.Resources {
liveMap[r.ID] = r.ActualState
}
summary := CostAuditSummary{Environment: desired.Environment, TotalResources: len(desired.Resources)}
for _, res := range desired.Resources {
actual, ok := liveMap[res.ID]
if !ok {
actual = "missing"
}
drifted := actual != res.DesiredState
leak := 0.0
if drifted && actual == "running" {
leak = res.HourlyCostUSD
}
if drifted {
summary.DriftedCount++
summary.TotalHourlyLeakUSD += leak
}
summary.Findings = append(summary.Findings, DriftFinding{
ResourceID: res.ID, Provider: res.Provider, DesiredState: res.DesiredState,
ActualState: actual, Drifted: drifted, HourlyLeakUSD: leak, Projected72hUSD: leak * 72,
})
}
return summary, nil
}

func EvaluateSchemaDrift(localPath, cloudPath string) (SchemaDriftSummary, error) {
var localSpec, cloudSpec SchemaSpec
if err := readJSONClean(localPath, &localSpec); err != nil {
return SchemaDriftSummary{}, err
}
if err := readJSONClean(cloudPath, &cloudSpec); err != nil {
return SchemaDriftSummary{}, err
}
cloudSet := make(map[string]bool)
for _, c := range cloudSpec.Columns {
cloudSet[c] = true
}
localSet := make(map[string]bool)
for _, c := range localSpec.Columns {
localSet[c] = true
}
res := SchemaDriftSummary{Table: localSpec.Table}
for _, c := range localSpec.Columns {
if !cloudSet[c] {
res.MissingInCloud = append(res.MissingInCloud, c)
}
}
for _, c := range cloudSpec.Columns {
if !localSet[c] {
res.ExtraInCloud = append(res.ExtraInCloud, c)
}
}
res.InSync = len(res.MissingInCloud) == 0 && len(res.ExtraInCloud) == 0
return res, nil
}
