package main

import (
	"bufio"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

func main() {
	menu()
	opcao := lerOpcao()
	switch opcao {
	case 1:
		testarSite()
	case 0:
		fmt.Println("saindo do programa")
		os.Exit(0)
	default:
		fmt.Println("Resposta invalida saindo do programa")
		os.Exit(-1)
	}

}
func menu() {
	fmt.Println("\n=== MONITOR DE PROMOÇÕES DA STEAM ===")
	fmt.Println("1 - Checar descontos na Lista de Desejos")
	fmt.Println("0 - Sair do Programa")
	fmt.Println("=====================================")
	fmt.Println("Selecione uma opção:")

}
func lerOpcao() int {
	var opcao int
	fmt.Scan(&opcao)
	return opcao
}
func testarSite() {
	sites := lerArquivoTxt()

	for _, site := range sites {
		resposta, err := http.Get(site)
		if err != nil {
			fmt.Println("Ocorreu um erro:", err)
			continue
		}

		corpoEmBytes, _ := io.ReadAll(resposta.Body)
		codigoHTML := string(corpoEmBytes)

		partes := strings.Split(codigoHTML, "game_area_purchase")
		estaEmPromocao := false

		for i := 1; i < len(partes); i++ {
			pedaco := partes[i]

			if len(pedaco) > 2000 {
				pedaco = pedaco[:2000]
			}

			if strings.Contains(pedaco, "discount_pct") {
				estaEmPromocao = true
				break
			}
		}

		if estaEmPromocao {
			fmt.Println("Game:", formatarTextoSite(site), "ESTÁ EM PROMOÇÃO!")
		} else {
			fmt.Println("Game:", formatarTextoSite(site), "- Preço normal.")
		}
		resposta.Body.Close()
	}
}
func lerArquivoTxt() []string {
	var sites []string

	arquivo, err := os.Open("links.txt")

	if err != nil {
		fmt.Println("Ocorreu um erro:", err)
	}
	leitor := bufio.NewReader(arquivo)
	for {
		linha, err := leitor.ReadString('\n')
		linha = strings.TrimSpace(linha)
		sites = append(sites, linha)
		if err == io.EOF {
			break
		}
	}
	arquivo.Close()
	return sites
}
func formatarTextoSite(site string) string {
	partes := strings.Split(site, "/")
	for i := len(partes) - 1; i >= 0; i-- {
		if partes[i] != "" {
			return partes[i]
		}
	}
	return site
}
