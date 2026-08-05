package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"sync"
	"time"
)

type PrecoSteam struct {
	Moeda          string `json:"currency"`
	PrecoFinal     int    `json:"final"`
	Desconto       int    `json:"discount_percent"`
	TextoFormatado string `json:"final_formatted"`
}

type DadosJogo struct {
	Nome     string      `json:"name"`
	Gratuito bool        `json:"is_free"`
	Preco    *PrecoSteam `json:"price_overview"`
}

type RespostaSteam struct {
	Sucesso bool       `json:"success"`
	Dados   *DadosJogo `json:"data"`
}

type Games struct {
	Jogos []int `json:"jogos"`
}


type resultadoJogo struct {
	appID int
	resp  RespostaSteam
	err   error
}

func main() {
	pais := "BR"

	games, err := get_data()
	if err != nil {
		fmt.Println("Erro ao ler dados:", err)
		return
	}

	fmt.Printf("Iniciando busca! Verificando %d jogos...\n\n", len(games.Jogos))


	const maxConcorrencia = 5
	sem := make(chan struct{}, maxConcorrencia)
	var wg sync.WaitGroup
	resultados := make(chan resultadoJogo, len(games.Jogos))

	for _, id := range games.Jogos {
		wg.Add(1)
		sem <- struct{}{} 
		go func(appID int) {
			defer wg.Done()
			defer func() { <-sem }() 

			resp, err := get_game_details(appID, pais)
			resultados <- resultadoJogo{appID: appID, resp: resp, err: err}

			time.Sleep(300 * time.Millisecond)
		}(id)
	}

	go func() {
		wg.Wait()
		close(resultados)
	}()

	encontrados := 0
	for r := range resultados {
		if r.err != nil {
			fmt.Printf("Erro ao consultar appid %d: %v\n", r.appID, r.err)
			continue
		}
		if !r.resp.Sucesso || r.resp.Dados == nil {
			continue
		}
		dados := r.resp.Dados
		if !dados.Gratuito && dados.Preco != nil && dados.Preco.Desconto > 0 {
			fmt.Printf("%s está em promoção (-%d%%) custando %s\n",
				dados.Nome, dados.Preco.Desconto, dados.Preco.TextoFormatado)
			encontrados++
		}
	}

	fmt.Printf("\nBusca finalizada! %d jogo(s) em promoção encontrados.\n", encontrados)
}

func get_game_details(appID int, codigoPais string) (RespostaSteam, error) {
	var vazio RespostaSteam

	url := fmt.Sprintf(
		"https://store.steampowered.com/api/appdetails?appids=%d&cc=%s&l=brazilian",
		appID, codigoPais,
	)

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return vazio, fmt.Errorf("erro ao montar requisição: %w", err)
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; SteamDiscountChecker/1.0)")

	cliente := &http.Client{Timeout: 10 * time.Second}
	resp, err := cliente.Do(req)
	if err != nil {
		return vazio, fmt.Errorf("erro na requisição: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusTooManyRequests {
		return vazio, fmt.Errorf("rate limit da Steam atingido (HTTP 429) para appid %d", appID)
	}
	if resp.StatusCode != http.StatusOK {
		return vazio, fmt.Errorf("status inesperado (%d) para appid %d", resp.StatusCode, appID)
	}

	var bruto map[string]RespostaSteam
	if err := json.NewDecoder(resp.Body).Decode(&bruto); err != nil {
		return vazio, fmt.Errorf("erro ao decodificar JSON: %w", err)
	}

	resultado, ok := bruto[strconv.Itoa(appID)]
	if !ok {
		return vazio, fmt.Errorf("resposta sem dados para appid %d", appID)
	}

	return resultado, nil
}

func get_data() (Games, error) {
	var games Games
	dados, err := os.ReadFile("games.json")
	if err != nil {
		return games, fmt.Errorf("erro ao ler games.json: %w", err)
	}
	if err = json.Unmarshal(dados, &games); err != nil {
		return games, fmt.Errorf("erro ao decodificar o JSON: %w", err)
	}
	return games, nil
}
