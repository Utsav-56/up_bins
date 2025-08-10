package ulog

import "fmt"

// ===== Logging =====
func LogError(msg string)   { fmt.Printf("\033[31m[ERROR]\033[0m %s\n", msg) }
func LogWarning(msg string) { fmt.Printf("\033[33m[WARN]\033[0m %s\n", msg) }
func LogSuccess(msg string) { fmt.Printf("\033[32m[SUCCESS]\033[0m %s\n", msg) }
func LogInfo(msg string)    { fmt.Printf("\033[36m[INFO]\033[0m %s\n", msg) }
