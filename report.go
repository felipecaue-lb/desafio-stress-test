package main

import (
	"fmt"
	"sort"
	"time"
)

func PrintReport(results []Result, totalDuration time.Duration) {
	statusCodes := make(map[int]int)
	var errorCount int

	for _, r := range results {
		if r.Err != nil {
			errorCount++
		} else {
			statusCodes[r.StatusCode]++
		}
	}

	fmt.Println("========================================")
	fmt.Println("     RELATÓRIO DE TESTE DE CARGA")
	fmt.Println("========================================")
	fmt.Printf("Tempo total:              %s\n", totalDuration.Round(time.Millisecond))
	fmt.Printf("Total de requisições:     %d\n", len(results))
	fmt.Printf("Respostas HTTP 200:       %d\n", statusCodes[200])
	fmt.Println()
	fmt.Println("Distribuição de status HTTP:")

	codes := make([]int, 0, len(statusCodes))
	for code := range statusCodes {
		codes = append(codes, code)
	}
	sort.Ints(codes)

	for _, code := range codes {
		fmt.Printf("  HTTP %d:  %d\n", code, statusCodes[code])
	}
	if errorCount > 0 {
		fmt.Printf("  Erros:     %d\n", errorCount)
	}

	fmt.Println("========================================")
}
