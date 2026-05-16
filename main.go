package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	url := flag.String("url", "", "URL do serviço a ser testado")
	requests := flag.Int("requests", 0, "Número total de requisições")
	concurrency := flag.Int("concurrency", 0, "Número de chamadas simultâneas")
	flag.Parse()

	if *url == "" {
		fmt.Fprintln(os.Stderr, "erro: --url é obrigatório")
		flag.Usage()
		os.Exit(1)
	}
	if *requests <= 0 {
		fmt.Fprintln(os.Stderr, "erro: --requests deve ser maior que 0")
		flag.Usage()
		os.Exit(1)
	}
	if *concurrency <= 0 {
		fmt.Fprintln(os.Stderr, "erro: --concurrency deve ser maior que 0")
		flag.Usage()
		os.Exit(1)
	}
	if *concurrency > *requests {
		fmt.Fprintf(os.Stderr, "erro: --concurrency (%d) não pode ser maior que --requests (%d)\n", *concurrency, *requests)
		os.Exit(1)
	}

	cfg := Config{
		URL:         *url,
		Requests:    *requests,
		Concurrency: *concurrency,
	}

	fmt.Printf("Iniciando teste de carga: %s\n", cfg.URL)
	fmt.Printf("Requisições: %d | Concorrência: %d\n\n", cfg.Requests, cfg.Concurrency)

	results, duration := RunLoadTest(cfg)
	PrintReport(results, duration)
}
