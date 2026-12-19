package main

import (
"encoding/json"
"flag"
"fmt"
"os"

"github.com/adtyzzcode/InfraDriftGuard/internal/auditor"
)

func main() {
mode := flag.String("mode", "all", "Audit mode: cost | schema | all")
jsonOut := flag.Bool("json", false, "Output as JSON")
flag.Parse()

costSum, err := auditor.EvaluateCostDrift("configs/desired_state.json", "configs/live_state.json")
if err != nil {
fmt.Fprintf(os.Stderr, "Cost audit error: %v\n", err)
os.Exit(2)
}
schemaSum, err := auditor.EvaluateSchemaDrift("configs/schema_local.json", "configs/schema_cloud.json")
if err != nil {
fmt.Fprintf(os.Stderr, "Schema audit error: %v\n", err)
os.Exit(2)
}

if *jsonOut {
out := map[string]any{"cost_audit": costSum, "schema_audit": schemaSum}
enc := json.NewEncoder(os.Stdout)
enc.SetIndent("", "  ")
_ = enc.Encode(out)
return
}

if *mode == "cost" || *mode == "all" {
fmt.Printf("=== [FinOps Cost Drift Audit: %s] ===\n", costSum.Environment)
for _, f := range costSum.Findings {
tag := "OK"
if f.Drifted {
tag = "DRIFT!"
}
fmt.Printf("[%s] %s (%s): desired=%s | actual=%s | leak=$%.4f/hr (72h=$%.2f)\n",
tag, f.ResourceID, f.Provider, f.DesiredState, f.ActualState, f.HourlyLeakUSD, f.Projected72hUSD)
}
fmt.Printf("Summary: %d/%d drifted | Est. Waste: $%.4f/hr\n\n",
costSum.DriftedCount, costSum.TotalResources, costSum.TotalHourlyLeakUSD)
}

if *mode == "schema" || *mode == "all" {
fmt.Printf("=== [DB Schema Drift Audit: %s] ===\n", schemaSum.Table)
if schemaSum.InSync {
fmt.Println("[OK] Local and Cloud schemas are 100% in sync.")
} else {
fmt.Printf("[DRIFT!] Missing in Cloud: %v | Extra in Cloud: %v\n",
schemaSum.MissingInCloud, schemaSum.ExtraInCloud)
}
}
}
