// Generate a reviewable model plan without credentials or database mutations.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"partner/backend/internal/companion"
)

// 该命令把模型清单和能力要求交给规划逻辑，便于在接入实际业务前检查分配结果。
func main() {
	input := flag.String("input", "", "existing catalog JSON, without credentials")
	preset := flag.String("preset", companion.VolcengineStreamPreset, "model preset: streaming-v4, tasks-v3 or strong-v1 (full preset ID)")
	flag.Parse()
	catalog := companion.ModelCatalog{}
	if *input != "" {
		data, err := os.ReadFile(*input)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		if err = json.Unmarshal(data, &catalog); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
	var plan companion.ModelCatalog
	var err error
	switch *preset {
	case companion.VolcengineStreamPreset:
		plan, err = companion.VolcengineStreamingCatalog(catalog)
	case companion.VolcengineTaskPreset:
		plan, err = companion.VolcengineTaskCatalog(catalog)
	case companion.VolcengineStrongPreset:
		plan, err = companion.VolcengineStrongCatalog(catalog)
	default:
		err = fmt.Errorf("unknown preset")
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	if err = encoder.Encode(plan); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
