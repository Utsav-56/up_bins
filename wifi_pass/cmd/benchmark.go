package cmd

import (
	"fmt"
	"time"

	"wifi-manager/core"

	"github.com/spf13/cobra"
)

var benchmarkCmd = &cobra.Command{
	Use:   "benchmark",
	Short: "Benchmark different loading methods",
	Long:  "Compare performance of different profile loading methods",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("🚀 Wi-Fi Profile Loading Benchmark")
		fmt.Println("=====================================")

		// Test current optimized method
		fmt.Print("Testing optimized batch method... ")
		start := time.Now()
		profiles, err := core.GetAllProfiles()
		duration := time.Since(start)
		if err != nil {
			fmt.Printf("❌ Error: %v\n", err)
		} else {
			fmt.Printf("✅ %d profiles in %.2f seconds\n", len(profiles), duration.Seconds())
		}

		// Test concurrent method
		fmt.Print("Testing concurrent method... ")
		start = time.Now()
		ssids, _ := core.GetAllSSIDs()
		profiles2, err := core.GetAllProfilesConcurrent(ssids)
		duration = time.Since(start)
		if err != nil {
			fmt.Printf("❌ Error: %v\n", err)
		} else {
			fmt.Printf("✅ %d profiles in %.2f seconds\n", len(profiles2), duration.Seconds())
		}

		// Test sequential method (original)
		fmt.Print("Testing sequential method... ")
		start = time.Now()
		profiles3, err := core.GetAllProfilesSequential()
		duration = time.Since(start)
		if err != nil {
			fmt.Printf("❌ Error: %v\n", err)
		} else {
			fmt.Printf("✅ %d profiles in %.2f seconds\n", len(profiles3), duration.Seconds())
		}

		fmt.Println("\n📊 Performance Summary:")
		fmt.Println("- Batch method: Fewest PowerShell calls (best)")
		fmt.Println("- Concurrent method: Parallel processing (good)")  
		fmt.Println("- Sequential method: One-by-one processing (slow)")
	},
}

func init() {
	rootCmd.AddCommand(benchmarkCmd)
}
