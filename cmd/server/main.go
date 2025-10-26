package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type APIResult struct {
	Data   map[string]interface{}
	Source string
}

func main() {
	cep := "86390000"
	resultChan := make(chan APIResult, 2)

	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()

	go getCepInfo(ctx, fmt.Sprintf("https://viacep.com.br/ws/%s/json/", cep), "ViaCEP", resultChan)
	go getCepInfo(ctx, fmt.Sprintf("https://brasilapi.com.br/api/cep/v1/%s", cep), "BrasilAPI", resultChan)

	select {
	case result := <-resultChan:
		fmt.Printf("Resposta mais rápida: %s\n", result.Source)
		fmt.Printf("Dados: %+v\n", result.Data)
	case <-ctx.Done():
		fmt.Println("Timeout: nenhuma API respondeu dentro de 1 segundo")
	}
}

func getCepInfo(ctx context.Context, url, source string, ch chan<- APIResult) {
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return
	}
	var data map[string]interface{}
	if err = json.Unmarshal(body, &data); err != nil {
		return
	}

	ch <- APIResult{Data: data, Source: source}
}
