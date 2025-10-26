# Desafio Multithreading - Pós Full Cycle Go Expert

## Sobre o Desafio

Este projeto foi desenvolvido como parte do desafio de **Multithreading e APIs** da pós-graduação **Full Cycle Go Expert**. O objetivo é aplicar conceitos de concorrência em Go para realizar requisições paralelas a APIs distintas e processar a resposta mais rápida.

## Descrição do Desafio

Implementar um sistema que busca informações de CEP em duas APIs públicas brasileiras simultaneamente, utilizando **goroutines** e **channels** para determinar qual API responde mais rapidamente.

### Requisitos

1. **Requisições Simultâneas**: Consultar as duas APIs ao mesmo tempo:
   - [BrasilAPI](https://brasilapi.com.br/api/cep/v1/{cep})
   - [ViaCEP](https://viacep.com.br/ws/{cep}/json/)

2. **Race Condition**: Aceitar apenas a resposta da API mais rápida e descartar a mais lenta

3. **Exibição de Resultado**: Mostrar no terminal:
   - Os dados completos do endereço retornado
   - Qual API enviou a resposta (BrasilAPI ou ViaCEP)

4. **Timeout**: Limitar o tempo de resposta em **1 segundo**. Caso nenhuma API responda neste intervalo, exibir erro de timeout

## Conceitos Aplicados

### 1. Goroutines
Duas goroutines são lançadas simultaneamente, cada uma responsável por consultar uma API diferente:

```go
go getCepInfo(ctx, urlViaCEP, "ViaCEP", resultChan)
go getCepInfo(ctx, urlBrasilAPI, "BrasilAPI", resultChan)
```

### 2. Channels
Um **channel com buffer** (capacidade 2) é utilizado para comunicação entre as goroutines:

```go
resultChan := make(chan APIResult, 2)
```

**Por que buffer de 2?**
- Evita goroutine leak: ambas as goroutines podem enviar resultados mesmo que apenas um seja lido
- Operações de envio são não-bloqueantes

### 3. Context com Timeout
O `context.WithTimeout` garante que todas as operações respeitem o limite de 1 segundo:

```go
ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
defer cancel()
```

O contexto é propagado para as requisições HTTP via `http.NewRequestWithContext`, garantindo cancelamento automático.

### 4. Select Statement
O `select` implementa o padrão **"first-response-wins"**:

```go
select {
case result := <-resultChan:
    // Processa a primeira resposta
case <-ctx.Done():
    // Timeout atingido
}
```

## Estrutura do Projeto

```
fc-multithreading/
├── cmd/
│   └── server/
│       └── main.go          # Implementação principal
├── go.mod                    # Definição do módulo Go
└── README.md                 # Este arquivo
```

### Dependências

O projeto utiliza **apenas a Standard Library do Go**, sem dependências externas:
- `context` - Gerenciamento de contexto e timeouts
- `encoding/json` - Parse de respostas JSON
- `fmt` - Formatação de saída
- `io` - Leitura de streams
- `net/http` - Cliente HTTP
- `time` - Manipulação de duração

## Como Executar

### Pré-requisitos
- Go 1.22 ou superior

### Execução

1. Clone o repositório:
```bash
git clone <url-do-repositorio>
cd fc-multithreading
```

2. Execute o programa:
```bash
go run cmd/server/main.go
```

### Exemplo de Saída

**Cenário 1: API responde com sucesso**
```
Resposta mais rápida: ViaCEP
Dados: map[bairro:Centro cep:86390-000 complemento: ddd:43 gia: ibge:4128633 localidade:Pitangueiras logradouro: siafi:7975 uf:PR]
```

**Cenário 2: Timeout (nenhuma API responde em 1 segundo)**
```
Timeout: nenhuma API respondeu dentro de 1 segundo
```

## Detalhes de Implementação

### Função getCepInfo

A função `getCepInfo` é executada como goroutine e realiza:

1. **Criação da Requisição**: Com contexto para respeitar timeout
2. **Execução HTTP**: Usando o cliente HTTP padrão
3. **Parse JSON**: Conversão da resposta para `map[string]interface{}`
4. **Envio no Channel**: Resultado é enviado para o channel principal

```go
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
```

### Estrutura APIResult

```go
type APIResult struct {
    Data   map[string]interface{}  // Dados do CEP em formato dinâmico
    Source string                   // Nome da API que respondeu
}
```

## Fluxo de Execução

```
┌─────────────┐
│   main()    │
└──────┬──────┘
       │
       ├─► Cria channel com buffer (2)
       ├─► Cria context com timeout (1s)
       │
       ├─────────────┬──────────────┐
       │             │              │
       ▼             ▼              ▼
 Goroutine 1   Goroutine 2     Select (main)
 ViaCEP        BrasilAPI       └─► Aguarda:
   │              │                 - 1ª resposta, OU
   │              │                 - Timeout (1s)
   │              │
   └──── Envia ───┤
          para    │
        channel   │
                  │
          ┌───────▼────────┐
          │ Resposta Final │
          └────────────────┘
```

## Aprendizados e Trade-offs

### Pontos Fortes
- **Simplicidade**: Código limpo e idiomático
- **Eficiência**: Não aguarda a API mais lenta
- **Robustez**: Timeout evita travamento indefinido
- **Concorrência**: Uso adequado de goroutines e channels

### Limitações da Implementação Atual
1. **Error Handling**: Erros são descartados silenciosamente (adequado para demo, mas em produção deveria ter logging)
2. **Type Safety**: Uso de `map[string]interface{}` ao invés de structs tipadas
3. **Configuração**: CEP está hardcoded (poderia ser flag ou variável de ambiente)
4. **Métricas**: Sem observabilidade sobre latências ou taxa de sucesso por API

### Possíveis Melhorias

Para um ambiente de produção, considerar:

```go
// 1. Estrutura tipada ao invés de map genérico
type CepResponse struct {
    Cep         string `json:"cep"`
    Logradouro  string `json:"logradouro"`
    Bairro      string `json:"bairro"`
    Localidade  string `json:"localidade"`
    UF          string `json:"uf"`
}

// 2. Logging estruturado
log.Info("API request",
    slog.String("source", source),
    slog.Duration("latency", elapsed))

// 3. Métricas
prometheus.NewCounter("cep_requests_total", labels{"source": source})
```

## APIs Utilizadas

### BrasilAPI
- **URL**: `https://brasilapi.com.br/api/cep/v1/{cep}`
- **Documentação**: [brasilapi.com.br](https://brasilapi.com.br/docs#tag/CEP)
- **Características**: API moderna e open-source

### ViaCEP
- **URL**: `https://viacep.com.br/ws/{cep}/json/`
- **Documentação**: [viacep.com.br](https://viacep.com.br/)
- **Características**: Consolidada e amplamente utilizada

## Testes Manuais

```bash
# Testar ViaCEP
curl https://viacep.com.br/ws/86390000/json/

# Testar BrasilAPI
curl https://brasilapi.com.br/api/cep/v1/86390000
```

## Autor

Desenvolvido como parte do desafio da **Pós-Graduação Full Cycle Go Expert**.

## Licença

Este projeto é de código aberto e está disponível para fins educacionais.

---

**Full Cycle** | Go Expert - Desafio Multithreading
