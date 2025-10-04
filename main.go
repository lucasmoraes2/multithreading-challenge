package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

type Result struct {
	ApiSource string
	Response  []byte
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Erro: CEP não foi fornecido.")
		fmt.Println("Uso: go run main.go <cep>")
		return
	}
	cep := os.Args[1]

	resultChannel := make(chan Result, 2)

	urlBrasilAPI := fmt.Sprintf("https://brasilapi.com.br/api/cep/v1/%s", cep)
	urlViaCEP := fmt.Sprintf("http://viacep.com.br/ws/%s/json/", cep)

	go fetchAPI("BrasilAPI", urlBrasilAPI, resultChannel)
	go fetchAPI("ViaCEP", urlViaCEP, resultChannel)

	select {
	case result := <-resultChannel:
		fmt.Printf("✅ Resposta recebida da API: %s\n", result.ApiSource)
		fmt.Printf("Dados: %s\n", string(result.Response))

	case <-time.After(1 * time.Second):
		fmt.Println("❌ Erro: Timeout. Nenhuma resposta recebida em 1 segundo.")
	}
}

func fetchAPI(apiName, url string, ch chan<- Result) {
	resp, err := http.Get(url)
	if err != nil {
		fmt.Printf("Erro ao buscar na %s: %v\n", apiName, err)
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Printf("Erro ao ler a resposta da %s: %v\n", apiName, err)
		return
	}

	ch <- Result{
		ApiSource: apiName,
		Response:  body,
	}
}
