# Steam Discount Checker

Verifica quais jogos de uma lista de AppIDs da Steam estão em promoção, usando a API pública `appdetails`.

## Como funciona

O programa lê uma lista de AppIDs de um arquivo `games.json`, consulta cada jogo individualmente na API da Steam e exibe apenas os que estão com desconto ativo.

A API `appdetails` da Steam não suporta consultas em lote de forma confiável: ao enviar múltiplos AppIDs numa única requisição, ela retorna dados completos apenas do primeiro e `success: false` para os demais. Por isso, cada jogo é consultado em uma requisição separada, com concorrência limitada para evitar bloqueio por excesso de requisições (HTTP 429).

## Requisitos

- Go 1.20 ou superior

## Instalação

```bash
git clone https://github.com/Fanty1107/SteamTracker_CLI.git
cd SteamTracker_CLI
go build -o steam-checker main.go
```

## Uso

Crie um arquivo `games.json` na raiz do projeto com os AppIDs que deseja verificar:

```json
{
  "jogos": [730, 570, 440, 1091500]
}
```

Execute:

```bash
./steam-checker
```

Saída esperada:

```
Iniciando busca! Verificando 4 jogos...

Cyberpunk 2077 está em promoção (-50%) custando R$ 74,95

Busca finalizada! 1 jogo(s) em promoção encontrados.
```

## Configuração

- **País/moeda**: definido pela variável `pais` em `main.go` (padrão: `BR`). Altere para o código de país desejado (ex: `US`, `AR`).
- **Concorrência**: definida pela constante `maxConcorrencia` em `main.go` (padrão: 5). Aumentar esse valor acelera a busca, mas eleva o risco de rate limit.

## Como obter AppIDs

O AppID de um jogo aparece na URL da sua página na Steam Store:

```
https://store.steampowered.com/app/730/CounterStrike_2/
                                  ^^^
                                AppID
```

## Limitações conhecidas

- A API da Steam pode retornar HTTP 429 em listas muito grandes. Reduza `maxConcorrencia` se isso ocorrer com frequência.
- Jogos removidos da loja ou indisponíveis na região configurada retornam `success: false` e são ignorados silenciosamente.

## Licença

MIT
