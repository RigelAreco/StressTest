package main

import (
	"flag"
	"fmt"
	"net/http"
	"os"
	"sync"
	"time"
)

// ReportData armazena os resultados consolidados do teste de carga.
type ReportData struct {
	TotalTime     time.Duration
	TotalRequests int
	SuccessCount  int
	StatusCounts  map[int]int
}

func main() {
	// Definição e parsing dos parâmetros da linha de comando (CLI flags)
	url := flag.String("url", "", "URL do serviço a ser testado. (Obrigatório)")
	requests := flag.Int("requests", 0, "Número total de requests. (Obrigatório)")
	concurrency := flag.Int("concurrency", 1, "Número de chamadas simultâneas.")
	flag.Parse()

	// Validação dos parâmetros de entrada
	if *url == "" || *requests <= 0 || *concurrency <= 0 {
		fmt.Println("Erro: Parâmetros --url, --requests e --concurrency são obrigatórios e devem ser valores positivos.")
		flag.PrintDefaults()
		os.Exit(1)
	}

	fmt.Printf("Iniciando teste de carga em %s\n", *url)
	fmt.Printf("Total de requests: %d\n", *requests)
	fmt.Printf("Nível de concorrência: %d\n", *concurrency)
	fmt.Println("----------------------------------")

	startTime := time.Now()

	// Canal para gerenciar a concorrência (funciona como um semáforo ou pool de workers).
	// O buffer de 'concurrency' garante que no máximo 'concurrency' goroutines executem a requisição ao mesmo tempo.
	workerPool := make(chan struct{}, *concurrency)

	// Canal para coletar os status code de cada requisição de forma segura entre as goroutines.
	resultsChan := make(chan int, *requests)

	// WaitGroup é usado para esperar que todas as goroutines finalizem seu trabalho.
	var wg sync.WaitGroup
	wg.Add(*requests) // Informa ao WaitGroup que ele deve esperar por 'requests' tarefas.

	// Dispara todas as goroutines que farão as requisições
	for i := 0; i < *requests; i++ {
		workerPool <- struct{}{} // Adquire um "slot" no pool. Bloqueia se o pool estiver cheio (atingiu a concorrência máxima).

		go func() {
			defer wg.Done() // Sinaliza ao WaitGroup que esta tarefa terminou.

			// Realiza a requisição HTTP GET
			resp, err := http.Get(*url)
			if err != nil {
				// Em caso de erro de conexão (ex: timeout, erro de DNS), consideramos um status code 0 para o relatório.
				resultsChan <- 0
			} else {
				resultsChan <- resp.StatusCode
				resp.Body.Close() // Importante fechar o corpo da resposta para liberar a conexão e evitar vazamento de recursos.
			}

			<-workerPool // Libera o "slot" no pool para que outra goroutine possa iniciar.
		}()
	}

	wg.Wait()          // Bloqueia a execução da função main até que todas as goroutines chamem wg.Done().
	close(resultsChan) // Fecha o canal de resultados, pois não haverá mais dados a serem enviados.

	totalTime := time.Since(startTime)

	// Processa os resultados coletados
	report := processResults(resultsChan, *requests, totalTime)

	// Apresenta o relatório final no console
	printReport(report)
}

// processResults itera sobre o canal de resultados e consolida os dados em um struct ReportData.
func processResults(resultsChan <-chan int, totalRequests int, totalTime time.Duration) ReportData {
	report := ReportData{
		TotalTime:     totalTime,
		TotalRequests: totalRequests,
		StatusCounts:  make(map[int]int),
	}

	for statusCode := range resultsChan {
		if statusCode == http.StatusOK { // http.StatusOK é uma constante para 200
			report.SuccessCount++
		}
		report.StatusCounts[statusCode]++
	}

	return report
}

// printReport formata e exibe o relatório final de forma legível.
func printReport(r ReportData) {
	fmt.Println("\n--- Relatório Final do Teste de Carga ---")
	fmt.Printf("Tempo total gasto na execução: %s\n", r.TotalTime.Round(time.Millisecond))
	fmt.Printf("Quantidade total de requests realizados: %d\n", r.TotalRequests)
	fmt.Printf("Quantidade de requests com status 200 (OK): %d\n", r.SuccessCount)

	fmt.Println("\nDistribuição de Códigos de Status HTTP:")
	if len(r.StatusCounts) == 0 {
		fmt.Println("  Nenhum resultado foi registrado.")
	} else {
		for status, count := range r.StatusCounts {
			statusText := http.StatusText(status)
			if status == 0 {
				statusText = "Erro de Conexão/Request"
			}
			fmt.Printf("  - Status %d (%s): %d requests\n", status, statusText, count)
		}
	}
	fmt.Println("-----------------------------------------")
}
